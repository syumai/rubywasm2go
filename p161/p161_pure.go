package p161

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p151"
	"unsafe"
)

func Fn197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, O, P, Q, R, S, d, T, U, V, W, c, k, y, l, X int32
	var Y, Z, aa, ab, ac, ad, n, ae, e, af, o, ag, ah, ai, z, p int32
	var f, g, aj, A, ak, al, q, am, r, B, C, an, D, ao, ap, aq int32
	var ar, as, s, at, au, av, h, t, u, aw, ax, ay, az, aA, aB, aC int32
	var v, aD, E, aE, aF, w, aG, F, aH, aI, G, H, aJ, aK, aL, aM int32
	var aN, aO, x, aP, aQ, aR, I, aS, aT, J, K, L, N, aU, aV, aW int32
	var aX, aY, aZ, i, a0, a1, a2 int32
	j = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	c = l0
	k = l2
	y = j
	l = j
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	n = j
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(uint32(c-3) <= 4294967293)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	p = c
	f = e
	g = l
j:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(n == A) != 0 {
		goto k
	}
	q = p
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	r = q
	B = f
	C = g
n:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = T
	k = U
	y = V
	l = W
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = N
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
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
	n = ad
	goto f
g:
	e = y
	goto h
i:
	if e != 0 {
		r = c
		B = e
		C = l
		goto n
	}
	o = 2
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = base.B2i32(uint32(c) < uint32(o))
	if uint32(c) < uint32(o) {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = ai
s:
	p = ah
	f = z
	g = ag
	goto j
r:
	z = o
	goto s
k:
	m.StepsLeft = b - 1
	ak = Fn208(m, k, g, 194, f)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		J = p
		K = f
		L = g
		N = 0
		goto a
	}
	q = ak
	goto l
m:
	m.StepsLeft = b
	return q
o:
	D = 2
	ao = m.G1
	if ao == D {
		goto t
	}
	h = r
	t = 1
	u = D
u:
	aw = m.G1
	if aw == 2 {
		goto v
	}
	v = 0
w:
	aD = m.G1
	E = 0
	if base.B2i32(aD == E)|base.B2i32(v == E) != 0 {
		goto x
	}
	w = h
y:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(v == 1) != 0 {
		goto z
	}
A:
	aI = m.G1
	if aI == 0 {
		goto B
	}
C:
	I = 1
	aS = m.G1
	if aS == I {
		J = r
		K = B
		L = C
		N = I
		goto a
	}
	goto p
t:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = at
	t = au
	u = av
	goto u
b:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = H
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(x))) = G
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 12
	goto C
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	v = aC
	goto w
x:
	m.StepsLeft = b - 1
	aE = Fn10865(m, h, t, u)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		G = h
		H = 0
		goto b
	}
	w = aE
	goto y
z:
	m.StepsLeft = b - 1
	Fn5257(m, w)
	a = m.M
	b = m.StepsLeft
	F = 1
	aH = m.G1
	if aH == F {
		G = w
		H = F
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, O, P, Q, R, S, d, T, U, V, W, c, k, y, l, X int32
	var Y, Z, aa, ab, ac, ad, n, ae, e, af, o, ag, ah, ai, z, p int32
	var f, g, aj, A, ak, al, q, am, r, B, C, an, D, ao, ap, aq int32
	var ar, as, s, at, au, av, h, t, u, aw, ax, ay, az, aA, aB, aC int32
	var v, aD, E, aE, aF, w, aG, F, aH, aI, G, H, aJ, aK, aL, aM int32
	var aN, aO, x, aP, aQ, aR, I, aS, aT, J, K, L, N, aU, aV, aW int32
	var aX, aY, aZ, i, a0, a1, a2 int32
	j = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	c = l0
	k = l2
	y = j
	l = j
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	n = j
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(uint32(c-3) <= 4294967293)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	p = c
	f = e
	g = l
j:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(n == A) != 0 {
		goto k
	}
	q = p
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	r = q
	B = f
	C = g
n:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = T
	k = U
	y = V
	l = W
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = N
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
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
	n = ad
	goto f
g:
	e = y
	goto h
i:
	if e != 0 {
		r = c
		B = e
		C = l
		goto n
	}
	o = 2
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = base.B2i32(uint32(c) < uint32(o))
	if uint32(c) < uint32(o) {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = ai
s:
	p = ah
	f = z
	g = ag
	goto j
r:
	z = o
	goto s
k:
	m.StepsLeft = b - 1
	ak = Fn208(m, k, g, 195, f)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		J = p
		K = f
		L = g
		N = 0
		goto a
	}
	q = ak
	goto l
m:
	m.StepsLeft = b
	return q
o:
	D = 2
	ao = m.G1
	if ao == D {
		goto t
	}
	h = r
	t = 1
	u = D
u:
	aw = m.G1
	if aw == 2 {
		goto v
	}
	v = 0
w:
	aD = m.G1
	E = 0
	if base.B2i32(aD == E)|base.B2i32(v == E) != 0 {
		goto x
	}
	w = h
y:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(v == 1) != 0 {
		goto z
	}
A:
	aI = m.G1
	if aI == 0 {
		goto B
	}
C:
	I = 1
	aS = m.G1
	if aS == I {
		J = r
		K = B
		L = C
		N = I
		goto a
	}
	goto p
t:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = at
	t = au
	u = av
	goto u
b:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = H
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(x))) = G
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 12
	goto C
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	v = aC
	goto w
x:
	m.StepsLeft = b - 1
	aE = Fn10865(m, h, t, u)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		G = h
		H = 0
		goto b
	}
	w = aE
	goto y
z:
	m.StepsLeft = b - 1
	Fn5257(m, w)
	a = m.M
	b = m.StepsLeft
	F = 1
	aH = m.G1
	if aH == F {
		G = w
		H = F
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, h, i, v, w, b, j, k, x, l, y, e, n, o, z int32
	var f, p, q, A, g, r, s, t, B, C, u int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))))
	if d < 0 {
		h = -1
		if d == h {
			i = 1
		} else {
			i = h
		}
		return i
	}
	if l1 == l0+1 {
		v = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[1])))
		return 0 - v
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = int32(*(*int8)(unsafe.Add(a, uint32(w|d<<8)+uint32(_consts[0]))))
	if b < 0 {
		j = -1
		if b == j {
			k = 2
		} else {
			k = j
		}
		return k
	}
	if l1 == l0+2 {
		x = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[1])))
		if b == 4 {
			l = -5
		} else {
			l = 1 - x
		}
		return l
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(y|b<<8)+uint32(_consts[0]))))
	if e < 0 {
		n = -1
		if e == n {
			o = 3
		} else {
			o = n
		}
		return o
	}
	if l1 == l0+3 {
		return -4
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	f = int32(*(*int8)(unsafe.Add(a, uint32(z|e<<8)+uint32(_consts[0]))))
	if f < 0 {
		p = -1
		if f == p {
			q = 4
		} else {
			q = p
		}
		return q
	}
	if l1 == l0+4 {
		return -3
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	g = int32(*(*int8)(unsafe.Add(a, uint32(A|f<<8)+uint32(_consts[0]))))
	if g < 0 {
		r = -1
		if g == r {
			s = 5
		} else {
			s = r
		}
		return s
	}
	t = l0 + 5
	if l1 == t {
		return -2
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B|g<<8)+uint32(_consts[0]))))
	if C == 255 {
		u = 6
	} else {
		u = -1
	}
	return u
}
func Fn370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, L, N, O, P, Q, g, R, S, T, U, h, l, i, n, V int32
	var W, X, Y, Z, aa, ab, o, ac, w, p, ad, ae, af, ag, ah, c int32
	var ai, aj, ak, al, am, q, r, j, x, y, an, ao, ap, aq, ar, as int32
	var at, z, au, av, s, A, aw, ax, ay, t, u, az, B, aA, aB, C int32
	var aC, aD, aE, aF, aG, aH, aI, d, aJ, aK, aL, D, aM, e, aN, E int32
	var aO, aP, f, F, aQ, aR, G, aS, H, aT, I, J, K, aU, aV, aW int32
	var aX, aY, aZ, k, a0, a1, a2 int32
	v = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	h = l0
	l = l1
	i = l2
	n = v
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	o = v
f:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(o == w) != 0 {
		goto g
	}
	e = n
h:
	aN = m.G1
	if aN == 0 {
		goto i
	}
	F = i
j:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(o == 1) != 0 {
		goto k
	}
	H = h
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
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = R
	l = U
	i = S
	n = T
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = K
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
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
	o = ab
	goto f
g:
	p = 0
	ad = m.G1
	if ad == 2 {
		goto n
	}
	q = i
	r = 36
	j = 25603524
	x = p
	y = p
o:
	an = m.G1
	if an == 2 {
		goto p
	}
	z = p
q:
	au = m.G1
	if au == 0 {
		goto r
	}
	t = x
	u = y
s:
	az = m.G1
	B = 0
	if base.B2i32(az == B)|base.B2i32(z == B) != 0 {
		goto t
	}
	C = j
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = m.G1
	if aM == 1 {
		I = i
		J = n
		K = 0
		goto a
	}
	e = D
	goto h
n:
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
	q = ai
	r = aj
	j = ak
	x = am
	y = al
	goto o
w:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
	D = 0
	goto b
p:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	z = at
	goto q
r:
	av = m.G0
	s = av - 16
	m.G0 = s
	m.StepsLeft = b - 1
	A = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = A
	aw = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+328)))
	t = ay
	u = s
	goto s
t:
	m.StepsLeft = b - 1
	aA = Fn5660(m, t, q, r, j)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto w
	}
	C = aA
	goto u
v:
	m.G0 = u + 16
	D = C
	goto b
i:
	E = e + 20
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aO&1 == 0 {
		goto x
	}
	f = E
y:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	F = f
	goto j
x:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	f = aP
	goto y
k:
	m.StepsLeft = b - 1
	aR = Fn389(m, h, l, e)
	a = m.M
	b = m.StepsLeft
	G = 1
	aS = m.G1
	if aS == G {
		I = F
		J = e
		K = G
		goto a
	}
	H = aR
	goto l
m:
	m.StepsLeft = b
	return H
}
func Fn571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bL, bM, bN, bO, bP, H, bQ, bR, bS, bT, i, ag, ah, I, bU int32
	var bV, bW, bX, bY, bZ, b0, F, b1, aN, ai, b2, b3, b4, b5, b6, J int32
	var b7, b8, b9, ca, f, c, aO, aP, cb, cc, cd, ce, cf, cg, ch, aj int32
	var ci, aQ, q, j, cj, ck, ak, al, r, cl, aR, aS, am, aT, cm, an int32
	var cn, ao, ap, co, cp, K, L, aq, N, cq, aU, cr, cs, aV, s, t int32
	var k, u, ct, aW, aX, aY, aZ, cu, cv, ar, cw, a0, cx, cy, a1, a2 int32
	var a3, a4, a5, cz, cA, cB, cC, cD, cE, O, cF, cG, cH, a6, cI, G int32
	var cJ, a7, as, cK, cL, cM, cN, cO, P, cP, cQ, cR, cS, g, d, a8 int32
	var a9, cT, cU, cV, cW, cX, cY, cZ, at, c0, ba, v, l, c1, c2, au int32
	var av, w, c3, bb, bc, aw, bd, c4, ax, c5, ay, az, c6, c7, Q, R int32
	var aA, S, c8, be, c9, da, bf, x, y, n, z, db, bg, bh, bi, bj int32
	var dc, dd, aB, de, bk, df, dg, bl, bm, bn, bo, bp, dh, di, dj, dk int32
	var dl, dm, T, dn, do, dp, bq, br, dq, U, dr, aC, ds, dt, du, dv int32
	var dw, V, dx, dy, dz, dA, h, e, bs, bt, dB, dC, dD, dE, dF, dG int32
	var dH, aD, dI, bu, A, o, dJ, dK, aE, aF, B, dL, bv, bw, aG, bx int32
	var dM, aH, dN, aI, aJ, dO, dP, W, X, aK, Y, dQ, by, dR, dS, bz int32
	var C, D, p, E, dT, bA, bB, bC, bD, dU, dV, aL, dW, bE, dX, dY int32
	var bF, bG, bH, bI, bJ, dZ, d0, d1, d2, d3, d4, Z, d5, d6, d7, bK int32
	var d8, aM, d9, ea, eb, aa, ab, ac, ad, ec, ed, ee, ef, eg, eh, ae int32
	var ei, ej, ek int32
	af = 0
	bL = m.G1
	if bL == 2 {
		goto k
	}
	i = l0
	ag = l1
	ah = af
	I = af
l:
	bU = m.G1
	if bU == 2 {
		goto m
	}
	F = af
n:
	b1 = m.G1
	aN = 0
	if base.B2i32(b1 == aN)|base.B2i32(F == aN) != 0 {
		goto o
	}
	G = ah
p:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(F == 1) != 0 {
		goto q
	}
	U = I
r:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(F == 2) != 0 {
		goto s
	}
	aM = i
t:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(F == 3) != 0 {
		goto u
	}
v:
	eb = m.G1
	if eb == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	bR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = bQ
	ag = bT
	ah = bR
	I = bS
	goto l
d:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ad
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	m.StepsLeft = b
	return 0
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	F = b0
	goto n
o:
	ai = 0
	b2 = m.G1
	if b2 == 2 {
		goto x
	}
	f = 1
	c = i
	aO = ai
	aP = ai
y:
	cb = m.G1
	if cb == 2 {
		goto z
	}
	aj = ai
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	q = aO
	j = aP
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	K = f
	L = c
	aq = q
	N = j
E:
	cq = m.G1
	aU = 0
	if base.B2i32(cq == aU)|base.B2i32(aj == aU) != 0 {
		goto F
	}
	aV = aq
G:
	s = K
	t = L
	k = aV
	u = N
a:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	aW = s
	aX = t
	aY = k
	aZ = u
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	ar = aW
K:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(aj == 1) != 0 {
		goto L
	}
M:
	cy = m.G1
	if cy == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cI = m.G1
	if cI == 1 {
		aa = i
		ab = ah
		ac = I
		ad = 0
		goto d
	}
	G = a6
	goto p
x:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f = b7
	c = ca
	aO = b8
	aP = b9
	goto y
f:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a5
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a4
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	a6 = 0
	goto e
z:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aj = ch
	goto A
B:
	aQ = 2
	q = aQ
	j = base.B2i32(c == aQ)
	goto C
D:
	if j != 0 {
		s = f
		t = c
		k = q
		u = j
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ck == 0 {
		aW = f
		aX = c
		aY = q
		aZ = j
		goto I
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
		goto O
	}
	r = f
P:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cl&32 == 0 {
		goto Q
	}
	aT = 2
	cm = *(*int32)(unsafe.Add(a, uint32(c+44)))
	an = *(*int32)(unsafe.Add(a, uint32(cm+r<<(uint(aT)%32))))
	if an == -1 {
		s = r
		t = c
		k = aT
		u = an
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ao = an
	ap = cn
R:
	co = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(ap+r<<2)))
	K = cp - ao
	L = co
	aq = ap
	N = ao
	goto E
O:
	al = f + ak
	if al <= 0 {
		s = al
		t = c
		k = q
		u = j
		goto a
	}
	r = al
	goto P
Q:
	aR = 2
	aS = c + 36
	am = *(*int32)(unsafe.Add(a, uint32(aS+r<<(uint(aR)%32))))
	if am == -1 {
		s = r
		t = c
		k = aR
		u = am
		goto a
	}
	ao = am
	ap = aS + ak<<2
	goto R
F:
	m.StepsLeft = b - 1
	cr = Fn9655(m, L, N, K)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		a1 = K
		a2 = L
		a3 = aq
		a4 = N
		a5 = 0
		goto f
	}
	aV = cr
	goto G
H:
	a6 = k
	goto e
J:
	cv = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = cv
	goto K
L:
	m.StepsLeft = b - 1
	Fn5083(m, ar, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cx = m.G1
	if cx == a0 {
		a1 = ar
		a2 = aX
		a3 = aY
		a4 = aZ
		a5 = a0
		goto f
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a7 = 2
	as = 0
	cK = m.G1
	if cK == a7 {
		goto S
	}
	g = a7
	d = i
	a8 = as
	a9 = as
T:
	cT = m.G1
	if cT == 2 {
		goto U
	}
	at = as
V:
	c0 = m.G1
	if c0 == 0 {
		goto W
	}
	v = a8
	l = a9
X:
	c1 = m.G1
	if c1 == 0 {
		goto Y
	}
	Q = g
	R = d
	aA = v
	S = l
Z:
	c8 = m.G1
	be = 0
	if base.B2i32(c8 == be)|base.B2i32(at == be) != 0 {
		goto aa
	}
	bf = aA
ab:
	x = Q
	y = R
	n = bf
	z = S
b:
	db = m.G1
	if db == 0 {
		goto ac
	}
	bg = x
	bh = y
	bi = n
	bj = z
ad:
	dc = m.G1
	if dc == 0 {
		goto ae
	}
	aB = bg
af:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(at == 1) != 0 {
		goto ag
	}
ah:
	dg = m.G1
	if dg == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = 1
	dq = m.G1
	if dq == br {
		aa = i
		ab = G
		ac = I
		ad = br
		goto d
	}
	U = bq
	goto r
S:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	cQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = cP
	d = cS
	a8 = cQ
	a9 = cR
	goto T
h:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bp
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bl
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bo
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 16
	bq = 0
	goto g
U:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	at = cZ
	goto V
W:
	ba = 2
	v = ba
	l = base.B2i32(d == ba)
	goto X
Y:
	if l != 0 {
		x = g
		y = d
		n = v
		z = l
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if c2 == 0 {
		bg = g
		bh = d
		bi = v
		bj = l
		goto ad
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
		goto aj
	}
	w = g
ak:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c3&32 == 0 {
		goto al
	}
	bd = 2
	c4 = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ax = *(*int32)(unsafe.Add(a, uint32(c4+w<<(uint(bd)%32))))
	if ax == -1 {
		x = w
		y = d
		n = bd
		z = ax
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	ay = ax
	az = c5
am:
	c6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c7 = *(*int32)(unsafe.Add(a, uint32(az+w<<2)))
	Q = c7 - ay
	R = c6
	aA = az
	S = ay
	goto Z
aj:
	av = g + au
	if av <= 0 {
		x = av
		y = d
		n = v
		z = l
		goto b
	}
	w = av
	goto ak
al:
	bb = 2
	bc = d + 36
	aw = *(*int32)(unsafe.Add(a, uint32(bc+w<<(uint(bb)%32))))
	if aw == -1 {
		x = w
		y = d
		n = bb
		z = aw
		goto b
	}
	ay = aw
	az = bc + au<<2
	goto am
aa:
	m.StepsLeft = b - 1
	c9 = Fn9655(m, R, S, Q)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		bl = Q
		bm = R
		bn = aA
		bo = S
		bp = 0
		goto h
	}
	bf = c9
	goto ab
ac:
	bq = n
	goto g
ae:
	dd = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = dd
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5083(m, aB, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	bk = 1
	df = m.G1
	if df == bk {
		bl = aB
		bm = bh
		bn = bi
		bo = bj
		bp = bk
		goto h
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = 0
	ds = m.G1
	if ds == 2 {
		goto an
	}
	h = 3
	e = i
	bs = aC
	bt = aC
ao:
	dB = m.G1
	if dB == 2 {
		goto ap
	}
	aD = aC
aq:
	dI = m.G1
	if dI == 0 {
		goto ar
	}
	A = bs
	o = bt
as:
	dJ = m.G1
	if dJ == 0 {
		goto at
	}
	W = h
	X = e
	aK = A
	Y = o
au:
	dQ = m.G1
	by = 0
	if base.B2i32(dQ == by)|base.B2i32(aD == by) != 0 {
		goto av
	}
	bz = aK
aw:
	C = W
	D = X
	p = bz
	E = Y
c:
	dT = m.G1
	if dT == 0 {
		goto ax
	}
	bA = C
	bB = D
	bC = p
	bD = E
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	aL = bA
aA:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aD == 1) != 0 {
		goto aB
	}
aC:
	dY = m.G1
	if dY == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		aa = i
		ab = G
		ac = U
		ad = 2
		goto d
	}
	aM = bK
	goto t
an:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	dy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = dx
	e = dA
	bs = dy
	bt = dz
	goto ao
j:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bJ
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bI
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bK = 0
	goto i
ap:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	aD = dH
	goto aq
ar:
	bu = 2
	A = bu
	o = base.B2i32(e == bu)
	goto as
at:
	if o != 0 {
		C = h
		D = e
		p = A
		E = o
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if dK == 0 {
		bA = h
		bB = e
		bC = A
		bD = o
		goto ay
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
		goto aE
	}
	B = h
aF:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dL&32 == 0 {
		goto aG
	}
	bx = 2
	dM = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aH = *(*int32)(unsafe.Add(a, uint32(dM+B<<(uint(bx)%32))))
	if aH == -1 {
		C = B
		D = e
		p = bx
		E = aH
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e+48)))
	aI = aH
	aJ = dN
aH:
	dO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	dP = *(*int32)(unsafe.Add(a, uint32(aJ+B<<2)))
	W = dP - aI
	X = dO
	aK = aJ
	Y = aI
	goto au
aE:
	aF = h + aE
	if aF <= 0 {
		C = aF
		D = e
		p = A
		E = o
		goto c
	}
	B = aF
	goto aF
aG:
	bv = 2
	bw = e + 36
	aG = *(*int32)(unsafe.Add(a, uint32(bw+B<<(uint(bv)%32))))
	if aG == -1 {
		C = B
		D = e
		p = bv
		E = aG
		goto c
	}
	aI = aG
	aJ = bw + aE<<2
	goto aH
av:
	m.StepsLeft = b - 1
	dR = Fn9655(m, X, Y, W)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bF = W
		bG = X
		bH = aK
		bI = Y
		bJ = 0
		goto j
	}
	bz = dR
	goto aw
ax:
	bK = p
	goto i
az:
	dV = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = dV
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5083(m, aL, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dX = m.G1
	if dX == bE {
		bF = aL
		bG = bB
		bH = bC
		bI = bD
		bJ = bE
		goto j
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn603(m, ag, G, U, aM, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		aa = aM
		ab = G
		ac = U
		ad = 3
		goto d
	}
	goto v
w:
	m.StepsLeft = b
	return 1
}
func Fn575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bL, bM, bN, bO, bP, H, bQ, bR, bS, bT, i, ag, ah, I, bU int32
	var bV, bW, bX, bY, bZ, b0, F, b1, aN, ai, b2, b3, b4, b5, b6, J int32
	var b7, b8, b9, ca, f, c, aO, aP, cb, cc, cd, ce, cf, cg, ch, aj int32
	var ci, aQ, q, j, cj, ck, ak, al, r, cl, aR, aS, am, aT, cm, an int32
	var cn, ao, ap, co, cp, K, L, aq, N, cq, aU, cr, cs, aV, s, t int32
	var k, u, ct, aW, aX, aY, aZ, cu, cv, ar, cw, a0, cx, cy, a1, a2 int32
	var a3, a4, a5, cz, cA, cB, cC, cD, cE, O, cF, cG, cH, a6, cI, G int32
	var cJ, a7, as, cK, cL, cM, cN, cO, P, cP, cQ, cR, cS, g, d, a8 int32
	var a9, cT, cU, cV, cW, cX, cY, cZ, at, c0, ba, v, l, c1, c2, au int32
	var av, w, c3, bb, bc, aw, bd, c4, ax, c5, ay, az, c6, c7, Q, R int32
	var aA, S, c8, be, c9, da, bf, x, y, n, z, db, bg, bh, bi, bj int32
	var dc, dd, aB, de, bk, df, dg, bl, bm, bn, bo, bp, dh, di, dj, dk int32
	var dl, dm, T, dn, do, dp, bq, br, dq, U, dr, aC, ds, dt, du, dv int32
	var dw, V, dx, dy, dz, dA, h, e, bs, bt, dB, dC, dD, dE, dF, dG int32
	var dH, aD, dI, bu, A, o, dJ, dK, aE, aF, B, dL, bv, bw, aG, bx int32
	var dM, aH, dN, aI, aJ, dO, dP, W, X, aK, Y, dQ, by, dR, dS, bz int32
	var C, D, p, E, dT, bA, bB, bC, bD, dU, dV, aL, dW, bE, dX, dY int32
	var bF, bG, bH, bI, bJ, dZ, d0, d1, d2, d3, d4, Z, d5, d6, d7, bK int32
	var d8, aM, d9, ea, eb, aa, ab, ac, ad, ec, ed, ee, ef, eg, eh, ae int32
	var ei, ej, ek int32
	af = 0
	bL = m.G1
	if bL == 2 {
		goto k
	}
	i = l0
	ag = l1
	ah = af
	I = af
l:
	bU = m.G1
	if bU == 2 {
		goto m
	}
	F = af
n:
	b1 = m.G1
	aN = 0
	if base.B2i32(b1 == aN)|base.B2i32(F == aN) != 0 {
		goto o
	}
	G = ah
p:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(F == 1) != 0 {
		goto q
	}
	U = I
r:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(F == 2) != 0 {
		goto s
	}
	aM = i
t:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(F == 3) != 0 {
		goto u
	}
v:
	eb = m.G1
	if eb == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	bR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = bQ
	ag = bT
	ah = bR
	I = bS
	goto l
d:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ad
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	m.StepsLeft = b
	return 0
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	F = b0
	goto n
o:
	ai = 0
	b2 = m.G1
	if b2 == 2 {
		goto x
	}
	f = 1
	c = i
	aO = ai
	aP = ai
y:
	cb = m.G1
	if cb == 2 {
		goto z
	}
	aj = ai
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	q = aO
	j = aP
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	K = f
	L = c
	aq = q
	N = j
E:
	cq = m.G1
	aU = 0
	if base.B2i32(cq == aU)|base.B2i32(aj == aU) != 0 {
		goto F
	}
	aV = aq
G:
	s = K
	t = L
	k = aV
	u = N
a:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	aW = s
	aX = t
	aY = k
	aZ = u
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	ar = aW
K:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(aj == 1) != 0 {
		goto L
	}
M:
	cy = m.G1
	if cy == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cI = m.G1
	if cI == 1 {
		aa = i
		ab = ah
		ac = I
		ad = 0
		goto d
	}
	G = a6
	goto p
x:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f = b7
	c = ca
	aO = b8
	aP = b9
	goto y
f:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a5
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a4
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	a6 = 0
	goto e
z:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aj = ch
	goto A
B:
	aQ = 2
	q = aQ
	j = base.B2i32(c == aQ)
	goto C
D:
	if j != 0 {
		s = f
		t = c
		k = q
		u = j
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ck == 0 {
		aW = f
		aX = c
		aY = q
		aZ = j
		goto I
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
		goto O
	}
	r = f
P:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cl&32 == 0 {
		goto Q
	}
	aT = 2
	cm = *(*int32)(unsafe.Add(a, uint32(c+44)))
	an = *(*int32)(unsafe.Add(a, uint32(cm+r<<(uint(aT)%32))))
	if an == -1 {
		s = r
		t = c
		k = aT
		u = an
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ao = an
	ap = cn
R:
	co = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(ap+r<<2)))
	K = cp - ao
	L = co
	aq = ap
	N = ao
	goto E
O:
	al = f + ak
	if al <= 0 {
		s = al
		t = c
		k = q
		u = j
		goto a
	}
	r = al
	goto P
Q:
	aR = 2
	aS = c + 36
	am = *(*int32)(unsafe.Add(a, uint32(aS+r<<(uint(aR)%32))))
	if am == -1 {
		s = r
		t = c
		k = aR
		u = am
		goto a
	}
	ao = am
	ap = aS + ak<<2
	goto R
F:
	m.StepsLeft = b - 1
	cr = Fn9655(m, L, N, K)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		a1 = K
		a2 = L
		a3 = aq
		a4 = N
		a5 = 0
		goto f
	}
	aV = cr
	goto G
H:
	a6 = k
	goto e
J:
	cv = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = cv
	goto K
L:
	m.StepsLeft = b - 1
	Fn5083(m, ar, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cx = m.G1
	if cx == a0 {
		a1 = ar
		a2 = aX
		a3 = aY
		a4 = aZ
		a5 = a0
		goto f
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a7 = 2
	as = 0
	cK = m.G1
	if cK == a7 {
		goto S
	}
	g = a7
	d = i
	a8 = as
	a9 = as
T:
	cT = m.G1
	if cT == 2 {
		goto U
	}
	at = as
V:
	c0 = m.G1
	if c0 == 0 {
		goto W
	}
	v = a8
	l = a9
X:
	c1 = m.G1
	if c1 == 0 {
		goto Y
	}
	Q = g
	R = d
	aA = v
	S = l
Z:
	c8 = m.G1
	be = 0
	if base.B2i32(c8 == be)|base.B2i32(at == be) != 0 {
		goto aa
	}
	bf = aA
ab:
	x = Q
	y = R
	n = bf
	z = S
b:
	db = m.G1
	if db == 0 {
		goto ac
	}
	bg = x
	bh = y
	bi = n
	bj = z
ad:
	dc = m.G1
	if dc == 0 {
		goto ae
	}
	aB = bg
af:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(at == 1) != 0 {
		goto ag
	}
ah:
	dg = m.G1
	if dg == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = 1
	dq = m.G1
	if dq == br {
		aa = i
		ab = G
		ac = I
		ad = br
		goto d
	}
	U = bq
	goto r
S:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	cQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = cP
	d = cS
	a8 = cQ
	a9 = cR
	goto T
h:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bp
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bl
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bo
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 16
	bq = 0
	goto g
U:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	at = cZ
	goto V
W:
	ba = 2
	v = ba
	l = base.B2i32(d == ba)
	goto X
Y:
	if l != 0 {
		x = g
		y = d
		n = v
		z = l
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if c2 == 0 {
		bg = g
		bh = d
		bi = v
		bj = l
		goto ad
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
		goto aj
	}
	w = g
ak:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c3&32 == 0 {
		goto al
	}
	bd = 2
	c4 = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ax = *(*int32)(unsafe.Add(a, uint32(c4+w<<(uint(bd)%32))))
	if ax == -1 {
		x = w
		y = d
		n = bd
		z = ax
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	ay = ax
	az = c5
am:
	c6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c7 = *(*int32)(unsafe.Add(a, uint32(az+w<<2)))
	Q = c7 - ay
	R = c6
	aA = az
	S = ay
	goto Z
aj:
	av = g + au
	if av <= 0 {
		x = av
		y = d
		n = v
		z = l
		goto b
	}
	w = av
	goto ak
al:
	bb = 2
	bc = d + 36
	aw = *(*int32)(unsafe.Add(a, uint32(bc+w<<(uint(bb)%32))))
	if aw == -1 {
		x = w
		y = d
		n = bb
		z = aw
		goto b
	}
	ay = aw
	az = bc + au<<2
	goto am
aa:
	m.StepsLeft = b - 1
	c9 = Fn9655(m, R, S, Q)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		bl = Q
		bm = R
		bn = aA
		bo = S
		bp = 0
		goto h
	}
	bf = c9
	goto ab
ac:
	bq = n
	goto g
ae:
	dd = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = dd
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5083(m, aB, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	bk = 1
	df = m.G1
	if df == bk {
		bl = aB
		bm = bh
		bn = bi
		bo = bj
		bp = bk
		goto h
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = 0
	ds = m.G1
	if ds == 2 {
		goto an
	}
	h = 3
	e = i
	bs = aC
	bt = aC
ao:
	dB = m.G1
	if dB == 2 {
		goto ap
	}
	aD = aC
aq:
	dI = m.G1
	if dI == 0 {
		goto ar
	}
	A = bs
	o = bt
as:
	dJ = m.G1
	if dJ == 0 {
		goto at
	}
	W = h
	X = e
	aK = A
	Y = o
au:
	dQ = m.G1
	by = 0
	if base.B2i32(dQ == by)|base.B2i32(aD == by) != 0 {
		goto av
	}
	bz = aK
aw:
	C = W
	D = X
	p = bz
	E = Y
c:
	dT = m.G1
	if dT == 0 {
		goto ax
	}
	bA = C
	bB = D
	bC = p
	bD = E
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	aL = bA
aA:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aD == 1) != 0 {
		goto aB
	}
aC:
	dY = m.G1
	if dY == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		aa = i
		ab = G
		ac = U
		ad = 2
		goto d
	}
	aM = bK
	goto t
an:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	dy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = dx
	e = dA
	bs = dy
	bt = dz
	goto ao
j:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bJ
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bI
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bK = 0
	goto i
ap:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	aD = dH
	goto aq
ar:
	bu = 2
	A = bu
	o = base.B2i32(e == bu)
	goto as
at:
	if o != 0 {
		C = h
		D = e
		p = A
		E = o
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if dK == 0 {
		bA = h
		bB = e
		bC = A
		bD = o
		goto ay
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
		goto aE
	}
	B = h
aF:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dL&32 == 0 {
		goto aG
	}
	bx = 2
	dM = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aH = *(*int32)(unsafe.Add(a, uint32(dM+B<<(uint(bx)%32))))
	if aH == -1 {
		C = B
		D = e
		p = bx
		E = aH
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e+48)))
	aI = aH
	aJ = dN
aH:
	dO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	dP = *(*int32)(unsafe.Add(a, uint32(aJ+B<<2)))
	W = dP - aI
	X = dO
	aK = aJ
	Y = aI
	goto au
aE:
	aF = h + aE
	if aF <= 0 {
		C = aF
		D = e
		p = A
		E = o
		goto c
	}
	B = aF
	goto aF
aG:
	bv = 2
	bw = e + 36
	aG = *(*int32)(unsafe.Add(a, uint32(bw+B<<(uint(bv)%32))))
	if aG == -1 {
		C = B
		D = e
		p = bv
		E = aG
		goto c
	}
	aI = aG
	aJ = bw + aE<<2
	goto aH
av:
	m.StepsLeft = b - 1
	dR = Fn9655(m, X, Y, W)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bF = W
		bG = X
		bH = aK
		bI = Y
		bJ = 0
		goto j
	}
	bz = dR
	goto aw
ax:
	bK = p
	goto i
az:
	dV = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = dV
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5083(m, aL, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dX = m.G1
	if dX == bE {
		bF = aL
		bG = bB
		bH = bC
		bI = bD
		bJ = bE
		goto j
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn603(m, ag, G, U, aM, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		aa = aM
		ab = G
		ac = U
		ad = 3
		goto d
	}
	goto v
w:
	m.StepsLeft = b
	return 1
}
func Fn576(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bL, bM, bN, bO, bP, H, bQ, bR, bS, bT, i, ag, ah, I, bU int32
	var bV, bW, bX, bY, bZ, b0, F, b1, aN, ai, b2, b3, b4, b5, b6, J int32
	var b7, b8, b9, ca, f, c, aO, aP, cb, cc, cd, ce, cf, cg, ch, aj int32
	var ci, aQ, q, j, cj, ck, ak, al, r, cl, aR, aS, am, aT, cm, an int32
	var cn, ao, ap, co, cp, K, L, aq, N, cq, aU, cr, cs, aV, s, t int32
	var k, u, ct, aW, aX, aY, aZ, cu, cv, ar, cw, a0, cx, cy, a1, a2 int32
	var a3, a4, a5, cz, cA, cB, cC, cD, cE, O, cF, cG, cH, a6, cI, G int32
	var cJ, a7, as, cK, cL, cM, cN, cO, P, cP, cQ, cR, cS, g, d, a8 int32
	var a9, cT, cU, cV, cW, cX, cY, cZ, at, c0, ba, v, l, c1, c2, au int32
	var av, w, c3, bb, bc, aw, bd, c4, ax, c5, ay, az, c6, c7, Q, R int32
	var aA, S, c8, be, c9, da, bf, x, y, n, z, db, bg, bh, bi, bj int32
	var dc, dd, aB, de, bk, df, dg, bl, bm, bn, bo, bp, dh, di, dj, dk int32
	var dl, dm, T, dn, do, dp, bq, br, dq, U, dr, aC, ds, dt, du, dv int32
	var dw, V, dx, dy, dz, dA, h, e, bs, bt, dB, dC, dD, dE, dF, dG int32
	var dH, aD, dI, bu, A, o, dJ, dK, aE, aF, B, dL, bv, bw, aG, bx int32
	var dM, aH, dN, aI, aJ, dO, dP, W, X, aK, Y, dQ, by, dR, dS, bz int32
	var C, D, p, E, dT, bA, bB, bC, bD, dU, dV, aL, dW, bE, dX, dY int32
	var bF, bG, bH, bI, bJ, dZ, d0, d1, d2, d3, d4, Z, d5, d6, d7, bK int32
	var d8, aM, d9, ea, eb, aa, ab, ac, ad, ec, ed, ee, ef, eg, eh, ae int32
	var ei, ej, ek int32
	af = 0
	bL = m.G1
	if bL == 2 {
		goto k
	}
	i = l0
	ag = l1
	ah = af
	I = af
l:
	bU = m.G1
	if bU == 2 {
		goto m
	}
	F = af
n:
	b1 = m.G1
	aN = 0
	if base.B2i32(b1 == aN)|base.B2i32(F == aN) != 0 {
		goto o
	}
	G = ah
p:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(F == 1) != 0 {
		goto q
	}
	U = I
r:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(F == 2) != 0 {
		goto s
	}
	aM = i
t:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(F == 3) != 0 {
		goto u
	}
v:
	eb = m.G1
	if eb == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	bR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = bQ
	ag = bT
	ah = bR
	I = bS
	goto l
d:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ad
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	m.StepsLeft = b
	return 0
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	F = b0
	goto n
o:
	ai = 0
	b2 = m.G1
	if b2 == 2 {
		goto x
	}
	f = 1
	c = i
	aO = ai
	aP = ai
y:
	cb = m.G1
	if cb == 2 {
		goto z
	}
	aj = ai
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	q = aO
	j = aP
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	K = f
	L = c
	aq = q
	N = j
E:
	cq = m.G1
	aU = 0
	if base.B2i32(cq == aU)|base.B2i32(aj == aU) != 0 {
		goto F
	}
	aV = aq
G:
	s = K
	t = L
	k = aV
	u = N
a:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	aW = s
	aX = t
	aY = k
	aZ = u
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	ar = aW
K:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(aj == 1) != 0 {
		goto L
	}
M:
	cy = m.G1
	if cy == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cI = m.G1
	if cI == 1 {
		aa = i
		ab = ah
		ac = I
		ad = 0
		goto d
	}
	G = a6
	goto p
x:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f = b7
	c = ca
	aO = b8
	aP = b9
	goto y
f:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a5
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a4
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	a6 = 0
	goto e
z:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aj = ch
	goto A
B:
	aQ = 2
	q = aQ
	j = base.B2i32(c == aQ)
	goto C
D:
	if j != 0 {
		s = f
		t = c
		k = q
		u = j
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ck == 0 {
		aW = f
		aX = c
		aY = q
		aZ = j
		goto I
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
		goto O
	}
	r = f
P:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cl&32 == 0 {
		goto Q
	}
	aT = 2
	cm = *(*int32)(unsafe.Add(a, uint32(c+44)))
	an = *(*int32)(unsafe.Add(a, uint32(cm+r<<(uint(aT)%32))))
	if an == -1 {
		s = r
		t = c
		k = aT
		u = an
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ao = an
	ap = cn
R:
	co = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(ap+r<<2)))
	K = cp - ao
	L = co
	aq = ap
	N = ao
	goto E
O:
	al = f + ak
	if al <= 0 {
		s = al
		t = c
		k = q
		u = j
		goto a
	}
	r = al
	goto P
Q:
	aR = 2
	aS = c + 36
	am = *(*int32)(unsafe.Add(a, uint32(aS+r<<(uint(aR)%32))))
	if am == -1 {
		s = r
		t = c
		k = aR
		u = am
		goto a
	}
	ao = am
	ap = aS + ak<<2
	goto R
F:
	m.StepsLeft = b - 1
	cr = Fn9655(m, L, N, K)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		a1 = K
		a2 = L
		a3 = aq
		a4 = N
		a5 = 0
		goto f
	}
	aV = cr
	goto G
H:
	a6 = k
	goto e
J:
	cv = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = cv
	goto K
L:
	m.StepsLeft = b - 1
	Fn5083(m, ar, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cx = m.G1
	if cx == a0 {
		a1 = ar
		a2 = aX
		a3 = aY
		a4 = aZ
		a5 = a0
		goto f
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a7 = 2
	as = 0
	cK = m.G1
	if cK == a7 {
		goto S
	}
	g = a7
	d = i
	a8 = as
	a9 = as
T:
	cT = m.G1
	if cT == 2 {
		goto U
	}
	at = as
V:
	c0 = m.G1
	if c0 == 0 {
		goto W
	}
	v = a8
	l = a9
X:
	c1 = m.G1
	if c1 == 0 {
		goto Y
	}
	Q = g
	R = d
	aA = v
	S = l
Z:
	c8 = m.G1
	be = 0
	if base.B2i32(c8 == be)|base.B2i32(at == be) != 0 {
		goto aa
	}
	bf = aA
ab:
	x = Q
	y = R
	n = bf
	z = S
b:
	db = m.G1
	if db == 0 {
		goto ac
	}
	bg = x
	bh = y
	bi = n
	bj = z
ad:
	dc = m.G1
	if dc == 0 {
		goto ae
	}
	aB = bg
af:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(at == 1) != 0 {
		goto ag
	}
ah:
	dg = m.G1
	if dg == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = 1
	dq = m.G1
	if dq == br {
		aa = i
		ab = G
		ac = I
		ad = br
		goto d
	}
	U = bq
	goto r
S:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	cQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = cP
	d = cS
	a8 = cQ
	a9 = cR
	goto T
h:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bp
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bl
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bo
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 16
	bq = 0
	goto g
U:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	at = cZ
	goto V
W:
	ba = 2
	v = ba
	l = base.B2i32(d == ba)
	goto X
Y:
	if l != 0 {
		x = g
		y = d
		n = v
		z = l
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if c2 == 0 {
		bg = g
		bh = d
		bi = v
		bj = l
		goto ad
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
		goto aj
	}
	w = g
ak:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c3&32 == 0 {
		goto al
	}
	bd = 2
	c4 = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ax = *(*int32)(unsafe.Add(a, uint32(c4+w<<(uint(bd)%32))))
	if ax == -1 {
		x = w
		y = d
		n = bd
		z = ax
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	ay = ax
	az = c5
am:
	c6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c7 = *(*int32)(unsafe.Add(a, uint32(az+w<<2)))
	Q = c7 - ay
	R = c6
	aA = az
	S = ay
	goto Z
aj:
	av = g + au
	if av <= 0 {
		x = av
		y = d
		n = v
		z = l
		goto b
	}
	w = av
	goto ak
al:
	bb = 2
	bc = d + 36
	aw = *(*int32)(unsafe.Add(a, uint32(bc+w<<(uint(bb)%32))))
	if aw == -1 {
		x = w
		y = d
		n = bb
		z = aw
		goto b
	}
	ay = aw
	az = bc + au<<2
	goto am
aa:
	m.StepsLeft = b - 1
	c9 = Fn9655(m, R, S, Q)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		bl = Q
		bm = R
		bn = aA
		bo = S
		bp = 0
		goto h
	}
	bf = c9
	goto ab
ac:
	bq = n
	goto g
ae:
	dd = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = dd
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5083(m, aB, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	bk = 1
	df = m.G1
	if df == bk {
		bl = aB
		bm = bh
		bn = bi
		bo = bj
		bp = bk
		goto h
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = 0
	ds = m.G1
	if ds == 2 {
		goto an
	}
	h = 3
	e = i
	bs = aC
	bt = aC
ao:
	dB = m.G1
	if dB == 2 {
		goto ap
	}
	aD = aC
aq:
	dI = m.G1
	if dI == 0 {
		goto ar
	}
	A = bs
	o = bt
as:
	dJ = m.G1
	if dJ == 0 {
		goto at
	}
	W = h
	X = e
	aK = A
	Y = o
au:
	dQ = m.G1
	by = 0
	if base.B2i32(dQ == by)|base.B2i32(aD == by) != 0 {
		goto av
	}
	bz = aK
aw:
	C = W
	D = X
	p = bz
	E = Y
c:
	dT = m.G1
	if dT == 0 {
		goto ax
	}
	bA = C
	bB = D
	bC = p
	bD = E
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	aL = bA
aA:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aD == 1) != 0 {
		goto aB
	}
aC:
	dY = m.G1
	if dY == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		aa = i
		ab = G
		ac = U
		ad = 2
		goto d
	}
	aM = bK
	goto t
an:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	dy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = dx
	e = dA
	bs = dy
	bt = dz
	goto ao
j:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bJ
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bI
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bK = 0
	goto i
ap:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	aD = dH
	goto aq
ar:
	bu = 2
	A = bu
	o = base.B2i32(e == bu)
	goto as
at:
	if o != 0 {
		C = h
		D = e
		p = A
		E = o
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if dK == 0 {
		bA = h
		bB = e
		bC = A
		bD = o
		goto ay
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
		goto aE
	}
	B = h
aF:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dL&32 == 0 {
		goto aG
	}
	bx = 2
	dM = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aH = *(*int32)(unsafe.Add(a, uint32(dM+B<<(uint(bx)%32))))
	if aH == -1 {
		C = B
		D = e
		p = bx
		E = aH
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e+48)))
	aI = aH
	aJ = dN
aH:
	dO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	dP = *(*int32)(unsafe.Add(a, uint32(aJ+B<<2)))
	W = dP - aI
	X = dO
	aK = aJ
	Y = aI
	goto au
aE:
	aF = h + aE
	if aF <= 0 {
		C = aF
		D = e
		p = A
		E = o
		goto c
	}
	B = aF
	goto aF
aG:
	bv = 2
	bw = e + 36
	aG = *(*int32)(unsafe.Add(a, uint32(bw+B<<(uint(bv)%32))))
	if aG == -1 {
		C = B
		D = e
		p = bv
		E = aG
		goto c
	}
	aI = aG
	aJ = bw + aE<<2
	goto aH
av:
	m.StepsLeft = b - 1
	dR = Fn9655(m, X, Y, W)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bF = W
		bG = X
		bH = aK
		bI = Y
		bJ = 0
		goto j
	}
	bz = dR
	goto aw
ax:
	bK = p
	goto i
az:
	dV = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = dV
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5083(m, aL, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dX = m.G1
	if dX == bE {
		bF = aL
		bG = bB
		bH = bC
		bI = bD
		bJ = bE
		goto j
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn603(m, ag, G, U, aM, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		aa = aM
		ab = G
		ac = U
		ad = 3
		goto d
	}
	goto v
w:
	m.StepsLeft = b
	return 1
}
func Fn639(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, X, Y, Z, aa, ab, p, ac, ad, ae, i, q, r, af, ag, ah int32
	var ai, aj, ak, al, j, am, J, an, ao, f, ap, aq, g, ar, K, as int32
	var at, L, au, s, av, t, aw, k, ax, ay, az, aA, aB, d, aC, aD int32
	var aE, aF, aG, aH, u, l, v, n, w, N, aI, aJ, aK, aL, aM, aN int32
	var aO, x, aP, aQ, c, y, o, z, h, aR, O, A, aS, P, Q, aT int32
	var aU, B, aV, R, C, D, aW, aX, S, aY, aZ, T, U, V, W, a0 int32
	var a1, a2, a3, a4, a5, e, a6, a7, a8, a9, ba, E, F, G, bb, bc int32
	var bd, be, bf, bg, H, bh, bi, bj int32
	_ = aX
	I = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	i = l0
	q = l1
	r = I
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	j = I
g:
	am = m.G1
	J = 0
	if base.B2i32(am == J)|base.B2i32(j == J) != 0 {
		goto h
	}
	f = i
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	g = r
k:
	ar = m.G1
	if g != 0 {
		goto l
	}
	K = 1
m:
	if K != 0 {
		goto n
	}
	t = g
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(j == 2) != 0 {
		goto p
	}
q:
	ba = m.G1
	if ba == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = ac
	q = ae
	r = ad
	goto e
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = G
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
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
	j = al
	goto g
h:
	m.StepsLeft = b - 1
	an = Fn636(m, i)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		E = i
		F = r
		G = 0
		goto a
	}
	f = an
	goto i
j:
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	g = aq
	goto k
l:
	K = ar
	goto m
n:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	s = g
t:
	av = m.G1
	if av == 0 {
		goto u
	}
v:
	t = s
	goto o
s:
	m.StepsLeft = b - 1
	at = Fn10011(m, 25215094, 9)
	a = m.M
	b = m.StepsLeft
	L = 1
	au = m.G1
	if au == L {
		E = f
		F = g
		G = L
		goto a
	}
	s = at
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	goto v
p:
	k = 0
	ax = m.G1
	if ax == 2 {
		goto w
	}
	u = q
	l = t
	v = k
	n = 474
	w = f
	N = k
x:
	aI = m.G1
	if aI == 2 {
		goto y
	}
	x = k
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	o = u
	z = v
	h = N
B:
	aR = m.G1
	if o != 0 {
		goto C
	}
	O = 1
D:
	A = 0
	aS = m.G1
	if base.B2i32(aS == A)|base.B2i32(x == A) != 0 {
		goto E
	}
	P = A
F:
	if P != 0 {
		goto G
	}
	B = z
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	C = o
	D = l
J:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(x == 1) != 0 {
		goto K
	}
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
		E = f
		F = t
		G = 2
		goto a
	}
	goto q
w:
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
	u = aC
	l = aD
	v = aE
	n = aF
	w = aG
	N = aH
	goto x
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = W
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 24
	goto b
y:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = aO
	goto z
A:
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	o = base.B2i32(n == y)
	z = y
	h = c
	goto B
C:
	O = aR
	goto D
E:
	P = O
	goto F
G:
	Q = 0
	m.StepsLeft = b - 1
	aT = Fn8111(m, n, w, Q, -1)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		T = o
		U = l
		V = z
		W = Q
		goto c
	}
	B = aT
	goto H
I:
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = R
	C = h + 8
	D = R
	goto J
K:
	m.StepsLeft = b - 1
	aX = Fn11106(m, 5067, C, B, D)
	a = m.M
	b = m.StepsLeft
	S = 1
	aY = m.G1
	if aY == S {
		T = C
		U = D
		V = B
		W = S
		goto c
	}
	goto L
M:
	m.G0 = h + 32
	goto b
r:
	m.StepsLeft = b
	return f
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, L, N, O, P, d, Q, R, S, T, c, e, j, w, U int32
	var V, W, X, Y, Z, aa, k, ab, l, x, ac, ad, n, y, o, ae int32
	var z, A, af, ag, ah, ai, aj, p, ak, al, am, f, q, r, an, ao int32
	var ap, aq, ar, as, at, s, au, B, av, aw, t, ax, C, ay, az, D int32
	var E, aA, aB, aC, aD, aE, aF, u, aG, aH, aI, aJ, aK, v, aL, aM int32
	var g, aN, aO, F, aP, G, aQ, H, I, J, aR, aS, aT, aU, aV, aW int32
	var h, aX, aY, aZ int32
	i = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	c = l0
	e = l1
	j = l2
	w = i
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	k = i
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	l = w
	x = i
h:
	ac = m.G1
	if ac|l == 0 {
		goto i
	}
	o = l
j:
	ae = m.G1
	z = 0
	if base.B2i32(ae == z)|base.B2i32(k == z) != 0 {
		goto k
	}
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	v = o
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	g = c
p:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	G = g
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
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
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = Q
	e = R
	j = S
	w = T
	goto d
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = J
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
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
	k = aa
	goto f
g:
	l = base.B2i32(c <= 0)
	x = 1
	goto h
i:
	if c != 1 {
		goto t
	}
	n = 2
	y = x
u:
	if y != 0 {
		v = n
		goto n
	}
	o = n
	goto j
t:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = ad
	y = base.B2i32(c == 2)
	goto u
k:
	A = 2
	af = m.G1
	if af == A {
		goto v
	}
	f = c
	q = 1
	r = A
w:
	an = m.G1
	if an == 2 {
		goto x
	}
	s = 0
y:
	au = m.G1
	B = 0
	if base.B2i32(au == B)|base.B2i32(s == B) != 0 {
		goto z
	}
	t = f
A:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(s == 1) != 0 {
		goto B
	}
C:
	az = m.G1
	if az == 0 {
		goto D
	}
E:
	aJ = m.G1
	if aJ == 1 {
		H = c
		I = o
		J = 0
		goto a
	}
	goto l
v:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f = ak
	q = al
	r = am
	goto w
b:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = E
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
	goto E
x:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	s = at
	goto y
z:
	m.StepsLeft = b - 1
	av = Fn10865(m, f, q, r)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		D = f
		E = 0
		goto b
	}
	t = av
	goto A
B:
	m.StepsLeft = b - 1
	Fn5257(m, t)
	a = m.M
	b = m.StepsLeft
	C = 1
	ay = m.G1
	if ay == C {
		D = t
		E = C
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	g = aM
	goto p
q:
	m.StepsLeft = b - 1
	aO = Fn745(m, j, g, v)
	a = m.M
	b = m.StepsLeft
	F = 1
	aP = m.G1
	if aP == F {
		H = g
		I = v
		J = F
		goto a
	}
	G = aO
	goto r
s:
	m.StepsLeft = b
	return G
}
func Fn760(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aW, aX, aY, aZ, a0, ab, a1, a2, a3, n, aq, ar, a4, a5, a6 int32
	var a7, a8, a9, ba, E, bb, bc, as, ac, at, bd, be, bf, au, F, G int32
	var bg, av, H, bh, aw, ad, bi, bj, bk, bl, bm, o, bn, bo, bp, bq int32
	var br, c, p, e, ax, h, bs, bt, bu, bv, bw, bx, by, q, bz, r int32
	var bA, bB, ae, af, bC, ay, bD, bE, i, bF, az, bG, f, s, bH, bI int32
	var bJ, aA, bK, bL, aB, bM, ag, bN, bO, I, bP, bQ, bR, aC, aD, bS int32
	var t, J, K, bT, bU, bV, L, N, O, P, bW, bX, bY, bZ, b0, b1 int32
	var u, b2, b3, b4, Q, b5, aE, b6, R, b7, aF, b8, b9, ca, cb, cc int32
	var aG, cd, ce, S, aH, cf, cg, ch, ci, cj, ck, cl, aI, cm, cn, T int32
	var co, aJ, ah, cp, cq, j, cr, aK, cs, aL, ct, cu, cv, cw, cx, cy int32
	var aM, cz, cA, cB, aN, aO, cC, ai, cD, aj, cE, cF, cG, cH, cI, v int32
	var cJ, cK, cL, cM, cN, d, w, x, aP, k, cO, cP, cQ, cR, cS, cT int32
	var cU, y, cV, z, cW, cX, ak, al, cY, aQ, cZ, c0, l, c1, aR, c2 int32
	var g, A, c3, c4, c5, aS, c6, c7, aT, c8, am, c9, da, U, db, dc int32
	var dd, aU, aV, de, B, V, W, df, dg, dh, X, Y, Z, aa, di, dj int32
	var dk, dl, dm, dn, C, do, dp, dq, dr, an, ao, ds, dt, du, dv, dw int32
	var dx, ap, dy, dz, dA int32
	_, _ = bI, c4
	D = 0
	aW = m.G1
	if aW == 2 {
		goto i
	}
	n = l0
	aq = D
	ar = D
j:
	a4 = m.G1
	if a4 == 2 {
		goto k
	}
	E = D
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	au = D
	F = aq
	G = ar
n:
	bg = m.G1
	if bg == 0 {
		goto o
	}
	H = n
p:
	bh = m.G1
	aw = 0
	if base.B2i32(bh == aw)|base.B2i32(E == aw) != 0 {
		goto q
	}
	aE = H
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	R = aE
t:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(E == 1) != 0 {
		goto u
	}
	ai = R
v:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(E == 2) != 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 12
	a0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	n = a1
	aq = a3
	ar = a2
	goto j
e:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = ao
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = F
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
	m.StepsLeft = b
	return
k:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	E = ba
	goto l
m:
	bc = m.G0
	as = 16
	ac = bc - as
	m.G0 = ac
	m.StepsLeft = b - 1
	at = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = at
	bd = *(*int32)(unsafe.Add(a, uint32(at+28)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.G0 = ac + as
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	au = base.B2i32(1073741823 < uint32(n))
	F = be
	G = bf
	goto n
o:
	if au != 0 {
		R = n
		goto t
	}
	av = 1
	H = n<<(uint(av)%32) | av
	goto p
q:
	ad = 0
	bi = m.G1
	if bi == 2 {
		goto y
	}
	c = F
	p = G
	e = H
	ax = ad
	h = ad
z:
	bs = m.G1
	if bs == 2 {
		goto A
	}
	q = ad
B:
	bz = m.G1
	if bz != 0 {
		goto C
	}
	r = base.B2i32(c == 0)
D:
	bA = m.G1
	if bA == 0 {
		goto E
	}
	af = r
F:
	bC = m.G1
	ay = 0
	if base.B2i32(bC == ay)|base.B2i32(q == ay) != 0 {
		goto G
	}
	i = af
H:
	bF = m.G1
	if bF == 0 {
		goto I
	}
	f = c
	s = h
J:
	bH = m.G1
	if bH|s == 0 {
		goto K
	}
	bJ = m.G1
	if f != 0 {
		goto L
	}
	aA = 1
M:
	if aA != 0 {
		goto N
	}
	I = f
O:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(q == 2) != 0 {
		goto P
	}
	aC = I
Q:
	aD = aC
R:
	bS = m.G1
	if bS == 0 {
		goto S
	}
	t = aD
	J = i
	K = s
f:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(q == 3) != 0 {
		goto T
	}
U:
	bV = m.G1
	if bV == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b5 = m.G1
	if b5 == 1 {
		an = H
		ao = 0
		goto e
	}
	aE = Q
	goto r
y:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	br = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bn
	p = br
	e = bo
	ax = bp
	h = bq
	goto z
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = P
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = O
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	Q = 0
	goto a
A:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	q = by
	goto B
C:
	r = ax
	goto D
E:
	if r != 0 {
		t = c
		J = r
		K = h
		goto f
	}
	if c&3 != 0 {
		t = c
		J = r
		K = h
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ae = bB & 8
	if ae != 0 {
		t = c
		J = ae
		K = h
		goto f
	}
	af = ae
	goto F
G:
	m.StepsLeft = b - 1
	bD = Fn5128(m, c, 27874832)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		L = c
		N = af
		O = h
		P = 0
		goto b
	}
	i = bD
	goto H
I:
	az = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if p != 3249 {
		bG = *(*int32)(unsafe.Add(a, uint32(az+48)))
		f = bG
		s = base.B2i32(e != 2)
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(az+52))) = e
	Q = e
	goto a
K:
	if f == 0 {
		aD = f
		goto R
	}
	m.StepsLeft = b - 1
	bI = Fn10056(m, f, p)
	a = m.M
	b = m.StepsLeft
	Q = e
	goto a
L:
	aA = bJ
	goto M
N:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(q == 1) != 0 {
		goto W
	}
	ag = f
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
Z:
	I = ag
	goto O
W:
	m.StepsLeft = b - 1
	bL = Fn10048(m, 0)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bM = m.G1
	if bM == aB {
		L = f
		N = i
		O = s
		P = aB
		goto b
	}
	ag = bL
	goto X
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(bO+48))) = ag
	goto Z
P:
	m.StepsLeft = b - 1
	bQ = Fn10054(m, I, p, e)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		L = I
		N = i
		O = s
		P = 2
		goto b
	}
	aC = bQ
	goto Q
S:
	Q = e
	goto a
T:
	m.StepsLeft = b - 1
	Fn5226(m, t, 25196682, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		L = t
		N = J
		O = K
		P = 3
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return
u:
	aF = 0
	b8 = m.G1
	if b8 == 2 {
		goto aa
	}
	S = R
	aH = aF
ab:
	cf = m.G1
	if cf == 2 {
		goto ac
	}
	aI = aF
ad:
	cm = m.G1
	if cm == 0 {
		goto ae
	}
	T = aH
af:
	co = m.G1
	aJ = 0
	if base.B2i32(co == aJ)|base.B2i32(aI == aJ) != 0 {
		goto ag
	}
	j = T
ah:
	cr = m.G1
	if cr == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = 1
	cC = m.G1
	if cC == aO {
		an = R
		ao = aO
		goto e
	}
	ai = aN
	goto v
aa:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aG)))
	ce = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	S = cd
	aH = ce
	goto ab
aj:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = S
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = T
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	aN = 0
	goto h
ac:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aI = cl
	goto ad
ae:
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	T = cn
	goto af
ag:
	ah = 1
	m.StepsLeft = b - 1
	cp = Fn4221(m, T, ah, ah)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == ah {
		goto aj
	}
	j = cp
	goto ah
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if aK&16384 != 0 {
		goto ak
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = S
	aL = 1
al:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aL
	aN = j
	goto h
ak:
	*(*int32)(unsafe.Add(a, uint32(j))) = aK&-16744449 | 32768
	aL = S
	goto al
w:
	aj = 0
	cE = m.G1
	if cE == 2 {
		goto am
	}
	d = F
	w = G
	x = ai
	aP = aj
	k = aj
an:
	cO = m.G1
	if cO == 2 {
		goto ao
	}
	y = aj
ap:
	cV = m.G1
	if cV != 0 {
		goto aq
	}
	z = base.B2i32(d == 0)
ar:
	cW = m.G1
	if cW == 0 {
		goto as
	}
	al = z
at:
	cY = m.G1
	aQ = 0
	if base.B2i32(cY == aQ)|base.B2i32(y == aQ) != 0 {
		goto au
	}
	l = al
av:
	c1 = m.G1
	if c1 == 0 {
		goto aw
	}
	g = d
	A = k
ax:
	c3 = m.G1
	if c3|A == 0 {
		goto ay
	}
	c5 = m.G1
	if g != 0 {
		goto az
	}
	aS = 1
aA:
	if aS != 0 {
		goto aB
	}
	U = g
aC:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(y == 2) != 0 {
		goto aD
	}
	aU = U
aE:
	aV = aU
aF:
	de = m.G1
	if de == 0 {
		goto c
	}
	B = aV
	V = l
	W = A
g:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(y == 3) != 0 {
		goto aG
	}
aH:
	dh = m.G1
	if dh == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dr = m.G1
	if dr == 1 {
		an = ai
		ao = 2
		goto e
	}
	goto x
am:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 20
	cI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	cK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = cJ
	w = cN
	x = cK
	aP = cL
	k = cM
	goto an
d:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aa
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = Z
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	goto c
ao:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	y = cU
	goto ap
aq:
	z = aP
	goto ar
as:
	if z != 0 {
		B = d
		V = z
		W = k
		goto g
	}
	if d&3 != 0 {
		B = d
		V = z
		W = k
		goto g
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ak = cX & 8
	if ak != 0 {
		B = d
		V = ak
		W = k
		goto g
	}
	al = ak
	goto at
au:
	m.StepsLeft = b - 1
	cZ = Fn5128(m, d, 27874832)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		X = d
		Y = al
		Z = k
		aa = 0
		goto d
	}
	l = cZ
	goto av
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if w != 3249 {
		c2 = *(*int32)(unsafe.Add(a, uint32(aR+48)))
		g = c2
		A = base.B2i32(x != 2)
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aR+52))) = x
	goto c
ay:
	if g == 0 {
		aV = g
		goto aF
	}
	m.StepsLeft = b - 1
	c4 = Fn10056(m, g, w)
	a = m.M
	b = m.StepsLeft
	goto c
az:
	aS = c5
	goto aA
aB:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(y == 1) != 0 {
		goto aJ
	}
	am = g
aK:
	c9 = m.G1
	if c9 == 0 {
		goto aL
	}
aM:
	U = am
	goto aC
aJ:
	m.StepsLeft = b - 1
	c7 = Fn10048(m, 0)
	a = m.M
	b = m.StepsLeft
	aT = 1
	c8 = m.G1
	if c8 == aT {
		X = g
		Y = l
		Z = A
		aa = aT
		goto d
	}
	am = c7
	goto aK
aL:
	da = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*int32)(unsafe.Add(a, uint32(da+48))) = am
	goto aM
aD:
	m.StepsLeft = b - 1
	dc = Fn10054(m, U, w, x)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		X = U
		Y = l
		Z = A
		aa = 2
		goto d
	}
	aU = dc
	goto aE
aG:
	m.StepsLeft = b - 1
	Fn5226(m, B, 25196682, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		X = B
		Y = V
		Z = W
		aa = 3
		goto d
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn888(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, u, v, w, x, f, y, z, A, c, l, n, B, C, D int32
	var E, F, G, H, o, I, J, p, d, g, K, q, r, L, h, i int32
	var N, s, O, P, j, Q, R, S, T, U, V, W, X, k, Y, Z int32
	var aa int32
	e = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	c = l0
	l = e
	n = e
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	o = e
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	d = l
	g = n
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	h = c
	i = g
i:
	N = m.G1
	s = 0
	if base.B2i32(N == s)|base.B2i32(o == s) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	j = i
a:
	Q = m.G1
	if Q == 0 {
		goto m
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
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = y
	l = A
	n = z
	goto c
n:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 12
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
	J = m.G0
	p = J - 16
	m.G0 = p
	d = p
	g = base.B2i32(360 < uint32(c))
	goto g
h:
	if g != 0 {
		goto o
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[8]))))
	if q != 0 {
		j = q + 28483755
		goto a
	}
o:
	r = 28483956
	if c < 128 {
		j = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	h = L
	i = r
	goto i
j:
	m.StepsLeft = b - 1
	Fn5083(m, h, 25296132, d)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto n
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	m.G0 = d + 16
	m.StepsLeft = b
	return R
}
func Fn1006(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, z, A, B, C, D, d, E, F, G, H, I, h, o, p, q int32
	var r, J, K, L, N, O, P, Q, s, R, S, t, u, v, e, i int32
	var j, f, T, U, k, l, V, w, W, X, x, Y, Z, y, n, aa int32
	var ab, ac, ad, ae, af, ag, g, ah, ai, aj int32
	c = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	h = l0
	o = c
	p = c
	q = c
	r = c
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	s = c
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	e = o
	i = p
	j = q
	f = r
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	k = i
	l = j
i:
	V = m.G1
	w = 0
	if base.B2i32(V == w)|base.B2i32(s == w) != 0 {
		goto j
	}
	x = h
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	y = e
m:
	n = y
a:
	aa = m.G1
	if aa == 0 {
		goto n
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
	h = E
	o = I
	p = F
	q = G
	r = H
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
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 20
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
	s = Q
	goto e
f:
	S = m.G0
	t = S - 16
	m.G0 = t
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = 0
	e = v
	i = u
	j = base.B2i32(u == v)
	f = t
	goto g
h:
	if j != 0 {
		n = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = U
	l = f + 12
	goto i
j:
	m.StepsLeft = b - 1
	W = Fn9448(m, k, h, l)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto o
	}
	x = W
	goto k
l:
	if x == 0 {
		n = e
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = Z
	goto m
n:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
}
func Fn1009(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ap, aq, ar, as, at, O, au, av, s, t, aw, ax, ay, az, aA int32
	var aB, aC, l, aD, P, u, aE, aF, aG, aH, aI, Q, aJ, aK, v, R int32
	var aL, aM, aN, aO, aP, aQ, aR, e, aS, aT, f, aU, S, aV, T, U int32
	var aW, aX, c, aY, V, aZ, a0, w, x, a1, W, a2, a3, n, X, a4 int32
	var y, a5, a6, a7, o, a8, a9, ba, bb, bc, z, bd, be, bf, bg, bh int32
	var bi, Y, Z, bj, g, h, i, bk, bl, bm, bn, bo, bp, aa, bq, br int32
	var bs, ab, bt, d, bu, ac, A, bv, bw, j, bx, ad, by, B, bz, bA int32
	var bB, bC, bD, p, bE, bF, bG, bH, k, C, D, E, bI, bJ, bK, bL int32
	var bM, bN, bO, F, bP, bQ, ae, af, G, bR, ag, bS, bT, ah, bU, bV int32
	var q, bW, bX, ai, bY, aj, bZ, ak, al, b0, b1, b2, b3, b4, b5, r int32
	var b6, b7, b8, am, an, b9, H, ca, I, cb, cc, cd, ce, J, K, L int32
	var cf, cg, ch, ci, cj, ck, ao, cl, cm, cn int32
	_ = cc
	N = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	s = l0
	t = N
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	l = N
j:
	aD = m.G1
	P = 0
	if base.B2i32(aD == P)|base.B2i32(l == P) != 0 {
		goto k
	}
	d = t
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	A = s
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	j = A
p:
	bx = m.G1
	if j != 0 {
		goto q
	}
	ad = 1
r:
	if ad != 0 {
		goto s
	}
	I = j
t:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
c:
	ce = m.G1
	if ce == 0 {
		goto v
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
	O = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	av = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s = au
	t = av
	goto h
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = L
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = K
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 8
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
	l = aC
	goto j
k:
	u = 0
	aE = m.G1
	if aE == 2 {
		goto w
	}
	v = u
	R = u
x:
	aL = m.G1
	if aL == 2 {
		goto y
	}
	e = u
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	f = R
B:
	aU = m.G1
	if f != 0 {
		goto C
	}
	S = 1
D:
	if S != 0 {
		goto E
	}
	Z = f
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
		J = s
		K = t
		L = 0
		goto b
	}
	d = ab
	goto l
w:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	v = aK
	R = aJ
	goto x
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = i
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = h
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = g
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	ab = 0
	goto d
y:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e = aR
	goto z
A:
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	f = aT
	goto B
C:
	S = aU
	goto D
E:
	aV = m.G1
	T = 0
	if base.B2i32(aV == T)|base.B2i32(e == T) != 0 {
		goto H
	}
	c = f
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	x = v
K:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	y = x
O:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
	o = y
Q:
	a8 = m.G1
	if a8 == 0 {
		goto R
	}
S:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
	z = o
U:
	bd = m.G1
	if bd == 0 {
		goto V
	}
W:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	bh = m.G1
	if bh != 0 {
		goto Z
	}
	bi = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = bi
aa:
	Z = Y
	goto F
H:
	U = 0
	m.StepsLeft = b - 1
	aW = Fn5659(m, U, 24, 25647132)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		g = v
		h = f
		i = U
		goto a
	}
	c = aW
	goto I
J:
	V = c + 20
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aZ&1 == 0 {
		goto ab
	}
	w = V
ac:
	*(*int32)(unsafe.Add(a, _consts[9])) = w
	x = w
	goto K
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(V)))
	w = a0
	goto ac
L:
	m.StepsLeft = b - 1
	Fn5765(m, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	a2 = m.G1
	if a2 == W {
		g = x
		h = c
		i = W
		goto a
	}
	goto M
N:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = X
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a4
	y = n
	goto O
P:
	m.StepsLeft = b - 1
	a6 = Fn9437(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		g = y
		h = c
		i = 2
		goto a
	}
	o = a6
	goto Q
R:
	a9 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = o
	goto S
T:
	m.StepsLeft = b - 1
	bb = Fn9439(m)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = o
		h = c
		i = 3
		goto a
	}
	z = bb
	goto U
V:
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = z
	goto W
X:
	m.StepsLeft = b - 1
	Fn5664(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = z
		h = c
		i = 4
		goto a
	}
	goto Y
Z:
	Y = c
	goto aa
G:
	ab = Z
	goto d
m:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
	A = base.B2i32(0 < ac)
	goto n
o:
	if A != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = bw
	goto p
q:
	ad = bx
	goto r
s:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 1) != 0 {
		goto ad
	}
	H = j
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
ag:
	I = H
	goto t
ad:
	B = 0
	bz = m.G1
	if bz == 2 {
		goto ah
	}
	k = B
	C = 4194304
	D = 732
	E = d
ai:
	bI = m.G1
	if bI == 2 {
		goto aj
	}
	F = B
ak:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto al
	}
	ae = base.B2i32(k&-3 == 0)
am:
	if ae != 0 {
		goto an
	}
	af = 1
ao:
	G = 0
	bR = m.G1
	if base.B2i32(bR == G)|base.B2i32(F == G) != 0 {
		goto ap
	}
	ag = G
aq:
	if ag != 0 {
		goto ar
	}
	ah = k
as:
	bU = m.G1
	if bU == 0 {
		goto at
	}
	q = ah
au:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(F == 1) != 0 {
		goto av
	}
	aj = q
aw:
	bZ = m.G1
	if bZ == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = 1
	b9 = m.G1
	if b9 == an {
		J = j
		K = d
		L = an
		goto b
	}
	H = am
	goto ae
ah:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	k = bE
	C = bF
	D = bG
	E = bH
	goto ai
f:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = al
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	am = 0
	goto e
aj:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	F = bO
	goto ak
al:
	ae = B
	goto am
an:
	af = bP
	goto ao
ap:
	ag = af
	goto aq
ar:
	m.StepsLeft = b - 1
	bS = Fn5128(m, k, 27874832)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ak = k
		al = 0
		goto f
	}
	ah = bS
	goto as
at:
	bV = *(*int32)(unsafe.Add(a, _consts[11]))
	q = bV
	goto au
av:
	m.StepsLeft = b - 1
	bX = Fn11545(m, q, C, D, E, 10)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bY = m.G1
	if bY == ai {
		ak = q
		al = ai
		goto f
	}
	aj = bX
	goto aw
ax:
	am = aj
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	goto ag
u:
	m.StepsLeft = b - 1
	cc = Fn11537(m, I)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		J = I
		K = d
		L = 2
		goto b
	}
	goto c
v:
	m.StepsLeft = b
	return 2
}
func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, y, z, A, B, C, c, D, E, F, G, H, I, j, e, k int32
	var g, r, s, J, K, L, N, O, P, Q, t, R, S, l, u, f int32
	var n, v, T, U, o, V, W, X, h, p, Y, w, Z, x, aa, q int32
	var ab, ac, ad, ae, af, ag, ah, ai, d, aj, ak, al int32
	i = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	j = l0
	e = l1
	k = l2
	g = l3
	r = i
	s = i
b:
	J = m.G1
	if J == 2 {
		goto c
	}
	t = i
d:
	R = m.G1
	S = m.G1
	if S != 0 {
		goto e
	}
	l = base.B2i32(j == e)
f:
	if l != 0 {
		goto g
	}
	u = 1
h:
	if u != 0 {
		goto i
	}
j:
	ac = m.G1
	if ac == 0 {
		goto k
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
	j = D
	e = E
	k = F
	g = G
	r = I
	s = H
	goto b
l:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 24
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
	t = Q
	goto d
e:
	l = s
	goto f
g:
	u = R
	goto h
i:
	f = j
	n = r
	v = l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = m.G1
	if T == 0 {
		goto n
	}
	o = v
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	h = n
	p = o
q:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)|base.B2i32(t == w) != 0 {
		goto r
	}
s:
	x = h
t:
	aa = m.G1
	if aa == 0 {
		goto u
	}
v:
	goto j
n:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	o = base.B2i32(U == 0)
	goto o
p:
	if o != 0 {
		x = n
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	h = X
	p = W
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32))(m, f, p)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto l
	}
	goto s
u:
	q = f + k
	ab = base.B2i32(e != q)
	if e != q {
		f = q
		n = x
		v = ab
		goto m
	}
	goto v
k:
	m.StepsLeft = b
	return 0
}
func Fn1054(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, A, B, C, D, f, E, F, G, g, c, o, H, I, J int32
	var K, L, N, O, h, P, p, i, q, r, Q, s, d, j, R, t int32
	var S, T, e, U, u, v, k, V, W, w, X, x, y, Y, Z, aa int32
	var ab, ac, ad, l, ae, af, ag int32
	_ = W
	n = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	g = l0
	c = l1
	o = n
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	h = n
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	d = g
	j = o
h:
	R = m.G1
	t = 0
	if base.B2i32(R == t)|base.B2i32(h == t) != 0 {
		goto i
	}
	e = j
j:
	U = m.G1
	if U == 0 {
		goto k
	}
	k = e
l:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = E
	c = G
	o = F
	goto d
b:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = y
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 12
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
	h = O
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p&31 != 26 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>10)&124)+uint32(_consts[12])))
	q = 0
	r = base.B2i32(i&1 == q)
	if r == q {
		goto n
	}
	m.StepsLeft = b - 1
	Q = Fn10019(m, i)
	a = m.M
	b = m.StepsLeft
	s = Q
o:
	d = s
	j = r
	goto h
n:
	s = i<<8 | 14
	goto o
i:
	m.StepsLeft = b - 1
	S = Fn6035(m, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		x = j
		y = 0
		goto b
	}
	e = S
	goto j
k:
	u = 2
	if e == u {
		goto p
	}
	v = e | 1 + u
q:
	k = v
	goto l
p:
	v = 3
	goto q
m:
	m.StepsLeft = b - 1
	W = Fn6051(m, c, d, k)
	a = m.M
	b = m.StepsLeft
	w = 1
	X = m.G1
	if X == w {
		x = k
		y = w
		goto b
	}
	goto a
	goto a
}
func Fn1075(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, y, z, A, B, d, C, D, E, F, h, e, q, r, G int32
	var H, I, J, K, L, N, s, O, P, c, Q, t, i, u, j, R int32
	var v, k, S, l, T, n, o, p, U, w, V, W, X, Y, Z, aa int32
	var ab, ac, f, ad, ae, af int32
	g = 0
	x = m.G1
	if x == 2 {
		goto a
	}
	h = l0
	e = l1
	q = g
	r = g
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	s = g
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	n = e
	o = q
	p = r
f:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(s == w) != 0 {
		goto g
	}
h:
	W = m.G1
	if W == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 16
	B = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = C
	e = D
	q = F
	r = E
	goto b
k:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 16
	m.StepsLeft = b
	return
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	s = N
	goto d
e:
	P = m.G0
	c = P - 16
	m.G0 = c
	Q = 34
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
	t = c + 15
	if e != 0 {
		goto l
	}
	k = t
m:
	S = 120
	*(*uint8)(unsafe.Add(a, uint32(k-1))) = uint8(S)
	l = k - 3
	T = 12322
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(T)
	n = l
	o = c
	p = c - l + 16
	goto f
l:
	i = e
	u = t
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = u - 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(R)
	v = int32(uint32(i) >> 4)
	if v != 0 {
		i = v
		u = j
		goto n
	}
	k = j
	goto m
g:
	m.StepsLeft = b - 1
	Fn1072(m, h, n, p)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto k
	}
	goto h
i:
	m.G0 = o + 16
	goto j
}
func Fn1158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, D, E, F, G, e, H, I, J, f, c, q, K, L, N int32
	var O, P, Q, R, r, S, T, s, t, u, v, U, g, V, h, W int32
	var X, Y, i, Z, w, d, x, aa, ab, j, ac, y, ad, ae, k, z int32
	var A, l, af, ag, B, n, ah, ai, aj, ak, al, am, an, o, ao, ap int32
	var aq int32
	p = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	f = l0
	c = l1
	q = p
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	r = p
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	h = q
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	i = h
j:
	Z = m.G1
	if i != 0 {
		goto k
	}
	w = 1
l:
	if w != 0 {
		goto m
	}
	l = c
n:
	af = m.G1
	if af == 0 {
		goto o
	}
	B = l
p:
	n = B
a:
	ah = m.G1
	if ah == 0 {
		goto q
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
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = H
	c = I
	q = J
	goto d
r:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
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
	r = R
	goto f
g:
	T = m.G0
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	if s != 0 {
		g = s
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(T-16)+12)) = t
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if v == u {
		g = u
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(v+12)))
	g = U
b:
	V = *(*int32)(unsafe.Add(a, uint32(g+312)))
	h = base.B2i32(V&-3 == 0)
	goto h
i:
	if h != 0 {
		n = c
		goto a
	}
	if c == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&32512 != 256 {
		n = c
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i = base.B2i32(Y == 0)
	goto j
s:
	m.StepsLeft = b
	return 0
k:
	w = Z
	goto l
m:
	d = c
	x = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = m.G1
	if aa == 0 {
		goto u
	}
	j = x
v:
	ac = m.G1
	y = 0
	if base.B2i32(ac == y)|base.B2i32(r == y) != 0 {
		goto w
	}
x:
	ae = m.G1
	if ae == 0 {
		goto y
	}
	A = d
z:
	l = A
	goto n
u:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	j = ab
	goto v
w:
	m.StepsLeft = b - 1
	Fn1159(m, f, j)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto r
	}
	goto x
y:
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	z = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if z != 0 {
		d = k
		x = z
		goto t
	}
	A = k
	goto z
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+24))
	B = ag
	goto p
q:
	m.StepsLeft = b
	return n
}
func Fn1187(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, r, s, t, u, f, v, w, b, c, x, y, z, A, B, C int32
	var D, g, E, F, G, h, e, i, j, k, H, l, I, J, n, o int32
	var K, L, N, O, P, Q, R, S, T, p, U, V, W int32
	q = m.G1
	if q == 2 {
		goto a
	}
	b = l0
	c = l1
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	g = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(g == n) != 0 {
		goto g
	}
h:
	L = m.G1
	if L == 0 {
		goto i
	}
j:
	m.StepsLeft = d
	return
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = v
	c = w
	goto b
k:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 8
	m.StepsLeft = d
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+224))
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = F&-134219721 | G&134219720
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if i == 0 {
		goto l
	}
	k = i
m:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
n:
	if h <= 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	l = H
p:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	goto f
l:
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == 0 {
		goto n
	}
	k = j
	goto m
o:
	l = 0
	goto p
g:
	o = 1
	m.StepsLeft = d - 1
	Fn1164(m, b, o)
	a = m.M
	d = m.StepsLeft
	K = m.G1
	if K == o {
		goto k
	}
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	goto j
}
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, q, r, s, t, u, f, v, w, x, y, d, i, e, k, z int32
	var A, B, C, D, E, F, l, G, H, g, I, n, J, K, b, L int32
	var o, N, O, P, Q, R, S, T, U, h, V, W, X int32
	var p, Y, Z int64
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	i = l1
	e = l2
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = g
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = v
	i = w
	e = x
	k = y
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
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = c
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
	H = *(*int32)(unsafe.Add(a, uint32(d)+204))
	g = H
	goto f
g:
	m.StepsLeft = c - 1
	J = Fn7427(m, g, 80, 32, 4)
	a = m.M
	c = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	b = J
	goto h
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = p
	*(*int64)(unsafe.Add(a, uint32(b+12))) = p
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 20480
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	o = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = o + 1
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N&32767 | O<<15
	m.StepsLeft = c
	return b
}
func Fn1202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, q, r, s, t, u, f, v, w, x, y, d, i, e, k, z int32
	var A, B, C, D, E, F, l, G, H, g, I, n, J, K, b, L int32
	var o, N, O, P, Q, R, S, T, U, h, V, W, X int32
	var p, Y, Z int64
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	i = l1
	e = l2
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = g
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = v
	i = w
	e = x
	k = y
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
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = c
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
	H = *(*int32)(unsafe.Add(a, uint32(d)+204))
	g = H
	goto f
g:
	m.StepsLeft = c - 1
	J = Fn7427(m, g, 38, 32, 4)
	a = m.M
	c = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	b = J
	goto h
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = p
	*(*int64)(unsafe.Add(a, uint32(b+12))) = p
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 9728
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	o = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = o + 1
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N&32767 | O<<15
	m.StepsLeft = c
	return b
}
func Fn1206(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, D, E, F, G, H, l, I, J, c, n, K, L, N, O, P int32
	var Q, R, h, S, o, d, p, T, U, i, e, V, q, W, X, j int32
	var Y, Z, r, aa, s, ab, t, ac, ad, ae, af, ag, u, ah, ai, k int32
	var f, aj, ak, al, am, an, ao, ap, v, aq, ar, w, as, x, at, au int32
	var av, aw, ax, ay, az, aA, y, aB, aC, aD, z, aE, aF, A, B, aG int32
	var aH, aI, aJ, aK, aL, C, aM, aN, aO int32
	g = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	n = g
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	h = g
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	d = n
	p = g
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	e = d
i:
	V = m.G1
	q = 0
	if base.B2i32(V == q)|base.B2i32(h == q) != 0 {
		goto j
	}
k:
	X = m.G1
	if X == 0 {
		goto l
	}
	j = e
m:
	Y = m.G1
	if Y == 0 {
		goto n
	}
o:
	r = j
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
	s = r
r:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	m.StepsLeft = b
	return
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = I
	n = J
	goto c
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = B
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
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
	h = R
	goto e
f:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	d = o & 16384
	p = o
	goto g
h:
	if d != 0 {
		j = d
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+92))
	i = int32(uint32(U) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = i
	if p&256 == 0 {
		r = i
		goto p
	}
	e = i
	goto i
j:
	m.StepsLeft = b - 1
	Fn7818(m, c, e, 25355016, 697)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		A = e
		B = 0
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return
n:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if Z != 0 {
		s = j
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 2
	goto o
q:
	m.StepsLeft = b
	return
s:
	t = 0
	ac = m.G1
	if ac == 2 {
		goto v
	}
	k = 25236879
	f = t
w:
	aj = m.G1
	if aj == 2 {
		goto x
	}
	v = t
y:
	aq = m.G1
	if aq == 0 {
		goto z
	}
A:
	as = m.G1
	x = 0
	if base.B2i32(as == x)|base.B2i32(v == x) != 0 {
		goto B
	}
C:
	au = m.G1
	if au == 0 {
		goto D
	}
E:
	z = 1
	aE = m.G1
	if aE == z {
		A = s
		B = z
		goto a
	}
	goto t
v:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = ah
	f = ai
	goto w
F:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 8
	goto E
x:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	v = ap
	goto y
z:
	ar = m.G0
	w = ar - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = f
	goto A
B:
	m.StepsLeft = b - 1
	Fn5111(m, k, f)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn5114(m)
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
func Fn1212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, r, s, t, u, v, f, w, x, y, z, d, i, e, k, A int32
	var B, C, D, E, F, G, l, H, I, g, J, n, K, L, b, N int32
	var o, p, O, P, Q, R, S, T, U, V, h, W, X, Y int32
	var q, Z, aa int64
	j = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	d = l0
	i = l1
	e = l2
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
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = w
	i = x
	e = y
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
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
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
	I = *(*int32)(unsafe.Add(a, uint32(d)+204))
	g = I
	goto f
g:
	m.StepsLeft = c - 1
	K = Fn7427(m, g, 43, 36, 4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	Z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aa
	o = *(*int32)(unsafe.Add(a, uint32(d)+208))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = o + p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O&32767 | P<<15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	m.StepsLeft = c
	return b
}
func Fn1234(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, D, E, F, G, H, l, I, J, c, d, K, L, N, O, P int32
	var Q, R, i, S, n, o, p, T, U, j, e, V, q, W, X, f int32
	var Y, Z, r, aa, s, ab, t, ac, ad, ae, af, ag, u, ah, ai, k int32
	var g, aj, ak, al, am, an, ao, ap, v, aq, ar, w, as, x, at, au int32
	var av, aw, ax, ay, az, aA, y, aB, aC, aD, z, aE, aF, A, B, aG int32
	var aH, aI, aJ, aK, aL, C, aM, aN, aO int32
	h = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	i = h
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	o = h
	p = h
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	e = d
i:
	V = m.G1
	q = 0
	if base.B2i32(V == q)|base.B2i32(i == q) != 0 {
		goto j
	}
k:
	X = m.G1
	if X == 0 {
		goto l
	}
	f = e
m:
	Y = m.G1
	if Y == 0 {
		goto n
	}
o:
	r = f
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
	s = r
r:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	m.StepsLeft = b
	return
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = I
	d = J
	goto c
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = B
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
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
	i = R
	goto e
f:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	o = n & 16384
	p = n
	goto g
h:
	if o != 0 {
		f = d
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+92))
	j = U<<1 | d
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = j
	if p&256 == 0 {
		r = j
		goto p
	}
	e = j
	goto i
j:
	m.StepsLeft = b - 1
	Fn7818(m, c, e, 25356892, 694)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		A = e
		B = 0
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return
n:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if Z != 0 {
		s = f
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	goto o
q:
	m.StepsLeft = b
	return
s:
	t = 0
	ac = m.G1
	if ac == 2 {
		goto v
	}
	k = 25236879
	g = t
w:
	aj = m.G1
	if aj == 2 {
		goto x
	}
	v = t
y:
	aq = m.G1
	if aq == 0 {
		goto z
	}
A:
	as = m.G1
	x = 0
	if base.B2i32(as == x)|base.B2i32(v == x) != 0 {
		goto B
	}
C:
	au = m.G1
	if au == 0 {
		goto D
	}
E:
	z = 1
	aE = m.G1
	if aE == z {
		A = s
		B = z
		goto a
	}
	goto t
v:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = ah
	g = ai
	goto w
F:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 8
	goto E
x:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	v = ap
	goto y
z:
	ar = m.G0
	w = ar - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	goto A
B:
	m.StepsLeft = b - 1
	Fn5111(m, k, g)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn5114(m)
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
func Fn1242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, r, s, t, u, v, f, w, x, y, z, d, i, e, k, A int32
	var B, C, D, E, F, G, l, H, I, g, J, n, o, K, L, b int32
	var N, p, O, P, Q, R, S, T, U, V, h, W, X, Y int32
	var q, Z, aa int64
	j = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	d = l0
	i = l1
	e = l2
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
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = w
	i = x
	e = y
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
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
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
	I = *(*int32)(unsafe.Add(a, uint32(d)+204))
	g = I
	goto f
g:
	o = 1
	m.StepsLeft = c - 1
	K = Fn7427(m, g, o, 36, 4)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == o {
		goto j
	}
	b = K
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	Z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = p + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O&32767 | P<<15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	m.StepsLeft = c
	return b
}
func Fn1248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, q, r, s, t, u, e, v, w, x, y, d, h, i, k, z int32
	var A, B, C, D, E, F, l, G, H, f, I, n, J, K, b, L int32
	var N, o, O, P, Q, R, S, T, g, U, V, W int32
	var p, X, Y int64
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	h = l1
	i = l2
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	f = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = f
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
	d = v
	h = w
	i = x
	k = y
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
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 16
	m.StepsLeft = c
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
	H = *(*int32)(unsafe.Add(a, uint32(d)+204))
	f = H
	goto f
g:
	m.StepsLeft = c - 1
	J = Fn7427(m, f, 72, 36, 4)
	a = m.M
	c = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	b = J
	goto h
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = p
	*(*int64)(unsafe.Add(a, uint32(b+12))) = p
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18432
	X = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N & 32767
	o = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = o + 1
	m.StepsLeft = c
	return b
}
func Fn1268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, q, r, s, t, u, f, v, w, x, y, d, i, e, k, z int32
	var A, B, C, D, E, F, l, G, H, g, I, n, J, K, b, L int32
	var o, N, O, P, Q, R, S, T, U, h, V, W, X int32
	var p, Y, Z int64
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	i = l1
	e = l2
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = g
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = v
	i = w
	e = x
	k = y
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
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = c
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
	H = *(*int32)(unsafe.Add(a, uint32(d)+204))
	g = H
	goto f
g:
	m.StepsLeft = c - 1
	J = Fn7427(m, g, 73, 32, 4)
	a = m.M
	c = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	b = J
	goto h
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = p
	*(*int64)(unsafe.Add(a, uint32(b+12))) = p
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18688
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	o = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = o + 1
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N&32767 | O<<15
	m.StepsLeft = c
	return b
}
func Fn1292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, q, r, s, t, u, f, v, w, x, y, d, i, e, k, z int32
	var A, B, C, D, E, F, l, G, H, g, I, n, J, K, b, L int32
	var o, N, O, P, Q, R, S, T, U, h, V, W, X int32
	var p, Y, Z int64
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	i = l1
	e = l2
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = g
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = v
	i = w
	e = x
	k = y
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
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = c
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
	H = *(*int32)(unsafe.Add(a, uint32(d)+204))
	g = H
	goto f
g:
	m.StepsLeft = c - 1
	J = Fn7427(m, g, 45, 32, 4)
	a = m.M
	c = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	b = J
	goto h
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = p
	*(*int64)(unsafe.Add(a, uint32(b+12))) = p
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11520
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	o = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = o + 1
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N&32767 | O<<15
	m.StepsLeft = c
	return b
}
func Fn1553(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, N, O, P, Q, R, u, S, T, d, v, U, V, W, X, Y int32
	var Z, aa, e, ab, ac, c, ad, w, ae, x, af, ag, k, ah, f, ai int32
	var l, aj, ak, al, am, an, g, ao, ap, aq, ar, h, n, o, p, as int32
	var at, au, av, aw, ax, ay, az, y, z, aA, aB, A, aC, aD, aE, aF int32
	var aG, aH, aI, i, aJ, aK, aL, B, C, aM, j, aN, aO, D, E, aP int32
	var F, aQ, aR, aS, aT, aU, aV, aW, G, aX, aY, aZ, a0, a1, a2, a3 int32
	var H, a4, a5, q, a6, I, J, a7, a8, a9, ba, bb, bc, bd, K, be int32
	var bf, bg, bh, bi, bj, bk, bl, r, s, bm, bn, bo, bp, bq, br, L int32
	var bs, bt, bu int32
	t = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	d = l0
	v = t
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	e = t
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	c = v
h:
	ad = m.G1
	if c != 0 {
		goto i
	}
	w = 1
j:
	if w != 0 {
		goto k
	}
	f = c
l:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	j = f
n:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto o
	}
	D = base.B2i32(j != 2)
p:
	if D != 0 {
		goto q
	}
	E = 1
r:
	if E != 0 {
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
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = S
	v = T
	goto d
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = s
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = r
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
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
	e = aa
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, _consts[17]))
	c = ac
	goto h
i:
	w = ad
	goto j
k:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(e == x) != 0 {
		goto v
	}
	k = c
w:
	ah = m.G1
	if ah == 0 {
		goto x
	}
y:
	f = k
	goto l
v:
	m.StepsLeft = b - 1
	af = Fn10011(m, 25297834, 4)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		r = c
		s = 0
		goto a
	}
	k = af
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[17])) = k
	goto y
m:
	l = 0
	aj = m.G1
	if aj == 2 {
		goto z
	}
	h = d
	n = f
	o = l
	p = l
A:
	as = m.G1
	at = m.G1
	if at == 2 {
		goto B
	}
	y = l
C:
	if base.B2i32(as == 0)|base.B2i32(y == 0) != 0 {
		goto D
	}
	A = h
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = 1
	aM = m.G1
	if aM == C {
		r = f
		s = C
		goto a
	}
	j = B
	goto n
z:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ao
	n = ap
	o = aq
	p = ar
	goto A
G:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	B = 0
	goto b
B:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	y = az
	goto C
D:
	z = 1
	m.StepsLeft = b - 1
	aA = Fn10932(m, h, n, o, p, z)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == z {
		goto G
	}
	A = aA
	goto E
F:
	B = A
	goto b
o:
	D = d
	goto p
q:
	E = aN
	goto r
s:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	goto t
H:
	F = 0
	aQ = m.G1
	if aQ == 2 {
		goto K
	}
	G = F
L:
	aX = m.G1
	if aX == 2 {
		goto M
	}
	H = F
N:
	a4 = m.G1
	if a4 == 0 {
		goto O
	}
	q = G
P:
	a6 = m.G1
	I = 0
	if base.B2i32(a6 == I)|base.B2i32(H == I) != 0 {
		goto Q
	}
R:
	a8 = m.G1
	if a8 == 0 {
		goto S
	}
T:
	bj = m.G1
	if bj == 1 {
		r = j
		s = 2
		goto a
	}
	goto I
K:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	G = aW
	goto L
U:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = J
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + K
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = q
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + K
	goto T
M:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	H = a3
	goto N
O:
	a5 = *(*int32)(unsafe.Add(a, _consts[18]))
	q = a5
	goto P
Q:
	J = 0
	m.StepsLeft = b - 1
	Fn5083(m, q, 25293205, J)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return j
}
func Fn1554(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, N, O, P, Q, R, u, S, T, d, v, U, V, W, X, Y int32
	var Z, aa, e, ab, ac, c, ad, w, ae, x, af, ag, k, ah, f, ai int32
	var l, aj, ak, al, am, an, g, ao, ap, aq, ar, h, n, o, p, as int32
	var at, au, av, aw, ax, ay, az, y, z, aA, aB, A, aC, aD, aE, aF int32
	var aG, aH, aI, i, aJ, aK, aL, B, C, aM, j, aN, aO, D, E, aP int32
	var F, aQ, aR, aS, aT, aU, aV, aW, G, aX, aY, aZ, a0, a1, a2, a3 int32
	var H, a4, a5, q, a6, I, J, a7, a8, a9, ba, bb, bc, bd, K, be int32
	var bf, bg, bh, bi, bj, bk, bl, r, s, bm, bn, bo, bp, bq, br, L int32
	var bs, bt, bu int32
	t = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	d = l0
	v = t
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	e = t
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	c = v
h:
	ad = m.G1
	if c != 0 {
		goto i
	}
	w = 1
j:
	if w != 0 {
		goto k
	}
	f = c
l:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	j = f
n:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto o
	}
	D = base.B2i32(j != 2)
p:
	if D != 0 {
		goto q
	}
	E = 1
r:
	if E != 0 {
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
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = S
	v = T
	goto d
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = s
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = r
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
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
	e = aa
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, _consts[19]))
	c = ac
	goto h
i:
	w = ad
	goto j
k:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(e == x) != 0 {
		goto v
	}
	k = c
w:
	ah = m.G1
	if ah == 0 {
		goto x
	}
y:
	f = k
	goto l
v:
	m.StepsLeft = b - 1
	af = Fn10011(m, 25258267, 7)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		r = c
		s = 0
		goto a
	}
	k = af
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[19])) = k
	goto y
m:
	l = 0
	aj = m.G1
	if aj == 2 {
		goto z
	}
	h = d
	n = f
	o = l
	p = l
A:
	as = m.G1
	at = m.G1
	if at == 2 {
		goto B
	}
	y = l
C:
	if base.B2i32(as == 0)|base.B2i32(y == 0) != 0 {
		goto D
	}
	A = h
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = 1
	aM = m.G1
	if aM == C {
		r = f
		s = C
		goto a
	}
	j = B
	goto n
z:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ao
	n = ap
	o = aq
	p = ar
	goto A
G:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	B = 0
	goto b
B:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	y = az
	goto C
D:
	z = 1
	m.StepsLeft = b - 1
	aA = Fn10932(m, h, n, o, p, z)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == z {
		goto G
	}
	A = aA
	goto E
F:
	B = A
	goto b
o:
	D = d
	goto p
q:
	E = aN
	goto r
s:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	goto t
H:
	F = 0
	aQ = m.G1
	if aQ == 2 {
		goto K
	}
	G = F
L:
	aX = m.G1
	if aX == 2 {
		goto M
	}
	H = F
N:
	a4 = m.G1
	if a4 == 0 {
		goto O
	}
	q = G
P:
	a6 = m.G1
	I = 0
	if base.B2i32(a6 == I)|base.B2i32(H == I) != 0 {
		goto Q
	}
R:
	a8 = m.G1
	if a8 == 0 {
		goto S
	}
T:
	bj = m.G1
	if bj == 1 {
		r = j
		s = 2
		goto a
	}
	goto I
K:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	G = aW
	goto L
U:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = J
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + K
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = q
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + K
	goto T
M:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	H = a3
	goto N
O:
	a5 = *(*int32)(unsafe.Add(a, _consts[18]))
	q = a5
	goto P
Q:
	J = 0
	m.StepsLeft = b - 1
	Fn5083(m, q, 25293205, J)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return j
}
func Fn1713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, e, v, w, x, y, z, h, c, i, d, j int32
	var A, B, C, D, E, F, G, k, H, f, I, J, K, L, l, N int32
	var O, P, n, Q, o, R, S, p, T, U, V, W, X, Y, Z, g int32
	var aa, ab, ac int32
	q = m.G1
	if q == 2 {
		goto b
	}
	h = l0
	c = l1
	i = l2
	d = l3
	j = l4
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	k = 0
e:
	H = m.G1
	if H == 0 {
		goto f
	}
g:
	Q = m.G1
	o = 0
	if base.B2i32(Q == o)|base.B2i32(k == o) != 0 {
		goto h
	}
	p = h
i:
	T = m.G1
	if T == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 20
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = v
	c = w
	i = x
	d = y
	j = z
	goto c
k:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 20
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
	k = G
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if I < 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if L == 0 {
		l = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(l)
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
		N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[20]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(O)
		P = *(*int32)(unsafe.Add(a, uint32(c)))
		n = 4
		*(*int32)(unsafe.Add(a, uint32(c))) = P + n
		m.StepsLeft = b
		return n
	}
a:
	goto g
h:
	m.StepsLeft = b - 1
	R = Fn12373(m, j, h, c, i, d)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto k
	}
	p = R
	goto i
j:
	m.StepsLeft = b
	return p
}
func Fn1881(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ag, ah, ai, aj, ak, F, al, am, n, o, an, ao, ap, aq, ar int32
	var as, at, v, au, G, p, av, aw, ax, ay, az, w, aA, aB, aC, c int32
	var h, H, aD, aE, aF, aG, aH, aI, aJ, i, aK, e, aL, aM, I, J int32
	var K, f, g, aN, x, L, aO, N, aP, aQ, aR, O, aS, j, P, k int32
	var l, aT, Q, aU, aV, R, y, z, aW, aX, q, aY, aZ, a0, S, T int32
	var U, a1, a2, A, a3, a4, a5, r, s, t, u, a6, a7, a8, a9, ba int32
	var bb, B, bc, bd, be, V, bf, d, bg, bh, bi, W, X, Y, bj, C int32
	var bk, bl, D, bm, Z, bn, bo, bp, bq, aa, br, bs, ab, ac, ad, ae int32
	var bt, bu, bv, bw, bx, by, af, bz, bA, bB int32
	E = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	n = l0
	o = E
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	v = E
h:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(v == G) != 0 {
		goto i
	}
	d = n
j:
	bg = m.G1
	bh = m.G1
	if bh != 0 {
		goto k
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	W = bi & 4
l:
	if W != 0 {
		goto m
	}
	X = 1
n:
	if X != 0 {
		goto o
	}
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	am = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = al
	o = am
	goto f
c:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ae
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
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
	v = at
	goto h
i:
	p = 0
	av = m.G1
	if av == 2 {
		goto r
	}
	c = n
	h = p
	H = p
s:
	aD = m.G1
	if aD == 2 {
		goto t
	}
	i = p
u:
	aK = m.G1
	if aK != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	aL = m.G1
	if aL == 0 {
		goto x
	}
	K = p
	f = h
	g = e
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
A:
	aO = m.G1
	N = 0
	if base.B2i32(aO == N)|base.B2i32(i == N) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	k = f
	l = g
b:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	R = c
	y = k
	z = l
J:
	aW = m.G1
	if aW == 0 {
		goto K
	}
	q = R
L:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
N:
	a0 = m.G1
	if a0 == 0 {
		goto O
	}
	S = q
	T = y
	U = z
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	A = S
R:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
T:
	a5 = m.G1
	if a5 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bf = m.G1
	if bf == 1 {
		ac = n
		ad = o
		ae = 0
		goto c
	}
	d = V
	goto j
r:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = aA
	h = aC
	H = aB
	goto s
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = u
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = s
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	V = 0
	goto d
t:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	i = aJ
	goto u
v:
	e = H
	goto w
x:
	if e != 0 {
		k = h
		l = e
		goto b
	}
	if c&3 != 0 {
		k = h
		l = e
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&31 != 12 {
		k = h
		l = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = I & -2
	K = J
	f = I
	g = J
	goto y
z:
	x = K
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 27710096 {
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
	Fn5123(m, g, 27710096)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		r = c
		s = f
		t = g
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
	if f&1 == 0 {
		goto W
	}
	j = O
X:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P&1 == 0 {
		R = j
		y = f
		z = g
		goto J
	}
	if P&64 != 0 {
		S = j
		T = f
		U = g
		goto P
	}
	V = j
	goto d
W:
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	j = aS
	goto X
G:
	m.StepsLeft = b - 1
	Fn5124(m, c, 25269674)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aU = m.G1
	if aU == Q {
		r = c
		s = k
		t = l
		u = Q
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aX = *(*int32)(unsafe.Add(a, _consts[21]))
	q = aX
	goto L
M:
	m.StepsLeft = b - 1
	Fn5083(m, q, 25238620, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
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
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	A = a2
	goto R
S:
	m.StepsLeft = b - 1
	Fn5083(m, A, 25191864, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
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
	W = o
	goto l
m:
	X = bg
	goto n
o:
	Y = o
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto Z
	}
	D = Y
aa:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(v == 1) != 0 {
		goto ab
	}
ac:
	bo = m.G1
	if bo == 0 {
		goto ad
	}
ae:
	goto p
Z:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C == 2 {
		goto af
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk != bl {
		m.StepsLeft = b
		return 0
	}
af:
	D = C
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1934(m, d, 2)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bn = m.G1
	if bn == Z {
		ac = d
		ad = D
		ae = Z
		goto c
	}
	goto ac
ad:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bp&4 == 0 {
		Y = D
		goto Y
	}
	goto ae
q:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa == 2 {
		goto ag
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if br == bs {
		goto ah
	}
	ab = 0
ai:
	m.StepsLeft = b
	return ab
ag:
	m.StepsLeft = b
	return 6
ah:
	ab = 6
	goto ai
}
func Fn2168(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, z, A, B, C, d, D, E, F, G, H, h, j, n, o int32
	var p, I, J, K, L, N, O, P, q, Q, r, s, k, R, t, l int32
	var c, u, S, T, e, U, V, i, W, v, X, Y, w, x, Z, aa int32
	var ab, ac, ad, ae, af, ag, f, ah, ai, aj int32
	g = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	h = l0
	j = l1
	n = g
	o = g
	p = g
b:
	I = m.G1
	if I == 2 {
		goto c
	}
	q = g
d:
	Q = m.G1
	if Q == 0 {
		goto e
	}
	s = o
	k = p
f:
	R = m.G1
	if k != 0 {
		goto g
	}
	t = 1
h:
	if t != 0 {
		goto i
	}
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
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 20
	C = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = D
	j = E
	n = H
	o = F
	p = G
	goto b
m:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 20
	m.StepsLeft = b
	return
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
	r = *(*int32)(unsafe.Add(a, uint32(h)+60))
	s = r
	k = base.B2i32(r == 0)
	goto f
g:
	t = R
	goto h
i:
	l = n
	c = s
	u = k
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = m.G1
	if S == 0 {
		goto o
	}
	e = u
p:
	U = m.G1
	if U == 0 {
		goto q
	}
	i = l
r:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(q == v) != 0 {
		goto s
	}
	w = i
t:
	x = w
u:
	Z = m.G1
	if Z == 0 {
		goto v
	}
w:
	goto j
o:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = T
	goto p
q:
	if j != 0 {
		x = l
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	i = V
	goto r
s:
	m.StepsLeft = b - 1
	X = Fn2406(m, i)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto m
	}
	w = X
	goto t
v:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if e != 0 {
		l = x
		c = e
		u = e
		goto n
	}
	goto w
k:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 0
	goto l
}
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, r, s, t, u, v, h, w, x, d, i, y, z, A, B, C int32
	var D, E, j, F, G, k, b, l, H, f, I, n, g, J, o, K int32
	var p, L, N, O, P, Q, R, S, q, T, U, V int32
	e = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	d = l0
	i = e
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	j = e
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	b = i
	l = e
f:
	H = m.G1
	if H == 0 {
		goto g
	}
	g = d
h:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(j == o) != 0 {
		goto i
	}
j:
	p = g
k:
	L = m.G1
	if L == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 8
	v = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = w
	i = x
	goto b
m:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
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
	j = E
	goto d
e:
	G = m.G0
	k = G - 16
	m.G0 = k
	b = k
	l = base.B2i32(9 < uint32(d))
	goto f
g:
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25338160
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25656
		*(*int32)(unsafe.Add(a, uint32(b))) = 25261865
		g = 21
		goto h
	}
	f = d << 2
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	if l3 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	p = 0
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = n
	goto o
i:
	m.StepsLeft = c - 1
	Fn2269(m, 21, 25303698, b)
	a = m.M
	c = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto m
	}
	goto j
l:
	m.G0 = b + 16
	m.StepsLeft = c
	return p
}
func Fn2289(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, j, z, A, c, k, B, C, D, E, F int32
	var G, H, f, I, J, d, K, L, e, N, l, O, P, g, Q, R int32
	var S, T, U, n, o, p, V, W, h, X, q, Y, r, s, Z, aa int32
	var ab, ac, ad, ae, t, af, ag, ah int32
	_, _ = R, T
	i = 0
	u = m.G1
	if u == 2 {
		goto c
	}
	c = l0
	k = i
d:
	B = m.G1
	if B == 2 {
		goto e
	}
	f = i
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	d = k
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	e = d
j:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(f == l) != 0 {
		goto k
	}
	g = e
l:
	Q = m.G1
	if Q == 0 {
		goto m
	}
	o = g
n:
	p = o
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	h = p
q:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = z
	k = A
	goto d
b:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 8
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
	f = H
	goto f
g:
	if c == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[25]))
	d = base.B2i32(J == 0)
	goto h
i:
	if d != 0 {
		p = d
		goto o
	}
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	e = L
	goto j
k:
	m.StepsLeft = b - 1
	O = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		r = e
		s = 0
		goto b
	}
	g = O
	goto l
m:
	R = 28484984
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = S - g
	T = 28485020
	U = *(*int32)(unsafe.Add(a, _consts[28]))
	n = U - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = n
	o = n
	goto n
p:
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	h = W
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	Y = m.G1
	if Y == q {
		r = h
		s = q
		goto b
	}
	goto a
	goto a
}
func Fn2346(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, t, u, v, w, x, k, y, z, b, d, A, B, C, D, E int32
	var F, G, l, H, I, e, n, J, K, o, f, L, p, N, h, i int32
	var j, O, q, P, Q, r, R, S, T, U, V, W, X, Y, s, Z int32
	var aa, ab int32
	g = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	b = l0
	d = l1
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	l = g
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	e = g
	n = g
g:
	J = m.G1
	if J == 0 {
		goto h
	}
	j = d
i:
	O = m.G1
	q = 0
	if base.B2i32(O == q)|base.B2i32(l == q) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	r = j
m:
	R = m.G1
	if R == 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = y
	d = z
	goto c
o:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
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
	l = G
	goto e
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	e = I
	n = base.B2i32(d == 3082)
	goto g
h:
	if n|e&255 == 0 {
		r = d
		goto m
	}
	K = base.B2i32(e&255 == 0)
	if e&255 == 0 {
		i = K
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if o != 0 {
		i = o
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(f)
	L = *(*int32)(unsafe.Add(a, uint32(b)+328))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	if p == f {
		goto p
	}
	h = f
q:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(h)
	i = h
a:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	j = i
	goto i
p:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	h = N
	goto q
j:
	m.StepsLeft = c - 1
	Fn2355(m, b, 7)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto o
	}
	goto k
l:
	m.StepsLeft = c
	return 7
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c
	return r & S
}
func Fn2352(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, z, A, B, C, D, g, E, F, G, b, p, q, H, I, J int32
	var K, L, N, O, h, P, r, i, d, Q, R, e, S, s, T, U int32
	var t, V, W, u, j, X, k, Y, Z, aa, l, n, ab, v, ac, ad int32
	var ae, w, x, y, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	b = l0
	p = f
	q = f
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	h = f
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	i = p
	d = q
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	e = i
j:
	S = m.G1
	s = 0
	if base.B2i32(S == s)|base.B2i32(h == s) != 0 {
		goto k
	}
	t = e
l:
	V = m.G1
	if V == 0 {
		goto m
	}
	u = t
n:
	j = u
o:
	X = m.G1
	if X != 0 {
		goto p
	}
	k = base.B2i32(j&4096 == 0)
q:
	Y = m.G1
	if Y == 0 {
		goto r
	}
	l = k
	n = d
s:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
a:
	ad = m.G1
	if ad == 0 {
		goto u
	}
v:
	m.StepsLeft = c
	return
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = E
	p = G
	q = F
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	h = O
	goto f
g:
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	i = r
	d = base.B2i32(0 <= r)
	goto h
i:
	if d != 0 {
		j = i
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	e = R
	goto j
k:
	m.StepsLeft = c - 1
	T = Fn2756(m, b, e)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == 1 {
		w = e
		x = d
		y = 0
		goto b
	}
	t = T
	goto l
m:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	u = W
	goto n
p:
	k = j
	goto q
r:
	if k != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aa
	n = Z
	goto s
t:
	m.StepsLeft = c - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	c = m.StepsLeft
	v = 1
	ac = m.G1
	if ac == v {
		w = l
		x = n
		y = v
		goto b
	}
	goto a
u:
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ae)
	goto v
}
func Fn2449(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, s, t, u, v, w, g, x, y, b, h, z, A, B, C, D int32
	var E, F, i, G, H, I, J, K, j, L, k, e, N, l, n, O int32
	var P, o, p, d, Q, q, R, S, T, U, V, W, r, X, Y, Z int32
	f = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	b = l0
	h = f
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	i = f
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	e = h
g:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(i == l) != 0 {
		goto h
	}
i:
	P = m.G1
	if P == 0 {
		goto j
	}
a:
	m.StepsLeft = c
	return
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = x
	h = y
	goto c
k:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 8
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
	i = F
	goto e
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if I != 0 {
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < K {
		goto l
	}
m:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(j)
	L = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = L + 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if k == j {
		goto a
	}
	e = k
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto m
h:
	n = 0
	m.StepsLeft = c - 1
	Fn2347(m, e, 25167801, n)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto k
	}
	goto i
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 7
	p = *(*int32)(unsafe.Add(a, uint32(o)+164))
	if p == 0 {
		goto a
	}
	d = p
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	Q = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Q + 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if q != 0 {
		d = q
		goto n
	}
	goto a
	goto a
}
func Fn2453(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, j, z, A, c, k, B, C, D, E, F int32
	var G, H, f, I, J, d, K, L, e, N, l, O, P, g, Q, R int32
	var S, T, U, n, o, p, V, W, h, X, q, Y, r, s, Z, aa int32
	var ab, ac, ad, ae, t, af, ag, ah int32
	_, _ = R, T
	i = 0
	u = m.G1
	if u == 2 {
		goto c
	}
	c = l0
	k = i
d:
	B = m.G1
	if B == 2 {
		goto e
	}
	f = i
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	d = k
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	e = d
j:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(f == l) != 0 {
		goto k
	}
	g = e
l:
	Q = m.G1
	if Q == 0 {
		goto m
	}
	o = g
n:
	p = o
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	h = p
q:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = z
	k = A
	goto d
b:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 8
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
	f = H
	goto f
g:
	if c == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[25]))
	d = base.B2i32(J == 0)
	goto h
i:
	if d != 0 {
		p = d
		goto o
	}
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	e = L
	goto j
k:
	m.StepsLeft = b - 1
	O = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		r = e
		s = 0
		goto b
	}
	g = O
	goto l
m:
	R = 28484984
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = S - g
	T = 28485020
	U = *(*int32)(unsafe.Add(a, _consts[28]))
	n = U - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = n
	o = n
	goto n
p:
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	h = W
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	Y = m.G1
	if Y == q {
		r = h
		s = q
		goto b
	}
	goto a
	goto a
}
func Fn2573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, w, x, y, z, e, A, B, C, d, c, n, D, E, F int32
	var G, H, I, J, o, K, p, L, N, q, f, g, r, s, t, O int32
	var h, i, j, P, u, Q, R, S, T, U, V, W, X, Y, k, Z int32
	var aa, ab int32
	_ = Q
	l = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	d = l0
	c = l1
	n = l
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	o = l
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	h = d
	i = c
	j = n
g:
	P = m.G1
	u = 0
	if base.B2i32(P == u)|base.B2i32(o == u) != 0 {
		goto h
	}
i:
	S = m.G1
	if S == 0 {
		goto j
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
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = A
	c = B
	n = C
	goto c
k:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 12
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
	o = J
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+524))
	if c <= 11 {
		goto l
	}
	q = 100
	f = c*q - 872
	g = q
m:
	if g+f <= p {
		s = g
		goto a
	}
	r = p - f
	if 0 < r {
		s = r
		goto a
	}
	m.StepsLeft = b
	return 0
a:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(t)+60))
	h = s * 1000
	i = t
	j = O
	goto g
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	f = L
	g = N
	goto m
h:
	m.StepsLeft = b - 1
	Q = m.T0[j].(func(*base.Module, int32, int32) int32)(m, i, h)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto k
	}
	goto i
j:
	m.StepsLeft = b
	return 1
}
func Fn2582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, e, C, D, E, f, g, h, F, G, H, I int32
	var J, K, L, d, N, i, O, P, q, c, r, s, j, Q, t, R int32
	var S, k, T, u, U, v, V, w, l, W, X, Y, n, o, Z, aa int32
	var ab, ac, ad, ae, p, af, ag, ah int32
	x = m.G1
	if x == 2 {
		goto c
	}
	f = l0
	g = l1
	h = l2
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	d = 0
f:
	N = m.G1
	if N != 0 {
		goto g
	}
	i = base.B2i32(l3 < f)
h:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto i
	}
	if i != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[31]))
	c = q
	r = base.B2i32(q == 0)
j:
	if r != 0 {
		goto k
	}
	s = 1
l:
	j = 0
	Q = m.G1
	if base.B2i32(Q == j)|base.B2i32(d == j) != 0 {
		goto m
	}
	t = j
n:
	if t != 0 {
		goto o
	}
p:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
	v = c
r:
	V = m.G1
	if V == 0 {
		goto s
	}
	l = v
t:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
a:
	Y = m.G1
	if Y == 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = C
	g = D
	h = E
	goto d
b:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = o
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 12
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
	d = L
	goto f
g:
	i = f
	goto h
i:
	c = i
	r = l3
	goto j
k:
	s = O
	goto l
m:
	t = s
	goto n
o:
	m.StepsLeft = b - 1
	m.T0[c].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		n = c
		o = 0
		goto b
	}
	goto p
q:
	k = 0
	m.StepsLeft = b - 1
	T = Fn2583(m, g, h, k, k, k)
	a = m.M
	b = m.StepsLeft
	u = 1
	U = m.G1
	if U == u {
		n = c
		o = u
		goto b
	}
	v = T
	goto r
s:
	w = *(*int32)(unsafe.Add(a, _consts[32]))
	if w == 0 {
		goto a
	}
	l = w
	goto t
u:
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		n = l
		o = 2
		goto b
	}
	goto a
v:
	m.StepsLeft = b
	return 0
}
func Fn2599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, P, Q, R, S, T, d, U, V, W, X, Y, Z, f, n, o int32
	var p, q, y, aa, ab, ac, ad, ae, af, ag, r, ah, g, h, ai, z int32
	var A, aj, ak, i, al, am, an, s, ao, ap, aq, ar, as, B, at, au int32
	var b, j, av, aw, ax, ay, az, aA, aB, C, aC, aD, k, D, aE, aF int32
	var E, l, aG, F, aH, t, u, v, aI, G, aJ, aK, H, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, I, aT, aU, aV, w, J, aW, K, L, aX, N int32
	var O, aY, aZ, a0, a1, a2, a3, e, a4, a5, a6 int32
	x = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	f = l0
	n = l1
	o = l2
	p = l3
	q = l4
	y = x
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	r = x
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	g = o
	h = y
i:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(r == z) != 0 {
		goto j
	}
	i = g
k:
	al = m.G1
	if al|i == 0 {
		goto l
	}
m:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	K = h
o:
	L = K
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	n = Z
	o = V
	p = W
	q = X
	y = Y
	goto e
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = O
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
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
	r = ag
	goto g
h:
	g = o & 255
	h = 0
	goto i
j:
	A = 0
	m.StepsLeft = c - 1
	aj = Fn2589(m, f, n, g, p, q, A)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		N = g
		O = A
		goto b
	}
	i = aj
	goto k
l:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if am == 0 {
		L = h
		goto p
	}
	goto m
n:
	s = 0
	ao = m.G1
	if ao == 2 {
		goto r
	}
	b = f
	j = i
s:
	av = m.G1
	if av == 2 {
		goto t
	}
	C = s
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	k = s
	D = s
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	v = j
y:
	aI = m.G1
	G = 0
	if base.B2i32(aI == G)|base.B2i32(C == G) != 0 {
		goto z
	}
A:
	aK = m.G1
	if aK == 0 {
		goto B
	}
	H = v
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = 1
	aW = m.G1
	if aW == J {
		N = i
		O = J
		goto b
	}
	K = w
	goto o
r:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	au = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b = at
	j = au
	goto s
E:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(I))) = b
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = v
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 8
	w = 0
	goto a
t:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	C = aB
	goto u
v:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	k = aD
	D = base.B2i32(j == 3082)
	goto w
x:
	if D|k&255 == 0 {
		H = j
		goto C
	}
	aF = base.B2i32(k&255 == 0)
	if k&255 == 0 {
		u = aF
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if E != 0 {
		u = E
		goto c
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(l)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+328))
	F = aG - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = F
	if F == l {
		goto F
	}
	t = l
G:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(t)
	u = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	v = u
	goto y
F:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	t = aH
	goto G
z:
	m.StepsLeft = c - 1
	Fn2355(m, b, 7)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto E
	}
	goto A
B:
	w = 7
	goto a
D:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = H & aM
	goto a
q:
	m.StepsLeft = c
	return L
}
func Fn2667(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, z, A, B, C, D, e, E, F, G, H, h, o, p, q, I int32
	var J, K, L, N, O, P, r, Q, i, s, t, u, d, v, j, k int32
	var l, R, S, f, T, w, U, V, n, W, X, x, y, Y, Z, aa int32
	var ab, ac, ad, ae, g, af, ag, ah int32
	c = 0
	z = m.G1
	if z == 2 {
		goto a
	}
	h = l0
	o = c
	p = c
	q = c
b:
	I = m.G1
	if I == 2 {
		goto c
	}
	r = c
d:
	Q = m.G1
	if Q == 0 {
		goto e
	}
	d = h
	v = c
	j = o
	k = p
	l = q
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	f = j
h:
	T = m.G1
	w = 0
	if base.B2i32(T == w)|base.B2i32(r == w) != 0 {
		goto i
	}
	n = f
j:
	W = m.G1
	if W == 0 {
		goto k
	}
l:
	y = n
m:
	Y = m.G1
	if Y == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
	h = E
	o = F
	p = H
	q = G
	goto b
o:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 16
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
	r = P
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)+472))
	if s != 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, uint32(i)+480))
		d = i
		v = base.B2i32(u < t)
		j = t
		k = u
		l = s
		goto f
	}
	m.StepsLeft = b
	return 0
g:
	if v != 0 {
		y = j
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+476))
	f = S
	goto h
i:
	m.StepsLeft = b - 1
	U = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, k)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto o
	}
	n = U
	goto j
k:
	if n != 0 {
		goto p
	}
	x = -1
q:
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = x
	goto l
p:
	X = *(*int32)(unsafe.Add(a, uint32(d)+480))
	x = X + 1
	goto q
n:
	m.StepsLeft = b
	return y
}
func Fn2670(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, E, F, G, H, I, j, J, K, L, c, q, k, N, O, P int32
	var Q, R, S, T, l, U, V, d, W, r, X, Y, e, f, Z, s int32
	var aa, ab, g, ac, t, u, v, ad, w, ae, af, n, h, o, ag, ah int32
	var x, ai, y, z, aj, A, B, C, D, ak, al, am, an, ao, ap, p int32
	var aq, ar, as int32
	i = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	c = l0
	q = i
	k = i
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	l = i
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	d = q
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	e = d
	f = k
i:
	Z = m.G1
	s = 0
	if base.B2i32(Z == s)|base.B2i32(l == s) != 0 {
		goto j
	}
	g = e
k:
	ac = m.G1
	if g != 0 {
		goto l
	}
	t = 1
m:
	if t == 0 {
		z = g
		goto n
	}
	u = g
	v = f
o:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	n = c
	h = u
	o = v
q:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	y = h
s:
	z = y
n:
	aj = m.G1
	if aj == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = J
	q = L
	k = K
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = D
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 12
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
	l = T
	goto e
f:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	d = V
	goto g
h:
	if d != 0 {
		u = d
		v = k
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+68))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	e = r
	f = Y
	goto i
j:
	m.StepsLeft = b - 1
	aa = m.T0[f].(func(*base.Module, int32, int32) int32)(m, e, 2)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		A = c
		B = e
		C = f
		D = 0
		goto a
	}
	g = aa
	goto k
l:
	t = ac
	goto m
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	n = c + 88
	h = w
	o = af
	goto q
r:
	m.StepsLeft = b - 1
	ah = m.T0[o].(func(*base.Module, int32, int32) int32)(m, h, n)
	a = m.M
	b = m.StepsLeft
	x = 1
	ai = m.G1
	if ai == x {
		A = n
		B = h
		C = o
		D = x
		goto a
	}
	y = ah
	goto s
t:
	m.StepsLeft = b
	return z
}
func Fn2684(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, D, E, F, G, H, f, I, J, K, L, N, p, g, n, q int32
	var r, O, P, Q, R, S, T, U, s, c, t, u, V, v, i, d int32
	var W, X, w, x, o, Y, y, z, Z, aa, e, ab, A, B, j, k int32
	var ac, C, ad, ae, af, ag, ah, ai, h, aj, ak, al int32
	l = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	p = l0
	g = l1
	n = l2
	q = l
	r = l
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	s = l
f:
	c = p
	t = q
	u = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = m.G1
	if V == 0 {
		goto h
	}
	i = t
	d = u
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	o = i
k:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(s == y) != 0 {
		goto l
	}
	e = o
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
	B = d
o:
	j = e
	k = B
a:
	ac = m.G1
	if ac == 0 {
		goto p
	}
b:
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
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = I
	g = N
	n = J
	q = K
	r = L
	goto d
q:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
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
	s = U
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i = v
	d = base.B2i32(v == 0)
	goto i
j:
	if d == 0 {
		goto r
	}
s:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = base.B2i32(uint32(w) <= uint32(g))
	if uint32(w) <= uint32(g) {
		j = x
		k = d
		goto a
	}
	o = x
	goto k
r:
	X = base.B2i32(1 < uint32(i&255-5))
	if 1 < uint32(i&255-5) {
		j = X
		k = d
		goto a
	}
	goto s
l:
	z = 1
	m.StepsLeft = b - 1
	Z = Fn2373(m, c, g, n, z)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == z {
		goto q
	}
	e = Z
	goto m
n:
	A = base.B2i32(e == 0)
	if e == 0 {
		j = e
		k = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	B = A
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if C != 0 {
		c = C
		t = j
		u = k
		goto g
	}
	goto b
	goto b
}
func Fn2767(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, s, t, u, v, w, h, x, y, b, k, z, A, B, C, D int32
	var E, F, l, G, n, c, o, H, I, p, J, K, L, q, e, N int32
	var O, P, Q, R, S, T, U, i, V, W, X int32
	var Y, j, Z, aa, r, f float64
	var ab int64
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	b = l0
	k = g
	j = float64(0)
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	l = g
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	c = k
	o = g
g:
	H = m.G1
	if H == 0 {
		goto h
	}
i:
	I = m.G1
	p = 0
	if base.B2i32(I == p)|base.B2i32(l == p) != 0 {
		goto j
	}
	r = j
k:
	K = m.G1
	if K == 0 {
		goto l
	}
	q = c
m:
	e = q
	f = r
a:
	N = m.G1
	if N == 0 {
		goto n
	}
o:
	m.StepsLeft = d
	return
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*float64)(unsafe.Add(a, uint32(h)+8))
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = x
	k = y
	j = Y
	goto c
p:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = j
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = d
	return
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
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	c = n
	o = base.B2i32(n&8 == 0)
	goto g
h:
	if o == 0 {
		goto q
	}
	if c&36 != 0 {
		goto r
	}
	if c&18 == 0 {
		goto s
	}
	goto i
q:
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	e = c
	f = Z
	goto a
r:
	ab = *(*int64)(unsafe.Add(a, uint32(b)))
	e = c
	f = base.F64_convert_i64_s(ab)
	goto a
s:
	e = c
	f = float64(0)
	goto a
j:
	m.StepsLeft = d - 1
	aa = Fn2295(m, b)
	a = m.M
	d = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto p
	}
	r = aa
	goto k
l:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	q = L
	goto m
n:
	*(*float64)(unsafe.Add(a, uint32(b))) = f
	O = e&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(O)
	goto o
}
func Fn2770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, w, x, y, z, A, f, B, C, c, g, D, E, F, G, H int32
	var I, J, q, K, h, r, i, L, d, N, j, k, O, s, P, l int32
	var Q, t, u, R, S, T, U, V, W, X, n, Y, Z, aa int32
	var ab, o, ac, ad, v, p float64
	var ae int64
	e = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	c = l0
	g = l1
	o = float64(0)
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	q = e
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	r = e
	i = e
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	d = g
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	k = d
k:
	O = m.G1
	s = 0
	if base.B2i32(O == s)|base.B2i32(q == s) != 0 {
		goto l
	}
	v = o
m:
	l = k
	p = v
a:
	Q = m.G1
	if Q != 0 {
		goto n
	}
	t = base.F64_ne(p, float64(0))
o:
	u = t
p:
	R = m.G1
	if R == 0 {
		goto q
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
	ab = *(*float64)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = B
	g = C
	o = ab
	goto c
r:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = o
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 16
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
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if h&36 == 0 {
		r = h & 1
		i = h
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return base.B2i32(ae != 0)
h:
	if r != 0 {
		u = g
		goto p
	}
	d = base.B2i32(i&8 == 0)
	goto i
j:
	if d == 0 {
		goto s
	}
	j = i & 18
	if j == 0 {
		l = j
		p = float64(0)
		goto a
	}
	k = j
	goto k
s:
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	l = d
	p = ac
	goto a
l:
	m.StepsLeft = b - 1
	ad = Fn2295(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto r
	}
	v = ad
	goto m
n:
	t = l
	goto o
q:
	m.StepsLeft = b
	return u
}
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, u, v, w, x, y, c, z, A, B, C, D, E, g, f, h int32
	var i, j, k, F, G, H, I, J, K, L, l, N, O, P, e, o int32
	var Q, p, R, q, S, T, U, V, r, W, s, X, t, Y, Z, aa int32
	var ab, ac, ad, d, ae, af, ag int32
	n = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	g = l0
	f = l1
	h = l2
	i = l3
	j = l4
	k = l5
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	l = n
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	e = g
	o = n
g:
	Q = m.G1
	if o != 0 {
		goto h
	}
	p = 1
i:
	if p != 0 {
		goto j
	}
k:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	s = e
m:
	X = m.G1
	if X == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 24
	y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = z
	f = A
	h = B
	i = C
	j = D
	k = E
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
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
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
	l = L
	goto e
f:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = P
	o = O
	goto g
h:
	p = Q
	goto i
j:
	R = m.G1
	q = 0
	if base.B2i32(R == q)|base.B2i32(l == q) != 0 {
		goto o
	}
p:
	T = m.G1
	if T == 0 {
		goto q
	}
r:
	goto k
o:
	m.StepsLeft = b - 1
	Fn2813(m, k, j, e)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		t = 0
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto r
l:
	m.StepsLeft = b - 1
	V = Fn2797(m, i, h, e, 0)
	a = m.M
	b = m.StepsLeft
	r = 1
	W = m.G1
	if W == r {
		t = r
		goto a
	}
	s = V
	goto m
n:
	m.StepsLeft = b
	return s
}
func Fn2919(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, t, d, u, i, v, j, e, c, k, w, x, l, n, o, p int32
	var q, f, r, s, y, g int32
	h = 0
	t = m.G0
	d = t - 16
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4607182418800017408
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if u == h {
		g = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < i {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 2147483647
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4746794007244308480
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return g
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 20
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4626322717216342016
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = o + n<<3
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(p-4))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(p-8))) = q
	f = 0
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == f {
		g = f
		goto a
	}
	s = o + r<<3
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(s-4))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(s-8))) = 2
	g = f
	goto a
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	e = 0
	c = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if w != 2 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if x == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+8+(k-j)<<2))) = e + 1
b:
	l = e + 1
	if i != l {
		e = l
		c = c + 12
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto e
	}
	goto d
g:
	m.StepsLeft = b
	return 19
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, v, w, x, y, z, f, A, B, C, D, c, g, h, j, E int32
	var F, G, H, I, J, K, q, L, N, r, O, e, s, t, P, u int32
	var k, Q, R, l, S, n, T, U, d, o, V, W, X, Y, Z, aa int32
	var i, ab, ac, ad int32
	p = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	c = l0
	g = l1
	h = l2
	j = p
b:
	E = m.G1
	if E == 2 {
		goto c
	}
	q = p
d:
	L = m.G1
	N = m.G1
	if N != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+108))
	O = *(*int32)(unsafe.Add(a, uint32(c)+112))
	e = r
	s = base.B2i32(r < O)
f:
	if s != 0 {
		goto g
	}
	t = 1
h:
	if t != 0 {
		goto i
	}
	n = c
j:
	T = m.G1
	if T == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
	c = A
	g = B
	h = C
	j = D
	goto b
l:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = k
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 16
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
	e = j
	s = j
	goto f
g:
	t = L
	goto h
i:
	P = m.G1
	u = 0
	if base.B2i32(P == u)|base.B2i32(q == u) != 0 {
		goto m
	}
	l = c
n:
	S = m.G1
	if S == 0 {
		goto o
	}
	n = l
	goto j
m:
	k = 0
	m.StepsLeft = b - 1
	Q = Fn2518(m, c, g, h, k, k)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto l
	}
	l = Q
	goto n
o:
	m.StepsLeft = b
	return l
k:
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = e + 1
	U = *(*int32)(unsafe.Add(a, uint32(n)+104))
	d = U + e*20
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(o)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(o)
	m.StepsLeft = b
	return e
}
func Fn3117(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, y, z, A, B, d, C, D, E, F, G, g, h, p, q int32
	var r, H, I, J, K, L, N, O, l, P, n, Q, R, i, j, k int32
	var S, s, T, U, c, V, W, X, Y, t, Z, u, o, aa, v, w int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, aj int32
	f = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	g = l0
	h = l1
	p = f
	q = f
	r = f
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	l = f
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	i = p
	j = q
	k = r
h:
	S = m.G1
	s = 0
	if base.B2i32(S == s)|base.B2i32(l == s) != 0 {
		goto i
	}
	c = i
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	u = c
n:
	o = u
a:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 20
	B = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = C
	h = G
	p = D
	q = E
	r = F
	goto d
b:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = w
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 20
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
	l = O
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+80)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+201)))
	i = n
	j = R
	k = Q
	goto h
i:
	m.StepsLeft = b - 1
	T = Fn2600(m, i, k, h, j)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		v = i
		w = 0
		goto b
	}
	c = T
	goto j
k:
	if j != 0 {
		o = c
		goto a
	}
	if c != 0 {
		goto p
	}
q:
	goto l
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != 0 {
		o = c
		goto a
	}
	goto q
m:
	m.StepsLeft = b - 1
	Y = Fn2982(m, g, k, c, h)
	a = m.M
	b = m.StepsLeft
	t = 1
	Z = m.G1
	if Z == t {
		v = c
		w = t
		goto b
	}
	u = Y
	goto n
o:
	m.StepsLeft = b
	return o
}
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, w, x, y, z, A, c, B, C, D, E, F, k, g, h, i int32
	var l, G, H, I, J, K, L, N, q, O, P, n, Q, r, d, j int32
	var s, t, R, u, S, T, v, U, o, V, W, e, X, Y, Z, aa int32
	var ab, ac, f, ad, ae, af int32
	p = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	k = l0
	g = l1
	h = l2
	i = l3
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
	n = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+112))
	r = *(*int32)(unsafe.Add(a, uint32(n)+108))
	d = n
	j = r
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
	o = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
a:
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
	k = B
	g = C
	h = D
	i = E
	l = F
	goto b
m:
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
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 20
	m.StepsLeft = b
	return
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
	d = k
	j = l
	s = l
	goto f
g:
	t = O
	goto h
i:
	R = m.G1
	u = 0
	if base.B2i32(R == u)|base.B2i32(q == u) != 0 {
		goto n
	}
	v = d
o:
	U = m.G1
	if U == 0 {
		goto p
	}
	o = v
	goto j
n:
	m.StepsLeft = b - 1
	S = Fn2518(m, d, 80, g, h, i)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto m
	}
	v = S
	goto o
p:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(o)+108)) = j + 1
	W = *(*int32)(unsafe.Add(a, uint32(o)+104))
	e = W + j*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e))) = 80
	goto l
}
func Fn3212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, w, x, y, z, f, A, B, C, D, c, d, g, j, E int32
	var F, G, H, I, J, K, n, L, N, o, O, h, p, q, P, r int32
	var s, Q, R, t, S, k, T, u, U, e, V, W, X, Y, Z, aa int32
	var i, ab, ac, ad int32
	l = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	c = l0
	d = l1
	g = l2
	j = l
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	n = l
e:
	L = m.G1
	N = m.G1
	if N != 0 {
		goto f
	}
	if d <= 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+108))
	O = *(*int32)(unsafe.Add(a, uint32(c)+112))
	h = o
	p = base.B2i32(o < O)
g:
	if p != 0 {
		goto h
	}
	q = 1
i:
	if q != 0 {
		goto j
	}
	k = c
k:
	T = m.G1
	if T == 0 {
		goto l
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
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = A
	d = B
	g = C
	j = D
	goto c
m:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 16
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
	n = K
	goto e
f:
	h = j
	p = j
	goto g
h:
	q = L
	goto i
j:
	P = m.G1
	r = 0
	if base.B2i32(P == r)|base.B2i32(n == r) != 0 {
		goto n
	}
	t = c
o:
	S = m.G1
	if S == 0 {
		goto p
	}
	k = t
	goto k
n:
	s = 1
	m.StepsLeft = b - 1
	Q = Fn2518(m, c, 60, d, g, s)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == s {
		goto m
	}
	t = Q
	goto o
p:
	m.StepsLeft = b
	return
l:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = h + u
	U = *(*int32)(unsafe.Add(a, uint32(k)+104))
	e = U + h*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	goto a
}
func Fn3532(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, c, A, B, C, D, E, d, o, e, p int32
	var q, F, G, H, I, J, K, L, i, N, O, P, Q, R, S, T int32
	var g, j, k, U, r, V, W, l, X, Y, n, Z, s, aa, t, u int32
	var ab, ac, ad, ae, af, ag, f, ah, ai, aj int32
	h = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	d = l0
	o = l1
	e = l2
	p = h
	q = h
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	i = h
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	g = o
	j = p
	k = q
h:
	U = m.G1
	r = 0
	if base.B2i32(U == r)|base.B2i32(i == r) != 0 {
		goto i
	}
	l = g
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	n = l
l:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 20
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = A
	o = E
	e = B
	p = C
	q = D
	goto d
b:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = u
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 20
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
	i = L
	goto f
g:
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+104))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R*20-4)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	g = T
	j = O
	k = S
	goto h
i:
	m.StepsLeft = b - 1
	V = Fn2769(m, g, j, k)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		t = g
		u = 0
		goto b
	}
	l = V
	goto j
k:
	if l == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	n = Y
	goto l
m:
	m.StepsLeft = b - 1
	Fn2447(m, d, n)
	a = m.M
	b = m.StepsLeft
	s = 1
	aa = m.G1
	if aa == s {
		t = n
		u = s
		goto b
	}
	goto a
	goto a
}
func Fn3640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, f, w, x, y, e, l, g, z, A, B, C int32
	var D, E, F, h, G, H, c, I, J, d, i, K, n, L, N, o int32
	var p, O, P, j, Q, R, S, q, T, U, V, W, X, Y, k, Z int32
	var aa, ab int32
	r = m.G1
	if r == 2 {
		goto b
	}
	e = l0
	l = l1
	g = l2
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	h = 0
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	d = l
	i = g
g:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(h == n) != 0 {
		goto h
	}
i:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(h == 1) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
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
	l = x
	g = y
	goto c
a:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 12
	m.StepsLeft = b
	return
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
	H = m.G0
	c = H - 128
	m.G0 = c
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 26
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	d = c
	i = J
	goto g
h:
	m.StepsLeft = b - 1
	Fn3629(m, d, i)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		q = 0
		goto a
	}
	goto i
j:
	o = 0
	m.StepsLeft = b - 1
	Fn2973(m, d, o, o)
	a = m.M
	b = m.StepsLeft
	p = 1
	O = m.G1
	if O == p {
		q = p
		goto a
	}
	goto k
l:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = 74
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	S = R | 2048
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(S)
	m.G0 = d + 128
	goto m
}
func Fn3726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, z, A, B, C, h, D, E, c, i, F, G, H, I, J int32
	var K, L, n, N, o, j, p, O, q, r, P, Q, e, R, s, t int32
	var S, T, u, U, V, W, X, Y, Z, aa, ab, ac, ad, k, ae, af int32
	var ag int32
	var ah, v, d, ai, aj, l, w, ak, x, f int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	i = l1
	v = 0
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	n = g
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	d = v
	j = g
	p = g
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	r = j
i:
	P = m.G1
	if P == 0 {
		goto j
	}
	e = c
k:
	R = m.G1
	s = 0
	if base.B2i32(R == s)|base.B2i32(n == s) != 0 {
		goto l
	}
	l = d
m:
	T = m.G1
	if T == 0 {
		f = l
		goto a
	}
	u = e
	w = l
n:
	U = m.G1
	if U == 0 {
		goto o
	}
	x = w
p:
	f = x
a:
	X = m.G1
	if X == 0 {
		goto q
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
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = D
	i = E
	v = ah
	goto c
r:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = d
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 16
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
	n = L
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = 0
	j = o
	p = base.B2i32(o == 3)
	goto g
h:
	if p != 0 {
		f = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q == 0 {
		r = base.B2i32(j < 5)
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(q)+8))
	f = ai
	goto a
j:
	if r != 0 {
		u = c
		w = d
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	e = Q
	goto k
l:
	t = 0
	m.StepsLeft = b - 1
	aj = Fn2336(m, e, t)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto r
	}
	l = aj
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(u)+52))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(W)+24))
	x = ak
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(i))) = f
	m.StepsLeft = b
	return 0
}
func Fn3778(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, j, z, A, c, k, B, C, D, E, F int32
	var G, H, f, I, J, d, K, L, e, N, l, O, P, g, Q, R int32
	var S, T, U, n, o, p, V, W, h, X, q, Y, r, s, Z, aa int32
	var ab, ac, ad, ae, t, af, ag, ah int32
	_, _ = R, T
	i = 0
	u = m.G1
	if u == 2 {
		goto c
	}
	c = l0
	k = i
d:
	B = m.G1
	if B == 2 {
		goto e
	}
	f = i
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	d = k
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	e = d
j:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(f == l) != 0 {
		goto k
	}
	g = e
l:
	Q = m.G1
	if Q == 0 {
		goto m
	}
	o = g
n:
	p = o
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	h = p
q:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = z
	k = A
	goto d
b:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 8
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
	f = H
	goto f
g:
	if c == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[25]))
	d = base.B2i32(J == 0)
	goto h
i:
	if d != 0 {
		p = d
		goto o
	}
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	e = L
	goto j
k:
	m.StepsLeft = b - 1
	O = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		r = e
		s = 0
		goto b
	}
	g = O
	goto l
m:
	R = 28484984
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = S - g
	T = 28485020
	U = *(*int32)(unsafe.Add(a, _consts[28]))
	n = U - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = n
	o = n
	goto n
p:
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	h = W
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	Y = m.G1
	if Y == q {
		r = h
		s = q
		goto b
	}
	goto a
	goto a
}
func Fn3787(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, j, z, A, c, k, B, C, D, E, F int32
	var G, H, f, I, J, d, K, L, e, N, l, O, P, g, Q, R int32
	var S, T, U, n, o, p, V, W, h, X, q, Y, r, s, Z, aa int32
	var ab, ac, ad, ae, t, af, ag, ah int32
	_, _ = R, T
	i = 0
	u = m.G1
	if u == 2 {
		goto c
	}
	c = l0
	k = i
d:
	B = m.G1
	if B == 2 {
		goto e
	}
	f = i
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	d = k
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	e = d
j:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(f == l) != 0 {
		goto k
	}
	g = e
l:
	Q = m.G1
	if Q == 0 {
		goto m
	}
	o = g
n:
	p = o
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	h = p
q:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = z
	k = A
	goto d
b:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 8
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
	f = H
	goto f
g:
	if c == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[25]))
	d = base.B2i32(J == 0)
	goto h
i:
	if d != 0 {
		p = d
		goto o
	}
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	e = L
	goto j
k:
	m.StepsLeft = b - 1
	O = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		r = e
		s = 0
		goto b
	}
	g = O
	goto l
m:
	R = 28484984
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = S - g
	T = 28485020
	U = *(*int32)(unsafe.Add(a, _consts[28]))
	n = U - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = n
	o = n
	goto n
p:
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	h = W
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	Y = m.G1
	if Y == q {
		r = h
		s = q
		goto b
	}
	goto a
	goto a
}
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int64) {
	b := m.StepsLeft
	a := m.M
	var v, S, T, e, w, U, V, f, x, W int64
	var ay, y, X, az, aA, aB, c, Y, aC, aD, aE, k, l, z, p, aF int32
	var A, B, aG, aH, Z, aa, i, C, q, ab, aI, ac, ad, aJ, aK, aL int32
	var ae, r, af, ag, D, E, ah, aM, F, ai, G, g, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aj, H, aV, ak, al, aW, d, am, aX, aY, aZ, n int32
	var o, I, s, a0, J, K, a1, a2, an, ao, j, L, t, ap, a3, aq int32
	var ar, a4, a5, a6, as, u, at, au, N, O, av, a7, P, aw, Q, h int32
	var a8, a9, ba, bb, bc, bd, be, bf, ax, R, bg int32
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	if v <= l2 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	S = 9223372032559808512
	T = l2 & S
	if T == v&S {
		goto e
	}
	y = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + y
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(X+az))) = uint8(y)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = aA + aB
	e = l2 >> 32
	if uint64(e) <= 127 {
		goto f
	}
	if uint64(e) <= 16383 {
		goto g
	}
	if uint64(e) <= 72057594037927935 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
	G = base.I32_wrap_i64(e)
	g = 128
	aN = int32(uint32(G)>>8) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(aN)
	aO = int32(uint32(G)>>15) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(aO)
	aP = int32(uint32(G)>>22) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aP)
	aQ = base.I32_wrap_i64(int64(uint64(e)>>29)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aQ)
	aR = base.I32_wrap_i64(int64(uint64(e)>>36)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(aR)
	aS = base.I32_wrap_i64(int64(uint64(e)>>43)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aS)
	aT = base.I32_wrap_i64(int64(uint64(e)>>50)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aT)
	aU = base.I32_wrap_i64(int64(uint64(e)>>57)) | g
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aU)
	aj = 9
i:
	H = aj
a:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = aV + H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	al = ak
	V = T
j:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aW + al
	f = l2 - V + 2
	if uint64(f) <= 127 {
		goto k
	}
	if uint64(f) <= 16383 {
		goto l
	}
	if uint64(f) <= 72057594037927935 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(f)
	Q = base.I32_wrap_i64(f)
	h = 128
	a8 = int32(uint32(Q)>>8) | h
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(a8)
	a9 = int32(uint32(Q)>>15) | h
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(a9)
	ba = int32(uint32(Q)>>22) | h
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(ba)
	bb = base.I32_wrap_i64(int64(uint64(f)>>29)) | h
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bb)
	bc = base.I32_wrap_i64(int64(uint64(f)>>36)) | h
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bc)
	bd = base.I32_wrap_i64(int64(uint64(f)>>43)) | h
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bd)
	be = base.I32_wrap_i64(int64(uint64(f)>>50)) | h
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(be)
	bf = base.I32_wrap_i64(int64(uint64(f)>>57)) | h
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bf)
	ax = 9
n:
	R = ax
b:
	*(*int64)(unsafe.Add(a, uint32(l1))) = l2
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bg + R
	goto d
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = ay
	V = v
	goto j
f:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	H = y
	goto a
g:
	Y = base.I32_wrap_i64(e)
	aC = Y & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aC)
	aD = int32(uint32(Y)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aD)
	H = 2
	goto a
h:
	aE = m.G0
	k = aE - 16
	w = e
	l = 1
	z = k + 3
	p = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = base.I32_wrap_i64(w) | 128
	*(*uint8)(unsafe.Add(a, uint32(p+(k+6)))) = uint8(aF)
	A = 1
	B = p + A
	U = int64(uint64(w) >> 7)
	if U != 0 {
		w = U
		l = l + A
		z = z + A
		p = B
		goto o
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	aH = aG & 127
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(aH)
	Z = l & 3
	aa = 0
	if 4 <= uint32(l) {
		goto p
	}
	af = p
	ag = aa
q:
	D = c + ag
	E = k + 6 + af
	ah = Z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aM)
	F = 1
	ai = ah - F
	if ai != 0 {
		D = D + F
		E = E - F
		ah = ai
		goto r
	}
s:
	aj = B
	goto i
p:
	i = z
	C = aa
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = c + C
	ab = 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i+ab))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aI)
	ac = 1
	ad = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+ad))))
	*(*uint8)(unsafe.Add(a, uint32(q+ac))) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i+ac))))
	*(*uint8)(unsafe.Add(a, uint32(q+ad))) = uint8(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(q+ab))) = uint8(aL)
	ae = 4
	r = C + ae
	if l&-4 != r {
		i = i - ae
		C = r
		goto t
	}
	if Z == 0 {
		goto s
	}
	af = r ^ -1 + B
	ag = r
	goto q
k:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(f)
	R = 1
	goto b
l:
	am = base.I32_wrap_i64(f)
	aX = am & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aX)
	aY = int32(uint32(am)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aY)
	R = 2
	goto b
m:
	aZ = m.G0
	n = aZ - 16
	x = f
	o = 1
	I = n + 3
	s = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = base.I32_wrap_i64(x) | 128
	*(*uint8)(unsafe.Add(a, uint32(s+(n+6)))) = uint8(a0)
	J = 1
	K = s + J
	W = int64(uint64(x) >> 7)
	if W != 0 {
		x = W
		o = o + J
		I = I + J
		s = K
		goto u
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	a2 = a1 & 127
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(a2)
	an = o & 3
	ao = 0
	if 4 <= uint32(o) {
		goto v
	}
	at = s
	au = ao
w:
	N = d + au
	O = n + 6 + at
	av = an
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(a7)
	P = 1
	aw = av - P
	if aw != 0 {
		N = N + P
		O = O - P
		av = aw
		goto x
	}
y:
	ax = K
	goto n
v:
	j = I
	L = ao
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = d + L
	ap = 3
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j+ap))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a3)
	aq = 1
	ar = 2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+ar))))
	*(*uint8)(unsafe.Add(a, uint32(t+aq))) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+aq))))
	*(*uint8)(unsafe.Add(a, uint32(t+ar))) = uint8(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(t+ap))) = uint8(a6)
	as = 4
	u = L + as
	if o&-4 != u {
		j = j - as
		L = u
		goto z
	}
	if an == 0 {
		goto y
	}
	at = u ^ -1 + K
	au = u
	goto w
}
func Fn3872(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, u, v, w, x, y, e, z, A, B, C, D, g, b, l, n int32
	var o, E, F, G, H, I, J, K, p, L, N, O, P, q, Q, r int32
	var h, i, j, R, S, T, U, k, V, s, W, X, t, Y, Z, aa int32
	var ab, ac, ad, ae, f, af, ag, ah int32
	d = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	g = l0
	b = l1
	l = d
	n = d
	o = d
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	p = d
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	r = d
	h = l
	i = n
	j = o
g:
	R = m.G1
	if R == 0 {
		goto h
	}
	k = i
i:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(p == s) != 0 {
		goto j
	}
	t = g
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
a:
	m.StepsLeft = c
	return
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 20
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = z
	b = A
	l = D
	n = B
	o = C
	goto c
m:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 20
	m.StepsLeft = c
	return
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = base.B2i32(q != Q)
	h = q
	i = N
	j = P
	goto g
h:
	if r == 0 {
		goto n
	}
o:
	k = i & 2
	goto i
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if S < U {
		goto a
	}
	goto o
j:
	m.StepsLeft = c - 1
	W = Fn3837(m, g, k, j, h)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto m
	}
	t = W
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto a
}
func Fn3931(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, j, z, A, c, k, B, C, D, E, F int32
	var G, H, f, I, J, d, K, L, e, N, l, O, P, g, Q, R int32
	var S, T, U, n, o, p, V, W, h, X, q, Y, r, s, Z, aa int32
	var ab, ac, ad, ae, t, af, ag, ah int32
	_, _ = R, T
	i = 0
	u = m.G1
	if u == 2 {
		goto c
	}
	c = l0
	k = i
d:
	B = m.G1
	if B == 2 {
		goto e
	}
	f = i
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	d = k
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	e = d
j:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(f == l) != 0 {
		goto k
	}
	g = e
l:
	Q = m.G1
	if Q == 0 {
		goto m
	}
	o = g
n:
	p = o
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	h = p
q:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = z
	k = A
	goto d
b:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 8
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
	f = H
	goto f
g:
	if c == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[25]))
	d = base.B2i32(J == 0)
	goto h
i:
	if d != 0 {
		p = d
		goto o
	}
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	e = L
	goto j
k:
	m.StepsLeft = b - 1
	O = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		r = e
		s = 0
		goto b
	}
	g = O
	goto l
m:
	R = 28484984
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = S - g
	T = 28485020
	U = *(*int32)(unsafe.Add(a, _consts[28]))
	n = U - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = n
	o = n
	goto n
p:
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	h = W
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	Y = m.G1
	if Y == q {
		r = h
		s = q
		goto b
	}
	goto a
	goto a
}
func Fn4046(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, j, z, A, c, d, B, C, D, E, F int32
	var G, H, k, I, J, l, K, n, L, N, o, e, O, p, P, Q int32
	var q, f, h, r, s, R, g, S, T, U, V, W, X, t, Y, Z int32
	var aa int32
	i = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	k = i
e:
	I = m.G1
	J = m.G1
	if J != 0 {
		goto f
	}
	l = base.B2i32(d&1 == 0)
g:
	if I|l != 0 {
		goto h
	}
	e = d >> 1
i:
	O = m.G1
	if O == 0 {
		goto j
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
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = z
	d = A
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
	t = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 8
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
	k = H
	goto e
f:
	l = i
	goto g
h:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(k == n) != 0 {
		goto l
	}
	o = d
m:
	e = o
	goto i
l:
	m.StepsLeft = b - 1
	L = Fn7468(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto k
	}
	o = L
	goto m
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&8192 != 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	q = P
	f = Q
o:
	h = 2
	if f == 0 {
		g = h
		goto a
	}
	if e < 0 {
		goto p
	}
	if f <= e {
		g = h
		goto a
	}
	s = e
q:
	R = *(*int32)(unsafe.Add(a, uint32(q+s<<2)))
	g = R
a:
	m.StepsLeft = b
	return g
n:
	q = c + 12
	f = int32(uint32(p)>>15) & 127
	goto o
p:
	r = f + e
	if 0 <= r {
		s = r
		goto q
	}
	g = h
	goto a
}
func Fn4101(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, E, F, G, H, I, h, J, K, L, c, p, q, N, O, P int32
	var Q, R, S, T, i, U, r, d, e, V, s, j, W, t, u, v int32
	var k, l, X, w, Y, x, f, Z, y, aa, ab, n, ac, ad, z, ae int32
	var A, B, af, C, D, ag, ah, ai, aj, ak, al, o, am, an, ao int32
	g = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	c = l0
	p = g
	q = g
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	i = g
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	k = p
	l = q
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	f = k
k:
	Z = m.G1
	y = 0
	if base.B2i32(Z == y)|base.B2i32(i == y) != 0 {
		goto l
	}
	n = f
m:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	A = c
o:
	B = A
p:
	af = m.G1
	if af == 0 {
		goto q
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
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = J
	p = L
	q = K
	goto e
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
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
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
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	d = c + 4
a:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto r
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if V&8220 != 0 {
		goto s
	}
	t = e
t:
	u = t
u:
	v = *(*int32)(unsafe.Add(a, _consts[33]))
	k = base.B2i32(u == v)
	l = v
	goto i
c:
	switch c {
	case 0:
		d = 28510868
		goto a
	default:
	case 2:
		goto v
	case 6:
		goto w
	}
	if c&1 != 0 {
		goto x
	}
	r = 28512348
y:
	d = r
	goto a
w:
	d = 28510864
	goto a
v:
	d = 28510860
	goto a
x:
	r = 28510796
	goto y
r:
	u = 0
	goto u
s:
	s = e
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(s+20)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if W&8220 != 0 {
		s = j
		goto z
	}
	t = j
	goto t
j:
	if k != 0 {
		B = c
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&8192 != 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	x = Y
B:
	f = x
	goto k
A:
	x = int32(uint32(w)>>15) & 127
	goto B
l:
	m.StepsLeft = b - 1
	aa = Fn4011(m, l, f)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = f
		D = 0
		goto b
	}
	n = aa
	goto m
n:
	m.StepsLeft = b - 1
	ad = Fn4080(m, n, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	ae = m.G1
	if ae == z {
		C = n
		D = z
		goto b
	}
	A = ad
	goto o
q:
	m.StepsLeft = b
	return B
}
func Fn4242(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, u, v, w, x, y, h, z, A, B, d, l, n, C, D, E int32
	var F, G, H, I, o, J, p, K, e, f, L, q, i, N, O, b int32
	var P, j, r, Q, s, t, R, S, T, U, V, W, k, X, Y, Z int32
	g = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	d = l0
	l = g
	n = g
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	o = g
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	e = l
	f = n
f:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(o == q) != 0 {
		goto g
	}
	b = e
h:
	P = m.G1
	if P == 0 {
		goto i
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
	d = z
	l = A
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
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 12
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
	o = I
	goto d
e:
	p = d >> 31
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	e = K
	f = p ^ d - p
	goto f
g:
	i = 1
	m.StepsLeft = c - 1
	N = Fn4221(m, e, i, i)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == i {
		goto j
	}
	b = N
	goto h
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j&16384 != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	s = j
	t = 1
l:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = t
	if d < 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return b
k:
	r = j&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = r
	t = f
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = s & -8193
	goto n
}
func Fn4268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, L, N, O, P, Q, f, R, S, T, U, g, c, v, w, V int32
	var W, X, Y, Z, aa, ab, l, ac, ad, n, x, h, o, ae, y, z int32
	var af, ag, d, ah, ai, A, aj, ak, al, am, an, p, ao, ap, aq, i int32
	var q, B, ar, as, at, au, av, aw, ax, r, ay, az, C, e, aA, D int32
	var aB, aC, s, aD, aE, t, aF, E, aG, aH, F, G, aI, aJ, aK, aL int32
	var aM, aN, u, aO, aP, aQ, H, aR, aS, aT, I, J, K, aU, aV, aW int32
	var aX, aY, aZ, j, a0, a1, a2 int32
	k = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	g = l0
	c = l1
	v = k
	w = k
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	l = k
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	h = v
	o = w
i:
	ae = m.G1
	y = 0
	if base.B2i32(ae == y)|base.B2i32(l == y) != 0 {
		goto j
	}
	d = h
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
m:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
a:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = R
	c = U
	v = S
	w = T
	goto e
b:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = K
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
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
	l = ab
	goto g
h:
	ad = m.G0
	n = ad - 16
	m.G0 = n
	if c != 0 {
		goto r
	}
	x = 0
s:
	h = x
	o = n
	goto i
r:
	x = n + 12
	goto s
j:
	z = 0
	m.StepsLeft = b - 1
	af = Fn4255(m, g, -1, h, z, c, 7)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		J = h
		K = z
		goto b
	}
	d = af
	goto k
l:
	if c != 0 {
		goto a
	}
	if d != 2 {
		goto a
	}
	goto m
n:
	A = 0
	aj = m.G1
	if aj == 2 {
		goto t
	}
	i = g
	q = 25365344
	B = A
u:
	ar = m.G1
	if ar == 2 {
		goto v
	}
	r = A
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
	e = B
y:
	aA = m.G1
	D = 0
	if base.B2i32(aA == D)|base.B2i32(r == D) != 0 {
		goto z
	}
	s = i
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	t = s
C:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(r == 1) != 0 {
		goto D
	}
E:
	aH = m.G1
	if aH == 0 {
		goto F
	}
G:
	H = 1
	aR = m.G1
	if aR == H {
		J = d
		K = H
		goto b
	}
	goto o
t:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = ao
	q = aq
	B = ap
	goto u
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = G
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	goto G
v:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	r = ax
	goto w
x:
	az = m.G0
	C = az - 16
	m.G0 = C
	e = C
	goto y
z:
	m.StepsLeft = b - 1
	aB = Fn9564(m, i)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		F = i
		G = 0
		goto c
	}
	s = aB
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	aE = *(*int32)(unsafe.Add(a, _consts[34]))
	t = aE
	goto C
D:
	m.StepsLeft = b - 1
	Fn5083(m, t, 25385408, e)
	a = m.M
	b = m.StepsLeft
	E = 1
	aG = m.G1
	if aG == E {
		F = t
		G = E
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = o + 16
	if d == 2 {
		goto H
	}
	I = d
I:
	m.StepsLeft = b
	return I
H:
	I = 1
	goto I
}
func Fn4330(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, u, v, w, x, y, k, z, A, e, h, B, C, D, E, F int32
	var G, H, i, I, l, J, K, c, L, n, N, f, O, g, P, Q int32
	var d, R, o, S, p, q, r, s, T, U, V, W, X, Y, t, Z int32
	var aa, ab int32
	j = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	e = l0
	h = j
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	i = j
e:
	I = m.G1
	l = 0
	if base.B2i32(I == l)|base.B2i32(i == l) != 0 {
		goto f
	}
	c = e
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	f = h
i:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
	d = f
k:
	R = m.G1
	if R == 0 {
		goto l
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
	e = z
	h = A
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
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 8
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
	i = H
	goto e
f:
	m.StepsLeft = b - 1
	J = Fn4329(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		q = e
		r = h
		s = 0
		goto a
	}
	c = J
	goto g
h:
	if !(uint32(c) <= 1073741823) {
		N = *(*int32)(unsafe.Add(a, _consts[6]))
		f = N
		goto i
	}
	n = 1
	m.StepsLeft = b
	return c<<(uint(n)%32) | n
j:
	g = 1
	m.StepsLeft = b - 1
	P = Fn4221(m, f, g, g)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == g {
		q = c
		r = f
		s = g
		goto a
	}
	d = P
	goto k
l:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o&16384 != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	p = 1
n:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = p
	m.StepsLeft = b
	return d
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = o&-16744449 | 32768
	p = c
	goto n
}
func Fn4388(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ao, ap, aq, ar, as, p, at, au, av, c, q, N, aw, ax, ay int32
	var az, aA, aB, aC, r, aD, aE, O, P, d, e, Q, R, aF, S, s int32
	var aG, aH, aI, aJ, aK, h, aL, aM, aN, aO, t, u, i, T, aP, aQ int32
	var aR, aS, aT, aU, aV, U, aW, aX, f, v, w, aY, V, x, aZ, a0 int32
	var W, a1, a2, a3, a4, a5, a6, a7, j, a8, a9, ba, X, bb, Y, bc int32
	var k, bd, y, be, Z, aa, z, bf, bg, ab, ac, A, B, ad, ae, bh int32
	var C, bi, bj, bk, bl, bm, l, bn, bo, bp, bq, D, E, F, af, br int32
	var bs, bt, bu, bv, bw, bx, ag, by, bz, g, G, H, bA, ah, I, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, n, bK, bL, bM, ai, bN, bO, J int32
	var bP, K, bQ, aj, ak, al, am, an, bR, bS, bT, bU, bV, bW, L, bX int32
	var bY, bZ int32
	_ = bB
	o = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	c = l0
	q = o
	N = o
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	r = o
g:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto h
	}
	O = c + 52
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	d = P
	e = O
	Q = base.B2i32(P == 0)
i:
	if Q != 0 {
		goto j
	}
	R = 1
k:
	if R != 0 {
		goto l
	}
	z = d
m:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto n
	}
	ab = c + 48
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	A = ab
	B = ac
	ad = base.B2i32(ac == 0)
o:
	if ad != 0 {
		goto p
	}
	ae = 1
q:
	if ae != 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	au = *(*int32)(unsafe.Add(a, uint32(p)+8))
	av = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = at
	q = av
	N = au
	goto e
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = an
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = am
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 12
	m.StepsLeft = b
	return
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	r = aC
	goto g
h:
	d = q
	e = N
	Q = q
	goto i
j:
	R = aD
	goto k
l:
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(r == S) != 0 {
		goto t
	}
	Y = d
u:
	bc = m.G1
	if bc == 0 {
		goto v
	}
	aa = Y
w:
	z = aa
	goto m
t:
	s = 0
	aG = m.G1
	if aG == 2 {
		goto x
	}
	t = d
	u = 2114
	i = s
	T = s
y:
	aP = m.G1
	if aP == 2 {
		goto z
	}
	U = s
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	v = u
	w = T
C:
	aY = m.G1
	V = 0
	if base.B2i32(aY == V)|base.B2i32(U == V) != 0 {
		goto D
	}
	W = i
E:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		ak = c
		al = d
		am = e
		an = 0
		goto a
	}
	Y = X
	goto u
x:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = aL
	u = aM
	i = aN
	T = aO
	goto y
G:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = x
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	X = 0
	goto b
z:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	U = aV
	goto A
B:
	aX = m.G0
	f = aX - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	v = f + 8
	w = f
	goto C
D:
	x = 0
	m.StepsLeft = b - 1
	aZ = Fn9468(m, t, 4478, x, v, x)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto G
	}
	W = aZ
	goto E
F:
	m.G0 = w + 16
	X = W
	goto b
v:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(k+20)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 5 <= uint32(y) {
		goto H
	}
	Z = 0
I:
	m.StepsLeft = b - 1
	Fn5847(m, bd, int32(int64(Z)+int64(int32(12)<<(uint(y)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, k, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	aa = k
	goto w
H:
	be = *(*int32)(unsafe.Add(a, uint32(y<<3)+uint32(_consts[35])))
	Z = be << 2
	goto I
n:
	A = c
	B = e
	ad = z
	goto o
p:
	ae = bf
	goto q
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 1) != 0 {
		goto J
	}
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
M:
	goto s
J:
	C = 0
	bi = m.G1
	if bi == 2 {
		goto N
	}
	D = B
	E = 2115
	F = C
	af = C
O:
	br = m.G1
	if br == 2 {
		goto P
	}
	ag = C
Q:
	by = m.G1
	if by == 0 {
		goto R
	}
	G = E
	H = af
S:
	bA = m.G1
	ah = 0
	if base.B2i32(bA == ah)|base.B2i32(ag == ah) != 0 {
		goto T
	}
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = 1
	bN = m.G1
	if bN == ai {
		ak = A
		al = z
		am = B
		an = ai
		goto a
	}
	goto K
N:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	D = bn
	E = bo
	F = bp
	af = bq
	goto O
W:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = I
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	goto c
P:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ag = bx
	goto Q
R:
	bz = m.G0
	g = bz - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	G = g + 8
	H = g
	goto S
T:
	I = 0
	m.StepsLeft = b - 1
	bB = Fn9468(m, D, 4478, I, G, I)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto W
	}
	goto U
V:
	m.G0 = H + 16
	goto c
L:
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	bP = *(*int32)(unsafe.Add(a, uint32(J+20)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 5 <= uint32(K) {
		goto X
	}
	aj = 0
Y:
	m.StepsLeft = b - 1
	Fn5847(m, bP, int32(int64(aj)+int64(int32(12)<<(uint(K)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, J, 24)
	a = m.M
	b = m.StepsLeft
	goto M
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(K<<3)+uint32(_consts[35])))
	aj = bQ << 2
	goto Y
}
func Fn4503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, O, P, Q, R, S, f, T, U, V, W, X, c, i, l, v int32
	var n, Y, Z, aa, ab, ac, ad, ae, o, af, ag, w, e, ah, x, y int32
	var ai, aj, ak, al, am, an, ao, d, ap, aq, ar, as, at, au, av, z int32
	var aw, A, ax, ay, az, B, aA, aB, p, aC, C, aD, aE, aF, aG, aH int32
	var aI, aJ, D, aK, aL, aM, aN, aO, q, aP, r, aQ, aR, E, g, j int32
	var aS, F, s, aT, G, t, H, u, aU, I, aV, aW, J, K, L, N int32
	var aX, aY, aZ, a0, a1, a2, h, a3, a4, a5 int32
	k = 0
	O = m.G1
	if O == 2 {
		goto f
	}
	c = l0
	i = l1
	l = l2
	v = k
	n = k
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	o = k
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	e = v
k:
	ah = m.G1
	x = 0
	if base.B2i32(ah == x)|base.B2i32(o == x) != 0 {
		goto l
	}
	r = i
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	H = c
	u = n
o:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	m.StepsLeft = b
	return
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 20
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = T
	i = X
	l = U
	v = V
	n = W
	goto g
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = N
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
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
	o = ae
	goto i
j:
	ag = m.G0
	w = ag - 16
	m.G0 = w
	e = w
	goto k
l:
	y = 0
	ai = m.G1
	if ai == 2 {
		goto s
	}
	d = i
t:
	ap = m.G1
	if ap == 2 {
		goto u
	}
	z = y
v:
	aw = m.G1
	if aw != 0 {
		goto w
	}
	A = base.B2i32(d == 0)
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
z:
	az = m.G1
	B = 0
	if base.B2i32(az == B)|base.B2i32(z == B) != 0 {
		goto A
	}
	p = d
B:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	C = p
D:
	aD = m.G1
	if aD == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		J = c
		K = i
		L = n
		N = 0
		goto c
	}
	r = q
	goto m
s:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	d = ao
	goto t
F:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + D
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = d
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + D
	q = 0
	goto b
u:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	z = av
	goto v
w:
	A = y
	goto x
y:
	if A != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay&31 != 4 {
		C = d
		goto D
	}
d:
	goto z
A:
	m.StepsLeft = b - 1
	aA = Fn7657(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto F
	}
	p = aA
	goto B
C:
	q = p
	goto b
E:
	m.StepsLeft = b - 1
	aE = Fn7640(m, C)
	a = m.M
	b = m.StepsLeft
	q = aE
	goto b
n:
	aR = *(*int32)(unsafe.Add(a, _consts[34]))
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	g = c + 4
a:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto G
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if aS&8220 != 0 {
		goto H
	}
	G = j
I:
	t = G
J:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	H = t
	u = aR
	goto o
e:
	switch c {
	case 0:
		g = 28510868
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
	E = 28512348
N:
	g = E
	goto a
L:
	g = 28510864
	goto a
K:
	g = 28510860
	goto a
M:
	E = 28510796
	goto N
G:
	t = 0
	goto J
H:
	F = j
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(F+20)))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aT&8220 != 0 {
		F = s
		goto O
	}
	G = s
	goto I
p:
	m.StepsLeft = b - 1
	Fn5083(m, u, 25208106, e)
	a = m.M
	b = m.StepsLeft
	I = 1
	aV = m.G1
	if aV == I {
		J = H
		K = r
		L = u
		N = I
		goto c
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, c, R, S, T, U, V, d, g, u, n int32
	var o, W, h, X, Y, Z, aa, ab, ac, ad, p, ae, v, w, af, ag int32
	var ah, ai, aj, i, ak, al, am, an, j, q, r, x, ao, ap, aq, ar int32
	var as, at, au, y, av, aw, s, ax, z, t, ay, az, A, aA, aB, aC int32
	var aD, aE, aF, aG, k, aH, aI, aJ, B, aK, l, aL, aM, C, D, E int32
	var aN, aO, F, aP, G, aQ, H, I, aR, J, K, aS, aT, aU, aV, aW int32
	var aX, e, aY, aZ, a0 int32
	f = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	g = l1
	u = f
	n = f
	o = f
d:
	W = m.G1
	if W != 0 {
		goto e
	}
	h = 2
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	p = f
h:
	ae = m.G1
	v = 0
	if base.B2i32(ae == v)|base.B2i32(p == v) != 0 {
		goto i
	}
	l = n
j:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto k
	}
	C = base.B2i32(l&-9 == 2)
l:
	if C != 0 {
		goto m
	}
	D = 1
n:
	if D != 0 {
		goto o
	}
	I = h
p:
	aR = m.G1
	if aR == 0 {
		goto q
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
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = R
	g = V
	u = S
	n = T
	o = U
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = K
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
	m.StepsLeft = b
	return 0
e:
	h = u
	goto f
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	p = ad
	goto h
i:
	w = 0
	af = m.G1
	if af == 2 {
		goto r
	}
	j = 2142
	q = d
	r = g
	x = w
s:
	ao = m.G1
	if ao == 2 {
		goto t
	}
	y = w
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	s = x
w:
	ax = m.G1
	z = 0
	if base.B2i32(ax == z)|base.B2i32(y == z) != 0 {
		goto x
	}
	A = j
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		J = n
		K = 0
		goto a
	}
	l = B
	goto j
r:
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
	q = al
	r = am
	x = an
	goto s
A:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = t
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	B = 0
	goto b
t:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	y = au
	goto u
v:
	m.StepsLeft = b - 1
	aw = Fn5304(m)
	a = m.M
	b = m.StepsLeft
	s = aw
	goto w
x:
	t = 0
	m.StepsLeft = b - 1
	ay = Fn10271(m, j, q, t, r, t, s)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto A
	}
	A = ay
	goto y
z:
	B = A
	goto b
k:
	C = o
	goto l
m:
	D = aL
	goto n
o:
	E = 1
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == E) != 0 {
		goto B
	}
	G = d
C:
	aQ = m.G1
	if aQ != 0 {
		goto D
	}
	H = E - G<<1
E:
	I = H
	goto p
B:
	m.StepsLeft = b - 1
	aO = Fn4236(m, l, d, g)
	a = m.M
	b = m.StepsLeft
	F = 1
	aP = m.G1
	if aP == F {
		J = l
		K = F
		goto a
	}
	G = aO
	goto C
D:
	H = h
	goto E
q:
	m.StepsLeft = b
	return I
}
func Fn4553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, S, T, U, V, W, d, X, Y, Z, aa, c, l, z, n, ab int32
	var ac, ad, ae, af, ag, ah, o, ai, e, aj, A, B, C, ak, D, E int32
	var p, f, g, al, F, G, am, an, q, ao, h, r, s, ap, H, aq int32
	var ar, as, at, au, t, av, aw, ax, i, u, v, ay, az, aA, aB, aC int32
	var aD, aE, w, aF, I, aG, aH, x, aI, J, aJ, aK, K, L, aL, aM int32
	var aN, aO, aP, aQ, y, aR, aS, aT, N, aU, aV, O, P, Q, R, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	k = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	c = l0
	l = l2
	z = k
	n = k
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	o = k
g:
	ai = m.G1
	if ai != 0 {
		goto h
	}
	e = base.B2i32(c <= 0)
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	p = c
	f = e
	g = n
k:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(o == F) != 0 {
		goto l
	}
	q = p
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	h = q
	r = f
	s = g
a:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = X
	l = Y
	z = Z
	n = aa
	goto e
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = R
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	e = z
	goto i
j:
	if e != 0 {
		h = c
		r = e
		s = n
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = 10
	if c != 1 {
		goto r
	}
	D = c
	E = B
s:
	p = D
	f = E
	g = A
	goto k
r:
	if c != 2 {
		h = c
		r = B
		s = A
		goto a
	}
	C = l1 + 4
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	D = C
	E = ak
	goto s
l:
	G = 1
	m.StepsLeft = b - 1
	am = Fn4552(m, l, g, f, G)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == G {
		O = p
		P = f
		Q = g
		R = 0
		goto b
	}
	q = am
	goto m
n:
	m.StepsLeft = b
	return q
o:
	H = 2
	aq = m.G1
	if aq == H {
		goto t
	}
	i = h
	u = 1
	v = H
u:
	ay = m.G1
	if ay == 2 {
		goto v
	}
	w = 0
w:
	aF = m.G1
	I = 0
	if base.B2i32(aF == I)|base.B2i32(w == I) != 0 {
		goto x
	}
	x = i
y:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(w == 1) != 0 {
		goto z
	}
A:
	aK = m.G1
	if aK == 0 {
		goto B
	}
C:
	N = 1
	aU = m.G1
	if aU == N {
		O = h
		P = r
		Q = s
		R = N
		goto b
	}
	goto p
t:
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
	v = ax
	goto u
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = L
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = K
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
	goto C
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	w = aE
	goto w
x:
	m.StepsLeft = b - 1
	aG = Fn10865(m, i, u, v)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		K = i
		L = 0
		goto c
	}
	x = aG
	goto y
z:
	m.StepsLeft = b - 1
	Fn5257(m, x)
	a = m.M
	b = m.StepsLeft
	J = 1
	aJ = m.G1
	if aJ == J {
		K = x
		L = J
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4555(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, af, ag, ah, ai, aj, r, ak, al, am, g, D, E, an, ao, ap int32
	var aq, ar, as, at, s, au, av, t, F, h, u, aw, G, v, ax, ay int32
	var az, aA, aB, e, aC, aD, aE, aF, aG, aH, w, i, j, k, H, I int32
	var aI, aJ, aK, aL, aM, aN, aO, x, aP, aQ, y, J, aR, aS, aT, l int32
	var n, z, aU, K, L, aV, aW, c, aX, aY, N, o, p, A, aZ, O int32
	var P, Q, a0, R, S, T, U, a1, V, a2, a3, W, X, Y, Z, a4 int32
	var a5, a6, a7, a8, a9, f, ba, bb, bc, aa, bd, d, be, B, bf, bg int32
	var bh, ab, bi, bj, ac, ad, ae, bk, bl, bm, bn, bo, bp, C, bq, br int32
	var bs int32
	q = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	g = l0
	D = q
	E = q
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	s = q
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	h = D
	u = E
k:
	aw = m.G1
	G = 0
	if base.B2i32(aw == G)|base.B2i32(s == G) != 0 {
		goto l
	}
	d = g
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	B = h
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
a:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = ak
	D = al
	E = am
	goto g
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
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
	s = at
	goto i
j:
	av = m.G0
	t = av - 16
	m.G0 = t
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	h = F
	u = t
	goto k
l:
	v = 0
	ax = m.G1
	if ax == 2 {
		goto t
	}
	w = h
	i = g
	j = 14
	k = 20
	H = v
	I = v
u:
	aI = m.G1
	if aI == 2 {
		goto v
	}
	x = v
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	l = w
	n = H
	z = I
y:
	aU = m.G1
	K = 0
	if base.B2i32(aU == K)|base.B2i32(x == K) != 0 {
		goto z
	}
	c = l
A:
	aX = m.G1
	aY = m.G1
	if aY != 0 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if c&3 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o&31 != 26 {
		goto b
	}
	if o&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o & -131078
	P = o
	Q = N
C:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	R = P
	S = Q
	T = base.B2i32(a0&64 == 0)
D:
	if T != 0 {
		goto E
	}
	U = 1
F:
	if U != 0 {
		goto G
	}
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G1
	if bd == 1 {
		ac = g
		ad = h
		ae = 0
		goto c
	}
	d = aa
	goto m
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = aC
	i = aH
	j = aD
	k = aE
	H = aF
	I = aG
	goto u
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	aa = 0
	goto d
v:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = aO
	goto w
x:
	aQ = m.G0
	y = aQ - 16
	m.G0 = y
	J = 12
	aR = *(*int32)(unsafe.Add(a, uint32(w+28)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+J)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+328)))
	l = aT
	n = y
	z = y + J
	goto y
z:
	L = 1
	m.StepsLeft = b - 1
	aV = Fn5646(m, l, i, j, L, k, z)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == L {
		W = l
		X = j
		Y = k
		Z = 0
		goto e
	}
	c = aV
	goto A
B:
	R = j
	S = k
	T = i
	goto D
b:
	p = int32(uint32(N-12) >> 2)
	A = 127
	aZ = base.B2i32(uint32(p) < uint32(A))
	if uint32(p) < uint32(A) {
		goto J
	}
	O = A
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = O<<19 | 1610612736
	P = aZ
	Q = p
	goto C
J:
	O = p
	goto K
E:
	U = aX
	goto F
G:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(x == 1) != 0 {
		goto L
	}
M:
	goto H
L:
	m.StepsLeft = b - 1
	Fn5647(m, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	a2 = m.G1
	if a2 == V {
		W = c
		X = R
		Y = S
		Z = V
		goto e
	}
	goto M
I:
	m.G0 = n + 16
	aa = c
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 4294967297
	B = base.B2i32(d == 0)
	goto o
p:
	if B != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bg&8 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn10625(m, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bi = m.G1
	if bi == ab {
		ac = d
		ad = B
		ae = ab
		goto c
	}
	goto a
s:
	m.G0 = u + 16
	m.StepsLeft = b
	return d
}
func Fn4592(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, af, ag, ah, ai, aj, r, ak, al, am, g, D, E, an, ao, ap int32
	var aq, ar, as, at, s, au, av, t, F, h, u, aw, G, v, ax, ay int32
	var az, aA, aB, e, aC, aD, aE, aF, aG, aH, w, i, j, k, H, I int32
	var aI, aJ, aK, aL, aM, aN, aO, x, aP, aQ, y, J, aR, aS, aT, l int32
	var n, z, aU, K, L, aV, aW, c, aX, aY, N, o, p, A, aZ, O int32
	var P, Q, a0, R, S, T, U, a1, V, a2, a3, W, X, Y, Z, a4 int32
	var a5, a6, a7, a8, a9, f, ba, bb, bc, aa, bd, d, be, B, bf, bg int32
	var bh, ab, bi, bj, ac, ad, ae, bk, bl, bm, bn, bo, bp, C, bq, br int32
	var bs int32
	q = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	g = l0
	D = q
	E = q
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	s = q
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	h = D
	u = E
k:
	aw = m.G1
	G = 0
	if base.B2i32(aw == G)|base.B2i32(s == G) != 0 {
		goto l
	}
	d = g
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	B = h
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
a:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = ak
	D = al
	E = am
	goto g
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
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
	s = at
	goto i
j:
	av = m.G0
	t = av - 16
	m.G0 = t
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	h = F
	u = t
	goto k
l:
	v = 0
	ax = m.G1
	if ax == 2 {
		goto t
	}
	w = h
	i = g
	j = 14
	k = 20
	H = v
	I = v
u:
	aI = m.G1
	if aI == 2 {
		goto v
	}
	x = v
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	l = w
	n = H
	z = I
y:
	aU = m.G1
	K = 0
	if base.B2i32(aU == K)|base.B2i32(x == K) != 0 {
		goto z
	}
	c = l
A:
	aX = m.G1
	aY = m.G1
	if aY != 0 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if c&3 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o&31 != 26 {
		goto b
	}
	if o&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o & -131078
	P = o
	Q = N
C:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	R = P
	S = Q
	T = base.B2i32(a0&64 == 0)
D:
	if T != 0 {
		goto E
	}
	U = 1
F:
	if U != 0 {
		goto G
	}
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G1
	if bd == 1 {
		ac = g
		ad = h
		ae = 0
		goto c
	}
	d = aa
	goto m
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = aC
	i = aH
	j = aD
	k = aE
	H = aF
	I = aG
	goto u
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	aa = 0
	goto d
v:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = aO
	goto w
x:
	aQ = m.G0
	y = aQ - 16
	m.G0 = y
	J = 12
	aR = *(*int32)(unsafe.Add(a, uint32(w+28)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+J)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+328)))
	l = aT
	n = y
	z = y + J
	goto y
z:
	L = 1
	m.StepsLeft = b - 1
	aV = Fn5646(m, l, i, j, L, k, z)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == L {
		W = l
		X = j
		Y = k
		Z = 0
		goto e
	}
	c = aV
	goto A
B:
	R = j
	S = k
	T = i
	goto D
b:
	p = int32(uint32(N-12) >> 2)
	A = 127
	aZ = base.B2i32(uint32(p) < uint32(A))
	if uint32(p) < uint32(A) {
		goto J
	}
	O = A
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = O<<19 | 1610612736
	P = aZ
	Q = p
	goto C
J:
	O = p
	goto K
E:
	U = aX
	goto F
G:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(x == 1) != 0 {
		goto L
	}
M:
	goto H
L:
	m.StepsLeft = b - 1
	Fn5647(m, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	a2 = m.G1
	if a2 == V {
		W = c
		X = R
		Y = S
		Z = V
		goto e
	}
	goto M
I:
	m.G0 = n + 16
	aa = c
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 12884901889
	B = base.B2i32(d == 0)
	goto o
p:
	if B != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bg&8 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn10625(m, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bi = m.G1
	if bi == ab {
		ac = d
		ad = B
		ae = ab
		goto c
	}
	goto a
s:
	m.G0 = u + 16
	m.StepsLeft = b
	return d
}
func Fn4696(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, T, U, V, W, X, x, Y, Z, y, j, aa, ab, ac, ad, ae int32
	var af, ag, d, ah, z, A, B, C, k, D, E, F, l, G, H, ai int32
	var e, aj, I, J, ak, al, am, an, ao, n, ap, aq, ar, f, o, K int32
	var as, at, au, av, aw, ax, ay, L, az, aA, p, aB, N, aC, aD, O int32
	var aE, aF, aG, aH, aI, aJ, aK, q, aL, aM, aN, P, aO, c, aP, g int32
	var aQ, Q, aR, r, s, aS, R, aT, h, aU, aV, t, aW, aX, u, v int32
	var w, aY, aZ, a0, a1, a2, a3, S, a4, a5, a6 int32
	i = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	y = i
	j = i
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	d = i
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	e = y
j:
	aj = m.G1
	I = 0
	if base.B2i32(aj == I)|base.B2i32(d == I) != 0 {
		goto k
	}
	c = e
l:
	aP = m.G1
	if aP != 0 {
		goto m
	}
	g = base.B2i32(c == 0)
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	s = g
p:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	h = s
a:
	aU = m.G1
	if aU == 0 {
		goto s
	}
	t = h
t:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
c:
	m.StepsLeft = b
	return
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = Y
	j = Z
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = w
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = v
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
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
	d = ag
	goto h
i:
	z = 27930739
	A = 27930740
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	C = z + B
	k = A + B
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = k
		goto v
	}
	F = C
	l = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = F + G
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ai != 0 {
		F = H
		l = l + G
		goto w
	}
	e = H - 27930744
	goto j
k:
	J = 0
	ak = m.G1
	if ak == 2 {
		goto x
	}
	f = 27930744
	o = e
	K = J
y:
	as = m.G1
	if as == 2 {
		goto z
	}
	L = J
A:
	az = m.G1
	if az == 0 {
		goto B
	}
	p = K
C:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(L == N) != 0 {
		goto D
	}
	O = f
E:
	aE = m.G1
	if aE == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aO = m.G1
	if aO == 1 {
		u = e
		v = j
		w = 0
		goto b
	}
	c = P
	goto l
x:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = ap
	o = aq
	K = ar
	goto y
G:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	P = 0
	goto d
z:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	L = ay
	goto A
B:
	aA = *(*int32)(unsafe.Add(a, _consts[37]))
	p = aA
	goto C
D:
	m.StepsLeft = b - 1
	aC = Fn9569(m, p, f, o, 2)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto G
	}
	O = aC
	goto E
F:
	P = O
	goto d
m:
	g = j
	goto n
o:
	if g != 0 {
		h = g
		goto a
	}
	Q = c & 3
	if Q != 0 {
		h = Q
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = aR & 8
	if r != 0 {
		h = r
		goto a
	}
	s = r
	goto p
q:
	m.StepsLeft = b - 1
	Fn10625(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	aT = m.G1
	if aT == R {
		u = c
		v = s
		w = R
		goto b
	}
	goto r
s:
	aV = *(*int32)(unsafe.Add(a, _consts[38]))
	t = aV
	goto t
u:
	m.StepsLeft = b - 1
	Fn10801(m, t, 25314924, c)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		u = c
		v = t
		w = 2
		goto b
	}
	goto c
	goto c
}
func Fn4737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, au, av, aw, ax, ay, k, az, aA, aB, aC, h, l, i, R, aD int32
	var aE, aF, aG, aH, aI, aJ, v, aK, aL, S, w, T, aM, aN, n, aO int32
	var aP, x, U, aQ, V, aR, aS, o, aT, W, p, aU, X, Y, aV, aW int32
	var aX, aY, aZ, d, a0, a1, a2, a3, a4, a5, q, y, z, A, B, Z int32
	var a6, a7, a8, a9, ba, bb, bc, aa, bd, be, C, bf, ab, bg, bh, ac int32
	var bi, bj, bk, bl, bm, bn, bo, e, bp, bq, br, ad, bs, D, bt, E int32
	var ae, bu, af, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, F int32
	var r, G, s, H, ag, bG, bH, bI, bJ, bK, bL, bM, I, bN, bO, c int32
	var J, t, K, j, bP, ah, L, bQ, ai, aj, bR, bS, N, bT, ak, O int32
	var P, bU, bV, al, bW, bX, am, an, ao, ap, bY, bZ, b0, b1, b2, b3 int32
	var g, b4, b5, b6, aq, b7, b8, ar, as, at, b9, ca, cb, cc, cd, ce int32
	var u, cf, cg, ch int32
	_ = bV
	Q = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	h = l0
	l = l1
	i = l2
	R = Q
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	v = Q
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	n = R
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
	p = n
l:
	aU = m.G1
	X = 0
	if base.B2i32(aU == X)|base.B2i32(v == X) != 0 {
		goto m
	}
	D = h
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	E = D
	ae = p
p:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = az
	l = aC
	i = aA
	R = aB
	goto f
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = at
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = as
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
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
	v = aJ
	goto h
i:
	aL = m.G0
	S = 16
	w = aL - S
	m.G0 = w
	m.StepsLeft = b - 1
	T = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = T
	aM = *(*int32)(unsafe.Add(a, uint32(T+8)))
	m.StepsLeft = b - 1
	aN = Fn10846(m, aM)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + S
	n = base.B2i32(aN != 0)
	goto j
k:
	if n != 0 {
		E = h
		ae = n
		goto p
	}
	aP = m.G0
	x = aP - 16
	m.G0 = x
	m.StepsLeft = b - 1
	U = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = U
	aQ = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	V = Fn10870(m, aQ)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto t
	}
	o = 0
u:
	m.G0 = x + 16
	if o&1 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aT = Fn10019(m, o)
	a = m.M
	b = m.StepsLeft
	W = aT
w:
	p = W
	goto l
t:
	aR = *(*int32)(unsafe.Add(a, uint32(V+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+32)))
	o = aS
	goto u
v:
	W = o<<8 | 14
	goto w
m:
	Y = 0
	aV = m.G1
	if aV == 2 {
		goto x
	}
	q = i
	y = p
	z = h
	A = l
	B = 2283
	Z = Y
y:
	a6 = m.G1
	if a6 == 2 {
		goto z
	}
	aa = Y
A:
	bd = m.G1
	if bd == 0 {
		goto B
	}
	C = Z
C:
	bf = m.G1
	ab = 0
	if base.B2i32(bf == ab)|base.B2i32(aa == ab) != 0 {
		goto D
	}
	ac = q
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		ar = h
		as = p
		at = 0
		goto a
	}
	D = ad
	goto n
x:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = a0
	y = a1
	z = a2
	A = a3
	B = a4
	Z = a5
	goto y
G:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	ad = 0
	goto b
z:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	aa = bc
	goto A
B:
	m.StepsLeft = b - 1
	be = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	C = be
	goto C
D:
	m.StepsLeft = b - 1
	bg = Fn4917(m, q, y, z, A, B, C)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto G
	}
	ac = bg
	goto E
F:
	ad = ac
	goto b
o:
	m.StepsLeft = b
	return D
q:
	af = 0
	bv = m.G1
	if bv == 2 {
		goto H
	}
	F = i
	r = 3169
	G = l
	s = 2327
	H = 1
	ag = af
I:
	bG = m.G1
	if bG == 2 {
		goto J
	}
	I = af
K:
	bN = m.G1
	if bN == 0 {
		goto L
	}
	t = F
	K = G
	j = ag
M:
	bP = m.G1
	if t != 0 {
		goto N
	}
	ah = 1
O:
	L = 0
	bQ = m.G1
	if base.B2i32(bQ == L)|base.B2i32(I == L) != 0 {
		goto P
	}
	ai = L
Q:
	if ai != 0 {
		goto R
	}
	N = K
S:
	bT = m.G1
	if bT == 0 {
		goto T
	}
	O = t
	P = r
U:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(I == 1) != 0 {
		goto V
	}
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = 1
	b7 = m.G1
	if b7 == aq {
		ar = E
		as = ae
		at = aq
		goto a
	}
	goto r
H:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = bA
	r = bB
	G = bC
	s = bD
	H = bE
	ag = bF
	goto I
d:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ap
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	goto c
J:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	I = bM
	goto K
L:
	bO = m.G0
	c = bO - 32
	m.G0 = c
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	t = base.B2i32(s == J)
	K = J
	j = c
	goto M
N:
	ah = bP
	goto O
P:
	ai = ah
	goto Q
R:
	aj = 0
	m.StepsLeft = b - 1
	bR = Fn8111(m, s, H, aj, -1)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		am = t
		an = r
		ao = K
		ap = aj
		goto d
	}
	N = bR
	goto S
T:
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ak
	O = j + 8
	P = ak
	goto U
V:
	m.StepsLeft = b - 1
	bV = Fn11106(m, 5067, O, N, P)
	a = m.M
	b = m.StepsLeft
	al = 1
	bW = m.G1
	if bW == al {
		am = O
		an = P
		ao = N
		ap = al
		goto d
	}
	goto W
X:
	m.G0 = j + 32
	goto c
s:
	m.StepsLeft = b
	return i
}
func Fn4739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, au, av, aw, ax, ay, k, az, aA, aB, aC, h, l, i, S, aD int32
	var aE, aF, aG, aH, aI, aJ, v, aK, aL, T, w, U, aM, aN, n, aO int32
	var aP, x, V, aQ, W, aR, aS, o, aT, X, p, aU, Y, Z, aV, aW int32
	var aX, aY, aZ, d, a0, a1, a2, a3, a4, a5, q, y, z, A, B, aa int32
	var a6, a7, a8, a9, ba, bb, bc, ab, bd, be, C, bf, ac, bg, bh, ad int32
	var bi, bj, bk, bl, bm, bn, bo, e, bp, bq, br, ae, bs, D, bt, E int32
	var af, bu, F, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, G int32
	var r, H, s, I, ag, bG, bH, bI, bJ, bK, bL, bM, J, bN, bO, c int32
	var K, t, L, j, bP, ah, N, bQ, ai, aj, bR, bS, O, bT, ak, P int32
	var Q, bU, bV, al, bW, bX, am, an, ao, ap, bY, bZ, b0, b1, b2, b3 int32
	var g, b4, b5, b6, aq, b7, b8, ar, as, at, b9, ca, cb, cc, cd, ce int32
	var u, cf, cg, ch int32
	_ = bV
	R = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	h = l0
	l = l1
	i = l2
	S = R
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	v = R
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	n = S
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
	p = n
l:
	aU = m.G1
	Y = 0
	if base.B2i32(aU == Y)|base.B2i32(v == Y) != 0 {
		goto m
	}
	D = h
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	E = D
	af = p
p:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = az
	l = aC
	i = aA
	S = aB
	goto f
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = at
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = as
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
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
	v = aJ
	goto h
i:
	aL = m.G0
	T = 16
	w = aL - T
	m.G0 = w
	m.StepsLeft = b - 1
	U = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = U
	aM = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	aN = Fn10846(m, aM)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + T
	n = base.B2i32(aN != 0)
	goto j
k:
	if n != 0 {
		E = h
		af = n
		goto p
	}
	aP = m.G0
	x = aP - 16
	m.G0 = x
	m.StepsLeft = b - 1
	V = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = V
	aQ = *(*int32)(unsafe.Add(a, uint32(V+8)))
	m.StepsLeft = b - 1
	W = Fn10870(m, aQ)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto t
	}
	o = 0
u:
	m.G0 = x + 16
	if o&1 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aT = Fn10019(m, o)
	a = m.M
	b = m.StepsLeft
	X = aT
w:
	p = X
	goto l
t:
	aR = *(*int32)(unsafe.Add(a, uint32(W+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+32)))
	o = aS
	goto u
v:
	X = o<<8 | 14
	goto w
m:
	Z = 0
	aV = m.G1
	if aV == 2 {
		goto x
	}
	q = i
	y = p
	z = h
	A = l
	B = 2283
	aa = Z
y:
	a6 = m.G1
	if a6 == 2 {
		goto z
	}
	ab = Z
A:
	bd = m.G1
	if bd == 0 {
		goto B
	}
	C = aa
C:
	bf = m.G1
	ac = 0
	if base.B2i32(bf == ac)|base.B2i32(ab == ac) != 0 {
		goto D
	}
	ad = q
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		ar = h
		as = p
		at = 0
		goto a
	}
	D = ae
	goto n
x:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = a0
	y = a1
	z = a2
	A = a3
	B = a4
	aa = a5
	goto y
G:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	ae = 0
	goto b
z:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ab = bc
	goto A
B:
	m.StepsLeft = b - 1
	be = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	C = be
	goto C
D:
	m.StepsLeft = b - 1
	bg = Fn4917(m, q, y, z, A, B, C)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto G
	}
	ad = bg
	goto E
F:
	ae = ad
	goto b
o:
	m.StepsLeft = b
	return D
q:
	F = 0
	bv = m.G1
	if bv == 2 {
		goto H
	}
	G = i
	r = 3169
	H = l
	s = 2328
	I = F
	ag = F
I:
	bG = m.G1
	if bG == 2 {
		goto J
	}
	J = F
K:
	bN = m.G1
	if bN == 0 {
		goto L
	}
	t = G
	L = H
	j = ag
M:
	bP = m.G1
	if t != 0 {
		goto N
	}
	ah = 1
O:
	N = 0
	bQ = m.G1
	if base.B2i32(bQ == N)|base.B2i32(J == N) != 0 {
		goto P
	}
	ai = N
Q:
	if ai != 0 {
		goto R
	}
	O = L
S:
	bT = m.G1
	if bT == 0 {
		goto T
	}
	P = t
	Q = r
U:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(J == 1) != 0 {
		goto V
	}
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = 1
	b7 = m.G1
	if b7 == aq {
		ar = E
		as = af
		at = aq
		goto a
	}
	goto r
H:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = bA
	r = bB
	H = bC
	s = bD
	I = bE
	ag = bF
	goto I
d:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ap
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	goto c
J:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	J = bM
	goto K
L:
	bO = m.G0
	c = bO - 32
	m.G0 = c
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	t = base.B2i32(s == K)
	L = K
	j = c
	goto M
N:
	ah = bP
	goto O
P:
	ai = ah
	goto Q
R:
	aj = 0
	m.StepsLeft = b - 1
	bR = Fn8111(m, s, I, aj, -1)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		am = t
		an = r
		ao = L
		ap = aj
		goto d
	}
	O = bR
	goto S
T:
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ak
	P = j + 8
	Q = ak
	goto U
V:
	m.StepsLeft = b - 1
	bV = Fn11106(m, 5067, P, O, Q)
	a = m.M
	b = m.StepsLeft
	al = 1
	bW = m.G1
	if bW == al {
		am = P
		an = Q
		ao = O
		ap = al
		goto d
	}
	goto W
X:
	m.G0 = j + 32
	goto c
s:
	m.StepsLeft = b
	return i
}
func Fn4757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, P, Q, R, e, S, T, U, V, A, f, g, h, W, X int32
	var Y, Z, aa, ab, ac, i, ad, j, ae, af, k, ag, B, ah, ai, C int32
	var aj, r, ak, s, al, am, an, ao, ap, l, aq, ar, as, at, d, n int32
	var D, t, au, av, aw, ax, ay, az, aA, u, aB, aC, o, aD, E, aE int32
	var aF, c, aG, v, aH, aI, F, aJ, aK, G, aL, H, I, J, aM, aN int32
	var aO, aP, aQ, aR, p, aS, aT, aU, w, K, aV, L, x, aW, aX, aY int32
	var aZ, y, z, a0, a1, a2, a3, a4, a5, q, a6, a7, a8 int32
	_ = aX
	N = m.G1
	if N == 2 {
		goto e
	}
	A = l0
	f = l1
	g = l2
	h = l3
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	i = 0
h:
	ad = m.G1
	if ad != 0 {
		goto i
	}
	j = 2
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	k = j
l:
	ag = m.G1
	B = 0
	if base.B2i32(ag == B)|base.B2i32(i == B) != 0 {
		goto m
	}
	C = k
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	r = C
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	L = r
r:
	x = L
s:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = S
	f = T
	g = U
	h = V
	goto f
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = z
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	i = ac
	goto h
i:
	j = A
	goto j
k:
	switch g {
	case 0:
		x = j
		goto s
	case 1:
	default:
		r = j
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	k = af
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn4031(m, f, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		y = k
		z = 0
		goto a
	}
	C = ah
	goto n
o:
	m.StepsLeft = b
	return 2
q:
	s = 0
	al = m.G1
	if al == 2 {
		goto w
	}
	d = g
	n = h
	D = s
	t = s
x:
	au = m.G1
	if au == 2 {
		goto y
	}
	u = s
z:
	aB = m.G1
	if aB == 0 {
		goto A
	}
	o = D
B:
	aD = m.G1
	E = 0
	if base.B2i32(aD == E)|base.B2i32(u == E) != 0 {
		goto C
	}
	c = o
D:
	aG = m.G1
	if aG != 0 {
		goto E
	}
	v = base.B2i32(d <= 0)
F:
	aH = m.G1
	if aH == 0 {
		goto G
	}
H:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(u == 1) != 0 {
		goto I
	}
J:
	aK = m.G1
	if aK == 0 {
		goto K
	}
b:
	aL = m.G1
	if aL == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = 1
	aV = m.G1
	if aV == K {
		y = r
		z = K
		goto a
	}
	L = w
	goto r
w:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aq
	n = at
	D = ar
	t = as
	goto x
d:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = J
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = I
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	w = 0
	goto c
y:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	u = aA
	goto z
A:
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	o = aC
	goto B
C:
	m.StepsLeft = b - 1
	aE = Fn4011(m, o, d)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		H = o
		I = t
		J = 0
		goto d
	}
	c = aE
	goto D
E:
	v = t
	goto F
G:
	if v != 0 {
		goto b
	}
	if n == 0 {
		goto b
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn4015(m, c, 0, d, n, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	aJ = m.G1
	if aJ == F {
		H = c
		I = v
		J = F
		goto d
	}
	goto J
K:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G&-4161537 | d<<15
	w = c
	goto c
L:
	w = c
	goto c
t:
	m.StepsLeft = b - 1
	aX = Fn4031(m, f, x)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		y = x
		z = 2
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return 2
}
func Fn4791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, aq, ar, as, at, i, au, av, aw, ax, p, q, r, j, ay, az int32
	var aA, aB, aC, aD, aE, s, aF, J, c, aG, aH, aI, aJ, aK, e, aL int32
	var aM, aN, aO, aP, t, u, K, L, N, aQ, aR, aS, aT, aU, aV, aW int32
	var v, aX, aY, O, w, x, aZ, P, Q, R, S, d, y, z, A, T int32
	var a0, U, a1, B, V, k, C, D, f, E, a2, W, X, a3, a4, l int32
	var a5, g, a6, Y, a7, Z, a8, aa, ab, a9, ba, bb, bc, bd, be, h int32
	var bf, bg, bh, ac, bi, F, bj, G, bk, ad, bl, H, n, bm, bn, ae int32
	var bo, bp, bq, br, bs, bt, bu, af, bv, bw, bx, by, bz, bA, bB, ag int32
	var bC, bD, ah, ai, I, bE, aj, bF, bG, bH, bI, bJ, bK, bL, ak, bM int32
	var bN, bO, bP, bQ, al, bR, bS, bT, bU, am, an, ao, bV, bW, bX, bY int32
	var bZ, b0, o, b1, b2, b3 int32
	ap = m.G1
	if ap == 2 {
		goto f
	}
	p = l0
	q = l1
	r = l2
	j = l3
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	s = 0
i:
	aF = m.G1
	J = 0
	if base.B2i32(aF == J)|base.B2i32(s == J) != 0 {
		goto j
	}
	F = p
k:
	bj = m.G1
	if bj != 0 {
		goto l
	}
	G = base.B2i32(F&-3 == 0)
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	H = G
	n = j
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
q:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
b:
	bU = m.G1
	if bU == 0 {
		goto w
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
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = au
	q = av
	r = aw
	j = ax
	goto g
c:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = an
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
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
	s = aE
	goto i
j:
	c = 0
	aG = m.G1
	if aG == 2 {
		goto x
	}
	t = r
	u = j
	K = c
	L = c
	N = c
y:
	aQ = m.G1
	if aQ == 2 {
		goto z
	}
	v = c
A:
	aX = m.G1
	if aX == 0 {
		goto B
	}
	S = c
	d = K
	y = L
	z = c
	A = N
	T = c
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	E = d
E:
	a2 = m.G1
	W = 0
	if base.B2i32(a2 == W)|base.B2i32(v == W) != 0 {
		goto F
	}
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	l = E
I:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(v == 1) != 0 {
		goto J
	}
	Z = l
K:
	a8 = m.G1
	if a8 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		am = p
		an = j
		ao = 0
		goto c
	}
	F = ac
	goto k
x:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = aL
	u = aM
	K = aN
	L = aP
	N = aO
	goto y
e:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ab
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	ac = 0
	goto d
z:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	v = aW
	goto A
B:
	aY = m.G0
	O = 16
	w = aY - O
	m.G0 = w
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	aZ = *(*int32)(unsafe.Add(a, uint32(x+8)))
	P = *(*int32)(unsafe.Add(a, uint32(aZ+O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Q & 2147418113
	S = base.B2i32(R == 858980353)
	d = P
	y = x
	z = R
	A = w
	T = Q
	goto C
D:
	if S != 0 {
		f = d
		goto a
	}
	if z == 1145307137 {
		f = d
		goto a
	}
	if T&2 == 0 {
		goto M
	}
	k = d
	C = z
N:
	if C == 858980353 {
		f = k
		goto a
	}
	if C == 1145307137 {
		f = k
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(k-4)))
	if D != 0 {
		l = D
		goto I
	}
	f = D
a:
	E = f
	goto E
M:
	U = d
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(U-4)))
	B = a1 & -4
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V&2 == 0 {
		U = B
		goto O
	}
	k = B
	C = V & 2147418113
	goto N
F:
	X = 0
	m.StepsLeft = b - 1
	Fn10886(m, 25235675, 2, X)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		aa = E
		ab = X
		goto e
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	g = 0
	m.StepsLeft = b - 1
	a6 = Fn11097(m, y, l, t, u, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a7 = m.G1
	if a7 == Y {
		aa = l
		ab = Y
		goto e
	}
	Z = a6
	goto K
L:
	m.G0 = A + 16
	ac = Z
	goto d
l:
	G = F
	goto m
n:
	if G != 0 {
		goto b
	}
	ad = q + 4
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	H = bl - 6
	n = ad
	goto o
p:
	switch H {
	case 0:
	default:
		goto b
	case 4:
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto q
r:
	ae = 0
	bo = m.G1
	if bo == 2 {
		goto P
	}
	af = ae
Q:
	bv = m.G1
	if bv == 2 {
		goto R
	}
	ag = ae
S:
	bC = m.G1
	if bC == 0 {
		goto T
	}
	I = af
U:
	bE = m.G1
	aj = 0
	if base.B2i32(bE == aj)|base.B2i32(ag == aj) != 0 {
		goto V
	}
W:
	bG = m.G1
	if bG == 0 {
		goto X
	}
Y:
	al = 1
	bR = m.G1
	if bR == al {
		am = H
		an = n
		ao = al
		goto c
	}
	goto s
P:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	af = bu
	goto Q
Z:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ak
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = I
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ak
	goto Y
R:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ag = bB
	goto S
T:
	bD = m.G0
	ah = bD - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ai
	I = ai
	goto U
V:
	m.StepsLeft = b - 1
	Fn11200(m, I, 2)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto Z
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(n))) = 6
	goto b
w:
	m.StepsLeft = b
	return 2
}
func Fn4829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, aP, aQ, aR, aS, t, aT, aU, aV, aW, aj, G, d, j, aX, aY int32
	var aZ, a0, a1, a2, a3, u, a4, v, a5, a6, a7, ak, H, a8, a9, ba int32
	var bb, bc, w, bd, be, bf, bg, e, x, al, I, bh, bi, bj, bk, bl int32
	var bm, bn, J, bo, bp, y, bq, am, br, bs, c, bt, K, bu, bv, an int32
	var bw, bx, ao, by, ap, aq, ar, bz, bA, bB, bC, bD, bE, z, bF, bG int32
	var bH, L, bI, as, k, bJ, f, bK, bL, bM, bN, bO, l, bP, bQ, bR int32
	var bS, bT, N, O, at, au, av, bU, bV, bW, bX, bY, bZ, b0, P, b1 int32
	var b2, aw, Q, R, b3, ax, ay, az, aA, g, S, T, U, aB, b4, aC int32
	var b5, V, aD, A, W, X, n, Y, b6, aE, aF, b7, b8, B, b9, o int32
	var ca, aG, cb, aH, cc, aI, aJ, cd, ce, cf, cg, ch, ci, p, cj, ck int32
	var cl, aK, aL, cm, Z, cn, aa, co, cp, cq, cr, cs, q, ct, cu, cv int32
	var cw, cx, r, h, i, ab, ac, cy, cz, cA, cB, cC, cD, cE, C, cF int32
	var aM, cG, cH, D, cI, E, cJ, cK, aN, cL, cM, cN, cO, cP, ad, ae int32
	var af, cQ, cR, cS, cT, cU, cV, s, cW, cX, cY, cZ, c0, ag, ah, ai int32
	var c1, c2, c3, c4, c5, c6, F, c7, c8, c9 int32
	aO = m.G1
	if aO == 2 {
		goto m
	}
	aj = l0
	G = l1
	d = l2
	j = l3
n:
	aX = m.G1
	if aX == 2 {
		goto o
	}
	u = 0
p:
	a4 = m.G1
	if a4 != 0 {
		goto q
	}
	v = 2
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
t:
	a7 = m.G1
	ak = 0
	if base.B2i32(a7 == ak)|base.B2i32(u == ak) != 0 {
		goto u
	}
	as = v
v:
	k = as
h:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
	Z = d
x:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(u == 2) != 0 {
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
m:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aj = aT
	G = aU
	d = aV
	j = aW
	goto n
c:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ai
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = j
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	m.StepsLeft = b
	return 0
o:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	u = a3
	goto p
q:
	v = aj
	goto r
s:
	switch d {
	case 0:
		k = v
		goto h
	case 1:
		goto B
	default:
	}
	goto t
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	k = a6
	goto h
u:
	H = 0
	a8 = m.G1
	if a8 == 2 {
		goto C
	}
	e = d
	x = j
	al = H
	I = H
D:
	bh = m.G1
	if bh == 2 {
		goto E
	}
	J = H
F:
	bo = m.G1
	if bo == 0 {
		goto G
	}
	y = al
H:
	bq = m.G1
	am = 0
	if base.B2i32(bq == am)|base.B2i32(J == am) != 0 {
		goto I
	}
	c = y
J:
	bt = m.G1
	if bt != 0 {
		goto K
	}
	K = base.B2i32(e <= 0)
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
N:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(J == 1) != 0 {
		goto O
	}
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
d:
	by = m.G1
	if by == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bI = m.G1
	if bI == 1 {
		ag = v
		ah = d
		ai = 0
		goto c
	}
	as = L
	goto v
C:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	be = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = bd
	x = bg
	al = be
	I = bf
	goto D
i:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ar
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aq
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	L = 0
	goto e
E:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	J = bn
	goto F
G:
	bp = *(*int32)(unsafe.Add(a, _consts[33]))
	y = bp
	goto H
I:
	m.StepsLeft = b - 1
	br = Fn4011(m, y, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		ap = y
		aq = I
		ar = 0
		goto i
	}
	c = br
	goto J
K:
	K = I
	goto L
M:
	if K != 0 {
		goto d
	}
	if x == 0 {
		goto d
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn4015(m, c, 0, e, x, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	bw = m.G1
	if bw == an {
		ap = c
		aq = K
		ar = an
		goto i
	}
	goto P
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao&-4161537 | e<<15
	L = c
	goto e
R:
	L = c
	goto e
w:
	f = 0
	bK = m.G1
	if bK == 2 {
		goto S
	}
	N = d
	O = j
	at = f
	au = f
	av = f
T:
	bU = m.G1
	if bU == 2 {
		goto U
	}
	P = f
V:
	b1 = m.G1
	if b1 == 0 {
		goto W
	}
	aA = f
	g = at
	S = au
	T = f
	U = av
	aB = f
X:
	b4 = m.G1
	if b4 == 0 {
		goto Y
	}
	Y = g
Z:
	b6 = m.G1
	aE = 0
	if base.B2i32(b6 == aE)|base.B2i32(P == aE) != 0 {
		goto aa
	}
ab:
	b8 = m.G1
	if b8 == 0 {
		goto ac
	}
	B = Y
ad:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(P == 1) != 0 {
		goto ae
	}
	aH = B
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aL = 1
	cm = m.G1
	if cm == aL {
		ag = k
		ah = d
		ai = aL
		goto c
	}
	Z = aK
	goto x
S:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	N = bP
	O = bQ
	at = bR
	au = bT
	av = bS
	goto T
k:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aJ
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	aK = 0
	goto j
U:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	P = b0
	goto V
W:
	b2 = m.G0
	aw = 16
	Q = b2 - aw
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = R
	b3 = *(*int32)(unsafe.Add(a, uint32(R+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(b3+aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = ay & 2147418113
	aA = base.B2i32(az == 858980353)
	g = ax
	S = R
	T = az
	U = Q
	aB = ay
	goto X
Y:
	if aA != 0 {
		n = g
		goto a
	}
	if T == 1145307137 {
		n = g
		goto a
	}
	if aB&2 == 0 {
		goto ah
	}
	A = g
	W = T
ai:
	if W == 858980353 {
		n = A
		goto a
	}
	if W == 1145307137 {
		n = A
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(A-4)))
	if X != 0 {
		B = X
		goto ad
	}
	n = X
a:
	Y = n
	goto Z
ah:
	aC = g
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aC-4)))
	V = b5 & -4
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if aD&2 == 0 {
		aC = V
		goto aj
	}
	A = V
	W = aD & 2147418113
	goto ai
aa:
	aF = 0
	m.StepsLeft = b - 1
	Fn10886(m, 25235675, 2, aF)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aI = Y
		aJ = aF
		goto k
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	o = 0
	m.StepsLeft = b - 1
	ca = Fn11097(m, S, B, N, O, o, o, o, o, o)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cb = m.G1
	if cb == aG {
		aI = B
		aJ = aG
		goto k
	}
	aH = ca
	goto af
ag:
	m.G0 = U + 16
	aK = aH
	goto j
y:
	aa = 0
	co = m.G1
	if co == 2 {
		goto ak
	}
	r = G
	h = Z
	i = k
	ab = aa
	ac = aa
al:
	cy = m.G1
	if cy == 2 {
		goto am
	}
	C = aa
an:
	cF = m.G1
	aM = 0
	if base.B2i32(cF == aM)|base.B2i32(C == aM) != 0 {
		goto ao
	}
	D = ab
ap:
	cI = m.G1
	if cI == 0 {
		goto aq
	}
	E = ac
ar:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
at:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(C == 1) != 0 {
		goto au
	}
f:
	cM = m.G1
	if cM == 0 {
		goto av
	}
aw:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(C == 2) != 0 {
		goto ax
	}
b:
	cP = m.G1
	if cP == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cZ = m.G1
	if cZ == 1 {
		ag = k
		ah = Z
		ai = 2
		goto c
	}
	goto z
ak:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = ct
	h = cx
	i = cu
	ab = cv
	ac = cw
	goto al
g:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = af
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ae
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	goto l
am:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	C = cE
	goto an
ao:
	m.StepsLeft = b - 1
	cG = Fn6022(m, r, h, 2952, i)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		ad = ab
		ae = ac
		af = 0
		goto g
	}
	D = cG
	goto ap
aq:
	if D != 0 {
		goto b
	}
	E = base.B2i32(h == 0)
	goto ar
as:
	if E != 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn5653(m, r, h)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cL = m.G1
	if cL == aN {
		ad = D
		ae = E
		af = aN
		goto g
	}
	goto f
av:
	if i == 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5653(m, r, i)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		ad = D
		ae = E
		af = 2
		goto g
	}
	goto b
A:
	m.StepsLeft = b
	return 2
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, a1, a2, a3, a4, A, a5, a6, a7, a8, ax, B, C, D, a9, ba int32
	var bb, bc, bd, be, bf, E, bg, F, bh, bi, G, bj, ay, H, bk, bl int32
	var bm, bn, bo, p, bp, bq, br, bs, bt, c, g, q, az, r, bu, bv int32
	var bw, bx, by, bz, bA, s, bB, h, bC, bD, aA, aB, ai, i, j, bE int32
	var I, aj, ak, bF, aC, bG, bH, aD, bI, aE, bJ, aF, J, bK, bL, aG int32
	var bM, t, bN, bO, bP, bQ, K, L, N, bR, bS, bT, O, P, Q, R int32
	var bU, bV, bW, bX, bY, bZ, u, b0, b1, b2, aH, b3, aI, b4, al, b5 int32
	var am, b6, b7, b8, b9, ca, S, cb, cc, cd, ce, f, T, aJ, an, cf int32
	var cg, ch, ci, cj, ck, cl, ao, cm, cn, U, co, aK, cp, cq, d, cr int32
	var ap, cs, ct, aL, cu, cv, aM, cw, aN, aO, aP, cx, cy, cz, cA, cB int32
	var cC, V, cD, cE, cF, aq, aQ, cG, aR, ar, cH, W, cI, cJ, cK, cL int32
	var cM, v, cN, cO, cP, cQ, cR, e, k, w, aS, x, cS, cT, cU, cV int32
	var cW, cX, cY, y, cZ, l, c0, c1, aT, aU, as, n, o, c2, X, at int32
	var au, c3, aV, c4, c5, aW, c6, aX, c7, aY, Y, c8, c9, aZ, da, Z int32
	var db, dc, dd, de, aa, ab, ac, df, dg, dh, ad, ae, af, ag, di, dj int32
	var dk, dl, dm, dn, z, do, dp, dq, dr, ds, av, aw, dt, du, dv, dw int32
	var dx, dy, ah, dz, dA, dB int32
	a0 = m.G1
	if a0 == 2 {
		goto m
	}
	ax = l0
	B = l1
	C = l2
	D = l3
n:
	a9 = m.G1
	if a9 == 2 {
		goto o
	}
	E = 0
p:
	bg = m.G1
	if bg != 0 {
		goto q
	}
	F = 2
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	G = F
t:
	bj = m.G1
	ay = 0
	if base.B2i32(bj == ay)|base.B2i32(E == ay) != 0 {
		goto u
	}
	aI = G
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	al = aI
x:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(E == 1) != 0 {
		goto y
	}
	aR = al
z:
	ar = aR
A:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(E == 2) != 0 {
		goto B
	}
C:
	ds = m.G1
	if ds == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ax = a5
	B = a6
	C = a7
	D = a8
	goto n
e:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aw
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = av
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = D
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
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
	E = bf
	goto p
q:
	F = ax
	goto r
s:
	switch C {
	case 0:
		ar = F
		goto A
	case 1:
	default:
		al = F
		goto x
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	G = bi
	goto t
u:
	H = 0
	bk = m.G1
	if bk == 2 {
		goto E
	}
	c = B
	g = G
	q = H
	az = H
	r = H
F:
	bu = m.G1
	if bu == 2 {
		goto G
	}
	s = H
H:
	bB = m.G1
	if bB != 0 {
		goto I
	}
	h = base.B2i32(c == 0)
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	ai = q
	i = h
	j = r
L:
	bE = m.G1
	if bE == 0 {
		goto M
	}
	ak = ai
N:
	bF = m.G1
	aC = 0
	if base.B2i32(bF == aC)|base.B2i32(s == aC) != 0 {
		goto O
	}
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
	aD = ak
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
	J = aD
T:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(s == 1) != 0 {
		goto U
	}
	t = J
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
X:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(s == 2) != 0 {
		goto Y
	}
a:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	K = t
	L = i
	N = j
f:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(s == 3) != 0 {
		goto aa
	}
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b3 = m.G1
	if b3 == 1 {
		av = G
		aw = 0
		goto e
	}
	aI = aH
	goto v
E:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bp
	g = bt
	q = bq
	az = br
	r = bs
	goto F
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = R
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Q
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	aH = 0
	goto j
G:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	s = bA
	goto H
I:
	h = az
	goto J
K:
	if h != 0 {
		K = q
		L = h
		N = r
		goto f
	}
	if c&3 != 0 {
		K = q
		L = h
		N = r
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&31 != 12 {
		K = q
		L = h
		N = r
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	ai = aB
	i = aB
	j = aA
	goto L
M:
	I = ai
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 27866684 {
		aD = I
		goto R
	}
	aj = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if aj != 0 {
		I = aj
		goto ad
	}
	ak = aj
	goto N
O:
	m.StepsLeft = b - 1
	Fn5123(m, i, 27866684)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		O = ak
		P = i
		Q = j
		R = 0
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aE = c + 20
	if j&1 != 0 {
		goto ae
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bJ
af:
	J = aF
	goto T
ae:
	aF = aE
	goto af
U:
	m.StepsLeft = b - 1
	bL = Fn9497(m, J, g)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bM = m.G1
	if bM == aG {
		O = J
		P = i
		Q = j
		R = aG
		goto b
	}
	t = bL
	goto V
W:
	if t != 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5653(m, c, g)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		O = t
		P = i
		Q = j
		R = 2
		goto b
	}
	goto a
Z:
	aH = base.B2i32(t == 0)
	goto j
aa:
	m.StepsLeft = b - 1
	Fn5124(m, c, 25185412)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		O = K
		P = L
		Q = N
		R = 3
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return 2
y:
	am = 0
	b6 = m.G1
	if b6 == 2 {
		goto ag
	}
	f = C
	T = D
	aJ = am
	an = am
ah:
	cf = m.G1
	if cf == 2 {
		goto ai
	}
	ao = am
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
	U = aJ
al:
	co = m.G1
	aK = 0
	if base.B2i32(co == aK)|base.B2i32(ao == aK) != 0 {
		goto am
	}
	d = U
an:
	cr = m.G1
	if cr != 0 {
		goto ao
	}
	ap = base.B2i32(f <= 0)
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
ar:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ao == 1) != 0 {
		goto as
	}
at:
	cv = m.G1
	if cv == 0 {
		goto au
	}
g:
	cw = m.G1
	if cw == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = 1
	cG = m.G1
	if cG == aQ {
		av = al
		aw = aQ
		goto e
	}
	aR = aq
	goto z
ag:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	cc = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(S)+4))
	f = cb
	T = ce
	aJ = cc
	an = cd
	goto ah
k:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aP
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aO
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	aq = 0
	goto h
ai:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ao = cl
	goto aj
ak:
	cn = *(*int32)(unsafe.Add(a, _consts[33]))
	U = cn
	goto al
am:
	m.StepsLeft = b - 1
	cp = Fn4011(m, U, f)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		aN = U
		aO = an
		aP = 0
		goto k
	}
	d = cp
	goto an
ao:
	ap = an
	goto ap
aq:
	if ap != 0 {
		goto g
	}
	if T == 0 {
		goto g
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4015(m, d, 0, f, T, d)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cu = m.G1
	if cu == aL {
		aN = d
		aO = ap
		aP = aL
		goto k
	}
	goto at
au:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aM&-4161537 | f<<15
	aq = d
	goto h
av:
	aq = d
	goto h
B:
	W = 0
	cI = m.G1
	if cI == 2 {
		goto aw
	}
	e = B
	k = ar
	w = W
	aS = W
	x = W
ax:
	cS = m.G1
	if cS == 2 {
		goto ay
	}
	y = W
az:
	cZ = m.G1
	if cZ != 0 {
		goto aA
	}
	l = base.B2i32(e == 0)
aB:
	c0 = m.G1
	if c0 == 0 {
		goto aC
	}
	as = w
	n = l
	o = x
aD:
	c2 = m.G1
	if c2 == 0 {
		goto aE
	}
	au = as
aF:
	c3 = m.G1
	aV = 0
	if base.B2i32(c3 == aV)|base.B2i32(y == aV) != 0 {
		goto aG
	}
aH:
	c5 = m.G1
	if c5 == 0 {
		goto aI
	}
	aW = au
aJ:
	c6 = m.G1
	if c6 == 0 {
		goto aK
	}
	Y = aW
aL:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(y == 1) != 0 {
		goto aM
	}
	Z = Y
aN:
	db = m.G1
	if db == 0 {
		goto aO
	}
aP:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(y == 2) != 0 {
		goto aQ
	}
c:
	de = m.G1
	if de == 0 {
		goto l
	}
	aa = Z
	ab = n
	ac = o
i:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(y == 3) != 0 {
		goto aR
	}
aS:
	dh = m.G1
	if dh == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dr = m.G1
	if dr == 1 {
		av = ar
		aw = 2
		goto e
	}
	goto C
aw:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 20
	cM = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	cO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = cN
	k = cR
	w = cO
	aS = cP
	x = cQ
	goto ax
d:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ag
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = af
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	goto l
ay:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	y = cY
	goto az
aA:
	l = aS
	goto aB
aC:
	if l != 0 {
		aa = w
		ab = l
		ac = x
		goto i
	}
	if e&3 != 0 {
		aa = w
		ab = l
		ac = x
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c1&31 != 12 {
		aa = w
		ab = l
		ac = x
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aU = aT & -2
	as = aU
	n = aU
	o = aT
	goto aD
aE:
	X = as
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 27866684 {
		aW = X
		goto aJ
	}
	at = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if at != 0 {
		X = at
		goto aU
	}
	au = at
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5123(m, n, 27866684)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		ad = au
		ae = n
		af = o
		ag = 0
		goto d
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aX = e + 20
	if o&1 != 0 {
		goto aV
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = c7
aW:
	Y = aY
	goto aL
aV:
	aY = aX
	goto aW
aM:
	m.StepsLeft = b - 1
	c9 = Fn9497(m, Y, k)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	da = m.G1
	if da == aZ {
		ad = Y
		ae = n
		af = o
		ag = aZ
		goto d
	}
	Z = c9
	goto aN
aO:
	if Z != 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	if k&3 != 0 {
		goto c
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5653(m, e, k)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		ad = Z
		ae = n
		af = o
		ag = 2
		goto d
	}
	goto c
aR:
	m.StepsLeft = b - 1
	Fn5124(m, e, 25185412)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		ad = aa
		ae = ab
		af = ac
		ag = 3
		goto d
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b
	return 2
}
func Fn4865(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, h, U, V, W, X, i, r, s, t, Y int32
	var Z, aa, ab, ac, ad, ae, u, af, ag, v, w, x, y, ah, z, A int32
	var B, ai, aj, ak, k, C, l, d, e, D, E, n, al, F, G, am int32
	var an, ao, ap, aq, ar, as, H, at, au, av, aw, ax, ay, az, I, aA int32
	var aB, g, J, aC, c, aD, K, aE, aF, L, aG, o, p, q, aH, N int32
	var aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	i = l0
	r = f
	s = f
	t = f
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	u = f
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	x = 16
	y = w + x
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(i+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+44)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+v)))
	if ai == aj {
		goto j
	}
	k = z
k:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	l = ah
	d = C
	e = k
	D = base.B2i32(k == C)
l:
	if D != 0 {
		goto m
	}
	E = 1
n:
	n = 0
	al = m.G1
	if base.B2i32(al == n)|base.B2i32(u == n) != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = U
	r = X
	s = V
	t = W
	goto f
t:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	u = ae
	goto h
i:
	l = r
	d = s
	e = t
	D = f
	goto l
j:
	ak = *(*int32)(unsafe.Add(a, uint32(B+48)))
	k = ak
	goto k
m:
	E = af
	goto n
o:
	F = E
	goto p
q:
	G = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	H = G
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	I = G
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	q = H
z:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(I == N) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
a:
	aU = m.G1
	if aU == 1 {
		goto t
	}
	goto r
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = as
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + O
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = az
	goto x
y:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		q = g
		goto z
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	J = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC != 0 {
		p = J
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if aD != K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+188)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aE != aF {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, K)
	a = m.M
	b = m.StepsLeft
d:
	L = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(p) {
		J = p
		goto E
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn5113(m, 25173319, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return l
}
func Fn4944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aj, ak, al, am, an, j, ao, ap, aq, ar, u, v, w, L, as int32
	var at, au, av, aw, ax, ay, k, az, aA, l, n, x, aB, N, y, aC int32
	var aD, aE, aF, aG, o, aH, aI, aJ, aK, e, p, O, z, aL, aM, aN int32
	var aO, aP, aQ, aR, A, aS, aT, q, aU, P, aV, aW, c, aX, B, aY int32
	var aZ, Q, a0, a1, R, a2, S, T, U, a3, a4, a5, a6, a7, a8, r int32
	var a9, ba, bb, C, bc, f, bd, D, be, bf, bg, bh, bi, g, bj, bk int32
	var bl, bm, bn, d, E, h, V, W, bo, bp, bq, br, bs, bt, bu, F int32
	var bv, X, Y, Z, bw, aa, G, s, bx, ab, by, bz, H, bA, ac, bB int32
	var bC, ad, ae, af, ag, bD, bE, bF, bG, bH, bI, i, bJ, bK, bL, ah int32
	var bM, bN, bO, bP, ai, bQ, I, J, bR, bS, bT, bU, bV, bW, t, bX int32
	var bY, bZ int32
	K = 0
	aj = m.G1
	if aj == 2 {
		goto g
	}
	u = l0
	v = l1
	w = l2
	L = K
h:
	as = m.G1
	if as == 2 {
		goto i
	}
	k = K
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	n = w
	x = L
l:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(k == N) != 0 {
		goto m
	}
	f = n
n:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
p:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(k == 2) != 0 {
		goto q
	}
	ai = f
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	u = ao
	v = ar
	w = ap
	L = aq
	goto h
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = J
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = x
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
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
	k = ay
	goto j
k:
	aA = m.G0
	l = aA - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	n = l + 12
	x = l
	goto l
m:
	y = 0
	aC = m.G1
	if aC == 2 {
		goto t
	}
	e = 1
	p = n
	O = y
	z = y
u:
	aL = m.G1
	if aL == 2 {
		goto v
	}
	A = y
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	q = O
y:
	aU = m.G1
	P = 0
	if base.B2i32(aU == P)|base.B2i32(A == P) != 0 {
		goto z
	}
	c = q
A:
	aX = m.G1
	if aX != 0 {
		goto B
	}
	B = base.B2i32(e <= 0)
C:
	aY = m.G1
	if aY == 0 {
		goto D
	}
E:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(A == 1) != 0 {
		goto F
	}
G:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
b:
	a2 = m.G1
	if a2 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		I = n
		J = 0
		goto a
	}
	f = C
	goto n
t:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aH
	p = aK
	O = aI
	z = aJ
	goto u
e:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = U
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = T
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
	C = 0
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
	aT = *(*int32)(unsafe.Add(a, _consts[33]))
	q = aT
	goto y
z:
	m.StepsLeft = b - 1
	aV = Fn4011(m, q, e)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		S = q
		T = z
		U = 0
		goto e
	}
	c = aV
	goto A
B:
	B = z
	goto C
D:
	if B != 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn4015(m, c, 0, e, p, c)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a0 = m.G1
	if a0 == Q {
		S = c
		T = B
		U = Q
		goto e
	}
	goto G
H:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R&-4161537 | e<<15
	C = c
	goto c
I:
	C = c
	goto c
o:
	D = 0
	be = m.G1
	if be == 2 {
		goto J
	}
	d = f
	E = v
	h = u
	V = D
	W = D
K:
	bo = m.G1
	if bo == 2 {
		goto L
	}
	F = D
M:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	G = V
	s = W
O:
	bx = m.G1
	ab = 0
	if base.B2i32(bx == ab)|base.B2i32(F == ab) != 0 {
		goto P
	}
	H = G
Q:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(F == 1) != 0 {
		goto R
	}
S:
	bC = m.G1
	if bC == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = 1
	bM = m.G1
	if bM == ah {
		I = f
		J = ah
		goto a
	}
	goto p
J:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = bj
	E = bk
	h = bl
	V = bn
	W = bm
	goto K
f:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ag
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = af
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	goto d
L:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	F = bu
	goto M
N:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = 0
	Z = base.B2i32(X&8192 == Y)
	if Z == Y {
		goto U
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aa = bw
V:
	G = Z
	s = aa
	goto O
U:
	aa = int32(uint32(X)>>15) & 127
	goto V
P:
	m.StepsLeft = b - 1
	by = Fn4032(m, d, h)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		af = G
		ag = 0
		goto f
	}
	H = by
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4015(m, d, s, h, E, H)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bB = m.G1
	if bB == ac {
		af = H
		ag = ac
		goto f
	}
	goto S
T:
	ad = h + s
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = ad
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae&-4161537 | ad<<15
	goto d
q:
	m.StepsLeft = b - 1
	bO = Fn5012(m, f)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		I = f
		J = 2
		goto a
	}
	ai = bO
	goto r
s:
	m.G0 = x + 16
	m.StepsLeft = b
	return ai
}
func Fn4948(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, N, O, P, Q, R, j, S, T, U, f, w, k, V, W, X int32
	var Y, Z, aa, ab, l, ac, ad, g, ae, x, n, af, ag, ah, ai, aj int32
	var c, ak, al, am, an, ao, o, p, h, y, z, ap, aq, ar, as, at int32
	var au, av, A, aw, ax, q, B, ay, az, aA, r, s, aB, C, aC, aD int32
	var D, aE, aF, aG, aH, aI, aJ, aK, d, aL, aM, aN, E, aO, e, aP int32
	var F, aQ, aR, G, aS, t, aT, u, aU, H, aV, I, aW, J, K, L int32
	var aX, aY, aZ, a0, a1, a2, v, a3, a4, a5 int32
	i = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	f = l0
	w = i
	k = i
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	l = i
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	g = w
h:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(l == x) != 0 {
		goto i
	}
	e = g
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	t = k
l:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	I = f
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = S
	w = U
	k = T
	goto d
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = L
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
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
	ad = *(*int32)(unsafe.Add(a, _consts[40]))
	g = ad
	goto h
i:
	n = 0
	af = m.G1
	if af == 2 {
		goto p
	}
	o = g
	p = 48
	h = 27751536
	y = n
	z = n
q:
	ap = m.G1
	if ap == 2 {
		goto r
	}
	A = n
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	r = y
	s = z
u:
	aB = m.G1
	C = 0
	if base.B2i32(aB == C)|base.B2i32(A == C) != 0 {
		goto v
	}
	D = h
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aO = m.G1
	if aO == 1 {
		J = g
		K = k
		L = 0
		goto a
	}
	e = E
	goto j
p:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 20
	aj = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ak
	p = al
	h = am
	y = ao
	z = an
	goto q
y:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 20
	E = 0
	goto b
r:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	A = av
	goto s
t:
	ax = m.G0
	q = ax - 16
	m.G0 = q
	m.StepsLeft = b - 1
	B = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	ay = *(*int32)(unsafe.Add(a, uint32(B+28)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+328)))
	r = aA
	s = q
	goto u
v:
	m.StepsLeft = b - 1
	aC = Fn5660(m, r, o, p, h)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto y
	}
	D = aC
	goto w
x:
	m.G0 = s + 16
	E = D
	goto b
k:
	F = e + 20
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if aQ&1 != 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aR
A:
	*(*int32)(unsafe.Add(a, uint32(G))) = 10
	aS = *(*int32)(unsafe.Add(a, _consts[41]))
	t = aS
	goto l
z:
	G = F
	goto A
m:
	u = 0
	m.StepsLeft = b - 1
	aU = Fn4919(m, e, f, t, u, u, 2480, 2, u)
	a = m.M
	b = m.StepsLeft
	H = 1
	aV = m.G1
	if aV == H {
		J = e
		K = t
		L = H
		goto a
	}
	I = aU
	goto n
o:
	m.StepsLeft = b
	return I
}
func Fn5007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, Q, R, S, T, U, f, V, W, X, Y, Z, n, o, g, p int32
	var z, aa, ab, ac, ad, ae, af, ag, q, ah, ai, aj, A, e, B, C int32
	var r, ak, D, s, al, am, an, ao, ap, i, aq, ar, as, at, d, j int32
	var E, t, au, av, aw, ax, ay, az, aA, u, aB, aC, k, aD, F, aE int32
	var aF, c, aG, v, aH, aI, G, aJ, aK, H, aL, I, J, K, aM, aN int32
	var aO, aP, aQ, aR, l, aS, aT, aU, w, aV, x, aW, aX, aY, L, aZ int32
	var N, a0, O, P, a1, a2, a3, a4, a5, a6, h, a7, a8, a9 int32
	y = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	n = l0
	o = l1
	g = l2
	p = l3
	z = l4
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	q = y
h:
	ah = m.G1
	ai = m.G1
	if ai != 0 {
		goto i
	}
	aj = m.G0
	A = aj - 16
	m.G0 = A
	e = A
	B = base.B2i32(g < 2)
j:
	if B != 0 {
		goto k
	}
	C = 1
l:
	r = 0
	ak = m.G1
	if base.B2i32(ak == r)|base.B2i32(q == r) != 0 {
		goto m
	}
	D = r
n:
	if D != 0 {
		goto o
	}
	x = n
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
r:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	N = g
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = V
	o = W
	g = X
	p = Y
	z = Z
	goto f
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = P
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = b
	return 0
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	q = ag
	goto h
i:
	e = z
	B = y
	goto j
k:
	C = ah
	goto l
m:
	D = C
	goto n
o:
	s = 0
	al = m.G1
	if al == 2 {
		goto v
	}
	d = g
	j = p
	E = s
	t = s
w:
	au = m.G1
	if au == 2 {
		goto x
	}
	u = s
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	k = E
A:
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(u == F) != 0 {
		goto B
	}
	c = k
C:
	aG = m.G1
	if aG != 0 {
		goto D
	}
	v = base.B2i32(d <= 0)
E:
	aH = m.G1
	if aH == 0 {
		goto F
	}
G:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
a:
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
		O = n
		P = 0
		goto c
	}
	x = w
	goto p
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aq
	j = at
	E = ar
	t = as
	goto w
d:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	w = 0
	goto b
x:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	u = aA
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	k = aC
	goto A
B:
	m.StepsLeft = b - 1
	aE = Fn4011(m, k, d)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		I = k
		J = t
		K = 0
		goto d
	}
	c = aE
	goto C
D:
	v = t
	goto E
F:
	if v != 0 {
		goto a
	}
	if j == 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn4015(m, c, 0, d, j, c)
	a = m.M
	b = m.StepsLeft
	G = 1
	aJ = m.G1
	if aJ == G {
		I = c
		J = v
		K = G
		goto d
	}
	goto I
J:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H&-4161537 | d<<15
	w = c
	goto b
K:
	w = c
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	goto r
s:
	m.StepsLeft = b - 1
	aY = Fn11100(m, 2, e)
	a = m.M
	b = m.StepsLeft
	L = 1
	aZ = m.G1
	if aZ == L {
		O = x
		P = L
		goto c
	}
	N = aY
	goto t
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return N
}
func Fn5103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, u, f, E, F int32
	var v, an, ao, ap, aq, ar, as, at, w, au, av, n, o, p, aw, G int32
	var c, ax, ay, az, aA, aB, g, aC, aD, aE, aF, aG, d, H, I, J int32
	var K, aH, aI, aJ, aK, aL, aM, aN, L, aO, aP, x, q, aQ, aR, N int32
	var O, y, z, h, A, P, aS, r, aT, aU, Q, R, s, t, aV, S int32
	var aW, T, aX, aY, U, aZ, a0, a1, B, V, a2, a3, W, i, a4, a5 int32
	var a6, a7, a8, a9, ba, j, bb, bc, bd, X, be, C, bf, bg, D, bh int32
	var bi, Y, bj, Z, bk, aa, ab, ac, bl, bm, bn, bo, bp, bq, k, br int32
	var bs, bt int32
	l = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	u = l0
	f = l1
	E = l
	F = l
	v = l
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	w = l
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	o = E
	p = F
i:
	aw = m.G1
	G = 0
	if base.B2i32(aw == G)|base.B2i32(w == G) != 0 {
		goto j
	}
	C = o
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	D = v
m:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(w == 1) != 0 {
		goto n
	}
	Z = f
o:
	bk = m.G1
	if bk == 0 {
		goto p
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
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = ai
	f = am
	E = ak
	F = aj
	v = al
	goto e
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ac
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ab
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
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
	w = at
	goto g
h:
	av = m.G0
	n = av - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	o = n + 12
	p = n
	goto i
j:
	c = 0
	ax = m.G1
	if ax == 2 {
		goto q
	}
	d = o
	H = c
	I = c
	J = c
	K = c
r:
	aH = m.G1
	if aH == 2 {
		goto s
	}
	L = c
t:
	aO = m.G1
	if aO == 0 {
		goto u
	}
	y = H
	z = I
	h = J
	A = K
	P = c
v:
	aS = m.G1
	if aS == 0 {
		goto w
	}
	s = y
	t = z
x:
	aV = m.G1
	if t != 0 {
		goto y
	}
	S = 1
z:
	if S != 0 {
		goto A
	}
B:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
	W = h
D:
	i = W
a:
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
		aa = o
		ab = v
		ac = 0
		goto b
	}
	C = X
	goto k
q:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aC
	H = aG
	I = aF
	J = aD
	K = aE
	goto r
F:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	X = 0
	goto c
s:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	L = aN
	goto t
u:
	aP = m.G0
	x = aP - 16
	m.G0 = x
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	N = aQ + aR<<2
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	y = O
	z = N
	h = 0
	A = x
	P = base.B2i32(uint32(N) <= uint32(O))
	goto v
w:
	if P == 0 {
		goto G
	}
H:
	if d == 0 {
		i = h
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	i = R
	goto a
I:
	s = r
	t = base.B2i32(d == 0)
	goto x
G:
	r = y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r+16)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if aU&128 == 0 {
		goto I
	}
	Q = r + 28
	if uint32(Q) < uint32(z) {
		r = Q
		goto J
	}
	goto H
y:
	S = aV
	goto z
A:
	aW = m.G1
	T = 0
	if base.B2i32(aW == T)|base.B2i32(L == T) != 0 {
		goto K
	}
	U = t
L:
	aZ = m.G1
	if aZ == 0 {
		goto M
	}
N:
	goto B
K:
	m.StepsLeft = b - 1
	aX = Fn11441(m, s)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto F
	}
	U = aX
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	goto N
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	m.StepsLeft = b - 1
	B = Fn7170(m, a1)
	a = m.M
	b = m.StepsLeft
	if B == 2 {
		i = h
		goto a
	}
	V = B + 16
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if a2&32 == 0 {
		i = V
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = a3
	goto D
E:
	m.G0 = A + 16
	X = i
	goto c
l:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = bg
	goto m
n:
	m.StepsLeft = b - 1
	bi = Fn5091(m, 0, C, D, u, f)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bj = m.G1
	if bj == Y {
		aa = C
		ab = D
		ac = Y
		goto b
	}
	Z = bi
	goto o
p:
	m.G0 = p + 16
	m.StepsLeft = b
	return Z
}
func Fn5170(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, H, I, J, K, L, j, N, O, P, d, q, r, Q, R, S int32
	var T, U, V, W, k, X, Y, e, f, Z, s, aa, ab, ac, ad, ae int32
	var t, af, ag, g, l, ah, ai, aj, ak, al, am, an, ao, u, ap, aq int32
	var v, ar, as, at, au, av, aw, ax, w, ay, az, aA, x, aB, c, aC int32
	var n, aD, h, aE, aF, aG, y, aH, z, o, A, aI, B, C, aJ, D int32
	var E, F, G, aK, aL, aM, aN, aO, aP, p, aQ, aR, aS int32
	i = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	d = l0
	q = i
	r = i
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = i
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	e = q
	f = r
h:
	Z = m.G1
	s = 0
	if base.B2i32(Z == s)|base.B2i32(k == s) != 0 {
		goto i
	}
	c = d
j:
	aC = m.G1
	if aC != 0 {
		goto k
	}
	n = base.B2i32(c == 2)
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	h = e
n:
	aE = m.G1
	if aE|h != 0 {
		goto o
	}
	o = c >> 1
p:
	if o != 0 {
		goto q
	}
	A = 6
r:
	aI = m.G1
	if aI != 0 {
		goto s
	}
	B = A
t:
	C = B
u:
	aJ = m.G1
	if aJ == 0 {
		goto v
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
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = N
	q = P
	r = O
	goto d
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = G
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = F
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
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
	k = W
	goto f
g:
	Y = *(*int32)(unsafe.Add(a, _consts[42]))
	e = 6
	f = Y
	goto h
i:
	aa = m.G1
	if aa == 2 {
		goto w
	}
	g = d
	l = f
x:
	ah = m.G1
	ai = m.G1
	if ai == 2 {
		goto y
	}
	u = 0
z:
	if base.B2i32(ah == 0)|base.B2i32(u == 0) != 0 {
		goto A
	}
	v = g
B:
	ar = m.G1
	if ar == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = m.G1
	if aB == 1 {
		D = d
		E = e
		F = f
		G = 0
		goto a
	}
	c = x
	goto j
w:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = af
	l = ag
	goto x
D:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 8
	x = 0
	goto b
y:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	u = ao
	goto z
A:
	m.StepsLeft = b - 1
	ap = Fn10707(m, g, l, 2)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto D
	}
	v = ap
	goto B
C:
	x = v
	goto b
k:
	n = f
	goto l
m:
	if n != 0 {
		C = e
		goto u
	}
	h = base.B2i32(c&1 == 0)
	goto n
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(k == 1) != 0 {
		goto E
	}
	z = h
F:
	o = z
	goto p
E:
	m.StepsLeft = b - 1
	aG = Fn7468(m, c)
	a = m.M
	b = m.StepsLeft
	y = 1
	aH = m.G1
	if aH == y {
		D = c
		E = h
		F = n
		G = y
		goto a
	}
	z = aG
	goto F
q:
	A = 0
	goto r
s:
	B = o
	goto t
v:
	m.StepsLeft = b
	return C
}
func Fn5266(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, h, U, V, W, X, i, r, s, t, Y int32
	var Z, aa, ab, ac, ad, ae, u, af, ag, v, w, x, y, ah, z, A int32
	var B, ai, aj, ak, k, C, l, d, e, D, E, n, al, F, G, am int32
	var an, ao, ap, aq, ar, as, H, at, au, av, aw, ax, ay, az, I, aA int32
	var aB, g, J, aC, c, aD, K, aE, aF, L, aG, o, p, q, aH, N int32
	var aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	i = l0
	r = f
	s = f
	t = f
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	u = f
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	x = 16
	y = w + x
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(i+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+44)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+v)))
	if ai == aj {
		goto j
	}
	k = z
k:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	l = ah
	d = C
	e = k
	D = base.B2i32(k == C)
l:
	if D != 0 {
		goto m
	}
	E = 1
n:
	n = 0
	al = m.G1
	if base.B2i32(al == n)|base.B2i32(u == n) != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = U
	r = X
	s = V
	t = W
	goto f
t:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	u = ae
	goto h
i:
	l = r
	d = s
	e = t
	D = f
	goto l
j:
	ak = *(*int32)(unsafe.Add(a, uint32(B+48)))
	k = ak
	goto k
m:
	E = af
	goto n
o:
	F = E
	goto p
q:
	G = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	H = G
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	I = G
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	q = H
z:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(I == N) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
a:
	aU = m.G1
	if aU == 1 {
		goto t
	}
	goto r
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = as
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + O
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = az
	goto x
y:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		q = g
		goto z
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	J = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC != 0 {
		p = J
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if aD != K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+188)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aE != aF {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, K)
	a = m.M
	b = m.StepsLeft
d:
	L = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(p) {
		J = p
		goto E
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn5113(m, 25173319, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return l
}
func Fn5278(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aa, ab, ac, ad, ae, af, ag, c, ah, ai, aj, ak, al, am, an int32
	var f, ao, n, ap, C, D, E, aq, ar, F, g, as, G, at, au, h int32
	var av, o, aw, ax, ay, az, aA, p, aB, aC, aD, d, H, I, aE, aF int32
	var aG, aH, aI, aJ, aK, q, aL, aM, r, aN, aO, aP, aQ, i, s, aR int32
	var J, aS, aT, t, aU, aV, K, aW, aX, L, N, aY, aZ, a0, a1, a2 int32
	var a3, u, a4, a5, a6, O, a7, a8, j, a9, P, Q, ba, bb, bc, bd int32
	var be, v, bf, bg, bh, e, w, R, bi, bj, bk, bl, bm, bn, bo, x int32
	var bp, bq, k, S, br, T, U, bs, bt, bu, bv, y, bw, V, bx, by int32
	var W, X, bz, bA, bB, bC, bD, bE, z, bF, bG, bH, bI, bJ, A, B int32
	var bK, bL, bM, bN, bO, Y, bP, bQ, bR, bS, bT int32
	var Z int64
	l = 0
	aa = m.G1
	if aa == 2 {
		goto h
	}
	c = l0
i:
	ah = m.G1
	if ah == 2 {
		goto j
	}
	f = l
k:
	ao = m.G1
	if ao != 0 {
		goto l
	}
	n = base.B2i32(c == 0)
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	D = n
	E = l
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	g = c
q:
	as = m.G1
	G = 0
	if base.B2i32(as == G)|base.B2i32(f == G) != 0 {
		goto r
	}
s:
	au = m.G1
	if au == 0 {
		goto t
	}
	h = g
u:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	j = h
b:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	bJ = m.G1
	if bJ == 0 {
		goto A
	}
	m.StepsLeft = b
	return
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	c = ag
	goto i
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = B
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + Y
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = A
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + Y
	m.StepsLeft = b
	return
j:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	f = an
	goto k
l:
	n = l
	goto m
n:
	if n != 0 {
		j = c
		goto b
	}
	if c&3 != 0 {
		j = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = C
	E = base.B2i32(C&2048 == 0)
	goto o
p:
	if E != 0 {
		h = c
		goto u
	}
	if D&8223 == 8194 {
		goto B
	}
	F = c
C:
	g = F
	goto q
B:
	ar = *(*int32)(unsafe.Add(a, uint32(c+68)))
	F = ar
	goto C
r:
	m.StepsLeft = b - 1
	Fn5227(m, g)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		A = g
		B = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	o = 0
	aw = m.G1
	if aw == 2 {
		goto D
	}
	d = h
	H = o
	I = o
E:
	aE = m.G1
	if aE == 2 {
		goto F
	}
	q = o
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	i = H
	s = I
I:
	aR = m.G1
	J = 0
	if base.B2i32(aR == J)|base.B2i32(q == J) != 0 {
		goto J
	}
	t = d
K:
	aU = m.G1
	if aU == 0 {
		goto L
	}
M:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(q == 1) != 0 {
		goto N
	}
O:
	aX = m.G1
	if aX == 0 {
		goto P
	}
c:
	O = 1
	a7 = m.G1
	if a7 == O {
		A = h
		B = O
		goto a
	}
	goto w
D:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aB
	H = aD
	I = aC
	goto E
d:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	goto c
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	q = aK
	goto G
H:
	aM = m.G0
	r = aM - 16
	m.G0 = r
	Z = *(*int64)(unsafe.Add(a, uint32(d+80)))
	if Z == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	aP = Fn4408(m, Z)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto e
	}
f:
	m.G0 = r + 16
	goto c
e:
	aQ = *(*int32)(unsafe.Add(a, _consts[43]))
	i = r
	s = aQ
	goto I
Q:
	aN = *(*int32)(unsafe.Add(a, _consts[14]))
	if aN != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aO = Fn8393(m)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto f
	}
	goto e
J:
	m.StepsLeft = b - 1
	aS = Fn4411(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		L = d
		N = 0
		goto d
	}
	t = aS
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	goto M
N:
	m.StepsLeft = b - 1
	Fn5083(m, s, 25210196, i)
	a = m.M
	b = m.StepsLeft
	K = 1
	aW = m.G1
	if aW == K {
		L = t
		N = K
		goto d
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return
y:
	P = 2
	Q = 0
	ba = m.G1
	if ba == P {
		goto R
	}
	e = j
	w = P
	R = Q
S:
	bi = m.G1
	if bi == 2 {
		goto T
	}
	x = Q
U:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto V
	}
	k = base.B2i32(e != 10)
W:
	if k != 0 {
		goto X
	}
	S = 1
Y:
	if S != 0 {
		goto Z
	}
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	y = k
ac:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(x == 1) != 0 {
		goto ad
	}
ae:
	by = m.G1
	if by == 0 {
		goto af
	}
ag:
	bI = m.G1
	if bI == 1 {
		A = j
		B = 2
		goto a
	}
	goto z
R:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	e = bf
	w = bg
	R = bh
	goto S
g:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = X
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = W
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	goto ag
T:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	x = bo
	goto U
V:
	k = R
	goto W
X:
	S = bp
	goto Y
Z:
	br = m.G1
	T = 0
	if base.B2i32(br == T)|base.B2i32(x == T) != 0 {
		goto ah
	}
ai:
	bt = m.G1
	if bt == 0 {
		goto aj
	}
	goto aa
ah:
	U = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281253, U)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		W = k
		X = U
		goto g
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	bv = Fn5127(m, e)
	a = m.M
	b = m.StepsLeft
	y = bv
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5126(m, e, y, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bx = m.G1
	if bx == V {
		W = y
		X = V
		goto g
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, j, k, l, n int32
	var H, ah, ai, aj, ak, al, am, an, I, ao, ap, o, p, J, aq, h int32
	var q, K, r, L, ar, s, N, O, t, as, f, at, P, au, u, av int32
	var Q, i, aw, ax, ay, az, aA, c, aB, aC, aD, aE, aF, aG, aH, aI int32
	var v, w, x, y, z, R, S, T, aJ, aK, aL, aM, aN, aO, aP, U int32
	var aQ, aR, A, B, aS, aT, V, C, D, E, F, aU, W, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, g, bf, bg, bh int32
	_ = aV
	G = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	j = l0
	k = l1
	l = l2
	n = l3
	H = G
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	I = G
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	u = H
h:
	av = m.G1
	Q = 0
	if base.B2i32(av == Q)|base.B2i32(I == Q) != 0 {
		goto i
	}
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = ac
	k = ad
	l = ae
	n = af
	H = ag
	goto d
m:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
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
	I = an
	goto f
g:
	ap = m.G0
	o = ap - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	J = p + 8
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	r = K & 2147418113
	if r == 858980353 {
		f = h
		goto a
	}
	if r == 1145307137 {
		f = h
		goto a
	}
	if K&2 == 0 {
		goto n
	}
	O = q
	t = r
o:
	if t == 858980353 {
		f = h
		goto a
	}
	if t == 1145307137 {
		f = h
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(O-4)))
	f = as
a:
	*(*int32)(unsafe.Add(a, uint32(p+80))) = f
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	P = *(*int32)(unsafe.Add(a, uint32(at+16)))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = au | 2048
	u = o
	goto h
n:
	L = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(L-4)))
	s = ar & -4
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N&2 == 0 {
		L = s
		goto p
	}
	O = s
	t = N & 2147418113
	goto o
i:
	i = 0
	aw = m.G1
	if aw == 2 {
		goto q
	}
	v = j
	w = 3281
	x = k
	y = l
	z = n
	R = i
	S = i
	T = i
r:
	aJ = m.G1
	if aJ == 2 {
		goto s
	}
	U = i
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	C = z
	D = R
	E = S
	F = T
v:
	aU = m.G1
	W = 0
	if base.B2i32(aU == W)|base.B2i32(U == W) != 0 {
		goto w
	}
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a7 = m.G1
	if a7 == 1 {
		goto m
	}
	goto j
q:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 32
	aA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = aB
	w = aC
	x = aD
	y = aE
	z = aF
	R = aI
	S = aG
	T = aH
	goto r
z:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 32
	goto b
s:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	U = aP
	goto t
u:
	aR = m.G0
	A = aR - 16
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	aS = *(*int32)(unsafe.Add(a, uint32(B+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if z != 0 {
		goto A
	}
	V = 1
B:
	C = V
	D = aT
	E = A
	F = B
	goto v
A:
	V = 4
	goto B
w:
	m.StepsLeft = b - 1
	aV = Fn11086(m, F, v, w, x, y, C, D)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto z
	}
	goto x
y:
	m.G0 = E + 16
	goto b
k:
	m.G0 = u + 16
	goto l
}
func Fn5357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, v, w, x, y, z, b, A, B, C, D, E, F, G, g, c int32
	var h, o, p, q, r, H, I, J, K, L, N, O, s, P, Q, R int32
	var S, T, U, i, j, k, l, n, V, t, W, X, u, Y, Z, aa int32
	var ab, ac, ad, ae, d, af, ag, ah int32
	f = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	g = l0
	c = l1
	h = l2
	o = f
	p = f
	q = f
	r = f
b:
	H = m.G1
	if H == 2 {
		goto c
	}
	s = f
d:
	P = m.G1
	if P == 0 {
		goto e
	}
	i = c
	j = o
	k = p
	l = q
	n = r
f:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(s == t) != 0 {
		goto g
	}
	u = g
h:
	Y = m.G1
	if Y == 0 {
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
	b = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = A
	c = B
	h = C
	o = G
	p = D
	q = E
	r = F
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 28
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
	s = O
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = *(*int32)(unsafe.Add(a, uint32(c+8)))
	T = *(*int32)(unsafe.Add(a, uint32(c+12)))
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	i = U
	j = T
	k = Q
	l = R
	n = S
	goto f
g:
	m.StepsLeft = e - 1
	W = Fn5356(m, g, k, l, n, j, i, h)
	a = m.M
	e = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto j
	}
	u = W
	goto h
i:
	m.StepsLeft = e
	return u
}
func Fn5457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, z, A, B, C, e, D, E, F, G, H, h, d, f, r int32
	var s, I, J, K, L, N, O, P, t, Q, R, u, l, n, S, o int32
	var c, v, T, U, p, V, i, W, X, Y, w, Z, j, aa, x, q int32
	var ab, ac, ad, ae, af, ag, ah, g, ai, aj, ak int32
	k = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	h = l0
	d = l1
	f = l2
	r = k
	s = k
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	t = k
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	l = r
	n = s
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	o = n
i:
	c = h
	v = l
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = m.G1
	if T == 0 {
		goto k
	}
	p = v
l:
	V = m.G1
	i = 0
	W = m.G1
	if base.B2i32(o&base.B2i32(V == i) == i)&(base.B2i32(W == i)|base.B2i32(t == i)) != 0 {
		goto m
	}
	w = p
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
	x = c
p:
	q = x
a:
	ab = m.G1
	if ab == 0 {
		goto q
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
	h = D
	d = H
	f = E
	r = F
	s = G
	goto c
r:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 20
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
	t = P
	goto e
f:
	if f == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+68)))
	u = R & 16777215
t:
	l = u
	n = base.B2i32(uint32(d) <= uint32(h))
	goto g
s:
	u = 0
	goto t
h:
	if n != 0 {
		q = h
		goto a
	}
	o = base.B2i32(uint32(l) < 3)
	goto i
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if U == 47 {
		q = c
		goto a
	}
	p = 1
	goto l
m:
	m.StepsLeft = b - 1
	X = Fn4651(m, c, d, f)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto r
	}
	w = X
	goto n
o:
	j = c + w
	aa = base.B2i32(uint32(j) < uint32(d))
	if uint32(j) < uint32(d) {
		c = j
		v = aa
		goto j
	}
	x = j
	goto p
q:
	m.StepsLeft = b
	return q
}
func Fn5627(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, N, O, P, Q, R, h, S, T, U, c, r, s, V, W, X int32
	var Y, Z, aa, ab, i, ac, t, d, e, ad, u, j, ae, v, af, ag int32
	var ah, ai, aj, ak, al, k, am, an, ao, ap, aq, ar, as, w, at, au int32
	var f, av, x, aw, ax, y, ay, az, aA, aB, aC, aD, z, aE, aF, aG int32
	var aH, aI, A, aJ, B, aK, aL, C, l, D, E, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, n, aU, aV, aW, aX, aY, aZ, a0, F, a1, a2, o, a3 int32
	var G, a4, a5, a6, a7, a8, a9, ba, bb, H, bc, bd, be, bf, bg, I int32
	var bh, bi, J, p, bj, K, L, bk, bl, bm, bn, bo, bp, q, bq, br int32
	var bs int32
	_ = a4
	g = 0
	N = m.G1
	if N == 2 {
		goto e
	}
	c = l0
	r = g
	s = g
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	i = g
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	d = r
	e = s
j:
	ad = m.G1
	if e != 0 {
		goto k
	}
	u = 1
l:
	j = 0
	ae = m.G1
	if base.B2i32(ae == j)|base.B2i32(i == j) != 0 {
		goto m
	}
	v = j
n:
	if v != 0 {
		goto o
	}
	B = d
p:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	l = C
	D = base.B2i32(C == 0)
r:
	if D != 0 {
		goto s
	}
	E = 1
t:
	if E != 0 {
		goto u
	}
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = S
	r = U
	s = T
	goto f
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = L
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	m.StepsLeft = b
	return
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	i = ab
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = t
	e = base.B2i32(t == 0)
	goto j
k:
	u = ad
	goto l
m:
	v = u
	goto n
o:
	af = m.G1
	if af == 2 {
		goto y
	}
	k = d
z:
	am = m.G1
	if am == 2 {
		goto A
	}
	w = 0
B:
	at = m.G1
	if at == 0 {
		goto C
	}
	f = k
D:
	av = m.G1
	x = 0
	if base.B2i32(av == x)|base.B2i32(w == x) != 0 {
		goto E
	}
	y = f
F:
	ay = m.G1
	if ay == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aJ = m.G1
	if aJ == 1 {
		K = d
		L = 0
		goto a
	}
	B = A
	goto p
y:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	k = al
	goto z
H:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	z = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + z
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = f
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + z
	A = 0
	goto b
A:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	w = as
	goto B
C:
	m.StepsLeft = b - 1
	au = Fn12475(m, k)
	a = m.M
	b = m.StepsLeft
	f = au
	goto D
E:
	m.StepsLeft = b - 1
	aw = Fn12510(m, f)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto H
	}
	y = aw
	goto F
G:
	A = y
	goto b
q:
	l = B
	D = e
	goto r
s:
	E = aK
	goto t
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
J:
	goto v
I:
	aN = m.G1
	if aN == 2 {
		goto K
	}
	n = l
L:
	aU = m.G1
	if aU == 2 {
		goto M
	}
	F = 0
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
	o = n
P:
	a3 = m.G1
	G = 0
	if base.B2i32(a3 == G)|base.B2i32(F == G) != 0 {
		goto Q
	}
R:
	a6 = m.G1
	if a6 == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = 1
	bh = m.G1
	if bh == I {
		K = l
		L = I
		goto a
	}
	goto J
K:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	n = aT
	goto L
S:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + H
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = o
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + H
	goto c
M:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	F = a0
	goto N
O:
	m.StepsLeft = b - 1
	a2 = Fn12475(m, n)
	a = m.M
	b = m.StepsLeft
	o = a2
	goto P
Q:
	m.StepsLeft = b - 1
	a4 = Fn12510(m, o)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto S
	}
	goto R
w:
	J = c + 4
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	if p == 0 {
		m.StepsLeft = b - 1
		Fn12759(m, c)
		a = m.M
		b = m.StepsLeft
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	m.StepsLeft = b - 1
	Fn12759(m, p)
	a = m.M
	b = m.StepsLeft
	goto d
	goto d
}
func Fn5631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Y, Z, aa, ab, ac, p, ad, ae, q, F, af, ag, ah, ai, aj int32
	var ak, al, r, am, an, G, c, H, ao, s, ap, t, aq, I, u, J int32
	var ar, g, as, v, at, au, K, av, L, aw, N, O, ax, ay, az, aA int32
	var aB, h, aC, aD, aE, aF, w, i, j, P, aG, aH, aI, aJ, aK, aL int32
	var aM, k, aN, aO, d, aP, e, l, aQ, Q, aR, R, aS, aT, S, aU int32
	var x, aV, aW, f, aX, y, aY, aZ, T, a0, a1, z, a2, a3, a4, a5 int32
	var A, B, C, a6, a7, a8, a9, ba, bb, n, bc, bd, be, bf, bg, bh int32
	var bi, U, bj, bk, V, bl, bm, bn, bo, bp, bq, D, br, bs, bt int32
	var bu, W, X, E int64
	_ = a3
	o = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	q = l2
	F = o
	W = 0
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	r = o
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	c = F
	E = W
	H = o
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
k:
	aw = m.G1
	N = 0
	if base.B2i32(aw == N)|base.B2i32(r == N) != 0 {
		goto l
	}
m:
	bg = m.G1
	if bg == 0 {
		goto n
	}
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
s:
	bk = m.G1
	if bk == 0 {
		goto t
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
	p = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	bu = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = ad
	F = ae
	W = bu
	goto e
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = V
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = E
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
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
	r = al
	goto g
h:
	an = m.G0
	G = an - 16
	m.G0 = G
	X = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	c = G
	E = X
	H = base.B2i32(int64(uint64(X)>>32) == 0)
	goto i
j:
	if H != 0 {
		goto o
	}
	s = 0
	ap = m.G0
	t = ap - 16
	m.G0 = t
	aq = *(*int32)(unsafe.Add(a, _consts[39]))
	if aq != 0 {
		goto u
	}
	L = s
v:
	m.G0 = t + 16
	if L != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	goto k
u:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	if I == 0 {
		goto w
	}
	g = I
x:
	if g != 0 {
		goto y
	}
z:
	v = g
c:
	m.StepsLeft = b - 1
	at = Fn5629(m, v)
	a = m.M
	b = m.StepsLeft
	K = at
A:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(K+16))))
	L = int32(uint32(av)>>6) & 1
	goto v
B:
	au = *(*int32)(unsafe.Add(a, uint32(g+328)))
	K = au
	goto A
w:
	m.StepsLeft = b - 1
	u = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	if u == 0 {
		v = s
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if J == 0 {
		v = s
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(J+12)))
	g = ar
	goto x
y:
	as = *(*int32)(unsafe.Add(a, _consts[44]))
	if as == 0 {
		goto B
	}
	goto z
l:
	O = 0
	ax = m.G1
	if ax == 2 {
		goto C
	}
	w = q
	i = 25172945
	j = c
	P = O
D:
	aG = m.G1
	if aG == 2 {
		goto E
	}
	k = O
F:
	aN = m.G1
	if aN == 0 {
		goto G
	}
	e = w
	l = P
H:
	aQ = m.G1
	if e != 0 {
		goto I
	}
	Q = 1
J:
	if Q != 0 {
		goto K
	}
	x = e
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
	f = j
N:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto O
	}
	T = x
P:
	a0 = m.G1
	if a0 == 0 {
		goto Q
	}
	z = T
R:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(k == 2) != 0 {
		goto S
	}
T:
	a5 = m.G1
	if a5 == 0 {
		goto U
	}
V:
	bf = m.G1
	if bf == 1 {
		V = 0
		goto b
	}
	goto m
C:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = aC
	i = aF
	j = aD
	P = aE
	goto D
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = C
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
	goto V
E:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	k = aM
	goto F
G:
	aO = m.G0
	d = aO - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.StepsLeft = b - 1
	aP = Fn10339(m)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(aP == 0)
	l = d
	goto H
I:
	Q = aQ
	goto J
K:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(k == R) != 0 {
		goto W
	}
	S = e
X:
	aU = m.G1
	if aU == 0 {
		goto Y
	}
	x = S
	goto L
W:
	m.StepsLeft = b - 1
	aS = Fn10230(m, 2828, l)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		A = e
		B = j
		C = 0
		goto a
	}
	S = aS
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aW = *(*int32)(unsafe.Add(a, _consts[45]))
	f = aW
	goto N
O:
	y = 1
	m.StepsLeft = b - 1
	aY = Fn12700(m, 25379119, 8, y, f)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == y {
		A = x
		B = f
		C = y
		goto a
	}
	T = aY
	goto P
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	z = a1
	goto R
S:
	m.StepsLeft = b - 1
	a3 = Fn12460(m, f, i, z)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		A = z
		B = f
		C = 2
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	m.G0 = c + 16
	m.StepsLeft = b
	return base.I32_wrap_i64(E)
r:
	m.StepsLeft = b - 1
	Fn5634(m)
	a = m.M
	b = m.StepsLeft
	U = 1
	bj = m.G1
	if bj == U {
		V = U
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, r, s, t, u, v, e, w, x, y, z, d, b, j, k, A int32
	var B, C, D, E, F, G, l, H, n, I, J, o, p, K, g, h int32
	var L, q, N, O, P, Q, R, S, T, U, V, f, W, X, Y int32
	i = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	d = l0
	b = l1
	j = l2
	k = i
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	l = i
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	g = j
	h = k
g:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(l == q) != 0 {
		goto h
	}
i:
	O = m.G1
	if O == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	d = w
	b = x
	j = y
	k = z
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
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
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
	l = G
	goto e
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n&8192 != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+20)))
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	o = I
	p = J
m:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	g = p - 1
	h = K
	goto g
l:
	o = b + 12
	p = int32(uint32(n)>>15) & 127
	goto m
h:
	m.StepsLeft = c - 1
	Fn5908(m, h, g, b)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto k
	}
	goto i
j:
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P & -129
a:
	m.StepsLeft = c
	return 2
}
func Fn5749(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, I, J, r, K, L, N, O, P, Q, R int32
	var c, S, i, s, T, j, e, U, V, d, W, t, X, u, v, Y int32
	var Z, k, aa, w, ab, ac, f, ad, l, ae, af, n, ag, ah, ai, aj int32
	var ak, al, am, an, o, ao, ap, aq, ar, as, at, au, p, av, aw, x int32
	var ax, ay, y, az, aA, z, aB, aC, aD, aE, aF, A, aG, aH, aI, aJ int32
	var aK, aL, aM, B, aN, aO, aP, g, h, aQ, aR, aS, aT, aU, C, aV int32
	var aW, aX, aY, aZ int32
	_ = ae
	q = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	r = q
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	c = q
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	e = r
i:
	U = m.G1
	if U == 0 {
		goto j
	}
	d = e
k:
	W = m.G1
	if d != 0 {
		goto l
	}
	t = 1
m:
	if t != 0 {
		goto n
	}
	w = d
o:
	ab = m.G1
	if ab == 0 {
		goto p
	}
	f = w
q:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(c == 1) != 0 {
		goto r
	}
s:
	n = f
t:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(c == 2) != 0 {
		goto u
	}
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	B = n
x:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(c == 3) != 0 {
		goto y
	}
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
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
	r = J
	goto e
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = h
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + C
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = g
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + C
	m.StepsLeft = b
	return
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = R
	goto g
h:
	i = 0
	s = *(*int32)(unsafe.Add(a, _consts[46]))
	if s == i {
		j = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(s+168)))
	if T != 0 {
		j = i
		goto b
	}
	j = 1
b:
	e = j
	goto i
j:
	if e != 0 {
		B = e
		goto x
	}
	V = *(*int32)(unsafe.Add(a, _consts[46]))
	d = base.B2i32(base.B2i32(V != 0) == 0)
	goto k
l:
	t = W
	goto m
n:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(c == u) != 0 {
		goto B
	}
	k = d
C:
	aa = m.G1
	if aa == 0 {
		n = k
		goto t
	}
	w = k
	goto o
B:
	v = 0
	m.StepsLeft = b - 1
	Y = Fn10230(m, 2846, v)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		g = d
		h = v
		goto a
	}
	k = Y
	goto C
p:
	ac = *(*int32)(unsafe.Add(a, _consts[45]))
	f = ac
	goto q
r:
	l = 1
	m.StepsLeft = b - 1
	ae = Fn12700(m, 25389326, 34, l, f)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == l {
		g = f
		h = l
		goto a
	}
	goto s
u:
	ah = m.G1
	if ah == 2 {
		goto D
	}
	o = 1
E:
	ao = m.G1
	if ao == 2 {
		goto F
	}
	p = 0
G:
	av = m.G1
	if av == 0 {
		goto H
	}
I:
	aw = m.G1
	x = 0
	if base.B2i32(aw == x)|base.B2i32(p == x) != 0 {
		goto J
	}
K:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
M:
	aA = m.G1
	if aA == 0 {
		goto N
	}
O:
	aL = m.G1
	if aL == 1 {
		g = n
		h = 2
		goto a
	}
	goto v
D:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	o = an
	goto E
c:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = z
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + A
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = o
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + A
	goto O
F:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = au
	goto G
H:
	m.StepsLeft = b - 1
	Fn12605(m)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b - 1
	Fn12684(m)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		z = 0
		goto c
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn12483(m, o)
	a = m.M
	b = m.StepsLeft
	y = 1
	az = m.G1
	if az == y {
		z = y
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn5634(m)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		g = B
		h = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5801(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, A, B, C, D, E, k, F, G, l, n, H, I, J, K, L int32
	var N, O, o, P, Q, g, R, S, p, e, c, q, T, h, r, i int32
	var U, s, V, W, X, Y, Z, t, aa, ab, j, f, ac, ad, ae, af int32
	var ag, ah, ai, u, aj, ak, v, al, w, am, an, ao, ap, aq, ar, as int32
	var at, x, au, av, aw, ax, ay, y, az, aA, aB, aC, aD, aE, aF, aG int32
	var z, aH, aI, aJ int32
	d = 0
	A = m.G1
	if A == 2 {
		goto a
	}
	l = d
	n = d
b:
	H = m.G1
	if H == 2 {
		goto c
	}
	o = d
d:
	P = m.G1
	if P == 0 {
		goto e
	}
	e = l
	c = n
	q = d
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	i = e
h:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(o == s) != 0 {
		goto i
	}
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	y = i
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = G
	n = F
	goto b
n:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 8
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
	o = O
	goto d
e:
	Q = m.G0
	g = Q - 16
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	if R == 0 {
		goto o
	}
p:
	p = l0 + 7
	e = p
	c = g
	q = base.B2i32(519 < uint32(p))
	goto f
o:
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	goto p
g:
	if q == 0 {
		goto q
	}
	r = e
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	i = r
	goto h
q:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>3))+uint32(_consts[47]))))
	if uint32(h) < 5 {
		y = h
		goto l
	}
	r = h
	goto r
i:
	V = m.G1
	if V == 2 {
		goto s
	}
	j = 25350501
	f = c
t:
	ac = m.G1
	if ac == 2 {
		goto u
	}
	u = 0
v:
	aj = m.G1
	if aj == 0 {
		goto w
	}
x:
	al = m.G1
	w = 0
	if base.B2i32(al == w)|base.B2i32(u == w) != 0 {
		goto y
	}
z:
	an = m.G1
	if an == 0 {
		goto A
	}
B:
	ax = m.G1
	if ax == 1 {
		goto n
	}
	goto j
s:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 8
	Z = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = aa
	f = ab
	goto t
C:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = f
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 8
	goto B
u:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = ai
	goto v
w:
	ak = m.G0
	v = ak - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	goto x
y:
	m.StepsLeft = b - 1
	Fn5111(m, j, f)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto C
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aA = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[48])))
	m.G0 = c + 16
	m.StepsLeft = b
	return aA
}
func Fn5823(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, h, U, V, W, X, i, r, s, t, Y int32
	var Z, aa, ab, ac, ad, ae, u, af, ag, v, w, x, y, ah, z, A int32
	var B, ai, aj, ak, k, C, l, d, e, D, E, n, al, F, G, am int32
	var an, ao, ap, aq, ar, as, H, at, au, av, aw, ax, ay, az, I, aA int32
	var aB, g, J, aC, c, aD, K, aE, aF, L, aG, o, p, q, aH, N int32
	var aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	i = l0
	r = f
	s = f
	t = f
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	u = f
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	x = 16
	y = w + x
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(i+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+44)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+v)))
	if ai == aj {
		goto j
	}
	k = z
k:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	l = ah
	d = C
	e = k
	D = base.B2i32(k == C)
l:
	if D != 0 {
		goto m
	}
	E = 1
n:
	n = 0
	al = m.G1
	if base.B2i32(al == n)|base.B2i32(u == n) != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = U
	r = X
	s = V
	t = W
	goto f
t:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	u = ae
	goto h
i:
	l = r
	d = s
	e = t
	D = f
	goto l
j:
	ak = *(*int32)(unsafe.Add(a, uint32(B+48)))
	k = ak
	goto k
m:
	E = af
	goto n
o:
	F = E
	goto p
q:
	G = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	H = G
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	I = G
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	q = H
z:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(I == N) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
a:
	aU = m.G1
	if aU == 1 {
		goto t
	}
	goto r
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = as
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + O
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = az
	goto x
y:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		q = g
		goto z
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	J = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC != 0 {
		p = J
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if aD != K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+188)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aE != aF {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, K)
	a = m.M
	b = m.StepsLeft
d:
	L = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(p) {
		J = p
		goto E
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn5113(m, 25173319, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return l
}
func Fn5829(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, r, s, t, A int32
	var B, an, ao, ap, aq, ar, as, at, u, au, av, C, aw, e, h, ax int32
	var i, ay, D, f, az, aA, aB, aC, aD, j, aE, aF, aG, aH, k, E int32
	var F, G, aI, aJ, aK, aL, aM, aN, aO, H, aP, aQ, v, I, J, K int32
	var L, N, aR, l, aS, O, n, P, o, aT, Q, aU, R, S, T, U int32
	var V, aV, w, x, aW, W, y, aX, aY, aZ, a0, a1, a2, a3, a4, p int32
	var a5, a6, a7, a8, X, a9, Y, ba, bb, bc, c, bd, Z, be, bf, z int32
	var bg, aa, bh, ab, ac, bi, bj, bk, bl, bm, bn, g, bo, bp, bq int32
	q = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	r = l0
	s = l1
	t = l2
	A = q
	B = q
h:
	an = m.G1
	if an == 2 {
		goto i
	}
	u = q
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	e = A
	h = B
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	i = h
n:
	ay = m.G1
	D = 0
	if base.B2i32(ay == D)|base.B2i32(u == D) != 0 {
		goto o
	}
p:
	X = i
q:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
s:
	bb = m.G1
	if bb == 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = ai
	s = aj
	t = ak
	A = am
	B = al
	goto h
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ac
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	m.StepsLeft = b
	return
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	u = at
	goto j
k:
	av = m.G0
	C = av - 16
	m.G0 = C
	aw = *(*int32)(unsafe.Add(a, _consts[14]))
	e = C
	h = aw
	goto l
m:
	if h != 0 {
		X = h
		goto q
	}
	i = e + 12
	goto n
o:
	f = 0
	az = m.G1
	if az == 2 {
		goto v
	}
	k = i
	E = f
	F = f
	G = f
w:
	aI = m.G1
	if aI == 2 {
		goto x
	}
	H = f
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	O = f
	n = E
	P = F
	o = G
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	x = P
C:
	aW = m.G1
	W = 0
	if base.B2i32(aW == W)|base.B2i32(H == W) != 0 {
		goto D
	}
b:
	aY = m.G1
	if aY == 0 {
		goto E
	}
c:
	a8 = m.G1
	if a8 == 1 {
		ab = i
		ac = 0
		goto a
	}
	goto p
v:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = aE
	E = aH
	F = aF
	G = aG
	goto w
F:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = y
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	goto c
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	H = aO
	goto y
z:
	aQ = m.G0
	v = aQ - 16
	m.G0 = v
	I = *(*int32)(unsafe.Add(a, _consts[39]))
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	if J != 0 {
		l = J
		goto d
	}
	m.StepsLeft = b - 1
	K = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if N == L {
		l = L
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(N+12)))
	l = aR
d:
	aS = *(*int32)(unsafe.Add(a, uint32(I+44)))
	O = base.B2i32(l != aS)
	n = v
	P = l
	o = I
	goto A
B:
	if O == 0 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	if S != 0 {
		w = S
		goto e
	}
	m.StepsLeft = b - 1
	T = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if V == U {
		w = U
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(V+12)))
	w = aV
e:
	x = w
	goto C
G:
	Q = o + 48
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aU + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	goto b
D:
	y = 0
	m.StepsLeft = b - 1
	Fn11502(m, x, o, y, y, k)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto F
	}
	goto b
E:
	m.G0 = n + 16
	goto c
r:
	m.StepsLeft = b - 1
	Fn5821(m, r, s, t, 0)
	a = m.M
	b = m.StepsLeft
	Y = 1
	ba = m.G1
	if ba == Y {
		ab = X
		ac = Y
		goto a
	}
	goto s
t:
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	if bc == 0 {
		goto H
	}
I:
	m.G0 = e + 16
	goto u
H:
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	bd = *(*int32)(unsafe.Add(a, uint32(c+184)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if bd != Z {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+188)))
	bf = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if be != bf {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, Z)
	a = m.M
	b = m.StepsLeft
f:
	z = c + 48
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = bg - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aa
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if bh == 0 {
		goto J
	}
K:
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
	goto K
}
func Fn6001(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, F, G, H, I, f, J, K, L, d, g, u, N, O, P int32
	var Q, R, S, T, h, U, V, c, i, j, W, v, X, Y, Z, aa int32
	var ab, k, ac, ad, ae, e, l, n, af, ag, ah, ai, aj, ak, al, am int32
	var w, x, y, an, ao, z, ap, aq, ar, as, at, au, av, o, aw, ax int32
	var ay, A, az, p, aA, q, aB, aC, r, aD, B, aE, aF, aG, C, D int32
	var aH, aI, aJ, aK, aL, aM, s, aN, aO, aP int32
	t = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	d = l0
	g = l1
	u = t
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	h = t
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	i = g
	j = u
h:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(h == v) != 0 {
		goto i
	}
	p = d
j:
	aA = m.G1
	if aA != 0 {
		goto k
	}
	q = base.B2i32(p == 0)
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	r = q
n:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = J
	g = K
	u = L
	goto d
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = D
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 12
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
	h = T
	goto f
g:
	V = m.G0
	c = V - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	i = c + 4
	j = c
	goto h
i:
	X = m.G1
	if X == 2 {
		goto u
	}
	e = d
	l = 2934
	n = i
v:
	af = m.G1
	ag = m.G1
	if ag == 2 {
		goto w
	}
	w = 0
x:
	if base.B2i32(af == 0)|base.B2i32(w == 0) != 0 {
		goto y
	}
	z = e
z:
	ap = m.G1
	if ap == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G1
	if az == 1 {
		C = d
		D = 0
		goto a
	}
	p = A
	goto j
u:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = ac
	l = ad
	n = ae
	goto v
B:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = x
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	A = 0
	goto b
w:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	w = am
	goto x
y:
	x = 0
	y = 1
	m.StepsLeft = b - 1
	an = Fn9468(m, e, l, x, n, y)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == y {
		goto B
	}
	z = an
	goto z
A:
	A = z
	goto b
k:
	q = p
	goto l
m:
	if q != 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	r = aC
	goto n
o:
	m.StepsLeft = b - 1
	Fn5083(m, r, 25232024, 0)
	a = m.M
	b = m.StepsLeft
	B = 1
	aE = m.G1
	if aE == B {
		C = r
		D = B
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = j + 16
	goto t
}
func Fn6028(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var b, r, h, s, t, f, i, j, c, g, k, l, z, A, d, u int32
	var B, C, n, o, p, q, v, D, w, E, F, x, y int32
	var G, H, I int64
	b = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(uint32(r) >> 20)
	s = h & 15
	if s == b {
		goto a
	}
	t = 16
	f = l1 + t
	i = l0 + 20
	j = l0 + t
	if s != 1 {
		goto b
	}
	p = b
	q = b
c:
	v = q + f
	D = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if D == 0 {
		goto a
	}
	w = 3
	I = *(*int64)(unsafe.Add(a, uint32(l1+20+q<<(uint(w)%32))))
	*(*int64)(unsafe.Add(a, uint32(i+p<<(uint(w)%32)))) = I
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(p+j))) = uint8(E)
a:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 16
	y = int32(uint32(r)>>(uint(x)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(l0))) = F&-16711681 | y<<20 | y<<(uint(x)%32)
	m.StepsLeft = e
	return
b:
	c = b
	g = 0
	k = b
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	l = k + f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z != 0 {
		goto e
	}
	d = c
f:
	u = l + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if B != 0 {
		goto g
	}
	n = d
h:
	o = k + 2
	if h&14 != o {
		c = n
		g = g + 16
		k = o
		goto d
	}
	if h&1 == 0 {
		goto a
	}
	p = n
	q = o
	goto c
e:
	G = *(*int64)(unsafe.Add(a, uint32(g+f+4)))
	*(*int64)(unsafe.Add(a, uint32(i+c<<3))) = G
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(A)
	d = c + 1
	goto f
g:
	H = *(*int64)(unsafe.Add(a, uint32(g+f+12)))
	*(*int64)(unsafe.Add(a, uint32(i+d<<3))) = H
	C = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(C)
	n = d + 1
	goto h
}
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, H, I, J, K, L, c, N, O, P, Q, R, e, f, g, h int32
	var j, S, T, U, V, W, X, Y, k, Z, r, aa, s, t, ab, ac int32
	var ad, ae, af, ag, ah, u, ai, aj, ak, al, am, an, ao, v, ap, aq int32
	var l, ar, w, x, as, at, au, av, aw, ax, ay, y, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, z, aI, aJ, aK, i, n, o, p, aL, aM, A int32
	var aN, B, aO, C, D, E, F, G, aP, aQ, aR, aS, aT, aU, d, aV int32
	var aW, aX int32
	q = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	e = l0
	f = l1
	g = l2
	h = l3
	j = q
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	k = q
e:
	Z = m.G1
	if h != 0 {
		goto f
	}
	r = 1
g:
	if r != 0 {
		goto h
	}
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	i = e
	n = g
	o = h
	p = j
k:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	B = i
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = N
	f = O
	g = P
	h = Q
	j = R
	goto c
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = G
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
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
	k = Y
	goto e
f:
	r = Z
	goto g
h:
	aa = m.G1
	s = 0
	if base.B2i32(aa == s)|base.B2i32(k == s) != 0 {
		goto o
	}
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	goto i
o:
	t = 0
	ab = m.G1
	if ab == 2 {
		goto r
	}
	u = t
s:
	ai = m.G1
	if ai == 2 {
		goto t
	}
	v = t
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	l = u
w:
	ar = m.G1
	w = 0
	if base.B2i32(ar == w)|base.B2i32(v == w) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
		goto z
	}
A:
	aE = m.G1
	if aE == 1 {
		C = e
		D = g
		E = h
		F = j
		G = 0
		goto a
	}
	goto p
r:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = ah
	goto s
B:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = x
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + y
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = l
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + y
	goto A
t:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	v = ao
	goto u
v:
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	l = aq
	goto w
x:
	x = 0
	m.StepsLeft = b - 1
	Fn5083(m, l, 25231861, x)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto B
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	i = aK
	n = aI
	o = aJ
	p = aH
	goto k
l:
	m.StepsLeft = b - 1
	aM = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, p, n)
	a = m.M
	b = m.StepsLeft
	A = 1
	aN = m.G1
	if aN == A {
		C = i
		D = n
		E = o
		F = p
		G = A
		goto a
	}
	B = aM
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	m.StepsLeft = b
	return 0
}
func Fn6074(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ai, aj, ak, al, am, s, an, ao, ap, t, D, u, aq, ar, as int32
	var at, au, av, aw, v, ax, ay, j, az, E, k, aA, aB, aC, aD, aE int32
	var e, aF, aG, aH, aI, aJ, aK, f, l, n, F, G, H, aL, aM, aN int32
	var aO, aP, aQ, aR, w, aS, aT, o, I, J, aU, aV, aW, p, i, x int32
	var aX, K, L, aY, aZ, d, a0, a1, N, g, y, q, z, a2, O, P int32
	var Q, R, a3, S, T, U, V, W, a4, X, a5, a6, Y, Z, aa, ab int32
	var ac, a7, a8, a9, ba, bb, bc, h, bd, be, bf, ad, bg, c, bh, bi int32
	var A, bj, bk, ae, bl, bm, bn, bo, B, bp, bq, af, ag, ah, br, bs int32
	var bt, bu, bv, bw, C, bx, by, bz int32
	_ = bk
	r = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	t = l0
	D = r
	u = r
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	v = r
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	j = D
j:
	az = m.G1
	E = 0
	if base.B2i32(az == E)|base.B2i32(v == E) != 0 {
		goto k
	}
	c = j
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	A = u
n:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(v == 1) != 0 {
		goto o
	}
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = an
	D = ap
	u = ao
	goto f
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ah
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(C))) = t
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ag
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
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
	v = aw
	goto h
i:
	ay = *(*int32)(unsafe.Add(a, _consts[49]))
	j = ay
	goto j
k:
	k = 0
	aA = m.G1
	if aA == 2 {
		goto r
	}
	f = j
	l = 8
	n = 40
	F = k
	G = k
	H = k
s:
	aL = m.G1
	if aL == 2 {
		goto t
	}
	w = k
u:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	p = F
	i = G
	x = H
w:
	aX = m.G1
	K = 0
	if base.B2i32(aX == K)|base.B2i32(w == K) != 0 {
		goto x
	}
	d = n
y:
	a0 = m.G1
	a1 = m.G1
	if a1 != 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d&3 != 0 {
		y = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g&31 != 26 {
		y = g
		goto a
	}
	if g&127002 == 53274 {
		y = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -131078
	P = g
	Q = N
	R = i
A:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	S = P
	T = Q
	U = R
	V = base.B2i32(a3&64 == 0)
B:
	if V != 0 {
		goto C
	}
	W = 1
D:
	if W != 0 {
		goto E
	}
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		af = j
		ag = u
		ah = 0
		goto b
	}
	c = ad
	goto l
r:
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
	f = aF
	l = aK
	n = aG
	F = aH
	G = aI
	H = aJ
	goto s
d:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ac
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	ad = 0
	goto c
t:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	w = aR
	goto u
v:
	aT = m.G0
	o = aT - 16
	m.G0 = o
	m.StepsLeft = b - 1
	I = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	J = 12
	aU = *(*int32)(unsafe.Add(a, uint32(I+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+J)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	p = o
	i = aW
	x = o + J
	goto w
x:
	L = 1
	m.StepsLeft = b - 1
	aY = Fn5646(m, i, f, l, L, n, x)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == L {
		Y = f
		Z = l
		aa = n
		ab = i
		ac = 0
		goto d
	}
	d = aY
	goto y
z:
	S = f
	T = l
	U = i
	V = f
	goto B
a:
	q = int32(uint32(N-12) >> 2)
	z = 127
	a2 = base.B2i32(uint32(q) < uint32(z))
	if uint32(q) < uint32(z) {
		goto H
	}
	O = z
I:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = O<<19 | 1610612736
	P = y
	Q = q
	R = a2
	goto A
H:
	O = q
	goto I
C:
	W = a0
	goto D
E:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(w == 1) != 0 {
		goto J
	}
K:
	goto F
J:
	m.StepsLeft = b - 1
	Fn5647(m, d)
	a = m.M
	b = m.StepsLeft
	X = 1
	a5 = m.G1
	if a5 == X {
		Y = S
		Z = T
		aa = d
		ab = U
		ac = X
		goto d
	}
	goto K
G:
	m.G0 = p + 16
	ad = d
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 2
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bi | 16777216
	A = c + 16
	goto n
o:
	m.StepsLeft = b - 1
	bk = Fn9432(m, A, 27754096, t)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bl = m.G1
	if bl == ae {
		af = c
		ag = A
		ah = ae
		goto b
	}
	goto p
q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bn | 32768
	bo = m.G0
	B = bo - 16
	m.G0 = B
	bp = *(*int32)(unsafe.Add(a, _consts[14]))
	if bp == 0 {
		goto L
	}
M:
	m.G0 = B + 16
	m.StepsLeft = b
	return c
L:
	m.StepsLeft = b - 1
	bq = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bq
	goto M
}
func Fn6214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, aj, ak, al, u, am, an, v, w, ao, ap, aq, ar, as, at int32
	var au, x, av, aw, y, ax, l, d, ay, n, az, z, e, aA, aB, aC int32
	var aD, aE, f, aF, aG, aH, aI, g, A, B, C, aJ, aK, aL, aM, aN int32
	var aO, aP, D, aQ, aR, o, E, F, G, H, I, aS, h, aT, J, i int32
	var K, j, aU, L, aV, N, O, P, Q, R, aW, p, q, aX, S, r int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, k, a6, a7, a8, a9, ba, T, U int32
	var V, s, W, X, Y, bb, Z, aa, ab, ac, ad, bc, c, bd, ae, be int32
	var bf, t, bg, af, bh, bi, bj, bk, bl, bm, bn, ag, bo, bp, bq int32
	ah = m.G1
	if ah == 2 {
		goto g
	}
	v = l0
	w = l2
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	x = 0
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	l = v
	d = w
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	n = l
n:
	az = m.G1
	z = 0
	if base.B2i32(az == z)|base.B2i32(x == z) != 0 {
		goto o
	}
a:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	an = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = am
	w = an
	goto h
q:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = n
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = d
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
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
	x = au
	goto j
k:
	aw = m.G0
	y = aw - 16
	m.G0 = y
	ax = *(*int32)(unsafe.Add(a, _consts[14]))
	l = ax
	d = y
	goto l
m:
	if l != 0 {
		goto a
	}
	n = d + 12
	goto n
o:
	e = 0
	aA = m.G1
	if aA == 2 {
		goto r
	}
	g = n
	A = e
	B = e
	C = e
s:
	aJ = m.G1
	if aJ == 2 {
		goto t
	}
	D = e
u:
	aQ = m.G1
	if aQ == 0 {
		goto v
	}
	J = e
	i = A
	K = B
	j = C
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	q = K
y:
	aX = m.G1
	S = 0
	if base.B2i32(aX == S)|base.B2i32(D == S) != 0 {
		goto z
	}
b:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
c:
	a9 = m.G1
	if a9 == 1 {
		goto q
	}
	goto a
r:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = aF
	A = aI
	B = aG
	C = aH
	goto s
B:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = r
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	goto c
t:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	D = aP
	goto u
v:
	aR = m.G0
	o = aR - 16
	m.G0 = o
	E = *(*int32)(unsafe.Add(a, _consts[39]))
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	if F != 0 {
		h = F
		goto d
	}
	m.StepsLeft = b - 1
	G = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if I == H {
		h = H
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(I+12)))
	h = aS
d:
	aT = *(*int32)(unsafe.Add(a, uint32(E+44)))
	J = base.B2i32(h != aT)
	i = o
	K = h
	j = E
	goto w
x:
	if J == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, _consts[14]))
	if O != 0 {
		p = O
		goto e
	}
	m.StepsLeft = b - 1
	P = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if R == Q {
		p = Q
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R+12)))
	p = aW
e:
	q = p
	goto y
C:
	L = j + 48
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aV + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	goto b
z:
	r = 0
	m.StepsLeft = b - 1
	Fn11502(m, q, j, r, r, g)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto B
	}
	goto b
A:
	m.G0 = i + 16
	goto c
p:
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		goto D
	}
	ad = 1
E:
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	if bc == 0 {
		goto F
	}
G:
	m.G0 = d + 16
	m.StepsLeft = b
	return ad
D:
	V = U
	s = T + 4
	W = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 61
	m.StepsLeft = b - 1
	Y = Fn12734(m, V, X)
	a = m.M
	b = m.StepsLeft
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bb == X {
		goto I
	}
	Z = 0
J:
	aa = W + base.B2i32(Z != 0)
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab != 0 {
		V = ab
		s = s + 4
		W = aa
		goto H
	}
	ac = 1
	ad = aa<<(uint(ac)%32) | ac
	goto E
I:
	Z = Y
	goto J
F:
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	bd = *(*int32)(unsafe.Add(a, uint32(c+184)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if bd != ae {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+188)))
	bf = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if be != bf {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, ae)
	a = m.M
	b = m.StepsLeft
f:
	t = c + 48
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	af = bg - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if bh == 0 {
		goto K
	}
L:
	goto G
K:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
	goto L
}
func Fn6223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, f, w, x, y, z, c, d, g, e, A, B int32
	var C, D, E, F, G, h, H, p, I, J, i, K, L, q, N, O int32
	var k, P, Q, R, S, l, n, o, T, U, V, W, X, Y, j, Z int32
	var aa, ab int32
	r = m.G1
	if r == 2 {
		goto d
	}
	c = l0
	d = l1
	g = l2
	e = l3
e:
	A = m.G1
	if A == 2 {
		goto f
	}
	h = 0
g:
	H = m.G1
	p = 0
	if base.B2i32(H == p)|base.B2i32(h == p) != 0 {
		goto h
	}
i:
	J = m.G1
	if J != 0 {
		goto j
	}
	i = base.B2i32(c == 0)
k:
	K = m.G1
	if K == 0 {
		goto l
	}
m:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
a:
	O = m.G1
	if O != 0 {
		goto o
	}
	k = base.B2i32(d == 0)
p:
	P = m.G1
	if P == 0 {
		goto q
	}
r:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
b:
	S = m.G1
	if S == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = w
	d = x
	g = y
	e = z
	goto e
c:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = o
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 16
	m.StepsLeft = b
	return 0
f:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	h = G
	goto g
h:
	m.StepsLeft = b - 1
	Fn6029(m, e, c, d, g)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		l = c
		n = g
		o = 0
		goto c
	}
	goto i
j:
	i = g
	goto k
l:
	if i != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5653(m, e, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	N = m.G1
	if N == q {
		l = c
		n = i
		o = q
		goto c
	}
	goto a
o:
	k = c
	goto p
q:
	if k != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5653(m, e, d)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		l = k
		n = i
		o = 2
		goto c
	}
	goto b
t:
	m.StepsLeft = b
	return 0
}
func Fn6288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, e, A, B, C, D, l, n, h, c, E, F int32
	var G, H, I, J, K, i, L, N, o, d, f, O, P, p, Q, R int32
	var q, j, S, k, T, U, r, V, W, X, s, t, u, Y, Z, aa int32
	var ab, ac, ad, g, ae, af, ag int32
	_ = U
	v = m.G1
	if v == 2 {
		goto b
	}
	l = l0
	n = l1
	h = l2
	c = l3
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	i = 0
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	d = l
	f = n
g:
	O = m.G1
	if O|f != 0 {
		goto h
	}
	j = c >> 1
i:
	S = m.G1
	if S == 0 {
		goto j
	}
	k = f
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
m:
	W = m.G1
	if W == 0 {
		goto n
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
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = A
	n = B
	h = C
	c = D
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
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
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
	i = K
	goto e
f:
	N = m.G0
	o = N - 16
	m.G0 = o
	d = o
	f = base.B2i32(c&1 == 0)
	goto g
h:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(i == p) != 0 {
		goto o
	}
	q = c
p:
	j = q
	goto i
o:
	m.StepsLeft = b - 1
	Q = Fn7468(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = f
		t = c
		u = 0
		goto a
	}
	q = Q
	goto p
j:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 8589934594
	k = d + 8
	goto k
l:
	m.StepsLeft = b - 1
	U = Fn6259(m, h, 2, j, k)
	a = m.M
	b = m.StepsLeft
	r = 1
	V = m.G1
	if V == r {
		s = k
		t = j
		u = r
		goto a
	}
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return X
}
func Fn6390(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, Y, Z, aa, ab, ac, q, ad, ae, af, c, D, E, ag, ah, ai int32
	var aj, ak, al, am, F, an, G, ao, H, ap, r, s, aq, I, j, ar int32
	var as, at, au, av, f, aw, ax, ay, az, aA, t, u, J, v, K, aB int32
	var aC, aD, aE, aF, aG, aH, w, aI, aJ, L, aK, k, l, aL, N, aM int32
	var aN, d, aO, O, aP, aQ, g, P, aR, aS, Q, aT, aU, R, aV, S int32
	var T, U, aW, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, n, a7 int32
	var x, o, a8, e, V, a9, ba, y, bb, W, z, A, X, bc, i, bd int32
	var be, p, bf, bg, bh, bi, bj, bk, bl, B, bm, bn, bo int32
	_ = aS
	C = 0
	Y = m.G1
	if Y == 2 {
		goto f
	}
	c = l0
	D = l1
	E = C
g:
	ag = m.G1
	if ag == 2 {
		goto h
	}
	F = C
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	r = D
	s = E
k:
	aq = m.G1
	I = 0
	if base.B2i32(aq == I)|base.B2i32(F == I) != 0 {
		goto l
	}
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = ad
	D = ae
	E = af
	goto g
p:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = s
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	m.StepsLeft = b
	return
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	F = am
	goto i
j:
	G = c + 4
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if ao != 0 {
		goto q
	}
	H = 0
r:
	*(*int64)(unsafe.Add(a, uint32(G))) = -4294967296
	ap = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = H
	s = ap
	goto k
q:
	*(*int32)(unsafe.Add(a, _consts[51])) = 58
	H = -1
	goto r
l:
	j = 0
	ar = m.G1
	if ar == 2 {
		goto s
	}
	t = r
	u = s
	J = j
	v = j
	K = j
t:
	aB = m.G1
	if aB == 2 {
		goto u
	}
	w = j
v:
	aI = m.G1
	if aI == 0 {
		goto w
	}
	k = J
	l = K
x:
	aL = m.G1
	N = 0
	if base.B2i32(aL == N)|base.B2i32(w == N) != 0 {
		goto y
	}
	d = v
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	P = k
B:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(w == 1) != 0 {
		goto C
	}
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
c:
	a5 = m.G1
	if a5 == 1 {
		goto p
	}
	goto m
s:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = aw
	u = aA
	J = ax
	v = ay
	K = az
	goto t
d:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = U
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
	goto c
u:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = aH
	goto v
w:
	aJ = m.G0
	L = aJ - 16
	m.G0 = L
	aK = *(*int32)(unsafe.Add(a, _consts[52]))
	k = aK
	l = L
	goto x
y:
	m.StepsLeft = b - 1
	aM = Fn5659(m, k, 12, 27860332)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		S = k
		T = v
		U = 0
		goto d
	}
	d = aM
	goto z
A:
	O = d + 20
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if aP&1 == 0 {
		goto F
	}
	g = O
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+4))) = t
	P = g
	goto B
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	g = aQ
	goto G
C:
	m.StepsLeft = b - 1
	aS = Fn7663(m, d)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aT = m.G1
	if aT == Q {
		S = P
		T = d
		U = Q
		goto d
	}
	goto D
E:
	m.StepsLeft = b - 1
	R = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	aV = *(*int32)(unsafe.Add(a, uint32(R+28)))
	*(*int32)(unsafe.Add(a, uint32(aV+144))) = d
	m.G0 = l + 16
	goto c
n:
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	if n == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == a7 {
		goto H
	}
	x = n
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if o == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a8 != c {
		x = o
		goto I
	}
	e = o
	V = x + 4
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(V))) = a9
	ba = m.G0
	y = ba - 16
	m.G0 = y
	if e == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, _consts[39]))
	if bb != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn12758(m, e)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = y + 16
e:
	goto o
H:
	e = n
	V = 28507520
	goto J
K:
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	if W == 0 {
		goto L
	}
	i = W
M:
	if i == 0 {
		p = i
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[44]))
	if bd != 0 {
		p = i
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+328)))
	m.StepsLeft = b - 1
	Fn5747(m, be, e)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	bf = Fn5629(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, bf, e)
	a = m.M
	b = m.StepsLeft
	goto b
L:
	m.StepsLeft = b - 1
	z = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	A = 0
	if z == A {
		p = A
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if X == 0 {
		p = A
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(X+12)))
	i = bc
	goto M
}
func Fn6467(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, F, G, H, I, J, K, L, e, N, O, P, Q, R, S, T int32
	var c, U, r, f, s, V, g, t, W, d, X, u, v, Y, Z, h int32
	var aa, i, ab, ac, ad, ae, af, w, ag, ah, x, y, ai, aj, ak, al int32
	var am, an, ao, z, ap, aq, j, A, k, l, ar, B, as, at, au, av int32
	var aw, ax, ay, az, C, aA, aB, aC, D, aD, aE, aF, n, aG, aH, aI int32
	var o, p, aJ, aK, aL, aM, aN, E, aO, aP, aQ, aR, aS int32
	q = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	e = l0
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	c = q
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	f = e
	s = q
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	d = f
j:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(c == u) != 0 {
		goto k
	}
l:
	Z = m.G1
	if Z == 0 {
		goto m
	}
	h = d
n:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(c == 1) != 0 {
		goto o
	}
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	n = h
r:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(c == 2) != 0 {
		goto s
	}
t:
	aI = m.G1
	if aI == 0 {
		goto u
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
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = p
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + E
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = o
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + E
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
	c = T
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(e+12)))
	f = r
	s = base.B2i32(r == 0)
	goto h
i:
	if s != 0 {
		W = *(*int32)(unsafe.Add(a, _consts[54]))
		d = W
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if g < 0 {
		h = g
		goto n
	}
	t = 1
	m.StepsLeft = b
	return g<<(uint(t)%32) | t
k:
	v = 0
	m.StepsLeft = b - 1
	Fn5083(m, d, 25238680, v)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		o = d
		p = v
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = 0
	ab = m.G1
	if ab == 2 {
		goto v
	}
	x = i
	y = i
w:
	ai = m.G1
	if ai == 2 {
		goto x
	}
	z = i
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	k = x
	l = y
A:
	ar = m.G1
	B = 0
	if base.B2i32(ar == B)|base.B2i32(z == B) != 0 {
		goto B
	}
C:
	at = m.G1
	if at == 0 {
		goto D
	}
b:
	D = 1
	aD = m.G1
	if aD == D {
		o = h
		p = D
		goto a
	}
	goto p
v:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	ah = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = ah
	y = ag
	goto w
E:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 8
	goto b
x:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	z = ao
	goto y
z:
	aq = m.G0
	j = aq - 16
	m.G0 = j
	m.StepsLeft = b - 1
	A = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	k = A
	l = j
	goto A
B:
	m.StepsLeft = b - 1
	Fn10210(m, k)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto E
	}
	goto C
D:
	m.G0 = l + 16
	goto b
q:
	aF = *(*int32)(unsafe.Add(a, _consts[54]))
	n = aF
	goto r
s:
	m.StepsLeft = b - 1
	Fn5083(m, n, 27754832, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		o = n
		p = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6504(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, E, F, G, H, I, J, K, f, L, N, O, P, Q, R, S int32
	var d, T, q, c, r, U, V, W, s, X, e, Y, t, u, Z, aa int32
	var g, ab, h, ac, ad, ae, af, ag, v, ah, ai, w, x, aj, ak, al int32
	var am, an, ao, ap, y, aq, ar, i, z, j, k, as, A, at, au, av int32
	var aw, ax, ay, az, aA, B, aB, aC, aD, C, aE, aF, aG, l, aH, aI int32
	var aJ, n, o, aK, aL, aM, aN, aO, D, aP, aQ, aR, aS, aT int32
	p = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	f = l0
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	d = p
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	c = f
	r = p
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	e = c
j:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(d == t) != 0 {
		goto k
	}
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	g = e
n:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	l = g
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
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
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = o
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + D
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = n
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + D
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
	d = S
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = q
	r = base.B2i32(q == 0)
	goto h
i:
	if r != 0 {
		X = *(*int32)(unsafe.Add(a, _consts[54]))
		e = X
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if V < 0 {
		g = c
		goto n
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	if W&1 != 0 {
		goto v
	}
	s = 6
w:
	m.StepsLeft = b
	return s
v:
	s = 0
	goto w
k:
	u = 0
	m.StepsLeft = b - 1
	Fn5083(m, e, 25238680, u)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		n = e
		o = u
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = 0
	ac = m.G1
	if ac == 2 {
		goto x
	}
	w = h
	x = h
y:
	aj = m.G1
	if aj == 2 {
		goto z
	}
	y = h
A:
	aq = m.G1
	if aq == 0 {
		goto B
	}
	j = w
	k = x
C:
	as = m.G1
	A = 0
	if base.B2i32(as == A)|base.B2i32(y == A) != 0 {
		goto D
	}
E:
	au = m.G1
	if au == 0 {
		goto F
	}
b:
	C = 1
	aE = m.G1
	if aE == C {
		n = g
		o = C
		goto a
	}
	goto p
x:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = ai
	x = ah
	goto y
G:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 8
	goto b
z:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	y = ap
	goto A
B:
	ar = m.G0
	i = ar - 16
	m.G0 = i
	m.StepsLeft = b - 1
	z = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	j = z
	k = i
	goto C
D:
	m.StepsLeft = b - 1
	Fn10210(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto G
	}
	goto E
F:
	m.G0 = k + 16
	goto b
q:
	aG = *(*int32)(unsafe.Add(a, _consts[54]))
	l = aG
	goto r
s:
	m.StepsLeft = b - 1
	Fn5083(m, l, 27754832, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		n = l
		o = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6522(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, j, ah, ai, aj, g, k, l, ak, al, am int32
	var an, ao, ap, aq, n, ar, E, as, at, F, au, av, G, e, o, aw int32
	var ax, ay, p, H, az, I, aA, aB, J, aC, K, q, L, aD, aE, r int32
	var s, aF, f, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, t, u, v, w, x, N, O, P, aT, aU, aV, aW, aX, aY, aZ int32
	var Q, a0, a1, y, z, a2, a3, R, h, A, B, C, a4, S, a5, a6 int32
	var T, a7, a8, a9, ba, bb, bc, bd, d, be, bf, bg, U, V, bh, W int32
	var X, bi, Y, Z, aa, ab, bj, bk, bl, bm, bn, bo, D, bp, bq, br int32
	i = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	g = l0
	k = i
	l = i
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	n = i
g:
	ar = m.G1
	E = 0
	if base.B2i32(ar == E)|base.B2i32(n == E) != 0 {
		goto h
	}
	F = k
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	e = g
	o = F
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	r = o
	s = l
m:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
	W = e
o:
	X = W
p:
	bi = m.G1
	if bi == 0 {
		goto q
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
	j = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = ah
	k = aj
	l = ai
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ab
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aa
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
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
	m.StepsLeft = b - 1
	as = Fn6415(m, g)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		Y = g
		Z = k
		aa = l
		ab = 0
		goto a
	}
	F = as
	goto i
j:
	av = *(*int32)(unsafe.Add(a, uint32(g+20)))
	G = *(*int32)(unsafe.Add(a, uint32(av+4)))
	e = G
	o = base.B2i32(G == 0)
	goto k
l:
	if o != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if ax&31 == 11 {
		X = e
		goto p
	}
b:
	ay = m.G0
	p = ay - 16
	m.G0 = p
	m.StepsLeft = b - 1
	H = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = H
	az = *(*int32)(unsafe.Add(a, uint32(H+8)))
	m.StepsLeft = b - 1
	I = Fn10870(m, az)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto r
	}
	J = 0
s:
	m.G0 = p + 16
	aC = m.G0
	K = 16
	q = aC - K
	m.G0 = q
	m.StepsLeft = b - 1
	L = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = L
	aD = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	aE = Fn10845(m, aD)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + K
	r = J
	s = base.B2i32(aE != 0)
	goto m
r:
	aA = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+32)))
	J = aB
	goto s
n:
	f = 0
	aG = m.G1
	if aG == 2 {
		goto t
	}
	t = e
	u = r
	v = f
	w = f
	x = s
	N = f
	O = f
	P = f
u:
	aT = m.G1
	if aT == 2 {
		goto v
	}
	Q = f
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	h = x
	A = N
	B = O
	C = P
y:
	a4 = m.G1
	S = 0
	if base.B2i32(a4 == S)|base.B2i32(Q == S) != 0 {
		goto z
	}
	T = h
A:
	a7 = m.G1
	if a7 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	bh = m.G1
	if bh == V {
		Y = e
		Z = r
		aa = s
		ab = V
		goto a
	}
	W = U
	goto o
t:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 32
	aK = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = aL
	u = aM
	v = aN
	w = aO
	x = aP
	N = aS
	O = aQ
	P = aR
	goto u
C:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 32
	U = 0
	goto c
v:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	Q = aZ
	goto w
x:
	a1 = m.G0
	y = a1 - 16
	m.G0 = y
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	a2 = *(*int32)(unsafe.Add(a, uint32(z+8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	if x != 0 {
		goto D
	}
	R = 0
E:
	h = R
	A = a3
	B = y
	C = z
	goto y
D:
	R = 3
	goto E
z:
	m.StepsLeft = b - 1
	a5 = Fn11086(m, C, t, u, v, w, h, A)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto C
	}
	T = a5
	goto A
B:
	m.G0 = B + 16
	U = T
	goto c
q:
	m.StepsLeft = b
	return X
}
func Fn6593(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, L, N, O, P, Q, s, R, S, c, i, T, U, V, W, X int32
	var Y, Z, j, aa, ab, ac, t, u, ad, ae, d, v, w, af, x, ag int32
	var ah, y, ai, g, aj, ak, al, z, am, an, ao, ap, aq, e, ar, as int32
	var at, au, av, aw, k, l, n, o, h, A, ax, ay, az, aA, aB, aC int32
	var aD, B, aE, aF, p, q, aG, C, aH, aI, D, aJ, aK, aL, aM, aN int32
	var aO, aP, f, aQ, aR, aS, E, F, aT, G, H, aU, I, J, aV, aW int32
	var aX, aY, aZ, a0, K, a1, a2, a3 int32
	r = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	i = r
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	j = r
f:
	aa = m.G1
	ab = m.G1
	if ab != 0 {
		goto g
	}
	ac = m.G0
	t = 16
	u = ac - t
	m.G0 = u
	ad = *(*int32)(unsafe.Add(a, uint32(c+t)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+128)))
	d = u
	v = base.B2i32(ae != 2)
h:
	if v != 0 {
		goto i
	}
	w = 1
j:
	if w != 0 {
		goto k
	}
	g = c
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	G = g
p:
	H = G
q:
	aU = m.G1
	if aU == 0 {
		goto r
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
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = R
	i = S
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = J
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(K))) = I
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = d
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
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
	d = i
	v = i
	goto h
i:
	w = aa
	goto j
k:
	af = m.G1
	x = 0
	if base.B2i32(af == x)|base.B2i32(j == x) != 0 {
		goto s
	}
	y = c
t:
	ai = m.G1
	if ai == 0 {
		H = 10
		goto q
	}
	g = y
	goto l
s:
	m.StepsLeft = b - 1
	ag = Fn6614(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		I = c
		J = 0
		goto a
	}
	y = ag
	goto t
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	ak = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	goto n
o:
	z = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	k = 3336
	l = g
	n = 3337
	o = g
	h = d
	A = z
v:
	ax = m.G1
	if ax == 2 {
		goto w
	}
	B = z
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	q = A
z:
	aG = m.G1
	C = 0
	if base.B2i32(aG == C)|base.B2i32(B == C) != 0 {
		goto A
	}
	D = h
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = 1
	aT = m.G1
	if aT == F {
		I = g
		J = F
		goto a
	}
	G = E
	goto p
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k = ar
	l = as
	n = at
	o = au
	h = av
	A = aw
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
	E = 0
	goto b
w:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	B = aD
	goto x
y:
	aF = m.G0
	p = aF - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	q = p
	goto z
A:
	m.StepsLeft = b - 1
	aH = Fn5297(m, k, l, n, o, h)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	D = aH
	goto B
C:
	m.G0 = q + 16
	E = D
	goto b
r:
	m.G0 = d + 16
	m.StepsLeft = b
	return H
}
func Fn6604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, au, av, aw, ax, i, ay, az, aA, aB, J, p, j, q, aC, aD int32
	var aE, aF, aG, aH, aI, r, aJ, K, aK, aL, s, k, aM, L, c, aN int32
	var aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, t, u, N, O, P, aX int32
	var aY, aZ, a0, a1, a2, a3, v, a4, a5, Q, w, x, a6, R, S, T int32
	var U, d, y, z, A, V, a7, W, a8, B, X, l, C, D, f, E int32
	var a9, Y, Z, ba, bb, n, bc, g, bd, aa, be, ab, bf, ac, ad, bg int32
	var bh, bi, bj, bk, bl, h, bm, bn, bo, ae, bp, F, bq, af, br, G int32
	var ag, bs, bt, bu, ah, bv, bw, bx, by, bz, ai, bA, bB, H, aj, bC int32
	var bD, bE, bF, bG, bH, bI, ak, bJ, bK, al, am, I, bL, an, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, ao, bU, bV, bW, ap, bX, bY, bZ, aq, ar int32
	var as, b0, b1, b2, b3, b4, b5, o, b6, b7, b8 int32
	at = m.G1
	if at == 2 {
		goto e
	}
	J = l0
	p = l1
	j = l2
	q = l3
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	r = 0
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	s = J
	k = p
j:
	aM = m.G1
	L = 0
	if base.B2i32(aM == L)|base.B2i32(r == L) != 0 {
		goto k
	}
	F = j
l:
	bq = m.G1
	if bq != 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(af+40))))
	G = af
	ag = base.B2i32(br == 255)
n:
	bs = m.G1
	if ag|bs == 0 {
		goto o
	}
p:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
r:
	bY = m.G1
	if bY == 0 {
		goto s
	}
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	J = ay
	p = az
	j = aA
	q = aB
	goto f
b:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = as
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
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
	r = aI
	goto h
i:
	K = p + 20
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	s = aL
	k = K
	goto j
k:
	c = 0
	aN = m.G1
	if aN == 2 {
		goto v
	}
	t = j
	u = q
	N = c
	O = c
	P = c
w:
	aX = m.G1
	if aX == 2 {
		goto x
	}
	v = c
y:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
	U = c
	d = N
	y = O
	z = c
	A = P
	V = c
A:
	a7 = m.G1
	if a7 == 0 {
		goto B
	}
	E = d
C:
	a9 = m.G1
	Y = 0
	if base.B2i32(a9 == Y)|base.B2i32(v == Y) != 0 {
		goto D
	}
E:
	bb = m.G1
	if bb == 0 {
		goto F
	}
	n = E
G:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(v == 1) != 0 {
		goto H
	}
	ab = n
I:
	bf = m.G1
	if bf == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		aq = k
		ar = j
		as = 0
		goto b
	}
	F = ae
	goto l
v:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 20
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = aS
	u = aT
	N = aU
	O = aW
	P = aV
	goto w
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	ae = 0
	goto c
x:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	v = a3
	goto y
z:
	a5 = m.G0
	Q = 16
	w = a5 - Q
	m.G0 = w
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	a6 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	R = *(*int32)(unsafe.Add(a, uint32(a6+Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = S & 2147418113
	U = base.B2i32(T == 858980353)
	d = R
	y = x
	z = T
	A = w
	V = S
	goto A
B:
	if U != 0 {
		f = d
		goto a
	}
	if z == 1145307137 {
		f = d
		goto a
	}
	if V&2 == 0 {
		goto K
	}
	l = d
	C = z
L:
	if C == 858980353 {
		f = l
		goto a
	}
	if C == 1145307137 {
		f = l
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l-4)))
	if D != 0 {
		n = D
		goto G
	}
	f = D
a:
	E = f
	goto C
K:
	W = d
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(W-4)))
	B = a8 & -4
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if X&2 == 0 {
		W = B
		goto M
	}
	l = B
	C = X & 2147418113
	goto L
D:
	Z = 0
	m.StepsLeft = b - 1
	Fn10886(m, 25235675, 2, Z)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ac = E
		ad = Z
		goto d
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	g = 0
	m.StepsLeft = b - 1
	bd = Fn11097(m, y, n, t, u, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		ac = n
		ad = aa
		goto d
	}
	ab = bd
	goto I
J:
	m.G0 = A + 16
	ae = ab
	goto c
m:
	G = k
	ag = F
	goto n
o:
	bt = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if bt == s {
		goto t
	}
	goto p
q:
	ah = 0
	bv = m.G1
	if bv == 2 {
		goto N
	}
	H = 10
	aj = ah
O:
	bC = m.G1
	if bC == 2 {
		goto P
	}
	ak = ah
Q:
	bJ = m.G1
	if bJ == 0 {
		goto R
	}
	I = aj
S:
	bL = m.G1
	an = 0
	if base.B2i32(bL == an)|base.B2i32(ak == an) != 0 {
		goto T
	}
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
W:
	ap = 1
	bX = m.G1
	if bX == ap {
		aq = G
		ar = F
		as = ap
		goto b
	}
	goto r
N:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	H = bA
	aj = bB
	goto O
X:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = H
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = I
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	goto W
P:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ak = bI
	goto Q
R:
	bK = m.G0
	al = bK - 16
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	I = am
	goto S
T:
	m.StepsLeft = b - 1
	Fn11200(m, I, H)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto X
	}
	goto U
V:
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
func Fn6634(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, s, t, u, v, w, o, x, y, c, k, z, A, B, C, D int32
	var E, F, d, G, p, H, I, h, J, q, K, L, i, N, O, P int32
	var j, Q, R, S, l, T, U, e, f, g, V, W, X, Y, Z, aa int32
	var r, ab, ac, ad int32
	n = 0
	s = m.G1
	if s == 2 {
		goto c
	}
	c = l0
	k = n
d:
	z = m.G1
	if z == 2 {
		goto e
	}
	d = n
f:
	G = m.G1
	p = 0
	if base.B2i32(G == p)|base.B2i32(d == p) != 0 {
		goto g
	}
h:
	I = m.G1
	if I != 0 {
		goto i
	}
	h = c + 4
j:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
l:
	L = m.G1
	if L != 0 {
		goto m
	}
	i = c + 16
n:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(d == 2) != 0 {
		goto o
	}
p:
	P = m.G1
	if P != 0 {
		goto q
	}
	j = c + 20
r:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(d == 3) != 0 {
		goto s
	}
t:
	S = m.G1
	if S != 0 {
		goto u
	}
	l = c + 36
v:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(d == 4) != 0 {
		goto w
	}
b:
	m.StepsLeft = b
	return
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = x
	k = y
	goto d
a:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
	m.StepsLeft = b
	return
e:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	d = F
	goto f
g:
	m.StepsLeft = b - 1
	Fn5723(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		e = c
		f = k
		g = 0
		goto a
	}
	goto h
i:
	h = k
	goto j
k:
	m.StepsLeft = b - 1
	Fn5723(m, h)
	a = m.M
	b = m.StepsLeft
	q = 1
	K = m.G1
	if K == q {
		e = c
		f = h
		g = q
		goto a
	}
	goto l
m:
	i = h
	goto n
o:
	m.StepsLeft = b - 1
	Fn5723(m, i)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		e = c
		f = i
		g = 2
		goto a
	}
	goto p
q:
	j = i
	goto r
s:
	m.StepsLeft = b - 1
	Fn5723(m, j)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		e = c
		f = j
		g = 3
		goto a
	}
	goto t
u:
	l = c
	goto v
w:
	m.StepsLeft = b - 1
	Fn5723(m, l)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		e = l
		f = j
		g = 4
		goto a
	}
	goto b
	goto b
}
func Fn6693(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, v, w, x, y, z, n, A, B, b, e, C, D, E, F, G int32
	var H, I, f, J, g, K, L, o, p, q, h, N, r, O, P, Q int32
	var s, R, t, i, S, d, T, U, V, j, k, W, X, Y, Z, aa int32
	var ab, u, ac, ad, ae int32
	l = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	b = l0
	e = l1
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	f = l
f:
	J = m.G1
	if J != 0 {
		goto g
	}
	g = base.B2i32(b == e)
h:
	K = m.G1
	L = m.G1
	if L != 0 {
		goto i
	}
	if g != 0 {
		i = b
		goto j
	}
	if b == 0 {
		d = b
		goto a
	}
	if b&3 != 0 {
		d = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&2048 != 0 {
		d = b
		goto a
	}
	p = base.B2i32(o&16415 != 16389)
k:
	if p != 0 {
		goto l
	}
	q = 1
m:
	h = 0
	N = m.G1
	if base.B2i32(N == h)|base.B2i32(f == h) != 0 {
		goto n
	}
	r = h
o:
	if r != 0 {
		goto p
	}
q:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	t = b
s:
	i = t
j:
	S = m.G1
	if S == 0 {
		goto t
	}
	d = i
a:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	V = m.G1
	if V == 0 {
		goto w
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
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = A
	e = B
	goto d
b:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 8
	m.StepsLeft = c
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
	p = g
	goto k
l:
	q = K
	goto m
n:
	r = q
	goto o
p:
	m.StepsLeft = c - 1
	Fn9582(m, b)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		j = b
		k = 0
		goto b
	}
	goto q
r:
	m.StepsLeft = c - 1
	Q = Fn6666(m, e, 3418, b)
	a = m.M
	c = m.StepsLeft
	s = 1
	R = m.G1
	if R == s {
		j = b
		k = s
		goto b
	}
	t = Q
	goto s
t:
	m.StepsLeft = c
	return i
u:
	m.StepsLeft = c - 1
	Fn5227(m, d)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == 1 {
		j = d
		k = 2
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, q, r, s, t, u, e, v, w, x, d, f, l, y, z, A int32
	var B, C, D, E, n, F, G, b, g, H, I, J, K, o, h, i int32
	var L, p, N, O, P, Q, R, S, T, U, j, V, W, X int32
	k = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	f = l1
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
	i = l
f:
	L = m.G1
	p = 0
	if base.B2i32(L == p)|base.B2i32(n == p) != 0 {
		goto g
	}
h:
	O = m.G1
	if O == 0 {
		goto i
	}
j:
	m.StepsLeft = c
	return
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
	d = v
	f = w
	l = x
	goto b
k:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = c
	return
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
	g = *(*int32)(unsafe.Add(a, uint32(d+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+86))))
	if H&128 == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(g+80)))
	K = *(*int32)(unsafe.Add(a, uint32(J+24)))
	o = K
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	h = b + 12
	i = b
	goto f
l:
	I = *(*int32)(unsafe.Add(a, uint32(g+88)))
	o = I & 8191
	goto m
g:
	m.StepsLeft = c - 1
	Fn7121(m, d, h)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto k
	}
	goto h
i:
	m.G0 = i + 32
	goto j
}
func Fn7126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, u, v, w, x, f, y, z, A, B, h, i, d, l, C int32
	var D, E, F, G, H, I, n, J, K, o, p, c, j, q, L, N int32
	var O, k, P, r, Q, R, s, S, T, U, V, W, X, Y, Z, g int32
	var aa, ab, ac int32
	e = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	h = l0
	i = l1
	d = l2
	l = e
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	n = e
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	c = l
	j = e
	q = e
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	k = i
i:
	P = m.G1
	r = 0
	if base.B2i32(P == r)|base.B2i32(n == r) != 0 {
		goto j
	}
k:
	R = m.G1
	if R == 0 {
		goto l
	}
a:
	T = m.G1
	if T == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 16
	x = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = y
	i = z
	d = A
	l = B
	goto c
o:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 16
	m.StepsLeft = b
	return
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
	o = K - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	c = o
	j = p
	q = base.B2i32(p == 0)
	goto g
h:
	if q != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[56]))
	if N == j {
		goto a
	}
	if l3 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	k = c + 12
	goto i
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if O&2 != 0 {
		goto a
	}
	goto q
j:
	m.StepsLeft = b - 1
	Fn5724(m, h, k)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto o
	}
	goto k
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == S {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto a
m:
	m.G0 = c + 16
	goto n
}
func Fn7157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, p, q, r, s, t, f, u, v, w, g, d, k, x, y, z int32
	var A, B, C, D, l, E, F, b, h, e, G, n, H, I, J, K int32
	var L, o, N, O, P, Q, R, S, i, T, U, V int32
	_ = H
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	g = l0
	d = l9
	k = j
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = j
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	h = g
	e = k
f:
	G = m.G1
	n = 0
	if base.B2i32(G == n)|base.B2i32(l == n) != 0 {
		goto g
	}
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
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = u
	d = v
	k = w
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
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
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
	l = D
	goto d
e:
	F = m.G0
	b = F - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	h = b + 8
	e = b
	goto f
g:
	m.StepsLeft = c - 1
	H = Fn5299(m, 3483, h, d)
	a = m.M
	c = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + 48
	if K != 0 {
		goto k
	}
	o = L
l:
	m.StepsLeft = c
	return o
k:
	o = 0
	goto l
}
func Fn7202(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, C, D, E, F, e, G, H, I, J, f, p, q, r, K int32
	var L, N, O, P, Q, R, j, S, T, k, U, c, g, l, V, s int32
	var W, X, n, Y, Z, aa, ab, ac, ad, ae, af, ag, t, ah, ai, o int32
	var h, aj, ak, al, am, an, ao, ap, u, aq, ar, v, as, w, at, au int32
	var av, aw, ax, ay, az, aA, x, aB, aC, aD, y, aE, aF, z, A, aG int32
	var aH, aI, aJ, aK, aL, i, aM, aN, aO int32
	d = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	f = l0
	p = d
	q = d
	r = d
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	j = d
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	c = p
	g = q
	l = r
g:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(j == s) != 0 {
		goto h
	}
	n = g
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
k:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	aF = m.G1
	if aF == 0 {
		goto n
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
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = G
	p = J
	q = I
	r = H
	goto c
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = A
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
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
	j = R
	goto e
f:
	T = m.G0
	k = T - 16
	m.G0 = k
	U = *(*int32)(unsafe.Add(a, _consts[57]))
	c = k
	g = U
	l = k + 12
	goto g
h:
	m.StepsLeft = b - 1
	W = Fn9448(m, g, f, l)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = 0
		goto a
	}
	n = W
	goto i
j:
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.G0 = c + 16
	m.StepsLeft = b
	return aa
l:
	ac = m.G1
	if ac == 2 {
		goto o
	}
	o = 25224658
	h = c
p:
	aj = m.G1
	if aj == 2 {
		goto q
	}
	u = 0
r:
	aq = m.G1
	if aq == 0 {
		goto s
	}
t:
	as = m.G1
	w = 0
	if base.B2i32(as == w)|base.B2i32(u == w) != 0 {
		goto u
	}
v:
	au = m.G1
	if au == 0 {
		goto w
	}
x:
	y = 1
	aE = m.G1
	if aE == y {
		z = n
		A = y
		goto a
	}
	goto m
o:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o = ah
	h = ai
	goto p
y:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 8
	goto x
q:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	u = ap
	goto r
s:
	ar = m.G0
	v = ar - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	goto t
u:
	m.StepsLeft = b - 1
	Fn5111(m, o, h)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto y
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, j, R, S, T, c, k, z, U, V, W int32
	var X, Y, Z, aa, e, ab, A, f, B, ac, ad, ae, C, l, d, af int32
	var D, ag, ah, g, ai, aj, E, ak, n, al, o, F, am, G, an, ao int32
	var ap, aq, ar, p, as, at, au, h, q, r, av, aw, ax, ay, az, aA int32
	var aB, s, aC, H, aD, aE, t, aF, I, aG, aH, J, K, aI, aJ, aK int32
	var aL, aM, aN, u, aO, aP, aQ, aR, aS, v, w, x, aT, aU, aV, aW int32
	var aX, aY, y, aZ, a0, a1 int32
	i = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	k = l2
	z = i
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	e = i
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	f = z
	B = i
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	l = c
	d = f
j:
	af = m.G1
	D = 0
	if base.B2i32(af == D)|base.B2i32(e == D) != 0 {
		goto k
	}
	g = l
l:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	n = g
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	o = n
	F = d
p:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 2) != 0 {
		goto q
	}
r:
	aS = m.G1
	if aS == 0 {
		goto s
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
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = R
	k = S
	z = T
	goto d
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = x
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(y))) = v
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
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
	e = aa
	goto f
g:
	A = 2
	f = A
	B = base.B2i32(uint32(A) <= uint32(c))
	goto h
i:
	if B != 0 {
		o = c
		F = f
		goto p
	}
	ad = base.B2i32(c == 0)
	if c == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = ae
u:
	l = ad
	d = C
	goto j
t:
	C = f
	goto u
k:
	m.StepsLeft = b - 1
	ag = Fn7164(m, k)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		v = l
		w = d
		x = 0
		goto a
	}
	g = ag
	goto l
m:
	m.StepsLeft = b - 1
	aj = Fn6819(m, g, d)
	a = m.M
	b = m.StepsLeft
	E = 1
	ak = m.G1
	if ak == E {
		v = g
		w = d
		x = E
		goto a
	}
	n = aj
	goto n
o:
	m.StepsLeft = b
	return n
q:
	G = 0
	an = m.G1
	if an == 2 {
		goto v
	}
	h = o
	q = G
	r = 1
w:
	av = m.G1
	if av == 2 {
		goto x
	}
	s = G
y:
	aC = m.G1
	H = 0
	if base.B2i32(aC == H)|base.B2i32(s == H) != 0 {
		goto z
	}
	t = h
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(s == 1) != 0 {
		goto B
	}
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
E:
	aR = m.G1
	if aR == 1 {
		v = o
		w = F
		x = 2
		goto a
	}
	goto r
v:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	au = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h = as
	q = at
	r = au
	goto w
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	goto E
x:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	s = aB
	goto y
z:
	m.StepsLeft = b - 1
	aD = Fn10865(m, h, q, r)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		J = h
		K = 0
		goto b
	}
	t = aD
	goto A
B:
	m.StepsLeft = b - 1
	Fn5257(m, t)
	a = m.M
	b = m.StepsLeft
	I = 1
	aG = m.G1
	if aG == I {
		J = t
		K = I
		goto b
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
func Fn7255(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, o, ae, af, ag, f, x, y, ah, ai, aj int32
	var ak, al, am, an, z, ao, ap, A, aq, p, d, ar, B, as, q, at int32
	var C, e, au, av, aw, ax, ay, g, az, aA, aB, aC, h, D, E, F int32
	var aD, aE, aF, aG, aH, aI, aJ, G, aK, aL, r, H, I, J, K, L int32
	var aM, i, aN, N, j, O, k, aO, P, aP, Q, R, S, T, U, aQ int32
	var s, t, aR, V, u, aS, aT, aU, aV, aW, aX, aY, aZ, l, a0, a1 int32
	var a2, a3, a4, W, a5, a6, c, a7, X, a8, a9, v, ba, Y, bb, bc int32
	var bd, be, bf, bg, bh, bi, w, bj, bk, bl int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	f = l0
	x = n
	y = n
h:
	ah = m.G1
	if ah == 2 {
		goto i
	}
	z = n
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	p = x
	d = y
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
	q = p
n:
	at = m.G1
	C = 0
	if base.B2i32(at == C)|base.B2i32(z == C) != 0 {
		goto o
	}
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
a:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = ae
	x = af
	y = ag
	goto h
s:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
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
	z = an
	goto j
k:
	ap = m.G0
	A = ap - 16
	m.G0 = A
	aq = *(*int32)(unsafe.Add(a, _consts[14]))
	p = base.B2i32(aq == 0)
	d = A
	goto l
m:
	if p != 0 {
		q = d + 12
		goto n
	}
	B = f + 56
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = as - 1
	goto a
o:
	e = 0
	au = m.G1
	if au == 2 {
		goto t
	}
	h = q
	D = e
	E = e
	F = e
u:
	aD = m.G1
	if aD == 2 {
		goto v
	}
	G = e
w:
	aK = m.G1
	if aK == 0 {
		goto x
	}
	N = e
	j = D
	O = E
	k = F
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	t = O
A:
	aR = m.G1
	V = 0
	if base.B2i32(aR == V)|base.B2i32(G == V) != 0 {
		goto B
	}
b:
	aT = m.G1
	if aT == 0 {
		goto C
	}
c:
	a3 = m.G1
	if a3 == 1 {
		goto s
	}
	goto p
t:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = az
	D = aC
	E = aA
	F = aB
	goto u
D:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = u
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	goto c
v:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	G = aJ
	goto w
x:
	aL = m.G0
	r = aL - 16
	m.G0 = r
	H = *(*int32)(unsafe.Add(a, _consts[39]))
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	if I != 0 {
		i = I
		goto d
	}
	m.StepsLeft = b - 1
	J = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = J
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if L == K {
		i = K
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L+12)))
	i = aM
d:
	aN = *(*int32)(unsafe.Add(a, uint32(H+44)))
	N = base.B2i32(i != aN)
	j = r
	O = i
	k = H
	goto y
z:
	if N == 0 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	if R != 0 {
		s = R
		goto e
	}
	m.StepsLeft = b - 1
	S = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if U == T {
		s = T
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(U+12)))
	s = aQ
e:
	t = s
	goto A
E:
	P = k + 48
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aP + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	goto b
B:
	u = 0
	m.StepsLeft = b - 1
	Fn11502(m, t, k, u, u, h)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto D
	}
	goto b
C:
	m.G0 = j + 16
	goto c
q:
	W = f + 56
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = a5 - 1
	a6 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a6 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	a7 = *(*int32)(unsafe.Add(a, uint32(c+184)))
	X = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if a7 != X {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+188)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if a8 != a9 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, X)
	a = m.M
	b = m.StepsLeft
f:
	v = c + 48
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = ba - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	*(*int32)(unsafe.Add(a, uint32(d+12))) = Y
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if bb == 0 {
		goto F
	}
G:
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
	goto G
r:
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
}
func Fn7271(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, h, U, V, W, X, i, r, s, t, Y int32
	var Z, aa, ab, ac, ad, ae, u, af, ag, v, w, x, y, ah, z, A int32
	var B, ai, aj, ak, k, C, l, d, e, D, E, n, al, F, G, am int32
	var an, ao, ap, aq, ar, as, H, at, au, av, aw, ax, ay, az, I, aA int32
	var aB, g, J, aC, c, aD, K, aE, aF, L, aG, o, p, q, aH, N int32
	var aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	i = l0
	r = f
	s = f
	t = f
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	u = f
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	x = 16
	y = w + x
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(i+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+44)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+v)))
	if ai == aj {
		goto j
	}
	k = z
k:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	l = ah
	d = C
	e = k
	D = base.B2i32(k == C)
l:
	if D != 0 {
		goto m
	}
	E = 1
n:
	n = 0
	al = m.G1
	if base.B2i32(al == n)|base.B2i32(u == n) != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = U
	r = X
	s = V
	t = W
	goto f
t:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	u = ae
	goto h
i:
	l = r
	d = s
	e = t
	D = f
	goto l
j:
	ak = *(*int32)(unsafe.Add(a, uint32(B+48)))
	k = ak
	goto k
m:
	E = af
	goto n
o:
	F = E
	goto p
q:
	G = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	H = G
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	I = G
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	q = H
z:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(I == N) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
a:
	aU = m.G1
	if aU == 1 {
		goto t
	}
	goto r
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = as
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + O
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = az
	goto x
y:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		q = g
		goto z
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	J = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC != 0 {
		p = J
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if aD != K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+188)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aE != aF {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, K)
	a = m.M
	b = m.StepsLeft
d:
	L = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(p) {
		J = p
		goto E
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn5113(m, 25173319, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return l
}
func Fn7276(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ai, aj, ak, al, am, N, an, ao, d, x, ap, aq, ar, as, at int32
	var au, av, e, aw, ax, y, j, z, ay, az, A, aA, aB, f, aC, O int32
	var B, P, Q, g, aD, R, S, aE, aF, k, aG, c, h, T, aH, U int32
	var aI, V, C, aJ, aK, aL, aM, aN, D, aO, aP, aQ, i, l, W, aR int32
	var aS, aT, aU, aV, aW, aX, n, aY, aZ, E, o, a0, X, a1, a2, p int32
	var a3, a4, q, a5, a6, Y, a7, F, a8, Z, a9, ba, G, H, I, J int32
	var bb, bc, bd, be, bf, bg, K, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, r, bu, bv, bw, bx, by, bz, bA, bB, aa, ab, bC int32
	var bD, ac, bE, bF, bG, bH, bI, bJ, ad, bK, bL, bM, bN, bO, ae, af int32
	var bP, s, bQ, bR, bS, t, bT, bU, bV, ag, bW, u, v, w, bX, bY int32
	var bZ, b0, b1, b2, ah, b3, b4, b5 int32
	var b6, b7 int64
	L = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	d = l0
	x = L
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	e = L
i:
	aw = m.G1
	if aw != 0 {
		goto j
	}
	ax = m.G0
	y = ax - 16
	m.G0 = y
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(z+44)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if az&128 == 0 {
		goto k
	}
	A = 2
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(j+4)))
	f = z + 72
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aA+aB<<(uint(A)%32)) <= uint32(f-16) {
		c = A
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(aC)))
	if O&128 != 0 {
		goto m
	}
	B = f - 16
n:
	if B == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(B+8)))
	m.StepsLeft = b - 1
	Q = Fn7171(m, P)
	a = m.M
	b = m.StepsLeft
	if Q&-3 != 0 {
		c = Q
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn7170(m, P)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, _consts[58]))
	if g == aD {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if R < 10 {
		goto d
	}
	S = g + 16
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aE&32 != 0 {
		goto q
	}
	k = S
r:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k+R-1))))
	if aG != 41 {
		goto d
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(k)))
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if b6^8386019631004280104|(b7^32) == 0 {
		c = 2
		goto a
	}
d:
	c = g
a:
	m.G0 = y + 16
	h = c
	T = base.B2i32(c != 2)
s:
	aH = m.G1
	U = 0
	if T&base.B2i32(aH == U) == U {
		goto t
	}
u:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	s = h
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	t = d
y:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	ag = t
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)+4))
	d = an
	x = ao
	goto g
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = w
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = v
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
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
	e = av
	goto i
j:
	h = x
	T = x
	goto s
k:
	B = z + 28
	goto n
m:
	if O&2048 != 0 {
		f = f + 28
		goto l
	}
	c = A
	goto a
o:
	c = 2
	goto a
p:
	c = 2
	goto a
q:
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	k = aF
	goto r
t:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(e == V) != 0 {
		goto C
	}
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
	goto u
C:
	C = 0
	aJ = m.G1
	if aJ == 2 {
		goto F
	}
	i = 25246764
	l = C
	W = C
G:
	aR = m.G1
	if aR == 2 {
		goto H
	}
	n = C
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	o = W
K:
	a0 = m.G1
	X = 0
	if base.B2i32(a0 == X)|base.B2i32(n == X) != 0 {
		goto L
	}
	p = l
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	q = o
O:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(n == 1) != 0 {
		goto P
	}
	F = i
Q:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(n == 2) != 0 {
		goto R
	}
S:
	ba = m.G1
	if ba == 0 {
		goto T
	}
U:
	bk = m.G1
	if bk == 1 {
		u = d
		v = h
		w = 0
		goto b
	}
	goto D
F:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = aO
	l = aQ
	W = aP
	goto G
c:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = J
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(K))) = G
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
	goto U
H:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	n = aX
	goto I
J:
	aZ = m.G0
	E = aZ - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	o = E
	goto K
L:
	m.StepsLeft = b - 1
	a1 = Fn4663(m)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		G = i
		H = l
		I = o
		J = 0
		goto c
	}
	p = a1
	goto M
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = a4
	goto O
P:
	m.StepsLeft = b - 1
	a6 = Fn9421(m, p, i, q)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a7 = m.G1
	if a7 == Y {
		G = i
		H = p
		I = q
		J = Y
		goto c
	}
	F = a6
	goto Q
R:
	Z = 2
	m.StepsLeft = b - 1
	Fn5206(m, Z, F)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		G = F
		H = p
		I = q
		J = Z
		goto c
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bn = m.G1
	if bn == 2 {
		goto V
	}
	r = h
W:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto X
	}
	aa = 0
Y:
	if base.B2i32(bu == 0)|base.B2i32(aa == 0) != 0 {
		goto Z
	}
	ac = r
aa:
	bE = m.G1
	if bE == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = 1
	bP = m.G1
	if bP == af {
		u = d
		v = h
		w = af
		goto b
	}
	s = ae
	goto w
V:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	r = bt
	goto W
ac:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + ad
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + ad
	ae = 0
	goto e
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aa = bB
	goto Y
Z:
	ab = 1
	m.StepsLeft = b - 1
	bC = Fn5479(m, r, ab)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == ab {
		goto ac
	}
	ac = bC
	goto aa
ab:
	ae = ac
	goto e
x:
	m.StepsLeft = b - 1
	bR = Fn5470(m, d, s)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		u = d
		v = s
		w = 2
		goto b
	}
	t = bR
	goto y
z:
	m.StepsLeft = b - 1
	bU = Fn7274(m, t, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		u = t
		v = s
		w = 3
		goto b
	}
	ag = bU
	goto A
B:
	m.StepsLeft = b
	return ag
}
func Fn7288(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ae, af, ag, ah, ai, j, aj, ak, al, am, c, G, H, I, an int32
	var ao, ap, aq, ar, as, at, t, au, av, e, aw, k, ax, l, ay, J int32
	var n, az, u, f, K, L, N, O, v, P, Q, R, w, S, T, aA int32
	var g, U, x, y, z, aB, V, W, aC, aD, aE, aF, aG, o, aH, aI int32
	var aJ, aK, d, p, h, A, aL, aM, aN, aO, aP, aQ, aR, X, aS, aT int32
	var B, aU, Y, C, aV, Z, aW, aX, D, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, q, a6, a7, a8, aa, a9, r, ba, E, bb, bc, ab, bd, ac, ad int32
	var be, bf, bg, bh, bi, bj, s, bk, bl, bm int32
	var F int64
	i = 0
	ae = m.G1
	if ae == 2 {
		goto f
	}
	c = l0
	G = i
	H = i
	I = i
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	t = i
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	x = G
	y = H
	z = I
k:
	aB = m.G1
	V = 0
	if base.B2i32(aB == V)|base.B2i32(t == V) != 0 {
		goto l
	}
	r = c
m:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(t == 1) != 0 {
		goto n
	}
	ab = r
o:
	bd = m.G1
	if bd == 0 {
		goto p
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
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aj
	G = am
	H = ak
	I = al
	goto g
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = z
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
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
	t = at
	goto i
j:
	av = m.G0
	e = av - 32
	m.G0 = e
	F = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	if c&3 == 0 {
		f = c
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aw == 0 {
		goto q
	}
	k = c + 1
	if k&3 == 0 {
		f = k
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ax == 0 {
		g = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		f = l
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ay == 0 {
		g = l
		goto b
	}
	J = 3
	n = c + J
	if n&J == 0 {
		f = n
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if az == 0 {
		g = n
		goto b
	}
	u = c + 4
	if u&3 != 0 {
		g = u
		goto b
	}
	f = u
a:
	K = f - 5
	L = f - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	O = K + N
	v = L + N
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = v
		goto r
	}
	R = O
	w = v
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	T = R + S
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aA != 0 {
		R = T
		w = w + S
		goto s
	}
	g = T
b:
	U = g - c
t:
	x = e
	y = e + 8
	z = U
	goto k
q:
	U = 0
	goto t
l:
	W = 0
	aC = m.G1
	if aC == 2 {
		goto u
	}
	d = y
	p = c
	h = z
	A = W
v:
	aL = m.G1
	if aL == 2 {
		goto w
	}
	X = W
x:
	aS = m.G1
	if aS == 0 {
		goto y
	}
	B = A
z:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	C = p
B:
	aV = m.G1
	Z = 0
	if base.B2i32(aV == Z)|base.B2i32(X == Z) != 0 {
		goto C
	}
D:
	aX = m.G1
	if aX == 0 {
		goto E
	}
	D = C
d:
	aY = m.G1
	if aY == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = m.G1
	if a9 == 1 {
		ac = c
		ad = 0
		goto c
	}
	r = aa
	goto m
u:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = aH
	p = aI
	h = aJ
	A = aK
	goto v
G:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	aa = 0
	goto e
w:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	X = aR
	goto x
y:
	m.StepsLeft = b - 1
	aT = Fn4604(m, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(d))) = -1073733627
	B = aT
	goto z
A:
	if p != 0 {
		D = p
		goto d
	}
	Y = 25404829
	if h == 0 {
		D = Y
		goto d
	}
	C = Y
	goto B
C:
	m.StepsLeft = b - 1
	Fn5119(m, 25299541, 755, 25209676, 25343012)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto G
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = B<<22 | -1073733627
	aZ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = h
	*(*int32)(unsafe.Add(a, uint32(d+16))) = D
	*(*int32)(unsafe.Add(a, uint32(d+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aZ
	aa = d
	goto e
n:
	E = 1
	m.StepsLeft = b - 1
	bb = Fn7274(m, r, E)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == E {
		ac = r
		ad = E
		goto c
	}
	ab = bb
	goto o
p:
	m.G0 = x + 32
	m.StepsLeft = b
	return ab
}
func Fn7296(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ah, ai, aj, ak, al, K, am, an, L, v, ao, ap, aq, ar, as int32
	var at, au, d, av, aw, w, i, x, ax, ay, y, az, aA, e, aB, N int32
	var z, O, P, f, aC, Q, R, aD, aE, j, aF, c, g, S, aG, T int32
	var aH, U, A, aI, aJ, aK, aL, aM, B, aN, aO, aP, h, k, V, aQ int32
	var aR, aS, aT, aU, aV, aW, l, aX, aY, C, n, aZ, W, a0, a1, o int32
	var a2, a3, p, a4, a5, X, a6, D, a7, Y, a8, a9, E, F, G, H int32
	var ba, bb, bc, bd, be, bf, I, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, q, bt, bu, bv, bw, bx, by, bz, bA, Z, aa, bB int32
	var bC, ab, bD, bE, bF, bG, bH, bI, ac, bJ, bK, bL, bM, bN, ad, ae int32
	var bO, r, bP, bQ, bR, s, bS, bT, bU, af, bV, t, u, bW, bX, bY int32
	var bZ, b0, b1, ag, b2, b3, b4 int32
	var b5, b6 int64
	J = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	L = l0
	v = l1
g:
	ao = m.G1
	if ao == 2 {
		goto h
	}
	d = J
i:
	av = m.G1
	if av != 0 {
		goto j
	}
	aw = m.G0
	w = aw - 16
	m.G0 = w
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	x = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(x+44)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay&128 == 0 {
		goto k
	}
	y = 2
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e = x + 72
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(az+aA<<(uint(y)%32)) <= uint32(e-16) {
		c = y
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(aB)))
	if N&128 != 0 {
		goto m
	}
	z = e - 16
n:
	if z == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	P = Fn7171(m, O)
	a = m.M
	b = m.StepsLeft
	if P&-3 != 0 {
		c = P
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn7170(m, O)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, _consts[58]))
	if f == aC {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if Q < 10 {
		goto d
	}
	R = f + 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aD&32 != 0 {
		goto q
	}
	j = R
r:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j+Q-1))))
	if aF != 41 {
		goto d
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(j)))
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if b5^8386019631004280104|(b6^32) == 0 {
		c = 2
		goto a
	}
d:
	c = f
a:
	m.G0 = w + 16
	g = c
	S = base.B2i32(c != 2)
s:
	aG = m.G1
	T = 0
	if S&base.B2i32(aG == T) == T {
		goto t
	}
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	r = g
w:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	s = r
y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
	af = s
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	an = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = am
	v = an
	goto g
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = u
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = t
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = v
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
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
	d = au
	goto i
j:
	g = L
	S = J
	goto s
k:
	z = x + 28
	goto n
m:
	if N&2048 != 0 {
		e = e + 28
		goto l
	}
	c = y
	goto a
o:
	c = 2
	goto a
p:
	c = 2
	goto a
q:
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	j = aE
	goto r
t:
	aH = m.G1
	U = 0
	if base.B2i32(aH == U)|base.B2i32(d == U) != 0 {
		goto C
	}
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	goto u
C:
	A = 0
	aI = m.G1
	if aI == 2 {
		goto F
	}
	h = 25246764
	k = A
	V = A
G:
	aQ = m.G1
	if aQ == 2 {
		goto H
	}
	l = A
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
	n = V
K:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(l == W) != 0 {
		goto L
	}
	o = k
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	p = n
O:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(l == 1) != 0 {
		goto P
	}
	D = h
Q:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(l == 2) != 0 {
		goto R
	}
S:
	a9 = m.G1
	if a9 == 0 {
		goto T
	}
U:
	bj = m.G1
	if bj == 1 {
		t = g
		u = 0
		goto b
	}
	goto D
F:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = aN
	k = aP
	V = aO
	goto G
c:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = H
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	goto U
H:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	l = aW
	goto I
J:
	aY = m.G0
	C = aY - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	n = C
	goto K
L:
	m.StepsLeft = b - 1
	a0 = Fn4663(m)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		E = h
		F = k
		G = n
		H = 0
		goto c
	}
	o = a0
	goto M
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = a3
	goto O
P:
	m.StepsLeft = b - 1
	a5 = Fn9421(m, o, h, p)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		E = h
		F = o
		G = p
		H = X
		goto c
	}
	D = a5
	goto Q
R:
	Y = 2
	m.StepsLeft = b - 1
	Fn5206(m, Y, D)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		E = D
		F = o
		G = p
		H = Y
		goto c
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bm = m.G1
	if bm == 2 {
		goto V
	}
	q = g
W:
	bt = m.G1
	bu = m.G1
	if bu == 2 {
		goto X
	}
	Z = 0
Y:
	if base.B2i32(bt == 0)|base.B2i32(Z == 0) != 0 {
		goto Z
	}
	ab = q
aa:
	bD = m.G1
	if bD == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = 1
	bO = m.G1
	if bO == ae {
		t = g
		u = ae
		goto b
	}
	r = ad
	goto w
V:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	q = bs
	goto W
ac:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + ac
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = q
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + ac
	ad = 0
	goto e
X:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Z = bA
	goto Y
Z:
	aa = 1
	m.StepsLeft = b - 1
	bB = Fn5479(m, q, aa)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == aa {
		goto ac
	}
	ab = bB
	goto aa
ab:
	ad = ab
	goto e
x:
	m.StepsLeft = b - 1
	bQ = Fn5470(m, v, r)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		t = r
		u = 2
		goto b
	}
	s = bQ
	goto y
z:
	m.StepsLeft = b - 1
	bT = Fn7274(m, s, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		t = s
		u = 3
		goto b
	}
	af = bT
	goto A
B:
	m.StepsLeft = b
	return af
}
func Fn7412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, U, V, W, f, X, Y, Z, p, q, d, aa, ab, ac, ad int32
	var ae, af, ag, g, ah, D, ai, aj, e, ak, al, am, E, an, F, r int32
	var ao, ap, h, aq, ar, as, at, au, i, av, aw, ax, G, H, I, ay int32
	var az, aA, aB, aC, aD, aE, s, aF, aG, t, J, aH, j, k, u, aI int32
	var K, aJ, aK, c, aL, v, aM, aN, aO, L, aP, aQ, N, O, P, aR int32
	var aS, aT, aU, aV, aW, l, aX, aY, aZ, Q, a0, R, a1, w, x, y int32
	var a2, a3, a4, a5, a6, a7, n, a8, a9, ba int32
	var bb, z, bc, o, bd, A, be, B, C float64
	S = m.G1
	if S == 2 {
		goto e
	}
	p = l0
	q = l1
	d = l2
	z = float64(0)
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	g = 0
h:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(g == D) != 0 {
		goto i
	}
	o = z
j:
	aj = m.G1
	if aj != 0 {
		goto k
	}
	e = base.B2i32(d&1 == 0)
l:
	ak = m.G1
	if e|ak != 0 {
		goto m
	}
	r = d >> 1
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	A = o
p:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(g == 2) != 0 {
		goto q
	}
	R = e
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bb = *(*float64)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = X
	q = Z
	d = Y
	z = bb
	goto f
b:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = y
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(n)+12)) = C
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	m.StepsLeft = b
	return 0
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	g = ag
	goto h
i:
	m.StepsLeft = b - 1
	bc = Fn7708(m, q)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		w = p
		x = d
		C = z
		y = 0
		goto b
	}
	o = bc
	goto j
k:
	e = p
	goto l
m:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	F = d
u:
	r = F
	goto n
t:
	m.StepsLeft = b - 1
	am = Fn7468(m, d)
	a = m.M
	b = m.StepsLeft
	E = 1
	an = m.G1
	if an == E {
		w = e
		x = d
		C = o
		y = E
		goto b
	}
	F = am
	goto u
o:
	m.StepsLeft = b - 1
	bd = Fn12669(m, o, r)
	a = m.M
	b = m.StepsLeft
	A = bd
	goto p
q:
	h = 0
	aq = m.G1
	if aq == 2 {
		goto v
	}
	B = A
	G = h
	H = h
	I = h
w:
	ay = m.G1
	if ay == 2 {
		goto x
	}
	s = h
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	j = G
	k = H
	u = I
A:
	aI = m.G1
	K = 0
	if base.B2i32(aI == K)|base.B2i32(s == K) != 0 {
		goto B
	}
	c = j
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	v = k
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(s == 1) != 0 {
		goto H
	}
a:
	aQ = m.G1
	if aQ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		w = e
		x = r
		C = A
		y = 2
		goto b
	}
	R = Q
	goto r
v:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	be = *(*float64)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	B = be
	G = ax
	H = av
	I = aw
	goto w
d:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = P
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*float64)(unsafe.Add(a, uint32(l))) = B
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 20
	Q = 0
	goto c
x:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	s = aE
	goto y
z:
	aG = m.G0
	t = aG - 16
	m.G0 = t
	m.StepsLeft = b - 1
	J = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = J
	aH = *(*int32)(unsafe.Add(a, _consts[59]))
	j = J
	k = aH
	u = t
	goto A
B:
	m.StepsLeft = b - 1
	aJ = Fn5648(m, j, k, 4, 20)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		N = j
		O = k
		P = 0
		goto d
	}
	c = aJ
	goto C
D:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = B
	v = base.B2i32(c == 0)
	goto E
F:
	if v != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aN&8 != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn10625(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	aP = m.G1
	if aP == L {
		N = c
		O = v
		P = L
		goto d
	}
	goto a
I:
	m.G0 = u + 16
	Q = c
	goto c
s:
	m.StepsLeft = b
	return R
}
func Fn7446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, w, x, y, z, A, e, B, C, D, E, i, j, k, q, F int32
	var G, H, I, J, K, L, l, N, O, d, f, g, c, P, r, s int32
	var Q, R, S, T, n, U, o, V, W, t, X, u, v, Y, Z, aa int32
	var ab, ac, ad, h, ae, af, ag int32
	p = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	i = l0
	j = l1
	k = l2
	q = p
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	l = p
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	f = i
	g = j
	c = q
g:
	P = m.G1
	r = 0
	if base.B2i32(P == r)|base.B2i32(l == r) != 0 {
		goto h
	}
i:
	R = m.G1
	if R == 0 {
		goto j
	}
	n = f
k:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	t = g
m:
	X = m.G1
	if X == 0 {
		goto n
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
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = B
	j = C
	k = D
	q = E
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
	h = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 16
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
	l = L
	goto e
f:
	O = m.G0
	d = O - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	f = d + 12
	g = d + 8
	c = d
	goto g
h:
	s = 1
	m.StepsLeft = b - 1
	Fn7447(m, f, g, s)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == s {
		u = f
		v = 0
		goto a
	}
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = T
	goto k
l:
	o = 1
	m.StepsLeft = b - 1
	V = Fn10899(m, n, k, o, c)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == o {
		u = n
		v = o
		goto a
	}
	t = V
	goto m
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
}
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, R, S, T, U, V, j, W, X, Y, Z, k, l, y, z, aa int32
	var ab, ac, ad, ae, af, ag, u, ah, ai, A, aj, ak, e, B, n, f int32
	var al, C, am, D, g, an, ao, ap, aq, ar, h, as, at, au, av, aw int32
	var o, d, p, E, F, ax, ay, az, aA, aB, aC, aD, v, aE, aF, G int32
	var aG, H, aH, q, c, I, J, aI, r, aJ, K, aK, aL, w, aM, aN int32
	var L, aO, aP, N, O, aQ, aR, aS, aT, aU, aV, i, aW, aX, aY, aZ int32
	var a0, a1, a2, x, a3, a4, P, a5, Q, a6, a7, a8, a9, ba, bb, s int32
	var bc, bd, be int32
	t = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	k = l0
	l = l1
	y = t
	z = t
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	u = t
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	e = l
	B = l2
	n = y
	f = z
h:
	al = m.G1
	if B != 0 {
		goto i
	}
	C = 1
j:
	if C != 0 {
		goto k
	}
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
n:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(u == 1) != 0 {
		goto o
	}
	P = e
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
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
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = W
	l = X
	y = Z
	z = Y
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = Q
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = n
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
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
	u = ag
	goto f
g:
	ai = m.G0
	A = ai - 16
	m.G0 = A
	aj = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	e = ak
	B = base.B2i32(l2 == 0)
	n = aj
	f = A
	goto h
i:
	C = al
	goto j
k:
	am = m.G1
	D = 0
	if base.B2i32(am == D)|base.B2i32(u == D) != 0 {
		goto r
	}
s:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
	goto l
r:
	g = 0
	an = m.G1
	if an == 2 {
		goto u
	}
	o = n
	d = e
	p = k
	E = g
	F = g
v:
	ax = m.G1
	if ax == 2 {
		goto w
	}
	v = g
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	q = E
	c = F
	I = g
	J = g
z:
	aI = m.G1
	if aI == 0 {
		goto A
	}
	r = o
B:
	aJ = m.G1
	K = 0
	if base.B2i32(aJ == K)|base.B2i32(v == K) != 0 {
		goto C
	}
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	w = r
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
H:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(v == 1) != 0 {
		goto I
	}
J:
	aP = m.G1
	if aP == 0 {
		goto K
	}
L:
	aZ = m.G1
	if aZ == 1 {
		Q = 0
		goto a
	}
	goto s
u:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	o = as
	d = at
	p = au
	E = aw
	F = av
	goto v
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = O
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
	goto L
w:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	v = aD
	goto x
y:
	aF = m.G0
	G = aF - 32
	m.G0 = G
	m.StepsLeft = b - 1
	aG = Fn10021(m, d)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	m.StepsLeft = b - 1
	aH = Fn7627(m, d)
	a = m.M
	b = m.StepsLeft
	q = aH
	c = G
	I = H
	J = base.B2i32(4294967269 < uint32(H&-33-91))
	goto z
A:
	if base.B2i32(J == 0)&base.B2i32(uint32(I-58) < 4294967286) != 0 {
		w = o
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	r = c + 16
	goto B
C:
	m.StepsLeft = b - 1
	Fn5139(m, d, 25367129, r)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		N = r
		O = 0
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto H
I:
	m.StepsLeft = b - 1
	Fn5139(m, d, 25388643, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	aO = m.G1
	if aO == L {
		N = w
		O = L
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto n
o:
	x = 1
	m.StepsLeft = b - 1
	a3 = Fn10899(m, n, e, x, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == x {
		Q = x
		goto a
	}
	P = a3
	goto p
q:
	m.G0 = f + 16
	m.StepsLeft = b
	return P
}
func Fn7671(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, I, J, K, L, N, u, O, P, c, v, Q, R, S, T, U int32
	var V, W, d, X, Y, e, Z, w, f, g, aa, x, ab, ac, i, ad int32
	var y, j, ae, af, h, ag, z, ah, ai, k, A, aj, B, ak, al, am int32
	var an, ao, C, ap, aq, l, D, ar, as, at, au, av, aw, ax, E, ay int32
	var az, n, aA, o, p, aB, F, aC, aD, aE, aF, aG, aH, aI, aJ, G int32
	var aK, aL, aM, aN, aO, q, r, s, aP, aQ, aR, aS, aT, aU, H, aV int32
	var aW, aX int32
	t = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	c = l0
	v = t
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	d = t
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	e = v
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	g = e
i:
	aa = m.G1
	x = 0
	if base.B2i32(aa == x)|base.B2i32(d == x) != 0 {
		goto j
	}
	i = c
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	y = i
	j = g
m:
	ae = m.G1
	if ae == 0 {
		goto n
	}
	h = y
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
	k = h
	A = j
s:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
u:
	aO = m.G1
	if aO == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 8
	N = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = O
	v = P
	goto c
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = s
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = r
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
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
	d = W
	goto e
f:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(Y&8223 == 8194)
	goto g
h:
	if e != 0 {
		y = c
		j = e
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if w != -1 {
		goto w
	}
	f = 0
x:
	if f == 0 {
		k = c
		A = f
		goto s
	}
	g = f
	goto i
w:
	f = w
	goto x
j:
	m.StepsLeft = b - 1
	ab = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = c
		r = g
		s = 0
		goto a
	}
	i = ab
	goto k
l:
	m.StepsLeft = b
	return i
n:
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	h = af
	goto o
p:
	m.StepsLeft = b - 1
	Fn5083(m, h, 25192882, 0)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		q = h
		r = j
		s = z
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	B = 0
	ak = m.G1
	if ak == 2 {
		goto y
	}
	l = k
	D = B
z:
	ar = m.G1
	if ar == 2 {
		goto A
	}
	E = B
B:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	o = l
	p = D
D:
	aB = m.G1
	F = 0
	if base.B2i32(aB == F)|base.B2i32(E == F) != 0 {
		goto E
	}
F:
	aD = m.G1
	if aD == 0 {
		goto G
	}
H:
	aN = m.G1
	if aN == 1 {
		q = k
		r = A
		s = 2
		goto a
	}
	goto u
y:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 8
	ao = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = ap
	D = aq
	goto z
I:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	goto H
A:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	E = ax
	goto B
C:
	az = m.G0
	n = az - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	o = aA
	p = n
	goto D
E:
	m.StepsLeft = b - 1
	Fn5083(m, o, 25386502, p)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto I
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, z, A, B, C, h, D, E, F, d, c, o, G, H, I int32
	var J, K, L, N, i, O, e, p, P, q, r, j, Q, s, R, S int32
	var t, k, T, f, U, V, l, W, u, X, Y, v, w, x, Z, aa int32
	var ab, ac, ad, ae, n, af, ag, ah int32
	g = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	d = l0
	c = l1
	o = g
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
	e = o
	p = g
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	j = e
j:
	Q = m.G1
	s = 0
	if base.B2i32(Q == s)|base.B2i32(i == s) != 0 {
		goto k
	}
	t = j
l:
	k = t
m:
	T = m.G1
	if T == 0 {
		goto n
	}
	f = k
a:
	U = m.G1
	if U == 0 {
		goto o
	}
	l = d
p:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
r:
	Y = m.G1
	if Y == 0 {
		goto s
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
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = D
	c = E
	o = F
	goto d
b:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 12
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
	i = N
	goto f
g:
	e = 0
	p = base.B2i32(d == c)
	goto h
i:
	if p != 0 {
		k = e
		goto m
	}
	if c == 0 {
		f = e
		goto a
	}
	if c&3 != 0 {
		f = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = base.B2i32(q&30 != 2)
	if q&30 != 2 {
		f = r
		goto a
	}
	j = r
	goto j
k:
	m.StepsLeft = b - 1
	R = Fn7670(m, c, d)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		v = d
		w = j
		x = 0
		goto b
	}
	t = R
	goto l
n:
	m.StepsLeft = b
	return k
o:
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	l = V
	goto p
q:
	m.StepsLeft = b - 1
	Fn5083(m, l, 25269334, 0)
	a = m.M
	b = m.StepsLeft
	u = 1
	X = m.G1
	if X == u {
		v = l
		w = f
		x = u
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, g, A, B, C, k, l, h, D, E, F, G int32
	var H, I, J, i, K, L, n, c, d, N, O, e, P, o, Q, R int32
	var p, S, q, f, T, U, r, V, s, W, t, u, X, Y, Z, aa int32
	var ab, ac, j, ad, ae, af int32
	v = m.G1
	if v == 2 {
		goto b
	}
	k = l0
	l = l1
	h = l2
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	i = 0
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	c = k
	d = l
g:
	N = m.G1
	if N == 0 {
		goto h
	}
	e = d
i:
	P = m.G1
	o = 0
	if base.B2i32(P == o)|base.B2i32(i == o) != 0 {
		goto j
	}
k:
	R = m.G1
	if R == 0 {
		goto l
	}
	p = e
m:
	S = m.G1
	if S != 0 {
		goto n
	}
	q = 0
o:
	f = q
p:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	s = f
r:
	W = m.G1
	if W == 0 {
		goto s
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
	k = A
	l = B
	h = C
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
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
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
	L = m.G0
	n = L - 16
	m.G0 = n
	c = n
	d = 1
	goto g
h:
	switch l3 {
	case 0:
		p = d
		goto m
	default:
	case 6:
		f = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25228745
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	O = *(*int32)(unsafe.Add(a, _consts[34]))
	e = O
	goto i
j:
	m.StepsLeft = b - 1
	Fn5083(m, e, 27762944, c)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		t = e
		u = 0
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	q = p
	goto o
q:
	m.StepsLeft = b - 1
	U = Fn7702(m, h, f)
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
	goto r
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
}
func Fn8000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, v, w, x, y, z, b, A, B, C, D, E, F, G, f, g int32
	var p, q, r, c, s, H, I, J, K, L, N, O, t, P, Q, R int32
	var S, T, h, i, j, k, l, n, U, u, V, W, X, Y, Z, aa int32
	var ab, ac, ad, d, ae, af, ag int32
	_ = V
	o = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	f = l0
	g = l1
	p = l2
	q = l3
	r = l4
	c = l5
	s = o
b:
	H = m.G1
	if H == 2 {
		goto c
	}
	t = o
d:
	P = m.G1
	if P == 0 {
		goto e
	}
	h = g
	i = p
	j = q
	k = r
	l = c
	n = s
f:
	U = m.G1
	u = 0
	if base.B2i32(U == u)|base.B2i32(t == u) != 0 {
		goto g
	}
h:
	X = m.G1
	if X == 0 {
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
	b = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = A
	g = B
	p = C
	q = D
	r = E
	c = F
	s = G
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
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 28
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
	t = O
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = *(*int32)(unsafe.Add(a, uint32(c+12)))
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	h = g - f
	i = Q
	j = R
	k = c + 8
	l = T
	n = S
	goto f
g:
	m.StepsLeft = e - 1
	V = Fn8028(m, i, f, h, j, k, n, l)
	a = m.M
	e = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = e
	return 0
}
func Fn8029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, ab, ac, A, l, ad, e, c, B, ae, n, C, af, D, E int32
	var ag, o, F, ah, G, p, ai, H, I, aj, ak, q, r, J, al, K int32
	var s, L, N, O, t, u, f, P, Q, R, g, v, am, an, ao, w int32
	var S, ap, x, T, aq, U, h, i, j, V, ar, W, y, as, X, Y int32
	var at, z, Z, au, aa int32
	k = *(*int32)(unsafe.Add(b, uint32(l0+128)))
	d = *(*int32)(unsafe.Add(b, uint32(k+4)))
	if 2 <= uint32(d) {
		goto h
	}
	K = k
	s = d
i:
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	if s == 0 {
		Q = L
		goto j
	}
	N = s
	O = L
k:
	t = N
	u = O
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(t+12)))
	if uint32(f) < 2 {
		goto m
	}
	P = *(*int32)(unsafe.Add(b, uint32(u+12)))
	if f != 0 {
		t = f
		u = P
		goto l
	}
	Q = P
j:
	i = 0
	j = Q
n:
	if uint32(j) < 2 {
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(j+4)))
	if V <= 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(b, uint32(j)))
	W = V
	y = ar
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = *(*int32)(unsafe.Add(b, uint32(y)))
	if l1 == as {
		goto p
	}
	X = W - 1
	if X != 0 {
		W = X
		y = y + 4
		goto o
	}
c:
	if uint32(i) < 2 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(b, uint32(i+4)))
	if Y <= 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(b, uint32(i)))
	z = at
	Z = Y
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(z)))
	if l1 == au {
		goto r
	}
	aa = Z - 1
	if aa != 0 {
		z = z + 4
		Z = aa
		goto q
	}
d:
	m.StepsLeft = a
	return 0
m:
	if f != 1 {
		i = t
		j = u
		goto n
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0+236)))
	g = 0
	if R == g {
		h = g
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(R+4)))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(v+86))))
	if am&32 != 0 {
		goto s
	}
	w = v
t:
	S = *(*int32)(unsafe.Add(b, uint32(w+8)))
	if S == 0 {
		h = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(w+24)))
	x = ap
	T = S
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = *(*int32)(unsafe.Add(b, uint32(x)))
	if l1 != aq {
		goto v
	}
	h = 1
a:
	m.StepsLeft = a
	return base.B2i32(h != 0)
h:
	ab = *(*int32)(unsafe.Add(b, uint32(d+12)))
	if ab == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0+128)))
	l = *(*int32)(unsafe.Add(b, uint32(A+4)))
	if 2 <= uint32(l) {
		goto x
	}
	H = l
y:
	I = 0
	if H != 1 {
		q = I
		goto b
	}
	if uint32(l1) < 3904 {
		goto e
	}
	if l1&14 != 0 {
		goto e
	}
	if 4294967285 < uint32(int32(uint32(l1)>>4)-253) {
		q = I
		goto b
	}
e:
	aj = *(*int32)(unsafe.Add(b, uint32(l0+236)))
	m.StepsLeft = a - 1
	ak = Fn6817(m, l1, aj)
	b = m.M
	a = m.StepsLeft
	r = ak
f:
	if r != 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0+128)))
	al = *(*int32)(unsafe.Add(b, uint32(J+4)))
	K = J
	s = al
	goto i
w:
	ac = *(*int32)(unsafe.Add(b, uint32(k)))
	N = d
	O = ac
	goto k
b:
	r = q
	goto f
A:
	q = 1
	goto b
x:
	ad = *(*int32)(unsafe.Add(b, uint32(A)))
	e = l
	c = ad
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < 2 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if B <= 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)))
	n = ae
	C = B
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(n)))
	if l1 == af {
		goto D
	}
	D = C - 1
	if D != 0 {
		n = n + 4
		C = D
		goto C
	}
g:
	E = *(*int32)(unsafe.Add(b, uint32(e+4)))
	if 0 < E {
		goto E
	}
F:
	p = *(*int32)(unsafe.Add(b, uint32(e+12)))
	ai = *(*int32)(unsafe.Add(b, uint32(c+12)))
	if 1 < uint32(p) {
		e = p
		c = ai
		goto B
	}
	H = p
	goto y
D:
	r = 1
	goto f
E:
	ag = *(*int32)(unsafe.Add(b, uint32(e)))
	o = 0
	F = E
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = *(*int32)(unsafe.Add(b, uint32(o+ag)))
	if ah == l1 {
		goto A
	}
	G = F - 1
	if G != 0 {
		o = o + 4
		F = G
		goto G
	}
	goto F
z:
	m.StepsLeft = a
	return 1
s:
	an = *(*int32)(unsafe.Add(b, uint32(v+108)))
	ao = *(*int32)(unsafe.Add(b, uint32(an+4)))
	w = ao
	goto t
v:
	U = T - 1
	if U != 0 {
		x = x + 4
		T = U
		goto u
	}
	h = g
	goto a
p:
	m.StepsLeft = a
	return 1
r:
	m.StepsLeft = a
	return 1
}
func Fn8032(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, s, t, u, v, w, n, x, y, c, o, z, A, B, C, D int32
	var E, F, d, G, H, e, I, p, J, K, L, f, N, q, O, P int32
	var Q, g, R, S, T, U, k, V, W, h, i, j, X, Y, Z, aa int32
	var ab, ac, r, ad, ae, af int32
	l = 0
	s = m.G1
	if s == 2 {
		goto c
	}
	c = l0
	o = l
d:
	z = m.G1
	if z == 2 {
		goto e
	}
	d = l
f:
	G = m.G1
	if G == 0 {
		goto g
	}
	e = o
h:
	I = m.G1
	p = 0
	if base.B2i32(I == p)|base.B2i32(d == p) != 0 {
		goto i
	}
j:
	K = m.G1
	if K == 0 {
		goto k
	}
	f = e
l:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
n:
	P = m.G1
	if P == 0 {
		goto o
	}
	g = f
p:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
r:
	T = m.G1
	if T == 0 {
		goto s
	}
	k = c
t:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
b:
	m.StepsLeft = b
	return
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = x
	o = y
	goto d
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 8
	m.StepsLeft = b
	return
e:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	d = F
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(c+152)))
	e = H
	goto h
i:
	m.StepsLeft = b - 1
	Fn5716(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		h = c
		i = e
		j = 0
		goto a
	}
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(c+260)))
	f = L
	goto l
m:
	m.StepsLeft = b - 1
	Fn5716(m, f)
	a = m.M
	b = m.StepsLeft
	q = 1
	O = m.G1
	if O == q {
		h = c
		i = f
		j = q
		goto a
	}
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c+176)))
	g = Q
	goto p
q:
	m.StepsLeft = b - 1
	Fn5716(m, g)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		h = c
		i = g
		j = 2
		goto a
	}
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(c+180)))
	k = U
	goto t
u:
	m.StepsLeft = b - 1
	Fn5716(m, k)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		h = k
		i = g
		j = 3
		goto a
	}
	goto b
	goto b
}
func Fn8054(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, c, j, r, k, s, l, n, t, d, o, p int32
	var q, u, v, w, x, b int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	g = f + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if uint32(h) <= uint32(g) {
		b = e
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != 123 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = g
	q = l0 + 240
	u = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	v = u | 32
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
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
	t = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	d = t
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
	r = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	d = r
	goto b
h:
	k = 348
	s = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c-32)>>3)&536870908)+uint32(_consts[60])))
	if int32(uint32(s)>>(uint(c)%32))&1 != 0 {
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
func Fn8196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ab, ac, ad, ae, af, i, ag, ah, ai, aj, j, s, k, F, ak int32
	var al, am, an, ao, ap, aq, t, ar, as, l, at, G, n, au, av, aw int32
	var ax, ay, d, az, aA, aB, aC, aD, aE, u, o, v, f, w, H, aF int32
	var aG, aH, aI, aJ, aK, aL, x, aM, aN, c, y, p, z, g, aO, I int32
	var A, aP, J, K, aQ, aR, B, aS, L, C, D, aT, aU, N, aV, O int32
	var aW, P, Q, R, S, aX, aY, aZ, a0, a1, a2, e, a3, a4, a5, T int32
	var a6, h, a7, U, a8, a9, q, ba, bb, V, bc, bd, W, be, X, bf int32
	var Y, Z, aa, bg, bh, bi, bj, bk, bl, r, bm, bn, bo int32
	E = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	j = l0
	s = l1
	k = l2
	F = E
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	t = E
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	l = F
i:
	at = m.G1
	G = 0
	if base.B2i32(at == G)|base.B2i32(t == G) != 0 {
		goto j
	}
	h = l
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	V = k
m:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(t == 1) != 0 {
		goto n
	}
	X = j
o:
	bf = m.G1
	if bf == 0 {
		goto p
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
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = ag
	s = aj
	k = ah
	F = ai
	goto e
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aa
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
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
	t = aq
	goto g
h:
	as = *(*int32)(unsafe.Add(a, _consts[61]))
	l = as
	goto i
j:
	n = 0
	au = m.G1
	if au == 2 {
		goto q
	}
	u = l
	o = 3201
	v = n
	f = 3864
	w = k
	H = n
r:
	aF = m.G1
	if aF == 2 {
		goto s
	}
	x = n
t:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	p = u
	z = v
	g = H
v:
	aO = m.G1
	if p != 0 {
		goto w
	}
	I = 1
x:
	A = 0
	aP = m.G1
	if base.B2i32(aP == A)|base.B2i32(x == A) != 0 {
		goto y
	}
	J = A
z:
	if J != 0 {
		goto A
	}
	B = z
B:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	C = p
	D = o
D:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(x == 1) != 0 {
		goto E
	}
	O = f
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = m.G1
	if a6 == 1 {
		Y = k
		Z = l
		aa = 0
		goto a
	}
	h = T
	goto k
q:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = az
	o = aA
	v = aB
	f = aC
	w = aD
	H = aE
	goto r
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = S
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 24
	T = 0
	goto b
s:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	x = aL
	goto t
u:
	aN = m.G0
	c = aN - 32
	m.G0 = c
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	p = base.B2i32(f == y)
	z = y
	g = c
	goto v
w:
	I = aO
	goto x
y:
	J = I
	goto z
A:
	K = 0
	m.StepsLeft = b - 1
	aQ = Fn8111(m, f, w, K, -1)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		P = p
		Q = o
		R = z
		S = K
		goto c
	}
	B = aQ
	goto B
C:
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = L
	C = g + 8
	D = L
	goto D
E:
	m.StepsLeft = b - 1
	aU = Fn11106(m, 5067, C, B, D)
	a = m.M
	b = m.StepsLeft
	N = 1
	aV = m.G1
	if aV == N {
		P = C
		Q = D
		R = B
		S = N
		goto c
	}
	O = aU
	goto F
G:
	m.G0 = g + 32
	T = O
	goto b
l:
	U = h + 20
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if a8&1 == 0 {
		goto H
	}
	q = U
I:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	bb = ba | 256
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bb)
	V = q
	goto m
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	q = a9
	goto I
n:
	m.StepsLeft = b - 1
	bd = Fn8181(m, j, s, h)
	a = m.M
	b = m.StepsLeft
	W = 1
	be = m.G1
	if be == W {
		Y = V
		Z = h
		aa = W
		goto a
	}
	X = bd
	goto o
p:
	m.StepsLeft = b
	return X
}
func Fn8214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, x, y, z, A, d, B, C, D, E, F, i, j, c, k int32
	var o, G, H, I, J, K, L, N, l, O, P, p, e, Q, q, R int32
	var S, g, T, r, n, U, V, s, W, t, X, u, v, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	h = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	i = l0
	j = l1
	c = l2
	k = h
	o = h
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	l = h
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	e = o
g:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(l == q) != 0 {
		goto h
	}
	g = k
i:
	T = m.G1
	if T == 0 {
		goto j
	}
	n = g
k:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	t = c
m:
	X = m.G1
	if X == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = B
	j = F
	c = C
	k = D
	o = E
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
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 20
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
	P = m.G0
	p = P - 16
	m.G0 = p
	e = p
	goto g
h:
	m.StepsLeft = b - 1
	R = Fn11034(m, c, c)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		u = k
		v = 0
		goto a
	}
	g = R
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	if g != 0 {
		goto o
	}
	r = e + 12
p:
	n = r
	goto k
o:
	r = g + 16
	goto p
l:
	m.StepsLeft = b - 1
	V = Fn8225(m, i, j, c, n)
	a = m.M
	b = m.StepsLeft
	s = 1
	W = m.G1
	if W == s {
		u = n
		v = s
		goto a
	}
	t = V
	goto m
n:
	m.G0 = e + 16
	m.StepsLeft = b
	return t
}
func Fn8273(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, O, P, Q, R, S, k, T, U, V, c, w, x, W, X, Y int32
	var Z, aa, ab, ac, g, ad, ae, l, h, d, af, y, ag, ah, i, ai int32
	var aj, ak, z, A, al, am, an, ao, ap, aq, ar, as, n, at, au, av int32
	var aw, ax, ay, az, aA, B, aB, aC, aD, aE, aF, aG, aH, C, aI, aJ int32
	var aK, aL, aM, D, aN, aO, aP, o, aQ, p, aR, aS, aT, aU, aV, E int32
	var aW, aX, e, F, aY, aZ, a0, a1, a2, a3, a4, q, a5, a6, G, f int32
	var H, a7, a8, I, a9, ba, bb, bc, r, bd, J, be, bf, K, L, bg int32
	var bh, bi, bj, bk, bl, N, bm, bn, bo, bp, bq, br, s, t, u, bs int32
	var bt, bu, bv, bw, bx, v, by, bz, bA int32
	_ = aB
	j = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	c = l0
	w = j
	x = j
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	g = j
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	h = w
	d = x
i:
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(g == y) != 0 {
		goto j
	}
	i = h
k:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = base.B2i32(ak == 0)
m:
	if z != 0 {
		goto n
	}
	A = 1
o:
	if A != 0 {
		goto p
	}
q:
	br = m.G1
	if br == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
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
	c = T
	w = V
	x = U
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = u
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(v))) = s
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	m.StepsLeft = b
	return
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	g = ac
	goto g
h:
	ae = m.G0
	l = ae - 16
	m.G0 = l
	h = l + 12
	d = l
	goto i
j:
	m.StepsLeft = b - 1
	ag = Fn5299(m, 3955, c, h)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		s = c
		t = h
		u = 0
		goto a
	}
	i = ag
	goto k
l:
	z = i
	goto m
n:
	A = ai
	goto o
p:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	aO = m.G1
	if aO == 0 {
		goto v
	}
	o = c
w:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	goto q
t:
	am = m.G1
	if am == 2 {
		goto A
	}
	n = c
B:
	at = m.G1
	au = m.G1
	if au == 2 {
		goto C
	}
	B = 0
D:
	if base.B2i32(at == 0)|base.B2i32(B == 0) != 0 {
		goto E
	}
b:
	D = 1
	aN = m.G1
	if aN == D {
		s = c
		t = i
		u = D
		goto a
	}
	goto u
A:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	n = as
	goto B
F:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + C
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = n
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + C
	goto b
C:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	B = aA
	goto D
E:
	m.StepsLeft = b - 1
	aB = Fn8279(m, n)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto F
	}
	goto b
v:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = aP
	goto w
x:
	p = 0
	aR = m.G1
	if aR == 2 {
		goto G
	}
	e = o
	F = p
H:
	aY = m.G1
	if aY == 2 {
		goto I
	}
	q = p
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	f = F
	H = p
L:
	a7 = m.G1
	if a7 == 0 {
		goto M
	}
N:
	a8 = m.G1
	I = 0
	if base.B2i32(a8 == I)|base.B2i32(q == I) != 0 {
		goto O
	}
P:
	ba = m.G1
	if ba == 0 {
		goto Q
	}
R:
	bb = m.G1
	if bb == 0 {
		goto S
	}
	r = f
T:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(q == 1) != 0 {
		goto U
	}
V:
	bf = m.G1
	if bf == 0 {
		goto W
	}
X:
	bp = m.G1
	if bp == 1 {
		s = o
		t = i
		u = 2
		goto a
	}
	goto y
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 8
	aV = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e = aW
	F = aX
	goto H
c:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = L
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 8
	goto X
I:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	q = a4
	goto J
K:
	a6 = m.G0
	G = a6 - 16
	m.G0 = G
	f = G
	H = base.B2i32(4294967287 < uint32(e-9))
	goto L
M:
	if H != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto N
O:
	m.StepsLeft = b - 1
	Fn5113(m, 25296007, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		K = f
		L = 0
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	bc = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	r = bc
	goto T
U:
	m.StepsLeft = b - 1
	Fn5292(m, r, e)
	a = m.M
	b = m.StepsLeft
	J = 1
	be = m.G1
	if be == J {
		K = r
		L = J
		goto c
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = d + 16
	goto s
}
func Fn8276(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ac, ad, ae, af, ag, h, ah, ai, aj, ak, al, c, J, K, L int32
	var N, am, an, ao, ap, aq, ar, as, O, at, P, Q, au, av, R, aw int32
	var ax, C, n, D, E, ay, S, o, az, aA, aB, aC, aD, d, aE, aF int32
	var aG, aH, aI, aJ, p, q, r, T, F, U, aK, aL, aM, aN, aO, aP int32
	var aQ, i, aR, aS, s, t, j, aT, V, aU, aV, u, aW, v, aX, W int32
	var X, k, aY, G, aZ, a0, H, a1, a2, Y, a3, I, a4, w, a5, a6 int32
	var a7, x, a8, e, Z, a9, ba, bb, y, bc, z, A, B, bd, be, bf int32
	var bg, bh, bi, f, bj, bk, bl, aa, bm, ab, bn, bo, bp, bq, br, bs int32
	var bt, bu, l, bv, bw, bx int32
	g = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	c = l0
	J = g
	K = g
	L = g
	N = g
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	O = g
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	C = J
	n = K
	D = L
	E = N
i:
	ay = m.G1
	S = 0
	if base.B2i32(ay == S)|base.B2i32(O == S) != 0 {
		goto j
	}
	ab = n
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = ah
	J = al
	K = ai
	L = aj
	N = ak
	goto e
m:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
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
	O = as
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = P + 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if au&32 != 0 {
		goto n
	}
	R = Q
o:
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+8)))
	C = ax
	n = R
	D = c + 12
	E = aw
	goto i
n:
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = av
	goto o
j:
	o = 0
	az = m.G1
	if az == 2 {
		goto p
	}
	p = n
	q = E
	r = C
	T = o
	F = o
	U = o
q:
	aK = m.G1
	if aK == 2 {
		goto r
	}
	i = o
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	t = T
	j = U
u:
	aT = m.G1
	V = 0
	if base.B2i32(aT == V)|base.B2i32(i == V) != 0 {
		goto v
	}
	u = t
w:
	aW = m.G1
	if aW != 0 {
		goto x
	}
	v = base.B2i32(u != -1)
y:
	aX = m.G1
	if aX == 0 {
		goto z
	}
	W = v
A:
	X = u
	k = W
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY == 0 {
		goto C
	}
	H = X
D:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	I = H
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	w = k
H:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	x = I
J:
	a8 = m.G1
	if base.B2i32(a8 == 0)&base.B2i32(x == -1) != 0 {
		X = x
		k = w
		goto B
	}
	e = x
	Z = w
K:
	a9 = m.G1
	if base.B2i32(a9 == 0)&base.B2i32(2 < uint32(e)) != 0 {
		y = e
		goto b
	}
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
M:
	y = e
b:
	bc = m.G1
	if bc == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = m.G1
	if bm == 1 {
		goto m
	}
	ab = aa
	goto k
p:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = aE
	q = aJ
	r = aF
	T = aG
	F = aH
	U = aI
	goto q
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = B
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
	aa = 0
	goto c
r:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = aQ
	goto s
t:
	aS = m.G0
	s = aS - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = r
	t = s + 16
	j = s
	goto u
v:
	m.StepsLeft = b - 1
	aU = Fn12574(m, p, q, t)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		z = t
		A = F
		B = 0
		goto a
	}
	u = aU
	goto w
x:
	v = F
	goto y
z:
	if v != 0 {
		e = u
		Z = v
		goto K
	}
	W = 0
	goto A
C:
	G = -1
	m.StepsLeft = b - 1
	aZ = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != 6 {
		y = G
		goto b
	}
	if 9999 < uint32(k) {
		y = G
		goto b
	}
	H = G
	goto D
E:
	m.StepsLeft = b - 1
	a2 = Fn12505(m, 0)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a3 = m.G1
	if a3 == Y {
		z = H
		A = k
		B = Y
		goto a
	}
	I = a2
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	w = k + 1
	goto H
I:
	m.StepsLeft = b - 1
	a6 = Fn12574(m, p, q, j)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		z = I
		A = w
		B = 2
		goto a
	}
	x = a6
	goto J
L:
	m.StepsLeft = b - 1
	Fn6309(m, e)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		z = e
		A = Z
		B = 3
		goto a
	}
	goto M
N:
	m.G0 = j + 32
	aa = y
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	bo = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bo
	m.StepsLeft = b
	return 0
}
func Fn8315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, az, aA, aB, aC, aD, F, aE, aF, aG, f, e, T, aH, aI, aJ int32
	var aK, aL, aM, aN, n, aO, aP, o, U, aQ, V, aR, aS, p, aT, q int32
	var aU, aV, aW, aX, aY, r, aZ, a0, a1, a2, c, g, k, W, a3, a4 int32
	var a5, a6, a7, a8, a9, G, ba, h, bb, bc, X, Y, Z, s, t, bd int32
	var H, aa, be, ab, bf, bg, bh, ac, bi, ad, u, v, bj, bk, I, bl int32
	var ae, bm, bn, af, ag, ah, ai, bo, bp, bq, br, bs, bt, w, bu, bv int32
	var bw, aj, ak, bx, x, by, y, bz, bA, bB, bC, bD, z, bE, bF, bG int32
	var bH, d, i, l, al, bI, bJ, bK, bL, bM, bN, bO, J, bP, j, bQ int32
	var bR, am, an, ao, A, B, bS, K, ap, bT, aq, bU, bV, bW, ar, bX int32
	var as, C, D, bY, bZ, L, b0, at, b1, b2, au, av, aw, ax, b3, b4 int32
	var b5, b6, b7, b8, E, b9, ca, cb, ay, cc, N, cd, ce, cf, O, P int32
	var Q, cg, ch, ci, cj, ck, cl, R, cm, cn, co int32
	var cp int64
	S = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	f = l0
	e = l1
	T = S
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	n = S
k:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto l
	}
	o = base.B2i32(f == e)
m:
	if o != 0 {
		goto n
	}
	U = 1
o:
	if U != 0 {
		goto p
	}
q:
	cf = m.G1
	if cf == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	aF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f = aE
	e = aG
	T = aF
	goto i
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = Q
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 12
	m.StepsLeft = b
	return 0
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	n = aN
	goto k
l:
	o = T
	goto m
n:
	U = aO
	goto o
p:
	aQ = m.G1
	V = 0
	if base.B2i32(aQ == V)|base.B2i32(n == V) != 0 {
		goto s
	}
	p = o
t:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	x = e
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	N = p
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
z:
	goto q
s:
	m.StepsLeft = b - 1
	aR = Fn7654(m, f, e)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		O = e
		P = o
		Q = 0
		goto a
	}
	p = aR
	goto t
u:
	q = 0
	aU = m.G1
	if aU == 2 {
		goto A
	}
	c = e
	g = 27860332
	k = q
	W = q
B:
	a3 = m.G1
	if a3 == 2 {
		goto C
	}
	G = q
D:
	ba = m.G1
	if ba != 0 {
		goto E
	}
	h = base.B2i32(c == 0)
F:
	bb = m.G1
	if bb == 0 {
		goto G
	}
	Z = q
	s = k
	t = h
H:
	bd = m.G1
	if bd == 0 {
		goto I
	}
J:
	be = m.G1
	ab = 0
	if base.B2i32(be == ab)|base.B2i32(G == ab) != 0 {
		goto K
	}
L:
	bg = m.G1
	if bg == 0 {
		goto M
	}
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	u = s
	v = t
b:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	I = g
Q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(G == 1) != 0 {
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
d:
	ak = 1
	bx = m.G1
	if bx == ak {
		O = e
		P = p
		Q = ak
		goto a
	}
	x = aj
	goto v
A:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = aZ
	g = a0
	k = a2
	W = a1
	goto B
e:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ai
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ag
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	aj = 0
	goto d
C:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	G = a9
	goto D
E:
	h = W
	goto F
G:
	if h != 0 {
		u = k
		v = h
		goto b
	}
	if c&3 != 0 {
		u = k
		v = h
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc&31 != 12 {
		u = k
		v = h
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	Z = Y
	s = X
	t = Y
	goto H
I:
	H = Z
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == H {
		goto N
	}
	aa = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if aa != 0 {
		H = aa
		goto U
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5123(m, t, g)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		af = g
		ag = s
		ah = t
		ai = 0
		goto e
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ac = c + 20
	if s&1 != 0 {
		goto V
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bi
W:
	aj = ad
	goto d
V:
	ad = ac
	goto W
P:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	I = bk
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5124(m, c, I)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		af = I
		ag = u
		ah = v
		ai = ae
		goto e
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	y = 0
	bz = m.G1
	if bz == 2 {
		goto X
	}
	d = f
	i = 27860332
	l = y
	al = y
Y:
	bI = m.G1
	if bI == 2 {
		goto Z
	}
	J = y
aa:
	bP = m.G1
	if bP != 0 {
		goto ab
	}
	j = base.B2i32(d == 0)
ac:
	bQ = m.G1
	if bQ == 0 {
		goto ad
	}
	ao = y
	A = l
	B = j
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
ag:
	bT = m.G1
	aq = 0
	if base.B2i32(bT == aq)|base.B2i32(J == aq) != 0 {
		goto ah
	}
ai:
	bV = m.G1
	if bV == 0 {
		goto aj
	}
ak:
	bW = m.G1
	if bW == 0 {
		goto al
	}
	C = A
	D = B
c:
	bY = m.G1
	if bY == 0 {
		goto am
	}
	L = i
an:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(J == 1) != 0 {
		goto ao
	}
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cc = m.G1
	if cc == 1 {
		O = x
		P = p
		Q = 2
		goto a
	}
	N = ay
	goto x
X:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d = bE
	i = bF
	l = bH
	al = bG
	goto Y
g:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = av
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	ay = 0
	goto f
Z:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	J = bO
	goto aa
ab:
	j = al
	goto ac
ad:
	if j != 0 {
		C = l
		D = j
		goto c
	}
	if d&3 != 0 {
		C = l
		D = j
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR&31 != 12 {
		C = l
		D = j
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	an = am & -2
	ao = an
	A = am
	B = an
	goto ae
af:
	K = ao
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == K {
		goto ak
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ap != 0 {
		K = ap
		goto ar
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5123(m, B, i)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		au = i
		av = A
		aw = B
		ax = 0
		goto g
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ar = d + 20
	if A&1 != 0 {
		goto as
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bX
at:
	ay = as
	goto f
as:
	as = ar
	goto at
am:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	L = bZ
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5124(m, d, L)
	a = m.M
	b = m.StepsLeft
	at = 1
	b1 = m.G1
	if b1 == at {
		au = L
		av = C
		aw = D
		ax = at
		goto g
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ce = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ce
	cp = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(N))) = cp
	goto z
r:
	m.StepsLeft = b
	return f
}
func Fn8331(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, ay, az, aA, aB, aC, S, aD, aE, T, D, aF, aG, aH, aI, aJ int32
	var aK, aL, o, aM, aN, U, i, aO, V, j, aP, aQ, aR, aS, aT, p int32
	var aU, aV, aW, aX, E, F, W, X, aY, aZ, a0, a1, a2, a3, a4, c int32
	var a5, a6, Y, a7, h, G, a8, Z, a9, ba, q, bb, k, bc, bd, aa int32
	var be, H, bf, bg, bh, r, bi, l, bj, bk, bl, I, bm, bn, bo, s int32
	var bp, t, bq, br, bs, bt, bu, bv, e, f, g, bw, bx, by, bz, bA int32
	var bB, u, bC, bD, bE, bF, bG, bH, v, bI, w, bJ, n, bK, bL, bM int32
	var bN, bO, x, bP, bQ, bR, bS, y, ab, ac, ad, bT, bU, bV, bW, bX int32
	var bY, bZ, ae, b0, b1, J, af, ag, ah, ai, aj, b2, z, b3, ak, A int32
	var al, B, b4, am, b5, an, ao, ap, aq, ar, b6, K, L, b7, as, N int32
	var b8, b9, ca, cb, cc, cd, ce, cf, C, cg, ch, ci, at, cj, au, ck int32
	var cl, cm, cn, co, d, cp, av, cq, cr, O, cs, aw, ct, P, Q, cu int32
	var cv, cw, cx, cy, cz, ax, cA, cB, cC int32
	_ = br
	R = 0
	ay = m.G1
	if ay == 2 {
		goto i
	}
	T = l0
	D = R
j:
	aF = m.G1
	if aF == 2 {
		goto k
	}
	o = R
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	i = T
n:
	aO = m.G1
	V = 0
	if base.B2i32(aO == V)|base.B2i32(o == V) != 0 {
		goto o
	}
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	v = D
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	w = v
t:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	au = w
w:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	aE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = aD
	D = aE
	goto j
b:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = Q
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = i
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = P
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	m.StepsLeft = b
	return 0
k:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	o = aL
	goto l
m:
	aN = m.G0
	U = aN - 16
	m.G0 = U
	i = U
	goto n
o:
	j = 0
	aP = m.G1
	if aP == 2 {
		goto A
	}
	E = j
	F = j
	W = j
	X = j
B:
	aY = m.G1
	if aY == 2 {
		goto C
	}
	c = j
D:
	a5 = m.G1
	if a5 == 0 {
		goto E
	}
	h = W
	G = X
F:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(c == Z) != 0 {
		goto G
	}
	q = E
H:
	bb = m.G1
	if bb != 0 {
		goto I
	}
	k = h + 12
J:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(c == 1) != 0 {
		goto K
	}
	H = q
L:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(c == 2) != 0 {
		goto M
	}
	r = H
N:
	bi = m.G1
	if bi != 0 {
		goto O
	}
	l = h + 12
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(c == 3) != 0 {
		goto Q
	}
	I = r
R:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(c == 4) != 0 {
		goto S
	}
	s = I
T:
	bp = m.G1
	if bp != 0 {
		goto U
	}
	t = h + 12
V:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(c == 5) != 0 {
		goto W
	}
X:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(c == 6) != 0 {
		goto Y
	}
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
c:
	bF = m.G1
	if bF == 1 {
		P = D
		Q = 0
		goto b
	}
	goto p
A:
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
	E = aX
	F = aU
	W = aV
	X = aW
	goto B
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = g
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	goto c
C:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	c = a4
	goto D
E:
	a6 = m.G0
	Y = a6 - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	a7 = Fn5314(m)
	a = m.M
	b = m.StepsLeft
	h = Y
	G = a7
	goto F
G:
	m.StepsLeft = b - 1
	a9 = Fn10012(m, 25183955)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		e = E
		f = F
		g = 0
		goto a
	}
	q = a9
	goto H
I:
	k = F
	goto J
K:
	m.StepsLeft = b - 1
	bd = Fn5299(m, 2535, q, k)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		e = q
		f = k
		g = aa
		goto a
	}
	H = bd
	goto L
M:
	m.StepsLeft = b - 1
	bg = Fn10012(m, 25237225)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		e = H
		f = k
		g = 2
		goto a
	}
	r = bg
	goto N
O:
	l = k
	goto P
Q:
	m.StepsLeft = b - 1
	bk = Fn5299(m, 2535, r, l)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		e = r
		f = l
		g = 3
		goto a
	}
	I = bk
	goto R
S:
	m.StepsLeft = b - 1
	bn = Fn10012(m, 25176124)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		e = I
		f = l
		g = 4
		goto a
	}
	s = bn
	goto T
U:
	t = l
	goto V
W:
	m.StepsLeft = b - 1
	br = Fn5299(m, 2535, s, t)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		e = s
		f = t
		g = 5
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5315(m, G)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		e = s
		f = t
		g = 6
		goto a
	}
	goto Z
aa:
	m.G0 = h + 16
	goto c
q:
	bH = *(*int32)(unsafe.Add(a, _consts[14]))
	v = bH
	goto r
s:
	if v != 0 {
		au = v
		goto w
	}
	w = i + 12
	goto t
u:
	n = 0
	bK = m.G1
	if bK == 2 {
		goto ab
	}
	y = w
	ab = n
	ac = n
	ad = n
ac:
	bT = m.G1
	if bT == 2 {
		goto ad
	}
	ae = n
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
	ak = n
	A = ab
	al = ac
	B = ad
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	L = al
ai:
	b7 = m.G1
	as = 0
	if base.B2i32(b7 == as)|base.B2i32(ae == as) != 0 {
		goto aj
	}
d:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
e:
	at = 1
	cj = m.G1
	if cj == at {
		P = w
		Q = at
		goto b
	}
	goto v
ab:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bP
	ab = bS
	ac = bQ
	ad = bR
	goto ac
al:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = N
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	goto e
ad:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ae = bZ
	goto ae
af:
	b1 = m.G0
	J = b1 - 16
	m.G0 = J
	af = *(*int32)(unsafe.Add(a, _consts[39]))
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	if ag != 0 {
		z = ag
		goto f
	}
	m.StepsLeft = b - 1
	ah = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ah
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if aj == ai {
		z = ai
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	z = b2
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(af+44)))
	ak = base.B2i32(z != b3)
	A = J
	al = z
	B = af
	goto ag
ah:
	if ak == 0 {
		goto am
	}
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	if ao != 0 {
		K = ao
		goto g
	}
	m.StepsLeft = b - 1
	ap = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ap
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if ar == aq {
		K = aq
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	K = b6
g:
	L = K
	goto ai
am:
	am = B + 48
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	an = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	*(*int32)(unsafe.Add(a, uint32(y))) = an
	goto d
aj:
	N = 0
	m.StepsLeft = b - 1
	Fn11502(m, L, B, N, N, y)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto al
	}
	goto d
ak:
	m.G0 = A + 16
	goto e
x:
	m.StepsLeft = b - 1
	Fn5798(m)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		P = au
		Q = 2
		goto b
	}
	goto y
z:
	cn = 1
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, _consts[14]))
	if co == 0 {
		goto an
	}
ao:
	m.G0 = i + 16
	m.StepsLeft = b
	return 6
an:
	d = *(*int32)(unsafe.Add(a, _consts[39]))
	cp = *(*int32)(unsafe.Add(a, uint32(d+184)))
	av = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if cp != av {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d+188)))
	cr = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if cq != cr {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10117(m, d, av)
	a = m.M
	b = m.StepsLeft
h:
	O = d + 48
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	aw = cs - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aw
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aw
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	if ct == 0 {
		goto ap
	}
aq:
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto aq
}
func Fn8420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ar, as, at, au, av, G, aw, ax, c, i, ay, az, aA, aB, aC int32
	var aD, aE, w, aF, H, aG, aH, f, I, g, aI, J, l, K, L, n int32
	var aJ, N, o, O, P, p, aK, x, q, Q, R, r, aL, S, T, d int32
	var e, h, aM, s, y, aN, U, V, W, X, z, A, t, j, k, u int32
	var Y, aO, Z, aa, ab, ac, aP, aQ, B, aR, ad, ae, af, ag, aS, C int32
	var aT, ah, aU, ai, D, aV, aj, aW, aX, E, aY, ak, al, aZ, a0, am int32
	var a1, an, v, a2, ao, ap, a3, a4, a5, a6, a7, a8, aq, a9, ba, bb int32
	F = 0
	ar = m.G1
	if ar == 2 {
		goto i
	}
	c = l0
	i = l1
j:
	ay = m.G1
	if ay == 2 {
		goto k
	}
	w = F
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	ac = F
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	D = i
p:
	aV = m.G1
	aj = 0
	if base.B2i32(aV == aj)|base.B2i32(w == aj) != 0 {
		goto q
	}
	E = D
r:
	aY = m.G1
	if E != 0 {
		goto s
	}
	ak = 1
t:
	if ak == 0 {
		v = c
		goto c
	}
	al = E
u:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(w == 1) != 0 {
		goto v
	}
	an = c
w:
	v = an
c:
	a2 = m.G1
	if a2 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = aw
	i = ax
	goto j
d:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ap
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = c
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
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
	w = aE
	goto l
m:
	H = c + 16
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aG&32 != 0 {
		goto y
	}
	f = H
z:
	I = 0
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f&3 == I {
		goto e
	}
	if g == 0 {
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aI == 0 {
		goto A
	}
	J = 1
	l = g - J
	K = 0
	L = base.B2i32(l != K)
	n = f + J
	if n&3 == K {
		d = n
		e = l
		h = L
		goto a
	}
	if l == 0 {
		d = n
		e = l
		h = L
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aJ == 0 {
		j = n
		k = l
		goto b
	}
	N = 2
	o = g - N
	O = 0
	P = base.B2i32(o != O)
	p = f + N
	if p&3 == O {
		d = p
		e = o
		h = P
		goto a
	}
	if o == 0 {
		d = p
		e = o
		h = P
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aK == 0 {
		j = p
		k = o
		goto b
	}
	x = 3
	q = g - x
	Q = 0
	R = base.B2i32(q != Q)
	r = f + x
	if r&x == Q {
		d = r
		e = q
		h = R
		goto a
	}
	if q == 0 {
		d = r
		e = q
		h = R
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aL == 0 {
		j = r
		k = q
		goto b
	}
	S = 4
	T = g - S
	d = f + S
	e = T
	h = base.B2i32(T != 0)
a:
	if h == 0 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aM == 0 {
		A = d
		t = e
		goto g
	}
	if uint32(e) < 4 {
		A = d
		t = e
		goto g
	}
	s = d
	y = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	U = aN ^ 0
	V = -2139062144
	if (16843008-U|U)&V != V {
		j = s
		k = y
		goto b
	}
	W = 4
	X = s + W
	z = y - W
	if 3 < uint32(z) {
		s = X
		y = z
		goto B
	}
	A = X
	t = z
g:
	if t == 0 {
		goto f
	}
	j = A
	k = t
b:
	u = j
	Y = k
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 0 == aO {
		goto D
	}
	Z = 1
	aa = Y - Z
	if aa != 0 {
		u = u + Z
		Y = aa
		goto C
	}
f:
	ab = 0
E:
	ac = ab
	goto n
y:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	f = aH
	goto z
e:
	d = f
	e = g
	h = base.B2i32(g != I)
	goto a
A:
	j = f
	k = g
	goto b
D:
	ab = u
	goto E
o:
	if ac != 0 {
		al = i
		goto u
	}
	aQ = m.G0
	B = aQ - 16
	m.G0 = B
	aR = *(*int32)(unsafe.Add(a, _consts[39]))
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	if ad != 0 {
		C = ad
		goto h
	}
	m.StepsLeft = b - 1
	ae = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if ag == af {
		C = af
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	C = aS
h:
	aT = *(*int32)(unsafe.Add(a, uint32(aR+44)))
	m.G0 = B + 16
	if base.B2i32(aT == C) == 0 {
		goto F
	}
	ai = i
G:
	D = ai
	goto p
F:
	if i == 0 {
		v = c
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i+17))))
	aU = base.B2i32(ah != 1)
	if ah != 1 {
		v = c
		goto c
	}
	ai = aU
	goto G
q:
	m.StepsLeft = b - 1
	aW = Fn9559(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		ao = D
		ap = 0
		goto d
	}
	E = aW
	goto r
s:
	ak = aY
	goto t
v:
	m.StepsLeft = b - 1
	a0 = Fn9705(m, c)
	a = m.M
	b = m.StepsLeft
	am = 1
	a1 = m.G1
	if a1 == am {
		ao = al
		ap = am
		goto d
	}
	an = a0
	goto w
x:
	m.StepsLeft = b
	return v
}
func Fn8440(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, h, U, V, W, X, i, r, s, t, Y int32
	var Z, aa, ab, ac, ad, ae, u, af, ag, v, w, x, y, ah, z, A int32
	var B, ai, aj, ak, k, C, l, d, e, D, E, n, al, F, G, am int32
	var an, ao, ap, aq, ar, as, H, at, au, av, aw, ax, ay, az, I, aA int32
	var aB, g, J, aC, c, aD, K, aE, aF, L, aG, o, p, q, aH, N int32
	var aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	i = l0
	r = f
	s = f
	t = f
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	u = f
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	x = 16
	y = w + x
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(i+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+44)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+v)))
	if ai == aj {
		goto j
	}
	k = z
k:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	l = ah
	d = C
	e = k
	D = base.B2i32(k == C)
l:
	if D != 0 {
		goto m
	}
	E = 1
n:
	n = 0
	al = m.G1
	if base.B2i32(al == n)|base.B2i32(u == n) != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = U
	r = X
	s = V
	t = W
	goto f
t:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	u = ae
	goto h
i:
	l = r
	d = s
	e = t
	D = f
	goto l
j:
	ak = *(*int32)(unsafe.Add(a, uint32(B+48)))
	k = ak
	goto k
m:
	E = af
	goto n
o:
	F = E
	goto p
q:
	G = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	H = G
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	I = G
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	q = H
z:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(I == N) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
a:
	aU = m.G1
	if aU == 1 {
		goto t
	}
	goto r
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = as
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + O
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = az
	goto x
y:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		q = g
		goto z
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	J = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC != 0 {
		p = J
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if aD != K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+188)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aE != aF {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, K)
	a = m.M
	b = m.StepsLeft
d:
	L = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(p) {
		J = p
		goto E
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn5113(m, 25173319, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return l
}
func Fn8513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Q, R, S, T, U, e, V, W, X, Y, k, x, l, y, Z int32
	var aa, ab, ac, ad, ae, af, z, ag, ah, f, A, ai, B, n, c, g int32
	var h, aj, C, ak, al, d, am, o, p, q, i, D, E, F, G, H int32
	var r, I, J, s, K, L, t, N, O, an, u, ao, P, v, ap, aq int32
	var ar, as, at, au, j, av, aw, ax int32
	w = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	k = l0
	x = l1
	l = l2
	y = w
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	z = w
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	n = k
	c = x
	g = l
	h = y
h:
	aj = m.G1
	C = 0
	if base.B2i32(aj == C)|base.B2i32(z == C) != 0 {
		goto i
	}
	d = h
j:
	am = m.G1
	if am == 0 {
		goto k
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
	e = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = V
	x = W
	l = X
	y = Y
	goto d
l:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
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
	ah = m.G0
	f = ah - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	A = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if A != 0 {
		goto m
	}
	B = 0
n:
	n = B
	c = f
	g = 2
	h = f + 12
	goto h
m:
	ai = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = ai
	goto n
i:
	m.StepsLeft = b - 1
	ak = Fn10034(m, h)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto l
	}
	d = ak
	goto j
k:
	if d == 0 {
		v = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n+292)))
	if o == 0 {
		v = g
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if q <= p {
		u = p
		goto b
	}
	if 174 < uint32(d) {
		goto o
	}
	i = d
p:
	D = *(*int32)(unsafe.Add(a, uint32(o+12)))
	E = 2
	F = D + q<<(uint(E)%32)
	G = 1
	H = q - G
	r = i & H
	I = *(*int32)(unsafe.Add(a, uint32(F+r<<(uint(E)%32))))
	if i != int32(uint32(I)>>(uint(G)%32)) {
		goto q
	}
	O = r
r:
	an = *(*int32)(unsafe.Add(a, uint32(D+O<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = an
	u = 1
b:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != 0 {
		goto s
	}
	P = 2
t:
	v = P
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return v
o:
	i = int32(uint32(d) >> 4)
	goto p
q:
	J = r
	s = 1
	K = I
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K&1 == 0 {
		u = p
		goto b
	}
	L = 1
	t = (J + s) & H
	N = *(*int32)(unsafe.Add(a, uint32(F+t<<2)))
	if i != int32(uint32(N)>>(uint(L)%32)) {
		J = t
		s = s + L
		K = N
		goto u
	}
	O = t
	goto r
s:
	P = ao
	goto t
}
func Fn8555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ag, ah, ai, aj, ak, n, al, am, an, g, o, H, ao, ap, aq int32
	var ar, as, at, au, p, av, aw, I, f, J, ax, q, ay, K, L, N int32
	var O, az, r, aA, h, d, aB, i, aC, P, aD, aE, aF, aG, aH, s int32
	var aI, aJ, aK, t, u, v, aL, aM, aN, aO, aP, aQ, aR, aS, Q, R int32
	var aT, aU, aV, aW, aX, aY, aZ, w, a0, a1, a2, a3, a4, S, a5, x int32
	var a6, y, a7, a8, a9, ba, bb, j, bc, bd, be, bf, c, z, A, T int32
	var bg, bh, bi, bj, bk, bl, bm, B, bn, bo, U, V, e, bp, C, W int32
	var D, X, bq, k, br, E, bs, bt, Y, bu, bv, bw, bx, Z, aa, by int32
	var bz, bA, bB, bC, ab, bD, bE, ac, bF, bG, bH, bI, bJ, bK, l, bL int32
	var bM, bN, ad, bO, bP, bQ, ae, af, bR, bS, bT, bU, bV, bW, F, bX int32
	var bY, bZ int32
	G = 0
	ag = m.G1
	if ag == 2 {
		goto i
	}
	g = l0
	o = l1
	H = G
j:
	ao = m.G1
	if ao == 2 {
		goto k
	}
	p = G
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	h = o
	d = H
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	i = h
p:
	aC = m.G1
	P = 0
	if base.B2i32(aC == P)|base.B2i32(p == P) != 0 {
		goto q
	}
r:
	a4 = m.G1
	if a4 == 0 {
		goto b
	}
	S = i
s:
	a5 = m.G1
	if a5 != 0 {
		goto t
	}
	x = d + 4
u:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
b:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	g = al
	o = am
	H = an
	goto j
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = af
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 12
	m.StepsLeft = b
	return 0
k:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = au
	goto l
m:
	aw = m.G0
	I = 16
	f = aw - I
	m.G0 = f
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	ax = m.G0
	q = ax - I
	m.G0 = q
	ay = *(*int32)(unsafe.Add(a, _consts[39]))
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	if K != 0 {
		r = K
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if O == N {
		r = N
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(O+12)))
	r = az
d:
	aA = *(*int32)(unsafe.Add(a, uint32(ay+44)))
	m.G0 = q + 16
	h = base.B2i32(base.B2i32(aA == r) == 0)
	d = f
	goto n
o:
	if h != 0 {
		S = h
		goto s
	}
	i = d + 4
	goto p
q:
	aD = m.G1
	if aD == 2 {
		goto x
	}
	t = g
	u = 4075
	v = i
y:
	aL = m.G1
	aM = m.G1
	if aM == 2 {
		goto z
	}
	Q = 0
A:
	if base.B2i32(aL == 0)|base.B2i32(Q == 0) != 0 {
		goto B
	}
e:
	a3 = m.G1
	if a3 == 1 {
		ae = i
		af = 0
		goto c
	}
	goto r
x:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = aI
	u = aJ
	v = aK
	goto y
C:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = t
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	goto e
z:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	Q = aS
	goto A
B:
	R = 1
	m.StepsLeft = b - 1
	Fn5821(m, t, u, v, R)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == R {
		goto C
	}
	goto e
t:
	x = S
	goto u
v:
	y = 0
	a7 = m.G1
	if a7 == 2 {
		goto D
	}
	c = g
	z = 4075
	A = x
	T = y
E:
	bg = m.G1
	if bg == 2 {
		goto F
	}
	B = y
G:
	bn = m.G1
	if bn == 0 {
		goto H
	}
	V = y
	e = T
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
K:
	bx = m.G1
	Z = 0
	if base.B2i32(bx == Z)|base.B2i32(B == Z) != 0 {
		goto L
	}
M:
	bz = m.G1
	if bz == 0 {
		goto N
	}
O:
	bA = m.G1
	if bA == 0 {
		goto P
	}
Q:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(B == 1) != 0 {
		goto R
	}
S:
	bE = m.G1
	if bE == 0 {
		goto T
	}
f:
	ad = 1
	bO = m.G1
	if bO == ad {
		ae = x
		af = ad
		goto c
	}
	goto b
D:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	be = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = bc
	z = bf
	A = bd
	T = be
	goto E
g:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ac
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	goto f
F:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	B = bm
	goto G
H:
	bo = m.G0
	U = bo - 16
	m.G0 = U
	V = base.B2i32(c == 0)
	e = U
	goto I
J:
	if V != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	C = 0
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	if W == C {
		goto U
	}
	k = W
V:
	if k != 0 {
		goto W
	}
X:
	E = k
h:
	m.StepsLeft = b - 1
	bs = Fn5629(m, E)
	a = m.M
	b = m.StepsLeft
	Y = bs
Y:
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if bu == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+36)))
	if Y != bw {
		goto O
	}
a:
	goto K
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(k+328)))
	Y = bt
	goto Y
U:
	m.StepsLeft = b - 1
	D = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	if D == 0 {
		E = C
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if X == 0 {
		E = C
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(X+12)))
	k = bq
	goto V
W:
	br = *(*int32)(unsafe.Add(a, _consts[44]))
	if br == 0 {
		goto Z
	}
	goto X
L:
	aa = 1
	m.StepsLeft = b - 1
	Fn5821(m, c, z, A, aa)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == aa {
		ac = 0
		goto g
	}
	goto M
N:
	m.G0 = e + 16
	goto f
P:
	m.StepsLeft = b - 1
	bB = Fn5674(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5113(m, 25210679, e)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bD = m.G1
	if bD == ab {
		ac = ab
		goto g
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	m.G0 = d + 16
	m.StepsLeft = b
	return bQ
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, S, T, U, V, W, d, X, Y, Z, aa, c, l, z, n, ab int32
	var ac, ad, ae, af, ag, ah, o, ai, e, aj, A, B, C, ak, D, E int32
	var p, f, g, al, F, G, am, an, q, ao, h, r, s, ap, H, aq int32
	var ar, as, at, au, t, av, aw, ax, i, u, v, ay, az, aA, aB, aC int32
	var aD, aE, w, aF, I, aG, aH, x, aI, J, aJ, aK, K, L, aL, aM int32
	var aN, aO, aP, aQ, y, aR, aS, aT, N, aU, aV, O, P, Q, R, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	k = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	c = l0
	l = l2
	z = k
	n = k
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	o = k
g:
	ai = m.G1
	if ai != 0 {
		goto h
	}
	e = base.B2i32(c <= 0)
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	p = c
	f = e
	g = n
k:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(o == F) != 0 {
		goto l
	}
	q = p
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	h = q
	r = f
	s = g
a:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = X
	l = Y
	z = Z
	n = aa
	goto e
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = R
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	e = z
	goto i
j:
	if e != 0 {
		h = c
		r = e
		s = n
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = 10
	if c != 1 {
		goto r
	}
	D = c
	E = B
s:
	p = D
	f = E
	g = A
	goto k
r:
	if c != 2 {
		h = c
		r = B
		s = A
		goto a
	}
	C = l1 + 4
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	D = C
	E = ak
	goto s
l:
	G = 1
	m.StepsLeft = b - 1
	am = Fn8712(m, l, g, f, G)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == G {
		O = p
		P = f
		Q = g
		R = 0
		goto b
	}
	q = am
	goto m
n:
	m.StepsLeft = b
	return q
o:
	H = 2
	aq = m.G1
	if aq == H {
		goto t
	}
	i = h
	u = 1
	v = H
u:
	ay = m.G1
	if ay == 2 {
		goto v
	}
	w = 0
w:
	aF = m.G1
	I = 0
	if base.B2i32(aF == I)|base.B2i32(w == I) != 0 {
		goto x
	}
	x = i
y:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(w == 1) != 0 {
		goto z
	}
A:
	aK = m.G1
	if aK == 0 {
		goto B
	}
C:
	N = 1
	aU = m.G1
	if aU == N {
		O = h
		P = r
		Q = s
		R = N
		goto b
	}
	goto p
t:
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
	v = ax
	goto u
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = L
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = K
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
	goto C
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	w = aE
	goto w
x:
	m.StepsLeft = b - 1
	aG = Fn10865(m, i, u, v)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		K = i
		L = 0
		goto c
	}
	x = aG
	goto y
z:
	m.StepsLeft = b - 1
	Fn5257(m, x)
	a = m.M
	b = m.StepsLeft
	J = 1
	aJ = m.G1
	if aJ == J {
		K = x
		L = J
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8743(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, af, ag, ah, ai, aj, r, ak, al, am, g, D, E, an, ao, ap int32
	var aq, ar, as, at, s, au, av, t, F, h, u, aw, G, v, ax, ay int32
	var az, aA, aB, e, aC, aD, aE, aF, aG, aH, w, i, j, k, H, I int32
	var aI, aJ, aK, aL, aM, aN, aO, x, aP, aQ, y, J, aR, aS, aT, l int32
	var n, z, aU, K, L, aV, aW, c, aX, aY, N, o, p, A, aZ, O int32
	var P, Q, a0, R, S, T, U, a1, V, a2, a3, W, X, Y, Z, a4 int32
	var a5, a6, a7, a8, a9, f, ba, bb, bc, aa, bd, d, be, B, bf, bg int32
	var bh, ab, bi, bj, ac, ad, ae, bk, bl, bm, bn, bo, bp, C, bq, br int32
	var bs int32
	q = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	g = l0
	D = q
	E = q
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	s = q
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	h = D
	u = E
k:
	aw = m.G1
	G = 0
	if base.B2i32(aw == G)|base.B2i32(s == G) != 0 {
		goto l
	}
	d = g
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	B = h
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
a:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = ak
	D = al
	E = am
	goto g
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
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
	s = at
	goto i
j:
	av = m.G0
	t = av - 16
	m.G0 = t
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	h = F
	u = t
	goto k
l:
	v = 0
	ax = m.G1
	if ax == 2 {
		goto t
	}
	w = h
	i = g
	j = 15
	k = 20
	H = v
	I = v
u:
	aI = m.G1
	if aI == 2 {
		goto v
	}
	x = v
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	l = w
	n = H
	z = I
y:
	aU = m.G1
	K = 0
	if base.B2i32(aU == K)|base.B2i32(x == K) != 0 {
		goto z
	}
	c = l
A:
	aX = m.G1
	aY = m.G1
	if aY != 0 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if c&3 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o&31 != 26 {
		goto b
	}
	if o&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o & -131078
	P = o
	Q = N
C:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	R = P
	S = Q
	T = base.B2i32(a0&64 == 0)
D:
	if T != 0 {
		goto E
	}
	U = 1
F:
	if U != 0 {
		goto G
	}
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G1
	if bd == 1 {
		ac = g
		ad = h
		ae = 0
		goto c
	}
	d = aa
	goto m
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = aC
	i = aH
	j = aD
	k = aE
	H = aF
	I = aG
	goto u
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	aa = 0
	goto d
v:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = aO
	goto w
x:
	aQ = m.G0
	y = aQ - 16
	m.G0 = y
	J = 12
	aR = *(*int32)(unsafe.Add(a, uint32(w+28)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+J)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+328)))
	l = aT
	n = y
	z = y + J
	goto y
z:
	L = 1
	m.StepsLeft = b - 1
	aV = Fn5646(m, l, i, j, L, k, z)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == L {
		W = l
		X = j
		Y = k
		Z = 0
		goto e
	}
	c = aV
	goto A
B:
	R = j
	S = k
	T = i
	goto D
b:
	p = int32(uint32(N-12) >> 2)
	A = 127
	aZ = base.B2i32(uint32(p) < uint32(A))
	if uint32(p) < uint32(A) {
		goto J
	}
	O = A
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = O<<19 | 1610612736
	P = aZ
	Q = p
	goto C
J:
	O = p
	goto K
E:
	U = aX
	goto F
G:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(x == 1) != 0 {
		goto L
	}
M:
	goto H
L:
	m.StepsLeft = b - 1
	Fn5647(m, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	a2 = m.G1
	if a2 == V {
		W = c
		X = R
		Y = S
		Z = V
		goto e
	}
	goto M
I:
	m.G0 = n + 16
	aa = c
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 12884901889
	B = base.B2i32(d == 0)
	goto o
p:
	if B != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bg&8 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn10625(m, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bi = m.G1
	if bi == ab {
		ac = d
		ad = B
		ae = ab
		goto c
	}
	goto a
s:
	m.G0 = u + 16
	m.StepsLeft = b
	return d
}
func Fn8757(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, al, am, an, ao, ap, N, aq, ar, h, O, as, at, au, av, aw int32
	var ax, ay, i, az, aA, j, aB, P, p, aC, aD, aE, aF, aG, q, aH int32
	var aI, aJ, c, Q, r, aK, aL, aM, aN, aO, aP, aQ, s, aR, aS, R int32
	var S, aT, t, u, aU, T, v, aV, aW, e, aX, w, aY, aZ, a0, a1 int32
	var U, a2, V, W, a3, X, Y, Z, a4, a5, a6, a7, a8, a9, x, ba int32
	var bb, bc, y, bd, f, be, z, bf, bg, bh, bi, k, bj, A, bk, bl int32
	var bm, bn, bo, B, bp, bq, br, d, aa, C, bs, bt, bu, bv, bw, bx int32
	var by, D, bz, bA, ab, ac, bB, E, F, bC, ad, G, bD, bE, g, bF int32
	var H, bG, bH, bI, bJ, ae, bK, af, ag, bL, ah, ai, aj, bM, bN, bO int32
	var bP, bQ, bR, I, bS, bT, bU, J, bV, K, bW, bX, bY, bZ, l, n int32
	var o, b0, b1, b2, b3, b4, b5, ak, b6, b7, b8 int32
	_, _ = bf, bX
	L = 0
	al = m.G1
	if al == 2 {
		goto j
	}
	h = l0
	O = L
k:
	as = m.G1
	if as == 2 {
		goto l
	}
	i = L
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	j = O
o:
	aB = m.G1
	P = 0
	if base.B2i32(aB == P)|base.B2i32(i == P) != 0 {
		goto p
	}
	f = j
q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	k = h
u:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	K = k
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(N)+4))
	h = aq
	O = ar
	goto k
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = o
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = l
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = n
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	m.StepsLeft = b
	return 0
l:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	i = ay
	goto m
n:
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	j = aA
	goto o
p:
	p = 0
	aC = m.G1
	if aC == 2 {
		goto A
	}
	c = j
	Q = p
	r = p
B:
	aK = m.G1
	if aK == 2 {
		goto C
	}
	s = p
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	u = Q
F:
	aU = m.G1
	T = 0
	if base.B2i32(aU == T)|base.B2i32(s == T) != 0 {
		goto G
	}
	e = u
H:
	aX = m.G1
	if aX != 0 {
		goto I
	}
	w = base.B2i32(e == 0)
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
L:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(s == 1) != 0 {
		goto M
	}
	V = e
N:
	W = V
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bd = m.G1
	if bd == 1 {
		l = h
		n = j
		o = 0
		goto a
	}
	f = y
	goto q
A:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aH
	Q = aJ
	r = aI
	goto B
f:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Y
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	y = 0
	goto b
C:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	s = aQ
	goto D
E:
	aS = base.B2i32(c == 0)
	if c == 0 {
		t = aS
		goto c
	}
	R = c & 3
	if R != 0 {
		t = R
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = base.B2i32(S&31 != 5)
	if S&31 != 5 {
		t = aT
		goto c
	}
	y = c
	goto b
c:
	u = t
	goto F
G:
	v = 0
	m.StepsLeft = b - 1
	aV = Fn10899(m, c, 3473, v, v)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		X = u
		Y = r
		Z = v
		goto f
	}
	e = aV
	goto H
I:
	w = r
	goto J
K:
	if w != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ&31 == 5 {
		W = e
		goto O
	}
g:
	goto L
M:
	m.StepsLeft = b - 1
	a1 = Fn7656(m, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	a2 = m.G1
	if a2 == U {
		X = e
		Y = w
		Z = U
		goto f
	}
	V = a1
	goto N
P:
	y = W
	goto b
r:
	z = 1
	m.StepsLeft = b - 1
	bf = Fn9583(m, f, 25343889, z)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == z {
		l = h
		n = f
		o = z
		goto a
	}
	goto s
t:
	bi = *(*int32)(unsafe.Add(a, uint32(h+16)))
	k = bi
	goto u
v:
	A = 0
	bk = m.G1
	if bk == 2 {
		goto Q
	}
	d = k
	aa = A
	C = A
R:
	bs = m.G1
	if bs == 2 {
		goto S
	}
	D = A
T:
	bz = m.G1
	if bz == 0 {
		goto U
	}
	F = aa
V:
	bC = m.G1
	ad = 0
	if base.B2i32(bC == ad)|base.B2i32(D == ad) != 0 {
		goto W
	}
	g = F
X:
	bF = m.G1
	if bF != 0 {
		goto Y
	}
	H = base.B2i32(g == 0)
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
ab:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(D == 1) != 0 {
		goto ac
	}
	af = g
ad:
	ag = af
ae:
	bL = m.G1
	if bL == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		l = k
		n = f
		o = 2
		goto a
	}
	K = J
	goto w
Q:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	br = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = bp
	aa = br
	C = bq
	goto R
h:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aj
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ai
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	J = 0
	goto d
S:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	D = by
	goto T
U:
	bA = base.B2i32(d == 0)
	if d == 0 {
		E = bA
		goto e
	}
	ab = d & 3
	if ab != 0 {
		E = ab
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = base.B2i32(ac&31 != 5)
	if ac&31 != 5 {
		E = bB
		goto e
	}
	J = d
	goto d
e:
	F = E
	goto V
W:
	G = 0
	m.StepsLeft = b - 1
	bD = Fn10899(m, d, 3473, G, G)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		ah = F
		ai = C
		aj = G
		goto h
	}
	g = bD
	goto X
Y:
	H = C
	goto Z
aa:
	if H != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if bH&31 == 5 {
		ag = g
		goto ae
	}
i:
	goto ab
ac:
	m.StepsLeft = b - 1
	bJ = Fn7656(m, d)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bK = m.G1
	if bK == ae {
		ah = g
		ai = H
		aj = ae
		goto h
	}
	af = bJ
	goto ad
af:
	J = ag
	goto d
x:
	m.StepsLeft = b - 1
	bX = Fn9677(m, f, K)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		l = K
		n = f
		o = 3
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return f
}
func Fn8801(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, v, w, x, y, z, e, A, B, C, D, E, F, b, n, o int32
	var p, q, r, G, H, I, J, K, L, N, s, O, P, Q, R, S int32
	var T, g, h, i, j, k, l, U, t, V, W, u, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	d = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	b = l0
	n = d
	o = d
	p = d
	q = d
	r = d
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	s = d
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	g = b
	h = n
	i = o
	j = p
	k = q
	l = r
f:
	U = m.G1
	t = 0
	if base.B2i32(U == t)|base.B2i32(s == t) != 0 {
		goto g
	}
	u = g
h:
	X = m.G1
	if X == 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = A
	n = F
	o = B
	p = C
	q = D
	r = E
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
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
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
	s = N
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	R = *(*int32)(unsafe.Add(a, uint32(b+16)))
	S = *(*int32)(unsafe.Add(a, uint32(b+20)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	g = T
	h = S
	i = b + 24
	j = P
	k = Q
	l = R
	goto f
g:
	m.StepsLeft = c - 1
	V = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, k, l, h)
	a = m.M
	c = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto j
	}
	u = V
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	m.StepsLeft = c
	return 2
}
func Fn8807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, I, J, K, L, N, e, O, P, Q, R, S, T, i, g, o int32
	var j, y, z, U, V, W, X, Y, Z, aa, A, ab, B, ac, ad, h int32
	var ae, af, ag, p, q, r, s, ah, C, D, ai, aj, ak, al, am, b int32
	var an, ao, ap, aq, ar, as, at, k, t, u, l, v, w, x, au, av int32
	var aw, ax, ay, az, aA, aB, E, aC, aD, F, aE, aF, aG, aH, aI, aJ int32
	var aK, c, aL, aM, aN, G, aO, H, aP, aQ, aR, aS, aT, aU, aV, f int32
	var aW, aX, aY int32
	n = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	i = l0
	g = l1
	o = l2
	j = l3
	y = n
	z = n
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	A = n
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	p = g
	q = j
	r = y
	s = z
g:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(A == C) != 0 {
		goto h
	}
	H = i
i:
	aP = m.G1
	if aP == 0 {
		goto j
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
	i = O
	g = P
	o = Q
	j = R
	y = T
	z = S
	goto c
k:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	m.StepsLeft = d
	return 0
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	A = aa
	goto e
f:
	B = g + 16
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ac&32 != 0 {
		goto l
	}
	h = B
m:
	ae = *(*int32)(unsafe.Add(a, uint32(g+12)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(j+4)))
	p = h + ae
	q = h + ag
	r = h + af
	s = h
	goto g
l:
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	h = ad
	goto m
h:
	D = 0
	ai = m.G1
	if ai == 2 {
		goto n
	}
	k = i
	t = s
	u = p
	l = r
	v = q
	w = o
	x = D
o:
	au = m.G1
	av = m.G1
	if av == 2 {
		goto p
	}
	E = D
q:
	if base.B2i32(au == 0)|base.B2i32(E == 0) != 0 {
		goto r
	}
	F = k
s:
	aE = m.G1
	if aE == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aO = m.G1
	if aO == 1 {
		goto k
	}
	H = G
	goto i
n:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = an
	t = ao
	u = ap
	l = aq
	v = ar
	w = as
	x = at
	goto o
u:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 28
	G = 0
	goto a
p:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	E = aB
	goto q
r:
	m.StepsLeft = d - 1
	aC = Fn9030(m, k, t, u, l, l, v, w, x)
	a = m.M
	d = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto u
	}
	F = aC
	goto s
t:
	G = F
	goto a
j:
	m.StepsLeft = d
	return H
}
func Fn8821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, H, I, J, K, L, d, N, O, P, Q, R, c, i, j, r int32
	var s, S, T, U, V, W, X, Y, k, Z, t, aa, ab, ac, u, l int32
	var n, ad, v, w, ae, af, ag, ah, ai, x, aj, ak, f, y, al, o int32
	var am, an, ao, ap, aq, ar, as, at, z, au, av, p, aw, A, ax, ay int32
	var q, az, aA, aB, aC, aD, aE, B, aF, aG, aH, C, aI, g, aJ, aK int32
	var D, aL, E, aM, F, G, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV int32
	h = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	c = l0
	i = l1
	j = l2
	r = h
	s = h
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	k = h
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	l = r
	n = s
i:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(k == v) != 0 {
		goto j
	}
	g = c
k:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	E = g
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = N
	i = R
	j = O
	r = P
	s = Q
	goto e
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = G
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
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
	k = Y
	goto g
h:
	t = c + 16
	aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ab&32 != 0 {
		goto o
	}
	u = t
p:
	l = u
	n = aa
	goto i
o:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ac
	goto p
j:
	w = 0
	ae = m.G1
	if ae == 2 {
		goto q
	}
	f = c
	y = w
r:
	al = m.G1
	if al != 0 {
		goto s
	}
	o = 0
t:
	am = m.G1
	an = m.G1
	if an == 2 {
		goto u
	}
	z = w
v:
	if base.B2i32(am == 0)|base.B2i32(z == 0) != 0 {
		goto w
	}
	p = f
x:
	aw = m.G1
	if aw == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		F = c
		G = 0
		goto a
	}
	g = C
	goto k
z:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	C = 0
	goto b
q:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 8
	ai = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = aj
	y = ak
	goto r
s:
	o = y
	goto t
u:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	z = at
	goto v
w:
	m.StepsLeft = b - 1
	au = Fn4608(m, f)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto z
	}
	p = au
	goto x
y:
	if p < 0 {
		q = o
		goto c
	}
	A = p & 16777215
	ax = *(*int32)(unsafe.Add(a, _consts[64]))
	if ax <= A {
		q = 0
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A<<4)+uint32(_consts[65])))
	q = ay
c:
	C = q
	goto b
l:
	m.StepsLeft = b - 1
	aK = Fn8819(m, l, n, g, i, j)
	a = m.M
	b = m.StepsLeft
	D = 1
	aL = m.G1
	if aL == D {
		F = g
		G = D
		goto a
	}
	E = aK
	goto m
n:
	m.StepsLeft = b
	return E
}
func Fn8869(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, v, w, x, y, h, z, A, c, i, B, C, D, E, F int32
	var G, H, j, I, k, l, d, J, g, n, K, L, o, N, e, O int32
	var p, q, P, Q, r, R, S, s, T, U, V, W, X, Y, t, Z int32
	var aa, ab int32
	f = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	i = f
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	j = f
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	l = f
	d = i
g:
	J = m.G1
	if J == 0 {
		goto h
	}
	e = c
i:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(j == p) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	r = e
m:
	R = m.G1
	if R == 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = z
	i = A
	goto c
o:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 8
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.B2i32(k&131072 == 0)
	d = k
	goto g
h:
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if g == 0 {
		goto a
	}
	n = g + 16
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if K&32 != 0 {
		goto p
	}
	o = n
q:
	if o != 0 {
		r = c
		goto m
	}
a:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	e = N
	goto i
p:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	o = L
	goto q
j:
	q = 0
	m.StepsLeft = b - 1
	Fn5083(m, e, 25221896, q)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto o
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(r+72)))
	s = 1
	m.StepsLeft = b
	return (S&7|(int32(uint32(d)>>13)&32|int32(uint32(d)>>12)&16))<<(uint(s)%32) | s
}
func Fn8876(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ac, ad, ae, af, ag, i, ah, ai, aj, ak, j, D, E, F, al int32
	var am, an, ao, ap, aq, ar, G, as, at, k, au, av, u, v, w, aw int32
	var H, x, ax, ay, az, aA, aB, e, aC, aD, aE, aF, aG, aH, y, l int32
	var n, o, I, J, aI, aJ, aK, aL, aM, aN, aO, z, aP, aQ, A, K int32
	var aR, aS, aT, p, q, B, aU, L, N, aV, aW, c, aX, aY, O, r int32
	var s, C, aZ, P, Q, R, a0, S, T, U, V, a1, W, a2, a3, X int32
	var Y, Z, aa, a4, a5, a6, a7, a8, a9, f, ba, bb, bc, ab, bd, d int32
	var be, bf, bg, bh, bi, bj, bk, t, bl, bm, bn int32
	var g int64
	h = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	j = l0
	D = h
	E = h
	F = h
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	G = h
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	u = D
	v = E
	w = F
i:
	aw = m.G1
	H = 0
	if base.B2i32(aw == H)|base.B2i32(G == H) != 0 {
		goto j
	}
	d = j
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = ah
	D = ak
	E = ai
	F = aj
	goto e
m:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = b
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	G = ar
	goto g
h:
	at = m.G0
	k = at - 16
	m.G0 = k
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = av
	v = 13
	w = k
	goto i
j:
	x = 0
	ax = m.G1
	if ax == 2 {
		goto n
	}
	y = u
	l = j
	n = v
	o = 52
	I = x
	J = x
o:
	aI = m.G1
	if aI == 2 {
		goto p
	}
	z = x
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	p = y
	q = I
	B = J
s:
	aU = m.G1
	L = 0
	if base.B2i32(aU == L)|base.B2i32(z == L) != 0 {
		goto t
	}
	c = p
u:
	aX = m.G1
	aY = m.G1
	if aY != 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if c&3 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 != 26 {
		goto a
	}
	if r&127002 == 53274 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r & -131078
	Q = r
	R = O
w:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	S = Q
	T = R
	U = base.B2i32(a0&64 == 0)
x:
	if U != 0 {
		goto y
	}
	V = 1
z:
	if V != 0 {
		goto A
	}
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bd = m.G1
	if bd == 1 {
		goto m
	}
	d = ab
	goto k
n:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = aC
	l = aH
	n = aD
	o = aE
	I = aF
	J = aG
	goto o
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	ab = 0
	goto b
p:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	z = aO
	goto q
r:
	aQ = m.G0
	A = aQ - 16
	m.G0 = A
	K = 12
	aR = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+K)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+328)))
	p = aT
	q = A
	B = A + K
	goto s
t:
	N = 1
	m.StepsLeft = b - 1
	aV = Fn5646(m, p, l, n, N, o, B)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == N {
		X = p
		Y = n
		Z = o
		aa = 0
		goto c
	}
	c = aV
	goto u
v:
	S = n
	T = o
	U = l
	goto x
a:
	s = int32(uint32(O-12) >> 2)
	C = 127
	aZ = base.B2i32(uint32(s) < uint32(C))
	if uint32(s) < uint32(C) {
		goto D
	}
	P = C
E:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = P<<19 | 1610612736
	Q = aZ
	R = s
	goto w
D:
	P = s
	goto E
y:
	V = aX
	goto z
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(z == 1) != 0 {
		goto F
	}
G:
	goto B
F:
	m.StepsLeft = b - 1
	Fn5647(m, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	a2 = m.G1
	if a2 == W {
		X = c
		Y = S
		Z = T
		aa = W
		goto c
	}
	goto G
C:
	m.G0 = q + 16
	ab = c
	goto b
l:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d+44))) = g
	*(*int64)(unsafe.Add(a, uint32(d+36))) = g
	*(*int64)(unsafe.Add(a, uint32(d+28))) = g
	*(*int64)(unsafe.Add(a, uint32(d+20))) = g
	*(*int64)(unsafe.Add(a, uint32(d+12))) = g
	m.G0 = w + 16
	m.StepsLeft = b
	return d
}
func Fn8929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, Y, j, Z, d, g, aa, k, ab, w, x, y, z, ac, A int32
	var B, ad, l, ae, af, C, D, n, h, o, E, F, G, p, H, I int32
	var J, q, e, K, L, N, ag, O, P, ah, r, ai, aj, Q, R, s int32
	var i, t, S, T, U, u, V, W, X, v int32
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	Y = *(*int32)(unsafe.Add(b, uint32(c)))
	switch Y - 4 {
	case 0:
		goto h
	case 1:
		r = 8
		goto b
	case 2:
		goto i
	case 3:
		goto j
	case 4, 5:
		goto k
	default:
		v = f
	}
e:
	m.StepsLeft = a
	return v
j:
	X = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if X != 0 {
		c = X
		goto d
	}
	v = f
	goto e
h:
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(c+5))))
	if aj&8 == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if 0 < Q {
		goto m
	}
	W = f
n:
	*(*int32)(unsafe.Add(b, uint32(c+8))) = W
	m.StepsLeft = a
	return 0
b:
	ai = *(*int32)(unsafe.Add(b, uint32(c+r)))
	c = ai
	goto d
i:
	L = 24
	N = 8
	ag = *(*int32)(unsafe.Add(b, uint32(c+N)))
	if ag != N {
		r = L
		goto b
	}
	O = c + 12
	P = *(*int32)(unsafe.Add(b, uint32(O)))
	if l2 < P {
		goto o
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1+P<<2)))
	*(*int32)(unsafe.Add(b, uint32(O))) = ah
	r = L
	goto b
k:
	j = c
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(j+4)))
	d = Z
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	aa = *(*int32)(unsafe.Add(b, uint32(d)))
	switch aa - 4 {
	case 0:
		goto q
	case 1:
		l = 8
		goto c
	case 2:
		goto r
	case 3:
		goto s
	case 4, 5:
		goto t
	default:
		q = g
	}
g:
	e = q
a:
	if e != 0 {
		v = e
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(j+8)))
	if K != 0 {
		j = K
		goto p
	}
	m.StepsLeft = a
	return 0
s:
	J = *(*int32)(unsafe.Add(b, uint32(d+8)))
	if J != 0 {
		d = J
		goto f
	}
	q = g
	goto g
q:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(d+5))))
	if af&8 == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(b, uint32(d+8)))
	if 0 < C {
		goto v
	}
	I = g
w:
	*(*int32)(unsafe.Add(b, uint32(d+8))) = I
	e = 0
	goto a
c:
	ae = *(*int32)(unsafe.Add(b, uint32(d+l)))
	d = ae
	goto f
r:
	y = 24
	z = 8
	ac = *(*int32)(unsafe.Add(b, uint32(d+z)))
	if ac != z {
		l = y
		goto c
	}
	A = d + 12
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	if l2 < B {
		goto x
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l1+B<<2)))
	*(*int32)(unsafe.Add(b, uint32(A))) = ad
	l = y
	goto c
t:
	k = d
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = *(*int32)(unsafe.Add(b, uint32(k+4)))
	m.StepsLeft = a - 1
	w = Fn8929(m, ab, l1, l2)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		q = w
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(k+8)))
	if x != 0 {
		k = x
		goto y
	}
	e = 0
	goto a
x:
	e = -208
	goto a
u:
	e = -209
	goto a
v:
	D = *(*int32)(unsafe.Add(b, uint32(d+36)))
	if D != 0 {
		goto z
	}
	n = d + 12
A:
	h = g
	o = n
	E = C
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(o)))
	if l2 < F {
		goto C
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1+F<<2)))
	if 0 < G {
		goto D
	}
	p = h
E:
	H = E - 1
	if H != 0 {
		h = p
		o = o + 4
		E = H
		goto B
	}
	I = p
	goto w
z:
	n = D
	goto A
C:
	e = -208
	goto a
D:
	*(*int32)(unsafe.Add(b, uint32(n+h<<2))) = G
	p = h + 1
	goto E
o:
	m.StepsLeft = a
	return -208
l:
	m.StepsLeft = a
	return -209
m:
	R = *(*int32)(unsafe.Add(b, uint32(c+36)))
	if R != 0 {
		goto F
	}
	s = c + 12
G:
	i = f
	t = s
	S = Q
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(t)))
	if l2 < T {
		goto I
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1+T<<2)))
	if 0 < U {
		goto J
	}
	u = i
K:
	V = S - 1
	if V != 0 {
		i = u
		t = t + 4
		S = V
		goto H
	}
	W = u
	goto n
F:
	s = R
	goto G
I:
	m.StepsLeft = a
	return -208
J:
	*(*int32)(unsafe.Add(b, uint32(s+i<<2))) = U
	u = i + 1
	goto K
}
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, L, N, O, P, g, Q, R, S, T, U, V, d, i, r int32
	var x, y, z, W, X, Y, Z, aa, ab, ac, A, ad, ae, s, af, t int32
	var n, u, ag, B, ah, ai, o, aj, j, c, ak, f, e, p, C, D int32
	var E, F, al, k, am, G, an, ao, v, H, ap, q, I, aq, ar, w int32
	var J, as, at, au, av, aw, ax, h, ay, az, aA int32
	l = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	d = l0
	i = l1
	r = l2
	x = l
	y = l
	z = l
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	A = l
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	t = x
	n = y
	u = z
i:
	ag = m.G1
	B = 0
	if base.B2i32(ag == B)|base.B2i32(A == B) != 0 {
		goto j
	}
	o = i
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 24
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = Q
	i = R
	r = S
	x = V
	y = T
	z = U
	goto e
m:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 24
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
	A = ac
	goto g
h:
	ae = m.G0
	s = ae - 16
	m.G0 = s
	af = *(*int32)(unsafe.Add(a, uint32(i+28)))
	t = af
	n = s
	u = s + 9
	goto i
j:
	m.StepsLeft = b - 1
	ah = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, u, i)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto m
	}
	o = ah
	goto k
l:
	if 0 <= o {
		goto n
	}
	J = o
o:
	m.G0 = n + 16
	m.StepsLeft = b
	return J
n:
	j = n + 9
	c = j + o - j
	if 0 < c {
		goto p
	}
q:
	w = 0
b:
	J = w
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	f = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = ak - f
	p = e + c
	C = *(*int32)(unsafe.Add(a, uint32(d+16)))
	D = 0
	if base.B2i32(p < 24)&base.B2i32(C <= D) == D {
		goto r
	}
	H = f + e
	if c != 0 {
		goto s
	}
t:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(ap)
c:
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ar + e + c
	goto q
a:
	I = q + e
	if c != 0 {
		goto u
	}
v:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(c+I))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(d+16))) = E
	*(*int32)(unsafe.Add(a, uint32(d+4))) = q
	goto c
r:
	E = p + 16
	if E <= C {
		goto w
	}
	if d+20 == f {
		goto x
	}
	G = p + 17
	if f != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	ao = Fn12755(m, G)
	a = m.M
	b = m.StepsLeft
	v = ao
z:
	if v != 0 {
		q = v
		goto a
	}
	w = -5
	goto b
w:
	F = f + e
	if c != 0 {
		goto A
	}
B:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(al)
	goto c
A:
	base.MemoryCopy(m, F, j, c)
	goto B
x:
	m.StepsLeft = b - 1
	k = Fn12755(m, p+17)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto C
	}
	if e <= 0 {
		q = k
		goto a
	}
	if e != 0 {
		goto D
	}
E:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(k+e))) = uint8(am)
	q = k
	goto a
C:
	w = -5
	goto b
D:
	base.MemoryCopy(m, k, f, e)
	goto E
y:
	m.StepsLeft = b - 1
	an = Fn12761(m, f, G)
	a = m.M
	b = m.StepsLeft
	v = an
	goto z
s:
	base.MemoryCopy(m, H, j, c)
	goto t
u:
	base.MemoryCopy(m, I, j, c)
	goto v
}
func Fn9091(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, k, r, e, B, g, f, i, s, t, u, v, C, h, D int32
	var w, E, F, l, x, G, j, y, H, I, n, d, z, J, o, K int32
	var A, p, L, N, O, P, Q, R int32
	m.StepsLeft = b - 1
	c = Fn12756(m, 44)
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
	F = Fn12755(m, w)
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
	h = Fn12755(m, i+17)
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
	E = Fn12761(m, g, w)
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
	Fn9050(m, K)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12758(m, d)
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
	Fn12758(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
z:
	Q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9050(m, Q)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	P = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12758(m, P)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	O = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn9050(m, O)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	N = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9050(m, N)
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
	Fn12758(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12758(m, p)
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
	Fn12758(m, o)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn9131(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ai, aj, ak, al, am, s, an, ao, ap, d, t, u, aq, ar, as int32
	var at, au, av, aw, g, ax, N, v, ay, az, aA, aB, aC, O, aD, aE int32
	var w, x, aF, aG, aH, aI, aJ, aK, aL, y, aM, P, aN, aO, e, aP int32
	var aQ, aR, Q, aS, R, aT, S, T, aU, aV, aW, aX, aY, aZ, U, a0 int32
	var a1, a2, V, a3, c, a4, a5, a6, h, i, a7, W, a8, a9, ba, bb int32
	var bc, j, bd, be, bf, bg, z, A, B, X, bh, bi, bj, bk, bl, bm int32
	var bn, Y, bo, bp, k, f, bq, Z, br, bs, bt, bu, bv, bw, bx, by int32
	var l, bz, bA, bB, aa, bC, bD, bE, bF, n, C, bG, D, bH, bI, bJ int32
	var bK, bL, o, bM, bN, bO, bP, p, E, ab, ac, bQ, bR, bS, bT, bU int32
	var bV, bW, ad, bX, bY, bZ, F, G, b0, ae, b1, b2, af, b3, b4, b5 int32
	var b6, b7, b8, b9, q, ca, cb, cc, ag, cd, ah, ce, cf, cg, H, I int32
	var J, K, ch, ci, cj, ck, cl, cm, L, cn, co, cp int32
	r = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	d = l0
	t = r
	u = r
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	g = r
i:
	ax = m.G1
	N = 0
	if base.B2i32(ax == N)|base.B2i32(g == N) != 0 {
		goto j
	}
	c = t
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	h = d
	i = u
m:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	n = h
	C = i
q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	ah = n
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = an
	t = ap
	u = ao
	goto g
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = K
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = J
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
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
	g = aw
	goto i
j:
	v = 0
	ay = m.G1
	if ay == 2 {
		goto u
	}
	w = v
	x = v
v:
	aF = m.G1
	if aF == 2 {
		goto w
	}
	y = v
x:
	aM = m.G1
	P = 0
	if base.B2i32(aM == P)|base.B2i32(y == P) != 0 {
		goto y
	}
	e = w
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
B:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(y == 1) != 0 {
		goto C
	}
	R = x
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a3 = m.G1
	if a3 == 1 {
		H = d
		I = t
		J = u
		K = 0
		goto a
	}
	c = V
	goto k
u:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	aE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	w = aD
	x = aE
	goto v
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = T
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = S
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = x
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	V = 0
	goto b
w:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	y = aL
	goto x
y:
	m.StepsLeft = b - 1
	aN = Fn5822(m, 12)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		S = w
		T = 0
		goto c
	}
	e = aN
	goto z
A:
	*(*int64)(unsafe.Add(a, uint32(e))) = 4398046511104
	goto B
C:
	m.StepsLeft = b - 1
	aR = Fn5822(m, 1024)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aS = m.G1
	if aS == Q {
		S = e
		T = Q
		goto c
	}
	R = aR
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	V = e
	goto b
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	h = a6
	i = a5
	goto m
n:
	W = 0
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	z = c
	A = i
	B = h
	X = W
G:
	bh = m.G1
	if bh == 2 {
		goto H
	}
	Y = W
I:
	bo = m.G1
	if bo == 0 {
		goto J
	}
	f = X
K:
	bq = m.G1
	Z = 0
	if base.B2i32(bq == Z)|base.B2i32(Y == Z) != 0 {
		goto L
	}
M:
	bs = m.G1
	if bs == 0 {
		goto N
	}
d:
	aa = 1
	bC = m.G1
	if bC == aa {
		H = h
		I = c
		J = i
		K = aa
		goto a
	}
	goto o
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	z = bd
	A = be
	B = bf
	X = bg
	goto G
O:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	goto d
H:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	Y = bn
	goto I
J:
	bp = m.G0
	k = bp - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	f = k
	goto K
L:
	m.StepsLeft = b - 1
	Fn11980(m, z, A, B, f)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto O
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn11659(m, f)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 16
	goto d
p:
	bE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	n = bE
	C = bF
	goto q
r:
	D = 0
	bH = m.G1
	if bH == 2 {
		goto P
	}
	p = n
	E = C
	ab = D
	ac = D
Q:
	bQ = m.G1
	if bQ == 2 {
		goto R
	}
	ad = D
S:
	bX = m.G1
	if bX == 0 {
		goto T
	}
	F = ab
	G = ac
U:
	b0 = m.G1
	ae = 0
	if base.B2i32(b0 == ae)|base.B2i32(ad == ae) != 0 {
		goto V
	}
	af = p
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		H = n
		I = c
		J = C
		K = 2
		goto a
	}
	ah = ag
	goto s
P:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = bM
	E = bN
	ab = bP
	ac = bO
	goto Q
Y:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	ag = 0
	goto e
R:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ad = bW
	goto S
T:
	bY = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	bZ = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	F = bY
	G = bZ
	goto U
V:
	m.StepsLeft = b - 1
	b1 = Fn9538(m, F, p, E, G)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto Y
	}
	af = b1
	goto W
X:
	ag = af
	goto e
t:
	cf = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cg = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn5847(m, cf, cg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, c, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ah
}
func Fn9134(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ag, ah, ai, aj, ak, q, al, am, an, c, r, F, ao, ap, aq int32
	var ar, as, at, au, d, av, aw, e, ax, G, ay, H, I, az, aA, aB int32
	var aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, aL, aM, aN, J, K, aO int32
	var aP, L, aQ, aR, aS, aT, aU, aV, N, aW, aX, aY, aZ, a0, O, a1 int32
	var s, a2, f, a3, t, a4, a5, a6, a7, a8, P, a9, ba, i, Q, bb int32
	var bc, bd, be, bf, bg, bh, R, bi, bj, u, bk, S, v, bl, bm, T int32
	var bn, bo, bp, bq, br, bs, bt, U, bu, bv, bw, V, W, bx, j, by int32
	var X, bz, bA, bB, bC, bD, w, bE, bF, bG, x, g, y, bH, bI, bJ int32
	var bK, bL, bM, bN, z, bO, bP, k, bQ, Y, Z, bR, bS, l, bT, bU int32
	var A, bV, bW, aa, bX, ab, bY, ac, ad, ae, bZ, b0, b1, b2, b3, b4 int32
	var B, b5, b6, b7, af, b8, C, b9, ca, cb, n, o, p, cc, cd, ce int32
	var cf, cg, ch, D, ci, cj, ck int32
	_ = ca
	E = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	c = l0
	r = l1
	F = E
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	d = E
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	e = F
l:
	ax = m.G1
	if e != 0 {
		goto m
	}
	G = 1
n:
	if G != 0 {
		goto o
	}
	f = e
p:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
	j = c
r:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	C = j
t:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
b:
	m.StepsLeft = b
	return
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = al
	r = an
	F = am
	goto h
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = p
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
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
	d = au
	goto j
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	e = aw
	goto l
m:
	G = ax
	goto n
o:
	ay = m.G1
	H = 0
	if base.B2i32(ay == H)|base.B2i32(d == H) != 0 {
		goto v
	}
	s = e
w:
	a2 = m.G1
	if a2 == 0 {
		goto x
	}
y:
	f = s
	goto p
v:
	I = 0
	az = m.G1
	if az == 2 {
		goto z
	}
	h = I
A:
	aG = m.G1
	aH = m.G1
	if aH == 2 {
		goto B
	}
	J = I
C:
	if base.B2i32(aG == 0)|base.B2i32(J == 0) != 0 {
		goto D
	}
	L = h
E:
	aQ = m.G1
	if aQ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		n = c
		o = e
		p = 0
		goto a
	}
	s = O
	goto w
z:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = aF
	goto A
G:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + N
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = h
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + N
	O = 0
	goto c
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	J = aN
	goto C
D:
	K = 0
	m.StepsLeft = b - 1
	aO = Fn4011(m, K, h)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto G
	}
	L = aO
	goto E
F:
	O = L
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto y
q:
	t = 0
	a4 = m.G1
	if a4 == 2 {
		goto H
	}
	i = t
	Q = t
I:
	bb = m.G1
	if bb == 2 {
		goto J
	}
	R = t
K:
	bi = m.G1
	if bi == 0 {
		goto L
	}
	u = Q
M:
	bk = m.G1
	S = 0
	if base.B2i32(bk == S)|base.B2i32(R == S) != 0 {
		goto N
	}
	T = i
O:
	bn = m.G1
	if bn == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 1
	bx = m.G1
	if bx == W {
		n = c
		o = f
		p = W
		goto a
	}
	j = V
	goto r
H:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = a9
	Q = ba
	goto I
Q:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = v
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(U))) = i
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = u
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	V = 0
	goto d
J:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	R = bh
	goto K
L:
	m.StepsLeft = b - 1
	bj = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	u = bj
	goto M
N:
	v = 0
	m.StepsLeft = b - 1
	bl = Fn9538(m, v, v, i, u)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto Q
	}
	T = bl
	goto O
P:
	V = T
	goto d
s:
	X = 0
	bz = m.G1
	if bz == 2 {
		goto R
	}
	x = j
	g = r
	y = X
S:
	bH = m.G1
	if bH == 2 {
		goto T
	}
	z = X
U:
	bO = m.G1
	if bO == 0 {
		goto V
	}
	k = x
W:
	bQ = m.G1
	Y = 0
	if base.B2i32(bQ == Y)|base.B2i32(z == Y) != 0 {
		goto X
	}
Y:
	bS = m.G1
	if bS == 0 {
		goto Z
	}
	l = k
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	A = y
ac:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(z == 1) != 0 {
		goto ad
	}
	ab = l
ae:
	bY = m.G1
	if bY == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		n = j
		o = f
		p = 2
		goto a
	}
	C = af
	goto t
R:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = bE
	g = bF
	y = bG
	goto S
f:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ae
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ac
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ad
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	af = 0
	goto e
T:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	z = bN
	goto U
V:
	if g != 0 {
		l = x
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, _consts[34]))
	k = bP
	goto W
X:
	Z = 0
	m.StepsLeft = b - 1
	Fn5083(m, k, 25235598, Z)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ac = k
		ad = y
		ae = Z
		goto f
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	bU = Fn12742(m, g)
	a = m.M
	b = m.StepsLeft
	A = bU
	goto ac
ad:
	m.StepsLeft = b - 1
	bW = Fn9583(m, l, g, A)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bX = m.G1
	if bX == aa {
		ac = l
		ad = A
		ae = aa
		goto f
	}
	ab = bW
	goto ae
af:
	af = ab
	goto e
u:
	m.StepsLeft = b - 1
	ca = Fn4031(m, f, C)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		n = C
		o = f
		p = 3
		goto a
	}
	goto b
	goto b
}
func Fn9177(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, y, z, A, B, f, C, D, E, F, c, l, n, o, G int32
	var H, I, J, K, L, N, i, O, P, Q, R, g, j, k, S, p int32
	var T, U, d, V, W, X, q, r, Y, Z, s, aa, t, u, ab, v int32
	var w, ac, ad, ae, af, ag, ah, h, ai, aj, ak int32
	e = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	c = l0
	l = e
	n = e
	o = e
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	i = e
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	g = l
	j = n
	k = o
g:
	S = m.G1
	p = 0
	if base.B2i32(S == p)|base.B2i32(i == p) != 0 {
		goto h
	}
	d = g
i:
	V = m.G1
	W = m.G1
	if W != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+28)))
	q = base.B2i32(X == 0)
k:
	if q != 0 {
		goto l
	}
	r = 1
m:
	if r != 0 {
		goto n
	}
	u = d
o:
	ab = m.G1
	if ab == 0 {
		goto p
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
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = C
	l = F
	n = D
	o = E
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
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
	i = N
	goto e
f:
	P = *(*int32)(unsafe.Add(a, uint32(c+32)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+36)))
	R = *(*int32)(unsafe.Add(a, uint32(c+24)))
	g = R
	j = P
	k = Q
	goto g
h:
	m.StepsLeft = b - 1
	T = Fn9178(m, g, j, k)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		v = g
		w = 0
		goto a
	}
	d = T
	goto i
j:
	q = c
	goto k
l:
	r = V
	goto m
n:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	t = d
r:
	u = t
	goto o
q:
	m.StepsLeft = b - 1
	Z = Fn9175(m, d)
	a = m.M
	b = m.StepsLeft
	s = 1
	aa = m.G1
	if aa == s {
		v = d
		w = s
		goto a
	}
	t = Z
	goto r
p:
	m.StepsLeft = b
	return u
}
func Fn9209(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, U, V, W, X, Y, o, Z, aa, ab, c, C, p, ac, ad, ae int32
	var af, ag, ah, ai, q, aj, ak, d, al, D, r, am, an, ao, ap, aq int32
	var e, ar, as, at, au, f, s, t, u, av, aw, ax, ay, az, aA, aB int32
	var aC, E, F, aD, aE, G, aF, aG, aH, aI, aJ, aK, aL, g, aM, aN int32
	var aO, H, aP, h, aQ, v, aR, aS, i, aT, w, aU, aV, aW, aX, aY int32
	var j, aZ, a0, a1, a2, k, x, y, z, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, I, J, bb, bc, K, bd, be, bf, bg, bh, bi, bj, l, bk, bl int32
	var bm, L, N, bn, A, O, bo, P, Q, bp, R, S, T, bq, br, bs int32
	var bt, bu, bv, B, bw, bx, by int32
	n = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	c = l0
	C = n
	p = n
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	q = n
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	d = C
i:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(q == D) != 0 {
		goto j
	}
	h = d
k:
	aQ = m.G1
	if aQ != 0 {
		goto l
	}
	v = base.B2i32(h != 10)
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	i = h
o:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	A = c
q:
	if A == 10 {
		goto r
	}
	O = A
s:
	bo = m.G1
	if bo != 0 {
		goto t
	}
	P = O
u:
	Q = P
v:
	bp = m.G1
	if bp == 0 {
		goto w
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
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = Z
	C = ab
	p = aa
	goto e
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = T
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = S
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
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
	q = ai
	goto g
h:
	ak = *(*int32)(unsafe.Add(a, _consts[66]))
	d = ak
	goto i
j:
	r = 0
	am = m.G1
	if am == 2 {
		goto x
	}
	f = c
	s = d
	t = r
	u = r
y:
	av = m.G1
	aw = m.G1
	if aw == 2 {
		goto z
	}
	E = r
A:
	if base.B2i32(av == 0)|base.B2i32(E == 0) != 0 {
		goto B
	}
	G = f
C:
	aF = m.G1
	if aF == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		R = d
		S = p
		T = 0
		goto a
	}
	h = H
	goto k
x:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = ar
	s = as
	t = at
	u = au
	goto y
E:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = F
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
	H = 0
	goto b
z:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	E = aC
	goto A
B:
	F = 0
	m.StepsLeft = b - 1
	aD = Fn10914(m, f, s, t, u, 10, F)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto E
	}
	G = aD
	goto C
D:
	H = G
	goto b
l:
	v = p
	goto m
n:
	if v != 0 {
		Q = h
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, _consts[67]))
	i = aS
	goto o
p:
	w = 0
	aU = m.G1
	if aU == 2 {
		goto F
	}
	k = c
	x = i
	y = w
	z = w
G:
	a3 = m.G1
	a4 = m.G1
	if a4 == 2 {
		goto H
	}
	I = w
I:
	if base.B2i32(a3 == 0)|base.B2i32(I == 0) != 0 {
		goto J
	}
	K = k
K:
	bd = m.G1
	if bd == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = 1
	bn = m.G1
	if bn == N {
		R = i
		S = v
		T = N
		goto a
	}
	A = L
	goto q
F:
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
	x = a0
	y = a1
	z = a2
	goto G
M:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = J
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	L = 0
	goto c
H:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	I = ba
	goto I
J:
	J = 0
	m.StepsLeft = b - 1
	bb = Fn10914(m, k, x, y, z, 10, J)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto M
	}
	K = bb
	goto K
L:
	L = K
	goto c
r:
	O = 2
	goto s
t:
	P = i
	goto u
w:
	m.StepsLeft = b
	return Q
}
func Fn9220(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, h, U, V, W, X, i, r, s, t, Y int32
	var Z, aa, ab, ac, ad, ae, u, af, ag, v, w, x, y, ah, z, A int32
	var B, ai, aj, ak, k, C, l, d, e, D, E, n, al, F, G, am int32
	var an, ao, ap, aq, ar, as, H, at, au, av, aw, ax, ay, az, I, aA int32
	var aB, g, J, aC, c, aD, K, aE, aF, L, aG, o, p, q, aH, N int32
	var aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	i = l0
	r = f
	s = f
	t = f
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	u = f
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	x = 16
	y = w + x
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(i+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+44)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+v)))
	if ai == aj {
		goto j
	}
	k = z
k:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	l = ah
	d = C
	e = k
	D = base.B2i32(k == C)
l:
	if D != 0 {
		goto m
	}
	E = 1
n:
	n = 0
	al = m.G1
	if base.B2i32(al == n)|base.B2i32(u == n) != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = U
	r = X
	s = V
	t = W
	goto f
t:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	u = ae
	goto h
i:
	l = r
	d = s
	e = t
	D = f
	goto l
j:
	ak = *(*int32)(unsafe.Add(a, uint32(B+48)))
	k = ak
	goto k
m:
	E = af
	goto n
o:
	F = E
	goto p
q:
	G = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	H = G
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	I = G
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	q = H
z:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(I == N) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
a:
	aU = m.G1
	if aU == 1 {
		goto t
	}
	goto r
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = as
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + O
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = az
	goto x
y:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		q = g
		goto z
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	J = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC != 0 {
		p = J
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if aD != K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+188)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aE != aF {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, K)
	a = m.M
	b = m.StepsLeft
d:
	L = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(p) {
		J = p
		goto E
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn5113(m, 25173319, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return l
}
func Fn9238(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, v, w, x, y, z, d, A, B, C, D, E, b, n, o, p int32
	var q, F, G, H, I, J, K, L, r, N, O, P, Q, R, S, g int32
	var h, i, j, k, T, s, U, V, t, W, X, Y, Z, aa, ab, ac int32
	var e, ad, ae, af int32
	var ag, u, ah, l int64
	f = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	b = l0
	n = f
	o = f
	p = f
	u = 0
	q = f
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	r = f
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	g = b
	h = n
	i = o
	j = p
	l = u
	k = q
f:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(r == s) != 0 {
		goto g
	}
	t = g
h:
	W = m.G1
	if W == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = A
	n = E
	o = B
	p = C
	u = ag
	q = D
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
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 28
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
	r = L
	goto d
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = *(*int64)(unsafe.Add(a, uint32(b+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	R = *(*int32)(unsafe.Add(a, uint32(b+24)))
	S = *(*int32)(unsafe.Add(a, uint32(b+28)))
	g = S
	h = R
	i = O
	j = P
	l = ah
	k = Q
	goto f
g:
	m.StepsLeft = c - 1
	U = Fn9227(m, i, j, l, k, h, g)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto j
	}
	t = U
	goto h
i:
	m.StepsLeft = c
	return t
}
func Fn9240(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, v, w, x, y, z, d, A, B, C, D, E, b, n, o, p int32
	var q, F, G, H, I, J, K, L, r, N, O, P, Q, R, S, g int32
	var h, i, j, k, T, s, U, V, t, W, X, Y, Z, aa, ab, ac int32
	var e, ad, ae, af int32
	var ag, u, ah, l int64
	f = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	b = l0
	n = f
	o = f
	p = f
	u = 0
	q = f
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	r = f
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	g = b
	h = n
	i = o
	j = p
	l = u
	k = q
f:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(r == s) != 0 {
		goto g
	}
	t = g
h:
	W = m.G1
	if W == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = A
	n = E
	o = B
	p = C
	u = ag
	q = D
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
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 28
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
	r = L
	goto d
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = *(*int64)(unsafe.Add(a, uint32(b+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	R = *(*int32)(unsafe.Add(a, uint32(b+24)))
	S = *(*int32)(unsafe.Add(a, uint32(b+28)))
	g = S
	h = R
	i = O
	j = P
	l = ah
	k = Q
	goto f
g:
	m.StepsLeft = c - 1
	U = Fn9231(m, i, j, l, k, h, g)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto j
	}
	t = U
	goto h
i:
	m.StepsLeft = c
	return t
}
func Fn9328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, n, y, z, e, c, A, B, C, D, E, F int32
	var G, f, H, o, I, J, i, K, d, L, N, g, j, p, q, O int32
	var r, P, Q, h, R, S, T, k, l, U, V, W, X, Y, Z, s int32
	var aa, ab, ac int32
	t = m.G1
	if t == 2 {
		goto c
	}
	e = l0
	c = l1
d:
	A = m.G1
	if A == 2 {
		goto e
	}
	f = 0
f:
	H = m.G1
	o = 0
	if base.B2i32(H == o)|base.B2i32(f == o) != 0 {
		goto g
	}
	i = e
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	d = i
j:
	L = m.G1
	N = m.G1
	if N != 0 {
		goto k
	}
	if d != 0 {
		h = d
		goto a
	}
	if c&3 != 0 {
		h = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g&2048 != 0 {
		h = g
		goto a
	}
	j = g
	p = base.B2i32(g&16415 != 16389)
l:
	if p != 0 {
		goto m
	}
	q = 1
n:
	if q != 0 {
		goto o
	}
p:
	Q = m.G1
	if Q == 0 {
		goto q
	}
	h = j
a:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
s:
	T = m.G1
	if T == 0 {
		goto t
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
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = y
	c = z
	goto d
b:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = l
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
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
	f = G
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn11098(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		k = e
		l = 0
		goto b
	}
	i = I
	goto h
i:
	if i&-3 != 0 {
		d = base.B2i32(c == 0)
		goto j
	}
	m.StepsLeft = b
	return 0
k:
	j = d
	p = d
	goto l
m:
	q = L
	goto n
o:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	goto p
u:
	m.StepsLeft = b - 1
	Fn9582(m, c)
	a = m.M
	b = m.StepsLeft
	r = 1
	P = m.G1
	if P == r {
		k = j
		l = r
		goto b
	}
	goto v
q:
	m.StepsLeft = b
	return 2
r:
	m.StepsLeft = b - 1
	Fn5227(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		k = h
		l = 2
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aj, ak, al, am, an, z, ao, ap, aq, j, p, A, ar, as, at int32
	var au, av, aw, ax, q, ay, az, aA, T, aB, r, s, U, V, aC, W int32
	var aD, aE, B, aF, C, aG, D, aH, E, aI, aJ, aK, aL, aM, F, aN int32
	var aO, aP, t, u, k, aQ, aR, aS, aT, aU, aV, aW, d, aX, X, G int32
	var aY, aZ, v, a0, a1, Y, a2, c, a3, a4, l, a5, Z, a6, a7, a8 int32
	var aa, i, a9, ba, H, bb, ab, ac, w, bc, bd, be, x, bf, n, I int32
	var bg, bh, bi, o, bj, bk, J, bl, bm, bn, K, bo, ad, ae, af, bp int32
	var bq, br, ag, y, bs, e, f, g, h, bt, bu, bv, bw, bx, by, L int32
	var bz, bA, bB, ah, ai, bC, N, bD, bE, bF, bG, O, P, Q, bH, bI int32
	var bJ, bK, bL, bM, R, bN, bO, bP int32
	_ = bE
	S = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	j = l0
	p = l1
	A = S
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	q = S
h:
	ay = m.G1
	az = m.G1
	if az != 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	T = p + 4
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	r = T
	s = aA
	U = base.B2i32(aB != 6)
j:
	if U != 0 {
		goto k
	}
	V = 1
l:
	if V != 0 {
		goto m
	}
	C = r
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
p:
	D = C
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	N = j
s:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
u:
	bG = m.G1
	if bG == 0 {
		goto v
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
	j = ao
	p = aq
	A = ap
	goto f
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = Q
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = s
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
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
	q = ax
	goto h
i:
	r = p
	s = A
	U = A
	goto j
k:
	V = ay
	goto l
m:
	aC = m.G1
	W = 0
	if base.B2i32(aC == W)|base.B2i32(q == W) != 0 {
		goto w
	}
	B = r
x:
	aF = m.G1
	if aF == 0 {
		D = B
		goto q
	}
	C = B
	goto n
w:
	m.StepsLeft = b - 1
	aD = Fn9671(m, s, 25385095)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		O = j
		P = r
		Q = 0
		goto b
	}
	B = aD
	goto x
o:
	*(*int32)(unsafe.Add(a, uint32(C))) = 6
	goto p
r:
	E = 0
	aI = m.G1
	if aI == 2 {
		goto y
	}
	t = j
	u = E
	k = E
z:
	aQ = m.G1
	if aQ == 2 {
		goto A
	}
	d = E
B:
	aX = m.G1
	X = 0
	if base.B2i32(aX == X)|base.B2i32(d == X) != 0 {
		goto C
	}
	v = t
D:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	c = v
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	l = u
H:
	a5 = m.G1
	if l != 0 {
		goto I
	}
	Z = 1
J:
	if Z != 0 {
		goto K
	}
	i = l
L:
	a9 = m.G1
	if a9 == 0 {
		goto M
	}
	H = k
N:
	bb = m.G1
	if bb|H == 0 {
		goto O
	}
	w = H
P:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	x = i
R:
	bf = m.G1
	if bf == 0 {
		goto S
	}
	n = x
	I = w
T:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
	o = I
V:
	bj = m.G1
	if bj == 0 {
		goto W
	}
	J = n
X:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	K = J
Z:
	bo = m.G1
	if K != 0 {
		goto aa
	}
	ad = 1
ab:
	if ad == 0 {
		y = c
		goto c
	}
	ae = K
	af = o
ac:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
	ag = c
ae:
	y = ag
c:
	bs = m.G1
	if bs == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = 1
	bC = m.G1
	if bC == ai {
		O = j
		P = D
		Q = ai
		goto b
	}
	N = ah
	goto s
y:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	aO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	t = aN
	u = aP
	k = aO
	goto z
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = h
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	ah = 0
	goto d
A:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	d = aW
	goto B
C:
	G = 0
	m.StepsLeft = b - 1
	aY = Fn11018(m, t, 2865, G, G)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		e = t
		f = u
		g = k
		h = G
		goto a
	}
	v = aY
	goto D
E:
	m.StepsLeft = b - 1
	a1 = Fn9611(m, v)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a2 = m.G1
	if a2 == Y {
		e = v
		f = u
		g = k
		h = Y
		goto a
	}
	c = a1
	goto F
G:
	m.StepsLeft = b - 1
	a4 = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	l = a4
	goto H
I:
	Z = a5
	goto J
K:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(d == 2) != 0 {
		goto ag
	}
	aa = l
ah:
	i = aa
	goto L
ag:
	m.StepsLeft = b - 1
	a7 = Fn4666(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		e = c
		f = l
		g = k
		h = 2
		goto a
	}
	aa = a7
	goto ah
M:
	ba = *(*int32)(unsafe.Add(a, uint32(i+12)))
	H = base.B2i32(ba != 1)
	goto N
O:
	m.StepsLeft = b - 1
	ab = Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	ac = base.B2i32(ab == 0)
	if ab == 0 {
		n = i
		I = ac
		goto T
	}
	w = ac
	goto P
Q:
	m.StepsLeft = b - 1
	bd = Fn9559(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = c
		f = i
		g = w
		h = 3
		goto a
	}
	x = bd
	goto R
S:
	if x == 0 {
		ae = x
		af = w
		goto ac
	}
	y = c
	goto c
U:
	m.StepsLeft = b - 1
	bh = Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		e = c
		f = n
		g = I
		h = 4
		goto a
	}
	o = bh
	goto V
W:
	bk = base.B2i32(n == o)
	if n == o {
		y = c
		goto c
	}
	J = bk
	goto X
Y:
	m.StepsLeft = b - 1
	bm = Fn9559(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		e = c
		f = J
		g = o
		h = 5
		goto a
	}
	K = bm
	goto Z
aa:
	ad = bo
	goto ab
ad:
	m.StepsLeft = b - 1
	bq = Fn9705(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		e = c
		f = ae
		g = af
		h = 6
		goto a
	}
	ag = bq
	goto ae
af:
	ah = y
	goto d
t:
	m.StepsLeft = b - 1
	bE = Fn9672(m, s, N)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		O = N
		P = D
		Q = 2
		goto b
	}
	goto u
v:
	m.StepsLeft = b
	return 0
}
func Fn9357(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, z, A, B, C, D, c, E, F, G, H, I, J, i, j, p int32
	var q, r, s, K, L, N, O, P, Q, R, t, S, k, T, u, f int32
	var l, v, g, U, w, x, h, V, W, n, X, y, Y, Z, o, aa int32
	var ab, ac, ad, ae, af, ag, d, ah, ai, aj int32
	e = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	i = l0
	j = l1
	p = e
	q = e
	r = e
	s = e
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	t = e
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	f = p
	l = q
	v = r
	g = s
g:
	U = m.G1
	if l != 0 {
		goto h
	}
	w = 1
i:
	if w != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 24
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = E
	j = F
	p = J
	q = G
	r = H
	s = I
	goto c
l:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 24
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
	t = R
	goto e
f:
	k = *(*int32)(unsafe.Add(a, _consts[68]))
	T = *(*int32)(unsafe.Add(a, _consts[69]))
	u = k + T&524287*20
	f = u
	l = base.B2i32(uint32(u) <= uint32(k))
	v = 0
	g = k
	goto g
h:
	w = U
	goto i
j:
	x = l
	h = v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = m.G1
	if V == 0 {
		goto n
	}
	n = x
o:
	X = m.G1
	y = 0
	if base.B2i32(X == y)|base.B2i32(t == y) != 0 {
		goto p
	}
q:
	Z = m.G1
	if Z == 0 {
		goto r
	}
a:
	goto k
n:
	W = base.I32_div_s(h, int32(20))
	n = W
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, n, j)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto l
	}
	goto q
r:
	o = h + 20
	aa = base.B2i32(uint32(g+o) < uint32(f))
	if uint32(g+o) < uint32(f) {
		x = aa
		h = o
		goto m
	}
	goto a
	goto a
}
func Fn9395(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, h, U, V, W, X, i, r, s, t, Y int32
	var Z, aa, ab, ac, ad, ae, u, af, ag, v, w, x, y, ah, z, A int32
	var B, ai, aj, ak, k, C, l, d, e, D, E, n, al, F, G, am int32
	var an, ao, ap, aq, ar, as, H, at, au, av, aw, ax, ay, az, I, aA int32
	var aB, g, J, aC, c, aD, K, aE, aF, L, aG, o, p, q, aH, N int32
	var aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	i = l0
	r = f
	s = f
	t = f
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	u = f
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	x = 16
	y = w + x
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(i+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+44)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+v)))
	if ai == aj {
		goto j
	}
	k = z
k:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	l = ah
	d = C
	e = k
	D = base.B2i32(k == C)
l:
	if D != 0 {
		goto m
	}
	E = 1
n:
	n = 0
	al = m.G1
	if base.B2i32(al == n)|base.B2i32(u == n) != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = U
	r = X
	s = V
	t = W
	goto f
t:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	u = ae
	goto h
i:
	l = r
	d = s
	e = t
	D = f
	goto l
j:
	ak = *(*int32)(unsafe.Add(a, uint32(B+48)))
	k = ak
	goto k
m:
	E = af
	goto n
o:
	F = E
	goto p
q:
	G = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	H = G
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	I = G
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	q = H
z:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(I == N) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
a:
	aU = m.G1
	if aU == 1 {
		goto t
	}
	goto r
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = as
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + O
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = az
	goto x
y:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		q = g
		goto z
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	J = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC != 0 {
		p = J
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if aD != K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+188)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aE != aF {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, K)
	a = m.M
	b = m.StepsLeft
d:
	L = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(p) {
		J = p
		goto E
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn5113(m, 25173319, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return l
}
func Fn9402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, W, X, Y, Z, aa, o, ab, ac, ad, C, c, p, ae, af, ag int32
	var ah, ai, aj, ak, q, al, f, am, an, D, ao, ap, E, d, aq, g int32
	var r, ar, as, h, at, i, au, av, aw, ax, ay, j, az, aA, aB, aC int32
	var k, s, t, u, aD, aE, aF, aG, aH, aI, aJ, v, aK, aL, l, aM int32
	var F, G, aN, aO, e, aP, aQ, aR, aS, w, x, y, aT, aU, H, aV int32
	var I, aW, J, K, L, N, O, aX, aY, aZ, a0, a1, a2, n, a3, a4 int32
	var a5, P, Q, a6, R, z, a7, S, T, U, V, a8, a9, ba, bb, bc int32
	var bd, A, be, bf, bg int32
	B = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	C = l0
	c = l1
	p = B
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	q = B
h:
	al = m.G1
	if al != 0 {
		goto i
	}
	f = base.B2i32(c&1 == 0)
j:
	am = m.G1
	if f|am != 0 {
		goto k
	}
	d = c >> 1
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	g = f
	r = p
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	h = g
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
	R = h
r:
	z = R
a:
	a7 = m.G1
	if a7 == 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	C = ab
	c = ad
	p = ac
	goto f
b:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = V
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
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
	q = ak
	goto h
i:
	f = C
	goto j
k:
	an = m.G1
	D = 0
	if base.B2i32(an == D)|base.B2i32(q == D) != 0 {
		goto t
	}
	E = c
u:
	d = E
	goto l
t:
	m.StepsLeft = b - 1
	ao = Fn7468(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		S = f
		T = c
		U = p
		V = 0
		goto b
	}
	E = ao
	goto u
m:
	g = 2
	r = base.B2i32(31 < uint32(d))
	goto n
o:
	if r != 0 {
		z = g
		goto a
	}
	if int32(base.Ui32(int32(-65537))>>(uint(d)%32))&1 == 0 {
		z = g
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[70])))
	h = as
	goto p
q:
	i = 0
	au = m.G1
	if au == 2 {
		goto v
	}
	k = h
	s = i
	t = i
	u = i
w:
	aD = m.G1
	if aD == 2 {
		goto x
	}
	v = i
y:
	aK = m.G1
	if aK == 0 {
		goto z
	}
	l = k
A:
	aM = m.G1
	F = 0
	if base.B2i32(aM == F)|base.B2i32(v == F) != 0 {
		goto B
	}
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	e = l
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	w = s
	x = t
	y = u
G:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(v == 1) != 0 {
		goto H
	}
	I = e
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = 1
	a6 = m.G1
	if a6 == Q {
		S = h
		T = d
		U = r
		V = Q
		goto b
	}
	R = P
	goto r
v:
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
	k = az
	s = aC
	t = aA
	u = aB
	goto w
d:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = O
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	P = 0
	goto c
x:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	v = aJ
	goto y
z:
	if k != 0 {
		e = k
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, _consts[34]))
	l = aL
	goto A
B:
	G = 0
	m.StepsLeft = b - 1
	Fn5083(m, l, 25235598, G)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		J = l
		K = s
		L = t
		N = u
		O = G
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aQ = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	aR = Fn12742(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	w = aR
	x = aS
	y = aQ
	goto G
H:
	m.StepsLeft = b - 1
	aU = Fn9538(m, y, e, w, x)
	a = m.M
	b = m.StepsLeft
	H = 1
	aV = m.G1
	if aV == H {
		J = e
		K = w
		L = x
		N = y
		O = H
		goto d
	}
	I = aU
	goto I
J:
	P = I
	goto c
s:
	m.StepsLeft = b
	return z
}
func Fn9529(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, G, H, I, J, f, K, L, N, c, q, r, O, P, Q int32
	var R, S, T, U, g, V, W, s, h, t, i, j, X, Y, u, v int32
	var k, w, x, l, Z, y, aa, ab, e, ac, z, A, ad, ae, n, af int32
	var B, o, ag, C, ah, D, E, ai, aj, ak, al, am, an, p, ao, ap int32
	var aq int32
	d = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	c = l0
	q = d
	r = d
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	g = d
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	h = q
	t = d
	i = r
	j = d
i:
	X = m.G1
	Y = m.G1
	if Y != 0 {
		goto j
	}
	if t != 0 {
		o = h
		goto k
	}
	u = 127
	v = int32(uint32(j)>>22) & u
	k = v
	w = base.B2i32(v != u)
l:
	if w != 0 {
		goto m
	}
	x = 1
n:
	l = 0
	Z = m.G1
	if base.B2i32(Z == l)|base.B2i32(g == l) != 0 {
		goto o
	}
	y = l
p:
	if y != 0 {
		goto q
	}
	e = k
r:
	ac = m.G1
	if ac == 0 {
		goto s
	}
	B = e
t:
	o = B
k:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
a:
	m.StepsLeft = b
	return
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = K
	q = L
	r = N
	goto e
b:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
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
	g = U
	goto g
h:
	W = *(*int32)(unsafe.Add(a, uint32(c+12)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 1
	t = base.B2i32(uint32(s&532676608) < 12582912)
	i = W
	j = s
	goto i
j:
	k = h
	w = j
	goto l
m:
	x = X
	goto n
o:
	y = x
	goto p
q:
	m.StepsLeft = b - 1
	aa = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		D = k
		E = 0
		goto b
	}
	e = aa
	goto r
s:
	z = 0
	if e < z {
		n = z
		goto c
	}
	A = e & 16777215
	ad = *(*int32)(unsafe.Add(a, _consts[64]))
	if ad <= A {
		n = 0
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A<<4)+uint32(_consts[65])))
	n = ae
c:
	af = *(*int32)(unsafe.Add(a, uint32(n+12)))
	B = af
	goto t
u:
	m.StepsLeft = b - 1
	Fn9528(m, c, i, 0, o)
	a = m.M
	b = m.StepsLeft
	C = 1
	ah = m.G1
	if ah == C {
		D = o
		E = C
		goto b
	}
	goto a
	goto a
}
func Fn9566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, S, T, U, V, W, f, X, Y, Z, aa, p, g, q, x, ab int32
	var ac, ad, ae, af, ag, ah, r, ai, aj, h, ak, al, i, am, y, z int32
	var an, ao, c, ap, aq, ar, j, as, k, at, A, l, au, s, d, B int32
	var C, D, E, t, F, G, H, u, I, J, av, e, K, v, w, aw int32
	var ax, L, ay, N, az, O, P, Q, R, aA, aB, aC, aD, aE, aF, n int32
	var aG, aH, aI int32
	o = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	p = l0
	g = l1
	q = o
	x = o
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	r = o
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	h = x
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	i = p
k:
	am = m.G1
	y = 0
	if base.B2i32(am == y)|base.B2i32(r == y) != 0 {
		goto l
	}
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	c = i
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	v = q
	w = h
q:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	N = c
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	p = X
	g = Y
	q = aa
	x = Z
	goto e
c:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 16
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
	r = ah
	goto g
h:
	aj = *(*int32)(unsafe.Add(a, uint32(g+12)))
	h = base.B2i32(aj == 1)
	goto i
j:
	if h != 0 {
		c = p
		goto o
	}
	al = *(*int32)(unsafe.Add(a, _consts[34]))
	i = al
	goto k
l:
	z = 0
	m.StepsLeft = b - 1
	Fn5083(m, i, 25235791, z)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		O = i
		P = q
		Q = h
		R = z
		goto c
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aq = *(*int32)(unsafe.Add(a, _consts[37]))
	if c&3 == 0 {
		d = c
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar == 0 {
		goto u
	}
	j = c + 1
	if j&3 == 0 {
		d = j
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if as == 0 {
		e = j
		goto b
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if at == 0 {
		e = k
		goto b
	}
	A = 3
	l = c + A
	if l&A == 0 {
		d = l
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if au == 0 {
		e = l
		goto b
	}
	s = c + 4
	if s&3 != 0 {
		e = s
		goto b
	}
	d = s
a:
	B = d - 5
	C = d - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	t = C + D
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = t
		goto v
	}
	H = E
	u = t
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if av != 0 {
		H = J
		u = u + I
		goto w
	}
	e = J
b:
	K = e - c
x:
	v = K
	w = aq
	goto q
u:
	K = 0
	goto x
r:
	m.StepsLeft = b - 1
	ax = Fn9538(m, w, c, v, g)
	a = m.M
	b = m.StepsLeft
	L = 1
	ay = m.G1
	if ay == L {
		O = c
		P = v
		Q = w
		R = L
		goto c
	}
	N = ax
	goto s
t:
	m.StepsLeft = b
	return N
}
func Fn9589(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, W, X, Y, Z, aa, n, ab, ac, ad, c, d, o, ae, af, ag int32
	var ah, ai, aj, ak, e, al, B, p, am, an, ao, ap, aq, C, ar, as int32
	var D, E, at, au, av, aw, ax, ay, az, F, aA, aB, f, aC, q, G int32
	var aD, aE, r, s, g, aF, H, aG, aH, t, aI, I, aJ, aK, J, h int32
	var aL, aM, aN, aO, aP, aQ, aR, K, aS, aT, aU, u, aV, i, aW, aX int32
	var aY, L, N, j, O, P, aZ, a0, Q, a1, R, k, a2, S, T, a3 int32
	var a4, v, w, a5, U, a6, a7, V, a8, x, y, z, a9, ba, bb, bc int32
	var bd, be, A, bf, bg, bh int32
	l = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	c = l0
	d = l
	o = l
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	e = l
h:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(e == B) != 0 {
		goto i
	}
	i = o
j:
	aW = m.G1
	aX = m.G1
	if aX != 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	L = 127
	N = int32(uint32(aY)>>22) & L
	j = N
	O = base.B2i32(N != L)
l:
	if O != 0 {
		goto m
	}
	P = 1
n:
	if P != 0 {
		goto o
	}
	k = j
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	w = k
r:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
	V = c
t:
	a8 = m.G1
	if a8 == 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = ab
	d = ad
	o = ac
	goto f
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = z
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	e = ak
	goto h
i:
	p = 0
	am = m.G1
	if am == 2 {
		goto v
	}
	D = p
	E = p
w:
	at = m.G1
	if at == 2 {
		goto x
	}
	F = p
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	f = E
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	s = D
	g = f
C:
	aF = m.G1
	H = 0
	if base.B2i32(aF == H)|base.B2i32(F == H) != 0 {
		goto D
	}
	t = s
E:
	aI = m.G1
	if aI == 0 {
		goto F
	}
	J = g
G:
	h = J
b:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = m.G1
	if aV == 1 {
		x = d
		y = o
		z = 0
		goto a
	}
	i = u
	goto j
v:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 8
	aq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	as = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = as
	E = ar
	goto w
I:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = s
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	u = 0
	goto c
x:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	F = az
	goto y
z:
	aB = *(*int32)(unsafe.Add(a, _consts[71]))
	f = aB
	goto A
B:
	if f != 0 {
		h = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[72]))
	if !(0 <= q) {
		s = q
		g = 0
		goto C
	}
	G = q & 16777215
	aD = *(*int32)(unsafe.Add(a, _consts[64]))
	if G < aD {
		goto J
	}
	r = 0
K:
	*(*int32)(unsafe.Add(a, _consts[71])) = r
	u = r
	goto c
J:
	aE = *(*int32)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[65])))
	r = aE
	goto K
D:
	m.StepsLeft = b - 1
	aG = Fn4662(m)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto I
	}
	t = aG
	goto E
F:
	if t < 0 {
		h = g
		goto b
	}
	I = t & 16777215
	aJ = *(*int32)(unsafe.Add(a, _consts[64]))
	if aJ <= I {
		h = 0
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I<<4)+uint32(_consts[65])))
	J = aK
	goto G
H:
	u = h
	goto c
k:
	j = d
	O = d
	goto l
m:
	P = aW
	goto n
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
	R = j
M:
	k = R
	goto p
L:
	m.StepsLeft = b - 1
	a0 = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a1 = m.G1
	if a1 == Q {
		x = j
		y = i
		z = Q
		goto a
	}
	R = a0
	goto M
q:
	S = 0
	if k < S {
		v = S
		goto d
	}
	T = k & 16777215
	a3 = *(*int32)(unsafe.Add(a, _consts[64]))
	if a3 <= T {
		v = 0
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(T<<4)+uint32(_consts[65])))
	v = a4
d:
	w = v
	goto r
s:
	U = 2
	m.StepsLeft = b - 1
	a6 = Fn9574(m, c, w, i, 0, U)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		x = w
		y = i
		z = U
		goto a
	}
	V = a6
	goto t
u:
	m.StepsLeft = b
	return V
}
func Fn9618(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, v, w, x, y, z, j, A, B, b, k, C, D, E, F, G int32
	var H, I, g, J, l, n, o, h, K, L, N, i, O, p, P, Q int32
	var d, R, S, q, T, r, e, U, s, t, V, W, X, Y, Z, aa int32
	var u, ab, ac, ad int32
	f = 0
	v = m.G1
	if v == 2 {
		goto d
	}
	b = l0
	k = f
e:
	C = m.G1
	if C == 2 {
		goto f
	}
	g = f
g:
	J = m.G1
	if J == 0 {
		goto h
	}
	o = f
	h = k
i:
	K = m.G1
	if K == 0 {
		goto j
	}
	i = h
k:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(g == p) != 0 {
		goto l
	}
	d = b
m:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	r = d
o:
	e = r
a:
	U = m.G1
	if U == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = A
	k = B
	goto e
c:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(u))) = s
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
	m.StepsLeft = c
	return 0
f:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	g = I
	goto g
h:
	l = b & 3
	if b == 0 {
		goto b
	}
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n&16415 != 16389 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n & -16411
b:
	o = base.B2i32(b == 0)
	h = l
	goto i
j:
	if o != 0 {
		e = b
		goto a
	}
	if h != 0 {
		e = b
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if L&8 != 0 {
		e = b
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+12)))
	i = N
	goto k
l:
	m.StepsLeft = c - 1
	P = Fn9541(m, b, i)
	a = m.M
	c = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		s = b
		t = 0
		goto c
	}
	d = P
	goto m
n:
	m.StepsLeft = c - 1
	S = Fn7663(m, d)
	a = m.M
	c = m.StepsLeft
	q = 1
	T = m.G1
	if T == q {
		s = d
		t = q
		goto c
	}
	r = S
	goto o
p:
	m.StepsLeft = c
	return e
}
func Fn9641(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aG, aH, aI, aJ, aK, U, aL, aM, h, V, aN, aO, aP, aQ, aR int32
	var aS, aT, B, aU, W, X, aV, Y, c, Z, aW, aa, f, aX, ab, k int32
	var ac, ad, l, aY, ae, n, af, ag, o, aZ, C, p, ah, ai, q, a0 int32
	var aj, ak, d, e, g, a1, s, D, a2, al, am, an, ao, E, F, t int32
	var i, j, u, ap, a3, aq, ar, as, a4, v, a5, at, au, a6, a7, G int32
	var a8, H, a9, ba, bb, bc, bd, I, be, bf, bg, w, av, aw, bh, bi int32
	var bj, bk, bl, bm, bn, x, bo, bp, J, r, K, bq, ax, br, bs, y int32
	var bt, ay, L, z, N, bu, az, bv, bw, aA, O, bx, P, aB, by, bz int32
	var bA, Q, R, S, bB, bC, bD, bE, bF, bG, T, bH, bI, bJ, aC, bK int32
	var bL, aD, aE, bM, bN, bO, bP, bQ, bR, aF, bS, bT, bU int32
	A = 0
	aG = m.G1
	if aG == 2 {
		goto j
	}
	h = l0
	V = A
k:
	aN = m.G1
	if aN == 2 {
		goto l
	}
	B = A
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	c = V
	Z = A
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	v = h
q:
	a5 = m.G1
	at = 0
	if base.B2i32(a5 == at)|base.B2i32(B == at) != 0 {
		goto r
	}
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	G = v
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(B == 1) != 0 {
		goto v
	}
d:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	h = aL
	V = aM
	goto k
e:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aE
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = c
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	m.StepsLeft = b
	return 0
l:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	B = aT
	goto m
n:
	W = h + 16
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X&8192 != 0 {
		goto x
	}
	Y = W
y:
	c = Y
	Z = base.B2i32(12582911 < uint32(X&532676608))
	goto o
x:
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = aV
	goto y
p:
	if Z != 0 {
		G = h
		goto u
	}
	if c != 0 {
		goto z
	}
A:
	a4 = *(*int32)(unsafe.Add(a, _consts[34]))
	v = a4
	goto q
z:
	aa = 0
	f = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if c&3 == aa {
		goto f
	}
	if f == 0 {
		goto f
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aX == 0 {
		goto B
	}
	ab = 1
	k = f - ab
	ac = 0
	ad = base.B2i32(k != ac)
	l = c + ab
	if l&3 == ac {
		d = l
		e = k
		g = ad
		goto a
	}
	if k == 0 {
		d = l
		e = k
		g = ad
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aY == 0 {
		i = l
		j = k
		goto b
	}
	ae = 2
	n = f - ae
	af = 0
	ag = base.B2i32(n != af)
	o = c + ae
	if o&3 == af {
		d = o
		e = n
		g = ag
		goto a
	}
	if n == 0 {
		d = o
		e = n
		g = ag
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aZ == 0 {
		i = o
		j = n
		goto b
	}
	C = 3
	p = f - C
	ah = 0
	ai = base.B2i32(p != ah)
	q = c + C
	if q&C == ah {
		d = q
		e = p
		g = ai
		goto a
	}
	if p == 0 {
		d = q
		e = p
		g = ai
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a0 == 0 {
		i = q
		j = p
		goto b
	}
	aj = 4
	ak = f - aj
	d = c + aj
	e = ak
	g = base.B2i32(ak != 0)
a:
	if g == 0 {
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 0 {
		F = d
		t = e
		goto h
	}
	if uint32(e) < 4 {
		F = d
		t = e
		goto h
	}
	s = d
	D = e
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	al = a2 ^ 0
	am = -2139062144
	if (16843008-al|al)&am != am {
		i = s
		j = D
		goto b
	}
	an = 4
	ao = s + an
	E = D - an
	if 3 < uint32(E) {
		s = ao
		D = E
		goto C
	}
	F = ao
	t = E
h:
	if t == 0 {
		goto g
	}
	i = F
	j = t
b:
	u = i
	ap = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 0 == a3 {
		goto E
	}
	aq = 1
	ar = ap - aq
	if ar != 0 {
		u = u + aq
		ap = ar
		goto D
	}
g:
	as = 0
F:
	if as == 0 {
		goto d
	}
	goto A
f:
	d = c
	e = f
	g = base.B2i32(f != aa)
	goto a
B:
	i = c
	j = f
	goto b
E:
	as = u
	goto F
r:
	au = 0
	m.StepsLeft = b - 1
	Fn5083(m, v, 25258371, au)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		aD = v
		aE = au
		goto e
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	H = 0
	a9 = m.G1
	if a9 == 2 {
		goto G
	}
	w = G
	av = H
	aw = H
H:
	bh = m.G1
	if bh == 2 {
		goto I
	}
	x = H
J:
	bo = m.G1
	if bo == 0 {
		goto K
	}
	r = av
	K = aw
L:
	bq = m.G1
	ax = 0
	if base.B2i32(bq == ax)|base.B2i32(x == ax) != 0 {
		goto M
	}
	y = w
N:
	bt = m.G1
	if bt == 0 {
		goto O
	}
	z = y
	N = r
P:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(x == 1) != 0 {
		goto Q
	}
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
	aA = z
	O = N
T:
	bx = m.G1
	if bx == 0 {
		goto U
	}
	P = aA
	aB = O
V:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(x == 2) != 0 {
		goto W
	}
X:
	bA = m.G1
	if bA == 0 {
		goto Y
	}
i:
	aC = 1
	bK = m.G1
	if bK == aC {
		aD = G
		aE = aC
		goto e
	}
	goto d
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	bf = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	w = be
	av = bg
	aw = bf
	goto H
c:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = S
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = K
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	goto i
I:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	x = bn
	goto J
K:
	bp = m.G0
	J = bp - 16
	m.G0 = J
	r = J
	K = J + 12
	goto L
M:
	m.StepsLeft = b - 1
	br = Fn9643(m, w, K)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		Q = w
		R = r
		S = 0
		goto c
	}
	y = br
	goto N
O:
	if y != 0 {
		aA = y
		O = r
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, _consts[34]))
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if L != 0 {
		P = ay
		aB = L
		goto V
	}
	z = ay
	N = L
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5083(m, z, 25258371, 0)
	a = m.M
	b = m.StepsLeft
	az = 1
	bv = m.G1
	if bv == az {
		Q = z
		R = N
		S = az
		goto c
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = O + 16
	goto i
W:
	m.StepsLeft = b - 1
	Fn5083(m, P, 25221297, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		Q = P
		R = aB
		S = 2
		goto c
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return c
}
func Fn9836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, T, U, V, W, X, f, Y, Z, aa, ab, e, g, h, A, ac int32
	var ad, ae, af, ag, ah, ai, p, aj, ak, B, q, C, al, am, i, an int32
	var ao, r, D, ap, E, aq, ar, j, as, F, k, at, G, s, au, av int32
	var aw, ax, ay, c, az, aA, aB, aC, aD, aE, l, t, u, v, w, H int32
	var aF, aG, aH, aI, aJ, aK, aL, I, aM, aN, x, aO, J, aP, aQ, K int32
	var aR, aS, aT, aU, aV, aW, aX, d, aY, aZ, a0, L, a1, y, a2, n int32
	var N, a3, a4, O, a5, P, a6, Q, R, S, a7, a8, a9, ba, bb, bc int32
	var o, bd, be, bf int32
	z = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	e = l0
	g = l1
	h = l2
	A = z
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	p = z
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	i = A
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	k = i
j:
	at = m.G1
	G = 0
	if base.B2i32(at == G)|base.B2i32(p == G) != 0 {
		goto k
	}
	y = e
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	n = y
	N = k
n:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(p == 1) != 0 {
		goto o
	}
	P = n
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = Y
	g = ab
	h = Z
	A = aa
	goto d
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = S
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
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
	p = ai
	goto f
g:
	ak = m.G0
	B = 16
	q = ak - B
	m.G0 = q
	m.StepsLeft = b - 1
	C = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = C
	al = *(*int32)(unsafe.Add(a, uint32(C+8)))
	m.StepsLeft = b - 1
	am = Fn10846(m, al)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + B
	i = base.B2i32(am != 0)
	goto h
i:
	if i != 0 {
		n = e
		N = i
		goto n
	}
	ao = m.G0
	r = ao - 16
	m.G0 = r
	m.StepsLeft = b - 1
	D = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = D
	ap = *(*int32)(unsafe.Add(a, uint32(D+8)))
	m.StepsLeft = b - 1
	E = Fn10870(m, ap)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto r
	}
	j = 0
s:
	m.G0 = r + 16
	if j&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	as = Fn10019(m, j)
	a = m.M
	b = m.StepsLeft
	F = as
u:
	k = F
	goto j
r:
	aq = *(*int32)(unsafe.Add(a, uint32(E+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+32)))
	j = ar
	goto s
t:
	F = j<<8 | 14
	goto u
k:
	s = 0
	au = m.G1
	if au == 2 {
		goto v
	}
	l = h
	t = k
	u = e
	v = g
	w = s
	H = s
w:
	aF = m.G1
	if aF == 2 {
		goto x
	}
	I = s
y:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	x = H
A:
	aO = m.G1
	J = 0
	if base.B2i32(aO == J)|base.B2i32(I == J) != 0 {
		goto B
	}
	K = l
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a1 = m.G1
	if a1 == 1 {
		Q = e
		R = k
		S = 0
		goto a
	}
	y = L
	goto l
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = az
	t = aA
	u = aB
	v = aC
	w = aD
	H = aE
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
	d = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 24
	L = 0
	goto b
x:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	I = aL
	goto y
z:
	m.StepsLeft = b - 1
	aN = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	x = aN
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn4917(m, l, t, u, v, w, x)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto E
	}
	K = aP
	goto C
D:
	L = K
	goto b
m:
	m.StepsLeft = b
	return y
o:
	m.StepsLeft = b - 1
	a4 = Fn9885(m, n, g, h, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	a5 = m.G1
	if a5 == O {
		Q = n
		R = N
		S = O
		goto a
	}
	P = a4
	goto p
q:
	m.StepsLeft = b
	return P
}
func Fn10090(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, y, z, A, B, C, f, D, E, F, G, c, n, o, p, H int32
	var I, J, K, L, N, O, i, P, Q, q, r, j, s, d, R, S int32
	var g, T, t, U, V, W, k, X, u, Y, Z, l, v, aa, w, x int32
	var ab, ac, ad, ae, af, ag, h, ah, ai, aj int32
	e = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	c = l0
	n = e
	o = e
	p = e
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	i = e
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	q = n
	r = p
h:
	j = q
	s = o
	d = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = m.G1
	if R == 0 {
		goto j
	}
	g = s
k:
	T = m.G1
	t = 0
	if base.B2i32(T == t)|base.B2i32(i == t) != 0 {
		goto l
	}
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	k = g
o:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	Z = m.G1
	if Z == 0 {
		goto r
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
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = D
	n = G
	o = F
	p = E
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
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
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
	i = O
	goto f
g:
	if c == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q == 0 {
		goto a
	}
	q = 0
	r = c + 8
	goto h
j:
	if d == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	g = S
	goto k
l:
	m.StepsLeft = b - 1
	Fn5716(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		w = g
		x = 0
		goto b
	}
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(d+4)))
	k = W
	goto o
p:
	m.StepsLeft = b - 1
	Fn5712(m, k)
	a = m.M
	b = m.StepsLeft
	u = 1
	Y = m.G1
	if Y == u {
		w = k
		x = u
		goto b
	}
	goto q
r:
	l = j + 1
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = base.B2i32(uint32(l) < uint32(v))
	if uint32(l) < uint32(v) {
		j = l
		s = aa
		d = d + 8
		goto i
	}
	goto a
	goto a
}
func Fn10197(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, h, U, V, W, X, i, r, s, t, Y int32
	var Z, aa, ab, ac, ad, ae, u, af, ag, v, w, x, y, ah, z, A int32
	var B, ai, aj, ak, k, C, l, d, e, D, E, n, al, F, G, am int32
	var an, ao, ap, aq, ar, as, H, at, au, av, aw, ax, ay, az, I, aA int32
	var aB, g, J, aC, c, aD, K, aE, aF, L, aG, o, p, q, aH, N int32
	var aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	i = l0
	r = f
	s = f
	t = f
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	u = f
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	x = 16
	y = w + x
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(i+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+44)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+v)))
	if ai == aj {
		goto j
	}
	k = z
k:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	l = ah
	d = C
	e = k
	D = base.B2i32(k == C)
l:
	if D != 0 {
		goto m
	}
	E = 1
n:
	n = 0
	al = m.G1
	if base.B2i32(al == n)|base.B2i32(u == n) != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = U
	r = X
	s = V
	t = W
	goto f
t:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	u = ae
	goto h
i:
	l = r
	d = s
	e = t
	D = f
	goto l
j:
	ak = *(*int32)(unsafe.Add(a, uint32(B+48)))
	k = ak
	goto k
m:
	E = af
	goto n
o:
	F = E
	goto p
q:
	G = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	H = G
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	I = G
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	q = H
z:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(I == N) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
a:
	aU = m.G1
	if aU == 1 {
		goto t
	}
	goto r
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = as
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + O
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = az
	goto x
y:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		q = g
		goto z
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	J = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC != 0 {
		p = J
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if aD != K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+188)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aE != aF {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, K)
	a = m.M
	b = m.StepsLeft
d:
	L = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(p) {
		J = p
		goto E
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn5113(m, 25173319, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return l
}
func Fn10280(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, al, am, an, ao, ap, A, aq, ar, as, e, k, K, at, au, av int32
	var aw, ax, ay, az, l, aA, aB, n, f, aC, L, N, aD, aE, aF, aG int32
	var aH, aI, aJ, O, aK, aL, aM, aN, aO, aP, aQ, P, aR, aS, o, aT int32
	var Q, R, aU, aV, S, aW, aX, aY, aZ, a0, a1, T, a2, a3, a4, a5 int32
	var a6, U, a7, p, a8, a9, g, ba, bb, bc, bd, be, h, bf, bg, bh int32
	var bi, bj, q, V, W, r, X, bk, bl, bm, bn, bo, bp, bq, i, br int32
	var bs, B, Y, Z, bt, bu, aa, ab, bv, s, t, u, bw, ac, bx, by int32
	var c, bz, bA, ad, bB, d, bC, ae, af, ag, ah, bD, C, ai, v, bE int32
	var bF, bG, bH, bI, w, x, y, z, bJ, bK, bL, bM, bN, bO, j, bP int32
	var bQ, bR, aj, ak, bS, D, bT, E, bU, bV, bW, F, G, H, bX, bY int32
	var bZ, b0, b1, b2, I, b3, b4, b5 int32
	J = 0
	al = m.G1
	if al == 2 {
		goto f
	}
	e = l0
	k = l1
	K = J
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	l = J
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	f = K
k:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(l == L) != 0 {
		goto l
	}
	p = k
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	D = e
q:
	bT = m.G1
	if bT != 0 {
		goto r
	}
	E = f + 12
s:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(l == 2) != 0 {
		goto t
	}
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	ar = *(*int32)(unsafe.Add(a, uint32(A)+8))
	as = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = aq
	k = as
	K = ar
	goto g
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = H
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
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
	l = az
	goto i
j:
	aB = m.G0
	n = aB - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1
	f = n
	goto k
l:
	N = 0
	aD = m.G1
	if aD == 2 {
		goto w
	}
	O = N
x:
	aK = m.G1
	if aK == 2 {
		goto y
	}
	P = N
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	o = O
B:
	aT = m.G1
	Q = 0
	if base.B2i32(aT == Q)|base.B2i32(P == Q) != 0 {
		goto C
	}
	S = o
D:
	aW = m.G1
	if aW == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		F = e
		G = k
		H = 0
		goto b
	}
	p = U
	goto m
w:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	O = aJ
	goto x
F:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = R
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + T
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = o
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + T
	U = 0
	goto c
y:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	P = aQ
	goto z
A:
	aS = *(*int32)(unsafe.Add(a, _consts[73]))
	o = aS
	goto B
C:
	R = 0
	m.StepsLeft = b - 1
	aU = Fn8114(m, o, R)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto F
	}
	S = aU
	goto D
E:
	U = S
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	goto o
p:
	g = 0
	ba = m.G1
	if ba == 2 {
		goto G
	}
	q = e
	V = g
	W = g
	r = g
	X = g
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	i = g
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	s = V
	t = W
	u = X
L:
	bw = m.G1
	ac = 0
	if base.B2i32(bw == ac)|base.B2i32(i == ac) != 0 {
		goto M
	}
	c = q
N:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 1) != 0 {
		goto O
	}
	d = s
P:
	bC = m.G1
	if bC == 0 {
		goto Q
	}
	v = r
R:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 2) != 0 {
		goto S
	}
T:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 3) != 0 {
		goto U
	}
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = 1
	bS = m.G1
	if bS == ak {
		F = e
		G = p
		H = ak
		goto b
	}
	D = aj
	goto q
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = bf
	V = bj
	W = bg
	r = bh
	X = bi
	goto H
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = z
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	aj = 0
	goto d
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	i = bq
	goto J
K:
	bs = m.G0
	B = bs - 16
	m.G0 = B
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	if Y != 0 {
		goto X
	}
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Z
	bt = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	aa = bu
Y:
	ab = aa + 328
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	s = ab
	t = B
	u = bv
	goto L
X:
	aa = Y
	goto Y
M:
	m.StepsLeft = b - 1
	bx = Fn5662(m, u, q, 264, 27874832)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		w = q
		x = s
		y = r
		z = 0
		goto a
	}
	c = bx
	goto N
O:
	m.StepsLeft = b - 1
	bA = Fn5128(m, c, 27874832)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bB = m.G1
	if bB == ad {
		w = c
		x = s
		y = r
		z = ad
		goto a
	}
	d = bA
	goto P
Q:
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	if ae != 0 {
		C = ae
		goto e
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	if ah == af {
		C = af
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	C = bD
e:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = C
	ai = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ai
	v = ai
	goto R
S:
	m.StepsLeft = b - 1
	Fn11236(m, d, c, v)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		w = c
		x = d
		y = v
		z = 2
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn4869(m, d, u)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		w = c
		x = d
		y = v
		z = 3
		goto a
	}
	goto V
W:
	m.G0 = t + 16
	aj = c
	goto d
r:
	E = p
	goto s
t:
	m.StepsLeft = b - 1
	Fn10202(m, D, E)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		F = D
		G = E
		H = 2
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10308(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aB, aC, aD, aE, aF, L, aG, aH, i, N, aI, j, aJ, aK, aL int32
	var aM, aN, aO, aP, x, aQ, O, k, aR, aS, aT, aU, aV, l, aW, aX int32
	var aY, aZ, c, d, f, P, a0, a1, a2, a3, a4, a5, a6, y, a7, e int32
	var a8, a9, Q, R, S, n, o, ba, z, T, bb, U, bc, bd, be, V int32
	var bf, W, p, q, bg, bh, A, bi, X, bj, bk, Y, Z, aa, ab, bl int32
	var bm, bn, bo, bp, bq, r, br, bs, bt, ac, bu, g, bv, ad, bw, ae int32
	var af, ag, ah, ai, aj, ak, B, C, bx, s, by, bz, bA, bB, bC, t int32
	var bD, bE, bF, bG, u, D, E, F, bH, bI, bJ, bK, bL, bM, bN, G int32
	var bO, bP, v, bQ, al, am, bR, bS, h, bT, bU, bV, bW, H, I, J int32
	var bX, bY, an, bZ, ao, b0, ap, aq, ar, as, at, b1, b2, b3, b4, b5 int32
	var b6, w, b7, b8, b9, au, av, ca, aw, cb, ax, ay, az, cc, cd, ce int32
	var cf, cg, ch, aA, ci, cj, ck int32
	K = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	i = l0
	N = K
h:
	aI = m.G1
	if aI != 0 {
		goto i
	}
	j = 25223412
j:
	aJ = m.G1
	if aJ == 2 {
		goto k
	}
	x = K
l:
	aQ = m.G1
	O = 0
	if base.B2i32(aQ == O)|base.B2i32(x == O) != 0 {
		goto m
	}
	g = i
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	B = g
	C = j
p:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(x == 1) != 0 {
		goto q
	}
	aw = B
r:
	cb = m.G1
	if cb == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = az
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	m.StepsLeft = b
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i = aG
	N = aH
	goto h
i:
	j = N
	goto j
k:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	x = aP
	goto l
m:
	k = 0
	aR = m.G1
	if aR == 2 {
		goto t
	}
	c = i
	d = 27874832
	f = k
	P = k
u:
	a0 = m.G1
	if a0 == 2 {
		goto v
	}
	y = k
w:
	a7 = m.G1
	if a7 != 0 {
		goto x
	}
	e = base.B2i32(c == 0)
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
	S = k
	n = f
	o = e
A:
	ba = m.G1
	if ba == 0 {
		goto B
	}
C:
	bb = m.G1
	U = 0
	if base.B2i32(bb == U)|base.B2i32(y == U) != 0 {
		goto D
	}
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
G:
	be = m.G1
	if be == 0 {
		goto H
	}
	p = n
	q = o
a:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	A = d
J:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(y == 1) != 0 {
		goto K
	}
L:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = m.G1
	if bu == 1 {
		ax = i
		ay = j
		az = 0
		goto b
	}
	g = ac
	goto n
t:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c = aW
	d = aX
	f = aZ
	P = aY
	goto u
d:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ab
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	ac = 0
	goto c
v:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = a6
	goto w
x:
	e = P
	goto y
z:
	if e != 0 {
		p = f
		q = e
		goto a
	}
	if c&3 != 0 {
		p = f
		q = e
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 != 12 {
		p = f
		q = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = Q & -2
	S = R
	n = Q
	o = R
	goto A
B:
	z = S
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == z {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if T != 0 {
		z = T
		goto N
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn5123(m, o, d)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		Y = d
		Z = n
		aa = o
		ab = 0
		goto d
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	V = c + 20
	if n&1 != 0 {
		goto O
	}
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bf
P:
	ac = W
	goto c
O:
	W = V
	goto P
I:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	A = bh
	goto J
K:
	m.StepsLeft = b - 1
	Fn5124(m, c, A)
	a = m.M
	b = m.StepsLeft
	X = 1
	bj = m.G1
	if bj == X {
		Y = A
		Z = p
		aa = q
		ab = X
		goto d
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g+160))))
	switch ad&3 - 1 {
	case 0, 1:
		aj = g
		ak = j
		goto Q
	case 2:
		goto R
	default:
	}
	ah = ad & 16
	if ah != 0 {
		goto S
	}
	ai = 25227418
T:
	aj = ah
	ak = ai
Q:
	B = aj
	C = ak
	goto p
R:
	bw = *(*int32)(unsafe.Add(a, uint32(g+24)))
	ae = *(*int32)(unsafe.Add(a, uint32(bw+76)))
	if ae&1 != 0 {
		goto U
	}
	af = 2
V:
	if ae != 2 {
		goto W
	}
	ag = 0
X:
	m.StepsLeft = b
	return ag
U:
	af = 0
	goto V
W:
	ag = af
	goto X
S:
	ai = 25249326
	goto T
q:
	s = 0
	by = m.G1
	if by == 2 {
		goto Y
	}
	u = C
	D = s
	E = s
	F = s
Z:
	bH = m.G1
	if bH == 2 {
		goto aa
	}
	G = s
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	v = u
ad:
	bQ = m.G1
	al = 0
	if base.B2i32(bQ == al)|base.B2i32(G == al) != 0 {
		goto ae
	}
af:
	bS = m.G1
	if bS == 0 {
		goto ag
	}
	h = v
ah:
	bT = m.G1
	if bT == 0 {
		goto ai
	}
	H = D
	I = E
	J = F
aj:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(G == 1) != 0 {
		goto ak
	}
	ao = h
al:
	b0 = m.G1
	if b0 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = 1
	ca = m.G1
	if ca == av {
		ax = B
		ay = C
		az = av
		goto b
	}
	aw = au
	goto r
Y:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bD
	D = bG
	E = bE
	F = bF
	goto Z
f:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = at
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	au = 0
	goto e
aa:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	G = bN
	goto ab
ac:
	if u != 0 {
		h = u
		goto ah
	}
	bP = *(*int32)(unsafe.Add(a, _consts[34]))
	v = bP
	goto ad
ae:
	am = 0
	m.StepsLeft = b - 1
	Fn5083(m, v, 25235598, am)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ap = v
		aq = D
		ar = E
		as = F
		at = am
		goto f
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bU = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	bV = Fn12742(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bW = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	H = bV
	I = bW
	J = bU
	goto aj
ak:
	m.StepsLeft = b - 1
	bY = Fn9538(m, J, h, H, I)
	a = m.M
	b = m.StepsLeft
	an = 1
	bZ = m.G1
	if bZ == an {
		ap = h
		aq = H
		ar = I
		as = J
		at = an
		goto f
	}
	ao = bY
	goto al
am:
	au = ao
	goto e
s:
	m.StepsLeft = b
	return aw
}
func Fn10309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, au, av, aw, ax, ay, i, az, aA, aB, aC, e, j, y, z, aD int32
	var aE, aF, aG, aH, aI, aJ, k, aK, V, A, aL, aM, aN, aO, aP, B int32
	var aQ, aR, aS, c, W, X, aT, aU, aV, aW, aX, aY, aZ, l, a0, a1 int32
	var Y, n, f, a2, o, a3, C, a4, Z, a5, D, E, a6, aa, a7, a8 int32
	var p, a9, q, ba, bb, ab, bc, ac, r, F, bd, G, ad, be, bf, H int32
	var bg, bh, bi, I, J, K, bj, bk, bl, bm, bn, bo, L, bp, bq, br int32
	var ae, bs, s, bt, bu, af, g, t, bv, ag, bw, ah, bx, by, bz, bA int32
	var bB, ai, bC, bD, d, aj, bE, bF, bG, bH, bI, bJ, bK, u, bL, bM int32
	var h, bN, ak, bO, al, bP, bQ, v, bR, bS, am, bT, bU, bV, an, bW int32
	var bX, bY, ao, bZ, N, O, b0, b1, b2, b3, b4, b5, ap, b6, b7, b8 int32
	var aq, ar, b9, P, ca, cb, cc, as, at, cd, Q, R, S, T, U, ce int32
	var cf, cg, ch, ci, cj, w, ck, cl, cm int32
	_ = bS
	x = 0
	au = m.G1
	if au == 2 {
		goto h
	}
	e = l0
	j = l1
	y = x
	z = x
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	k = x
k:
	aK = m.G1
	V = 0
	if base.B2i32(aK == V)|base.B2i32(k == V) != 0 {
		goto l
	}
	s = y
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	g = j
	t = z
o:
	bv = m.G1
	ag = 0
	if t&base.B2i32(bv == ag) == ag {
		goto p
	}
	at = g
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	e = az
	j = aC
	y = aA
	z = aB
	goto i
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = U
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = T
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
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
	k = aJ
	goto k
l:
	A = 0
	aL = m.G1
	if aL == 2 {
		goto s
	}
	c = j
	W = A
	X = A
t:
	aT = m.G1
	if aT == 2 {
		goto u
	}
	l = A
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	n = W
	f = X
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	o = n
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	E = o
B:
	a6 = m.G1
	aa = 0
	if base.B2i32(a6 == aa)|base.B2i32(l == aa) != 0 {
		goto C
	}
	p = E
D:
	a9 = m.G1
	if base.B2i32(a9 == 0)&base.B2i32(p == 2) != 0 {
		G = c
		ad = p
		goto E
	}
	q = p
F:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 1) != 0 {
		goto G
	}
	ac = c
H:
	r = ac
	F = q
e:
	bd = m.G1
	if bd == 0 {
		goto I
	}
	G = r
	ad = F
E:
	be = m.G1
	if be == 0 {
		goto J
	}
	H = G
K:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto L
	}
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bs = m.G1
	if bs == 1 {
		Q = e
		R = j
		S = y
		T = z
		U = 0
		goto a
	}
	s = ae
	goto m
s:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	aR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = aQ
	W = aS
	X = aR
	goto t
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = K
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(L))) = I
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	ae = 0
	goto f
u:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	l = aZ
	goto v
w:
	a1 = m.G0
	Y = a1 - 16
	m.G0 = Y
	n = base.B2i32(c&255 == 14)
	f = Y
	goto x
y:
	if n != 0 {
		r = c
		F = n
		goto e
	}
	o = base.B2i32(c == 0)
	goto z
A:
	if o != 0 {
		D = o
		goto c
	}
	C = c & 3
	if C != 0 {
		D = C
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&31 == 20 {
		r = c
		F = C
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = base.B2i32(Z&31 != 5)
	if Z&31 != 5 {
		D = a5
		goto c
	}
	q = c
	goto F
c:
	E = D
	goto B
C:
	m.StepsLeft = b - 1
	a7 = Fn7686(m, c, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		I = c
		J = E
		K = 0
		goto b
	}
	p = a7
	goto D
G:
	m.StepsLeft = b - 1
	bb = Fn10018(m, q)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bc = m.G1
	if bc == ab {
		I = c
		J = q
		K = ab
		goto b
	}
	ac = bb
	goto H
I:
	m.G0 = f + 16
	ae = r
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	H = bf
	goto K
L:
	m.StepsLeft = b - 1
	Fn5083(m, H, 25250947, f)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		I = H
		J = ad
		K = 2
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	af = 2
	g = af
	t = base.B2i32(bu&af == 0)
	goto o
p:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(k == 1) != 0 {
		goto O
	}
	P = e
P:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(k == 2) != 0 {
		goto Q
	}
	as = g
R:
	at = as
	goto q
O:
	ah = 0
	bx = m.G1
	if bx == 2 {
		goto S
	}
	d = e
	aj = ah
T:
	bE = m.G1
	if bE == 2 {
		goto U
	}
	u = ah
V:
	bL = m.G1
	if bL == 0 {
		goto W
	}
	h = aj
X:
	bN = m.G1
	if h != 0 {
		goto Y
	}
	ak = 1
Z:
	if ak != 0 {
		goto aa
	}
	an = h
ab:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(u == 2) != 0 {
		goto ac
	}
	ao = d
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 1
	b9 = m.G1
	if b9 == ar {
		Q = e
		R = g
		S = s
		T = t
		U = ar
		goto a
	}
	P = aq
	goto P
S:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	bD = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d = bC
	aj = bD
	goto T
d:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = O
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = d
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = N
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	aq = 0
	goto g
U:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	u = bK
	goto V
W:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	h = bM & 2
	goto X
Y:
	ak = bN
	goto Z
aa:
	bO = m.G1
	al = 0
	if base.B2i32(bO == al)|base.B2i32(u == al) != 0 {
		goto af
	}
	v = h
ag:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(u == 1) != 0 {
		goto ah
	}
ai:
	bU = m.G1
	if bU == 0 {
		goto aj
	}
ak:
	an = v
	goto ab
af:
	m.StepsLeft = b - 1
	bP = Fn6014(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		N = h
		O = 0
		goto d
	}
	v = bP
	goto ag
ah:
	m.StepsLeft = b - 1
	bS = Fn10726(m, d, 3633, v)
	a = m.M
	b = m.StepsLeft
	am = 1
	bT = m.G1
	if bT == am {
		N = v
		O = am
		goto d
	}
	goto ai
aj:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bV | 33554432
	goto ak
ac:
	m.StepsLeft = b - 1
	bX = Fn10710(m, d, 3633)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		N = an
		O = 2
		goto d
	}
	ao = bX
	goto ad
ae:
	aq = ao
	goto g
Q:
	m.StepsLeft = b - 1
	cb = Fn6035(m, P, s)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		Q = P
		R = g
		S = s
		T = t
		U = 2
		goto a
	}
	as = cb
	goto R
r:
	m.StepsLeft = b
	return at
}
func Fn10350(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ap, aq, ar, as, at, G, au, av, i, j, aw, ax, ay, az, aA int32
	var aB, aC, c, aD, H, k, aE, aF, aG, aH, aI, l, aJ, aK, aL, d int32
	var I, J, aM, aN, aO, aP, aQ, aR, aS, K, aT, aU, n, L, o, p int32
	var aV, N, O, aW, aX, P, aY, aZ, a0, a1, a2, a3, a4, q, a5, a6 int32
	var a7, Q, a8, R, a9, ba, bb, S, e, T, U, bc, r, bd, be, bf int32
	var bg, bh, s, bi, bj, bk, f, V, W, bl, bm, bn, bo, bp, bq, br int32
	var X, bs, bt, t, Y, u, v, bu, Z, aa, bv, bw, ab, bx, by, bz int32
	var bA, bB, bC, bD, w, bE, bF, bG, ac, ad, bH, ae, bI, bJ, bK, af int32
	var g, bL, bM, ag, ah, bN, x, bO, bP, bQ, bR, bS, y, bT, bU, bV int32
	var z, ai, aj, bW, bX, bY, bZ, b0, b1, b2, ak, b3, b4, A, al, B int32
	var C, b5, am, an, b6, b7, b8, b9, ca, cb, cc, cd, ce, D, cf, cg int32
	var ch, ci, E, F, cj, ck, cl, cm, cn, co, ao, cp, cq, cr int32
	_ = b6
	h = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	i = h
	j = h
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	c = h
h:
	aD = m.G1
	H = 0
	if base.B2i32(aD == H)|base.B2i32(c == H) != 0 {
		goto i
	}
	R = i
j:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, _consts[39]))
	S = *(*int32)(unsafe.Add(a, uint32(bb+572)))
	e = S
	T = base.B2i32(S&2 == 0)
l:
	if T != 0 {
		goto m
	}
	U = 1
n:
	if U != 0 {
		goto o
	}
	g = e
p:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto q
	}
	ag = base.B2i32(g&4 == 0)
r:
	if ag != 0 {
		goto s
	}
	ah = 1
t:
	if ah != 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	av = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = au
	j = av
	goto f
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = F
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = E
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = j
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	m.StepsLeft = b
	return
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	c = aC
	goto h
i:
	k = 0
	aE = m.G1
	if aE == 2 {
		goto w
	}
	d = 4811
	I = k
	J = k
x:
	aM = m.G1
	if aM == 2 {
		goto y
	}
	K = k
z:
	aT = m.G1
	if aT == 0 {
		goto A
	}
	o = I
	p = J
B:
	aV = m.G1
	N = 0
	if base.B2i32(aV == N)|base.B2i32(K == N) != 0 {
		goto C
	}
	P = d
D:
	aY = m.G1
	if aY == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
		E = i
		F = 0
		goto a
	}
	R = Q
	goto j
w:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = aJ
	I = aL
	J = aK
	goto x
F:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = O
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	Q = 0
	goto b
y:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	K = aS
	goto z
A:
	aU = m.G0
	n = aU - 16
	m.G0 = n
	m.StepsLeft = b - 1
	L = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	o = L
	p = n
	goto B
C:
	O = 0
	m.StepsLeft = b - 1
	aW = Fn11519(m, o, O, d, 10)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto F
	}
	P = aW
	goto D
E:
	m.G0 = p + 16
	Q = P
	goto b
k:
	e = R
	T = j
	goto l
m:
	U = a9
	goto n
o:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(c == 1) != 0 {
		goto G
	}
	ae = e
H:
	bI = m.G1
	if bI != 0 {
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[39]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+572)))
	af = bK
J:
	g = af
	goto p
G:
	r = 0
	bd = m.G1
	if bd == 2 {
		goto K
	}
	f = 4812
	V = r
	W = r
L:
	bl = m.G1
	if bl == 2 {
		goto M
	}
	X = r
N:
	bs = m.G1
	if bs == 0 {
		goto O
	}
	u = V
	v = W
P:
	bu = m.G1
	Z = 0
	if base.B2i32(bu == Z)|base.B2i32(X == Z) != 0 {
		goto Q
	}
	ab = f
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 1
	bH = m.G1
	if bH == ad {
		E = e
		F = ad
		goto a
	}
	ae = ac
	goto H
K:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	f = bi
	V = bk
	W = bj
	goto L
T:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	ac = 0
	goto c
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	X = br
	goto N
O:
	bt = m.G0
	t = bt - 16
	m.G0 = t
	m.StepsLeft = b - 1
	Y = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Y
	u = Y
	v = t
	goto P
Q:
	aa = 0
	m.StepsLeft = b - 1
	bv = Fn11519(m, u, aa, f, 10)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto T
	}
	ab = bv
	goto R
S:
	m.G0 = v + 16
	ac = ab
	goto c
I:
	af = ae
	goto J
q:
	ag = g
	goto r
s:
	ah = bL
	goto t
u:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(c == 2) != 0 {
		goto U
	}
V:
	goto v
U:
	x = 0
	bO = m.G1
	if bO == 2 {
		goto W
	}
	z = 4813
	ai = x
	aj = x
X:
	bW = m.G1
	if bW == 2 {
		goto Y
	}
	ak = x
Z:
	b3 = m.G1
	if b3 == 0 {
		goto aa
	}
	B = ai
	C = aj
ab:
	b5 = m.G1
	am = 0
	if base.B2i32(b5 == am)|base.B2i32(ak == am) != 0 {
		goto ac
	}
ad:
	b8 = m.G1
	if b8 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ci = m.G1
	if ci == 1 {
		E = g
		F = 2
		goto a
	}
	goto V
W:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = bT
	ai = bV
	aj = bU
	goto X
af:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = an
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	goto d
Y:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ak = b2
	goto Z
aa:
	b4 = m.G0
	A = b4 - 16
	m.G0 = A
	m.StepsLeft = b - 1
	al = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = al
	B = al
	C = A
	goto ab
ac:
	an = 0
	m.StepsLeft = b - 1
	b6 = Fn11519(m, B, an, z, 10)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto af
	}
	goto ad
ae:
	m.G0 = C + 16
	goto d
}
func Fn10420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, H, I, J, K, L, v, N, O, d, c, P, Q, R, S, T int32
	var U, V, e, W, w, X, f, Y, j, g, Z, x, aa, ab, y, ac int32
	var h, ad, ae, z, af, A, ag, k, ah, B, ai, aj, ak, al, am, l int32
	var an, ao, ap, i, n, o, aq, ar, as, at, au, av, aw, p, ax, C int32
	var ay, az, q, aA, D, aB, aC, E, F, aD, aE, aF, aG, aH, aI, r int32
	var aJ, aK, aL, aM, aN, s, t, aO, aP, aQ, aR, aS, aT, G, aU, aV int32
	var aW int32
	u = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	d = l0
	c = l2
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	e = u
g:
	W = m.G1
	if W != 0 {
		goto h
	}
	w = base.B2i32(2 <= uint32(d))
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	f = d
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	g = f
m:
	Z = m.G1
	x = 0
	if base.B2i32(Z == x)|base.B2i32(e == x) != 0 {
		goto n
	}
	y = g
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
	h = y
b:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	A = h
r:
	ag = m.G1
	if ag == 0 {
		goto s
	}
	k = A
t:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	O = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = N
	c = O
	goto e
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = t
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(G))) = s
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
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
	e = V
	goto g
h:
	w = u
	goto i
j:
	if w != 0 {
		k = d
		goto t
	}
	f = base.B2i32(d == 0)
	goto k
l:
	if f != 0 {
		h = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 2 {
		h = j
		goto b
	}
	g = j
	goto m
n:
	m.StepsLeft = b - 1
	aa = Fn10468(m, c, g)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		s = g
		t = 0
		goto a
	}
	y = aa
	goto o
p:
	m.StepsLeft = b
	return c
q:
	m.StepsLeft = b - 1
	ae = Fn10406(m, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	af = m.G1
	if af == z {
		s = h
		t = z
		goto a
	}
	A = ae
	goto r
s:
	m.StepsLeft = b
	return c
u:
	B = 0
	ai = m.G1
	if ai == 2 {
		goto x
	}
	i = k
	n = B
	o = 1
y:
	aq = m.G1
	if aq == 2 {
		goto z
	}
	p = B
A:
	ax = m.G1
	C = 0
	if base.B2i32(ax == C)|base.B2i32(p == C) != 0 {
		goto B
	}
	q = i
C:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(p == 1) != 0 {
		goto D
	}
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
G:
	aM = m.G1
	if aM == 1 {
		s = k
		t = 2
		goto a
	}
	goto v
x:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	i = an
	n = ao
	o = ap
	goto y
c:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = F
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	goto G
z:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	p = aw
	goto A
B:
	m.StepsLeft = b - 1
	ay = Fn10865(m, i, n, o)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		E = i
		F = 0
		goto c
	}
	q = ay
	goto C
D:
	m.StepsLeft = b - 1
	Fn5257(m, q)
	a = m.M
	b = m.StepsLeft
	D = 1
	aB = m.G1
	if aB == D {
		E = q
		F = D
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, i, Q, R, S, j, f, k, T, U, V, W int32
	var X, Y, Z, l, aa, w, n, ab, ac, ad, ae, af, d, ag, ah, ai int32
	var aj, ak, o, p, g, x, y, al, am, an, ao, ap, aq, ar, z, as int32
	var at, q, A, au, av, aw, r, s, ax, B, ay, az, C, aA, aB, aC int32
	var aD, aE, aF, aG, e, aH, aI, aJ, D, aK, c, aL, E, aM, aN, h int32
	var t, aO, aP, u, aQ, aR, F, aS, G, aT, H, I, J, aU, aV, aW int32
	var aX, aY, aZ, v, a0, a1, a2 int32
	K = m.G1
	if K == 2 {
		goto c
	}
	j = l0
	f = l1
	k = l2
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	l = 0
f:
	aa = m.G1
	w = 0
	if base.B2i32(aa == w)|base.B2i32(l == w) != 0 {
		goto g
	}
	c = j
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	u = f
j:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(l == 1) != 0 {
		goto k
	}
	G = c
l:
	aT = m.G1
	if aT == 0 {
		goto m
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
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = Q
	f = R
	k = S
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
	v = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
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
	n = 0
	ab = m.G1
	if ab == 2 {
		goto n
	}
	o = f
	p = 32
	g = 27871280
	x = n
	y = n
o:
	al = m.G1
	if al == 2 {
		goto p
	}
	z = n
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	r = x
	s = y
s:
	ax = m.G1
	B = 0
	if base.B2i32(ax == B)|base.B2i32(z == B) != 0 {
		goto t
	}
	C = g
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		H = j
		I = f
		J = 0
		goto a
	}
	c = D
	goto h
n:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = ag
	p = ah
	g = ai
	x = ak
	y = aj
	goto o
w:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
	D = 0
	goto b
p:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	z = ar
	goto q
r:
	at = m.G0
	q = at - 16
	m.G0 = q
	m.StepsLeft = b - 1
	A = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	au = *(*int32)(unsafe.Add(a, uint32(A+28)))
	av = *(*int32)(unsafe.Add(a, uint32(au+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+328)))
	r = aw
	s = q
	goto s
t:
	m.StepsLeft = b - 1
	ay = Fn5660(m, r, o, p, g)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto w
	}
	C = ay
	goto u
v:
	m.G0 = s + 16
	D = C
	goto b
i:
	E = c + 20
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aM&1 == 0 {
		goto x
	}
	h = E
y:
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	*(*int32)(unsafe.Add(a, uint32(h+20))) = 2
	t = h + 28
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	aP = aO&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aP)
	u = t
	goto j
x:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	h = aN
	goto y
k:
	m.StepsLeft = b - 1
	aR = Fn10481(m, u, c, k)
	a = m.M
	b = m.StepsLeft
	F = 1
	aS = m.G1
	if aS == F {
		H = c
		I = u
		J = F
		goto a
	}
	G = aR
	goto l
m:
	m.StepsLeft = b
	return G
}
func Fn10505(m *base.Module, l0 int32) int64 {
	b := m.M
	var r, s, t, a, u, v, c, e, f, g, h, d, w, i, x, y int32
	var j, z, A, k, l, B, C, n, o, p, q int32
	r = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	s = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	t = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	a = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if a < 0 {
		u = base.I32_rem_u_s(a^-1, int32(400))
		c = 399 - u
	} else {
		v = base.I32_rem_u_s(a, int32(400))
		c = v
	}
	if c&3 != 0 {
		d = 27872992
	} else {
		e = c + 1900
		f = 100
		g = base.I32_div_u_s(e, f)
		if e != g*f {
			d = 27872960
		} else {
			if g&3 != 0 {
				h = 27872992
			} else {
				h = 27872960
			}
			d = h
		}
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	i = 1
	x = int32(*(*int16)(unsafe.Add(b, uint32(d+w<<(uint(i)%32)))))
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = a - i
	if j < 0 {
		z = base.I32_div_u_s(0-a, int32(100))
		k = z ^ -1
	} else {
		A = base.I32_div_u_s(j, int32(100))
		k = A
	}
	l = a + 299
	if l < 0 {
		B = base.I32_div_u_s(-300-a, int32(400))
		n = B ^ -1
	} else {
		C = base.I32_div_u_s(l, int32(400))
		n = C
	}
	o = 2
	p = a - 69
	if p < 0 {
		q = int32(uint32(68-a)>>(uint(o)%32)) ^ -1
	} else {
		q = int32(uint32(p) >> (uint(o) % 32))
	}
	return base.I64_extend_i32_s(t*60+y+s*3600) + base.I64_extend_i32_s(n+(a*365+r+q+x-k)-25550)*86400
}
func Fn10559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, y, z, A, B, c, C, D, E, F, G, f, g, d, p int32
	var q, H, I, J, K, L, N, O, k, P, Q, h, i, l, R, r int32
	var S, T, n, U, V, o, W, X, s, Y, t, Z, u, v, w, aa int32
	var ab, ac, ad, ae, af, e, ag, ah, ai int32
	j = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	f = l0
	g = l1
	d = l2
	p = j
	q = j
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
	i = p
	l = q
g:
	R = m.G1
	r = 0
	if base.B2i32(R == r)|base.B2i32(k == r) != 0 {
		goto h
	}
	n = g
i:
	U = m.G1
	if U == 0 {
		goto j
	}
	o = f
k:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	t = d
m:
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
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = C
	g = G
	d = D
	p = E
	q = F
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
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 20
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
	h = Q - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	i = h
	l = h + 12
	goto g
h:
	m.StepsLeft = b - 1
	S = Fn10587(m, f, g, l)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		u = f
		v = g
		w = 0
		goto a
	}
	n = S
	goto i
j:
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = V
	goto k
l:
	m.StepsLeft = b - 1
	X = Fn10548(m, o, d, n)
	a = m.M
	b = m.StepsLeft
	s = 1
	Y = m.G1
	if Y == s {
		u = o
		v = n
		w = s
		goto a
	}
	t = X
	goto m
n:
	m.G0 = i + 16
	m.StepsLeft = b
	return t
}
func Fn10635(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, O, P, Q, R, S, f, T, U, V, W, c, r, s, t, X int32
	var Y, Z, aa, ab, ac, ad, l, ae, af, n, ag, u, o, ah, v, w int32
	var g, h, p, i, ai, x, aj, ak, j, al, am, y, z, an, A, ao int32
	var ap, aq, ar, as, B, at, au, d, C, av, aw, ax, ay, az, aA, aB int32
	var D, aC, aD, q, aE, E, aF, aG, F, aH, aI, aJ, aK, aL, aM, aN int32
	var G, aO, aP, aQ, H, I, aR, J, K, aS, L, N, aT, aU, aV, aW int32
	var aX, aY, k, aZ, a0, a1 int32
	e = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	c = l0
	r = e
	s = e
	t = e
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	l = e
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	g = c
	h = r
	p = s
	i = t
h:
	ai = m.G1
	x = 0
	if base.B2i32(ai == x)|base.B2i32(l == x) != 0 {
		goto i
	}
	j = g
j:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto k
	}
	y = base.B2i32(j == 2)
l:
	if y != 0 {
		goto m
	}
	z = 1
n:
	if z != 0 {
		goto o
	}
	K = h
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = T
	r = V
	s = W
	t = U
	goto d
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = N
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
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
	n = af - 16
	m.G0 = n
	if c == 0 {
		goto r
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag&8220 != 0 {
		goto s
	}
	v = c
t:
	w = v
u:
	g = w
	h = 2
	p = n
	i = n + 15
	goto h
r:
	w = 0
	goto u
s:
	u = c
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(u+20)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ah&8220 != 0 {
		u = o
		goto v
	}
	v = o
	goto t
i:
	m.StepsLeft = b - 1
	aj = Fn10624(m, g, i, 4968)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		L = g
		N = 0
		goto a
	}
	j = aj
	goto j
k:
	y = i
	goto l
m:
	z = al
	goto n
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	J = h
x:
	K = J
	goto p
w:
	A = 0
	ao = m.G1
	if ao == 2 {
		goto y
	}
	d = j
	C = A
z:
	av = m.G1
	if av == 2 {
		goto A
	}
	D = A
B:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	q = C
D:
	aE = m.G1
	E = 0
	if base.B2i32(aE == E)|base.B2i32(D == E) != 0 {
		goto E
	}
	F = d
F:
	aH = m.G1
	if aH == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = 1
	aR = m.G1
	if aR == I {
		L = j
		N = I
		goto a
	}
	J = H
	goto x
y:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	au = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = at
	C = au
	goto z
H:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 8
	H = 0
	goto b
A:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	D = aB
	goto B
C:
	m.StepsLeft = b - 1
	aD = Fn7640(m, d)
	a = m.M
	b = m.StepsLeft
	q = aD
	goto D
E:
	m.StepsLeft = b - 1
	aF = Fn9575(m, q, d)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto H
	}
	F = aF
	goto F
G:
	H = F
	goto b
q:
	m.G0 = p + 16
	m.StepsLeft = b
	return K
}
func Fn10701(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, h, U, V, W, X, i, r, s, t, Y int32
	var Z, aa, ab, ac, ad, ae, u, af, ag, v, w, x, y, ah, z, A int32
	var B, ai, aj, ak, k, C, l, d, e, D, E, n, al, F, G, am int32
	var an, ao, ap, aq, ar, as, H, at, au, av, aw, ax, ay, az, I, aA int32
	var aB, g, J, aC, c, aD, K, aE, aF, L, aG, o, p, q, aH, N int32
	var aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	i = l0
	r = f
	s = f
	t = f
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	u = f
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	x = 16
	y = w + x
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(i+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+44)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+v)))
	if ai == aj {
		goto j
	}
	k = z
k:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	l = ah
	d = C
	e = k
	D = base.B2i32(k == C)
l:
	if D != 0 {
		goto m
	}
	E = 1
n:
	n = 0
	al = m.G1
	if base.B2i32(al == n)|base.B2i32(u == n) != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = U
	r = X
	s = V
	t = W
	goto f
t:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	u = ae
	goto h
i:
	l = r
	d = s
	e = t
	D = f
	goto l
j:
	ak = *(*int32)(unsafe.Add(a, uint32(B+48)))
	k = ak
	goto k
m:
	E = af
	goto n
o:
	F = E
	goto p
q:
	G = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	H = G
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	I = G
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	q = H
z:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(I == N) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
a:
	aU = m.G1
	if aU == 1 {
		goto t
	}
	goto r
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = as
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + O
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = az
	goto x
y:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		q = g
		goto z
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	J = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC != 0 {
		p = J
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if aD != K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+188)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aE != aF {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, K)
	a = m.M
	b = m.StepsLeft
d:
	L = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(p) {
		J = p
		goto E
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn5113(m, 25173319, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return l
}
func Fn10937(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, y, z, A, B, C, D, j, E, F, G, H, I, J, K int32
	var k, L, N, d, O, c, e, l, n, o, p, g, P, q, Q, R int32
	var S, T, U, r, V, W, h, f, X, Y, Z, aa, ab, ac, ad, s int32
	var ae, af, t, ag, u, ah, ai, aj, ak, al, am, an, ao, v, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, w, az, aA, aB, aC, aD int32
	i = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	j = i
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	k = i
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	g = j
g:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(k == q) != 0 {
		goto h
	}
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	j = D
	goto c
k:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + w
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = g
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + w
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
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[74]))
	if O == 0 {
		goto l
	}
m:
	m.G0 = d + 16
	m.StepsLeft = b
	return 28512960
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	g = d
	goto g
l:
	c = -904
	e = 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	if l == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	if n == 0 {
		p = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = n
	o = c + 8
	if o != 0 {
		c = o
		e = e + 2
		goto n
	}
	goto m
o:
	p = e - 1
	goto a
h:
	Q = m.G1
	if Q == 2 {
		goto p
	}
	h = 25264168
	f = g
q:
	X = m.G1
	if X == 2 {
		goto r
	}
	s = 0
s:
	ae = m.G1
	if ae == 0 {
		goto t
	}
u:
	ag = m.G1
	u = 0
	if base.B2i32(ag == u)|base.B2i32(s == u) != 0 {
		goto v
	}
w:
	ai = m.G1
	if ai == 0 {
		goto x
	}
y:
	as = m.G1
	if as == 1 {
		goto k
	}
	goto i
p:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = V
	f = W
	goto q
z:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 8
	goto y
r:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	s = ad
	goto s
t:
	af = m.G0
	t = af - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	goto u
v:
	m.StepsLeft = b - 1
	Fn5111(m, h, f)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto z
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10942(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, h, U, V, W, X, i, r, s, t, Y int32
	var Z, aa, ab, ac, ad, ae, u, af, ag, v, w, x, y, ah, z, A int32
	var B, ai, aj, ak, k, C, l, d, e, D, E, n, al, F, G, am int32
	var an, ao, ap, aq, ar, as, H, at, au, av, aw, ax, ay, az, I, aA int32
	var aB, g, J, aC, c, aD, K, aE, aF, L, aG, o, p, q, aH, N int32
	var aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	i = l0
	r = f
	s = f
	t = f
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	u = f
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	x = 16
	y = w + x
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(i+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+44)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+v)))
	if ai == aj {
		goto j
	}
	k = z
k:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	l = ah
	d = C
	e = k
	D = base.B2i32(k == C)
l:
	if D != 0 {
		goto m
	}
	E = 1
n:
	n = 0
	al = m.G1
	if base.B2i32(al == n)|base.B2i32(u == n) != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = U
	r = X
	s = V
	t = W
	goto f
t:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	u = ae
	goto h
i:
	l = r
	d = s
	e = t
	D = f
	goto l
j:
	ak = *(*int32)(unsafe.Add(a, uint32(B+48)))
	k = ak
	goto k
m:
	E = af
	goto n
o:
	F = E
	goto p
q:
	G = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	H = G
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	I = G
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	q = H
z:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(I == N) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
a:
	aU = m.G1
	if aU == 1 {
		goto t
	}
	goto r
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = as
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + O
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = az
	goto x
y:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		q = g
		goto z
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	J = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC != 0 {
		p = J
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if aD != K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+188)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aE != aF {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, K)
	a = m.M
	b = m.StepsLeft
d:
	L = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(p) {
		J = p
		goto E
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn5113(m, 25173319, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return l
}
func Fn11014(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, F, G, H, I, J, K, L, c, N, O, P, Q, R, S, T int32
	var h, U, p, V, W, X, d, q, f, r, Y, s, Z, aa, ab, t int32
	var u, ac, ad, ae, af, ag, i, ah, ai, aj, e, j, v, ak, al, am int32
	var an, ao, ap, aq, k, ar, as, g, w, at, x, y, au, av, aw, ax int32
	var l, ay, z, az, aA, A, B, aB, aC, aD, aE, aF, aG, n, aH, aI int32
	var aJ, C, aK, aL, D, aM, aN, aO, aP, aQ, E, aR, aS, aT, aU, aV int32
	o = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	c = l0
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	h = o
g:
	U = m.G1
	if U != 0 {
		goto h
	}
	p = base.B2i32(c == 0)
i:
	V = m.G1
	if V == 0 {
		goto j
	}
k:
	Y = m.G1
	s = 0
	if base.B2i32(Y == s)|base.B2i32(h == s) != 0 {
		goto l
	}
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
a:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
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
	c = L
	goto e
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = D
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + E
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = c
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + E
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
	h = T
	goto g
h:
	p = o
	goto i
j:
	if p != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&31 != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+68))) = -1
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	d = X
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = d | 131072
	if d != q {
		goto s
	}
t:
	goto k
s:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == f {
		goto u
	}
	r = f
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if d != f {
		d = f
		goto r
	}
	goto t
u:
	r = q
	goto v
l:
	m.StepsLeft = b - 1
	Fn4407(m, c, 5045, -1)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		D = 0
		goto b
	}
	goto m
n:
	m.StepsLeft = b
	return
o:
	t = 2
	u = 0
	ac = m.G1
	if ac == t {
		goto w
	}
	e = c
	j = t
	v = u
x:
	ak = m.G1
	if ak == 2 {
		goto y
	}
	k = u
z:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto A
	}
	g = base.B2i32(e != 10)
B:
	if g != 0 {
		goto C
	}
	w = 1
D:
	if w != 0 {
		goto E
	}
F:
	aw = m.G1
	if aw == 0 {
		goto G
	}
	l = g
H:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 1) != 0 {
		goto I
	}
J:
	aA = m.G1
	if aA == 0 {
		goto K
	}
L:
	C = 1
	aK = m.G1
	if aK == C {
		D = C
		goto b
	}
	goto p
w:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = ah
	j = ai
	v = aj
	goto x
c:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = B
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
	goto L
y:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = aq
	goto z
A:
	g = v
	goto B
C:
	w = ar
	goto D
E:
	at = m.G1
	x = 0
	if base.B2i32(at == x)|base.B2i32(k == x) != 0 {
		goto M
	}
N:
	av = m.G1
	if av == 0 {
		goto O
	}
	goto F
M:
	y = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281253, y)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		A = g
		B = y
		goto c
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	ax = Fn5127(m, e)
	a = m.M
	b = m.StepsLeft
	l = ax
	goto H
I:
	m.StepsLeft = b - 1
	Fn5126(m, e, l, j)
	a = m.M
	b = m.StepsLeft
	z = 1
	az = m.G1
	if az == z {
		A = l
		B = z
		goto c
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, K, L, N, O, P, i, Q, R, S, c, j, k, T, U, V int32
	var W, X, Y, Z, l, aa, w, ab, x, ac, y, d, e, ad, z, ae int32
	var af, n, ag, A, f, o, ah, B, ai, aj, ak, al, am, p, an, ao int32
	var ap, g, q, r, aq, ar, as, at, au, av, aw, s, ax, C, ay, az int32
	var t, aA, D, aB, aC, E, F, aD, aE, aF, aG, aH, aI, u, aJ, aK int32
	var aL, G, aM, aN, H, I, J, aO, aP, aQ, aR, aS, aT, v, aU, aV int32
	var aW int32
	h = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	j = l2
	k = h
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	l = h
g:
	aa = m.G1
	if aa != 0 {
		goto h
	}
	w = base.B2i32(c <= 0)
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	d = c
	e = k
k:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(l == z) != 0 {
		goto l
	}
	n = d
m:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	f = n
	o = e
a:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = Q
	j = R
	k = S
	goto e
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = J
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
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
	l = Z
	goto g
h:
	w = h
	goto i
j:
	if w != 0 {
		f = c
		o = k
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 1 {
		goto r
	}
	y = 6
s:
	d = base.B2i32(y&-3 != 0)
	e = x
	goto k
r:
	if c != 2 {
		f = c
		o = x
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = ac
	goto s
l:
	m.StepsLeft = b - 1
	ae = Fn11071(m, j, e, d)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		H = d
		I = e
		J = 0
		goto b
	}
	n = ae
	goto m
n:
	if n == 1 {
		goto t
	}
	A = 0
u:
	m.StepsLeft = b
	return A
t:
	A = 6
	goto u
o:
	B = 2
	ai = m.G1
	if ai == B {
		goto v
	}
	g = f
	q = 1
	r = B
w:
	aq = m.G1
	if aq == 2 {
		goto x
	}
	s = 0
y:
	ax = m.G1
	C = 0
	if base.B2i32(ax == C)|base.B2i32(s == C) != 0 {
		goto z
	}
	t = g
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(s == 1) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
E:
	G = 1
	aM = m.G1
	if aM == G {
		H = f
		I = o
		J = G
		goto b
	}
	goto p
v:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = an
	q = ao
	r = ap
	goto w
c:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = F
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	goto E
x:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	s = aw
	goto y
z:
	m.StepsLeft = b - 1
	ay = Fn10865(m, g, q, r)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		E = g
		F = 0
		goto c
	}
	t = ay
	goto A
B:
	m.StepsLeft = b - 1
	Fn5257(m, t)
	a = m.M
	b = m.StepsLeft
	D = 1
	aB = m.G1
	if aB == D {
		E = t
		F = D
		goto c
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
}
func Fn11062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, K, L, N, O, P, i, Q, R, S, c, j, k, T, U, V int32
	var W, X, Y, Z, l, aa, w, ab, x, ac, y, d, e, ad, z, ae int32
	var af, n, ag, A, f, o, ah, B, ai, aj, ak, al, am, p, an, ao int32
	var ap, g, q, r, aq, ar, as, at, au, av, aw, s, ax, C, ay, az int32
	var t, aA, D, aB, aC, E, F, aD, aE, aF, aG, aH, aI, u, aJ, aK int32
	var aL, G, aM, aN, H, I, J, aO, aP, aQ, aR, aS, aT, v, aU, aV int32
	var aW int32
	h = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	j = l2
	k = h
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	l = h
g:
	aa = m.G1
	if aa != 0 {
		goto h
	}
	w = base.B2i32(c <= 0)
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	d = c
	e = k
k:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(l == z) != 0 {
		goto l
	}
	n = d
m:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	f = n
	o = e
a:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = Q
	j = R
	k = S
	goto e
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = J
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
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
	l = Z
	goto g
h:
	w = h
	goto i
j:
	if w != 0 {
		f = c
		o = k
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 1 {
		goto r
	}
	y = 6
s:
	d = base.B2i32(y&-3 != 0)
	e = x
	goto k
r:
	if c != 2 {
		f = c
		o = x
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = ac
	goto s
l:
	m.StepsLeft = b - 1
	ae = Fn11071(m, j, e, d)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		H = d
		I = e
		J = 0
		goto b
	}
	n = ae
	goto m
n:
	if n == 2 {
		goto t
	}
	A = 0
u:
	m.StepsLeft = b
	return A
t:
	A = 6
	goto u
o:
	B = 2
	ai = m.G1
	if ai == B {
		goto v
	}
	g = f
	q = 1
	r = B
w:
	aq = m.G1
	if aq == 2 {
		goto x
	}
	s = 0
y:
	ax = m.G1
	C = 0
	if base.B2i32(ax == C)|base.B2i32(s == C) != 0 {
		goto z
	}
	t = g
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(s == 1) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
E:
	G = 1
	aM = m.G1
	if aM == G {
		H = f
		I = o
		J = G
		goto b
	}
	goto p
v:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = an
	q = ao
	r = ap
	goto w
c:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = F
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	goto E
x:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	s = aw
	goto y
z:
	m.StepsLeft = b - 1
	ay = Fn10865(m, g, q, r)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		E = g
		F = 0
		goto c
	}
	t = ay
	goto A
B:
	m.StepsLeft = b - 1
	Fn5257(m, t)
	a = m.M
	b = m.StepsLeft
	D = 1
	aB = m.G1
	if aB == D {
		E = t
		F = D
		goto c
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
}
func Fn11063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, K, L, N, O, P, i, Q, R, S, c, j, k, T, U, V int32
	var W, X, Y, Z, l, aa, w, ab, x, ac, y, d, e, ad, z, ae int32
	var af, n, ag, A, f, o, ah, B, ai, aj, ak, al, am, p, an, ao int32
	var ap, g, q, r, aq, ar, as, at, au, av, aw, s, ax, C, ay, az int32
	var t, aA, D, aB, aC, E, F, aD, aE, aF, aG, aH, aI, u, aJ, aK int32
	var aL, G, aM, aN, H, I, J, aO, aP, aQ, aR, aS, aT, v, aU, aV int32
	var aW int32
	h = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	j = l2
	k = h
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	l = h
g:
	aa = m.G1
	if aa != 0 {
		goto h
	}
	w = base.B2i32(c <= 0)
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	d = c
	e = k
k:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(l == z) != 0 {
		goto l
	}
	n = d
m:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	f = n
	o = e
a:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = Q
	j = R
	k = S
	goto e
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = J
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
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
	l = Z
	goto g
h:
	w = h
	goto i
j:
	if w != 0 {
		f = c
		o = k
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 1 {
		goto r
	}
	y = 6
s:
	d = base.B2i32(y&-3 != 0)
	e = x
	goto k
r:
	if c != 2 {
		f = c
		o = x
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = ac
	goto s
l:
	m.StepsLeft = b - 1
	ae = Fn11071(m, j, e, d)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		H = d
		I = e
		J = 0
		goto b
	}
	n = ae
	goto m
n:
	if n == 3 {
		goto t
	}
	A = 0
u:
	m.StepsLeft = b
	return A
t:
	A = 6
	goto u
o:
	B = 2
	ai = m.G1
	if ai == B {
		goto v
	}
	g = f
	q = 1
	r = B
w:
	aq = m.G1
	if aq == 2 {
		goto x
	}
	s = 0
y:
	ax = m.G1
	C = 0
	if base.B2i32(ax == C)|base.B2i32(s == C) != 0 {
		goto z
	}
	t = g
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(s == 1) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
E:
	G = 1
	aM = m.G1
	if aM == G {
		H = f
		I = o
		J = G
		goto b
	}
	goto p
v:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = an
	q = ao
	r = ap
	goto w
c:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = F
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	goto E
x:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	s = aw
	goto y
z:
	m.StepsLeft = b - 1
	ay = Fn10865(m, g, q, r)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		E = g
		F = 0
		goto c
	}
	t = ay
	goto A
B:
	m.StepsLeft = b - 1
	Fn5257(m, t)
	a = m.M
	b = m.StepsLeft
	D = 1
	aB = m.G1
	if aB == D {
		E = t
		F = D
		goto c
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
}
func Fn11082(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, v, w, x, y, z, e, A, B, C, D, E, F, b, n, o int32
	var p, q, r, G, H, I, J, K, L, N, s, O, P, Q, R, S int32
	var T, U, g, h, i, j, k, l, V, t, W, X, u, Y, Z, aa int32
	var ab, ac, ad, ae, f, af, ag, ah int32
	d = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	b = l0
	n = d
	o = d
	p = d
	q = d
	r = d
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	s = d
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	g = b
	h = n
	i = o
	j = p
	k = q
	l = r
f:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(s == t) != 0 {
		goto g
	}
	u = g
h:
	Y = m.G1
	if Y == 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = A
	n = F
	o = B
	p = C
	q = D
	r = E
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
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 24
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
	s = N
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = *(*int32)(unsafe.Add(a, uint32(b+24)))
	S = *(*int32)(unsafe.Add(a, uint32(b+28)))
	T = *(*int32)(unsafe.Add(a, uint32(b+16)))
	U = *(*int32)(unsafe.Add(a, uint32(b+32)))
	g = U
	h = T
	i = P
	j = Q
	k = R
	l = S
	goto f
g:
	m.StepsLeft = c - 1
	W = Fn10923(m, i, j, 2961, k, l, h, g)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto j
	}
	u = W
	goto h
i:
	m.StepsLeft = c
	return u
}
func Fn11306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, x, y, z, A, c, B, C, D, E, F, g, h, e, k int32
	var l, G, H, I, J, K, L, N, n, O, P, o, Q, R, p, q int32
	var r, S, s, T, i, j, U, t, u, V, W, X, Y, Z, aa, ab int32
	var ac, d, ad, ae, af int32
	var v int64
	f = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	g = l0
	h = l1
	e = l2
	k = f
	l = f
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	n = f
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	i = k
	j = l
f:
	U = m.G1
	t = 0
	if base.B2i32(U == t)|base.B2i32(n == t) != 0 {
		goto g
	}
h:
	W = m.G1
	if W == 0 {
		goto i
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
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = B
	h = C
	e = D
	k = F
	l = E
	goto b
j:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = u
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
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
	n = N
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(e+4)))
	o = 8
	Q = *(*int32)(unsafe.Add(a, uint32(P+o)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+o)))
	p = 16
	q = *(*int32)(unsafe.Add(a, uint32(R+p)))
	v = *(*int64)(unsafe.Add(a, uint32(q+p)))
	r = base.I32_wrap_i64(v)
	if r&1 == 0 {
		goto k
	}
	s = base.I32_wrap_i64(int64(uint64(v)>>40)) & 255
l:
	T = *(*int32)(unsafe.Add(a, uint32(q+8)))
	i = s
	j = T
	goto f
k:
	S = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = S
	goto l
g:
	u = 0
	m.StepsLeft = b - 1
	Fn11290(m, g, h, e, u, i, j)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 10
}
func Fn11357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var j, k, v, e, w, f, x, g, b, h, l, d, n, y, z, o int32
	var p, q, A, B, C, r, D, i, s, E, F, t, u, G int32
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k&8192 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	e = v
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if f&1 == 0 {
		goto c
	}
	g = int32(uint32(f) >> 24)
d:
	if e < g {
		goto e
	}
	b = g
f:
	if b <= 0 {
		goto g
	}
	h = l2 + 12
	if b != 1 {
		goto h
	}
	s = j
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if E&32 == 0 {
		goto j
	}
	t = h
k:
	u = s << 2
	G = *(*int32)(unsafe.Add(a, uint32(u+t)))
	*(*int32)(unsafe.Add(a, uint32(l1+u))) = G
l:
	m.StepsLeft = c
	return b
a:
	e = int32(uint32(k)>>15) & 127
	goto b
c:
	x = *(*int32)(unsafe.Add(a, uint32(f+8)))
	g = x
	goto d
e:
	b = e
	goto f
g:
	m.StepsLeft = c
	return 0
h:
	l = l2 + 20
	d = 4
	n = j
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if y&32 == 0 {
		goto n
	}
	o = h
o:
	p = l1 + d
	q = 4
	A = *(*int32)(unsafe.Add(a, uint32(o+d-q)))
	*(*int32)(unsafe.Add(a, uint32(p-q))) = A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if B&32 == 0 {
		goto p
	}
	r = h
q:
	D = *(*int32)(unsafe.Add(a, uint32(r+d)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	i = n + 2
	if b&2147483646 != i {
		d = d + 8
		n = i
		goto m
	}
	if b&1 == 0 {
		goto l
	}
	s = i
	goto i
n:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	o = z
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	r = C
	goto q
j:
	F = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	t = F
	goto k
}
func Fn11401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, J, K, e, L, N, O, P, f, s, c, j, Q, R int32
	var S, T, U, V, W, k, X, Y, g, Z, aa, l, n, t, u, v int32
	var ab, w, x, ac, h, o, ad, y, z, ae, af, d, p, ag, ah, ai int32
	var q, r, aj, ak, A, al, B, am, C, D, E, F, an, ao, ap, aq int32
	var ar, as, i, at, au, av int32
	G = m.G1
	if G == 2 {
		goto c
	}
	f = l0
	s = l1
	c = l2
	j = l3
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = 0
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	g = s
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	h = f
	o = g
j:
	ad = m.G1
	y = 0
	if base.B2i32(ad == y)|base.B2i32(k == y) != 0 {
		goto k
	}
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	d = h
	p = o
a:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	q = p
	r = c
o:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	B = d
q:
	am = m.G1
	if am == 0 {
		goto r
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
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = L
	s = N
	c = O
	j = P
	goto d
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = F
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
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
	k = W
	goto f
g:
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	g = Y
	goto h
i:
	if g != 0 {
		d = f
		p = g
		goto a
	}
	aa = m.G0
	l = 16
	n = aa - l
	m.G0 = n
	m.StepsLeft = b - 1
	t = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(t+28)))
	v = *(*int32)(unsafe.Add(a, uint32(u+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(u+l)))
	w = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	m.G0 = n + l
	x = base.B2i32(w == v)
	if w == v {
		d = f
		p = x
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[78]))
	h = ac
	o = x
	goto j
k:
	z = 0
	m.StepsLeft = b - 1
	Fn5083(m, h, 25210053, z)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		C = h
		D = o
		E = c
		F = z
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = ah
	r = ai
	goto o
p:
	m.StepsLeft = b - 1
	ak = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, d, q, r)
	a = m.M
	b = m.StepsLeft
	A = 1
	al = m.G1
	if al == A {
		C = d
		D = q
		E = r
		F = A
		goto b
	}
	B = ak
	goto q
r:
	m.StepsLeft = b
	return B
}
func Fn11421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, v, w, x, y, z, b, A, B, C, D, E, F, G, g, o int32
	var c, h, p, q, r, H, I, J, K, L, N, O, s, P, Q, R int32
	var S, T, U, i, j, k, l, n, V, t, W, X, u, Y, Z, aa int32
	var ab, ac, ad, ae, d, af, ag, ah int32
	f = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	g = l0
	o = l1
	c = l2
	h = l3
	p = f
	q = f
	r = f
b:
	H = m.G1
	if H == 2 {
		goto c
	}
	s = f
d:
	P = m.G1
	if P == 0 {
		goto e
	}
	i = o
	j = c
	k = p
	l = q
	n = r
f:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(s == t) != 0 {
		goto g
	}
	u = g
h:
	Y = m.G1
	if Y == 0 {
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
	b = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = A
	o = B
	c = C
	h = D
	p = G
	q = E
	r = F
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 28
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
	s = O
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = *(*int32)(unsafe.Add(a, uint32(c+8)))
	T = *(*int32)(unsafe.Add(a, uint32(c+12)))
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	i = Q
	j = U
	k = T
	l = R
	n = S
	goto f
g:
	m.StepsLeft = e - 1
	W = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, k, j)
	a = m.M
	e = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto j
	}
	u = W
	goto h
i:
	m.StepsLeft = e
	return u
}
func Fn11525(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, h, U, V, W, X, i, r, s, t, Y int32
	var Z, aa, ab, ac, ad, ae, u, af, ag, v, w, x, y, ah, z, A int32
	var B, ai, aj, ak, k, C, l, d, e, D, E, n, al, F, G, am int32
	var an, ao, ap, aq, ar, as, H, at, au, av, aw, ax, ay, az, I, aA int32
	var aB, g, J, aC, c, aD, K, aE, aF, L, aG, o, p, q, aH, N int32
	var aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	i = l0
	r = f
	s = f
	t = f
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	u = f
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	x = 16
	y = w + x
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(i+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+44)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+v)))
	if ai == aj {
		goto j
	}
	k = z
k:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	l = ah
	d = C
	e = k
	D = base.B2i32(k == C)
l:
	if D != 0 {
		goto m
	}
	E = 1
n:
	n = 0
	al = m.G1
	if base.B2i32(al == n)|base.B2i32(u == n) != 0 {
		goto o
	}
	F = n
p:
	if F != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = U
	r = X
	s = V
	t = W
	goto f
t:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	u = ae
	goto h
i:
	l = r
	d = s
	e = t
	D = f
	goto l
j:
	ak = *(*int32)(unsafe.Add(a, uint32(B+48)))
	k = ak
	goto k
m:
	E = af
	goto n
o:
	F = E
	goto p
q:
	G = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	H = G
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	I = G
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	q = H
z:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(I == N) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
a:
	aU = m.G1
	if aU == 1 {
		goto t
	}
	goto r
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = as
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + O
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = az
	goto x
y:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		q = g
		goto z
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	J = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC != 0 {
		p = J
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if aD != K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+188)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aE != aF {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, c, K)
	a = m.M
	b = m.StepsLeft
d:
	L = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(p) {
		J = p
		goto E
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn5113(m, 25173319, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return l
}
func Fn11581(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ay, az, aA, aB, aC, t, aD, aE, aF, i, u, v, aG, aH, aI int32
	var aJ, aK, aL, aM, j, aN, Z, w, aO, aP, aQ, aR, aS, g, aT, aU int32
	var aV, aW, aX, x, y, k, aa, ab, aY, aZ, a0, a1, a2, a3, a4, ac int32
	var a5, a6, z, ad, a7, a8, a9, A, B, ba, ae, bb, bc, af, bd, be int32
	var bf, bg, bh, bi, bj, h, bk, bl, bm, ag, bn, d, bo, ah, bp, ai int32
	var bq, aj, l, C, br, D, bs, bt, bu, bv, bw, E, bx, by, bz, F int32
	var G, H, bA, bB, bC, bD, bE, bF, bG, I, bH, ak, bI, bJ, J, bK int32
	var bL, al, bM, e, bN, am, an, bO, bP, bQ, bR, bS, bT, K, bU, bV int32
	var bW, ao, ap, bX, L, bY, bZ, f, b0, b1, b2, b3, b4, N, b5, b6 int32
	var b7, c, aq, ar, b8, b9, ca, cb, cc, cd, ce, as, cf, cg, O, at int32
	var P, au, ch, n, ci, Q, cj, ck, R, cl, o, av, S, cm, p, cn int32
	var co, cp, aw, cq, cr, q, cs, ax, ct, cu, r, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, T, cF, cG, cH, cI, cJ, U, V, W, X, cK int32
	var cL, cM, cN, cO, cP, Y, cQ, cR, cS int32
	var cT int64
	s = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	i = l0
	u = s
	v = s
i:
	aG = m.G1
	if aG == 2 {
		goto j
	}
	j = s
k:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(j == Z) != 0 {
		goto l
	}
	d = i
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	l = u
	C = v
o:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	L = C
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
s:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	cJ = m.G1
	if cJ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = aD
	u = aF
	v = aE
	goto i
b:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = X
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = W
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	m.StepsLeft = b
	return 0
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	j = aM
	goto k
l:
	w = 0
	aO = m.G1
	if aO == 2 {
		goto w
	}
	x = i
	y = 8
	k = 27877108
	aa = w
	ab = w
x:
	aY = m.G1
	if aY == 2 {
		goto y
	}
	ac = w
z:
	a5 = m.G1
	if a5 == 0 {
		goto A
	}
	A = aa
	B = ab
B:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(ac == ae) != 0 {
		goto C
	}
	af = k
D:
	bd = m.G1
	if bd == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		U = i
		V = u
		W = v
		X = 0
		goto b
	}
	d = ag
	goto m
w:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	x = aT
	y = aU
	k = aV
	aa = aX
	ab = aW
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
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	ag = 0
	goto c
y:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ac = a4
	goto z
A:
	a6 = m.G0
	z = a6 - 16
	m.G0 = z
	m.StepsLeft = b - 1
	ad = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ad
	a7 = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+328)))
	A = a9
	B = z
	goto B
C:
	m.StepsLeft = b - 1
	bb = Fn5660(m, A, x, y, k)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto F
	}
	af = bb
	goto D
E:
	m.G0 = B + 16
	ag = af
	goto c
n:
	ah = d + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	ai = bp & 1
	if ai != 0 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = bq
H:
	l = aj
	C = ai
	goto o
G:
	aj = ah
	goto H
p:
	D = 0
	bs = m.G1
	if bs == 2 {
		goto I
	}
	F = 27877172
	G = D
	H = D
J:
	bA = m.G1
	if bA == 2 {
		goto K
	}
	I = D
L:
	bH = m.G1
	ak = 0
	if base.B2i32(bH == ak)|base.B2i32(I == ak) != 0 {
		goto M
	}
	J = H
N:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(I == 1) != 0 {
		goto O
	}
	e = G
P:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = 1
	bX = m.G1
	if bX == ap {
		U = d
		V = l
		W = C
		X = ap
		goto b
	}
	L = ao
	goto q
I:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	by = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = bx
	G = bz
	H = by
	goto J
e:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = an
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(K))) = F
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = am
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	ao = 0
	goto d
K:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	I = bG
	goto L
M:
	m.StepsLeft = b - 1
	bI = Fn5822(m, 48)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		am = H
		an = 0
		goto e
	}
	J = bI
	goto N
O:
	m.StepsLeft = b - 1
	bL = Fn5822(m, 24)
	a = m.M
	b = m.StepsLeft
	al = 1
	bM = m.G1
	if bM == al {
		am = J
		an = al
		goto e
	}
	e = bL
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(e))) = 770
	ao = e
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	goto s
t:
	f = 0
	b0 = m.G1
	if b0 == 2 {
		goto R
	}
	c = d
	aq = f
	ar = f
S:
	b8 = m.G1
	if b8 == 2 {
		goto T
	}
	as = f
U:
	cf = m.G1
	if cf == 0 {
		goto V
	}
	o = aq
	av = f
	S = ar
W:
	cm = m.G1
	if cm == 0 {
		goto X
	}
	q = o
Y:
	cs = m.G1
	ax = 0
	if base.B2i32(cs == ax)|base.B2i32(as == ax) != 0 {
		goto Z
	}
aa:
	cu = m.G1
	if cu == 0 {
		goto ab
	}
a:
	cx = m.G1
	if cx == 0 {
		goto ac
	}
f:
	cI = m.G1
	if cI == 1 {
		U = d
		V = l
		W = L
		X = 2
		goto b
	}
	goto u
R:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c = b5
	aq = b6
	ar = b7
	goto S
ad:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	goto f
T:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	as = ce
	goto U
V:
	cg = m.G0
	O = cg - 16
	m.G0 = O
	at = *(*int32)(unsafe.Add(a, _consts[14]))
	if at == 0 {
		goto ae
	}
	n = at
af:
	if n != 0 {
		goto ag
	}
ah:
	Q = n
g:
	m.StepsLeft = b - 1
	cj = Fn5629(m, Q)
	a = m.M
	b = m.StepsLeft
	R = cj
ai:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(R+1400))))
	o = R
	av = base.B2i32(cl != 1)
	S = O
	goto W
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(n+328)))
	R = ck
	goto ai
ae:
	m.StepsLeft = b - 1
	P = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	if P == 0 {
		Q = f
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if au == 0 {
		Q = f
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(au+12)))
	n = ch
	goto af
ag:
	ci = *(*int32)(unsafe.Add(a, _consts[44]))
	if ci == 0 {
		goto aj
	}
	goto ah
X:
	if av != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if cn != 0 {
		goto ak
	}
al:
	cT = *(*int64)(unsafe.Add(a, uint32(p+8)))
	cp = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aw = base.I32_wrap_i64(int64(uint64(cT*base.I64_extend_i32_u(c-cp)) >> 48))
	cq = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(aw)>>3)&8188+316)))
	if int32(uint32(cq)>>(uint(aw)%32))&1 == 0 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cr&2 != 0 {
		goto a
	}
	q = o + 1328
	goto Y
ak:
	co = *(*int32)(unsafe.Add(a, uint32(p+36)))
	if co != o {
		goto a
	}
	goto al
Z:
	m.StepsLeft = b - 1
	Fn5665(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto ad
	}
	goto aa
ab:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(cv<<2+r+8))) = c
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cw + 1
	goto a
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cy | 512
	m.G0 = S + 16
	goto f
v:
	m.StepsLeft = b
	return d
}
func Fn11597(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ay, az, aA, aB, aC, t, aD, aE, aF, i, u, v, aG, aH, aI int32
	var aJ, aK, aL, aM, j, aN, Z, w, aO, aP, aQ, aR, aS, g, aT, aU int32
	var aV, aW, aX, x, y, k, aa, ab, aY, aZ, a0, a1, a2, a3, a4, ac int32
	var a5, a6, z, ad, a7, a8, a9, A, B, ba, ae, bb, bc, af, bd, be int32
	var bf, bg, bh, bi, bj, h, bk, bl, bm, ag, bn, d, bo, ah, bp, ai int32
	var bq, aj, l, C, br, D, bs, bt, bu, bv, bw, E, bx, by, bz, F int32
	var G, H, bA, bB, bC, bD, bE, bF, bG, I, bH, ak, bI, bJ, J, bK int32
	var bL, al, bM, e, bN, am, an, bO, bP, bQ, bR, bS, bT, K, bU, bV int32
	var bW, ao, ap, bX, L, bY, bZ, f, b0, b1, b2, b3, b4, N, b5, b6 int32
	var b7, c, aq, ar, b8, b9, ca, cb, cc, cd, ce, as, cf, cg, O, at int32
	var P, au, ch, n, ci, Q, cj, ck, R, cl, o, av, S, cm, p, cn int32
	var co, cp, aw, cq, cr, q, cs, ax, ct, cu, r, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, T, cF, cG, cH, cI, cJ, U, V, W, X, cK int32
	var cL, cM, cN, cO, cP, Y, cQ, cR, cS int32
	var cT int64
	s = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	i = l0
	u = s
	v = s
i:
	aG = m.G1
	if aG == 2 {
		goto j
	}
	j = s
k:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(j == Z) != 0 {
		goto l
	}
	d = i
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	l = u
	C = v
o:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	L = C
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
s:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	cJ = m.G1
	if cJ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = aD
	u = aF
	v = aE
	goto i
b:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = X
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = W
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	m.StepsLeft = b
	return 0
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	j = aM
	goto k
l:
	w = 0
	aO = m.G1
	if aO == 2 {
		goto w
	}
	x = i
	y = 4
	k = 27877180
	aa = w
	ab = w
x:
	aY = m.G1
	if aY == 2 {
		goto y
	}
	ac = w
z:
	a5 = m.G1
	if a5 == 0 {
		goto A
	}
	A = aa
	B = ab
B:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(ac == ae) != 0 {
		goto C
	}
	af = k
D:
	bd = m.G1
	if bd == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		U = i
		V = u
		W = v
		X = 0
		goto b
	}
	d = ag
	goto m
w:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	x = aT
	y = aU
	k = aV
	aa = aX
	ab = aW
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
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	ag = 0
	goto c
y:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ac = a4
	goto z
A:
	a6 = m.G0
	z = a6 - 16
	m.G0 = z
	m.StepsLeft = b - 1
	ad = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ad
	a7 = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+328)))
	A = a9
	B = z
	goto B
C:
	m.StepsLeft = b - 1
	bb = Fn5660(m, A, x, y, k)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto F
	}
	af = bb
	goto D
E:
	m.G0 = B + 16
	ag = af
	goto c
n:
	ah = d + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	ai = bp & 1
	if ai != 0 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = bq
H:
	l = aj
	C = ai
	goto o
G:
	aj = ah
	goto H
p:
	D = 0
	bs = m.G1
	if bs == 2 {
		goto I
	}
	F = 27877244
	G = D
	H = D
J:
	bA = m.G1
	if bA == 2 {
		goto K
	}
	I = D
L:
	bH = m.G1
	ak = 0
	if base.B2i32(bH == ak)|base.B2i32(I == ak) != 0 {
		goto M
	}
	J = H
N:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(I == 1) != 0 {
		goto O
	}
	e = G
P:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = 1
	bX = m.G1
	if bX == ap {
		U = d
		V = l
		W = C
		X = ap
		goto b
	}
	L = ao
	goto q
I:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	by = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = bx
	G = bz
	H = by
	goto J
e:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = an
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(K))) = F
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = am
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	ao = 0
	goto d
K:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	I = bG
	goto L
M:
	m.StepsLeft = b - 1
	bI = Fn5822(m, 48)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		am = H
		an = 0
		goto e
	}
	J = bI
	goto N
O:
	m.StepsLeft = b - 1
	bL = Fn5822(m, 24)
	a = m.M
	b = m.StepsLeft
	al = 1
	bM = m.G1
	if bM == al {
		am = J
		an = al
		goto e
	}
	e = bL
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(e))) = 770
	ao = e
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	goto s
t:
	f = 0
	b0 = m.G1
	if b0 == 2 {
		goto R
	}
	c = d
	aq = f
	ar = f
S:
	b8 = m.G1
	if b8 == 2 {
		goto T
	}
	as = f
U:
	cf = m.G1
	if cf == 0 {
		goto V
	}
	o = aq
	av = f
	S = ar
W:
	cm = m.G1
	if cm == 0 {
		goto X
	}
	q = o
Y:
	cs = m.G1
	ax = 0
	if base.B2i32(cs == ax)|base.B2i32(as == ax) != 0 {
		goto Z
	}
aa:
	cu = m.G1
	if cu == 0 {
		goto ab
	}
a:
	cx = m.G1
	if cx == 0 {
		goto ac
	}
f:
	cI = m.G1
	if cI == 1 {
		U = d
		V = l
		W = L
		X = 2
		goto b
	}
	goto u
R:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c = b5
	aq = b6
	ar = b7
	goto S
ad:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	goto f
T:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	as = ce
	goto U
V:
	cg = m.G0
	O = cg - 16
	m.G0 = O
	at = *(*int32)(unsafe.Add(a, _consts[14]))
	if at == 0 {
		goto ae
	}
	n = at
af:
	if n != 0 {
		goto ag
	}
ah:
	Q = n
g:
	m.StepsLeft = b - 1
	cj = Fn5629(m, Q)
	a = m.M
	b = m.StepsLeft
	R = cj
ai:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(R+1400))))
	o = R
	av = base.B2i32(cl != 1)
	S = O
	goto W
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(n+328)))
	R = ck
	goto ai
ae:
	m.StepsLeft = b - 1
	P = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	if P == 0 {
		Q = f
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if au == 0 {
		Q = f
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(au+12)))
	n = ch
	goto af
ag:
	ci = *(*int32)(unsafe.Add(a, _consts[44]))
	if ci == 0 {
		goto aj
	}
	goto ah
X:
	if av != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if cn != 0 {
		goto ak
	}
al:
	cT = *(*int64)(unsafe.Add(a, uint32(p+8)))
	cp = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aw = base.I32_wrap_i64(int64(uint64(cT*base.I64_extend_i32_u(c-cp)) >> 48))
	cq = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(aw)>>3)&8188+316)))
	if int32(uint32(cq)>>(uint(aw)%32))&1 == 0 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cr&2 != 0 {
		goto a
	}
	q = o + 1328
	goto Y
ak:
	co = *(*int32)(unsafe.Add(a, uint32(p+36)))
	if co != o {
		goto a
	}
	goto al
Z:
	m.StepsLeft = b - 1
	Fn5665(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto ad
	}
	goto aa
ab:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(cv<<2+r+8))) = c
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cw + 1
	goto a
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cy | 512
	m.G0 = S + 16
	goto f
v:
	m.StepsLeft = b
	return d
}
func Fn11709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, f, A, g, h, B, C, i, D, E int32
	var j, F, G, k, l, H, I, J, d, K, n, o, L, N, O, P int32
	var Q, R, S, p, T, U, V, W, X, Y, Z, q, aa, ab, c, e int32
	var ac, r, ad, ae, af, ag, ah, ai, aj, ak, s, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw int32
	_ = ad
	t = m.G1
	if t == 2 {
		goto c
	}
	f = 0
d:
	A = m.G1
	g = 0
	if base.B2i32(A == g)&base.B2i32(g <= l1) != 0 {
		goto e
	}
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(f == n) != 0 {
		goto f
	}
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	m.StepsLeft = b
	return 0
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
	h = 0
	if l1 == h {
		d = h
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[79]))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[80]))))
	if i == 0 {
		goto j
	}
	if l1 == 1 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[79]))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(E+i<<4)+uint32(_consts[80]))))
	if j == 0 {
		goto k
	}
	if l1 == 2 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[79]))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(G+j<<4)+uint32(_consts[80]))))
	if k == 0 {
		goto l
	}
	if l1 == 3 {
		goto a
	}
	l = 4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[79]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+k<<(uint(l)%32))+uint32(_consts[80]))))
	if J == 0 {
		d = l
		goto b
	}
a:
	d = 0
b:
	m.StepsLeft = b
	return d
j:
	m.StepsLeft = b
	return 1
k:
	m.StepsLeft = b
	return 2
l:
	m.StepsLeft = b
	return 3
f:
	o = 0
	L = m.G1
	if L == 2 {
		goto m
	}
	p = o
n:
	T = m.G1
	if T == 2 {
		goto o
	}
	q = o
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
	e = p
r:
	ac = m.G1
	r = 0
	if base.B2i32(ac == r)|base.B2i32(q == r) != 0 {
		goto s
	}
t:
	af = m.G1
	if af == 0 {
		goto u
	}
v:
	aq = m.G1
	if aq == 1 {
		goto i
	}
	goto g
m:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	p = S
	goto n
w:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + s
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = e
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + s
	goto v
o:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	q = Z
	goto p
q:
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 365
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25246636
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25299550
	*(*int32)(unsafe.Add(a, uint32(c))) = 25342842
	e = c
	goto r
s:
	m.StepsLeft = b - 1
	ad = Fn12694(m, 28479568, 25402852, e)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto w
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn12547(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, F, G, H, I, J, d, K, L, N, O, P, h, i, j, k int32
	var l, Q, R, S, T, U, V, W, n, X, s, Y, Z, b, aa, ab int32
	var o, ac, ad, ae, af, ag, t, ah, ai, p, q, aj, ak, al, am, an int32
	var ao, ap, r, aq, u, ar, as, e, at, au, av, v, aw, w, ax, x int32
	var y, ay, az, aA, aB, aC, aD, z, aE, aF, aG, A, B, aH, C, aI int32
	var aJ, D, E, aK, aL, aM, aN, aO, aP, f, aQ, aR, aS int32
	g = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	h = l0
	i = l1
	j = l2
	k = g
	l = g
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	n = g
g:
	X = m.G1
	s = 0
	if base.B2i32(X == s)|base.B2i32(n == s) != 0 {
		goto h
	}
	b = k
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
k:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(n == 1) != 0 {
		goto l
	}
	C = l
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 20
	J = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = K
	i = P
	j = L
	k = N
	l = O
	goto e
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = E
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	m.StepsLeft = c
	return 0
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	n = W
	goto g
h:
	m.StepsLeft = c - 1
	Y = Fn5822(m, 32)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		D = k
		E = 0
		goto a
	}
	b = Y
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto k
l:
	o = 0
	ac = m.G1
	if ac == 2 {
		goto o
	}
	p = o
	q = o
p:
	aj = m.G1
	if aj == 2 {
		goto q
	}
	r = o
r:
	aq = m.G1
	u = 0
	if base.B2i32(aq == u)|base.B2i32(r == u) != 0 {
		goto s
	}
	e = p
t:
	at = m.G1
	if at == 0 {
		goto u
	}
v:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	w = q
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = 1
	aH = m.G1
	if aH == B {
		D = b
		E = B
		goto a
	}
	C = A
	goto m
o:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	p = ah
	q = ai
	goto p
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = y
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(z))) = x
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 8
	A = 0
	goto b
q:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	r = ap
	goto r
s:
	m.StepsLeft = c - 1
	ar = Fn5822(m, 12)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		x = p
		y = 0
		goto c
	}
	e = ar
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(e))) = 4398046511104
	goto v
w:
	m.StepsLeft = c - 1
	av = Fn5822(m, 1024)
	a = m.M
	c = m.StepsLeft
	v = 1
	aw = m.G1
	if aw == v {
		x = e
		y = v
		goto c
	}
	w = av
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	A = e
	goto b
n:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	m.StepsLeft = c
	return b
}
func Fn12359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, y, z, A, B, c, C, D, E, F, G, H, g, h, d int32
	var p, q, r, I, J, K, L, N, O, P, i, Q, R, S, T, j int32
	var k, l, U, s, V, W, n, X, Y, o, Z, aa, t, ab, u, v int32
	var w, ac, ad, ae, af, ag, ah, e, ai, aj, ak int32
	_ = aa
	f = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	g = l0
	h = l1
	d = l2
	p = f
	q = f
	r = f
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	i = f
f:
	Q = m.G1
	if Q == 0 {
		goto g
	}
	j = p
	k = q
	l = r
h:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(i == s) != 0 {
		goto i
	}
	n = h
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	o = g
l:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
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
	h = H
	d = D
	p = E
	q = F
	r = G
	goto d
b:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 24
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
	i = P
	goto f
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	j = T
	k = R
	l = S
	goto h
i:
	m.StepsLeft = b - 1
	V = Fn12312(m, g, h, j, k, l)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		u = g
		v = h
		w = 0
		goto b
	}
	n = V
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	o = Y
	goto l
m:
	m.StepsLeft = b - 1
	aa = Fn4031(m, o, n)
	a = m.M
	b = m.StepsLeft
	t = 1
	ab = m.G1
	if ab == t {
		u = o
		v = n
		w = t
		goto b
	}
	goto a
	goto a
}
func Fn12493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, x, y, z, A, d, B, C, D, E, i, c, n, o, F int32
	var G, H, I, J, K, L, p, N, O, j, P, e, k, f, Q, q int32
	var R, S, l, T, r, s, U, V, W, X, Y, Z, g, aa, ab, ac int32
	var t, u, v, ad int64
	h = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	i = l0
	c = l1
	n = h
	o = h
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	p = h
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	e = i
	k = n
	f = o
f:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	l = e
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
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = B
	c = C
	n = E
	o = D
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
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 16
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
	p = L
	goto d
e:
	O = m.G0
	j = O - 16
	m.G0 = j
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	e = P
	k = j + 8
	f = j
	goto f
g:
	m.StepsLeft = b - 1
	R = Fn12513(m, e, k)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	l = R
	goto h
i:
	if l != 0 {
		goto k
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	t = *(*int64)(unsafe.Add(a, uint32(f)+8))
	u = 1000000000
	v = base.I64_div_u_s(t, u)
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	ad = t - v*u
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ad)
	s = r
l:
	m.G0 = f + 16
	m.StepsLeft = b
	return s
k:
	*(*int32)(unsafe.Add(a, _consts[51])) = l
	s = -1
	goto l
}
func Fn12537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, N, O, P, Q, R, d, S, T, U, V, W, X, Y, h, l int32
	var c, n, o, p, x, Z, aa, ab, ac, ad, ae, af, y, ag, ah, i int32
	var ai, j, aj, z, k, ak, q, f, A, B, C, D, r, E, F, G int32
	var s, H, I, al, g, J, t, am, K, an, ao, L, ap, aq, ar, as int32
	var at, au, av, e, aw, ax, ay int32
	var az, aA, u, v int64
	w = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	h = l0
	l = l1
	c = l2
	n = l3
	u = l4
	v = l5
	o = l6
	p = l7
	x = w
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	y = w
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	t = x
h:
	am = m.G1
	K = 0
	if base.B2i32(am == K)|base.B2i32(y == K) != 0 {
		goto i
	}
	L = h
j:
	ap = m.G1
	if ap == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 44
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	X = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h = S
	l = T
	c = U
	n = V
	u = az
	v = aA
	o = W
	p = X
	x = Y
	goto d
l:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = t
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 44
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
	y = af
	goto f
g:
	if c&3 == 0 {
		f = c
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah == 0 {
		goto m
	}
	i = c + 1
	if i&3 == 0 {
		f = i
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ai == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		f = j
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aj == 0 {
		g = j
		goto b
	}
	z = 3
	k = c + z
	if k&z == 0 {
		f = k
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ak == 0 {
		g = k
		goto b
	}
	q = c + 4
	if q&3 != 0 {
		g = q
		goto b
	}
	f = q
a:
	A = f - 5
	B = f - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 4
	D = A + C
	r = B + C
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = r
		goto n
	}
	G = D
	s = r
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	I = G + H
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if al != 0 {
		G = I
		s = s + H
		goto o
	}
	g = I
b:
	J = g - c
p:
	t = J
	goto h
m:
	J = 0
	goto p
i:
	m.StepsLeft = b - 1
	an = m.Wasi_snapshot_preview1.Path_open(m, h, l, c, t, n, u, v, o, p)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto l
	}
	L = an
	goto j
k:
	m.StepsLeft = b
	return L & 65535
}
func Fn12552(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aa, ab, ac, ad, ae, s, af, ag, ah, g, h, F, ai, e, aj int32
	var ak, al, am, an, ao, ap, i, aq, G, ar, as, d, at, au, H, I int32
	var av, j, aw, ax, ay, az, aA, k, aB, aC, aD, aE, l, J, K, L int32
	var aF, aG, aH, aI, aJ, aK, aL, N, aM, O, P, t, c, u, aN, v int32
	var n, w, aO, Q, aP, aQ, o, aR, aS, R, S, aT, aU, aV, aW, aX int32
	var aY, aZ, p, a0, a1, a2, q, T, a3, f, a4, U, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, r, bd, be, bf, bg, bh, bi, bj, x, bk, V, bl int32
	var bm, bn, W, bo, y, bp, X, bq, br, bs, bt, bu, Y, bv, bw, bx int32
	var by, bz, bA, bB, Z, z, bC, A, B, C, bD, bE, bF, bG, bH, bI int32
	var D, bJ, bK, bL int32
	E = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	g = l0
	h = l1
	F = E
g:
	ai = m.G1
	if ai != 0 {
		goto h
	}
	e = 0
i:
	aj = m.G1
	if aj == 2 {
		goto j
	}
	i = E
k:
	aq = m.G1
	G = 0
	if base.B2i32(aq == G)|base.B2i32(i == G) != 0 {
		goto l
	}
	d = h
m:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto n
	}
	H = base.B2i32(d == -1)
o:
	if H != 0 {
		goto p
	}
	I = 1
q:
	if I == 0 {
		z = e
		goto d
	}
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	f = e
s:
	a4 = m.G1
	if f != 0 {
		goto t
	}
	U = 1
u:
	if U == 0 {
		z = f
		goto d
	}
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	bB = m.G1
	if bB != 0 {
		goto x
	}
	Z = 0
y:
	z = Z
d:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = af
	h = ah
	F = ag
	goto g
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = C
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	m.StepsLeft = b
	return 0
h:
	e = F
	goto i
j:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	i = ap
	goto k
l:
	m.StepsLeft = b - 1
	ar = Fn12548(m, g, h, 67117060)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		A = h
		B = e
		C = 0
		goto b
	}
	d = ar
	goto m
n:
	H = g
	goto o
p:
	I = at
	goto q
r:
	j = 0
	aw = m.G1
	if aw == 2 {
		goto A
	}
	l = d
	J = j
	K = j
	L = j
B:
	aF = m.G1
	if aF == 2 {
		goto C
	}
	N = j
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	t = J
	c = K
	u = L
F:
	aN = m.G1
	if aN == 0 {
		goto G
	}
	n = t
	w = u
H:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(N == Q) != 0 {
		goto I
	}
	o = n
J:
	aR = m.G1
	if aR == 0 {
		goto K
	}
	R = o
L:
	S = R
M:
	aT = m.G1
	if aT == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	T = 1
	a3 = m.G1
	if a3 == T {
		A = d
		B = e
		C = T
		goto b
	}
	f = q
	goto s
A:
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
	J = aD
	K = aC
	L = aE
	goto B
O:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	q = 0
	goto a
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	N = aL
	goto D
E:
	m.StepsLeft = b - 1
	O = Fn12755(m, 40)
	a = m.M
	b = m.StepsLeft
	P = 0
	t = P
	c = O
	u = base.B2i32(O == P)
	goto F
G:
	if u != 0 {
		S = t
		goto M
	}
	m.StepsLeft = b - 1
	v = Fn12755(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if v != 0 {
		n = v
		w = c + 28
		goto H
	}
	m.StepsLeft = b - 1
	Fn12758(m, c)
	a = m.M
	b = m.StepsLeft
	q = 0
	goto a
I:
	m.StepsLeft = b - 1
	aP = Fn12527(m, l, n, 4096, 0, w)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto O
	}
	o = aP
	goto J
K:
	if o == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = l
		R = c
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12758(m, aS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12758(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[51])) = o
	q = 0
	goto a
N:
	q = S
	goto a
t:
	U = a4
	goto u
v:
	a6 = m.G1
	if a6 == 2 {
		goto P
	}
	r = d
Q:
	bd = m.G1
	if bd == 2 {
		goto R
	}
	x = 0
S:
	bk = m.G1
	V = 0
	if base.B2i32(bk == V)|base.B2i32(x == V) != 0 {
		goto T
	}
U:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(x == 1) != 0 {
		goto V
	}
	y = r
W:
	bp = m.G1
	if bp == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bA = m.G1
	if bA == 1 {
		A = d
		B = f
		C = 2
		goto b
	}
	goto w
P:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	r = bc
	goto Q
e:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = X
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + Y
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = r
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + Y
	goto c
R:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	x = bj
	goto S
T:
	m.StepsLeft = b - 1
	Fn12592(m)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		X = 0
		goto e
	}
	goto U
V:
	m.StepsLeft = b - 1
	bn = Fn12516(m, r)
	a = m.M
	b = m.StepsLeft
	W = 1
	bo = m.G1
	if bo == W {
		X = W
		goto e
	}
	y = bn
	goto W
X:
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = y
	goto c
x:
	Z = f
	goto y
z:
	m.StepsLeft = b
	return z
}
func Fn12648(m *base.Module, l0 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, y, h int64
	var c, l, n int32
	var z, A, B, o, p, q, C, D, d, i, E, F, G, H, I, j float64
	var r, k, s, e, t, u, v, w, x float64
	f = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if uint32(c-969) < 63 {
		goto b
	}
	if uint32(c) < 969 {
		goto c
	}
	if uint32(c) < 1033 {
		l = 0
		goto a
	}
	if f == -4503599627370496 {
		goto d
	}
	if c == 2047 {
		goto e
	}
	if f < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	A = Fn12645(m, 0, float64(3.105036184601418e+231))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return A
a:
	B = *(*float64)(unsafe.Add(b, _consts[81]))
	o = *(*float64)(unsafe.Add(b, _consts[82]))
	p = base.F64_add(base.F64_mul(l0, B), o)
	q = base.F64_sub(p, o)
	C = *(*float64)(unsafe.Add(b, _consts[83]))
	D = *(*float64)(unsafe.Add(b, _consts[84]))
	d = base.F64_add(base.F64_mul(q, C), base.F64_add(base.F64_mul(q, D), l0))
	i = base.F64_mul(d, d)
	E = *(*float64)(unsafe.Add(b, _consts[85]))
	F = *(*float64)(unsafe.Add(b, _consts[86]))
	G = *(*float64)(unsafe.Add(b, _consts[87]))
	H = *(*float64)(unsafe.Add(b, _consts[88]))
	g = base.I64_reinterpret_f64(p)
	n = base.I32_wrap_i64(g) << 4 & 2032
	I = *(*float64)(unsafe.Add(b, uint32(n)+uint32(_consts[89])))
	j = base.F64_add(base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(d, E), F)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(d, G), H)), base.F64_add(I, d)))
	y = *(*int64)(unsafe.Add(b, uint32(n)+uint32(_consts[90])))
	h = y + g<<45
	if l == 0 {
		goto g
	}
	x = base.F64_reinterpret_i64(h)
	m.StepsLeft = a
	return base.F64_add(base.F64_mul(x, j), x)
b:
	l = c
	goto a
c:
	m.StepsLeft = a
	return float64(1)
d:
	m.StepsLeft = a
	return float64(0)
e:
	m.StepsLeft = a
	return base.F64_add(l0, float64(1))
f:
	m.StepsLeft = a - 1
	z = Fn12645(m, 0, float64(1.2882297539194267e-231))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return z
g:
	if g&2147483648 == 0 {
		goto h
	}
	k = base.F64_reinterpret_i64(h + 4602678819172646912)
	s = base.F64_mul(k, j)
	e = base.F64_add(s, k)
	if base.F64_lt(e, float64(1)) != 0 {
		goto i
	}
	v = e
j:
	w = base.F64_mul(v, float64(2.2250738585072014e-308))
k:
	m.StepsLeft = a
	return w
h:
	r = base.F64_reinterpret_i64(h - 4544132024016830464)
	w = base.F64_mul(base.F64_add(base.F64_mul(r, j), r), float64(5.486124068793689e+303))
	goto k
i:
	t = float64(1)
	u = base.F64_add(e, t)
	v = base.F64_add(base.F64_add(u, base.F64_add(base.F64_add(s, base.F64_sub(k, e)), base.F64_add(e, base.F64_sub(t, u)))), float64(-1))
	goto j
}
func Fn12686(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, q, r, s, t, u, i, v, w, b, j, x, y, z, A, B int32
	var C, D, k, E, l, F, G, d, H, I, e, J, n, f, K, L int32
	var N, g, O, P, o, Q, R, S, T, U, V, p, W, X, Y int32
	_ = K
	h = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	b = l0
	j = h
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	k = h
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	d = j
g:
	H = m.G1
	if H == 0 {
		goto h
	}
	e = d
i:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(k == n) != 0 {
		goto j
	}
a:
	N = m.G1
	if N == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = v
	j = w
	goto c
l:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 8
	m.StepsLeft = c
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l | (l - 1)
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = base.B2i32(F == G)
	goto g
h:
	if d != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = I
	goto i
j:
	f = 0
	m.StepsLeft = c - 1
	K = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, b, f, f)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto l
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&4 == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+40))
		P = *(*int32)(unsafe.Add(a, uint32(b)+44))
		o = O + P
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		m.StepsLeft = c
		return g << 27 >> 31
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g | 32
	m.StepsLeft = c
	return -1
}
func Fn12710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, t, u, v, w, x, e, y, z, A, B, d, h, i, o, C int32
	var D, E, F, G, H, I, p, J, K, b, j, k, q, l, f, L int32
	var r, N, O, s, P, Q, R, S, T, U, V, g, W, X, Y int32
	n = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	d = l1
	h = l2
	i = l3
	o = n
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	p = n
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	l = d
	f = o
f:
	L = m.G1
	r = 0
	if base.B2i32(L == r)|base.B2i32(p == r) != 0 {
		goto g
	}
	s = l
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
	d = y
	h = z
	i = A
	o = B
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
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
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
	p = I
	goto d
e:
	K = m.G0
	b = K - 128
	m.G0 = b
	if d != 0 {
		goto k
	}
	j = b + 126
l:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	k = 0
	q = d - base.B2i32(d != k)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	base.MemoryFill(m, b, k, int32(112))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5386
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 127
	l = q
	f = b
	goto f
k:
	j = l0
	goto l
g:
	m.StepsLeft = c - 1
	N = Fn12460(m, f, h, i)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	s = N
	goto h
i:
	m.G0 = f + 128
	m.StepsLeft = c
	return s
}
func Fn12721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var k, s, t, u, v, w, f, x, y, z, A, c, h, i, l, B int32
	var C, D, E, F, G, H, n, I, J, b, o, d, K, p, q, L int32
	var N, O, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var aa, j, ab, r int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	c = l0
	h = l1
	i = l2
	l = k
	j = 0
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
	d = l
f:
	K = m.G1
	p = 0
	if base.B2i32(K == p)|base.B2i32(n == p) != 0 {
		goto g
	}
	r = j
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
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 24
	w = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int64)(unsafe.Add(a, uint32(f)+16))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = x
	h = A
	i = y
	l = z
	j = aa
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
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 24
	m.StepsLeft = e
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
	b = J - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	o = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_s(c - c)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	d = b
	goto f
g:
	q = 1
	m.StepsLeft = e - 1
	ab = Fn12720(m, d, i, q, 4294967295)
	a = m.M
	e = m.StepsLeft
	L = m.G1
	if L == q {
		goto j
	}
	r = ab
	goto h
i:
	if h != 0 {
		goto k
	}
l:
	m.G0 = d + 112
	m.StepsLeft = e
	return base.I32_wrap_i64(r)
k:
	O = *(*int32)(unsafe.Add(a, uint32(d)+96))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(h))) = O + (P - Q + c)
	goto l
}
func Fn12722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var k, s, t, u, v, w, f, x, y, z, A, c, h, i, l, B int32
	var C, D, E, F, G, H, n, I, J, b, o, d, K, p, q, L int32
	var N, O, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var aa, j, ab, r int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	c = l0
	h = l1
	i = l2
	l = k
	j = 0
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
	d = l
f:
	K = m.G1
	p = 0
	if base.B2i32(K == p)|base.B2i32(n == p) != 0 {
		goto g
	}
	r = j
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
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 24
	w = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int64)(unsafe.Add(a, uint32(f)+16))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = x
	h = A
	i = y
	l = z
	j = aa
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
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 24
	m.StepsLeft = e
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
	b = J - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	o = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_s(c - c)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	d = b
	goto f
g:
	q = 1
	m.StepsLeft = e - 1
	ab = Fn12720(m, d, i, q, 2147483648)
	a = m.M
	e = m.StepsLeft
	L = m.G1
	if L == q {
		goto j
	}
	r = ab
	goto h
i:
	if h != 0 {
		goto k
	}
l:
	m.G0 = d + 112
	m.StepsLeft = e
	return base.I32_wrap_i64(r)
k:
	O = *(*int32)(unsafe.Add(a, uint32(d)+96))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(h))) = O + (P - Q + c)
	goto l
}
