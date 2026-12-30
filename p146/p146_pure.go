package p146

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p136"
	"math"
	"unsafe"
)

func Fn94(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, G, H, I, J, K, n, L, N, O, c, f, v, P, Q, R int32
	var S, T, U, V, l, W, e, X, Y, w, x, g, h, y, Z, o int32
	var z, aa, A, ab, ac, ad, B, ae, d, af, ag, ah, ai, aj, i, j int32
	var ak, C, al, am, D, E, F, an, ao, p, ap, aq, ar, q, r, s int32
	var t, as, at, au, av, aw, ax, u, ay, az, aA int32
	k = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	c = l0
	f = k
	v = k
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	l = k
g:
	W = m.G1
	if W != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	g = f
	h = e
	y = k
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
m:
	aa = m.G1
	A = 0
	if base.B2i32(aa == A)|base.B2i32(l == A) != 0 {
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
	i = g
	j = h
a:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	am = m.G1
	if am == 0 {
		goto u
	}
	D = c
	E = i
	F = j
v:
	an = m.G1
	if an == 0 {
		goto w
	}
	p = D
x:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	ar = m.G1
	if ar == 0 {
		goto A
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
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = L
	f = O
	v = N
	goto e
b:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = t
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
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
	l = V
	goto g
h:
	e = v
	goto i
j:
	if e != 0 {
		i = f
		j = e
		goto a
	}
	if c&3 != 0 {
		i = f
		j = e
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		i = f
		j = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = w & -2
	g = w
	h = x
	y = x
	goto k
l:
	o = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 25588672 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if z != 0 {
		o = z
		goto B
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5076(m, h, 25588672)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		q = c
		r = g
		s = h
		t = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	B = c + 20
	if g&1 == 0 {
		goto C
	}
	d = B
D:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+381)))
	if af == 1 {
		D = d
		E = g
		F = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 328
	ag = *(*int32)(unsafe.Add(a, uint32(d)+336))
	if ag == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+356))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+352))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<4-12)))
	if aj != 0 {
		goto c
	}
	m.StepsLeft = b
	return 6
C:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	d = ae
	goto D
c:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25217170)
	a = m.M
	b = m.StepsLeft
	C = 1
	al = m.G1
	if al == C {
		q = c
		r = i
		s = j
		t = C
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	p = ao
	goto x
y:
	m.StepsLeft = b - 1
	Fn5036(m, p, 25168854, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		q = p
		r = E
		s = F
		t = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn142(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, u, e, o, p, c, h, v, i, q, j, r, w, f, x int32
	var k, y, z, l, A, B, C, D, E, F, d, s, t, G int32
	g = 0
	if l0 == g {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto b
	}
	e = g
	o = n
	p = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+o)))
	h = 0
	v = m.G0
	i = v - 16
	m.G0 = i
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q == h {
		goto g
	}
	f = q
h:
	if f != 0 {
		goto i
	}
c:
	k = f
d:
	m.StepsLeft = b - 1
	y = Fn5582(m, k)
	a = m.M
	b = m.StepsLeft
	l = y
j:
	if c == 0 {
		d = c
		goto a
	}
	if c&3 != 0 {
		d = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	C = *(*int32)(unsafe.Add(a, uint32(B+36)))
	if C == l {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if D&128 == 0 {
		d = c
		goto a
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&31 != 30 {
		d = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = F
a:
	m.G0 = i + 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(s+e))) = d
	t = p + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(G) {
		e = e + 4
		o = s
		p = t
		goto f
	}
b:
	m.StepsLeft = b
	return
k:
	z = *(*int32)(unsafe.Add(a, uint32(f+328)))
	l = z
	goto j
g:
	m.StepsLeft = b - 1
	j = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	if j == 0 {
		k = h
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if r == 0 {
		k = h
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(r+12)))
	f = w
	goto h
i:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if x == 0 {
		goto k
	}
	goto c
	goto c
}
func Fn231(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, c, g, o int32
	var x, y, p, ak, al, am, an, ao, ap, aq, q, ar, as, r, at, h int32
	var l, au, z, av, A, B, aw, ax, ay, az, aA, C, aB, aC, d, D int32
	var aD, aE, aF, aG, aH, aI, aJ, E, aK, aL, s, aM, aN, t, aO, F int32
	var G, aP, aQ, H, I, aR, aS, aT, aU, aV, aW, aX, J, aY, aZ, a0 int32
	var K, a1, u, a2, k, a3, L, a4, a5, N, O, e, v, w, a6, a7 int32
	var a8, P, n, Q, R, a9, S, ba, bb, bc, T, U, bd, be, bf, bg int32
	var V, W, X, Y, bh, bi, bj, bk, bl, bm, i, bn, bo, bp int32
	j = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	g = l1
	o = j
	x = j
	y = j
	p = j
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	q = j
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	h = x
	l = y
i:
	au = m.G1
	if l != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	k = g
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	e = k
	v = o
	w = l
o:
	a6 = m.G1
	a7 = m.G1
	if a7 != 0 {
		goto p
	}
	if v != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = P
	Q = base.B2i32(uint32(e) <= uint32(a8-P))
q:
	if Q != 0 {
		goto r
	}
	R = 1
s:
	if R != 0 {
		goto t
	}
	U = n
u:
	bd = m.G1
	if bd == 0 {
		goto v
	}
a:
	bg = m.G1
	if bg == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ae
	g = aj
	o = af
	x = ag
	y = ah
	p = ai
	goto e
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = Y
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 24
	m.StepsLeft = b
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = aq
	goto g
h:
	as = m.G0
	r = as - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = r
	l = base.B2i32(at == 0)
	goto i
j:
	z = au
	goto k
l:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(q == A) != 0 {
		goto y
	}
	u = g
z:
	a2 = m.G1
	if a2 == 0 {
		goto A
	}
B:
	k = u
	goto m
y:
	B = 0
	aw = m.G1
	if aw == 2 {
		goto C
	}
	d = g
	D = B
D:
	aD = m.G1
	if aD == 2 {
		goto E
	}
	E = B
F:
	aK = m.G1
	if aK == 0 {
		goto G
	}
	s = D
H:
	aM = m.G1
	if aM == 0 {
		goto I
	}
	t = s
J:
	aO = m.G1
	F = 0
	if base.B2i32(aO == F)|base.B2i32(E == F) != 0 {
		goto K
	}
	H = d
L:
	I = H
M:
	aR = m.G1
	if aR == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		V = g
		W = o
		X = l
		Y = 0
		goto b
	}
	u = K
	goto z
C:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = aB
	D = aC
	goto D
O:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	K = 0
	goto c
E:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	E = aJ
	goto F
G:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	s = base.B2i32(aL&18432 == 2048)
	goto H
I:
	if s != 0 {
		I = d
		goto M
	}
	m.StepsLeft = b - 1
	aN = Fn7579(m, d)
	a = m.M
	b = m.StepsLeft
	t = aN
	goto J
K:
	G = 1
	m.StepsLeft = b - 1
	aP = Fn9480(m, t, d, G)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == G {
		goto O
	}
	H = aP
	goto L
N:
	K = I
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	goto B
n:
	L = k + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if a4&32 != 0 {
		goto P
	}
	N = L
Q:
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = O
	v = base.B2i32(O == 0)
	w = N
	goto o
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = a5
	goto Q
p:
	n = v
	Q = p
	goto q
r:
	R = a6
	goto s
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(q == 1) != 0 {
		goto R
	}
S:
	bb = m.G1
	if bb != 0 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = bc
U:
	U = T
	goto u
R:
	m.StepsLeft = b - 1
	Fn214(m, c, e)
	a = m.M
	b = m.StepsLeft
	S = 1
	ba = m.G1
	if ba == S {
		V = e
		W = n
		X = w
		Y = S
		goto b
	}
	goto S
T:
	T = n
	goto U
v:
	if e != 0 {
		goto V
	}
W:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf + e
	goto a
V:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, be+U, w, e)
	goto W
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	m.G0 = h + 16
	goto x
}
func Fn448(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ag, ah, ai, aj, ak, n, al, am, an, ao, c, h, L, i, ap int32
	var aq, ar, as, at, au, av, j, aw, e, ax, ay, N, O, B, d, f int32
	var az, o, C, D, aA, P, aB, aC, Q, aD, aE, R, S, aF, E, aG int32
	var g, p, T, U, aH, V, aI, aJ, aK, W, X, Y, Z, F, q, aL int32
	var aa, aM, aN, aO, aP, aQ, G, aR, aS, aT, r, H, ab, aU, aV, aW int32
	var aX, aY, aZ, a0, ac, a1, a2, I, a3, ad, a4, a5, ae, a6, a7, a8 int32
	var a9, ba, bb, bc, J, bd, be, bf, af, bg, K, bh, k, s, t, u int32
	var bi, bj, bk, v, w, x, y, z, bl, bm, bn, bo, bp, bq, A, br int32
	var bs, bt int32
	l = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	h = l
	L = l
	i = l
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	j = l
g:
	aw = m.G1
	if aw != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	B = h
	d = e
	f = i
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	D = B
m:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(j == P) != 0 {
		goto n
	}
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	Q = D
q:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto r
	}
	R = c + 20
	S = 1
	if f&S == 0 {
		goto s
	}
	E = R
t:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	g = E
	p = S
	T = base.B2i32(aG&128 == 0)
u:
	if T != 0 {
		goto v
	}
	U = 1
w:
	if U != 0 {
		goto x
	}
	F = g
	q = p
y:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	K = F
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
	k = K
	s = q
	t = d
	u = f
b:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bk = m.G1
	if bk == 0 {
		goto E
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
	c = al
	h = ao
	L = am
	i = an
	goto e
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = z
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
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
	j = av
	goto g
h:
	e = L
	goto i
j:
	if e != 0 {
		k = c
		s = h
		t = e
		u = i
		goto b
	}
	if c&3 != 0 {
		k = c
		s = h
		t = e
		u = i
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		k = c
		s = h
		t = e
		u = i
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = N & -2
	B = O
	d = O
	f = N
	goto k
l:
	o = B
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 25600628 {
		Q = o
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if C != 0 {
		o = C
		goto F
	}
	D = C
	goto m
n:
	m.StepsLeft = b - 1
	Fn5076(m, d, 25600628)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = c
		w = D
		x = d
		y = f
		z = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g = c
	p = Q
	T = d
	goto u
s:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	E = aF
	goto t
v:
	U = aD
	goto w
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto G
	}
H:
	aJ = m.G1
	if aJ != 0 {
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	W = 1
	X = aK << (uint(W) % 32)
	Y = X
	Z = X | W
J:
	F = Y
	q = Z
	goto y
G:
	m.StepsLeft = b - 1
	Fn489(m, g)
	a = m.M
	b = m.StepsLeft
	V = 1
	aI = m.G1
	if aI == V {
		v = g
		w = p
		x = d
		y = f
		z = V
		goto a
	}
	goto H
I:
	Y = g
	Z = p
	goto J
z:
	aa = 0
	aM = m.G1
	if aM == 2 {
		goto K
	}
	r = q
	H = 172801
	ab = aa
L:
	aU = m.G1
	if aU == 2 {
		goto M
	}
	ac = aa
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
	I = ab
P:
	a3 = m.G1
	ad = 0
	if base.B2i32(a3 == ad)|base.B2i32(ac == ad) != 0 {
		goto Q
	}
	ae = r
R:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		v = F
		w = q
		x = d
		y = f
		z = 2
		goto a
	}
	K = af
	goto A
K:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	r = aR
	H = aS
	ab = aT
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
	J = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	af = 0
	goto c
M:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ac = a0
	goto N
O:
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	I = a2
	goto P
Q:
	m.StepsLeft = b - 1
	a4 = Fn8617(m, I, r, H)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto T
	}
	ae = a4
	goto R
S:
	af = ae
	goto c
B:
	m.StepsLeft = b
	return K
C:
	m.StepsLeft = b - 1
	Fn5077(m, k, 25261270)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		v = k
		w = s
		x = t
		y = u
		z = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ac, ad, ae, af, ag, g, ah, ai, aj, ak, al, o, e, J, K int32
	var L, am, an, ao, ap, aq, ar, as, h, at, au, i, p, c, y, av int32
	var N, O, aw, ax, z, ay, q, az, aA, aB, P, aC, A, aD, j, aE int32
	var aF, k, aG, Q, aH, aI, aJ, B, aK, C, aL, R, aM, aN, aO, aP int32
	var aQ, r, aR, aS, aT, aU, D, E, F, S, aV, aW, aX, aY, aZ, a0 int32
	var a1, G, a2, a3, f, s, t, d, a4, T, U, a5, a6, a7, a8, H int32
	var a9, I, ba, bb, V, bc, W, X, bd, be, bf, bg, bh, bi, u, bj int32
	var bk, bl, Y, bm, Z, aa, bn, v, w, x, bo, bp, bq, br, bs, bt int32
	var l, bu, bv, bw int32
	var bx, ab int64
	n = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	o = l0
	e = l1
	J = n
	K = n
	L = n
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	h = n
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	p = J
	c = K
	y = L
i:
	av = m.G1
	N = 0
	if base.B2i32(av == N)|base.B2i32(h == N) != 0 {
		goto j
	}
	z = p
k:
	ay = m.G1
	if ay != 0 {
		goto l
	}
	q = base.B2i32(z == 0)
m:
	az = m.G1
	if az == 0 {
		goto n
	}
o:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	A = e
q:
	aD = m.G1
	if aD == 0 {
		aa = A
		goto r
	}
	j = A
s:
	aE = m.G1
	if aE == 0 {
		goto t
	}
	k = q
u:
	aG = m.G1
	if k != 0 {
		goto v
	}
	Q = 1
w:
	if Q != 0 {
		goto x
	}
	C = k
y:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	Z = j
A:
	aa = Z
r:
	bn = m.G1
	if bn == 0 {
		goto B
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
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = ah
	e = al
	J = ai
	K = aj
	L = ak
	goto e
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = x
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = y
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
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
	h = as
	goto g
h:
	au = m.G0
	i = au - 32
	m.G0 = i
	bx = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bx
	p = i + 24
	c = i
	y = i + 16
	goto i
j:
	O = 1
	m.StepsLeft = b - 1
	aw = Fn726(m, o, e, p, y, O)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == O {
		v = e
		w = p
		x = 0
		goto a
	}
	z = aw
	goto k
l:
	q = z
	goto m
n:
	if q != 0 {
		j = e
		goto s
	}
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	goto o
p:
	m.StepsLeft = b - 1
	aB = Fn717(m, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aC = m.G1
	if aC == P {
		v = e
		w = q
		x = P
		goto a
	}
	A = aB
	goto q
t:
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	k = aF
	goto u
v:
	Q = aG
	goto w
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	B = k
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
F:
	C = B
	goto y
C:
	m.StepsLeft = b - 1
	aI = Fn9946(m, 25218944, 9)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		v = j
		w = k
		x = 2
		goto a
	}
	B = aI
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[6])) = B
	goto F
z:
	R = 0
	aM = m.G1
	if aM == 2 {
		goto G
	}
	D = o
	E = j
	F = C
	S = R
H:
	aV = m.G1
	if aV == 2 {
		goto I
	}
	G = R
J:
	a2 = m.G1
	if a2 == 0 {
		goto K
	}
	s = D
	t = E
	d = S
L:
	a4 = m.G1
	T = 0
	if base.B2i32(a4 == T)|base.B2i32(G == T) != 0 {
		goto M
	}
N:
	a6 = m.G1
	if a6 == 0 {
		goto O
	}
	H = s
P:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(G == 1) != 0 {
		goto Q
	}
	V = t
R:
	bc = m.G1
	if bc == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bm = m.G1
	if bm == 1 {
		v = j
		w = C
		x = 3
		goto a
	}
	Z = Y
	goto A
G:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = aR
	E = aS
	F = aT
	S = aU
	goto H
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = X
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	Y = 0
	goto b
I:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	G = a1
	goto J
K:
	a3 = m.G0
	f = a3 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	s = f + 12
	t = f + 8
	d = f
	goto L
M:
	U = 1
	m.StepsLeft = b - 1
	Fn7386(m, s, t, U)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == U {
		W = s
		X = 0
		goto c
	}
	goto N
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = a8
	goto P
Q:
	I = 1
	m.StepsLeft = b - 1
	ba = Fn10834(m, H, F, I, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == I {
		W = H
		X = I
		goto c
	}
	V = ba
	goto R
S:
	m.G0 = d + 16
	Y = V
	goto b
B:
	m.G0 = c + 32
	m.StepsLeft = b
	return aa
}
func Fn983(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cy, cz, cA, cB, cC, cD, cE, c, cF, cG, cH, cI, cJ, cK, cL, d int32
	var cM, bW, bx, cN, cO, cP, cQ, cR, V, cS, cT, cU, cV, cW, q, f int32
	var a3, a4, by, cX, cY, cZ, c0, c1, c2, c3, A, c4, bX, c5, c6, B int32
	var c7, bY, c8, c9, da, db, a5, dc, dd, de, bz, df, bZ, dg, W, X int32
	var Y, Z, dh, di, dj, dk, dl, dm, aa, dn, do, dp, dq, dr, bA, ds int32
	var dt, du, dv, dw, ab, dx, dy, dz, dA, dB, r, g, a6, a7, bB, dC int32
	var dD, dE, dF, dG, dH, dI, C, dJ, b0, dK, dL, D, dM, b1, dN, dO int32
	var dP, dQ, a8, dR, dS, dT, bC, dU, b2, dV, ac, ad, ae, af, dW, dX int32
	var dY, dZ, d0, d1, ag, d2, d3, d4, b3, d5, d6, bD, d7, d8, d9, ea int32
	var eb, ah, ec, ed, ee, ef, eg, s, h, a9, ba, bE, eh, ei, ej, ek int32
	var el, em, en, E, eo, b4, ep, eq, F, er, b5, es, et, eu, ev, bb int32
	var ew, ex, ey, bF, ez, b6, eA, ai, aj, ak, al, eB, eC, eD, eE, eF int32
	var eG, am, eH, eI, eJ, eK, eL, bG, eM, eN, eO, eP, eQ, an, eR, eS int32
	var eT, eU, eV, t, i, bc, bd, bH, eW, eX, eY, eZ, e0, e1, e2, G int32
	var e3, b7, e4, e5, H, e6, b8, e7, e8, e9, fa, be, fb, fc, fd, bI int32
	var fe, b9, ff, ao, ap, aq, ar, fg, fh, fi, fj, fk, fl, as, fm, fn int32
	var fo, fp, fq, bJ, fr, fs, ft, fu, fv, at, fw, fx, fy, fz, fA, u int32
	var j, bf, bg, bK, fB, fC, fD, fE, fF, fG, fH, I, fI, ca, fJ, fK int32
	var J, fL, cb, fM, fN, fO, fP, bh, fQ, fR, fS, bL, fT, cc, fU, au int32
	var av, aw, ax, fV, fW, fX, fY, fZ, f0, ay, f1, f2, f3, f4, f5, cd int32
	var f6, f7, f8, f9, ga, az, gb, gc, gd, ge, gf, v, k, bi, bj, bM int32
	var gg, gh, gi, gj, gk, gl, gm, K, gn, ce, gp, gq, L, gr, cf, gs int32
	var gt, gu, gv, bk, gw, gx, gy, bN, gz, cg, gA, aA, aB, aC, aD, gB int32
	var gC, gD, gE, gF, gG, aE, gH, gI, gJ, gK, gL, ch, gM, gN, gO, gP int32
	var gQ, aF, gR, gS, gT, gU, gV, w, l, bl, bm, bO, gW, gX, gY, gZ int32
	var g0, g1, g2, N, g3, ci, g4, g5, O, g6, cj, g7, g8, g9, ha, bn int32
	var hb, hc, hd, bP, he, ck, hf, aG, aH, aI, aJ, hg, hh, hi, hj, hk int32
	var hl, aK, hm, hn, ho, hp, hq, cl, hr, hs, ht, hu, hv, aL, hw, hx int32
	var hy, hz, hA, x, n, bo, bp, bQ, hB, hC, hD, hE, hF, hG, hH, P int32
	var hI, cm, hJ, hK, Q, hL, cn, hM, hN, hO, hP, bq, hQ, hR, hS, bR int32
	var hT, co, hU, aM, aN, aO, aP, hV, hW, hX, hY, hZ, h0, aQ, h1, h2 int32
	var h3, h4, h5, cp, h6, h7, h8, h9, ia, aR, ib, ic, id, ie, ig, y int32
	var o, br, bs, bS, ih, ii, ij, ik, il, im, in, R, io, cq, ip, iq int32
	var S, ir, cr, is, it, iu, iv, bt, iw, ix, iy, bT, iz, cs, iA, aS int32
	var aT, aU, aV, iB, iC, iD, iE, iF, iG, aW, iH, iI, iJ, iK, iL, ct int32
	var iM, iN, iO, iP, iQ, aX, iR, iS, iT, iU, iV, z, p, bu, bv, bU int32
	var iW, iX, iY, iZ, i0, i1, i2, T, i3, cu, i4, i5, U, i6, cv, i7 int32
	var i8, i9, ja, bw, jb, jc, jd, bV, je, cw, jf, aY, aZ, a0, a1, jg int32
	var jh, ji, jj, jk, jl, a2, jm, jn, jo, jp, e, jq, jr, js, jt, ju int32
	var cx, jv, jw, jx, jy, jz int32
	cy = m.G1
	if cy == 2 {
		goto v
	}
	c = l0
w:
	cF = m.G1
	if cF == 2 {
		goto x
	}
	d = 0
y:
	cM = m.G1
	bW = 0
	if base.B2i32(cM == bW)|base.B2i32(d == bW) != 0 {
		goto z
	}
A:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
C:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
E:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
G:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 6) != 0 {
		goto L
	}
M:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(d == 7) != 0 {
		goto N
	}
O:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(d == 8) != 0 {
		goto P
	}
Q:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 9) != 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
v:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	c = cE
	goto w
a:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = e
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	cx = 4
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + cx
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = c
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + cx
	m.StepsLeft = b
	return
x:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	d = cL
	goto y
z:
	bx = 0
	cN = m.G1
	if cN == 2 {
		goto T
	}
	q = c
	f = 25195019
	a3 = 702
	a4 = bx
	by = bx
U:
	cX = m.G1
	if cX == 2 {
		goto V
	}
	A = bx
W:
	c4 = m.G1
	bX = 0
	if base.B2i32(c4 == bX)|base.B2i32(A == bX) != 0 {
		goto X
	}
	B = by
Y:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(A == 1) != 0 {
		goto Z
	}
aa:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
	a5 = q
ac:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(A == 3) != 0 {
		goto ad
	}
	bz = f
ae:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(A == 4) != 0 {
		goto af
	}
m:
	dq = m.G1
	if dq == 1 {
		e = 0
		goto a
	}
	goto A
T:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(V)))
	cT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	q = cS
	f = cW
	a3 = cT
	a4 = cU
	by = cV
	goto U
b:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = Z
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = Y
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	goto m
V:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	A = c3
	goto W
X:
	m.StepsLeft = b - 1
	c5 = Fn9947(m, f)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		W = q
		X = f
		Y = by
		Z = 0
		goto b
	}
	B = c5
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10914(m, q, B, a3, a4, 2)
	a = m.M
	b = m.StepsLeft
	bY = 1
	c8 = m.G1
	if c8 == bY {
		W = q
		X = f
		Y = B
		Z = bY
		goto b
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	da = Fn4402(m, q, 0, 10)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		W = q
		X = f
		Y = B
		Z = 2
		goto b
	}
	a5 = da
	goto ac
ad:
	m.StepsLeft = b - 1
	dd = Fn9947(m, f)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		W = a5
		X = f
		Y = B
		Z = 3
		goto b
	}
	bz = dd
	goto ae
af:
	bZ = 1
	m.StepsLeft = b - 1
	Fn10914(m, a5, bz, a3, a4, bZ)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bZ {
		W = a5
		X = bz
		Y = B
		Z = 4
		goto b
	}
	goto m
B:
	bA = 0
	ds = m.G1
	if ds == 2 {
		goto ag
	}
	r = c
	g = 25176717
	a6 = 703
	a7 = bA
	bB = bA
ah:
	dC = m.G1
	if dC == 2 {
		goto ai
	}
	C = bA
aj:
	dJ = m.G1
	b0 = 0
	if base.B2i32(dJ == b0)|base.B2i32(C == b0) != 0 {
		goto ak
	}
	D = bB
al:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(C == 1) != 0 {
		goto am
	}
an:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(C == 2) != 0 {
		goto ao
	}
	a8 = r
ap:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(C == 3) != 0 {
		goto aq
	}
	bC = g
ar:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(C == 4) != 0 {
		goto as
	}
n:
	b3 = 1
	d5 = m.G1
	if d5 == b3 {
		e = b3
		goto a
	}
	goto C
ag:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 20
	dw = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	dy = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	r = dx
	g = dB
	a6 = dy
	a7 = dz
	bB = dA
	goto ah
c:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = af
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = ae
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 20
	goto n
ai:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	C = dI
	goto aj
ak:
	m.StepsLeft = b - 1
	dK = Fn9947(m, g)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		ac = r
		ad = g
		ae = bB
		af = 0
		goto c
	}
	D = dK
	goto al
am:
	m.StepsLeft = b - 1
	Fn10914(m, r, D, a6, a7, 2)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	dN = m.G1
	if dN == b1 {
		ac = r
		ad = g
		ae = D
		af = b1
		goto c
	}
	goto an
ao:
	m.StepsLeft = b - 1
	dP = Fn4402(m, r, 0, 10)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		ac = r
		ad = g
		ae = D
		af = 2
		goto c
	}
	a8 = dP
	goto ap
aq:
	m.StepsLeft = b - 1
	dS = Fn9947(m, g)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		ac = a8
		ad = g
		ae = D
		af = 3
		goto c
	}
	bC = dS
	goto ar
as:
	b2 = 1
	m.StepsLeft = b - 1
	Fn10914(m, a8, bC, a6, a7, b2)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == b2 {
		ac = a8
		ad = bC
		ae = D
		af = 4
		goto c
	}
	goto n
D:
	bD = 0
	d7 = m.G1
	if d7 == 2 {
		goto at
	}
	s = c
	h = 25221867
	a9 = 704
	ba = bD
	bE = bD
au:
	eh = m.G1
	if eh == 2 {
		goto av
	}
	E = bD
aw:
	eo = m.G1
	b4 = 0
	if base.B2i32(eo == b4)|base.B2i32(E == b4) != 0 {
		goto ax
	}
	F = bE
ay:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(E == 1) != 0 {
		goto az
	}
aA:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(E == 2) != 0 {
		goto aB
	}
	bb = s
aC:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(E == 3) != 0 {
		goto aD
	}
	bF = h
aE:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(E == 4) != 0 {
		goto aF
	}
o:
	eK = m.G1
	if eK == 1 {
		e = 2
		goto a
	}
	goto E
at:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 20
	eb = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(ah)))
	ed = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	s = ec
	h = eg
	a9 = ed
	ba = ee
	bE = ef
	goto au
d:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = al
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = ak
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 20
	goto o
av:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	E = en
	goto aw
ax:
	m.StepsLeft = b - 1
	ep = Fn9947(m, h)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		ai = s
		aj = h
		ak = bE
		al = 0
		goto d
	}
	F = ep
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10914(m, s, F, a9, ba, 2)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	es = m.G1
	if es == b5 {
		ai = s
		aj = h
		ak = F
		al = b5
		goto d
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	eu = Fn4402(m, s, 0, 10)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ai = s
		aj = h
		ak = F
		al = 2
		goto d
	}
	bb = eu
	goto aC
aD:
	m.StepsLeft = b - 1
	ex = Fn9947(m, h)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		ai = bb
		aj = h
		ak = F
		al = 3
		goto d
	}
	bF = ex
	goto aE
aF:
	b6 = 1
	m.StepsLeft = b - 1
	Fn10914(m, bb, bF, a9, ba, b6)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b6 {
		ai = bb
		aj = bF
		ak = F
		al = 4
		goto d
	}
	goto o
F:
	bG = 0
	eM = m.G1
	if eM == 2 {
		goto aG
	}
	t = c
	i = 25220924
	bc = 705
	bd = bG
	bH = bG
aH:
	eW = m.G1
	if eW == 2 {
		goto aI
	}
	G = bG
aJ:
	e3 = m.G1
	b7 = 0
	if base.B2i32(e3 == b7)|base.B2i32(G == b7) != 0 {
		goto aK
	}
	H = bH
aL:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(G == 1) != 0 {
		goto aM
	}
aN:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(G == 2) != 0 {
		goto aO
	}
	be = t
aP:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(G == 3) != 0 {
		goto aQ
	}
	bI = i
aR:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(G == 4) != 0 {
		goto aS
	}
p:
	fp = m.G1
	if fp == 1 {
		e = 3
		goto a
	}
	goto G
aG:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 20
	eQ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(an)))
	eS = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(an)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(an)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(an)+4))
	t = eR
	i = eV
	bc = eS
	bd = eT
	bH = eU
	goto aH
e:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = ar
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = aq
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	goto p
aI:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	G = e2
	goto aJ
aK:
	m.StepsLeft = b - 1
	e4 = Fn9947(m, i)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		ao = t
		ap = i
		aq = bH
		ar = 0
		goto e
	}
	H = e4
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10914(m, t, H, bc, bd, 2)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	e7 = m.G1
	if e7 == b8 {
		ao = t
		ap = i
		aq = H
		ar = b8
		goto e
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	e9 = Fn4402(m, t, 0, 10)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		ao = t
		ap = i
		aq = H
		ar = 2
		goto e
	}
	be = e9
	goto aP
aQ:
	m.StepsLeft = b - 1
	fc = Fn9947(m, i)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		ao = be
		ap = i
		aq = H
		ar = 3
		goto e
	}
	bI = fc
	goto aR
aS:
	b9 = 1
	m.StepsLeft = b - 1
	Fn10914(m, be, bI, bc, bd, b9)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == b9 {
		ao = be
		ap = bI
		aq = H
		ar = 4
		goto e
	}
	goto p
H:
	bJ = 0
	fr = m.G1
	if fr == 2 {
		goto aT
	}
	u = c
	j = 25176760
	bf = 706
	bg = bJ
	bK = bJ
aU:
	fB = m.G1
	if fB == 2 {
		goto aV
	}
	I = bJ
aW:
	fI = m.G1
	ca = 0
	if base.B2i32(fI == ca)|base.B2i32(I == ca) != 0 {
		goto aX
	}
	J = bK
aY:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(I == 1) != 0 {
		goto aZ
	}
a0:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(I == 2) != 0 {
		goto a1
	}
	bh = u
a2:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(I == 3) != 0 {
		goto a3
	}
	bL = j
a4:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(I == 4) != 0 {
		goto a5
	}
q:
	f4 = m.G1
	if f4 == 1 {
		e = 4
		goto a
	}
	goto I
aT:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 20
	fv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(at)))
	fx = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(at)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(at)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	u = fw
	j = fA
	bf = fx
	bg = fy
	bK = fz
	goto aU
f:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = ax
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = au
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = aw
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	goto q
aV:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	I = fH
	goto aW
aX:
	m.StepsLeft = b - 1
	fJ = Fn9947(m, j)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		au = u
		av = j
		aw = bK
		ax = 0
		goto f
	}
	J = fJ
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn10914(m, u, J, bf, bg, 2)
	a = m.M
	b = m.StepsLeft
	cb = 1
	fM = m.G1
	if fM == cb {
		au = u
		av = j
		aw = J
		ax = cb
		goto f
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	fO = Fn4402(m, u, 0, 10)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		au = u
		av = j
		aw = J
		ax = 2
		goto f
	}
	bh = fO
	goto a2
a3:
	m.StepsLeft = b - 1
	fR = Fn9947(m, j)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		au = bh
		av = j
		aw = J
		ax = 3
		goto f
	}
	bL = fR
	goto a4
a5:
	cc = 1
	m.StepsLeft = b - 1
	Fn10914(m, bh, bL, bf, bg, cc)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cc {
		au = bh
		av = bL
		aw = J
		ax = 4
		goto f
	}
	goto q
J:
	cd = 0
	f6 = m.G1
	if f6 == 2 {
		goto a6
	}
	v = c
	k = 25269123
	bi = 707
	bj = 1
	bM = cd
a7:
	gg = m.G1
	if gg == 2 {
		goto a8
	}
	K = cd
a9:
	gn = m.G1
	ce = 0
	if base.B2i32(gn == ce)|base.B2i32(K == ce) != 0 {
		goto ba
	}
	L = bM
bb:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(K == 1) != 0 {
		goto bc
	}
bd:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(K == 2) != 0 {
		goto be
	}
	bk = v
bf:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(K == 3) != 0 {
		goto bg
	}
	bN = k
bh:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(K == 4) != 0 {
		goto bi
	}
r:
	gK = m.G1
	if gK == 1 {
		e = 5
		goto a
	}
	goto K
a6:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 20
	ga = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(az)))
	gc = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(az)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(az)+4))
	v = gb
	k = gf
	bi = gc
	bj = gd
	bM = ge
	goto a7
g:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = aD
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = aC
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 20
	goto r
a8:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	K = gm
	goto a9
ba:
	m.StepsLeft = b - 1
	gp = Fn9947(m, k)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		aA = v
		aB = k
		aC = bM
		aD = 0
		goto g
	}
	L = gp
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn10914(m, v, L, bi, bj, 2)
	a = m.M
	b = m.StepsLeft
	cf = 1
	gs = m.G1
	if gs == cf {
		aA = v
		aB = k
		aC = L
		aD = cf
		goto g
	}
	goto bd
be:
	m.StepsLeft = b - 1
	gu = Fn4402(m, v, 0, 10)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		aA = v
		aB = k
		aC = L
		aD = 2
		goto g
	}
	bk = gu
	goto bf
bg:
	m.StepsLeft = b - 1
	gx = Fn9947(m, k)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		aA = bk
		aB = k
		aC = L
		aD = 3
		goto g
	}
	bN = gx
	goto bh
bi:
	cg = 1
	m.StepsLeft = b - 1
	Fn10914(m, bk, bN, bi, bj, cg)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == cg {
		aA = bk
		aB = bN
		aC = L
		aD = 4
		goto g
	}
	goto r
L:
	ch = 0
	gM = m.G1
	if gM == 2 {
		goto bj
	}
	w = c
	l = 25266155
	bl = 708
	bm = 1
	bO = ch
bk:
	gW = m.G1
	if gW == 2 {
		goto bl
	}
	N = ch
bm:
	g3 = m.G1
	ci = 0
	if base.B2i32(g3 == ci)|base.B2i32(N == ci) != 0 {
		goto bn
	}
	O = bO
bo:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(N == 1) != 0 {
		goto bp
	}
bq:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(N == 2) != 0 {
		goto br
	}
	bn = w
bs:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(N == 3) != 0 {
		goto bt
	}
	bP = l
bu:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(N == 4) != 0 {
		goto bv
	}
s:
	hp = m.G1
	if hp == 1 {
		e = 6
		goto a
	}
	goto M
bj:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 20
	gQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aF)))
	gS = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	w = gR
	l = gV
	bl = gS
	bm = gT
	bO = gU
	goto bk
h:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = aJ
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aG
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = aI
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 20
	goto s
bl:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	N = g2
	goto bm
bn:
	m.StepsLeft = b - 1
	g4 = Fn9947(m, l)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		aG = w
		aH = l
		aI = bO
		aJ = 0
		goto h
	}
	O = g4
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn10914(m, w, O, bl, bm, 2)
	a = m.M
	b = m.StepsLeft
	cj = 1
	g7 = m.G1
	if g7 == cj {
		aG = w
		aH = l
		aI = O
		aJ = cj
		goto h
	}
	goto bq
br:
	m.StepsLeft = b - 1
	g9 = Fn4402(m, w, 0, 10)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		aG = w
		aH = l
		aI = O
		aJ = 2
		goto h
	}
	bn = g9
	goto bs
bt:
	m.StepsLeft = b - 1
	hc = Fn9947(m, l)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		aG = bn
		aH = l
		aI = O
		aJ = 3
		goto h
	}
	bP = hc
	goto bu
bv:
	ck = 1
	m.StepsLeft = b - 1
	Fn10914(m, bn, bP, bl, bm, ck)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == ck {
		aG = bn
		aH = bP
		aI = O
		aJ = 4
		goto h
	}
	goto s
N:
	cl = 0
	hr = m.G1
	if hr == 2 {
		goto bw
	}
	x = c
	n = 25246238
	bo = 709
	bp = 1
	bQ = cl
bx:
	hB = m.G1
	if hB == 2 {
		goto by
	}
	P = cl
bz:
	hI = m.G1
	cm = 0
	if base.B2i32(hI == cm)|base.B2i32(P == cm) != 0 {
		goto bA
	}
	Q = bQ
bB:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(P == 1) != 0 {
		goto bC
	}
bD:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(P == 2) != 0 {
		goto bE
	}
	bq = x
bF:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(P == 3) != 0 {
		goto bG
	}
	bR = n
bH:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(P == 4) != 0 {
		goto bI
	}
t:
	h4 = m.G1
	if h4 == 1 {
		e = 7
		goto a
	}
	goto O
bw:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 20
	hv = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(aL)))
	hx = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	x = hw
	n = hA
	bo = hx
	bp = hy
	bQ = hz
	goto bx
i:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = aP
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aM
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = aO
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 20
	goto t
by:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	P = hH
	goto bz
bA:
	m.StepsLeft = b - 1
	hJ = Fn9947(m, n)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		aM = x
		aN = n
		aO = bQ
		aP = 0
		goto i
	}
	Q = hJ
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn10914(m, x, Q, bo, bp, 2)
	a = m.M
	b = m.StepsLeft
	cn = 1
	hM = m.G1
	if hM == cn {
		aM = x
		aN = n
		aO = Q
		aP = cn
		goto i
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	hO = Fn4402(m, x, 0, 10)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		aM = x
		aN = n
		aO = Q
		aP = 2
		goto i
	}
	bq = hO
	goto bF
bG:
	m.StepsLeft = b - 1
	hR = Fn9947(m, n)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		aM = bq
		aN = n
		aO = Q
		aP = 3
		goto i
	}
	bR = hR
	goto bH
bI:
	co = 1
	m.StepsLeft = b - 1
	Fn10914(m, bq, bR, bo, bp, co)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == co {
		aM = bq
		aN = bR
		aO = Q
		aP = 4
		goto i
	}
	goto t
P:
	cp = 0
	h6 = m.G1
	if h6 == 2 {
		goto bJ
	}
	y = c
	o = 25285420
	br = 710
	bs = 1
	bS = cp
bK:
	ih = m.G1
	if ih == 2 {
		goto bL
	}
	R = cp
bM:
	io = m.G1
	cq = 0
	if base.B2i32(io == cq)|base.B2i32(R == cq) != 0 {
		goto bN
	}
	S = bS
bO:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(R == 1) != 0 {
		goto bP
	}
bQ:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(R == 2) != 0 {
		goto bR
	}
	bt = y
bS:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(R == 3) != 0 {
		goto bT
	}
	bT = o
bU:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(R == 4) != 0 {
		goto bV
	}
u:
	iK = m.G1
	if iK == 1 {
		e = 8
		goto a
	}
	goto Q
bJ:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 20
	ia = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(aR)))
	ic = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	id = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	ig = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	y = ib
	o = ig
	br = ic
	bs = id
	bS = ie
	goto bK
j:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = aV
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = aU
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 20
	goto u
bL:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	R = in
	goto bM
bN:
	m.StepsLeft = b - 1
	ip = Fn9947(m, o)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		aS = y
		aT = o
		aU = bS
		aV = 0
		goto j
	}
	S = ip
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn10914(m, y, S, br, bs, 2)
	a = m.M
	b = m.StepsLeft
	cr = 1
	is = m.G1
	if is == cr {
		aS = y
		aT = o
		aU = S
		aV = cr
		goto j
	}
	goto bQ
bR:
	m.StepsLeft = b - 1
	iu = Fn4402(m, y, 0, 10)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		aS = y
		aT = o
		aU = S
		aV = 2
		goto j
	}
	bt = iu
	goto bS
bT:
	m.StepsLeft = b - 1
	ix = Fn9947(m, o)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		aS = bt
		aT = o
		aU = S
		aV = 3
		goto j
	}
	bT = ix
	goto bU
bV:
	cs = 1
	m.StepsLeft = b - 1
	Fn10914(m, bt, bT, br, bs, cs)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == cs {
		aS = bt
		aT = bT
		aU = S
		aV = 4
		goto j
	}
	goto u
R:
	ct = 0
	iM = m.G1
	if iM == 2 {
		goto bW
	}
	z = c
	p = 25231641
	bu = 711
	bv = 1
	bU = ct
bX:
	iW = m.G1
	if iW == 2 {
		goto bY
	}
	T = ct
bZ:
	i3 = m.G1
	cu = 0
	if base.B2i32(i3 == cu)|base.B2i32(T == cu) != 0 {
		goto b0
	}
	U = bU
b1:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(T == 1) != 0 {
		goto b2
	}
b3:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(T == 2) != 0 {
		goto b4
	}
	bw = z
b5:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(T == 3) != 0 {
		goto b6
	}
	bV = p
b7:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(T == 4) != 0 {
		goto b8
	}
l:
	jp = m.G1
	if jp == 1 {
		e = 9
		goto a
	}
	goto S
bW:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 20
	iQ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(aX)))
	iS = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	iU = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	iV = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	z = iR
	p = iV
	bu = iS
	bv = iT
	bU = iU
	goto bX
k:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = a1
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = a0
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 20
	goto l
bY:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	T = i2
	goto bZ
b0:
	m.StepsLeft = b - 1
	i4 = Fn9947(m, p)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		aY = z
		aZ = p
		a0 = bU
		a1 = 0
		goto k
	}
	U = i4
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn10914(m, z, U, bu, bv, 2)
	a = m.M
	b = m.StepsLeft
	cv = 1
	i7 = m.G1
	if i7 == cv {
		aY = z
		aZ = p
		a0 = U
		a1 = cv
		goto k
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	i9 = Fn4402(m, z, 0, 10)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		aY = z
		aZ = p
		a0 = U
		a1 = 2
		goto k
	}
	bw = i9
	goto b5
b6:
	m.StepsLeft = b - 1
	jc = Fn9947(m, p)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		aY = bw
		aZ = p
		a0 = U
		a1 = 3
		goto k
	}
	bV = jc
	goto b7
b8:
	cw = 1
	m.StepsLeft = b - 1
	Fn10914(m, bw, bV, bu, bv, cw)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == cw {
		aY = bw
		aZ = bV
		a0 = U
		a1 = 4
		goto k
	}
	goto l
	goto l
}
func Fn1141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, c, g int32
	var d, J, K, L, N, az, aA, aB, aC, aD, aE, aF, u, aG, aH, O int32
	var P, Q, aI, aJ, aK, R, aL, aM, aN, v, w, aO, l, aP, n, aQ int32
	var S, o, aR, x, h, T, U, V, W, y, X, Y, Z, z, aa, ab int32
	var aS, j, ac, aT, p, A, k, q, B, aU, ad, ae, aV, aW, aX, aY int32
	var aZ, r, a0, a1, a2, a3, s, C, D, af, a4, a5, a6, a7, a8, a9 int32
	var ba, ag, bb, bc, E, bd, ah, be, bf, ai, bg, bh, bi, bj, bk, bl int32
	var bm, t, bn, bo, bp, aj, bq, F, br, bs, bt, G, H, bu, I, bv int32
	var bw, bx, by, bz, ak, al, am, bA, bB, bC, bD, bE, bF, f, bG, bH int32
	var bI int32
	_ = bv
	i = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	g = l1
	d = l2
	J = i
	K = i
	L = i
	N = i
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	u = i
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	p = g
	A = J
	k = K
	q = L
	B = N
k:
	aU = m.G1
	ad = 0
	if base.B2i32(aU == ad)|base.B2i32(u == ad) != 0 {
		goto l
	}
	F = p
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	G = F
	H = d
o:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
f:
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
	c = as
	g = ay
	d = at
	J = au
	K = av
	L = aw
	N = ax
	goto g
c:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = am
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 28
	m.StepsLeft = b
	return
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	u = aF
	goto i
j:
	aH = m.G0
	O = aH - 16
	m.G0 = O
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q != aI {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aJ != Q {
		v = P
		w = 0
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R + aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R + aN
	v = aM
	w = aK
d:
	if d&3 == 0 {
		h = d
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aO == 0 {
		goto u
	}
	l = d + 1
	if l&3 == 0 {
		h = l
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aP == 0 {
		j = l
		goto b
	}
	n = d + 2
	if n&3 == 0 {
		h = n
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aQ == 0 {
		j = n
		goto b
	}
	S = 3
	o = d + S
	if o&S == 0 {
		h = o
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aR == 0 {
		j = o
		goto b
	}
	x = d + 4
	if x&3 != 0 {
		j = x
		goto b
	}
	h = x
a:
	T = h - 5
	U = h - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	y = U + V
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = y
		goto v
	}
	Z = W
	z = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aS != 0 {
		Z = ab
		z = z + aa
		goto w
	}
	j = ab
b:
	ac = j - d
x:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+156))
	p = ac
	A = aT
	k = O
	q = v
	B = w
	goto k
t:
	v = P
	w = 0
	goto d
u:
	ac = 0
	goto x
l:
	ae = 0
	aV = m.G1
	if aV == 2 {
		goto y
	}
	s = d
	C = p
	D = A
	af = ae
z:
	a4 = m.G1
	if a4 == 2 {
		goto A
	}
	ag = ae
B:
	bb = m.G1
	if bb == 0 {
		goto C
	}
	E = af
D:
	bd = m.G1
	ah = 0
	if base.B2i32(bd == ah)|base.B2i32(ag == ah) != 0 {
		goto E
	}
	ai = s
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = m.G1
	if bq == 1 {
		ak = p
		al = d
		am = 0
		goto c
	}
	F = aj
	goto m
y:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = a0
	C = a1
	D = a2
	af = a3
	goto z
H:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = E
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	aj = 0
	goto e
A:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ag = ba
	goto B
C:
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	E = bc
	goto D
E:
	m.StepsLeft = b - 1
	be = Fn9473(m, E, s, C, D)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto H
	}
	ai = be
	goto F
G:
	aj = ai
	goto e
n:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	G = bt
	H = bs
	goto o
p:
	I = 1
	m.StepsLeft = b - 1
	bv = Fn10834(m, H, G, I, k)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == I {
		ak = G
		al = H
		am = I
		goto c
	}
	goto q
r:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	bz = by | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(bz)
	if q != 0 {
		goto I
	}
J:
	m.G0 = k + 16
	goto s
I:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	goto J
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, f, g int32
	var h, o, p, q, L, am, an, ao, ap, aq, ar, as, z, at, r, au int32
	var N, O, A, av, P, s, aw, ax, ay, az, aA, i, aB, aC, aD, aE int32
	var aF, t, u, j, Q, B, aG, aH, aI, aJ, aK, aL, aM, v, aN, aO int32
	var C, k, aP, R, aQ, aR, w, aS, aT, aU, l, x, aV, S, aW, aX int32
	var T, aY, D, aZ, E, a0, a1, U, a2, a3, a4, F, G, H, I, a5 int32
	var a6, a7, a8, a9, ba, n, bb, bc, bd, be, J, bf, bg, y, bh, bi int32
	var V, bj, b, bk, W, bl, bm, X, Y, bn, bo, bp, bq, br, bs, e int32
	var bt, bu, bv int32
	var Z, bw, bx, by, bz, bA, bB, bC, bD int64
	_ = a2
	K = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	f = l0
	g = l1
	h = l2
	o = l3
	p = l4
	q = l5
	L = K
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	z = K
h:
	at = m.G1
	if at != 0 {
		goto i
	}
	r = base.B2i32(g == 0)
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	A = r
l:
	av = m.G1
	P = 0
	if base.B2i32(av == P)|base.B2i32(z == P) != 0 {
		goto m
	}
n:
	J = A
b:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	y = J
p:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(z == 1) != 0 {
		goto q
	}
	b = y
r:
	bk = m.G1
	if bk == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f = af
	g = ag
	h = ah
	o = ai
	p = aj
	q = ak
	L = al
	goto f
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = Y
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
	m.StepsLeft = c
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	z = as
	goto h
i:
	r = L
	goto j
k:
	if r != 0 {
		J = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = base.B2i32(N&32512 != 20224)
	if N&32512 != 20224 {
		J = O
		goto b
	}
	A = O
	goto l
m:
	s = 0
	aw = m.G1
	if aw == 2 {
		goto t
	}
	t = f
	u = 25235335
	j = s
	Q = s
	B = s
u:
	aG = m.G1
	if aG == 2 {
		goto v
	}
	v = s
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	k = Q
y:
	aP = m.G1
	R = 0
	if base.B2i32(aP == R)|base.B2i32(v == R) != 0 {
		goto z
	}
	w = u
A:
	aS = m.G1
	if aS == 0 {
		goto B
	}
	l = j
	x = B
C:
	aV = m.G1
	if l != 0 {
		goto D
	}
	S = 1
E:
	if S != 0 {
		goto F
	}
	E = l
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
I:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(v == 2) != 0 {
		goto J
	}
K:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
d:
	be = m.G1
	if be == 1 {
		X = A
		Y = 0
		goto c
	}
	goto n
t:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = aB
	u = aF
	j = aC
	Q = aD
	B = aE
	goto u
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = I
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = H
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	goto d
v:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	v = aM
	goto w
x:
	aO = m.G0
	C = aO - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	k = C
	goto y
z:
	m.StepsLeft = c - 1
	aQ = Fn9365(m, u, j)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		F = u
		G = j
		H = B
		I = 0
		goto a
	}
	w = aQ
	goto A
B:
	m.StepsLeft = c - 1
	aT = Fn1344(m, t)
	a = m.M
	c = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	l = aU
	x = aT
	goto C
D:
	S = aV
	goto E
F:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(v == 1) != 0 {
		goto M
	}
	D = l
N:
	aZ = m.G1
	if aZ == 0 {
		goto O
	}
P:
	E = D
	goto G
M:
	m.StepsLeft = c - 1
	aX = Fn9946(m, 25213011, 13)
	a = m.M
	c = m.StepsLeft
	T = 1
	aY = m.G1
	if aY == T {
		F = w
		G = l
		H = x
		I = T
		goto a
	}
	D = aX
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[9])) = D
	goto P
H:
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	goto I
J:
	U = 1
	m.StepsLeft = c - 1
	a2 = Fn10834(m, x, E, U, k)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == U {
		F = w
		G = E
		H = x
		I = 2
		goto a
	}
	goto K
L:
	m.StepsLeft = c - 1
	Fn1295(m, t)
	a = m.M
	c = m.StepsLeft
	m.G0 = k + 16
	goto d
o:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+204))
	y = bg
	goto p
q:
	m.StepsLeft = c - 1
	bi = Fn7366(m, y, 47, 76, 4)
	a = m.M
	c = m.StepsLeft
	V = 1
	bj = m.G1
	if bj == V {
		X = y
		Y = V
		goto c
	}
	b = bi
	goto r
s:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = Z
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 12032
	bw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	W = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = W + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl&32767 | bm<<15
	by = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bD
	m.StepsLeft = c
	return b
}
func Fn1232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, A, B, C, D, E, d, F, G, H, I, J, K, L, N, f int32
	var o, h, g, i, j, k, p, O, P, Q, R, S, T, U, q, V int32
	var t, r, W, X, l, Y, Z, n, aa, ab, u, ac, b, ad, v, ae int32
	var af, w, x, y, ag, ah, ai, aj, ak, al, e, am, an, ao int32
	var z, ap, aq, ar, as, at, au, av, aw int64
	s = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	f = l0
	o = l1
	h = l2
	g = l3
	i = l4
	j = l5
	k = l6
	p = s
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	q = s
e:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(q == t) != 0 {
		goto f
	}
	l = p
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	n = h
i:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(q == 1) != 0 {
		goto j
	}
	b = n
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 32
	E = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = *(*int32)(unsafe.Add(a, uint32(d)+28))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = F
	o = N
	h = G
	g = H
	i = I
	j = J
	k = K
	p = L
	goto c
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 32
	m.StepsLeft = c
	return 0
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	q = U
	goto e
f:
	r = 0
	m.StepsLeft = c - 1
	W = Fn1137(m, f, r, h, r, g)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		w = h
		x = p
		y = r
		goto a
	}
	l = W
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+204))
	n = Z
	goto i
j:
	m.StepsLeft = c - 1
	ab = Fn7366(m, n, 87, 80, 4)
	a = m.M
	c = m.StepsLeft
	u = 1
	ac = m.G1
	if ac == u {
		w = n
		x = l
		y = u
		goto a
	}
	b = ab
	goto k
l:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = z
	*(*int64)(unsafe.Add(a, uint32(b+12))) = z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 22272
	ap = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = b
	v = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = v + 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae&32767 | af<<15
	ar = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	m.StepsLeft = c
	return b
}
func Fn1503(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bd, be, bf, bg, bh, H, bi, bj, bk, bl, e, aw, I, i, bm int32
	var bn, bo, bp, bq, br, bs, p, bt, bu, ax, V, ay, bv, bw, q, bx int32
	var az, by, aA, aB, bz, bA, bB, bC, bD, aC, bE, bF, c, aD, bG, bH int32
	var bI, bJ, bK, bL, bM, j, bN, r, bO, W, s, bP, aE, X, bQ, aF int32
	var bR, bS, bT, aG, bU, f, bV, bW, bX, aH, bY, t, bZ, b0, b1, Y int32
	var b2, b3, J, b4, b5, b6, Z, aa, b7, b8, ab, b9, ca, cb, u, v int32
	var w, cc, cd, ce, cf, cg, ch, aI, ci, cj, ck, aJ, cl, K, cm, cn int32
	var aK, ac, aL, aM, k, g, aN, co, x, cp, aO, cq, cr, aP, ad, cs int32
	var L, y, ct, cu, aQ, cv, ae, cw, aR, cx, cy, cz, cA, cB, aS, cC int32
	var cD, d, aT, cE, cF, cG, cH, cI, cJ, cK, l, cL, z, cM, af, A int32
	var cN, aU, ag, cO, aV, cP, cQ, cR, aW, cS, h, cT, cU, cV, aX, cW int32
	var B, cX, cY, cZ, ah, c0, c1, N, c2, c3, c4, ai, aj, c5, c6, ak int32
	var c7, c8, c9, C, D, E, da, db, dc, dd, de, df, aY, dg, dh, di int32
	var aZ, dj, O, dk, al, a0, am, an, ao, dl, a1, a2, a3, dm, dn, ap int32
	var a4, do, a5, dp, dq, a6, dr, aq, ds, F, dt, du, dv, dw, dx, n int32
	var dy, dz, dA, dB, dC, dD, P, ar, as, at, au, a7, dE, dF, dG, dH int32
	var dI, dJ, dK, a8, dL, dM, av, dN, a9, dO, dP, ba, dQ, dR, dS, dT int32
	var dU, dV, dW, o, dX, dY, dZ, bb, d0, bc, d1, Q, R, S, T, d2 int32
	var d3, d4, d5, d6, d7, U, d8, d9, ea int32
	G = 0
	bd = m.G1
	if bd == 2 {
		goto l
	}
	e = l0
	aw = G
	I = G
	i = G
m:
	bm = m.G1
	if bm == 2 {
		goto n
	}
	p = G
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	q = aw
q:
	bx = m.G1
	if q != 0 {
		goto r
	}
	az = 1
s:
	if az != 0 {
		goto t
	}
	a1 = q
	a2 = I
	a3 = i
u:
	dm = m.G1
	if dm == 0 {
		goto v
	}
	aq = a1
w:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(p == 3) != 0 {
		goto x
	}
	bc = e
y:
	d1 = m.G1
	if d1 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e = bi
	aw = bl
	I = bk
	i = bj
	goto m
c:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = T
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(U))) = e
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	m.StepsLeft = b
	return 0
n:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	p = bs
	goto o
p:
	bu = m.G0
	ax = 16
	V = bu - ax
	m.G0 = V
	m.StepsLeft = b - 1
	ay = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ay
	bv = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bw = Fn10781(m, bv)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + ax
	q = base.B2i32(base.B2i32(bw != 0) == 0)
	goto q
r:
	az = bx
	goto s
t:
	by = m.G1
	aA = 0
	if base.B2i32(by == aA)|base.B2i32(p == aA) != 0 {
		goto A
	}
	K = I
B:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	ac = aK
	aL = base.B2i32(aK == 2)
D:
	if aL != 0 {
		goto E
	}
	aM = 1
F:
	if aM == 0 {
		am = ac
		an = K
		ao = i
		goto f
	}
	k = ac
	g = K
	aN = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto H
	}
	L = k
	y = aN
I:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 1) != 0 {
		goto J
	}
	ae = L
K:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(p == 2) != 0 {
		goto L
	}
	O = g
M:
	dk = m.G1
	if dk == 0 {
		goto N
	}
	a0 = ae
O:
	am = a0
	an = O
	ao = y
f:
	dl = m.G1
	if dl == 0 {
		goto P
	}
	a1 = am
	a2 = an
	a3 = ao
	goto u
A:
	aB = 0
	bz = m.G1
	if bz == 2 {
		goto Q
	}
	c = e
	aD = aB
R:
	bG = m.G1
	if bG == 2 {
		goto S
	}
	j = aB
T:
	bN = m.G1
	if bN != 0 {
		goto U
	}
	r = base.B2i32(c == 0)
V:
	bO = m.G1
	if bO == 0 {
		goto W
	}
	s = r
X:
	bP = m.G1
	if s != 0 {
		goto Y
	}
	aE = 1
Z:
	X = 0
	bQ = m.G1
	if base.B2i32(bQ == X)|base.B2i32(j == X) != 0 {
		goto aa
	}
	aF = X
ab:
	if aF != 0 {
		goto ac
	}
ad:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 1) != 0 {
		goto ae
	}
	f = s
af:
	bV = m.G1
	if bV == 0 {
		goto ag
	}
	t = f
d:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 2) != 0 {
		goto ah
	}
ai:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	Y = t
ak:
	b2 = m.G1
	if b2 == 0 {
		goto al
	}
	J = c
am:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 3) != 0 {
		goto an
	}
ao:
	b6 = m.G1
	if b6 == 0 {
		goto ap
	}
	Z = J
	aa = Y
g:
	b7 = m.G1
	if b7 == 0 {
		goto aq
	}
	ab = Z
ar:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 4) != 0 {
		goto as
	}
at:
	cb = m.G1
	if cb == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cl = m.G1
	if cl == 1 {
		Q = q
		R = I
		S = i
		T = 0
		goto c
	}
	K = aJ
	goto B
Q:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aC)))
	bF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	c = bE
	aD = bF
	goto R
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = w
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = u
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = v
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	aJ = 0
	goto h
S:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	j = bM
	goto T
U:
	r = aD
	goto V
W:
	if r != 0 {
		t = r
		goto d
	}
	if c&3 != 0 {
		t = r
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&2048 != 0 {
		t = W
		goto d
	}
	s = base.B2i32(W&16415 != 16389)
	goto X
Y:
	aE = bP
	goto Z
aa:
	aF = aE
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		u = c
		v = s
		w = 0
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	bT = Fn5081(m, c, 25743500)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bU = m.G1
	if bU == aG {
		u = c
		v = s
		w = aG
		goto a
	}
	f = bT
	goto af
ag:
	if f == 0 {
		Y = f
		goto ak
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bW&1 == 0 {
		Z = c
		aa = f
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+16)))
	bY = base.B2i32(aH&1 == 0)
	if aH&1 == 0 {
		Z = bY
		aa = f
		goto g
	}
	aJ = f
	goto h
ah:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		u = c
		v = t
		w = 2
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	b3 = *(*int32)(unsafe.Add(a, _consts[10]))
	J = b3
	goto am
an:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		u = J
		v = Y
		w = 3
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	b8 = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = b8
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5036(m, ab, 25252060, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		u = ab
		v = aa
		w = 4
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ac = q
	aL = i
	goto D
E:
	aM = cm
	goto F
H:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cp <= x {
		am = k
		an = g
		ao = x
		goto f
	}
	aO = k + 16
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cq&32 != 0 {
		goto av
	}
	aP = aO
aw:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x + ad
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aP+x))))
	L = cs<<(uint(ad)%32) | ad
	y = x
	goto I
av:
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cr
	goto aw
J:
	m.StepsLeft = b - 1
	cu = Fn11033(m, L)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cv = m.G1
	if cv == aQ {
		Q = L
		R = g
		S = y
		T = aQ
		goto c
	}
	ae = cu
	goto K
L:
	aR = 0
	cx = m.G1
	if cx == 2 {
		goto ax
	}
	d = e
	aT = aR
ay:
	cE = m.G1
	if cE == 2 {
		goto az
	}
	l = aR
aA:
	cL = m.G1
	if cL != 0 {
		goto aB
	}
	z = base.B2i32(d == 0)
aC:
	cM = m.G1
	if cM == 0 {
		goto aD
	}
	A = z
aE:
	cN = m.G1
	if A != 0 {
		goto aF
	}
	aU = 1
aG:
	ag = 0
	cO = m.G1
	if base.B2i32(cO == ag)|base.B2i32(l == ag) != 0 {
		goto aH
	}
	aV = ag
aI:
	if aV != 0 {
		goto aJ
	}
aK:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(l == 1) != 0 {
		goto aL
	}
	h = A
aM:
	cT = m.G1
	if cT == 0 {
		goto aN
	}
	B = h
e:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 2) != 0 {
		goto aO
	}
aP:
	cZ = m.G1
	if cZ == 0 {
		goto aQ
	}
	ah = B
aR:
	c0 = m.G1
	if c0 == 0 {
		goto aS
	}
	N = d
aT:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(l == 3) != 0 {
		goto aU
	}
aV:
	c4 = m.G1
	if c4 == 0 {
		goto aW
	}
	ai = N
	aj = ah
i:
	c5 = m.G1
	if c5 == 0 {
		goto aX
	}
	ak = ai
aY:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(l == 4) != 0 {
		goto aZ
	}
a0:
	c9 = m.G1
	if c9 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dj = m.G1
	if dj == 1 {
		Q = ae
		R = g
		S = y
		T = 2
		goto c
	}
	O = aZ
	goto M
ax:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aS)))
	cD = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	d = cC
	aT = cD
	goto ay
b:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = E
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = C
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = D
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	aZ = 0
	goto j
az:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	l = cK
	goto aA
aB:
	z = aT
	goto aC
aD:
	if z != 0 {
		B = z
		goto e
	}
	if d&3 != 0 {
		B = z
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af&2048 != 0 {
		B = af
		goto e
	}
	A = base.B2i32(af&16415 != 16389)
	goto aE
aF:
	aU = cN
	goto aG
aH:
	aV = aU
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		C = d
		D = A
		E = 0
		goto b
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	cR = Fn5081(m, d, 25743500)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cS = m.G1
	if cS == aW {
		C = d
		D = A
		E = aW
		goto b
	}
	h = cR
	goto aM
aN:
	if h == 0 {
		ah = h
		goto aR
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cU&1 == 0 {
		ai = d
		aj = h
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+16)))
	cW = base.B2i32(aX&1 == 0)
	if aX&1 == 0 {
		ai = cW
		aj = h
		goto i
	}
	aZ = h
	goto j
aO:
	m.StepsLeft = b - 1
	Fn5180(m, d)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		C = d
		D = B
		E = 2
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	c1 = *(*int32)(unsafe.Add(a, _consts[10]))
	N = c1
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5036(m, N, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		C = N
		D = ah
		E = 3
		goto b
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	c6 = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = c6
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5036(m, ak, 25252060, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		C = ak
		D = aj
		E = 4
		goto b
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if al != 2 {
		k = al
		g = O
		aN = y
		goto G
	}
	a0 = al
	goto O
P:
	m.StepsLeft = b
	return e
v:
	dn = m.G0
	ap = dn - 16
	m.G0 = ap
	m.StepsLeft = b - 1
	a4 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a4
	do = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	m.StepsLeft = b - 1
	a5 = Fn10805(m, do)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto a2
	}
	a6 = 0
a3:
	m.G0 = ap + 16
	m.StepsLeft = b - 1
	dr = Fn9954(m, a6)
	a = m.M
	b = m.StepsLeft
	aq = dr
	goto w
a2:
	dp = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+32)))
	a6 = dq
	goto a3
x:
	F = 0
	dt = m.G1
	if dt == 2 {
		goto a4
	}
	P = e
	ar = aq
	as = F
	at = F
	au = F
	a7 = F
a5:
	dE = m.G1
	if dE == 2 {
		goto a6
	}
	a8 = F
a7:
	dL = m.G1
	if dL == 0 {
		goto a8
	}
	av = a7
a9:
	dN = m.G1
	a9 = 0
	if base.B2i32(dN == a9)|base.B2i32(a8 == a9) != 0 {
		goto ba
	}
	ba = P
bb:
	dQ = m.G1
	if dQ == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d0 = m.G1
	if d0 == 1 {
		Q = aq
		R = a2
		S = a3
		T = 3
		goto c
	}
	bc = bb
	goto y
a4:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 24
	dx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(n)))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	P = dy
	ar = dz
	as = dA
	at = dB
	au = dC
	a7 = dD
	goto a5
bd:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = av
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 24
	bb = 0
	goto k
a6:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	a8 = dK
	goto a7
a8:
	m.StepsLeft = b - 1
	dM = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	av = dM
	goto a9
ba:
	m.StepsLeft = b - 1
	dO = Fn4870(m, P, ar, as, at, au, av)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto bd
	}
	ba = dO
	goto bb
bc:
	bb = ba
	goto k
z:
	m.StepsLeft = b
	return bc
}
func Fn1715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.StepsLeft
	e := m.M
	var l, p, n, a, o, c, q, r, s, t, u, w, f, d, b, h int32
	var i, v, j, k int32
	l = *(*int32)(unsafe.Add(e, uint32(l0)))
	p = *(*int32)(unsafe.Add(e, uint32(l1)))
	if uint32(l2) <= uint32(p) {
		goto d
	}
	if uint32(l4) <= uint32(l3) {
		goto e
	}
	n = p
	a = l
	o = l3
f:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	*(*int32)(unsafe.Add(e, uint32(l1))) = n + 1
	c = int32(*(*uint8)(unsafe.Add(e, uint32(n))))
	switch c - 181 {
	case 0:
		goto g
	case 1, 11:
		d = c
		b = a
		goto a
	case 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto h
	default:
	}
	switch c - 224 {
	case 0:
		d = c
		b = a
		goto a
	default:
	case 18:
		goto i
	}
h:
	u = int32(*(*uint16)(unsafe.Add(e, uint32(c<<1)+uint32(_consts[11]))))
	if u&1024 == 0 {
		goto c
	}
	if a&540672 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(e, uint32(c)+uint32(_consts[12]))))
	d = w
	b = a | 262144
a:
	*(*uint8)(unsafe.Add(e, uint32(o))) = uint8(d)
	if b&32768 != 0 {
		goto j
	}
	h = b
k:
	i = o + 1
	v = *(*int32)(unsafe.Add(e, uint32(l1)))
	if uint32(l2) <= uint32(v) {
		j = h
		k = i
		goto b
	}
	if uint32(i) < uint32(l4) {
		n = v
		a = h
		o = i
		goto f
	}
	j = h
	k = i
b:
	*(*int32)(unsafe.Add(e, uint32(l0))) = j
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
g:
	if a&8192 != 0 {
		goto l
	}
	s = a & 524288
	if s != 0 {
		goto m
	}
	t = -75
n:
	d = t
	b = int32(uint32(s)>>1) | a
	goto a
i:
	if a&8192 != 0 {
		goto o
	}
	q = a & 524288
	if q != 0 {
		goto p
	}
	r = -14
q:
	d = r
	b = int32(uint32(q)>>1) | a
	goto a
o:
	d = 211
	b = a | 262144
	goto a
p:
	r = -13
	goto q
l:
	d = 204
	b = a | 262144
	goto a
m:
	t = -20
	goto n
c:
	if u&64 == 0 {
		d = c
		b = a
		goto a
	}
	if a&8192 == 0 {
		d = c
		b = a
		goto a
	}
	f = a | 262144
	if c == 220 {
		goto r
	}
	if uint32((c+35)&255) <= 2 {
		goto s
	}
	if c == 252 {
		goto t
	}
	if uint32((c+3)&255) <= 1 {
		goto u
	}
	d = c - 32
	b = f
	goto a
r:
	d = 162
	b = f
	goto a
s:
	d = c - 37
	b = f
	goto a
t:
	d = 188
	b = f
	goto a
u:
	d = c - 63
	b = f
	goto a
j:
	h = b ^ 57344
	goto k
}
func Fn1843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bQ, bR, bS, bT, bU, X, bV, bW, bX, bY, Y, Z, p, ar, bZ int32
	var b0, b1, b2, b3, b4, b5, q, b6, aL, aa, b7, b8, b9, ca, cb, as int32
	var cc, cd, ce, h, z, aM, cf, cg, ch, ci, cj, ck, cl, A, cm, r int32
	var cn, co, aN, aO, aP, s, t, cp, at, aQ, cq, aR, cr, cs, ct, aS int32
	var cu, B, aT, C, D, cv, aU, cw, cx, aV, au, av, cy, cz, ab, cA int32
	var cB, cC, aW, aX, aY, cD, cE, aw, cF, cG, cH, ac, ad, ae, af, cI int32
	var cJ, cK, cL, cM, cN, ax, cO, cP, cQ, aZ, cR, o, cS, cT, E, cU int32
	var a0, cV, cW, cX, cY, cZ, c0, c1, c2, ag, c3, c4, c5, c6, c7, c8 int32
	var c9, da, a1, db, dc, a2, dd, de, df, dg, dh, di, a3, dj, dk, dl int32
	var dm, dn, a4, a5, do, ah, dp, a6, dq, dr, ds, dt, du, a7, dv, dw int32
	var F, a8, dx, dy, dz, dA, dB, dC, dD, a9, dE, dF, ay, dG, ba, dH int32
	var dI, bb, dJ, dK, dL, dM, dN, dO, dP, bc, dQ, dR, dS, bd, dT, c int32
	var dU, dV, az, dW, u, be, j, dX, G, bf, bg, H, dY, I, bh, bi int32
	var J, dZ, bj, K, bk, bl, L, d0, bm, d, e, k, d1, ai, aA, d2 int32
	var bn, bo, bp, bq, aB, aC, aj, v, w, ak, br, d3, bs, bt, aD, i int32
	var bu, l, d4, bv, N, bw, bx, O, d5, by, P, bz, bA, Q, d6, aE int32
	var R, bB, bC, S, d7, bD, bE, f, g, n, d8, al, aF, d9, bF, bG int32
	var bH, bI, aG, aH, am, x, y, an, bJ, ea, bK, bL, aI, bM, bN, ao int32
	var eb, ec, ed, aJ, ee, bO, bP, ef, eg, aK, eh, ei, ej, T, U, V int32
	var W, ek, el, em, en, eo, ep, ap, eq, er, es int32
	_ = ec
	aq = 0
	bQ = m.G1
	if bQ == 2 {
		goto r
	}
	Y = l0
	Z = l1
	p = aq
	ar = aq
s:
	bZ = m.G1
	if bZ == 2 {
		goto t
	}
	q = aq
u:
	b6 = m.G1
	aL = 0
	if base.B2i32(b6 == aL)|base.B2i32(q == aL) != 0 {
		goto v
	}
	o = ar
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	E = Y
y:
	cU = m.G1
	if E != 0 {
		goto z
	}
	a0 = 1
A:
	if a0 != 0 {
		goto B
	}
	bO = E
	bP = p
C:
	ef = m.G1
	if ef == 0 {
		goto D
	}
	aK = bO
E:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(q == 4) != 0 {
		goto F
	}
G:
	ej = m.G1
	if ej == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bV
	Z = bY
	p = bW
	ar = bX
	goto s
c:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = W
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = T
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = V
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	m.StepsLeft = b
	return 0
t:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = b5
	goto u
v:
	aa = 0
	b7 = m.G1
	if b7 == 2 {
		goto I
	}
	h = Y
	z = aa
	aM = aa
J:
	cf = m.G1
	if cf == 2 {
		goto K
	}
	A = aa
L:
	cm = m.G1
	if cm != 0 {
		goto M
	}
	r = base.B2i32(h == 0)
N:
	cn = m.G1
	if cn == 0 {
		goto O
	}
	aP = aa
	s = z
	t = r
P:
	cp = m.G1
	if cp == 0 {
		goto Q
	}
R:
	cq = m.G1
	aR = 0
	if base.B2i32(cq == aR)|base.B2i32(A == aR) != 0 {
		goto S
	}
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	C = s
	D = t
g:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(A == 1) != 0 {
		goto X
	}
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	aV = h
	au = C
	av = D
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	ab = aV
ac:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(A == 2) != 0 {
		goto ad
	}
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	aW = ab
	aX = au
	aY = av
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	aw = aW
ai:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(A == 3) != 0 {
		goto aj
	}
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		T = Y
		U = p
		V = ar
		W = 0
		goto c
	}
	o = aZ
	goto w
I:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	cd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(as)+8))
	h = cc
	z = ce
	aM = cd
	goto J
f:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = af
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ac
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ad
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aZ = 0
	goto h
K:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	A = cl
	goto L
M:
	r = aM
	goto N
O:
	if r != 0 {
		C = z
		D = r
		goto g
	}
	if h&3 != 0 {
		C = z
		D = r
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if co&31 != 12 {
		C = z
		D = r
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = aN & -2
	aP = aO
	s = aN
	t = aO
	goto P
Q:
	at = aP
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 27705632 {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(at)+52))
	if aQ != 0 {
		at = aQ
		goto am
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5076(m, t, 27705632)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ac = h
		ad = s
		ae = t
		af = 0
		goto f
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aS = h + 20
	if s&1 == 0 {
		goto an
	}
	B = aS
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT&1 == 0 {
		aV = B
		au = s
		av = t
		goto aa
	}
	if aT&64 != 0 {
		aW = B
		aX = s
		aY = t
		goto ag
	}
	aZ = B
	goto h
an:
	cu = *(*int32)(unsafe.Add(a, uint32(aS)))
	B = cu
	goto ao
X:
	m.StepsLeft = b - 1
	Fn5077(m, h, 25269095)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cw = m.G1
	if cw == aU {
		ac = h
		ad = C
		ae = D
		af = aU
		goto f
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cz = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = cz
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5036(m, ab, 25238089, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ac = ab
		ad = au
		ae = av
		af = 2
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cE = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = cE
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, aw, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ac = aw
		ad = aX
		ae = aY
		af = 3
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	E = cT & 1
	goto y
z:
	a0 = cU
	goto A
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(q == 1) != 0 {
		goto ap
	}
	ah = E
aq:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(q == 2) != 0 {
		goto ar
	}
	c = ah
as:
	dU = m.G1
	if dU == 0 {
		goto at
	}
	az = p
au:
	dW = m.G1
	if dW == 0 {
		goto av
	}
	ao = az
aw:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(q == 3) != 0 {
		goto ax
	}
ay:
	aJ = ao
i:
	ee = m.G1
	if ee == 0 {
		goto az
	}
	bO = c
	bP = aJ
	goto C
ap:
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	ag = Z
aB:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	a1 = 0
aD:
	if base.B2i32(c3 == 0)|base.B2i32(a1 == 0) != 0 {
		goto aE
	}
	a2 = ag
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = 1
	do = m.G1
	if do == a5 {
		T = E
		U = p
		V = o
		W = a5
		goto c
	}
	ah = a4
	goto aq
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ag = c2
	goto aB
aH:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + a3
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ag
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + a3
	a4 = 0
	goto j
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a1 = da
	goto aD
aE:
	m.StepsLeft = b - 1
	db = Fn7622(m, ag, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aH
	}
	a2 = db
	goto aF
aG:
	a4 = a2
	goto j
ar:
	a6 = 0
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	F = ah
	a8 = a6
aJ:
	dx = m.G1
	if dx == 2 {
		goto aK
	}
	a9 = a6
aL:
	dE = m.G1
	if dE == 0 {
		goto aM
	}
	ay = a8
aN:
	dG = m.G1
	ba = 0
	if base.B2i32(dG == ba)|base.B2i32(a9 == ba) != 0 {
		goto aO
	}
	bb = F
aP:
	dJ = m.G1
	if dJ == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dT = m.G1
	if dT == 1 {
		T = ah
		U = p
		V = o
		W = 2
		goto c
	}
	c = bd
	goto as
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(a7)))
	dw = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	F = dv
	a8 = dw
	goto aJ
aR:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = F
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ay
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	bd = 0
	goto k
aK:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a9 = dD
	goto aL
aM:
	m.StepsLeft = b - 1
	dF = Fn7579(m, F)
	a = m.M
	b = m.StepsLeft
	ay = dF
	goto aN
aO:
	m.StepsLeft = b - 1
	dH = Fn9510(m, ay, F)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aR
	}
	bb = dH
	goto aP
aQ:
	bd = bb
	goto k
at:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	az = dV & 32
	goto au
av:
	if az == 0 {
		goto aS
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&3 == bu {
		goto l
	}
	if l == 0 {
		goto l
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d4 == 0 {
		goto aT
	}
	bv = 1
	N = l - bv
	bw = 0
	bx = base.B2i32(N != bw)
	O = i + bv
	if O&3 == bw {
		f = O
		g = N
		n = bx
		goto a
	}
	if N == 0 {
		f = O
		g = N
		n = bx
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if d5 == 0 {
		x = O
		y = N
		goto d
	}
	by = 2
	P = l - by
	bz = 0
	bA = base.B2i32(P != bz)
	Q = i + by
	if Q&3 == bz {
		f = Q
		g = P
		n = bA
		goto a
	}
	if P == 0 {
		f = Q
		g = P
		n = bA
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if d6 == 0 {
		x = Q
		y = P
		goto d
	}
	aE = 3
	R = l - aE
	bB = 0
	bC = base.B2i32(R != bB)
	S = i + aE
	if S&aE == bB {
		f = S
		g = R
		n = bC
		goto a
	}
	if R == 0 {
		f = S
		g = R
		n = bC
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if d7 == 0 {
		x = S
		y = R
		goto d
	}
	bD = 4
	bE = l - bD
	f = i + bD
	g = bE
	n = base.B2i32(bE != 0)
a:
	if n == 0 {
		goto m
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d8 == 0 {
		aH = f
		am = g
		goto n
	}
	if uint32(g) < 4 {
		aH = f
		am = g
		goto n
	}
	al = f
	aF = g
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	bF = d9 ^ 0
	bG = -2139062144
	if (16843008-bF|bF)&bG != bG {
		x = al
		y = aF
		goto d
	}
	bH = 4
	bI = al + bH
	aG = aF - bH
	if 3 < uint32(aG) {
		al = bI
		aF = aG
		goto aU
	}
	aH = bI
	am = aG
n:
	if am == 0 {
		goto m
	}
	x = aH
	y = am
d:
	an = x
	bJ = y
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 0 == ea {
		goto aW
	}
	bK = 1
	bL = bJ - bK
	if bL != 0 {
		an = an + bK
		bJ = bL
		goto aV
	}
m:
	aI = 0
aX:
	if aI == 0 {
		aJ = i
		goto i
	}
	bM = aI
	bN = i
aY:
	ao = bM - bN
	goto aw
aS:
	u = c + 16
	be = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u&3 == be {
		goto o
	}
	if j == 0 {
		goto o
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dX == 0 {
		goto aZ
	}
	G = j - 1
	bf = 0
	bg = base.B2i32(G != bf)
	H = c + 17
	if H&3 == bf {
		d = H
		e = G
		k = bg
		goto b
	}
	if G == 0 {
		d = H
		e = G
		k = bg
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dY == 0 {
		v = H
		w = G
		goto e
	}
	I = j - 2
	bh = 0
	bi = base.B2i32(I != bh)
	J = c + 18
	if J&3 == bh {
		d = J
		e = I
		k = bi
		goto b
	}
	if I == 0 {
		d = J
		e = I
		k = bi
		goto b
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dZ == 0 {
		v = J
		w = I
		goto e
	}
	bj = 3
	K = j - bj
	bk = 0
	bl = base.B2i32(K != bk)
	L = c + 19
	if L&bj == bk {
		d = L
		e = K
		k = bl
		goto b
	}
	if K == 0 {
		d = L
		e = K
		k = bl
		goto b
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if d0 == 0 {
		v = L
		w = K
		goto e
	}
	bm = j - 4
	d = c + 20
	e = bm
	k = base.B2i32(bm != 0)
b:
	if k == 0 {
		goto p
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if d1 == 0 {
		aC = d
		aj = e
		goto q
	}
	if uint32(e) < 4 {
		aC = d
		aj = e
		goto q
	}
	ai = d
	aA = e
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bn = d2 ^ 0
	bo = -2139062144
	if (16843008-bn|bn)&bo != bo {
		v = ai
		w = aA
		goto e
	}
	bp = 4
	bq = ai + bp
	aB = aA - bp
	if 3 < uint32(aB) {
		ai = bq
		aA = aB
		goto a0
	}
	aC = bq
	aj = aB
q:
	if aj == 0 {
		goto p
	}
	v = aC
	w = aj
e:
	ak = v
	br = w
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 0 == d3 {
		goto a2
	}
	bs = 1
	bt = br - bs
	if bt != 0 {
		ak = ak + bs
		br = bt
		goto a1
	}
p:
	aD = 0
a3:
	if aD != 0 {
		bM = aD
		bN = u
		goto aY
	}
	aJ = u
	goto i
o:
	d = u
	e = j
	k = base.B2i32(j != be)
	goto b
aZ:
	v = u
	w = j
	goto e
a2:
	aD = ak
	goto a3
l:
	f = i
	g = l
	n = base.B2i32(l != bu)
	goto a
aT:
	x = i
	y = l
	goto d
aW:
	aI = an
	goto aX
ax:
	m.StepsLeft = b - 1
	ec = Fn9476(m, c, ao)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		T = c
		U = ao
		V = o
		W = 3
		goto c
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = c
	m.StepsLeft = b
	return Z
D:
	eg = *(*int32)(unsafe.Add(a, _consts[13]))
	aK = eg
	goto E
F:
	m.StepsLeft = b - 1
	Fn5036(m, aK, 25235704, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		T = aK
		U = bP
		V = o
		W = 4
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bQ, bR, bS, bT, bU, X, bV, bW, bX, bY, Y, Z, p, ar, bZ int32
	var b0, b1, b2, b3, b4, b5, q, b6, aL, aa, b7, b8, b9, ca, cb, as int32
	var cc, cd, ce, h, z, aM, cf, cg, ch, ci, cj, ck, cl, A, cm, r int32
	var cn, co, aN, aO, aP, s, t, cp, at, aQ, cq, aR, cr, cs, ct, aS int32
	var cu, B, aT, C, D, cv, aU, cw, cx, aV, au, av, cy, cz, ab, cA int32
	var cB, cC, aW, aX, aY, cD, cE, aw, cF, cG, cH, ac, ad, ae, af, cI int32
	var cJ, cK, cL, cM, cN, ax, cO, cP, cQ, aZ, cR, o, cS, cT, E, cU int32
	var a0, cV, cW, cX, cY, cZ, c0, c1, c2, ag, c3, c4, c5, c6, c7, c8 int32
	var c9, da, a1, db, dc, a2, dd, de, df, dg, dh, di, a3, dj, dk, dl int32
	var dm, dn, a4, a5, do, ah, dp, a6, dq, dr, ds, dt, du, a7, dv, dw int32
	var F, a8, dx, dy, dz, dA, dB, dC, dD, a9, dE, dF, ay, dG, ba, dH int32
	var dI, bb, dJ, dK, dL, dM, dN, dO, dP, bc, dQ, dR, dS, bd, dT, c int32
	var dU, dV, az, dW, u, be, j, dX, G, bf, bg, H, dY, I, bh, bi int32
	var J, dZ, bj, K, bk, bl, L, d0, bm, d, e, k, d1, ai, aA, d2 int32
	var bn, bo, bp, bq, aB, aC, aj, v, w, ak, br, d3, bs, bt, aD, i int32
	var bu, l, d4, bv, N, bw, bx, O, d5, by, P, bz, bA, Q, d6, aE int32
	var R, bB, bC, S, d7, bD, bE, f, g, n, d8, al, aF, d9, bF, bG int32
	var bH, bI, aG, aH, am, x, y, an, bJ, ea, bK, bL, aI, bM, bN, ao int32
	var eb, ec, ed, aJ, ee, bO, bP, ef, eg, aK, eh, ei, ej, T, U, V int32
	var W, ek, el, em, en, eo, ep, ap, eq, er, es int32
	_ = ec
	aq = 0
	bQ = m.G1
	if bQ == 2 {
		goto r
	}
	Y = l0
	Z = l1
	p = aq
	ar = aq
s:
	bZ = m.G1
	if bZ == 2 {
		goto t
	}
	q = aq
u:
	b6 = m.G1
	aL = 0
	if base.B2i32(b6 == aL)|base.B2i32(q == aL) != 0 {
		goto v
	}
	o = ar
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	E = Y
y:
	cU = m.G1
	if E != 0 {
		goto z
	}
	a0 = 1
A:
	if a0 != 0 {
		goto B
	}
	bO = E
	bP = p
C:
	ef = m.G1
	if ef == 0 {
		goto D
	}
	aK = bO
E:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(q == 4) != 0 {
		goto F
	}
G:
	ej = m.G1
	if ej == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bV
	Z = bY
	p = bW
	ar = bX
	goto s
c:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = W
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = T
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = V
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	m.StepsLeft = b
	return 0
t:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = b5
	goto u
v:
	aa = 0
	b7 = m.G1
	if b7 == 2 {
		goto I
	}
	h = Y
	z = aa
	aM = aa
J:
	cf = m.G1
	if cf == 2 {
		goto K
	}
	A = aa
L:
	cm = m.G1
	if cm != 0 {
		goto M
	}
	r = base.B2i32(h == 0)
N:
	cn = m.G1
	if cn == 0 {
		goto O
	}
	aP = aa
	s = z
	t = r
P:
	cp = m.G1
	if cp == 0 {
		goto Q
	}
R:
	cq = m.G1
	aR = 0
	if base.B2i32(cq == aR)|base.B2i32(A == aR) != 0 {
		goto S
	}
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	C = s
	D = t
g:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(A == 1) != 0 {
		goto X
	}
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	aV = h
	au = C
	av = D
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	ab = aV
ac:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(A == 2) != 0 {
		goto ad
	}
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	aW = ab
	aX = au
	aY = av
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	aw = aW
ai:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(A == 3) != 0 {
		goto aj
	}
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		T = Y
		U = p
		V = ar
		W = 0
		goto c
	}
	o = aZ
	goto w
I:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	cd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(as)+8))
	h = cc
	z = ce
	aM = cd
	goto J
f:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = af
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ac
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ad
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aZ = 0
	goto h
K:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	A = cl
	goto L
M:
	r = aM
	goto N
O:
	if r != 0 {
		C = z
		D = r
		goto g
	}
	if h&3 != 0 {
		C = z
		D = r
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if co&31 != 12 {
		C = z
		D = r
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = aN & -2
	aP = aO
	s = aN
	t = aO
	goto P
Q:
	at = aP
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 27705632 {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(at)+52))
	if aQ != 0 {
		at = aQ
		goto am
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5076(m, t, 27705632)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ac = h
		ad = s
		ae = t
		af = 0
		goto f
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aS = h + 20
	if s&1 == 0 {
		goto an
	}
	B = aS
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT&1 == 0 {
		aV = B
		au = s
		av = t
		goto aa
	}
	if aT&64 != 0 {
		aW = B
		aX = s
		aY = t
		goto ag
	}
	aZ = B
	goto h
an:
	cu = *(*int32)(unsafe.Add(a, uint32(aS)))
	B = cu
	goto ao
X:
	m.StepsLeft = b - 1
	Fn5077(m, h, 25269095)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cw = m.G1
	if cw == aU {
		ac = h
		ad = C
		ae = D
		af = aU
		goto f
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cz = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = cz
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5036(m, ab, 25238089, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ac = ab
		ad = au
		ae = av
		af = 2
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cE = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = cE
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, aw, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ac = aw
		ad = aX
		ae = aY
		af = 3
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	E = cT & 1
	goto y
z:
	a0 = cU
	goto A
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(q == 1) != 0 {
		goto ap
	}
	ah = E
aq:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(q == 2) != 0 {
		goto ar
	}
	c = ah
as:
	dU = m.G1
	if dU == 0 {
		goto at
	}
	az = p
au:
	dW = m.G1
	if dW == 0 {
		goto av
	}
	ao = az
aw:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(q == 3) != 0 {
		goto ax
	}
ay:
	aJ = ao
i:
	ee = m.G1
	if ee == 0 {
		goto az
	}
	bO = c
	bP = aJ
	goto C
ap:
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	ag = Z
aB:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	a1 = 0
aD:
	if base.B2i32(c3 == 0)|base.B2i32(a1 == 0) != 0 {
		goto aE
	}
	a2 = ag
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = 1
	do = m.G1
	if do == a5 {
		T = E
		U = p
		V = o
		W = a5
		goto c
	}
	ah = a4
	goto aq
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ag = c2
	goto aB
aH:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + a3
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ag
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + a3
	a4 = 0
	goto j
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a1 = da
	goto aD
aE:
	m.StepsLeft = b - 1
	db = Fn7622(m, ag, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aH
	}
	a2 = db
	goto aF
aG:
	a4 = a2
	goto j
ar:
	a6 = 0
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	F = ah
	a8 = a6
aJ:
	dx = m.G1
	if dx == 2 {
		goto aK
	}
	a9 = a6
aL:
	dE = m.G1
	if dE == 0 {
		goto aM
	}
	ay = a8
aN:
	dG = m.G1
	ba = 0
	if base.B2i32(dG == ba)|base.B2i32(a9 == ba) != 0 {
		goto aO
	}
	bb = F
aP:
	dJ = m.G1
	if dJ == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dT = m.G1
	if dT == 1 {
		T = ah
		U = p
		V = o
		W = 2
		goto c
	}
	c = bd
	goto as
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(a7)))
	dw = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	F = dv
	a8 = dw
	goto aJ
aR:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = F
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ay
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	bd = 0
	goto k
aK:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a9 = dD
	goto aL
aM:
	m.StepsLeft = b - 1
	dF = Fn7579(m, F)
	a = m.M
	b = m.StepsLeft
	ay = dF
	goto aN
aO:
	m.StepsLeft = b - 1
	dH = Fn9510(m, ay, F)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aR
	}
	bb = dH
	goto aP
aQ:
	bd = bb
	goto k
at:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	az = dV & 32
	goto au
av:
	if az == 0 {
		goto aS
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&3 == bu {
		goto l
	}
	if l == 0 {
		goto l
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d4 == 0 {
		goto aT
	}
	bv = 1
	N = l - bv
	bw = 0
	bx = base.B2i32(N != bw)
	O = i + bv
	if O&3 == bw {
		f = O
		g = N
		n = bx
		goto a
	}
	if N == 0 {
		f = O
		g = N
		n = bx
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if d5 == 0 {
		x = O
		y = N
		goto d
	}
	by = 2
	P = l - by
	bz = 0
	bA = base.B2i32(P != bz)
	Q = i + by
	if Q&3 == bz {
		f = Q
		g = P
		n = bA
		goto a
	}
	if P == 0 {
		f = Q
		g = P
		n = bA
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if d6 == 0 {
		x = Q
		y = P
		goto d
	}
	aE = 3
	R = l - aE
	bB = 0
	bC = base.B2i32(R != bB)
	S = i + aE
	if S&aE == bB {
		f = S
		g = R
		n = bC
		goto a
	}
	if R == 0 {
		f = S
		g = R
		n = bC
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if d7 == 0 {
		x = S
		y = R
		goto d
	}
	bD = 4
	bE = l - bD
	f = i + bD
	g = bE
	n = base.B2i32(bE != 0)
a:
	if n == 0 {
		goto m
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d8 == 0 {
		aH = f
		am = g
		goto n
	}
	if uint32(g) < 4 {
		aH = f
		am = g
		goto n
	}
	al = f
	aF = g
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	bF = d9 ^ 0
	bG = -2139062144
	if (16843008-bF|bF)&bG != bG {
		x = al
		y = aF
		goto d
	}
	bH = 4
	bI = al + bH
	aG = aF - bH
	if 3 < uint32(aG) {
		al = bI
		aF = aG
		goto aU
	}
	aH = bI
	am = aG
n:
	if am == 0 {
		goto m
	}
	x = aH
	y = am
d:
	an = x
	bJ = y
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 0 == ea {
		goto aW
	}
	bK = 1
	bL = bJ - bK
	if bL != 0 {
		an = an + bK
		bJ = bL
		goto aV
	}
m:
	aI = 0
aX:
	if aI == 0 {
		aJ = i
		goto i
	}
	bM = aI
	bN = i
aY:
	ao = bM - bN
	goto aw
aS:
	u = c + 16
	be = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u&3 == be {
		goto o
	}
	if j == 0 {
		goto o
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dX == 0 {
		goto aZ
	}
	G = j - 1
	bf = 0
	bg = base.B2i32(G != bf)
	H = c + 17
	if H&3 == bf {
		d = H
		e = G
		k = bg
		goto b
	}
	if G == 0 {
		d = H
		e = G
		k = bg
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dY == 0 {
		v = H
		w = G
		goto e
	}
	I = j - 2
	bh = 0
	bi = base.B2i32(I != bh)
	J = c + 18
	if J&3 == bh {
		d = J
		e = I
		k = bi
		goto b
	}
	if I == 0 {
		d = J
		e = I
		k = bi
		goto b
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dZ == 0 {
		v = J
		w = I
		goto e
	}
	bj = 3
	K = j - bj
	bk = 0
	bl = base.B2i32(K != bk)
	L = c + 19
	if L&bj == bk {
		d = L
		e = K
		k = bl
		goto b
	}
	if K == 0 {
		d = L
		e = K
		k = bl
		goto b
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if d0 == 0 {
		v = L
		w = K
		goto e
	}
	bm = j - 4
	d = c + 20
	e = bm
	k = base.B2i32(bm != 0)
b:
	if k == 0 {
		goto p
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if d1 == 0 {
		aC = d
		aj = e
		goto q
	}
	if uint32(e) < 4 {
		aC = d
		aj = e
		goto q
	}
	ai = d
	aA = e
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bn = d2 ^ 0
	bo = -2139062144
	if (16843008-bn|bn)&bo != bo {
		v = ai
		w = aA
		goto e
	}
	bp = 4
	bq = ai + bp
	aB = aA - bp
	if 3 < uint32(aB) {
		ai = bq
		aA = aB
		goto a0
	}
	aC = bq
	aj = aB
q:
	if aj == 0 {
		goto p
	}
	v = aC
	w = aj
e:
	ak = v
	br = w
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 0 == d3 {
		goto a2
	}
	bs = 1
	bt = br - bs
	if bt != 0 {
		ak = ak + bs
		br = bt
		goto a1
	}
p:
	aD = 0
a3:
	if aD != 0 {
		bM = aD
		bN = u
		goto aY
	}
	aJ = u
	goto i
o:
	d = u
	e = j
	k = base.B2i32(j != be)
	goto b
aZ:
	v = u
	w = j
	goto e
a2:
	aD = ak
	goto a3
l:
	f = i
	g = l
	n = base.B2i32(l != bu)
	goto a
aT:
	x = i
	y = l
	goto d
aW:
	aI = an
	goto aX
ax:
	m.StepsLeft = b - 1
	ec = Fn9476(m, c, ao)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		T = c
		U = ao
		V = o
		W = 3
		goto c
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(o)+108)) = c
	m.StepsLeft = b
	return Z
D:
	eg = *(*int32)(unsafe.Add(a, _consts[13]))
	aK = eg
	goto E
F:
	m.StepsLeft = b - 1
	Fn5036(m, aK, 25235704, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		T = aK
		U = bP
		V = o
		W = 4
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1914(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6, a7, j, c, L, ag int32
	var N, a8, a9, ba, bb, bc, bd, be, k, bf, bg, l, bh, bi, x, bj int32
	var ah, bk, bl, bm, bn, bo, ai, bp, bq, n, o, br, bs, bt, bu, bv int32
	var bw, bx, O, by, aj, bz, ak, al, bA, bB, P, bC, y, bD, bE, Q int32
	var bF, bG, am, bH, an, bI, ao, ap, aq, bJ, bK, bL, bM, bN, bO, ar int32
	var bP, bQ, bR, R, bS, as, bT, d, bU, at, z, p, bV, au, av, A int32
	var bW, B, bX, bY, bZ, b0, b1, e, b2, b3, b4, b5, b6, b7, S, q int32
	var T, aw, ax, ay, b8, b9, ca, cb, cc, cd, ce, U, cf, cg, az, aA int32
	var ch, V, f, W, ci, aB, cj, ck, r, cl, aC, aD, cm, cn, aE, X int32
	var Y, co, cp, aF, cq, aG, cr, aH, aI, aJ, cs, ct, cu, cv, cw, cx int32
	var g, cy, cz, cA, aK, aL, cB, s, cC, cD, C, cE, cF, cG, cH, cI int32
	var cJ, aM, cK, cL, t, u, cM, cN, cO, cP, cQ, cR, cS, Z, cT, aN int32
	var cU, aO, aP, cV, cW, aa, cX, D, cY, cZ, ab, c0, c1, aQ, c2, aR int32
	var c3, aS, aT, aU, c4, c5, c6, c7, c8, c9, aV, da, db, dc, ac, dd int32
	var aW, de, h, E, ad, df, dg, dh, di, F, ae, af, dj, dk, dl, aX int32
	var dm, G, H, I, J, K, dn, do, dp, dq, dr, ds, v, dt, du, dv int32
	w = 0
	aY = m.G1
	if aY == 2 {
		goto i
	}
	j = l0
	c = l1
	L = w
	ag = w
	N = w
j:
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	k = w
l:
	bf = m.G1
	if bf == 0 {
		goto m
	}
	l = ag
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	x = j
p:
	bj = m.G1
	ah = 0
	if base.B2i32(bj == ah)|base.B2i32(k == ah) != 0 {
		goto q
	}
	as = x
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	d = as
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	z = L
	p = N
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	A = z
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	s = c
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	C = d
B:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	aW = C
D:
	de = m.G1
	if de == 0 {
		goto E
	}
	h = aW
	E = s
	ad = A
d:
	df = m.G1
	if df == 0 {
		goto F
	}
	F = h
	ae = ad
	af = p
G:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	aX = F
I:
	dm = m.G1
	if dm == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = a3
	c = a7
	L = a4
	ag = a5
	N = a6
	goto j
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = K
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = J
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	m.StepsLeft = b
	return 0
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	k = be
	goto l
m:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+136))
	l = bg
	goto n
o:
	if l != 0 {
		d = j
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+132))
	x = bi
	goto p
q:
	bk = m.G1
	if bk == 2 {
		goto K
	}
	n = c
	o = x
L:
	br = m.G1
	if br == 2 {
		goto M
	}
	O = 0
N:
	by = m.G1
	if o != 0 {
		goto O
	}
	aj = 1
P:
	if aj != 0 {
		goto Q
	}
	y = n
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	Q = o
T:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(O == 1) != 0 {
		goto U
	}
	an = y
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bS = m.G1
	if bS == 1 {
		G = x
		H = c
		I = L
		J = N
		K = 0
		goto a
	}
	as = R
	goto r
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	bq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	n = bp
	o = bq
	goto L
e:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aq
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	R = 0
	goto b
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	O = bx
	goto N
O:
	aj = by
	goto P
Q:
	bz = m.G1
	ak = 0
	if base.B2i32(bz == ak)|base.B2i32(O == ak) != 0 {
		goto X
	}
	P = n
Y:
	bC = m.G1
	if bC == 0 {
		goto Z
	}
	y = P
	goto R
X:
	al = 0
	m.StepsLeft = b - 1
	bA = Fn4593(m, n, al)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		ao = n
		ap = o
		aq = al
		goto e
	}
	P = bA
	goto Y
Z:
	R = P
	goto b
S:
	bE = *(*int32)(unsafe.Add(a, uint32(o+68)))
	Q = bE & 16777215
	goto T
U:
	m.StepsLeft = b - 1
	bG = Fn4593(m, y, Q)
	a = m.M
	b = m.StepsLeft
	am = 1
	bH = m.G1
	if bH == am {
		ao = y
		ap = Q
		aq = am
		goto e
	}
	an = bG
	goto V
W:
	R = an
	goto b
s:
	m.StepsLeft = b
	return c
u:
	at = *(*int32)(unsafe.Add(a, uint32(d)+140))
	z = base.B2i32(at == 0)
	p = at
	goto v
w:
	if z != 0 {
		h = d
		E = c
		ad = z
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l+71))))
	av = base.B2i32(au&1 == 0)
	if au&1 == 0 {
		h = d
		E = c
		ad = av
		goto d
	}
	A = av
	goto x
y:
	B = 0
	bX = m.G1
	if bX == 2 {
		goto aa
	}
	S = p
	q = c
	T = 131072
	aw = B
	ax = B
	ay = B
ab:
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	U = B
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	V = aw
	f = ax
	W = ay
af:
	ci = m.G1
	aB = 0
	if base.B2i32(ci == aB)|base.B2i32(U == aB) != 0 {
		goto ag
	}
	r = q
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	X = r
	Y = V
aj:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(U == 1) != 0 {
		goto ak
	}
	aG = X
al:
	cr = m.G1
	if cr == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = 1
	cB = m.G1
	if cB == aL {
		G = d
		H = c
		I = A
		J = p
		K = aL
		goto a
	}
	s = aK
	goto z
aa:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 24
	b1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = b2
	q = b7
	T = b3
	aw = b4
	ax = b5
	ay = b6
	goto ab
g:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aJ
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	aK = 0
	goto f
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	U = ce
	goto ad
ae:
	cg = m.G0
	az = cg - 16
	m.G0 = az
	aA = q + 12
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	V = aA
	f = az
	W = ch
	goto af
ag:
	m.StepsLeft = b - 1
	cj = Fn9527(m, q)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aH = q
		aI = V
		aJ = 0
		goto g
	}
	r = cj
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	aC = r + 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	cm = base.B2i32(aD&32 == 0)
	if aD&32 == 0 {
		goto an
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = cn
ao:
	X = cm
	Y = aE
	goto aj
an:
	aE = aC
	goto ao
ak:
	m.StepsLeft = b - 1
	cp = Fn10470(m, S, Y, W, 2, T)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cq = m.G1
	if cq == aF {
		aH = X
		aI = Y
		aJ = aF
		goto g
	}
	aG = cp
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	aK = aG
	goto f
A:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+132))
	C = cD
	goto B
C:
	cF = m.G1
	if cF == 2 {
		goto ap
	}
	t = s
	u = C
aq:
	cM = m.G1
	if cM == 2 {
		goto ar
	}
	Z = 0
as:
	cT = m.G1
	if u != 0 {
		goto at
	}
	aN = 1
au:
	if aN != 0 {
		goto av
	}
	D = t
aw:
	cY = m.G1
	if cY == 0 {
		goto ax
	}
	ab = u
ay:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(Z == 1) != 0 {
		goto az
	}
	aR = D
aA:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dd = m.G1
	if dd == 1 {
		G = C
		H = s
		I = A
		J = p
		K = 2
		goto a
	}
	aW = ac
	goto D
ap:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	cL = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	t = cK
	u = cL
	goto aq
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aU
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	ac = 0
	goto c
ar:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	Z = cS
	goto as
at:
	aN = cT
	goto au
av:
	cU = m.G1
	aO = 0
	if base.B2i32(cU == aO)|base.B2i32(Z == aO) != 0 {
		goto aC
	}
	aa = t
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	D = aa
	goto aw
aC:
	aP = 0
	m.StepsLeft = b - 1
	cV = Fn4593(m, t, aP)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aS = t
		aT = u
		aU = aP
		goto h
	}
	aa = cV
	goto aD
aE:
	ac = aa
	goto c
ax:
	cZ = *(*int32)(unsafe.Add(a, uint32(u+68)))
	ab = cZ & 16777215
	goto ay
az:
	m.StepsLeft = b - 1
	c1 = Fn4593(m, D, ab)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	c2 = m.G1
	if c2 == aQ {
		aS = D
		aT = ab
		aU = aQ
		goto h
	}
	aR = c1
	goto aA
aB:
	ac = aR
	goto c
E:
	m.StepsLeft = b
	return s
F:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+132))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+116))
	di = *(*int32)(unsafe.Add(a, uint32(h)+144))
	F = di
	ae = dh
	af = dg
	goto G
H:
	m.StepsLeft = b - 1
	dk = Fn9509(m, E, l, af, ae, F)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		G = F
		H = E
		I = ae
		J = af
		K = 3
		goto a
	}
	aX = dk
	goto I
J:
	m.StepsLeft = b
	return aX
}
func Fn1967(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, at, au, av, aw, ax, i, ay, az, aA, aB, c, N, v, O, aC int32
	var aD, aE, aF, aG, aH, aI, w, aJ, x, j, P, y, aK, Q, k, aL int32
	var R, S, T, aM, U, V, l, z, n, aN, W, aO, aP, d, aQ, A int32
	var o, B, X, C, D, p, Y, E, Z, aR, q, aa, aS, r, aT, aU int32
	var aV, aW, aX, e, aY, aZ, a0, a1, a2, F, G, f, ab, ac, a3, a4 int32
	var a5, a6, a7, a8, a9, H, ba, bb, I, ad, bc, J, ae, s, bd, be int32
	var t, bf, af, ag, bg, bh, K, bi, bj, bk, bl, L, bm, bn, ah, bo int32
	var ai, bp, aj, ak, al, bq, br, bs, bt, bu, bv, g, bw, bx, by, am int32
	var an, bz, ao, bA, ap, aq, ar, as, bB, bC, bD, bE, bF, bG, u, bH int32
	var bI, bJ int32
	h = 0
	at = m.G1
	if at == 2 {
		goto d
	}
	c = l0
	N = h
	v = h
	O = h
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	w = h
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	l = N
	z = v
	n = O
i:
	aN = m.G1
	W = 0
	if base.B2i32(aN == W)|base.B2i32(w == W) != 0 {
		goto j
	}
	d = z
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	q = c
	aa = l
m:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(w == 1) != 0 {
		goto n
	}
	ao = q
o:
	bA = m.G1
	if bA == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ay
	N = aB
	v = aA
	O = az
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = as
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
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
	w = aI
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j = c + 8
	if x == j {
		goto q
	}
	P = 0
	y = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Q = base.B2i32(aK != 0) + P
	k = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aL = base.B2i32(j != k)
	if j != k {
		P = Q
		y = k
		goto r
	}
	R = Q
	S = k
	T = aL
s:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = 0
	V = R + base.B2i32(aM != U)
	if V == U {
		goto t
	}
	l = V<<2 + 4
	z = T
	n = j
	goto i
q:
	R = 0
	S = x
	T = v
	goto s
t:
	m.StepsLeft = b
	return 2
j:
	m.StepsLeft = b - 1
	aO = Fn5775(m, l)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		ap = c
		aq = l
		ar = z
		as = 0
		goto a
	}
	d = aO
	goto k
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if A == n {
		goto u
	}
	o = 0
	B = A
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if X != 0 {
		goto w
	}
	C = o
x:
	D = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if n != D {
		o = C
		B = D
		goto v
	}
	p = C
	Y = D
y:
	E = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if E != 0 {
		goto z
	}
	Z = p
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	aR = *(*int32)(unsafe.Add(a, _consts[15]))
	q = aR
	aa = E
	goto m
u:
	p = 0
	Y = A
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(d+4+o<<2))) = X
	C = o + 1
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(d+p<<2)+4)) = E
	Z = p + 1
	goto A
n:
	r = 0
	aT = m.G1
	if aT == 2 {
		goto B
	}
	F = q
	G = d
	f = 27705700
	ab = r
	ac = r
C:
	a3 = m.G1
	if a3 == 2 {
		goto D
	}
	H = r
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	J = ab
	ae = r
	s = ac
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
	t = F
I:
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(H == af) != 0 {
		goto J
	}
K:
	bh = m.G1
	if bh == 0 {
		goto L
	}
	K = t
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	L = s
O:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(H == 1) != 0 {
		goto P
	}
	ai = f
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	an = 1
	bz = m.G1
	if bz == an {
		ap = q
		aq = aa
		ar = d
		as = an
		goto a
	}
	ao = am
	goto o
B:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = aY
	G = aZ
	f = a0
	ab = a2
	ac = a1
	goto C
c:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = al
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	am = 0
	goto b
D:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	H = a9
	goto E
F:
	bb = m.G0
	I = bb - 16
	m.G0 = I
	m.StepsLeft = b - 1
	ad = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ad
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f+60))))
	J = I
	ae = base.B2i32(bc&2 == 0)
	s = ad
	goto G
H:
	if ae != 0 {
		K = F
		goto M
	}
	be = *(*int32)(unsafe.Add(a, _consts[16]))
	t = be
	goto I
J:
	ag = 0
	m.StepsLeft = b - 1
	Fn5036(m, t, 25300009, ag)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		aj = t
		ak = s
		al = ag
		goto c
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bj = *(*int32)(unsafe.Add(a, uint32(s+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	L = bl
	goto O
P:
	m.StepsLeft = b - 1
	bn = Fn5610(m, L, K, 0, G, f, 24)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bo = m.G1
	if bo == ah {
		aj = K
		ak = L
		al = ah
		goto c
	}
	ai = bn
	goto Q
R:
	m.G0 = J + 16
	am = ai
	goto b
p:
	m.StepsLeft = b
	return ao
}
func Fn2009(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, C, D, E, F, G, f, H, I, J, K, L, b, e, q, r int32
	var s, N, O, P, Q, R, S, T, l, U, V, n, t, W, g, c int32
	var k, X, u, Y, v, Z, aa, ab, ac, ad, ae, w, x, af, o, ag int32
	var ah, y, ai, aj, z, p, h, ak, A, al, am, an, B, ao, ap, aq int32
	var ar, as, at, i, au, av, aw int32
	j = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	b = l0
	e = l1
	q = j
	r = j
	s = j
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	l = j
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	g = q
	c = r
	k = s
i:
	X = m.G1
	if k != 0 {
		goto j
	}
	u = 1
k:
	if u != 0 {
		goto l
	}
m:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto n
	}
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = base.B2i32(uint32(c) <= uint32(ad-ae))
o:
	if w != 0 {
		goto p
	}
	x = 1
q:
	if x != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
a:
	an = m.G1
	if an == 0 {
		goto u
	}
v:
	m.StepsLeft = d
	return
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = H
	e = I
	q = L
	r = J
	s = K
	goto e
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = d
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	goto g
h:
	V = m.G0
	n = V - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = n
	c = t
	k = base.B2i32(uint32(t) <= uint32(W))
	goto i
j:
	u = X
	goto k
l:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(l == v) != 0 {
		goto w
	}
x:
	aa = m.G1
	if aa == 0 {
		goto a
	}
	goto m
w:
	m.StepsLeft = d - 1
	Fn1960(m, b, e)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		B = 0
		goto b
	}
	goto x
n:
	w = k
	goto o
p:
	x = ab
	goto q
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
z:
	goto s
y:
	o = 1
	m.StepsLeft = d - 1
	Fn1962(m, b, 0, c, o)
	a = m.M
	d = m.StepsLeft
	ag = m.G1
	if ag == o {
		B = o
		goto b
	}
	goto z
t:
	y = e + 16
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ai&32 != 0 {
		goto A
	}
	z = y
B:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(p) < uint32(c) {
		goto C
	}
	h = c
D:
	if h != 0 {
		goto E
	}
F:
	if uint32(c) <= uint32(p) {
		goto c
	}
	A = c - h
	if A == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, al+h, int32(0), A)
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + am
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	goto a
A:
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aj
	goto B
C:
	h = p
	goto D
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, ak, z, h)
	goto F
u:
	m.G0 = g + 16
	goto v
}
func Fn2024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, P, Q, R, S, T, g, U, V, W, X, Y, c, x, h, i int32
	var D, Z, aa, ab, ac, ad, ae, af, j, ag, d, ah, ai, E, F, y int32
	var e, f, aj, q, z, A, ak, G, al, am, H, an, I, B, J, r int32
	var ao, K, ap, aq, k, l, n, ar, as, at, L, N, O, au, av, C int32
	var aw, ax, ay, s, t, u, v, w, az, aA, aB, aC, aD, aE, o, aF int32
	var aG, aH int32
	p = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	x = l1
	h = p
	i = p
	D = p
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	j = p
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	y = h
	e = i
	f = d
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	A = y
l:
	ak = m.G1
	G = 0
	if base.B2i32(ak == G)|base.B2i32(j == G) != 0 {
		goto m
	}
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	H = A
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	r = H
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	k = r
	l = e
	n = f
b:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	L = k
	N = l
	O = n
y:
	au = m.G1
	if au == 0 {
		goto z
	}
	C = c
A:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	ay = m.G1
	if ay == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = U
	x = V
	h = W
	i = Y
	D = X
	goto d
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = w
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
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
	j = af
	goto f
g:
	d = D
	goto h
i:
	if d != 0 {
		k = h
		l = i
		n = d
		goto b
	}
	if c&3 != 0 {
		k = h
		l = i
		n = d
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		k = h
		l = i
		n = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = E & -2
	y = F
	e = E
	f = F
	goto j
k:
	q = y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27705892 {
		H = q
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if z != 0 {
		q = z
		goto E
	}
	A = z
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, f, 27705892)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		s = c
		t = A
		u = e
		v = f
		w = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if e&1 == 0 {
		goto F
	}
	J = I
G:
	r = J
	goto r
F:
	B = *(*int32)(unsafe.Add(a, uint32(I)))
	if B == 0 {
		L = B
		N = e
		O = f
		goto y
	}
	J = B
	goto G
s:
	m.StepsLeft = b - 1
	Fn1999(m, r, x)
	a = m.M
	b = m.StepsLeft
	K = 1
	ap = m.G1
	if ap == K {
		s = c
		t = r
		u = e
		v = f
		w = K
		goto a
	}
	goto t
u:
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25217716)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		s = c
		t = k
		u = l
		v = n
		w = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	C = av
	goto A
B:
	m.StepsLeft = b - 1
	Fn5036(m, C, 25186653, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		s = C
		t = L
		u = N
		v = O
		w = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2043(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ah, ai, aj, ak, al, y, am, an, ao, c, i, G, ap, aq, ar int32
	var as, at, au, av, j, aw, d, ax, ay, H, I, J, e, f, az, z int32
	var K, aA, L, aB, aC, aD, N, A, o, B, aE, aF, O, P, Q, R int32
	var p, aG, aH, S, q, T, r, aI, U, aJ, aK, aL, aM, aN, V, aO int32
	var aP, s, W, aQ, aR, aS, aT, aU, aV, aW, X, aX, aY, t, aZ, Y int32
	var C, a0, a1, g, a2, Z, a3, aa, a4, a5, a6, a7, a8, a9, ab, ba int32
	var bb, bc, ac, ad, bd, D, be, h, k, l, bf, bg, bh, ae, af, ag int32
	var bi, bj, E, bk, bl, bm, u, v, w, x, bn, bo, bp, bq, br, bs int32
	var F, bt, bu, bv int32
	n = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	c = l0
	i = n
	G = n
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	j = n
g:
	aw = m.G1
	if aw != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	J = n
	e = i
	f = d
k:
	az = m.G1
	if az == 0 {
		goto l
	}
m:
	aA = m.G1
	L = 0
	if base.B2i32(aA == L)|base.B2i32(j == L) != 0 {
		goto n
	}
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	r = c
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	D = r
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	h = D
	k = e
	l = f
b:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	ae = h
	af = k
	ag = l
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	E = ae
B:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = am
	i = ao
	G = an
	goto e
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = x
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(F))) = u
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = v
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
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
	j = av
	goto g
h:
	d = G
	goto i
j:
	if d != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		h = c
		k = i
		l = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	J = I
	e = H
	f = I
	goto k
l:
	z = J
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 27705892 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if K != 0 {
		z = K
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5076(m, f, 27705892)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		u = c
		v = e
		w = f
		x = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = c + 20
	if e&1 == 0 {
		goto G
	}
	o = N
H:
	B = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	O = aE - aF
	P = o + 8
	if P != B {
		goto I
	}
	q = O
J:
	if uint32(q) <= 1073741823 {
		goto K
	}
	r = q
	goto s
G:
	A = *(*int32)(unsafe.Add(a, uint32(N)))
	if A == 0 {
		ae = A
		af = e
		ag = f
		goto z
	}
	o = A
	goto H
I:
	Q = B
	R = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	S = aG - aH + R
	if P != p {
		Q = p
		R = S
		goto L
	}
	q = S
	goto J
K:
	T = 1
	m.StepsLeft = b
	return q<<(uint(T)%32) | T
t:
	U = 0
	aJ = m.G1
	if aJ == 2 {
		goto M
	}
	s = r
	W = U
N:
	aQ = m.G1
	if aQ == 2 {
		goto O
	}
	X = U
P:
	aX = m.G1
	if aX == 0 {
		goto Q
	}
	t = W
R:
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(X == Y) != 0 {
		goto S
	}
	g = t
T:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 1
	bd = m.G1
	if bd == ad {
		u = r
		v = e
		w = f
		x = ad
		goto a
	}
	D = ac
	goto u
M:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	aP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	s = aO
	W = aP
	goto N
V:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = s
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = t
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	ac = 0
	goto c
O:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	X = aW
	goto P
Q:
	aY = *(*int32)(unsafe.Add(a, _consts[17]))
	t = aY
	goto R
S:
	C = 1
	m.StepsLeft = b - 1
	a0 = Fn4174(m, t, C, C)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == C {
		goto V
	}
	g = a0
	goto T
U:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z&16384 != 0 {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = s
	aa = 1
X:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aa
	ac = g
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(g))) = Z&-16744449 | 32768
	aa = s
	goto X
v:
	m.StepsLeft = b
	return D
w:
	m.StepsLeft = b - 1
	Fn5077(m, h, 25217716)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		u = h
		v = k
		w = l
		x = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bj
	goto B
C:
	m.StepsLeft = b - 1
	Fn5036(m, E, 25186653, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		u = E
		v = af
		w = ag
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2054(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, C, D, E, F, G, f, H, I, J, K, L, b, e, q, r int32
	var s, N, O, P, Q, R, S, T, l, U, V, n, t, W, g, c int32
	var k, X, u, Y, v, Z, aa, ab, ac, ad, ae, w, x, af, o, ag int32
	var ah, y, ai, aj, z, p, h, ak, A, al, am, an, B, ao, ap, aq int32
	var ar, as, at, i, au, av, aw int32
	j = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	b = l0
	e = l1
	q = j
	r = j
	s = j
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	l = j
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	g = q
	c = r
	k = s
i:
	X = m.G1
	if k != 0 {
		goto j
	}
	u = 1
k:
	if u != 0 {
		goto l
	}
m:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto n
	}
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = base.B2i32(uint32(c) <= uint32(ad-ae))
o:
	if w != 0 {
		goto p
	}
	x = 1
q:
	if x != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
a:
	an = m.G1
	if an == 0 {
		goto u
	}
v:
	m.StepsLeft = d
	return
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = H
	e = I
	q = L
	r = J
	s = K
	goto e
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = d
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	goto g
h:
	V = m.G0
	n = V - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = n
	c = t
	k = base.B2i32(uint32(t) <= uint32(W))
	goto i
j:
	u = X
	goto k
l:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(l == v) != 0 {
		goto w
	}
x:
	aa = m.G1
	if aa == 0 {
		goto a
	}
	goto m
w:
	m.StepsLeft = d - 1
	Fn1960(m, b, e)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		B = 0
		goto b
	}
	goto x
n:
	w = k
	goto o
p:
	x = ab
	goto q
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
z:
	goto s
y:
	o = 1
	m.StepsLeft = d - 1
	Fn1962(m, b, 0, c, o)
	a = m.M
	d = m.StepsLeft
	ag = m.G1
	if ag == o {
		B = o
		goto b
	}
	goto z
t:
	y = e + 16
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ai&32 != 0 {
		goto A
	}
	z = y
B:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(p) < uint32(c) {
		goto C
	}
	h = c
D:
	if h != 0 {
		goto E
	}
F:
	if uint32(c) <= uint32(p) {
		goto c
	}
	A = c - h
	if A == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, al+h, int32(0), A)
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + am
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	goto a
A:
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aj
	goto B
C:
	h = p
	goto D
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, ak, z, h)
	goto F
u:
	m.G0 = g + 16
	goto v
}
func Fn2429(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, bK, bL, bM, bN, bO, q, bP, bQ, bR, bS, bT, f, i, aL, aj int32
	var r, bU, bV, bW, bX, bY, bZ, b0, s, b1, C, b2, j, b3, aM, aN int32
	var b4, aO, t, b5, b6, b7, b8, b9, u, ca, cb, cc, cd, ce, b, aP int32
	var aQ, ak, D, cf, cg, ch, ci, cj, ck, cl, al, cm, aR, g, E, cn int32
	var co, k, F, cp, am, cq, aS, aT, aU, G, H, cr, aV, aW, cs, ct int32
	var an, cu, aX, cv, cw, cx, cy, aY, cz, aZ, a0, I, J, ao, ap, cA int32
	var cB, cC, K, a1, a2, aq, cD, a3, cE, cF, cG, ar, cH, cI, a4, a5 int32
	var cJ, a6, a7, a8, a9, ba, cK, cL, cM, cN, cO, cP, v, cQ, cR, cS int32
	var l, cT, as, cU, w, L, N, cV, bb, O, cW, bc, cX, cY, bd, n int32
	var at, au, P, cZ, x, c0, c1, c2, c3, c4, y, c5, c6, c7, c8, c9 int32
	var c, be, bf, av, Q, da, db, dc, dd, de, df, dg, aw, dh, bg, h int32
	var R, di, dj, o, S, dk, ax, dl, bh, bi, bj, T, U, dm, bk, bl int32
	var dn, do, ay, dp, bm, dq, dr, ds, dt, bn, du, bo, bp, V, W, az int32
	var aA, dv, dw, dx, X, bq, br, aB, dy, bs, dz, dA, dB, aC, dC, dD int32
	var bt, bu, dE, bv, bw, bx, by, bz, dF, dG, dH, dI, dJ, dK, z, dL int32
	var dM, dN, p, dO, aD, dP, dQ, dR, Y, Z, dS, aE, dT, aF, dU, aG int32
	var dV, dW, dX, dY, dZ, bA, d0, d1, e, aa, d2, d3, d4, d5, d6, d7 int32
	var d8, bB, d9, ea, ab, bC, eb, ec, bD, ac, ed, bE, ee, aH, aI, aJ int32
	var ef, bF, eg, eh, bG, ei, ej, ek, el, em, en, eo, ep, bH, eq, er int32
	var es, aK, et, bI, bJ, eu, ad, ae, af, ag, ah, ai, ev, ew, ex, ey int32
	var ez, eA, A, eB, eC, eD int32
	B = 0
	bK = m.G1
	if bK == 2 {
		goto k
	}
	f = l0
	i = l1
	aL = B
	aj = B
	r = B
l:
	bU = m.G1
	if bU == 2 {
		goto m
	}
	s = B
n:
	b1 = m.G1
	if b1 != 0 {
		goto o
	}
	C = base.B2i32(f == 0)
p:
	b2 = m.G1
	if C|b2 == 0 {
		goto q
	}
	b4 = m.G1
	aO = 0
	if base.B2i32(b4 == aO)|base.B2i32(s == aO) != 0 {
		goto r
	}
	as = f
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	w = as
	L = C
	N = aj
e:
	cV = m.G1
	if cV == 0 {
		goto u
	}
	O = i
v:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
x:
	cY = m.G1
	if cY != 0 {
		goto y
	}
	bd = 27711240
z:
	n = w
	at = L
	au = N
	P = bd
A:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(s == 2) != 0 {
		goto B
	}
	aD = r
C:
	dP = m.G1
	if dP == 0 {
		goto D
	}
	Y = P
	Z = au
E:
	dS = m.G1
	if dS|Z == 0 {
		goto F
	}
	aF = at
G:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(s == 3) != 0 {
		goto H
	}
	bI = aF
I:
	bJ = bI
J:
	eu = m.G1
	if eu == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = bP
	i = bT
	aL = bQ
	aj = bR
	r = bS
	goto l
c:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ai
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ah
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	m.StepsLeft = d
	return 0
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	s = b0
	goto n
o:
	C = aL
	goto p
q:
	j = *(*int32)(unsafe.Add(a, uint32(f)+120))
	b3 = base.B2i32(j == 0)
	if j == 0 {
		w = f
		L = j
		N = b3
		goto e
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	aN = base.B2i32(uint32(aM) <= uint32(i))
	if uint32(aM) <= uint32(i) {
		w = f
		L = j
		N = aN
		goto e
	}
	n = f
	at = j
	au = aN
	P = j + i*40
	goto A
r:
	t = 0
	b5 = m.G1
	if b5 == 2 {
		goto L
	}
	b = 27711240
	aP = t
	aQ = t
	ak = t
	D = t
M:
	cf = m.G1
	if cf == 2 {
		goto N
	}
	al = t
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	g = aP
	E = aQ
Q:
	cn = m.G1
	if cn == 0 {
		goto R
	}
	k = E
	F = ak
S:
	cp = m.G1
	if cp == 0 {
		goto T
	}
	G = F
	H = D
U:
	cr = m.G1
	aV = 0
	if base.B2i32(cr == aV)|base.B2i32(al == aV) != 0 {
		goto V
	}
	an = g
W:
	cu = m.G1
	if cu == 0 {
		goto X
	}
	aZ = an
	a0 = k
Y:
	I = aZ
	J = a0
	ao = G
	ap = H
f:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	K = I
	a1 = J
	a2 = ao
	aq = ap
aa:
	cD = m.G1
	if cD == 0 {
		goto ab
	}
ac:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(al == 1) != 0 {
		goto ad
	}
	a4 = aq
ae:
	a5 = a4
af:
	cJ = m.G1
	if cJ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cT = m.G1
	if cT == 1 {
		ad = f
		ae = i
		af = C
		ag = aj
		ah = r
		ai = 0
		goto c
	}
	as = l
	goto s
L:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	cb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b = ca
	aP = ce
	aQ = cb
	ak = cc
	D = cd
	goto M
g:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ba
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = a9
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	l = 0
	goto a
N:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	al = cl
	goto O
P:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	g = aR
	E = base.B2i32(aR&18 == 0)
	goto Q
R:
	if E != 0 {
		K = g
		a1 = E
		a2 = ak
		aq = D
		goto aa
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = co
	F = base.B2i32(g&1024 == 0)
	goto S
T:
	if F != 0 {
		I = g
		J = k
		ao = F
		ap = D
		goto f
	}
	am = 0
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = cq + k
	if aS <= am {
		goto ah
	}
	aU = aS
ai:
	G = aU
	H = am
	goto U
ah:
	aT = 1
	if g&16 == 0 {
		I = g
		J = k
		ao = aT
		ap = am
		goto f
	}
	aU = aT
	goto ai
V:
	aW = 1
	m.StepsLeft = d - 1
	cs = Fn2312(m, b, G, aW)
	a = m.M
	d = m.StepsLeft
	ct = m.G1
	if ct == aW {
		a6 = g
		a7 = k
		a8 = G
		a9 = H
		ba = 0
		goto g
	}
	an = cs
	goto W
X:
	if an != 0 {
		a5 = H
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX != 0 {
		goto aj
	}
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = cx + cy
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aZ = cz & -1537
	a0 = aY
	goto Y
aj:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, cv+cw, int32(0), aX)
	goto ak
Z:
	cB = I | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cB)
	if J != 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(b)+8))
		l = cC
		goto a
	}
	l = 0
	goto a
ab:
	a3 = 514
	if K&a3 != a3 {
		goto al
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if cE == 1 {
		cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
		l = cF
		goto a
	}
al:
	if K&1 == 0 {
		goto ac
	}
	l = 0
	goto a
ad:
	ar = 1
	m.StepsLeft = d - 1
	cH = Fn2260(m, b, ar)
	a = m.M
	d = m.StepsLeft
	cI = m.G1
	if cI == ar {
		a6 = K
		a7 = a1
		a8 = a2
		a9 = aq
		ba = ar
		goto g
	}
	a4 = cH
	goto ae
ag:
	l = a5
	goto a
t:
	m.StepsLeft = d
	return as
u:
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = 25
	O = bb
	goto v
w:
	m.StepsLeft = d - 1
	Fn2319(m, O, 25)
	a = m.M
	d = m.StepsLeft
	bc = 1
	cX = m.G1
	if cX == bc {
		ad = w
		ae = O
		af = L
		ag = N
		ah = r
		ai = bc
		goto c
	}
	goto x
y:
	bd = O
	goto z
B:
	x = 0
	c0 = m.G1
	if c0 == 2 {
		goto am
	}
	c = P
	be = x
	bf = x
	av = x
	Q = x
an:
	da = m.G1
	if da == 2 {
		goto ao
	}
	aw = x
ap:
	dh = m.G1
	if dh == 0 {
		goto aq
	}
	h = be
	R = bf
ar:
	di = m.G1
	if di == 0 {
		goto as
	}
	o = R
	S = av
at:
	dk = m.G1
	if dk == 0 {
		goto au
	}
	T = S
	U = Q
av:
	dm = m.G1
	bk = 0
	if base.B2i32(dm == bk)|base.B2i32(aw == bk) != 0 {
		goto aw
	}
	ay = h
ax:
	dp = m.G1
	if dp == 0 {
		goto ay
	}
	bo = ay
	bp = o
az:
	V = bo
	W = bp
	az = T
	aA = U
h:
	dv = m.G1
	if dv == 0 {
		goto aA
	}
	X = V
	bq = W
	br = az
	aB = aA
aB:
	dy = m.G1
	if dy == 0 {
		goto aC
	}
aD:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(aw == 1) != 0 {
		goto aE
	}
	bt = aB
aF:
	bu = bt
aG:
	dE = m.G1
	if dE == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dO = m.G1
	if dO == 1 {
		ad = n
		ae = P
		af = at
		ag = au
		ah = r
		ai = 2
		goto c
	}
	aD = p
	goto C
am:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 20
	c4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = c5
	be = c9
	bf = c6
	av = c7
	Q = c8
	goto an
i:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bz
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = by
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	p = 0
	goto b
ao:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aw = dg
	goto ap
aq:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	h = bg
	R = base.B2i32(bg&18 == 0)
	goto ar
as:
	if R != 0 {
		X = h
		bq = R
		br = av
		aB = Q
		goto aB
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = dj
	S = base.B2i32(h&1024 == 0)
	goto at
au:
	if S != 0 {
		V = h
		W = o
		az = S
		aA = Q
		goto h
	}
	ax = 0
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = dl + o
	if bh <= ax {
		goto aI
	}
	bj = bh
aJ:
	T = bj
	U = ax
	goto av
aI:
	bi = 1
	if h&16 == 0 {
		V = h
		W = o
		az = bi
		aA = ax
		goto h
	}
	bj = bi
	goto aJ
aw:
	bl = 1
	m.StepsLeft = d - 1
	dn = Fn2312(m, c, T, bl)
	a = m.M
	d = m.StepsLeft
	do = m.G1
	if do == bl {
		bv = h
		bw = o
		bx = T
		by = U
		bz = 0
		goto i
	}
	ay = dn
	goto ax
ay:
	if ay != 0 {
		bu = U
		goto aG
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm != 0 {
		goto aK
	}
aL:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = ds + dt
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bo = du & -1537
	bp = bn
	goto az
aK:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, dq+dr, int32(0), bm)
	goto aL
aA:
	dw = V | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(dw)
	if W != 0 {
		dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
		p = dx
		goto b
	}
	p = 0
	goto b
aC:
	bs = 514
	if X&bs != bs {
		goto aM
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if dz == 1 {
		dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
		p = dA
		goto b
	}
aM:
	if X&1 == 0 {
		goto aD
	}
	p = 0
	goto b
aE:
	aC = 1
	m.StepsLeft = d - 1
	dC = Fn2260(m, c, aC)
	a = m.M
	d = m.StepsLeft
	dD = m.G1
	if dD == aC {
		bv = X
		bw = bq
		bx = br
		by = aB
		bz = aC
		goto i
	}
	bt = dC
	goto aF
aH:
	p = bu
	goto b
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+36))
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = dR
	Z = dQ
	goto E
F:
	aE = 0
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+83)))
	if dT == aE {
		bJ = aE
		goto J
	}
	aF = aE
	goto G
H:
	aG = 0
	dV = m.G1
	if dV == 2 {
		goto aN
	}
	e = Y
	aa = Z
aO:
	d2 = m.G1
	if d2 == 2 {
		goto aP
	}
	bB = aG
aQ:
	d9 = m.G1
	if d9 == 0 {
		goto aR
	}
	ab = aG
	bC = aG
aS:
	eb = m.G1
	if eb == 0 {
		goto aT
	}
	aJ = aa
aU:
	ef = m.G1
	bF = 0
	if base.B2i32(ef == bF)|base.B2i32(bB == bF) != 0 {
		goto aV
	}
aW:
	eh = m.G1
	if eh == 0 {
		goto aX
	}
	bG = aJ
aY:
	ei = m.G1
	if ei == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	et = m.G1
	if et == 1 {
		ad = n
		ae = Y
		af = aF
		ag = Z
		ah = aD
		ai = 3
		goto c
	}
	bI = aK
	goto I
aN:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 8
	dZ = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	e = d0
	aa = d1
	goto aO
a0:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = e
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aJ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	aK = 0
	goto d
aP:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bB = d8
	goto aQ
aR:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	ab = ea
	bC = base.B2i32(aa == 3082)
	goto aS
aT:
	if bC|ab&255 == 0 {
		bG = aa
		goto aY
	}
	ec = base.B2i32(ab&255 == 0)
	if ab&255 == 0 {
		aI = ec
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if bD != 0 {
		aI = bD
		goto j
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = ac
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(ac)
	ed = *(*int32)(unsafe.Add(a, uint32(e)+328))
	bE = ed - 1
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = bE
	if bE == ac {
		goto a1
	}
	aH = ac
a2:
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(aH)
	aI = aH
j:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 7
	aJ = aI
	goto aU
a1:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	aH = ee
	goto a2
aV:
	m.StepsLeft = d - 1
	Fn2319(m, e, 7)
	a = m.M
	d = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto a0
	}
	goto aW
aX:
	aK = 7
	goto d
aZ:
	ej = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aK = bG & ej
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = bJ
	m.StepsLeft = d
	return aD
}
func Fn2932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aa, ab, ac, ad, ae, g, af, ag, ah, ai, aj, ak, f, d, r int32
	var l, A, B, al, am, an, ao, ap, aq, ar, s, as, at, C, j, c int32
	var au, D, av, E, aw, ax, t, ay, F, G, az, u, aA, aB, H, I int32
	var v, w, aC, J, aD, aE, aF, aG, aH, aI, e, aJ, n, aK, o, aL int32
	var K, p, aM, x, h, L, N, O, P, y, Q, R, S, z, T, U int32
	var aN, k, V, aO, W, X, Y, aP, aQ, aR, aS, aT, aU, i, aV, aW int32
	var aX int32
	var aY, aZ, a0, Z int64
	q = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	f = l0
	d = l1
	r = l2
	l = l3
	A = q
	B = q
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	s = q
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	j = A
	c = B
k:
	au = m.G1
	if j != 0 {
		goto l
	}
	D = 1
m:
	if D != 0 {
		goto n
	}
	G = j
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	u = G
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	v = f
	w = u
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	aE = m.G1
	if aE == 0 {
		goto v
	}
c:
	aH = m.G1
	if aH == 0 {
		goto w
	}
d:
	aO = m.G1
	if aO == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = af
	d = ak
	r = ag
	l = ah
	A = ai
	B = aj
	goto g
e:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Y
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 24
	m.StepsLeft = b
	return
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	s = ar
	goto i
j:
	at = m.G0
	C = at - 32
	m.G0 = C
	aY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	j = base.B2i32(uint64(aZ+base.I64_extend_i32_s(f)) < uint64(aY))
	c = C
	goto k
l:
	D = au
	goto m
n:
	av = m.G1
	E = 0
	if base.B2i32(av == E)|base.B2i32(s == E) != 0 {
		goto z
	}
	t = j
A:
	ay = m.G1
	if t != 0 {
		goto B
	}
	F = 1
C:
	if F == 0 {
		goto d
	}
	G = t
	goto o
z:
	m.StepsLeft = b - 1
	aw = Fn2931(m, d, f)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		W = f
		X = j
		Y = 0
		goto e
	}
	t = aw
	goto A
B:
	F = ay
	goto C
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	u = base.B2i32(f <= 0)
	goto q
r:
	if u != 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	I = aB + base.I32_wrap_i64(a0)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	v = I
	w = c + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn2256(m, w, r, l)
	a = m.M
	b = m.StepsLeft
	J = 1
	aD = m.G1
	if aD == J {
		W = v
		X = w
		Y = J
		goto e
	}
	goto u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+v))) = uint8(aG)
	goto c
w:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int64)(unsafe.Add(a, uint32(d)+16))
	e = aI + base.I32_wrap_i64(Z)
	if e&3 == 0 {
		h = e
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aJ == 0 {
		goto D
	}
	n = e + 1
	if n&3 == 0 {
		h = n
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aK == 0 {
		k = n
		goto b
	}
	o = e + 2
	if o&3 == 0 {
		h = o
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aL == 0 {
		k = o
		goto b
	}
	K = 3
	p = e + K
	if p&K == 0 {
		h = p
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aM == 0 {
		k = p
		goto b
	}
	x = e + 4
	if x&3 != 0 {
		k = x
		goto b
	}
	h = x
a:
	L = h - 5
	N = h - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	y = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = y
		goto E
	}
	S = P
	z = y
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aN != 0 {
		S = U
		z = z + T
		goto F
	}
	k = U
b:
	V = k - e
G:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Z + base.I64_extend_i32_s(V)
	goto d
D:
	V = 0
	goto G
x:
	m.G0 = c + 32
	goto y
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, Q, R, S, T, U, d, V, W, X, Y, Z, aa, ab, g, f int32
	var j, t, u, v, w, ac, ad, ae, af, ag, ah, ai, k, aj, ak, x int32
	var y, z, A, l, B, C, n, o, p, q, D, E, al, F, am, an int32
	var r, ao, s, ap, aq, G, ar, H, b, as, I, J, K, L, at, N int32
	var O, au, av, aw, ax, ay, az, e, aA, aB, aC int32
	var aD, P, i int64
	h = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	g = l0
	f = l1
	j = l3
	t = h
	u = h
	v = h
	P = 0
	w = h
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	k = h
e:
	aj = m.G1
	ak = m.G1
	if ak != 0 {
		goto f
	}
	x = 2
	y = 7
	z = -8
	A = (f<<(uint(x)%32) + y) & z
	l = f << 1
	B = l + x
	C = A + (l+f+B+y)&z + 72
	n = C
	o = B
	p = A
	i = base.I64_extend_i32_u(C) + base.I64_extend_i32_u(l2)
	q = l
	D = base.B2i32(g == 0)
g:
	if D != 0 {
		goto h
	}
	E = 1
i:
	if E != 0 {
		goto j
	}
	s = g
k:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	H = s
m:
	b = H
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 36
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+32))
	g = V
	f = W
	j = X
	t = ab
	u = Y
	v = Z
	P = aD
	w = aa
	goto c
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 36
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
	k = ai
	goto e
f:
	n = t
	o = u
	p = v
	i = P
	q = w
	D = l2
	goto g
h:
	E = aj
	goto i
j:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(k == F) != 0 {
		goto p
	}
	r = g
q:
	ao = m.G1
	if ao == 0 {
		b = r
		goto n
	}
	s = r
	goto k
p:
	m.StepsLeft = c - 1
	am = Fn2267(m, g, i)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		N = g
		O = 0
		goto a
	}
	r = am
	goto q
l:
	m.StepsLeft = c - 1
	aq = Fn2251(m, i)
	a = m.M
	c = m.StepsLeft
	G = 1
	ar = m.G1
	if ar == G {
		N = s
		O = G
		goto a
	}
	H = aq
	goto m
o:
	if b != 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return b
r:
	I = base.I32_wrap_i64(i)
	if I != 0 {
		goto t
	}
u:
	J = b + 72
	K = p + J
	L = o + K
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(f)
	at = f - 1
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(j))) = b + n
	goto s
t:
	base.MemoryFill(m, b, int32(0), I)
	goto u
}
func Fn3223(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af, c, e, J int32
	var j, K, k, ag, ah, ai, aj, ak, al, am, l, an, u, L, h, i int32
	var ao, N, ap, aq, ar, O, as, at, n, o, v, au, av, P, aw, Q int32
	var ax, p, w, x, ay, az, R, S, q, r, s, T, y, aA, aB, aC int32
	var z, aD, aE, aF, A, t, aG, aH, aI, U, aJ, B, aK, C, D, E int32
	var F, G, H, I, aL, aM, aN, aO, aP, aQ, f, aR, aS, aT int32
	_ = aH
	g = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	c = l0
	e = l1
	J = g
	j = g
	K = g
	k = g
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	l = g
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	h = J
	i = K
h:
	ao = m.G1
	N = 0
	if base.B2i32(ao == N)|base.B2i32(l == N) != 0 {
		goto i
	}
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	n = c
	o = e
	v = h
l:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	Q = n
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	p = Q
	w = o
	x = v
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	R = w
	S = x
	q = i
r:
	r = R
	s = S
	T = j
	y = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	if aA == 0 {
		goto t
	}
	z = T
u:
	aD = m.G1
	if aD == 0 {
		goto v
	}
	A = z
	t = y
w:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	U = t
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
a:
	m.StepsLeft = b
	return
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aa
	e = af
	J = ab
	j = ac
	K = ad
	k = ae
	goto d
b:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = I
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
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
	l = am
	goto f
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if u != 0 {
		goto B
	}
	L = 1
C:
	h = u
	i = L
	goto h
B:
	L = u
	goto C
i:
	m.StepsLeft = b - 1
	Fn3221(m, c, i)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		C = c
		D = e
		E = h
		F = j
		G = i
		H = k
		I = 0
		goto b
	}
	goto j
k:
	if h != 0 {
		p = c
		w = e
		x = h
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+83)))
	if O != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+116))
	n = at
	o = as
	v = O
	goto l
m:
	m.StepsLeft = b - 1
	av = Fn2401(m, n, o, -1, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	aw = m.G1
	if aw == P {
		C = n
		D = o
		E = v
		F = j
		G = i
		H = k
		I = P
		goto b
	}
	Q = av
	goto n
o:
	m.StepsLeft = b
	return
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	R = 0
	S = az<<2 + 27712832
	q = x * 40
	goto r
t:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+83)))
	z = aC
	goto u
v:
	if z != 0 {
		U = y
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+116))
	A = aF + r
	t = aE
	goto w
x:
	m.StepsLeft = b - 1
	aH = Fn2401(m, A, t, -1, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		C = p
		D = r
		E = s
		F = A
		G = q
		H = t
		I = 2
		goto b
	}
	goto y
A:
	B = r + 40
	aK = base.B2i32(q != B)
	if q != B {
		r = B
		s = s + 4
		T = aK
		y = U
		goto s
	}
	goto a
	goto a
}
func Fn3344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, F, G, H, I, J, i, K, L, N, O, f, h, n, o, P int32
	var Q, R, S, T, U, V, p, W, X, q, r, s, d, c, t, u int32
	var v, Y, w, x, y, z, Z, aa, ab, ac, j, A, ad, B, ae, af int32
	var C, ag, l, ah, D, ai, aj, ak, al, E, g, am, an, ao, ap, aq int32
	var ar, as, k, at, au, av int32
	_ = ai
	e = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	f = l0
	h = l1
	n = e
	o = e
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	p = e
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	d = n
	c = o
	t = e
	u = e
	v = e
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	l = h
j:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(p == D) != 0 {
		goto k
	}
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	E = d
n:
	g = E
a:
	am = m.G1
	if am == 0 {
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
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = K
	h = L
	n = O
	o = N
	goto d
p:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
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
	p = V
	goto f
g:
	X = m.G0
	q = X - 32
	m.G0 = q
	r = l2*48 + h
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+20))))
	d = 0
	c = q
	t = r
	u = s & 64
	v = s
	goto h
i:
	if u != 0 {
		g = d
		goto a
	}
	w = 8
	x = t + w
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = y & 1
	if v&w != 0 {
		goto q
	}
	if z != 0 {
		g = d
		goto a
	}
r:
	if y&3 == 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if ab&64 == 0 {
		goto b
	}
	if l2 <= 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+36))
	j = h + 20
	A = l2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ac != ad {
		goto t
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae&64 != 0 {
		g = d
		goto a
	}
b:
	af = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	if l3 != 0 {
		goto u
	}
	C = 1432
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1433
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	ag = 3
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ag)
	l = c + 4
	goto j
q:
	if z == 0 {
		g = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if Z == aa {
		goto r
	}
	g = d
	goto a
t:
	B = A - 1
	if B != 0 {
		j = j + 48
		A = B
		goto s
	}
	goto b
u:
	C = 1510
	goto v
k:
	m.StepsLeft = b - 1
	ai = Fn2466(m, l, f)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto p
	}
	goto l
m:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	E = al
	goto n
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
}
func Fn3372(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, S, T, U, V, W, k, X, Y, Z, aa, ab, ac, s, p, z int32
	var A, t, B, ad, ae, af, ag, ah, ai, aj, u, ak, al, v, C, am int32
	var D, e, q, l, w, an, E, d, ao, F, ap, aq, G, ar, b, f int32
	var as, at, H, r, au, av, aw, ax, I, J, K, g, h, i, j, ay int32
	var L, az, aA, N, O, P, Q, R, aB, aC, aD, aE, aF, aG, n, aH int32
	var aI, aJ int32
	var aK, aL, x int64
	var y float64
	_ = ax
	o = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	s = l0
	p = l1
	z = o
	A = o
	t = o
	B = o
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	u = o
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	e = s
	q = z
	l = A
	w = B
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	d = t
k:
	ao = m.G1
	F = 0
	if base.B2i32(ao == F)|base.B2i32(u == F) != 0 {
		goto l
	}
	G = p
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	I = e
	J = G
	K = l
o:
	g = I
	h = J
	i = K
	j = d
a:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
q:
	aA = m.G1
	if aA == 0 {
		goto r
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
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = X
	p = ac
	z = Y
	A = Z
	t = aa
	B = ab
	goto e
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = R
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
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
	u = aj
	goto g
h:
	al = m.G0
	v = al - 16
	m.G0 = v
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C)+80)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = D
	e = D
	q = v
	l = C
	w = am
	goto i
j:
	if p != 0 {
		d = q + 12
		goto k
	}
	E = 0
	g = E
	h = E
	i = l
	j = t
	goto a
l:
	m.StepsLeft = c - 1
	ap = Fn2515(m, l, p, w, 67, d)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		N = e
		O = p
		P = l
		Q = d
		R = 0
		goto b
	}
	G = ap
	goto m
n:
	b = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if b == 0 {
		goto s
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if f&36 != 0 {
		goto t
	}
	if f&8 != 0 {
		goto u
	}
	if f&18 == 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as == 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
	at = m.G0
	H = 16
	r = at - H
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	m.StepsLeft = c - 1
	ax = Fn2460(m, au, r+8, av, aw)
	a = m.M
	c = m.StepsLeft
	aL = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + H
	x = aL
c:
	if x <= 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
v:
	I = 1
	J = b
	K = f
	goto o
s:
	g = e
	h = 0
	i = l
	j = d
	goto a
t:
	aK = *(*int64)(unsafe.Add(a, uint32(b)))
	x = aK
	goto c
u:
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(y, float64(-9.223372036854775e+18)) != 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
	if base.F64_gt(y, float64(9.223372036854775e+18)) != 0 {
		goto v
	}
	x = base.I64_trunc_sat_f64_s(y)
	goto c
p:
	m.StepsLeft = c - 1
	Fn2379(m, h)
	a = m.M
	c = m.StepsLeft
	L = 1
	az = m.G1
	if az == L {
		N = g
		O = h
		P = i
		Q = j
		R = L
		goto b
	}
	goto q
r:
	m.G0 = q + 16
	m.StepsLeft = c
	return g
}
func Fn3409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aW, aX, aY, aZ, a0, c, a1, a2, a3, a4, a5, a6, a7, p, q int32
	var g, aa, F, G, H, a8, a9, ba, bb, bc, bd, be, I, bf, bg, r int32
	var bh, ab, j, ac, bi, bj, s, bk, ad, k, bl, bm, bn, bo, bp, d int32
	var bq, br, bs, bt, bu, bv, bw, t, u, h, ae, J, K, L, bx, by int32
	var bz, bA, bB, bC, bD, N, bE, bF, v, bG, af, l, ag, bH, bI, w int32
	var bJ, ah, bK, bL, O, ai, aj, ak, al, P, am, bM, bN, Q, bO, bP int32
	var an, ao, n, ap, aq, R, bQ, ar, bR, x, y, bS, bT, z, bU, bV int32
	var as, bW, A, bX, bY, at, au, S, bZ, T, av, b0, aw, ax, ay, az int32
	var aA, aB, b1, b2, b3, b4, b5, b6, e, b7, b8, b9, ca, cb, U, aC int32
	var aD, aE, aF, V, aG, cc, cd, W, ce, cf, aH, aI, o, aJ, aK, X int32
	var cg, aL, ch, B, C, ci, cj, D, ck, cl, aM, cm, E, cn, co, aN int32
	var aO, Y, cp, Z, aP, cq, aQ, aR, aS, aT, aU, aV, cr, cs, ct, cu int32
	var cv, cw, f, cx, cy, cz int32
	i = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	p = l0
	q = l1
	g = l2
	aa = i
	F = i
	G = i
	H = i
h:
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	I = i
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	r = aa
l:
	bh = m.G1
	if r != 0 {
		goto m
	}
	ab = 1
n:
	if ab != 0 {
		goto o
	}
	V = p
	aG = r
p:
	cc = m.G1
	if cc == 0 {
		goto q
	}
	W = aG
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	aH = W
	aI = H
t:
	o = aH
	aJ = F
	aK = G
	X = aI
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto v
	}
	B = aJ
	C = aK
w:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	D = B
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(I == 1) != 0 {
		goto z
	}
	E = D
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	aO = E
C:
	Y = aO
c:
	cp = m.G1
	if cp == 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = a1
	q = a7
	g = a2
	aa = a3
	F = a4
	G = a5
	H = a6
	goto h
d:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aV
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aU
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 28
	m.StepsLeft = b
	return
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	I = be
	goto j
k:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(bg != 44)
	goto l
m:
	ab = bh
	goto n
o:
	j = p
	ac = r
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi == 0 {
		goto F
	}
	s = ac
G:
	bk = m.G1
	ad = 0
	if base.B2i32(bk == ad)|base.B2i32(I == ad) != 0 {
		goto H
	}
I:
	cb = m.G1
	if cb == 0 {
		goto J
	}
	aE = j
	aF = s
K:
	V = aE
	aG = aF
	goto p
F:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = bj
	goto G
H:
	k = 0
	bl = m.G1
	if bl == 2 {
		goto L
	}
	t = s
	u = q
	h = g
	ae = k
	J = k
	K = k
	L = k
M:
	bx = m.G1
	if bx == 2 {
		goto N
	}
	N = k
O:
	bE = m.G1
	if bE == 0 {
		goto P
	}
	v = ae
Q:
	bG = m.G1
	if v != 0 {
		goto R
	}
	af = 1
S:
	if af != 0 {
		goto T
	}
	P = t
	am = v
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	Q = am
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	an = Q
	ao = L
Y:
	n = an
	ap = J
	aq = K
	R = ao
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	x = ap
	y = aq
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	z = x
ad:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(N == 1) != 0 {
		goto ae
	}
	A = z
af:
	bX = m.G1
	if bX == 0 {
		goto ag
	}
	au = A
ah:
	S = au
e:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
b:
	ca = m.G1
	if ca == 1 {
		aQ = j
		aR = s
		aS = F
		aT = G
		aU = H
		aV = 0
		goto d
	}
	goto I
L:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 28
	bp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = bq
	u = bw
	h = br
	ae = bs
	J = bt
	K = bu
	L = bv
	goto M
f:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aB
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aA
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 28
	goto b
N:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	N = bD
	goto O
P:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = base.B2i32(bF != 44)
	goto Q
R:
	af = bG
	goto S
T:
	l = t
	ag = v
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto ak
	}
	w = ag
al:
	bJ = m.G1
	ah = 0
	if base.B2i32(bJ == ah)|base.B2i32(N == ah) != 0 {
		goto am
	}
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	ak = l
	al = w
ap:
	P = ak
	am = al
	goto U
ak:
	bI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	w = bI
	goto al
am:
	m.StepsLeft = b - 1
	Fn3409(m, w, u, h)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aw = l
		ax = w
		ay = J
		az = K
		aA = L
		aB = 0
		goto f
	}
	goto an
ao:
	O = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aj = base.B2i32(ai == 44)
	if ai == 44 {
		l = O
		ag = aj
		goto aj
	}
	ak = O
	al = aj
	goto ap
V:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = base.B2i32(bN <= 0)
	goto W
X:
	if Q != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+24))
	an = bP
	ao = 0
	goto Y
aa:
	ar = n + 10
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	x = bR & 4
	y = ar
	goto ab
ac:
	if x != 0 {
		S = x
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	z = bT
	goto ad
ae:
	m.StepsLeft = b - 1
	bV = Fn3283(m, 0, z, P, u)
	a = m.M
	b = m.StepsLeft
	as = 1
	bW = m.G1
	if bW == as {
		aw = P
		ax = n
		ay = z
		az = y
		aA = R
		aB = as
		goto f
	}
	A = bV
	goto af
ag:
	if A != 0 {
		S = A
		goto e
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	at = bY | 4
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(at)
	au = at
	goto ah
ai:
	T = R + 1
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = base.B2i32(T < av)
	if T < av {
		n = n + 48
		ap = S
		aq = b0
		R = T
		goto Z
	}
	goto b
J:
	U = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aD = base.B2i32(aC == 44)
	if aC == 44 {
		j = U
		ac = aD
		goto E
	}
	aE = U
	aF = aD
	goto K
q:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = base.B2i32(cd <= 0)
	goto r
s:
	if W != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aH = cf
	aI = 0
	goto t
v:
	aL = o + 10
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	B = ch & 4
	C = aL
	goto w
x:
	if B != 0 {
		Y = B
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	D = cj
	goto y
z:
	m.StepsLeft = b - 1
	cl = Fn3283(m, 0, D, V, q)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cm = m.G1
	if cm == aM {
		aQ = V
		aR = o
		aS = D
		aT = C
		aU = X
		aV = aM
		goto d
	}
	E = cl
	goto A
B:
	if E != 0 {
		Y = E
		goto c
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aN = co | 4
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aN)
	aO = aN
	goto C
D:
	Z = X + 1
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cq = base.B2i32(Z < aP)
	if Z < aP {
		o = o + 48
		aJ = Y
		aK = cq
		X = Z
		goto u
	}
	goto a
	goto a
}
func Fn3744(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, l, b, F, w int32
	var g, ag, ah, ai, aj, ak, al, am, h, an, G, x, ao, H, ap, aq int32
	var I, ar, as, n, e, at, J, au, K, av, aw, i, ax, ay, az, o int32
	var aA, y, aB, aC, aD, aE, z, aF, aG, aH, aI, aJ, L, aK, aL, c int32
	var p, aM, aN, aO, aP, aQ, aR, aS, N, aT, aU, q, O, aV, aW, P int32
	var r, aX, Q, aY, A, B, C, aZ, R, a0, a1, S, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, T, ba, bb, bc, D, bd, U, E, be, s, t, u int32
	var v, bf, bg, bh, bi, bj, bk, j, bl, bm, bn int32
	var bo, V int64
	k = 0
	W = m.G1
	if W == 2 {
		goto f
	}
	l = l0
	b = l1
	F = k
	w = k
	g = k
g:
	ag = m.G1
	if ag == 2 {
		goto h
	}
	h = k
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	x = F
k:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(h == H) != 0 {
		goto l
	}
	I = x
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	n = I
	e = w
o:
	at = m.G1
	if n != 0 {
		goto p
	}
	J = 1
q:
	if J != 0 {
		goto r
	}
s:
	aw = m.G1
	if aw != 0 {
		goto t
	}
	i = 0
u:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	o = g
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	U = i
A:
	E = U
c:
	be = m.G1
	if be == 0 {
		goto B
	}
d:
	m.StepsLeft = d
	return
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = ab
	b = af
	F = ac
	w = ad
	g = ae
	goto g
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = v
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	m.StepsLeft = d
	return
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	h = am
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G != 0 {
		goto d
	}
	x = G
	goto k
l:
	m.StepsLeft = d - 1
	ap = Fn2299(m, b)
	a = m.M
	d = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		s = x
		t = w
		u = g
		v = 0
		goto a
	}
	I = ap
	goto m
n:
	if b != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(b)))
		bo = *(*int64)(unsafe.Add(a, uint32(b)+136))
		n = base.B2i32(bo <= 0)
		e = as
		goto o
	}
	E = 0
	goto c
p:
	J = at
	goto q
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
D:
	goto s
C:
	m.StepsLeft = d - 1
	Fn2308(m, e, b)
	a = m.M
	d = m.StepsLeft
	K = 1
	av = m.G1
	if av == K {
		s = n
		t = e
		u = g
		v = K
		goto a
	}
	goto D
t:
	i = n
	goto u
v:
	m.StepsLeft = d - 1
	ay = Fn2309(m, b)
	a = m.M
	d = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = i
		t = e
		u = g
		v = 2
		goto a
	}
	o = ay
	goto w
x:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(aB)
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	aC = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if o == y {
		goto E
	}
F:
	goto y
E:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if aD == 0 {
		E = i
		goto c
	}
	goto F
z:
	z = 0
	aF = m.G1
	if aF == 2 {
		goto G
	}
	c = e
	p = o
H:
	aM = m.G1
	if aM == 2 {
		goto I
	}
	N = z
J:
	aT = m.G1
	if aT == 0 {
		goto K
	}
	q = z
	O = z
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
	C = p
N:
	aZ = m.G1
	R = 0
	if base.B2i32(aZ == R)|base.B2i32(N == R) != 0 {
		goto O
	}
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	S = C
R:
	a2 = m.G1
	if a2 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bd = m.G1
	if bd == 1 {
		s = i
		t = e
		u = o
		v = 3
		goto a
	}
	U = D
	goto A
G:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 8
	aJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	aL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c = aK
	p = aL
	goto H
T:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = C
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	D = 0
	goto b
I:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	N = aS
	goto J
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	q = aU
	O = base.B2i32(p == 3082)
	goto L
M:
	if O|q&255 == 0 {
		S = p
		goto R
	}
	aW = base.B2i32(q&255 == 0)
	if q&255 == 0 {
		B = aW
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if P != 0 {
		B = P
		goto e
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = r
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(r)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+328))
	Q = aX - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = Q
	if Q == r {
		goto U
	}
	A = r
V:
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(A)
	B = A
e:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 7
	C = B
	goto N
U:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	A = aY
	goto V
O:
	m.StepsLeft = d - 1
	Fn2319(m, c, 7)
	a = m.M
	d = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto T
	}
	goto P
Q:
	D = 7
	goto b
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	D = S & a3
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	goto d
}
func Fn4293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var D, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab, ac int32
	var n, o, p, q, r, s, t, u, E, ad, ae, af, ag, ah, ai, aj int32
	var v, ak, al, b, g, h, i, j, k, l, d, am, F, an, ao, w int32
	var ap, aq, ar, as, at, au, av, x, y, z, A, B, C, aw, G, ax int32
	var ay, H, I, J, K, L, N, O, az, aA, aB, aC, aD, aE, e, aF int32
	var aG, aH int32
	D = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	n = l0
	o = l1
	p = l2
	q = l3
	r = l4
	s = l5
	t = l6
	u = l7
	E = D
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	v = D
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	g = n
	h = o
	i = p
	j = q
	k = r
	l = s
	d = E
h:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(v == F) != 0 {
		goto i
	}
	w = g
j:
	ap = m.G1
	if ap == 0 {
		goto k
	}
	x = w
	y = h
	z = i
	A = j
	B = k
	C = l
l:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(v == 1) != 0 {
		goto m
	}
a:
	ay = m.G1
	if ay == 0 {
		goto n
	}
o:
	m.StepsLeft = f
	return
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 36
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = U
	o = ac
	p = V
	q = W
	r = X
	s = Y
	t = Z
	u = aa
	E = ab
	goto d
b:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = O
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 36
	m.StepsLeft = f
	return
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = aj
	goto f
g:
	al = m.G0
	b = al - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	g = b + 28
	h = b + 24
	i = b + 20
	j = b + 16
	k = b + 12
	l = b + 8
	d = b
	goto h
i:
	m.StepsLeft = f - 1
	an = Fn4179(m, g, h, i, j, k, l)
	a = m.M
	f = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		H = g
		I = h
		J = i
		K = j
		L = k
		N = l
		O = 0
		goto b
	}
	w = an
	goto j
k:
	if w != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	x = av
	y = aq
	z = ar
	A = as
	B = at
	C = au
	goto l
m:
	m.StepsLeft = f - 1
	Fn4180(m, x, y, z, A, B, C, t, u)
	a = m.M
	f = m.StepsLeft
	G = 1
	ax = m.G1
	if ax == G {
		H = x
		I = y
		J = z
		K = A
		L = B
		N = C
		O = G
		goto b
	}
	goto a
n:
	m.G0 = d + 32
	goto o
}
func Fn4349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac, v, e int32
	var n, w, H, I, x, ad, ae, af, ag, ah, ai, aj, h, ak, J, al int32
	var y, o, am, K, L, an, ao, c, ap, z, i, j, aq, ar, N, as int32
	var at, A, k, p, au, av, aw, ax, ay, B, az, aA, aB, aC, aD, aE int32
	var C, aF, aG, aH, D, l, E, aI, aJ, aK, aL, aM, aN, aO, O, aP int32
	var P, F, aQ, Q, aR, aS, aT, aU, aV, aW, aX, aY, G, aZ, a0, a1 int32
	var a2, a3, q, r, s, t, u, a4, a5, a6, a7, a8, a9, f, ba, bb int32
	var bc int32
	var bd int64
	g = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	v = l0
	e = l1
	n = l2
	w = g
	H = g
	I = g
	x = g
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	h = g
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	y = H
	o = I
j:
	am = m.G1
	K = 0
	if base.B2i32(am == K)|base.B2i32(h == K) != 0 {
		goto k
	}
	c = y
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	i = w
	j = x
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
p:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
b:
	at = m.G1
	if at == 0 {
		goto r
	}
	k = e
	p = i
s:
	au = m.G1
	if au == 0 {
		goto t
	}
u:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
c:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	B = k
x:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = W
	e = ac
	n = X
	w = Y
	H = Z
	I = aa
	x = ab
	goto f
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = u
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 28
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
	h = aj
	goto h
i:
	J = n + 4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	y = J
	o = al
	goto j
k:
	L = 1
	m.StepsLeft = b - 1
	an = Fn5614(m, L, 16)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == L {
		q = e
		r = w
		s = y
		t = x
		u = 0
		goto a
	}
	c = an
	goto l
m:
	bd = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bd
	z = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = z
	j = base.B2i32(z == 0)
	goto n
o:
	if j != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn5606(m, o, i)
	a = m.M
	b = m.StepsLeft
	N = 1
	as = m.G1
	if as == N {
		q = e
		r = i
		s = c
		t = j
		u = N
		goto a
	}
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	k = A
	p = base.B2i32(A == 0)
	goto s
t:
	if p != 0 {
		goto c
	}
	if k&3 != 0 {
		goto c
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5606(m, o, k)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		q = k
		r = p
		s = c
		t = j
		u = 2
		goto a
	}
	goto c
w:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	B = ay
	goto x
y:
	aA = m.G1
	if aA == 2 {
		goto B
	}
	D = B
	l = v
	E = c
C:
	aI = m.G1
	if aI == 2 {
		goto D
	}
	O = 0
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	F = l
G:
	aQ = m.G1
	Q = 0
	if base.B2i32(aQ == Q)|base.B2i32(O == Q) != 0 {
		goto H
	}
I:
	aS = m.G1
	if aS == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = m.G1
	if a2 == 1 {
		q = B
		r = p
		s = c
		t = j
		u = 3
		goto a
	}
	goto z
B:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = aF
	l = aG
	E = aH
	goto C
J:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = D
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	goto d
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = aO
	goto E
F:
	if 174 < uint32(l) {
		goto K
	}
	P = l
L:
	F = P
	goto G
K:
	P = int32(uint32(l) >> 4)
	goto L
H:
	m.StepsLeft = b - 1
	Fn9990(m, D, F, E)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto J
	}
	goto I
A:
	m.StepsLeft = b
	return 0
}
func Fn4355(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, c, B, p int32
	var C, q, r, ao, ap, aq, ar, as, at, au, s, av, aw, D, ax, t int32
	var i, ay, E, u, az, F, v, aA, aB, aC, aD, aE, G, aF, aG, H int32
	var I, aH, aI, aJ, aK, aL, aM, aN, J, aO, aP, K, aQ, k, l, aR int32
	var aS, L, n, aT, N, aU, aV, O, w, aW, aX, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, Q, a6, f, a7, a8, a9, ba, R, g, x, bb, S int32
	var bc, o, y, z, bd, be, T, bf, U, bg, bh, V, j, W, bi, X int32
	var A, bj, Y, Z, aa, ab, ac, bk, bl, bm, bn, bo, bp, h, bq, br int32
	var bs int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	c = l0
	B = d
	p = d
	C = d
	q = d
	r = d
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	s = d
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	t = B
	i = C
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	u = t
n:
	az = m.G1
	F = 0
	if base.B2i32(az == F)|base.B2i32(s == F) != 0 {
		goto o
	}
	f = u
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	g = p
	x = q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	o = f
	y = x
	z = r
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	U = o
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	V = g
x:
	j = V
a:
	if j != 0 {
		goto y
	}
	W = c + 16
z:
	bi = m.G1
	if bi != 0 {
		goto A
	}
	X = W
B:
	A = X
b:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	c = ai
	B = an
	p = aj
	C = ak
	q = al
	r = am
	goto h
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ac
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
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
	s = au
	goto j
k:
	aw = m.G0
	D = aw - 16
	m.G0 = D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t = base.B2i32(ax&1 == 0)
	i = D
	goto l
m:
	if t == 0 {
		goto D
	}
E:
	A = c + 16
	goto b
F:
	u = E
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if E != 0 {
		goto F
	}
	goto E
o:
	v = 0
	aA = m.G1
	if aA == 2 {
		goto G
	}
	H = v
	I = v
H:
	aH = m.G1
	if aH == 2 {
		goto I
	}
	J = v
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	k = H
	l = I
L:
	aR = m.G1
	if aR == 0 {
		goto M
	}
	n = k
N:
	aT = m.G1
	N = 0
	if base.B2i32(aT == N)|base.B2i32(J == N) != 0 {
		goto O
	}
	O = n
P:
	w = O
d:
	aW = m.G1
	if aW == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G1
	if a6 == 1 {
		Y = u
		Z = p
		aa = q
		ab = r
		ac = 0
		goto c
	}
	f = Q
	goto p
G:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	aG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aF
	I = aG
	goto H
R:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	Q = 0
	goto e
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	J = aN
	goto J
K:
	aP = m.G0
	K = aP - 16
	m.G0 = K
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[19]))
	if aS == 0 {
		w = k
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 28490368
	goto d
O:
	m.StepsLeft = b - 1
	aU = Fn11147(m, n)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto R
	}
	O = aU
	goto P
Q:
	m.G0 = l + 16
	Q = w
	goto e
q:
	if f == 0 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if a8 != 0 {
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if a9 == 0 {
		A = c + 16
		goto b
	}
f:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	R = 0
	g = R
	x = base.B2i32(ba&1 == R)
	goto r
s:
	if x != 0 {
		j = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if S == 0 {
		j = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	o = bc
	y = S
	z = i + 12
	goto t
u:
	m.StepsLeft = b - 1
	be = Fn9383(m, y, o, z)
	a = m.M
	b = m.StepsLeft
	T = 1
	bf = m.G1
	if bf == T {
		Y = o
		Z = g
		aa = y
		ab = z
		ac = T
		goto c
	}
	U = be
	goto v
w:
	if U == 0 {
		j = g
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = bh
	goto x
y:
	W = j
	goto z
A:
	X = c
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return A
}
func Fn4485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, a6, a7, a8, a9, ba, w, bb, bc, bd, be, c, h, aE, aF, bf int32
	var bg, bh, bi, bj, bk, bl, q, bm, bn, af, r, x, bo, aG, aH, ag int32
	var bp, aI, ah, bq, br, bs, bt, bu, y, bv, bw, bx, by, d, i, aJ int32
	var aK, bz, bA, bB, bC, bD, bE, bF, s, bG, bH, ai, z, A, bI, aL int32
	var aM, aN, aj, bJ, aO, bK, bL, ak, bM, f, B, bN, t, bO, bP, C int32
	var bQ, al, bR, bS, am, bT, k, bU, bV, bW, an, bX, bY, bZ, aP, ao int32
	var b0, D, E, F, G, b1, b2, b3, b4, b5, b6, H, b7, b8, b9, aQ int32
	var ca, ap, cb, l, aR, cc, cd, o, ce, cf, cg, aS, ch, aq, ci, I int32
	var cj, ar, ck, cl, cm, cn, co, J, cp, cq, cr, cs, e, j, aT, aU int32
	var ct, cu, cv, cw, cx, cy, cz, u, cA, cB, as, K, L, cC, aV, aW int32
	var aX, at, cD, aY, cE, cF, au, cG, g, N, cH, v, cI, cJ, O, cK int32
	var av, cL, cM, aw, cN, n, cO, cP, cQ, ax, cR, cS, cT, aZ, ay, cU int32
	var P, Q, R, S, cV, cW, cX, cY, cZ, c0, T, c1, c2, c3, a0, c4 int32
	var az, c5, p, U, c6, aA, c7, c8, c9, da, db, dc, V, dd, de, df int32
	var dg, W, aB, aC, aD, dh, di, dj, dk, dl, dm, dn, do, a1, a2, dp int32
	var dq, a3, dr, ds, dt, du, dv, dw, dx, X, dy, dz, dA, a4, dB, a5 int32
	var Y, dC, Z, aa, ab, ac, dD, dE, dF, dG, dH, dI, ad, dJ, dK, dL int32
	ae = 0
	a6 = m.G1
	if a6 == 2 {
		goto o
	}
	c = l0
	h = l1
	aE = ae
	aF = ae
p:
	bf = m.G1
	if bf == 2 {
		goto q
	}
	q = ae
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	r = aE
	x = aF
t:
	bo = m.G1
	if bo|r == 0 {
		goto u
	}
	ag = r
v:
	bp = m.G1
	aI = 0
	if base.B2i32(bp == aI)|base.B2i32(q == aI) != 0 {
		goto w
	}
	ap = c
x:
	cb = m.G1
	if cb == 0 {
		Y = ap
		goto d
	}
	l = ap
	aR = ag
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	o = aR
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
C:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
	aq = l
E:
	ci = m.G1
	if ci == 0 {
		Y = aq
		goto d
	}
	I = aq
F:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(q == 2) != 0 {
		goto G
	}
	az = I
H:
	c5 = m.G1
	if c5 == 0 {
		Y = az
		goto d
	}
	p = az
	U = o
e:
	c6 = m.G1
	if c6 != 0 {
		goto I
	}
	aA = x + 12
J:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(q == 3) != 0 {
		goto K
	}
	a5 = p
L:
	Y = a5
d:
	dC = m.G1
	if dC == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bb
	h = be
	aE = bc
	aF = bd
	goto p
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = ac
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = x
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	m.StepsLeft = b
	return 0
q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	q = bl
	goto r
s:
	bn = m.G0
	af = bn - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = h
	r = c & 1
	x = af
	goto t
u:
	if c == 0 {
		p = c
		U = r
		goto e
	}
	if c&2 != 0 {
		p = c
		U = r
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(aG&31 != 10)
	if aG&31 != 10 {
		l = c
		aR = aH
		goto y
	}
	ag = aH
	goto v
w:
	ah = 0
	bq = m.G1
	if bq == 2 {
		goto N
	}
	d = c
	i = h
	aJ = ah
	aK = ah
O:
	bz = m.G1
	if bz == 2 {
		goto P
	}
	s = ah
Q:
	bG = m.G1
	if bG == 0 {
		goto R
	}
	z = aJ
	A = aK
S:
	bI = m.G1
	if bI == 0 {
		goto T
	}
	aj = z
U:
	bJ = m.G1
	aO = 0
	if base.B2i32(bJ == aO)|base.B2i32(s == aO) != 0 {
		goto V
	}
	ak = i
W:
	bM = m.G1
	if bM == 0 {
		ao = ak
		goto j
	}
	f = ak
	B = aj
f:
	bN = m.G1
	if bN != 0 {
		goto X
	}
	t = base.B2i32(f == 0)
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
	C = f
aa:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(s == 1) != 0 {
		goto ab
	}
	am = C
ac:
	bT = m.G1
	if bT == 0 {
		ao = am
		goto j
	}
	k = am
g:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(s == 2) != 0 {
		goto ad
	}
	an = d
ae:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(s == 3) != 0 {
		goto af
	}
	aP = k
ag:
	ao = aP
j:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ca = m.G1
	if ca == 1 {
		Z = c
		aa = h
		ab = ag
		ac = 0
		goto a
	}
	ap = aQ
	goto x
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = bv
	i = by
	aJ = bw
	aK = bx
	goto O
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = G
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = A
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	aQ = 0
	goto k
P:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	s = bF
	goto Q
R:
	bH = m.G0
	ai = bH - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = i
	z = base.B2i32(d == 0)
	A = ai
	goto S
T:
	if z != 0 {
		f = i
		B = z
		goto f
	}
	aL = d & 3
	if aL != 0 {
		f = i
		B = aL
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = base.B2i32(aM&31 != 14)
	if aM&31 != 14 {
		f = i
		B = aN
		goto f
	}
	aj = aN
	goto U
V:
	m.StepsLeft = b - 1
	bK = Fn4484(m, d, i)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		D = d
		E = i
		F = aj
		G = 0
		goto b
	}
	ak = bK
	goto W
X:
	t = B
	goto Y
Z:
	if t != 0 {
		k = f
		goto g
	}
	if f&3 != 0 {
		k = f
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if bP&31 != 4 {
		k = f
		goto g
	}
	C = A + 12
	goto aa
ab:
	al = 1
	m.StepsLeft = b - 1
	bR = Fn10953(m, d, 3729, al, C)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == al {
		D = d
		E = C
		F = t
		G = al
		goto b
	}
	am = bR
	goto ac
ad:
	m.StepsLeft = b - 1
	bV = Fn7620(m, d, 15, 25241543, 25220984)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		D = d
		E = k
		F = t
		G = 2
		goto b
	}
	an = bV
	goto ae
af:
	m.StepsLeft = b - 1
	bY = Fn8627(m, an, k)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		D = an
		E = k
		F = t
		G = 3
		goto b
	}
	aP = bY
	goto ag
ah:
	m.G0 = A + 16
	aQ = ao
	goto k
z:
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	o = cd&31 - 4
	goto A
B:
	switch o {
	case 0:
	default:
		p = l
		U = o
		goto e
	case 11:
		I = l
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	cg = Fn7399(m, l, h)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ch = m.G1
	if ch == aS {
		Z = l
		aa = h
		ab = o
		ac = aS
		goto a
	}
	aq = cg
	goto E
G:
	ar = 0
	ck = m.G1
	if ck == 2 {
		goto ai
	}
	e = I
	j = h
	aT = ar
	aU = ar
aj:
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	u = ar
al:
	cA = m.G1
	if cA == 0 {
		goto am
	}
	K = aT
	L = aU
an:
	cC = m.G1
	if cC == 0 {
		goto ao
	}
	at = K
ap:
	cD = m.G1
	aY = 0
	if base.B2i32(cD == aY)|base.B2i32(u == aY) != 0 {
		goto aq
	}
	au = j
ar:
	cG = m.G1
	if cG == 0 {
		ay = au
		goto l
	}
	g = au
	N = at
h:
	cH = m.G1
	if cH != 0 {
		goto as
	}
	v = base.B2i32(g == 0)
at:
	cI = m.G1
	if cI == 0 {
		goto au
	}
	O = g
av:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(u == 1) != 0 {
		goto aw
	}
	aw = O
ax:
	cN = m.G1
	if cN == 0 {
		ay = aw
		goto l
	}
	n = aw
i:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(u == 2) != 0 {
		goto ay
	}
	ax = e
az:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(u == 3) != 0 {
		goto aA
	}
	aZ = n
aB:
	ay = aZ
l:
	cU = m.G1
	if cU == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c4 = m.G1
	if c4 == 1 {
		Z = I
		aa = h
		ab = o
		ac = 2
		goto a
	}
	az = a0
	goto H
ai:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	cq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e = cp
	j = cs
	aT = cq
	aU = cr
	goto aj
c:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = S
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = P
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = L
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a0 = 0
	goto m
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	u = cz
	goto al
am:
	cB = m.G0
	as = cB - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = j
	K = base.B2i32(e == 0)
	L = as
	goto an
ao:
	if K != 0 {
		g = j
		N = K
		goto h
	}
	aV = e & 3
	if aV != 0 {
		g = j
		N = aV
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = base.B2i32(aW&31 != 14)
	if aW&31 != 14 {
		g = j
		N = aX
		goto h
	}
	at = aX
	goto ap
aq:
	m.StepsLeft = b - 1
	cE = Fn4484(m, e, j)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		P = e
		Q = j
		R = at
		S = 0
		goto c
	}
	au = cE
	goto ar
as:
	v = N
	goto at
au:
	if v != 0 {
		n = g
		goto i
	}
	if g&3 != 0 {
		n = g
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if cJ&31 != 4 {
		n = g
		goto i
	}
	O = L + 12
	goto av
aw:
	av = 1
	m.StepsLeft = b - 1
	cL = Fn10953(m, e, 3729, av, O)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == av {
		P = e
		Q = O
		R = v
		S = av
		goto c
	}
	aw = cL
	goto ax
ay:
	m.StepsLeft = b - 1
	cP = Fn7620(m, e, 15, 25241543, 25220984)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		P = e
		Q = n
		R = v
		S = 2
		goto c
	}
	ax = cP
	goto az
aA:
	m.StepsLeft = b - 1
	cS = Fn8627(m, ax, n)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		P = ax
		Q = n
		R = v
		S = 3
		goto c
	}
	aZ = cS
	goto aB
aC:
	m.G0 = L + 16
	a0 = ay
	goto m
I:
	aA = h
	goto J
K:
	c8 = m.G1
	if c8 == 2 {
		goto aD
	}
	W = p
	aB = 3745
	aC = 1
	aD = aA
aE:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aF
	}
	a1 = 0
aG:
	if base.B2i32(dh == 0)|base.B2i32(a1 == 0) != 0 {
		goto aH
	}
	a3 = W
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dB = m.G1
	if dB == 1 {
		Z = p
		aa = aA
		ab = U
		ac = 3
		goto a
	}
	a5 = a4
	goto L
aD:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	de = *(*int32)(unsafe.Add(a, uint32(V)+4))
	df = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = dd
	aB = de
	aC = df
	aD = dg
	goto aE
aK:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	a4 = 0
	goto n
aF:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	a1 = do
	goto aG
aH:
	a2 = 1
	m.StepsLeft = b - 1
	dp = Fn10867(m, W, aB, aC, aD, a2)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == a2 {
		goto aK
	}
	a3 = dp
	goto aI
aJ:
	a4 = a3
	goto n
M:
	m.G0 = x + 16
	m.StepsLeft = b
	return Y
}
func Fn4542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aw, ax, ay, az, aA, p, aB, aC, aD, aE, c, e, ad, ae, aF int32
	var aG, aH, aI, aJ, aK, aL, k, aM, aN, L, l, q, aO, af, ag, N int32
	var aP, ah, O, aQ, aR, aS, aT, aU, n, aV, aW, aX, aY, f, r, ai int32
	var aj, aZ, a0, a1, a2, a3, a4, a5, s, a6, a7, ak, P, t, a8, u int32
	var a9, v, ba, al, bb, bc, am, bd, w, x, be, bf, an, bg, d, bh int32
	var bi, bj, bk, g, bl, Q, R, S, T, bm, bn, bo, bp, bq, br, o int32
	var bs, bt, bu, ao, bv, U, bw, h, ap, bx, by, i, bz, bA, bB, aq int32
	var bC, V, bD, y, bE, bF, bG, W, bH, j, z, bI, X, bJ, bK, bL int32
	var bM, bN, bO, A, bP, bQ, bR, bS, B, Y, Z, aa, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, ar, as, b1, b2, at, b3, b4, b5, b6, b7, b8, b9 int32
	var C, ca, cb, cc, au, cd, av, D, ce, E, F, G, H, cf, cg, ch int32
	var ci, cj, ck, I, cl, cm, cn int32
	var co, ab, cp, J, ac float64
	K = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	c = l0
	e = l1
	ad = K
	ae = K
i:
	aF = m.G1
	if aF == 2 {
		goto j
	}
	k = K
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	l = ad
	q = ae
m:
	aO = m.G1
	if aO|l == 0 {
		goto n
	}
	N = l
o:
	aP = m.G1
	ah = 0
	if base.B2i32(aP == ah)|base.B2i32(k == ah) != 0 {
		goto p
	}
	U = c
q:
	bw = m.G1
	if bw == 0 {
		D = U
		goto c
	}
	h = U
	ap = N
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	i = ap
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	V = h
x:
	bD = m.G1
	if bD == 0 {
		D = V
		goto c
	}
	y = V
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	W = y
A:
	bH = m.G1
	if bH == 0 {
		D = W
		goto c
	}
	j = W
	z = i
d:
	bI = m.G1
	if bI != 0 {
		goto B
	}
	X = q + 12
C:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	av = j
E:
	D = av
c:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aB
	e = aE
	ad = aC
	ae = aD
	goto i
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = H
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = q
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	m.StepsLeft = b
	return 0
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto k
l:
	aN = m.G0
	L = aN - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = e
	l = c & 1
	q = L
	goto m
n:
	if c == 0 {
		j = c
		z = l
		goto d
	}
	if c&2 != 0 {
		j = c
		z = l
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = base.B2i32(af&31 != 10)
	if af&31 != 10 {
		h = c
		ap = ag
		goto r
	}
	N = ag
	goto o
p:
	O = 0
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	f = c
	r = e
	ai = O
	aj = O
	ab = float64(0)
H:
	aZ = m.G1
	if aZ == 2 {
		goto I
	}
	s = O
J:
	a6 = m.G1
	if a6 == 0 {
		goto K
	}
	P = ai
	t = aj
L:
	a8 = m.G1
	if a8|P == 0 {
		goto M
	}
	v = P
N:
	ba = m.G1
	al = 0
	if base.B2i32(ba == al)|base.B2i32(s == al) != 0 {
		goto O
	}
	J = ab
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
	w = f
	x = r
R:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(s == 1) != 0 {
		goto S
	}
	d = v
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
V:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(s == 2) != 0 {
		goto W
	}
X:
	g = d
a:
	bl = m.G1
	if bl == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = m.G1
	if bv == 1 {
		E = c
		F = e
		G = N
		H = 0
		goto b
	}
	U = ao
	goto q
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	co = *(*float64)(unsafe.Add(a, uint32(n)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = aV
	r = aY
	ai = aW
	aj = aX
	ab = co
	goto H
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = T
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = ac
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	ao = 0
	goto f
I:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	s = a5
	goto J
K:
	a7 = m.G0
	ak = a7 - 16
	m.G0 = ak
	P = f & 1
	t = ak
	goto L
M:
	u = 2
	if f == 0 {
		g = u
		goto a
	}
	if f&2 != 0 {
		g = u
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9&31 != 10 {
		g = u
		goto a
	}
	v = u
	goto N
O:
	m.StepsLeft = b - 1
	cp = Fn7450(m, f, r)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		Q = f
		R = r
		S = v
		ac = ab
		T = 0
		goto e
	}
	J = cp
	goto P
Q:
	m.StepsLeft = b - 1
	am = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = am
	bd = *(*int32)(unsafe.Add(a, _consts[20]))
	w = am
	x = bd
	goto R
S:
	m.StepsLeft = b - 1
	bf = Fn5601(m, w, x, 4, 20)
	a = m.M
	b = m.StepsLeft
	an = 1
	bg = m.G1
	if bg == an {
		Q = w
		R = x
		S = v
		ac = J
		T = an
		goto e
	}
	d = bf
	goto T
U:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = J
	if d == 0 {
		g = d
		goto a
	}
	if d&3 != 0 {
		g = d
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bi&8 != 0 {
		g = d
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn10560(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		Q = w
		R = x
		S = d
		ac = J
		T = 2
		goto e
	}
	goto X
Y:
	m.G0 = t + 16
	ao = g
	goto f
s:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	i = by&31 - 4
	goto t
u:
	switch i {
	case 0:
	default:
		j = h
		z = i
		goto d
	case 11:
		y = h
		goto y
	}
	goto v
w:
	m.StepsLeft = b - 1
	bB = Fn7399(m, h, e)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bC = m.G1
	if bC == aq {
		E = h
		F = e
		G = i
		H = aq
		goto b
	}
	V = bB
	goto x
z:
	m.StepsLeft = b - 1
	bF = Fn8629(m, y, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		E = y
		F = e
		G = i
		H = 2
		goto b
	}
	W = bF
	goto A
B:
	X = e
	goto C
D:
	bK = m.G1
	if bK == 2 {
		goto Z
	}
	B = j
	Y = 3729
	Z = 1
	aa = X
aa:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto ab
	}
	ar = 0
ac:
	if base.B2i32(bT == 0)|base.B2i32(ar == 0) != 0 {
		goto ad
	}
	at = B
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cd = m.G1
	if cd == 1 {
		E = j
		F = X
		G = z
		H = 3
		goto b
	}
	av = au
	goto E
Z:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bP
	Y = bQ
	Z = bR
	aa = bS
	goto aa
ag:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	au = 0
	goto g
ab:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ar = b0
	goto ac
ad:
	as = 1
	m.StepsLeft = b - 1
	b1 = Fn10867(m, B, Y, Z, aa, as)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == as {
		goto ag
	}
	at = b1
	goto ae
af:
	au = at
	goto g
F:
	m.G0 = q + 16
	m.StepsLeft = b
	return D
}
func Fn4606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, K, L, N, O, P, e, Q, R, S, T, U, V, W, c, g int32
	var o, d, y, z, A, X, Y, Z, aa, ab, ac, ad, q, ae, r, i int32
	var af, ag, s, ah, ai, B, aj, p, j, k, ak, C, al, am, l, an int32
	var t, ao, u, v, ap, aq, D, ar, w, as, x, E, F, at, G, h int32
	var au, H, I, J, av, aw, ax, ay, az, aA, f, aB, aC, aD int32
	n = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	g = l1
	o = l2
	d = l3
	y = n
	z = n
	A = n
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	q = n
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	r = y
	i = z
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	s = r
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	p = s
	j = i
	k = A
m:
	ak = m.G1
	C = 0
	if base.B2i32(ak == C)|base.B2i32(q == C) != 0 {
		goto n
	}
	l = p
o:
	an = m.G1
	if an == 0 {
		goto p
	}
	u = l
	v = k
q:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	w = c
s:
	as = m.G1
	if base.B2i32(as == 0)&base.B2i32(127 < uint32(w)) != 0 {
		h = j
		goto a
	}
	x = w
	E = u
	F = j
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	G = F
v:
	h = G
a:
	au = m.G1
	if au == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 28
	P = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	V = *(*int32)(unsafe.Add(a, uint32(e)+24))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = Q
	g = W
	o = R
	d = S
	y = T
	z = U
	A = V
	goto e
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = J
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 28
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
	q = ad
	goto g
h:
	r = base.B2i32(uint32(g) <= uint32(c))
	i = -1
	goto i
j:
	if r != 0 {
		h = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	s = base.B2i32(ag != 1)
	goto k
l:
	if s != 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if ai&1 != 0 {
		goto c
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if B < 0 {
		h = i
		goto a
	}
	x = B
	E = 1
	F = i
	goto t
c:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aj
	j = -1
	k = g - c
	goto m
n:
	m.StepsLeft = b - 1
	al = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c, g, d)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		H = p
		I = k
		J = 0
		goto b
	}
	l = al
	goto o
p:
	if k < l {
		goto x
	}
	t = l
y:
	if t <= 0 {
		h = j
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+20)))
	u = t
	v = ao
	goto q
x:
	t = l ^ -1 + k
	goto y
r:
	m.StepsLeft = b - 1
	aq = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, c, g, d)
	a = m.M
	b = m.StepsLeft
	D = 1
	ar = m.G1
	if ar == D {
		H = u
		I = v
		J = D
		goto b
	}
	w = aq
	goto s
u:
	if o == 0 {
		h = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	G = x
	goto v
w:
	m.StepsLeft = b
	return h
}
func Fn4675(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, b5, b6, b7, b8, b9, ai, ca, cb, cc, r, a1, aj, cd, ce, cf int32
	var cg, ch, ci, cj, c, ck, cl, a2, ak, a3, cm, cn, F, co, cp, al int32
	var a4, cq, a5, cr, cs, G, a6, a7, ct, a8, H, am, cu, a9, I, cv int32
	var cw, cx, cy, cz, f, cA, cB, cC, cD, cE, cF, J, an, ao, ap, aq int32
	var ba, cG, cH, cI, cJ, cK, cL, cM, bb, cN, cO, ar, cP, bc, cQ, cR int32
	var bd, cS, cT, cU, cV, cW, cX, cY, g, cZ, c0, c1, be, c2, as, c3 int32
	var d, at, K, c4, h, c5, c6, c7, c8, c9, s, da, db, dc, dd, de int32
	var bf, bg, bh, au, L, df, dg, dh, di, dj, dk, dl, N, dm, dn, bi int32
	var do, dp, t, O, P, dq, bj, dr, bk, ds, dt, av, du, Q, dv, bl int32
	var R, dw, dx, bm, dy, u, dz, bn, bo, aw, ax, dA, dB, dC, bp, dD int32
	var bq, dE, ay, az, aA, aB, dF, dG, dH, dI, dJ, dK, v, dL, dM, dN int32
	var br, bs, dO, w, dP, i, dQ, dR, dS, dT, dU, x, dV, dW, dX, dY int32
	var dZ, bt, bu, bv, aC, S, d0, d1, d2, d3, d4, d5, d6, T, d7, d8 int32
	var bw, d9, ea, y, U, V, eb, bx, ec, by, ed, ee, aD, ef, W, eg int32
	var bz, X, eh, ei, bA, ej, z, ek, bB, bC, aE, aF, el, em, en, bD int32
	var eo, bE, ep, aG, aH, aI, aJ, eq, er, es, et, eu, ev, A, ew, ex int32
	var ey, bF, ez, B, eA, aK, eB, eC, eD, eE, eF, Y, eG, eH, eI, eJ int32
	var aL, aM, aN, aO, eK, eL, eM, eN, eO, eP, eQ, eR, bG, bH, eS, eT int32
	var C, eU, eV, eW, eX, eY, eZ, e0, Z, e1, e2, e3, bI, e4, j, e5 int32
	var aa, e6, e7, e8, e9, fa, k, fb, fc, fd, fe, ff, fg, aP, ab, aQ int32
	var D, aR, bJ, fh, fi, fj, fk, fl, fm, fn, aS, fo, fp, e, aT, ac int32
	var aU, E, fq, bK, aV, fr, bL, bM, fs, ft, aW, fu, bN, aX, aY, fv int32
	var fw, bO, fx, bP, fy, bQ, bR, bS, bT, fz, fA, fB, fC, fD, fE, l int32
	var fF, fG, fH, bU, fI, bV, fJ, fK, fL, ad, aZ, fM, bW, fN, fO, fP int32
	var fQ, fR, bX, fS, fT, ae, bY, fU, fV, fW, fX, fY, fZ, f0, bZ, f1 int32
	var f2, af, ag, f3, b0, f4, f5, b1, f6, f7, f8, f9, ga, gb, gc, b2 int32
	var gd, ge, gf, b3, gg, b4, gh, n, o, p, q, gi, gj, gk, gl, gm int32
	var gn, a0, gp, gq, gr int32
	ah = 0
	b5 = m.G1
	if b5 == 2 {
		goto k
	}
	r = l0
	a1 = ah
	aj = ah
l:
	cd = m.G1
	if cd == 2 {
		goto m
	}
	c = ah
n:
	ck = m.G1
	if ck == 0 {
		goto o
	}
	F = a1
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	H = F
	am = aj
r:
	cu = m.G1
	a9 = 0
	if base.B2i32(cu == a9)|base.B2i32(c == a9) != 0 {
		goto s
	}
	as = r
t:
	c3 = m.G1
	if c3 == 0 {
		goto u
	}
	d = as
	at = H
	K = am
v:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 1) != 0 {
		goto w
	}
	w = at
x:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(c == 2) != 0 {
		goto y
	}
	B = K
z:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 3) != 0 {
		goto A
	}
	j = w
B:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(c == 4) != 0 {
		goto C
	}
	bV = d
D:
	fJ = m.G1
	if fJ == 0 {
		goto E
	}
	ad = bV
	aZ = j
F:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 5) != 0 {
		goto G
	}
	b4 = ad
H:
	gh = m.G1
	if gh == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	cb = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	r = ca
	a1 = cc
	aj = cb
	goto l
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = q
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = n
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = p
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 12
	m.StepsLeft = b
	return 0
m:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	c = cj
	goto n
o:
	cl = m.G0
	a2 = 16
	ak = cl - a2
	m.G0 = ak
	m.StepsLeft = b - 1
	a3 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = a3
	cm = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	cn = Fn10781(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + a2
	F = base.B2i32(cn != 0)
	goto p
q:
	if F != 0 {
		d = r
		at = F
		K = aj
		goto v
	}
	cp = m.G0
	al = cp - 16
	m.G0 = al
	m.StepsLeft = b - 1
	a4 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	m.StepsLeft = b - 1
	a5 = Fn10805(m, cq)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto J
	}
	G = 0
K:
	m.G0 = al + 16
	a6 = 0
	a7 = base.B2i32(G&1 == a6)
	if a7 == a6 {
		goto L
	}
	m.StepsLeft = b - 1
	ct = Fn9954(m, G)
	a = m.M
	b = m.StepsLeft
	a8 = ct
M:
	H = a8
	am = a7
	goto r
J:
	cr = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+32)))
	G = cs
	goto K
L:
	a8 = G<<8 | 14
	goto M
s:
	I = 0
	cv = m.G1
	if cv == 2 {
		goto N
	}
	J = r
	an = H
	ao = I
	ap = I
	aq = 2247
	ba = I
O:
	cG = m.G1
	if cG == 2 {
		goto P
	}
	bb = I
Q:
	cN = m.G1
	if cN == 0 {
		goto R
	}
	ar = ba
S:
	cP = m.G1
	bc = 0
	if base.B2i32(cP == bc)|base.B2i32(bb == bc) != 0 {
		goto T
	}
	bd = J
U:
	cS = m.G1
	if cS == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c2 = m.G1
	if c2 == 1 {
		n = r
		o = H
		p = am
		q = 0
		goto a
	}
	as = be
	goto t
N:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = cA
	an = cB
	ao = cC
	ap = cD
	aq = cE
	ba = cF
	goto O
W:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ar
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 24
	be = 0
	goto d
P:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	bb = cM
	goto Q
R:
	m.StepsLeft = b - 1
	cO = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	ar = cO
	goto S
T:
	m.StepsLeft = b - 1
	cQ = Fn4870(m, J, an, ao, ap, aq, ar)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto W
	}
	bd = cQ
	goto U
V:
	be = bd
	goto d
u:
	m.StepsLeft = b
	return as
w:
	h = 0
	c5 = m.G1
	if c5 == 2 {
		goto X
	}
	bf = h
	bg = h
	bh = h
	au = h
	L = h
Y:
	df = m.G1
	if df == 2 {
		goto Z
	}
	N = h
aa:
	dm = m.G1
	if dm == 0 {
		goto ab
	}
	t = bf
	O = bg
	P = bh
ac:
	dq = m.G1
	if O != 0 {
		goto ad
	}
	bj = 1
ae:
	if bj != 0 {
		goto af
	}
	Q = t
ag:
	dv = m.G1
	if dv == 0 {
		goto ah
	}
	R = O
ai:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(N == 1) != 0 {
		goto aj
	}
	u = Q
ak:
	dz = m.G1
	if dz == 0 {
		goto al
	}
	aw = R
	ax = L
am:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(N == 2) != 0 {
		goto an
	}
	bp = au
ao:
	dD = m.G1
	if dD == 0 {
		goto ap
	}
aq:
	bq = u
ar:
	dE = m.G1
	if dE == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = 1
	dO = m.G1
	if dO == bs {
		n = d
		o = at
		p = K
		q = bs
		goto a
	}
	w = br
	goto x
X:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	db = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bf = da
	bg = de
	bh = db
	au = dd
	L = dc
	goto Y
b:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aB
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = au
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	br = 0
	goto e
Z:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	N = dl
	goto aa
ab:
	dn = m.G0
	bi = dn - 16
	m.G0 = bi
	do = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	dp = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	t = do
	O = base.B2i32(dp == 0)
	P = bi
	goto ac
ad:
	bj = dq
	goto ae
af:
	dr = m.G1
	bk = 0
	if base.B2i32(dr == bk)|base.B2i32(N == bk) != 0 {
		goto at
	}
	av = t
au:
	du = m.G1
	if du == 0 {
		bq = av
		goto ar
	}
	Q = av
	goto ag
at:
	m.StepsLeft = b - 1
	ds = Fn5602(m, t, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		ay = t
		az = O
		aA = L
		aB = 0
		goto b
	}
	av = ds
	goto au
ah:
	m.StepsLeft = b - 1
	bl = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bl
	R = bl
	goto ai
aj:
	m.StepsLeft = b - 1
	dx = Fn5601(m, R, Q, 7, 24)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dy = m.G1
	if dy == bm {
		ay = Q
		az = R
		aA = L
		aB = bm
		goto b
	}
	u = dx
	goto ak
al:
	bn = u + 20
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = u + 12
	*(*int64)(unsafe.Add(a, uint32(bo))) = 0
	aw = bn
	ax = bo
	goto am
an:
	m.StepsLeft = b - 1
	dB = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		ay = u
		az = aw
		aA = ax
		aB = 2
		goto b
	}
	bp = dB
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp
	goto aq
as:
	m.G0 = P + 16
	br = bq
	goto e
y:
	i = 0
	dQ = m.G1
	if dQ == 2 {
		goto av
	}
	bt = i
	bu = i
	bv = i
	aC = i
	S = i
aw:
	d0 = m.G1
	if d0 == 2 {
		goto ax
	}
	T = i
ay:
	d7 = m.G1
	if d7 == 0 {
		goto az
	}
	y = bt
	U = bu
	V = bv
aA:
	eb = m.G1
	if U != 0 {
		goto aB
	}
	bx = 1
aC:
	if bx != 0 {
		goto aD
	}
	W = y
aE:
	eg = m.G1
	if eg == 0 {
		goto aF
	}
	X = U
aG:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(T == 1) != 0 {
		goto aH
	}
	z = W
aI:
	ek = m.G1
	if ek == 0 {
		goto aJ
	}
	aE = X
	aF = S
aK:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(T == 2) != 0 {
		goto aL
	}
	bD = aC
aM:
	eo = m.G1
	if eo == 0 {
		goto aN
	}
aO:
	bE = z
aP:
	ep = m.G1
	if ep == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ez = m.G1
	if ez == 1 {
		n = d
		o = w
		p = K
		q = 2
		goto a
	}
	B = bF
	goto z
av:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 20
	dU = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	dW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bt = dV
	bu = dZ
	bv = dW
	aC = dY
	S = dX
	goto aw
c:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = aJ
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aC
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	bF = 0
	goto f
ax:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	T = d6
	goto ay
az:
	d8 = m.G0
	bw = d8 - 16
	m.G0 = bw
	d9 = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	ea = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	y = d9
	U = base.B2i32(ea == 0)
	V = bw
	goto aA
aB:
	bx = eb
	goto aC
aD:
	ec = m.G1
	by = 0
	if base.B2i32(ec == by)|base.B2i32(T == by) != 0 {
		goto aR
	}
	aD = y
aS:
	ef = m.G1
	if ef == 0 {
		bE = aD
		goto aP
	}
	W = aD
	goto aE
aR:
	m.StepsLeft = b - 1
	ed = Fn5602(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aG = y
		aH = U
		aI = S
		aJ = 0
		goto c
	}
	aD = ed
	goto aS
aF:
	m.StepsLeft = b - 1
	bz = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bz
	X = bz
	goto aG
aH:
	m.StepsLeft = b - 1
	ei = Fn5601(m, X, W, 7, 24)
	a = m.M
	b = m.StepsLeft
	bA = 1
	ej = m.G1
	if ej == bA {
		aG = W
		aH = X
		aI = S
		aJ = bA
		goto c
	}
	z = ei
	goto aI
aJ:
	bB = z + 20
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = z + 12
	*(*int64)(unsafe.Add(a, uint32(bC))) = 0
	aE = bB
	aF = bC
	goto aK
aL:
	m.StepsLeft = b - 1
	em = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		aG = z
		aH = aE
		aI = aF
		aJ = 2
		goto c
	}
	bD = em
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = bD
	goto aO
aQ:
	m.G0 = V + 16
	bF = bE
	goto f
A:
	aK = 0
	eB = m.G1
	if eB == 2 {
		goto aT
	}
	aL = w
	aM = B
	aN = aK
	aO = aK
aU:
	eK = m.G1
	eL = m.G1
	if eL == 2 {
		goto aV
	}
	bG = aK
aW:
	if base.B2i32(eK == 0)|base.B2i32(bG == 0) != 0 {
		goto aX
	}
	C = aO
aY:
	eU = m.G1
	if eU == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e4 = m.G1
	if e4 == 1 {
		n = d
		o = w
		p = B
		q = 3
		goto a
	}
	j = bI
	goto B
aT:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aL = eG
	aM = eH
	aN = eI
	aO = eJ
	goto aU
a0:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bH
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aO
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 16
	bI = 0
	goto g
aV:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bG = eR
	goto aW
aX:
	bH = 0
	m.StepsLeft = b - 1
	eS = Fn5602(m, bH, 20506, 16)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		goto a0
	}
	C = eS
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = aN
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(C+4))) = aL
	bI = C
	goto g
C:
	aa = 0
	e6 = m.G1
	if e6 == 2 {
		goto a1
	}
	aP = d
	ab = 3169
	aQ = aa
	D = 2265
	aR = j
	bJ = aa
a2:
	fh = m.G1
	if fh == 2 {
		goto a3
	}
	aS = aa
a4:
	fo = m.G1
	if fo == 0 {
		goto a5
	}
	ac = aP
	aU = aQ
	E = bJ
a6:
	fq = m.G1
	if ac != 0 {
		goto a7
	}
	bK = 1
a8:
	aV = 0
	fr = m.G1
	if base.B2i32(fr == aV)|base.B2i32(aS == aV) != 0 {
		goto a9
	}
	bL = aV
ba:
	if bL != 0 {
		goto bb
	}
	aW = aU
bc:
	fu = m.G1
	if fu == 0 {
		goto bd
	}
	aX = ac
	aY = ab
be:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aS == 1) != 0 {
		goto bf
	}
	bP = D
bg:
	fy = m.G1
	if fy == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fI = m.G1
	if fI == 1 {
		n = d
		o = j
		p = B
		q = 4
		goto a
	}
	bV = bU
	goto D
a1:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 24
	fa = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(k)))
	fc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aP = fb
	ab = fc
	aQ = fd
	D = fe
	aR = ff
	bJ = fg
	goto a2
i:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = bT
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = E
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 24
	bU = 0
	goto h
a3:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aS = fn
	goto a4
a5:
	fp = m.G0
	e = fp - 32
	m.G0 = e
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	ac = base.B2i32(D == aT)
	aU = aT
	E = e
	goto a6
a7:
	bK = fq
	goto a8
a9:
	bL = bK
	goto ba
bb:
	bM = 0
	m.StepsLeft = b - 1
	fs = Fn8050(m, D, aR, bM, -1)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		bQ = ac
		bR = ab
		bS = aU
		bT = bM
		goto i
	}
	aW = fs
	goto bc
bd:
	bN = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = bN
	aX = E + 8
	aY = bN
	goto be
bf:
	m.StepsLeft = b - 1
	fw = Fn11041(m, 5019, aX, aW, aY)
	a = m.M
	b = m.StepsLeft
	bO = 1
	fx = m.G1
	if fx == bO {
		bQ = aX
		bR = aY
		bS = aW
		bT = bO
		goto i
	}
	bP = fw
	goto bg
bh:
	m.G0 = E + 32
	bU = bP
	goto h
E:
	fK = *(*int32)(unsafe.Add(a, uint32(j+4)))
	fL = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ad = fK
	aZ = fL
	goto F
G:
	bW = 0
	fN = m.G1
	if fN == 2 {
		goto bi
	}
	ae = aZ
	bY = bW
bj:
	fU = m.G1
	if fU == 2 {
		goto bk
	}
	bZ = bW
bl:
	f1 = m.G1
	if f1 == 0 {
		goto bm
	}
	ag = bY
bn:
	f3 = m.G1
	b0 = 0
	if base.B2i32(f3 == b0)|base.B2i32(bZ == b0) != 0 {
		goto bo
	}
	b1 = ae
bp:
	f6 = m.G1
	if f6 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gg = m.G1
	if gg == 1 {
		n = ad
		o = aZ
		p = B
		q = 5
		goto a
	}
	b4 = b3
	goto H
bi:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(bX)))
	fT = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ae = fS
	bY = fT
	goto bj
br:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ae
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = ag
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	b3 = 0
	goto j
bk:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bZ = f0
	goto bl
bm:
	f2 = m.G0
	af = f2 - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	ag = af
	goto bn
bo:
	m.StepsLeft = b - 1
	f4 = Fn3966(m, 2, ag)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto br
	}
	b1 = f4
	goto bp
bq:
	m.G0 = ag + 16
	b3 = b1
	goto j
I:
	m.StepsLeft = b
	return b4
}
func Fn4708(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, bK, bL, bM, bN, bO, aI, bP, bQ, l, aJ, bR, bS, bT, bU, bV int32
	var bW, bX, f, bY, bZ, aK, Z, aL, b0, b1, s, b2, aM, b3, aN, aO int32
	var b4, b5, b6, b7, b8, b9, ca, aP, cb, cc, cd, ce, cf, cg, ch, aQ int32
	var ci, cj, C, ck, aR, cl, cm, aa, cn, co, cp, cq, cr, cs, aS, ct int32
	var cu, cv, cw, cx, aT, cy, d, cz, cA, D, cB, cC, cD, cE, cF, n int32
	var cG, cH, cI, cJ, cK, cL, ab, E, ac, t, ad, aU, cM, cN, cO, cP int32
	var cQ, cR, cS, ae, cT, cU, j, af, F, ag, u, cV, aV, ah, cW, aW int32
	var aX, cX, cY, ai, cZ, aY, aj, ak, c0, c1, aZ, c2, a0, c3, a1, a2 int32
	var a3, a4, c4, c5, c6, c7, c8, c9, o, da, db, dc, a5, a6, dd, al int32
	var de, df, dg, G, dh, am, di, dj, dk, dl, dm, an, dn, do, dp, c int32
	var a7, v, dq, dr, ds, dt, du, dv, dw, w, dx, x, dy, H, I, J int32
	var dz, a8, dA, a9, dB, dC, dD, ba, p, dE, dF, K, bb, dG, bc, dH int32
	var dI, dJ, bd, dK, L, N, dL, be, dM, dN, dO, O, P, dP, dQ, dR int32
	var Q, R, S, dS, dT, dU, dV, dW, dX, ao, dY, dZ, d0, T, d1, bf int32
	var d2, y, ap, d3, aq, d4, d5, d6, d7, d8, bg, d9, ea, bh, ar, eb int32
	var ec, ed, ee, ef, eg, eh, as, ei, ej, U, ek, bi, el, em, z, en int32
	var bj, eo, ep, bk, at, eq, er, bl, es, et, bm, bn, bo, eu, ev, ew int32
	var ex, ey, ez, bp, eA, eB, eC, bq, eD, e, eE, eF, V, eG, eH, eI int32
	var eJ, eK, q, eL, eM, eN, eO, eP, eQ, au, W, av, A, aw, br, eR int32
	var eS, eT, eU, eV, eW, eX, ax, eY, eZ, k, ay, X, az, B, e0, bs int32
	var aA, e1, bt, bu, e2, e3, aB, e4, bv, aC, aD, e5, e6, bw, e7, bx int32
	var e8, by, bz, bA, bB, e9, fa, fb, fc, fd, fe, r, ff, fg, fh, bC int32
	var fi, aE, fj, fk, fl, fm, fn, fo, fp, fq, Y, fr, fs, ft, fu, fv int32
	var fw, fx, fy, bD, fz, fA, bE, fB, fC, fD, fE, fF, fG, bF, fH, fI int32
	var fJ, fK, fL, bG, fM, aF, fN, fO, fP, fQ, fR, fS, fT, fU, aG, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, bH, f3, f4, f5, f6, f7, f8, f9, ga int32
	var bI, gb, gc, gd, ge, gf, gg, gh, g, h, i, gi, gj, gk, gl, gm int32
	var gn, bJ, gp, gq, gr int32
	_, _ = er, f3
	aH = 0
	bK = m.G1
	if bK == 2 {
		goto p
	}
	l = l0
	aJ = aH
q:
	bR = m.G1
	if bR == 2 {
		goto r
	}
	f = aH
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	s = aJ
u:
	b2 = m.G1
	if s != 0 {
		goto v
	}
	aM = 1
w:
	if aM != 0 {
		goto x
	}
	y = l
	ap = s
y:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 4) != 0 {
		goto z
	}
	e = ap
A:
	eE = m.G1
	if eE == 0 {
		goto B
	}
C:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 5) != 0 {
		goto D
	}
	aE = y
E:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 6) != 0 {
		goto F
	}
	aF = aE
G:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 7) != 0 {
		goto H
	}
I:
	gh = m.G1
	if gh == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aI)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	l = bP
	aJ = bQ
	goto q
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = i
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = h
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 8
	m.StepsLeft = b
	return 0
r:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	f = bX
	goto s
t:
	bZ = m.G0
	aK = 16
	Z = bZ - aK
	m.G0 = Z
	m.StepsLeft = b - 1
	aL = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	b0 = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	b1 = Fn10781(m, b0)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aK
	s = base.B2i32(base.B2i32(b1 != 0) == 0)
	goto u
v:
	aM = b2
	goto w
x:
	b3 = m.G1
	aN = 0
	if base.B2i32(b3 == aN)|base.B2i32(f == aN) != 0 {
		goto K
	}
	d = s
L:
	cz = m.G1
	if cz == 0 {
		goto M
	}
N:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	al = l
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	G = al
R:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
	bf = d
T:
	d2 = m.G1
	if d2 == 0 {
		goto U
	}
	y = G
	ap = bf
	goto y
K:
	aO = 0
	b4 = m.G1
	if b4 == 2 {
		goto V
	}
	aP = aO
W:
	cb = m.G1
	if cb == 2 {
		goto X
	}
	aQ = aO
Y:
	ci = m.G1
	if ci == 0 {
		goto Z
	}
	C = aP
aa:
	ck = m.G1
	aR = 0
	if base.B2i32(ck == aR)|base.B2i32(aQ == aR) != 0 {
		goto ab
	}
	aa = C
ac:
	cn = m.G1
	if cn == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cy = m.G1
	if cy == 1 {
		g = l
		h = s
		i = 0
		goto a
	}
	d = aT
	goto L
V:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aP = ca
	goto W
ae:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aS
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = C
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aS
	aT = 0
	goto e
X:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aQ = ch
	goto Y
Z:
	cj = *(*int32)(unsafe.Add(a, _consts[23]))
	C = cj
	goto aa
ab:
	m.StepsLeft = b - 1
	cl = Fn5602(m, C, 8, 40)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto ae
	}
	aa = cl
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(aa+12))) = 2
	aT = aa
	goto e
M:
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
f:
	goto N
O:
	D = 0
	cB = m.G1
	if cB == 2 {
		goto af
	}
	ab = l
	E = 3169
	ac = D
	t = 2312
	ad = d
	aU = D
ag:
	cM = m.G1
	if cM == 2 {
		goto ah
	}
	ae = D
ai:
	cT = m.G1
	if cT == 0 {
		goto aj
	}
	F = ab
	ag = ac
	u = aU
ak:
	cV = m.G1
	if F != 0 {
		goto al
	}
	aV = 1
am:
	ah = 0
	cW = m.G1
	if base.B2i32(cW == ah)|base.B2i32(ae == ah) != 0 {
		goto an
	}
	aW = ah
ao:
	if aW != 0 {
		goto ap
	}
	ai = ag
aq:
	cZ = m.G1
	if cZ == 0 {
		goto ar
	}
	aj = F
	ak = E
as:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ae == 1) != 0 {
		goto at
	}
	a0 = t
au:
	c3 = m.G1
	if c3 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = 1
	dd = m.G1
	if dd == a6 {
		g = l
		h = d
		i = a6
		goto a
	}
	al = a5
	goto P
af:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 24
	cF = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	cH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ab = cG
	E = cH
	ac = cI
	t = cJ
	ad = cK
	aU = cL
	goto ag
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a4
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = u
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	a5 = 0
	goto g
ah:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ae = cS
	goto ai
aj:
	cU = m.G0
	j = cU - 32
	m.G0 = j
	af = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	F = base.B2i32(t == af)
	ag = af
	u = j
	goto ak
al:
	aV = cV
	goto am
an:
	aW = aV
	goto ao
ap:
	aX = 0
	m.StepsLeft = b - 1
	cX = Fn8050(m, t, ad, aX, -1)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		a1 = F
		a2 = E
		a3 = ag
		a4 = aX
		goto h
	}
	ai = cX
	goto aq
ar:
	aY = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aY
	aj = u + 8
	ak = aY
	goto as
at:
	m.StepsLeft = b - 1
	c1 = Fn11041(m, 5019, aj, ai, ak)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	c2 = m.G1
	if c2 == aZ {
		a1 = aj
		a2 = ak
		a3 = ai
		a4 = aZ
		goto h
	}
	a0 = c1
	goto au
av:
	m.G0 = u + 32
	a5 = a0
	goto g
Q:
	m.StepsLeft = b - 1
	df = Fn6002(m, d)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = al
		h = d
		i = 2
		goto a
	}
	G = df
	goto R
S:
	am = 0
	di = m.G1
	if di == 2 {
		goto aw
	}
	c = d
	a7 = am
	v = am
ax:
	dq = m.G1
	if dq == 2 {
		goto ay
	}
	w = am
az:
	dx = m.G1
	if dx != 0 {
		goto aA
	}
	x = base.B2i32(c == 0)
aB:
	dy = m.G1
	if dy == 0 {
		goto aC
	}
	I = x
	J = v
aD:
	dz = m.G1
	if J != 0 {
		goto aE
	}
	a8 = 1
aF:
	if a8 != 0 {
		goto aG
	}
	p = I
aH:
	dE = m.G1
	dF = m.G1
	if dF != 0 {
		goto aI
	}
	K = base.B2i32(uint32(p) < 33554432)
aJ:
	if K != 0 {
		goto aK
	}
	bb = 1
aL:
	if bb != 0 {
		goto aM
	}
aN:
	dJ = m.G1
	if dJ == 0 {
		goto aO
	}
	L = p
	N = K
aP:
	dL = m.G1
	if N != 0 {
		goto aQ
	}
	be = 1
aR:
	if be != 0 {
		goto aS
	}
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	O = L
	P = N
d:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(w == 3) != 0 {
		goto aV
	}
aW:
	dR = m.G1
	if dR == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d1 = m.G1
	if d1 == 1 {
		g = G
		h = d
		i = 3
		goto a
	}
	bf = T
	goto T
aw:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(an)))
	do = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(an)+8))
	c = dn
	a7 = do
	v = dp
	goto ax
c:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = S
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = c
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = R
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	T = 0
	goto b
ay:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	w = dw
	goto az
aA:
	x = a7
	goto aB
aC:
	if x != 0 {
		O = x
		P = v
		goto d
	}
	if c&3 != 0 {
		O = x
		P = v
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&2048 != 0 {
		O = H
		P = v
		goto d
	}
	I = H
	J = base.B2i32(H&16415 != 16389)
	goto aD
aE:
	a8 = dz
	goto aF
aG:
	dA = m.G1
	a9 = 0
	if base.B2i32(dA == a9)|base.B2i32(w == a9) != 0 {
		goto aY
	}
aZ:
	dC = m.G1
	if dC != 0 {
		goto a0
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = dD
a1:
	p = ba
	goto aH
aY:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		Q = I
		R = J
		S = 0
		goto c
	}
	goto aZ
a0:
	ba = I
	goto a1
aI:
	K = J
	goto aJ
aK:
	bb = dE
	goto aL
aM:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(w == 1) != 0 {
		goto a2
	}
a3:
	dI = m.G1
	if dI == 0 {
		goto a4
	}
	goto aN
a2:
	m.StepsLeft = b - 1
	Fn5944(m, c, 2895, 0)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dH = m.G1
	if dH == bc {
		Q = p
		R = K
		S = bc
		goto c
	}
	goto a3
a4:
	T = c
	goto b
aO:
	if p&32768 != 0 {
		bd = c + 16
		m.StepsLeft = b - 1
		Fn9378(m, bd)
		a = m.M
		b = m.StepsLeft
		dK = *(*int32)(unsafe.Add(a, uint32(c)))
		L = bd
		N = base.B2i32(dK&-33521664 != 32768)
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p & 16809983
	T = c
	goto b
aQ:
	be = dL
	goto aR
aS:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(w == 2) != 0 {
		goto a5
	}
a6:
	goto aT
a5:
	m.StepsLeft = b - 1
	Fn9421(m, L)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		Q = L
		R = N
		S = 2
		goto c
	}
	goto a6
aU:
	T = c
	goto b
aV:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		Q = O
		R = P
		S = 3
		goto c
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b
	return G
z:
	aq = 0
	d4 = m.G1
	if d4 == 2 {
		goto a7
	}
	bh = aq
	ar = aq
a8:
	eb = m.G1
	if eb == 2 {
		goto a9
	}
	as = aq
ba:
	ei = m.G1
	if ei == 0 {
		goto bb
	}
	U = bh
bc:
	ek = m.G1
	bi = 0
	if base.B2i32(ek == bi)|base.B2i32(as == bi) != 0 {
		goto bd
	}
	z = U
be:
	en = m.G1
	if en == 0 {
		goto bf
	}
	at = ar
bg:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(as == 1) != 0 {
		goto bh
	}
bi:
	et = m.G1
	if et == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eD = m.G1
	if eD == 1 {
		g = y
		h = ap
		i = 4
		goto a
	}
	e = bq
	goto A
a7:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	ea = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bh = d9
	ar = ea
	goto a8
j:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bo
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bm
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	bq = 0
	goto i
a9:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	as = eh
	goto ba
bb:
	ej = *(*int32)(unsafe.Add(a, _consts[24]))
	U = ej
	goto bc
bd:
	m.StepsLeft = b - 1
	el = Fn5612(m, U, 24, 27862220)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		bm = U
		bn = ar
		bo = 0
		goto j
	}
	z = el
	goto be
bf:
	bj = z + 20
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if eo&1 != 0 {
		goto bk
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = ep
bl:
	at = bk
	goto bg
bk:
	bk = bj
	goto bl
bh:
	m.StepsLeft = b - 1
	er = Fn9422(m, at, 27862292, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	es = m.G1
	if es == bl {
		bm = z
		bn = at
		bo = bl
		goto j
	}
	goto bi
bj:
	bq = z
	goto i
B:
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
k:
	goto C
D:
	V = 0
	eG = m.G1
	if eG == 2 {
		goto bm
	}
	au = y
	W = 3169
	av = V
	A = 2313
	aw = e
	br = V
bn:
	eR = m.G1
	if eR == 2 {
		goto bo
	}
	ax = V
bp:
	eY = m.G1
	if eY == 0 {
		goto bq
	}
	X = au
	az = av
	B = br
br:
	e0 = m.G1
	if X != 0 {
		goto bs
	}
	bs = 1
bt:
	aA = 0
	e1 = m.G1
	if base.B2i32(e1 == aA)|base.B2i32(ax == aA) != 0 {
		goto bu
	}
	bt = aA
bv:
	if bt != 0 {
		goto bw
	}
	aB = az
bx:
	e4 = m.G1
	if e4 == 0 {
		goto by
	}
	aC = X
	aD = W
bz:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(ax == 1) != 0 {
		goto bA
	}
	bx = A
bB:
	e8 = m.G1
	if e8 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fi = m.G1
	if fi == 1 {
		g = y
		h = e
		i = 5
		goto a
	}
	aE = bC
	goto E
bm:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 24
	eK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	eM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	au = eL
	W = eM
	av = eN
	A = eO
	aw = eP
	br = eQ
	goto bn
m:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bB
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = B
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 24
	bC = 0
	goto l
bo:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	ax = eX
	goto bp
bq:
	eZ = m.G0
	k = eZ - 32
	m.G0 = k
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = au
	X = base.B2i32(A == ay)
	az = ay
	B = k
	goto br
bs:
	bs = e0
	goto bt
bu:
	bt = bs
	goto bv
bw:
	bu = 0
	m.StepsLeft = b - 1
	e2 = Fn8050(m, A, aw, bu, -1)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		by = X
		bz = W
		bA = az
		bB = bu
		goto m
	}
	aB = e2
	goto bx
by:
	bv = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = bv
	aC = B + 8
	aD = bv
	goto bz
bA:
	m.StepsLeft = b - 1
	e6 = Fn11041(m, 5019, aC, aB, aD)
	a = m.M
	b = m.StepsLeft
	bw = 1
	e7 = m.G1
	if e7 == bw {
		by = aC
		bz = aD
		bA = aB
		bB = bw
		goto m
	}
	bx = e6
	goto bB
bC:
	m.G0 = B + 32
	bC = bx
	goto l
F:
	fk = m.G1
	if fk == 2 {
		goto bD
	}
	Y = e
bE:
	fr = m.G1
	fs = m.G1
	if fs == 2 {
		goto bF
	}
	bD = 0
bG:
	if base.B2i32(fr == 0)|base.B2i32(bD == 0) != 0 {
		goto bH
	}
	bE = Y
bI:
	fB = m.G1
	if fB == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fM = m.G1
	if fM == 1 {
		g = aE
		h = e
		i = 6
		goto a
	}
	aF = bG
	goto G
bD:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	Y = fq
	goto bE
bK:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + bF
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = Y
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + bF
	bG = 0
	goto n
bF:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	bD = fy
	goto bG
bH:
	m.StepsLeft = b - 1
	fz = Fn9187(m, Y)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bK
	}
	bE = fz
	goto bI
bJ:
	bG = bE
	goto n
H:
	fO = m.G1
	if fO == 2 {
		goto bL
	}
	aG = e
bM:
	fV = m.G1
	fW = m.G1
	if fW == 2 {
		goto bN
	}
	bH = 0
bO:
	if base.B2i32(fV == 0)|base.B2i32(bH == 0) != 0 {
		goto bP
	}
bQ:
	f5 = m.G1
	if f5 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gg = m.G1
	if gg == 1 {
		g = aF
		h = e
		i = 7
		goto a
	}
	goto I
bL:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	aG = fU
	goto bM
bR:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + bI
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aG
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + bI
	goto o
bN:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	bH = f2
	goto bO
bP:
	m.StepsLeft = b - 1
	f3 = Fn9200(m, aG)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bR
	}
	goto bQ
J:
	m.StepsLeft = b
	return aF
}
func Fn4749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, am, h, an, ao, ap, aq, ar, L, d, i, j, N int32
	var as, at, au, av, aw, ax, ay, n, az, aA, O, P, x, aB, y, Q int32
	var z, R, aC, o, aD, A, aE, aF, S, aG, T, aH, U, k, p, g int32
	var aI, aJ, aK, V, B, aL, aM, aN, aO, aP, q, aQ, aR, aS, aT, e int32
	var r, W, C, aU, aV, aW, aX, aY, aZ, a0, D, a1, a2, s, a3, X int32
	var a4, a5, c, a6, E, a7, a8, Y, a9, ba, Z, bb, aa, ab, ac, bc int32
	var bd, be, bf, bg, bh, t, bi, bj, bk, F, bl, ad, f, bm, ae, u int32
	var v, bn, bo, bp, af, bq, w, br, bs, G, bt, bu, bv, ag, bw, ah int32
	var bx, by, H, I, J, K, bz, bA, bB, bC, bD, bE, l, bF, bG, bH int32
	ai = m.G1
	if ai == 2 {
		goto h
	}
	L = l0
	d = l1
	i = l2
	j = l3
	N = l4
i:
	as = m.G1
	if as == 2 {
		goto j
	}
	n = 0
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	k = L
	p = d
	g = N
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
o:
	aK = m.G1
	V = 0
	if base.B2i32(aK == V)|base.B2i32(n == V) != 0 {
		goto p
	}
	ad = p
q:
	f = ad
d:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	u = i
	v = j
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	w = u
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	G = v
y:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	ag = w
A:
	bw = m.G1
	ah = 0
	if base.B2i32(bw == ah)&base.B2i32(ah <= ag) != 0 {
		goto e
	}
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
e:
	by = m.G1
	if by == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = an
	d = ao
	i = ap
	j = aq
	N = ar
	goto i
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = K
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	m.StepsLeft = b
	return 0
j:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	n = ay
	goto k
l:
	aA = m.G0
	O = aA - 16
	m.G0 = O
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P&2048 != 0 {
		goto E
	}
	x = 0
	aB = m.G0
	y = aB - 16
	m.G0 = y
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == x {
		goto F
	}
	o = Q
G:
	if o != 0 {
		goto H
	}
I:
	A = o
f:
	m.StepsLeft = b - 1
	aE = Fn5582(m, A)
	a = m.M
	b = m.StepsLeft
	S = aE
J:
	m.StepsLeft = b - 1
	Fn5707(m, S, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = y + 16
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aG
K:
	if T&8192 != 0 {
		goto L
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+20)))
	U = aH
M:
	k = U
	p = 2
	g = O
	goto m
E:
	T = P
	goto K
N:
	aF = *(*int32)(unsafe.Add(a, uint32(o+328)))
	S = aF
	goto J
F:
	m.StepsLeft = b - 1
	z = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	if z == 0 {
		A = x
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if R == 0 {
		A = x
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R+12)))
	o = aC
	goto G
H:
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if aD == 0 {
		goto N
	}
	goto I
L:
	U = d + 12
	goto M
n:
	switch i {
	case 0:
		f = p
		goto d
	case 1:
		goto O
	default:
	}
	goto o
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	f = aJ
	goto d
p:
	B = 0
	aL = m.G1
	if aL == 2 {
		goto P
	}
	e = i
	r = j
	W = B
	C = B
Q:
	aU = m.G1
	if aU == 2 {
		goto R
	}
	D = B
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	s = W
U:
	a3 = m.G1
	X = 0
	if base.B2i32(a3 == X)|base.B2i32(D == X) != 0 {
		goto V
	}
	c = s
W:
	a6 = m.G1
	if a6 != 0 {
		goto X
	}
	E = base.B2i32(e <= 0)
Y:
	a7 = m.G1
	if a7 == 0 {
		goto Z
	}
aa:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(D == 1) != 0 {
		goto ab
	}
ac:
	ba = m.G1
	if ba == 0 {
		goto ad
	}
b:
	bb = m.G1
	if bb == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		H = p
		I = i
		J = j
		K = 0
		goto a
	}
	ad = F
	goto q
P:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = aQ
	r = aT
	W = aR
	C = aS
	goto Q
g:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ab
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	F = 0
	goto c
R:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	D = a0
	goto S
T:
	a2 = *(*int32)(unsafe.Add(a, _consts[21]))
	s = a2
	goto U
V:
	m.StepsLeft = b - 1
	a4 = Fn3964(m, s, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		aa = s
		ab = C
		ac = 0
		goto g
	}
	c = a4
	goto W
X:
	E = C
	goto Y
Z:
	if E != 0 {
		goto b
	}
	if r == 0 {
		goto b
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3968(m, c, 0, e, r, c)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a9 = m.G1
	if a9 == Y {
		aa = c
		ab = E
		ac = Y
		goto g
	}
	goto ac
ad:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z&-4161537 | e<<15
	F = c
	goto c
ae:
	F = c
	goto c
r:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	u = ae
	v = base.B2i32(ae == 10)
	goto s
t:
	if v != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	goto u
v:
	m.StepsLeft = b - 1
	bp = Fn11035(m, 2, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	bq = m.G1
	if bq == af {
		H = f
		I = u
		J = v
		K = af
		goto a
	}
	w = bp
	goto w
x:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	G = bs
	goto y
z:
	m.StepsLeft = b - 1
	bu = Fn4189(m, w, f, G)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		H = f
		I = w
		J = G
		K = 2
		goto a
	}
	ag = bu
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto e
D:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn4751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, am, h, an, ao, ap, aq, ar, L, d, i, j, N int32
	var as, at, au, av, aw, ax, ay, n, az, aA, O, P, x, aB, y, Q int32
	var z, R, aC, o, aD, A, aE, aF, S, aG, T, aH, U, k, p, g int32
	var aI, aJ, aK, V, B, aL, aM, aN, aO, aP, q, aQ, aR, aS, aT, e int32
	var r, W, C, aU, aV, aW, aX, aY, aZ, a0, D, a1, a2, s, a3, X int32
	var a4, a5, c, a6, E, a7, a8, Y, a9, ba, Z, bb, aa, ab, ac, bc int32
	var bd, be, bf, bg, bh, t, bi, bj, bk, F, bl, ad, f, bm, ae, u int32
	var v, bn, bo, bp, af, bq, w, br, bs, G, bt, bu, bv, ag, bw, ah int32
	var bx, by, H, I, J, K, bz, bA, bB, bC, bD, bE, l, bF, bG, bH int32
	ai = m.G1
	if ai == 2 {
		goto h
	}
	L = l0
	d = l1
	i = l2
	j = l3
	N = l4
i:
	as = m.G1
	if as == 2 {
		goto j
	}
	n = 0
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	k = L
	p = d
	g = N
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
o:
	aK = m.G1
	V = 0
	if base.B2i32(aK == V)|base.B2i32(n == V) != 0 {
		goto p
	}
	ad = p
q:
	f = ad
d:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	u = i
	v = j
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	w = u
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	G = v
y:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	ag = w
A:
	bw = m.G1
	ah = 0
	if base.B2i32(bw == ah)&base.B2i32(ag <= ah) != 0 {
		goto e
	}
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
e:
	by = m.G1
	if by == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = an
	d = ao
	i = ap
	j = aq
	N = ar
	goto i
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = K
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	m.StepsLeft = b
	return 0
j:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	n = ay
	goto k
l:
	aA = m.G0
	O = aA - 16
	m.G0 = O
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P&2048 != 0 {
		goto E
	}
	x = 0
	aB = m.G0
	y = aB - 16
	m.G0 = y
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == x {
		goto F
	}
	o = Q
G:
	if o != 0 {
		goto H
	}
I:
	A = o
f:
	m.StepsLeft = b - 1
	aE = Fn5582(m, A)
	a = m.M
	b = m.StepsLeft
	S = aE
J:
	m.StepsLeft = b - 1
	Fn5707(m, S, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = y + 16
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aG
K:
	if T&8192 != 0 {
		goto L
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+20)))
	U = aH
M:
	k = U
	p = 2
	g = O
	goto m
E:
	T = P
	goto K
N:
	aF = *(*int32)(unsafe.Add(a, uint32(o+328)))
	S = aF
	goto J
F:
	m.StepsLeft = b - 1
	z = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	if z == 0 {
		A = x
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if R == 0 {
		A = x
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R+12)))
	o = aC
	goto G
H:
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if aD == 0 {
		goto N
	}
	goto I
L:
	U = d + 12
	goto M
n:
	switch i {
	case 0:
		f = p
		goto d
	case 1:
		goto O
	default:
	}
	goto o
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	f = aJ
	goto d
p:
	B = 0
	aL = m.G1
	if aL == 2 {
		goto P
	}
	e = i
	r = j
	W = B
	C = B
Q:
	aU = m.G1
	if aU == 2 {
		goto R
	}
	D = B
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	s = W
U:
	a3 = m.G1
	X = 0
	if base.B2i32(a3 == X)|base.B2i32(D == X) != 0 {
		goto V
	}
	c = s
W:
	a6 = m.G1
	if a6 != 0 {
		goto X
	}
	E = base.B2i32(e <= 0)
Y:
	a7 = m.G1
	if a7 == 0 {
		goto Z
	}
aa:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(D == 1) != 0 {
		goto ab
	}
ac:
	ba = m.G1
	if ba == 0 {
		goto ad
	}
b:
	bb = m.G1
	if bb == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		H = p
		I = i
		J = j
		K = 0
		goto a
	}
	ad = F
	goto q
P:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = aQ
	r = aT
	W = aR
	C = aS
	goto Q
g:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ab
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	F = 0
	goto c
R:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	D = a0
	goto S
T:
	a2 = *(*int32)(unsafe.Add(a, _consts[21]))
	s = a2
	goto U
V:
	m.StepsLeft = b - 1
	a4 = Fn3964(m, s, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		aa = s
		ab = C
		ac = 0
		goto g
	}
	c = a4
	goto W
X:
	E = C
	goto Y
Z:
	if E != 0 {
		goto b
	}
	if r == 0 {
		goto b
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3968(m, c, 0, e, r, c)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a9 = m.G1
	if a9 == Y {
		aa = c
		ab = E
		ac = Y
		goto g
	}
	goto ac
ad:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z&-4161537 | e<<15
	F = c
	goto c
ae:
	F = c
	goto c
r:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	u = ae
	v = base.B2i32(ae == 10)
	goto s
t:
	if v != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	goto u
v:
	m.StepsLeft = b - 1
	bp = Fn11035(m, 2, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	bq = m.G1
	if bq == af {
		H = f
		I = u
		J = v
		K = af
		goto a
	}
	w = bp
	goto w
x:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	G = bs
	goto y
z:
	m.StepsLeft = b - 1
	bu = Fn4189(m, w, f, G)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		H = f
		I = w
		J = G
		K = 2
		goto a
	}
	ag = bu
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto e
D:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn4787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, ap, aq, ar, as, n, at, au, av, aw, P, e, j, f, ax, ay int32
	var az, aA, aB, aC, aD, k, aE, o, aF, aG, aH, Q, E, aI, aJ, aK int32
	var aL, aM, p, aN, aO, aP, aQ, h, q, R, F, aR, aS, aT, aU, aV int32
	var aW, aX, G, aY, aZ, r, a0, S, a1, a2, d, a3, H, a4, a5, T int32
	var a6, a7, U, a8, V, W, X, a9, ba, bb, bc, bd, be, s, bf, bg int32
	var bh, I, bi, Y, c, bj, bk, bl, Z, aa, ab, ac, i, t, bm, u int32
	var bn, ad, bo, bp, bq, br, bs, bt, bu, g, bv, bw, bx, by, bz, bA int32
	var bB, ae, bC, af, bD, bE, bF, ag, bG, bH, ah, ai, bI, bJ, bK, bL int32
	var bM, bN, aj, bO, bP, bQ, bR, bS, ak, al, bT, v, bU, l, J, w int32
	var bV, bW, x, bX, bY, bZ, am, K, L, an, b0, b1, N, b2, b3, O int32
	var b4, b5, b6, b7, y, z, A, B, C, b8, b9, ca, cb, cc, cd, D int32
	var ce, cf, cg int32
	_ = b5
	ao = m.G1
	if ao == 2 {
		goto j
	}
	P = l0
	e = l1
	j = l2
	f = l3
k:
	ax = m.G1
	if ax == 2 {
		goto l
	}
	k = 0
m:
	aE = m.G1
	if aE != 0 {
		goto n
	}
	o = 2
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
q:
	aH = m.G1
	Q = 0
	if base.B2i32(aH == Q)|base.B2i32(k == Q) != 0 {
		goto r
	}
	Y = o
s:
	c = Y
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	ac = j
v:
	i = c
	t = ac
b:
	bm = m.G1
	if bm != 0 {
		goto w
	}
	u = 0
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	v = f
z:
	bU = m.G1
	if base.B2i32(bU == 0)&base.B2i32(v == 2) != 0 {
		K = i
		L = u
		an = v
		goto A
	}
	l = i
	J = u
	w = v
e:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	x = J
C:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	am = x
E:
	K = l
	L = am
	an = w
A:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	N = L
G:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	O = e
I:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
f:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	P = at
	e = au
	j = av
	f = aw
	goto k
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = C
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(D))) = y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	m.StepsLeft = b
	return 0
l:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	k = aD
	goto m
n:
	o = P
	goto o
p:
	switch j {
	case 0:
		i = o
		t = j
		goto b
	case 1:
		goto L
	default:
	}
	goto q
L:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	c = aG
	goto t
r:
	E = 0
	aI = m.G1
	if aI == 2 {
		goto M
	}
	h = j
	q = f
	R = E
	F = E
N:
	aR = m.G1
	if aR == 2 {
		goto O
	}
	G = E
P:
	aY = m.G1
	if aY == 0 {
		goto Q
	}
	r = R
R:
	a0 = m.G1
	S = 0
	if base.B2i32(a0 == S)|base.B2i32(G == S) != 0 {
		goto S
	}
	d = r
T:
	a3 = m.G1
	if a3 != 0 {
		goto U
	}
	H = base.B2i32(h <= 0)
V:
	a4 = m.G1
	if a4 == 0 {
		goto W
	}
X:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(G == 1) != 0 {
		goto Y
	}
Z:
	a7 = m.G1
	if a7 == 0 {
		goto aa
	}
c:
	a8 = m.G1
	if a8 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		y = o
		z = e
		A = j
		B = f
		C = 0
		goto a
	}
	Y = I
	goto s
M:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = aN
	q = aQ
	R = aO
	F = aP
	goto N
g:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = X
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = W
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	I = 0
	goto d
O:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	G = aX
	goto P
Q:
	aZ = *(*int32)(unsafe.Add(a, _consts[21]))
	r = aZ
	goto R
S:
	m.StepsLeft = b - 1
	a1 = Fn3964(m, r, h)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		V = r
		W = F
		X = 0
		goto g
	}
	d = a1
	goto T
U:
	H = F
	goto V
W:
	if H != 0 {
		goto c
	}
	if q == 0 {
		goto c
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3968(m, d, 0, h, q, d)
	a = m.M
	b = m.StepsLeft
	T = 1
	a6 = m.G1
	if a6 == T {
		V = d
		W = H
		X = T
		goto g
	}
	goto Z
aa:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U&-4161537 | h<<15
	I = d
	goto d
ab:
	I = d
	goto d
u:
	bk = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		l = c
		J = bk
		w = f
		goto e
	}
	bl = base.B2i32(c == 0)
	if c == 0 {
		i = c
		t = bl
		goto b
	}
	Z = c & 3
	if Z != 0 {
		i = c
		t = Z
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = base.B2i32(aa&31 == 20)
	if aa&31 == 20 {
		l = c
		J = ab
		w = f
		goto e
	}
	ac = ab
	goto v
w:
	u = t
	goto x
y:
	ad = 0
	bo = m.G1
	if bo == 2 {
		goto ac
	}
	g = i
ad:
	bv = m.G1
	if bv == 2 {
		goto ae
	}
	ae = ad
af:
	bC = m.G1
	if bC != 0 {
		goto ag
	}
	af = base.B2i32(g == 0)
ah:
	bD = m.G1
	if bD == 0 {
		goto ai
	}
aj:
	bF = m.G1
	ag = 0
	if base.B2i32(bF == ag)|base.B2i32(ae == ag) != 0 {
		goto ak
	}
	ah = g
al:
	ai = ah
am:
	bI = m.G1
	if bI == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = 1
	bT = m.G1
	if bT == al {
		y = i
		z = e
		A = u
		B = f
		C = al
		goto a
	}
	v = ak
	goto z
ac:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	g = bu
	goto ad
ao:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + aj
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = g
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + aj
	ak = 0
	goto h
ae:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ae = bB
	goto af
ag:
	af = ad
	goto ah
ai:
	if af != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if bE&31 == 5 {
		ai = g
		goto am
	}
i:
	goto aj
ak:
	m.StepsLeft = b - 1
	bG = Fn7625(m, g, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto ao
	}
	ah = bG
	goto al
an:
	ak = ai
	goto h
B:
	bW = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = bW
	goto C
D:
	m.StepsLeft = b - 1
	bY = Fn8773(m, x, l, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		y = l
		z = e
		A = x
		B = w
		C = 2
		goto a
	}
	am = bY
	goto E
F:
	b1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	N = base.B2i32(b1 != L)
	goto G
H:
	if N != 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	O = b3
	goto I
J:
	m.StepsLeft = b - 1
	b5 = Fn3984(m, O, K)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		y = K
		z = O
		A = N
		B = an
		C = 3
		goto a
	}
	goto f
K:
	m.StepsLeft = b
	return 2
}
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY, aZ, j int32
	var n, s, J, ad, ae, af, ag, a0, a1, a2, a3, a4, a5, a6, o, a7 int32
	var ah, ai, aj, a8, K, k, t, u, a9, ak, L, ba, bb, bc, bd, be int32
	var N, bf, bg, bh, p, al, am, bi, bj, bk, bl, bm, bn, bo, v, bp int32
	var bq, an, w, l, br, ao, ap, aq, ar, as, O, x, bs, at, bt, bu int32
	var P, bv, c, au, bw, y, bx, av, aw, ax, Q, by, bz, ay, bA, R int32
	var bB, h, z, bC, S, bD, bE, bF, az, A, bG, T, U, V, bH, bI int32
	var bJ, bK, bL, bM, W, bN, bO, bP, aA, bQ, d, bR, q, bS, bT, aB int32
	var bU, bV, bW, aC, aD, bX, X, bY, bZ, b0, b1, b2, B, b3, b4, b5 int32
	var b6, i, C, aE, Y, b7, b8, b9, ca, cb, cc, cd, Z, ce, cf, D int32
	var cg, aF, ch, ci, e, cj, aa, ck, cl, aG, cm, cn, aH, co, aI, aJ int32
	var aK, cp, cq, cr, cs, ct, cu, E, cv, cw, cx, ab, cy, aL, ac, cz int32
	var cA, cB, cC, aM, cD, F, G, H, I, cE, cF, cG, cH, cI, cJ, g int32
	var cK, cL, cM int32
	r = 0
	aN = m.G1
	if aN == 2 {
		goto j
	}
	j = l0
	n = l1
	s = l2
	J = l3
	ad = l4
	ae = r
	af = r
	ag = r
k:
	a0 = m.G1
	if a0 == 2 {
		goto l
	}
	o = r
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	K = ad
	k = ae
	t = af
	u = ag
o:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(o == ak) != 0 {
		goto p
	}
	d = K
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	q = t
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
u:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
b:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto w
	}
	aC = base.B2i32(s < 2)
x:
	if aC != 0 {
		goto y
	}
	aD = 1
z:
	if aD != 0 {
		goto A
	}
	ac = j
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
	aM = d
F:
	cD = m.G1
	if cD == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aS
	n = aZ
	s = aT
	J = aU
	ad = aV
	ae = aW
	af = aX
	ag = aY
	goto k
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = I
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 32
	m.StepsLeft = b
	return 0
l:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	o = a6
	goto m
n:
	ah = m.G0
	ai = ah - 16
	m.G0 = ai
	aj = n + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	K = ah
	k = ai
	t = aj
	u = a8
	goto o
p:
	L = 0
	ba = m.G1
	if ba == 2 {
		goto H
	}
	p = u
	al = L
	am = L
I:
	bi = m.G1
	if bi == 2 {
		goto J
	}
	v = L
K:
	bp = m.G1
	if bp == 0 {
		goto L
	}
	w = al
	l = am
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	O = p
	x = w
O:
	bs = m.G1
	at = 0
	if base.B2i32(bs == at)|base.B2i32(v == at) != 0 {
		goto P
	}
	P = O
Q:
	bv = m.G1
	if bv == 0 {
		A = P
		goto c
	}
	c = P
	au = x
R:
	bw = m.G1
	if bw != 0 {
		goto S
	}
	y = base.B2i32(c == 0)
T:
	bx = m.G1
	if bx == 0 {
		goto U
	}
	Q = y
V:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(v == 1) != 0 {
		goto W
	}
	R = c
X:
	bB = m.G1
	if bB == 0 {
		A = R
		goto c
	}
	h = R
	z = Q
d:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	S = z
Z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(v == 2) != 0 {
		goto aa
	}
	az = h
ab:
	A = az
c:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bQ = m.G1
	if bQ == 1 {
		F = j
		G = K
		H = t
		I = 0
		goto a
	}
	d = aA
	goto q
H:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	bg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	p = bf
	al = bh
	am = bg
	goto I
e:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = V
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(W))) = T
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = l
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	aA = 0
	goto h
J:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	v = bo
	goto K
L:
	bq = m.G0
	an = bq - 16
	m.G0 = an
	w = base.B2i32(p&1 == 0)
	l = an
	goto M
N:
	if w != 0 {
		c = p
		au = w
		goto R
	}
	ao = 1
	ap = p >> (uint(ao) % 32)
	aq = ap + ao
	ar = base.B2i32(ap == 1073741823)
	if ar != 0 {
		O = ar
		x = aq
		goto O
	}
	as = 1
	A = aq<<(uint(as)%32) | as
	goto c
P:
	m.StepsLeft = b - 1
	bt = Fn4195(m, x)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		T = O
		U = x
		V = 0
		goto e
	}
	P = bt
	goto Q
S:
	y = au
	goto T
U:
	if y != 0 {
		h = c
		z = y
		goto d
	}
	av = c & 2
	if av != 0 {
		h = c
		z = av
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = base.B2i32(aw&31 != 10)
	if aw&31 != 10 {
		h = c
		z = ax
		goto d
	}
	Q = ax
	goto V
W:
	m.StepsLeft = b - 1
	bz = Fn4248(m, c, 3)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bA = m.G1
	if bA == ay {
		T = c
		U = Q
		V = ay
		goto e
	}
	R = bz
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 43
	S = l + 8
	goto Z
aa:
	m.StepsLeft = b - 1
	bE = Fn10209(m, 3556, 3, h, S)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		T = h
		U = S
		V = 2
		goto e
	}
	az = bE
	goto ab
ac:
	m.G0 = l + 16
	aA = A
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	q = base.B2i32(d == 0)
	goto s
t:
	if q != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5606(m, n, d)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bU = m.G1
	if bU == aB {
		F = j
		G = d
		H = q
		I = aB
		goto a
	}
	goto b
w:
	aC = n
	goto x
y:
	aD = bV
	goto z
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 2) != 0 {
		goto ad
	}
	aL = j
ae:
	ac = aL
	goto B
ad:
	X = 0
	bY = m.G1
	if bY == 2 {
		goto af
	}
	i = s
	C = J
	aE = X
	Y = X
ag:
	b7 = m.G1
	if b7 == 2 {
		goto ah
	}
	Z = X
ai:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
	D = aE
ak:
	cg = m.G1
	aF = 0
	if base.B2i32(cg == aF)|base.B2i32(Z == aF) != 0 {
		goto al
	}
	e = D
am:
	cj = m.G1
	if cj != 0 {
		goto an
	}
	aa = base.B2i32(i <= 0)
ao:
	ck = m.G1
	if ck == 0 {
		goto ap
	}
aq:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(Z == 1) != 0 {
		goto ar
	}
as:
	cn = m.G1
	if cn == 0 {
		goto at
	}
f:
	co = m.G1
	if co == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		F = j
		G = d
		H = q
		I = 2
		goto a
	}
	aL = ab
	goto ae
af:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = b3
	C = b6
	aE = b4
	Y = b5
	goto ag
i:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aK
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aJ
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	ab = 0
	goto g
ah:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Z = cd
	goto ai
aj:
	cf = *(*int32)(unsafe.Add(a, _consts[21]))
	D = cf
	goto ak
al:
	m.StepsLeft = b - 1
	ch = Fn3964(m, D, i)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aI = D
		aJ = Y
		aK = 0
		goto i
	}
	e = ch
	goto am
an:
	aa = Y
	goto ao
ap:
	if aa != 0 {
		goto f
	}
	if C == 0 {
		goto f
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3968(m, e, 0, i, C, e)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cm = m.G1
	if cm == aG {
		aI = e
		aJ = aa
		aK = aG
		goto i
	}
	goto as
at:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH&-4161537 | i<<15
	ab = e
	goto g
au:
	ab = e
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	goto D
E:
	m.StepsLeft = b - 1
	cB = Fn11035(m, 2, k)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		F = ac
		G = d
		H = q
		I = 3
		goto a
	}
	aM = cB
	goto F
G:
	m.G0 = k + 16
	m.StepsLeft = b
	return aM
}
func Fn5038(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aa, ab, ac, ad, ae, q, af, ag, ah, ai, c, K, L, e, aj int32
	var ak, al, am, an, ao, ap, i, aq, ar, A, d, f, as, N, O, P int32
	var r, s, at, Q, au, av, g, aw, ax, j, k, ay, az, R, aA, t int32
	var aB, aC, aD, h, l, n, aE, S, aF, aG, aH, aI, aJ, B, aK, aL int32
	var aM, o, C, T, aN, aO, aP, aQ, aR, aS, aT, D, aU, aV, u, U int32
	var aW, V, W, aX, aY, aZ, a0, E, a1, X, a2, a3, Y, Z, a4, a5 int32
	var a6, a7, a8, a9, F, ba, bb, bc, bd, be, G, H, I, bf, bg, bh int32
	var J, bi, bj, bk, v, w, x, y, bl, bm, bn, bo, bp, bq, z, br int32
	var bs, bt int32
	p = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	c = l0
	K = p
	L = p
	e = p
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	i = p
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	d = K
	f = L
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	r = c
	s = f
l:
	at = m.G1
	Q = 0
	if base.B2i32(at == Q)|base.B2i32(i == Q) != 0 {
		goto m
	}
	g = r
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	j = s
	k = e
p:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	t = g
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	h = t
	l = j
	n = k
b:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	G = h
	H = l
	I = n
c:
	bf = m.G1
	if bf == 0 {
		goto w
	}
	J = G
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	bk = m.G1
	if bk == 0 {
		goto A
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
	q = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = af
	K = ai
	L = ag
	e = ah
	goto f
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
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
	i = ap
	goto h
i:
	ar = m.G0
	A = ar - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	d = A
	f = base.B2i32(c&255 == 14)
	goto j
k:
	if f == 0 {
		goto B
	}
	P = f
C:
	r = d + 12
	s = P
	goto l
B:
	if c == 0 {
		h = c
		l = f
		n = e
		goto b
	}
	if c&3 != 0 {
		h = c
		l = f
		n = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = base.B2i32(N&31 != 20)
	if N&31 != 20 {
		h = c
		l = O
		n = e
		goto b
	}
	P = O
	goto C
m:
	m.StepsLeft = b - 1
	au = Fn9969(m, r)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = r
		w = s
		x = e
		y = 0
		goto a
	}
	g = au
	goto n
o:
	if g == 0 {
		G = g
		H = s
		I = e
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[25]))
	j = ax
	k = d + 8
	goto p
q:
	m.StepsLeft = b - 1
	az = Fn9383(m, j, g, k)
	a = m.M
	b = m.StepsLeft
	R = 1
	aA = m.G1
	if aA == R {
		v = g
		w = j
		x = k
		y = R
		goto a
	}
	t = az
	goto r
s:
	aC = base.B2i32(t == 0)
	if t == 0 {
		G = aC
		H = j
		I = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return aD
t:
	S = 0
	aF = m.G1
	if aF == 2 {
		goto D
	}
	o = h
	C = 20
	T = S
E:
	aN = m.G1
	if aN == 2 {
		goto F
	}
	D = S
G:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto H
	}
	u = base.B2i32(o != 10)
I:
	if u != 0 {
		goto J
	}
	U = 1
K:
	if U != 0 {
		goto L
	}
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
	E = u
O:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(D == 1) != 0 {
		goto P
	}
Q:
	a3 = m.G1
	if a3 == 0 {
		goto R
	}
S:
	bd = m.G1
	if bd == 1 {
		v = h
		w = l
		x = n
		y = 2
		goto a
	}
	goto u
D:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	aL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	o = aK
	C = aL
	T = aM
	goto E
d:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Y
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	goto S
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	D = aT
	goto G
H:
	u = T
	goto I
J:
	U = aU
	goto K
L:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(D == V) != 0 {
		goto T
	}
U:
	aY = m.G1
	if aY == 0 {
		goto V
	}
	goto M
T:
	W = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, W)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		Y = u
		Z = W
		goto d
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	a0 = Fn5080(m, o)
	a = m.M
	b = m.StepsLeft
	E = a0
	goto O
P:
	m.StepsLeft = b - 1
	Fn5079(m, o, E, C)
	a = m.M
	b = m.StepsLeft
	X = 1
	a2 = m.G1
	if a2 == X {
		Y = E
		Z = X
		goto d
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	J = bh
	goto x
y:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25386519, d)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		v = J
		w = H
		x = I
		y = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5085(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, y, z, ac, ad, aV int32
	var aW, aX, aY, aZ, a0, a1, c, a2, a3, A, ae, a4, B, af, a5, h int32
	var C, a6, ag, D, a7, a8, a9, ba, bb, E, bc, bd, be, j, ah, ai int32
	var bf, bg, bh, bi, bj, bk, bl, aj, bm, bn, bo, F, G, bp, ak, al int32
	var bq, br, am, bs, bt, bu, bv, bw, bx, by, H, bz, bA, bB, an, bC int32
	var q, bD, k, bE, bF, ao, bG, I, bH, J, bI, bJ, bK, bL, bM, K int32
	var bN, bO, bP, l, ap, aq, bQ, bR, bS, bT, bU, bV, bW, ar, bX, bY int32
	var bZ, L, N, b0, as, at, b1, b2, au, b3, b4, b5, b6, b7, b8, b9 int32
	var O, ca, cb, cc, av, cd, r, ce, n, cf, cg, ch, P, ci, Q, cj int32
	var ck, cl, cm, cn, R, co, cp, cq, o, aw, ax, cr, cs, ct, cu, cv int32
	var cw, cx, ay, cy, cz, cA, S, T, cB, az, aA, cC, cD, aB, cE, cF int32
	var cG, cH, cI, cJ, cK, U, cL, cM, cN, aC, cO, s, cP, t, cQ, cR int32
	var cS, cT, V, cU, cV, cW, cX, cY, W, cZ, c0, c1, d, aD, aE, c2 int32
	var c3, c4, c5, c6, c7, c8, X, c9, da, aF, Y, u, db, dc, v, dd int32
	var aG, de, df, Z, dg, dh, w, di, aH, dj, dk, aa, dl, aI, aJ, aK int32
	var aL, dm, dn, do, dp, dq, dr, ab, ds, dt, du, dv, dw, e, f, g int32
	var dx, dy, dz, dA, dB, dC, x, dD, dE, dF int32
	_ = cR
	i = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	y = i
	z = i
	ac = i
	ad = i
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	c = i
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	h = ac
	C = ad
m:
	a6 = m.G1
	ag = 0
	if base.B2i32(a6 == ag)|base.B2i32(c == ag) != 0 {
		goto n
	}
	q = y
o:
	bD = m.G1
	if bD != 0 {
		goto p
	}
	k = h + 12
q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(c == 1) != 0 {
		goto r
	}
	I = q
s:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(c == 2) != 0 {
		goto t
	}
	r = I
u:
	ce = m.G1
	if ce != 0 {
		goto v
	}
	n = h + 12
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(c == 3) != 0 {
		goto x
	}
	P = r
y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(c == 4) != 0 {
		goto z
	}
	s = P
A:
	cP = m.G1
	if cP != 0 {
		goto B
	}
	t = h + 12
C:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 5) != 0 {
		goto D
	}
E:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(c == 6) != 0 {
		goto F
	}
G:
	dw = m.G1
	if dw == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	y = aU
	z = aR
	ac = aS
	ad = aT
	goto i
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = g
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = C
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	m.StepsLeft = b
	return
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	c = a1
	goto k
l:
	a3 = m.G0
	A = 16
	ae = a3 - A
	m.G0 = ae
	a4 = m.G0
	B = a4 - A
	m.G0 = B
	m.StepsLeft = b - 1
	af = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = af
	a5 = *(*int32)(unsafe.Add(a, uint32(af+76)))
	m.G0 = B + A
	h = ae
	C = a5
	goto m
n:
	D = 0
	a7 = m.G1
	if a7 == 2 {
		goto J
	}
	j = 25183770
	ah = D
	ai = D
K:
	bf = m.G1
	if bf == 2 {
		goto L
	}
	aj = D
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	F = ah
	G = ai
O:
	bp = m.G1
	ak = 0
	if base.B2i32(bp == ak)|base.B2i32(aj == ak) != 0 {
		goto P
	}
	am = j
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = m.G1
	if bC == 1 {
		e = y
		f = z
		g = 0
		goto a
	}
	q = an
	goto o
J:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	be = *(*int32)(unsafe.Add(a, uint32(E)+8))
	j = bc
	ah = be
	ai = bd
	goto K
S:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = al
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	an = 0
	goto b
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	aj = bl
	goto M
N:
	m.StepsLeft = b - 1
	bn = Fn12676(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	F = bn
	G = bo
	goto O
P:
	al = 0
	m.StepsLeft = b - 1
	bq = Fn9945(m, j, F, G, al)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto S
	}
	am = bq
	goto Q
R:
	an = am
	goto b
p:
	k = z
	goto q
r:
	m.StepsLeft = b - 1
	bF = Fn5252(m, 2499, q, k)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bG = m.G1
	if bG == ao {
		e = q
		f = k
		g = ao
		goto a
	}
	I = bF
	goto s
t:
	J = 0
	bI = m.G1
	if bI == 2 {
		goto T
	}
	l = 25236694
	ap = J
	aq = J
U:
	bQ = m.G1
	if bQ == 2 {
		goto V
	}
	ar = J
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
	L = ap
	N = aq
Y:
	b0 = m.G1
	as = 0
	if base.B2i32(b0 == as)|base.B2i32(ar == as) != 0 {
		goto Z
	}
	au = l
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		e = I
		f = k
		g = 2
		goto a
	}
	r = av
	goto u
T:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+8))
	l = bN
	ap = bP
	aq = bO
	goto U
ac:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = at
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	av = 0
	goto c
V:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ar = bW
	goto W
X:
	m.StepsLeft = b - 1
	bY = Fn12676(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bZ = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	L = bY
	N = bZ
	goto Y
Z:
	at = 0
	m.StepsLeft = b - 1
	b1 = Fn9945(m, l, L, N, at)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ac
	}
	au = b1
	goto aa
ab:
	av = au
	goto c
v:
	n = k
	goto w
x:
	m.StepsLeft = b - 1
	cg = Fn5252(m, 2499, r, n)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		e = r
		f = n
		g = 3
		goto a
	}
	P = cg
	goto y
z:
	Q = 0
	cj = m.G1
	if cj == 2 {
		goto ad
	}
	o = 25176026
	aw = Q
	ax = Q
ae:
	cr = m.G1
	if cr == 2 {
		goto af
	}
	ay = Q
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	S = aw
	T = ax
ai:
	cB = m.G1
	az = 0
	if base.B2i32(cB == az)|base.B2i32(ay == az) != 0 {
		goto aj
	}
	aB = o
ak:
	cE = m.G1
	if cE == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		e = P
		f = n
		g = 4
		goto a
	}
	s = aC
	goto A
ad:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 12
	cn = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(R)))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	o = co
	aw = cq
	ax = cp
	goto ae
am:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aA
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(U))) = o
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	aC = 0
	goto d
af:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ay = cx
	goto ag
ah:
	m.StepsLeft = b - 1
	cz = Fn12676(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cA = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	S = cz
	T = cA
	goto ai
aj:
	aA = 0
	m.StepsLeft = b - 1
	cC = Fn9945(m, o, S, T, aA)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto am
	}
	aB = cC
	goto ak
al:
	aC = aB
	goto d
B:
	t = n
	goto C
D:
	m.StepsLeft = b - 1
	cR = Fn5252(m, 2499, s, t)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		e = s
		f = t
		g = 5
		goto a
	}
	goto E
F:
	V = 0
	cU = m.G1
	if cU == 2 {
		goto an
	}
	d = C
	aD = V
	aE = V
ao:
	c2 = m.G1
	if c2 == 2 {
		goto ap
	}
	X = V
aq:
	c9 = m.G1
	if c9 == 0 {
		goto ar
	}
	Y = aD
	u = aE
as:
	db = m.G1
	if db == 0 {
		goto at
	}
	v = Y
au:
	dd = m.G1
	aG = 0
	if base.B2i32(dd == aG)|base.B2i32(X == aG) != 0 {
		goto av
	}
	Z = v
aw:
	dg = m.G1
	if dg == 0 {
		goto ax
	}
	w = d
ay:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(X == 1) != 0 {
		goto az
	}
aA:
	dk = m.G1
	if dk == 0 {
		goto aB
	}
	aa = w
e:
	dl = m.G1
	if dl == 0 {
		goto aC
	}
f:
	dv = m.G1
	if dv == 1 {
		e = s
		f = t
		g = 6
		goto a
	}
	goto G
an:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 12
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)))
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d = cZ
	aD = c1
	aE = c0
	goto ao
g:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aL
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = u
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	goto f
ap:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	X = c8
	goto aq
ar:
	da = m.G0
	aF = da - 16
	m.G0 = aF
	Y = base.B2i32(d == 2)
	u = aF
	goto as
at:
	if Y != 0 {
		aa = d
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, _consts[26]))
	v = dc
	goto au
av:
	m.StepsLeft = b - 1
	de = Fn7598(m, d, v)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		aJ = d
		aK = v
		aL = 0
		goto g
	}
	Z = de
	goto aw
ax:
	if Z != 0 {
		aa = d
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, _consts[16]))
	w = dh
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5036(m, w, 25377127, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	dj = m.G1
	if dj == aH {
		aJ = w
		aK = Z
		aL = aH
		goto g
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	aI = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI+76))) = aa
	m.G0 = u + 16
	goto f
H:
	m.G0 = h + 16
	goto I
}
func Fn5095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, S, T, U, V, W, e, X, Y, Z, aa, ab, ac, o, d, f int32
	var g, x, y, ad, ae, af, ag, ah, ai, aj, j, ak, H, z, al, am int32
	var an, ao, ap, k, aq, ar, as, at, au, A, B, p, I, J, av, aw int32
	var ax, ay, az, aA, aB, K, aC, aD, C, L, aE, aF, aG, D, E, aH int32
	var N, aI, aJ, O, aK, aL, aM, aN, aO, aP, aQ, l, aR, aS, aT, P int32
	var aU, c, aV, Q, aW, aX, F, h, n, aY, aZ, R, a0, a1, q, a2 int32
	var a3, a4, a5, G, a6, a7, a8, a9, r, s, t, u, v, ba, bb, bc int32
	var bd, be, bf, i, bg, bh, bi int32
	w = 0
	S = m.G1
	if S == 2 {
		goto f
	}
	o = l0
	d = l1
	f = l2
	g = l3
	x = w
	y = w
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	j = w
i:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(j == H) != 0 {
		goto j
	}
	c = x
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	h = o
	n = y
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	q = d
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
t:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
c:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	G = h
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
y:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
d:
	a9 = m.G1
	if a9 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = X
	d = ac
	f = Y
	g = Z
	x = aa
	y = ab
	goto g
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = v
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 24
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
	j = aj
	goto i
j:
	z = 0
	al = m.G1
	if al == 2 {
		goto B
	}
	A = o
	B = 12
	p = 27748416
	I = z
	J = z
C:
	av = m.G1
	if av == 2 {
		goto D
	}
	K = z
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	D = I
	E = J
G:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(K == N) != 0 {
		goto H
	}
	O = p
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aU = m.G1
	if aU == 1 {
		r = o
		s = d
		t = x
		u = y
		v = 0
		goto a
	}
	c = P
	goto k
B:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = aq
	B = ar
	p = as
	I = au
	J = at
	goto C
K:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	P = 0
	goto e
D:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	K = aB
	goto E
F:
	aD = m.G0
	C = aD - 16
	m.G0 = C
	m.StepsLeft = b - 1
	L = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = L
	aE = *(*int32)(unsafe.Add(a, uint32(L+28)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+328)))
	D = aG
	E = C
	goto G
H:
	m.StepsLeft = b - 1
	aI = Fn5613(m, D, A, B, p)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto K
	}
	O = aI
	goto I
J:
	m.G0 = E + 16
	P = O
	goto e
l:
	Q = c + 20
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aW&1 == 0 {
		goto L
	}
	F = Q
M:
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	h = F
	n = base.B2i32(d == 0)
	goto m
L:
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	F = aX
	goto M
n:
	if n != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5606(m, c, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	a0 = m.G1
	if a0 == R {
		r = h
		s = d
		t = c
		u = n
		v = R
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = f
	q = base.B2i32(f == 0)
	goto r
s:
	if q != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn5606(m, c, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		r = h
		s = q
		t = c
		u = n
		v = 2
		goto a
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = g
	G = base.B2i32(g == 0)
	goto w
x:
	if G != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn5606(m, c, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		r = G
		s = q
		t = c
		u = n
		v = 3
		goto a
	}
	goto d
A:
	m.StepsLeft = b
	return c
}
func Fn5336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, bf, bg, bh, bi, bj, bk, j, bl, bm, bn, bo, bp, bq, br, d int32
	var bs, at, bt, u, bu, bv, v, bw, au, N, bx, by, bz, bA, bB, O int32
	var bC, bD, bE, c, av, aw, bF, bG, bH, bI, bJ, bK, bL, k, bM, bN int32
	var ax, w, i, bO, bP, bQ, l, bR, ay, bS, az, bT, bU, P, bV, n int32
	var bW, aA, bX, aB, bY, Q, bZ, x, b0, b1, b2, aC, b3, b4, aD, y int32
	var aE, b5, b6, b7, aF, b8, z, A, B, b9, ca, cb, cc, cd, ce, R int32
	var cf, cg, ch, aG, ci, S, cj, T, ck, o, cl, cm, cn, co, cp, cq int32
	var cr, e, cs, ct, cu, cv, cw, cx, cy, cz, aH, cA, cB, aI, U, cC int32
	var V, aJ, W, X, cD, aK, cE, aL, p, cF, cG, cH, cI, cJ, aM, cK int32
	var cL, cM, cN, cO, Y, aN, cP, q, cQ, aO, cR, r, cS, cT, cU, cV int32
	var cW, cX, cY, f, cZ, c0, c1, c2, c3, c4, c5, c6, aP, c7, c8, aQ int32
	var Z, c9, aa, aR, ab, ac, da, aS, db, aT, s, dc, dd, de, df, dg int32
	var aU, dh, di, dj, dk, dl, ad, dm, C, dn, D, do, E, dp, dq, dr int32
	var ds, dt, F, du, dv, dw, dx, G, ae, af, ag, dy, dz, dA, dB, dC int32
	var dD, dE, ah, dF, dG, H, dH, aV, aW, dI, dJ, t, dK, dL, dM, dN int32
	var ai, aj, ak, dO, dP, aX, dQ, aY, dR, aZ, a0, a1, a2, a3, dS, dT int32
	var dU, dV, dW, dX, I, dY, dZ, d0, a4, d1, a5, J, d2, a6, d3, d4 int32
	var al, d5, K, d6, a7, d7, d8, d9, ea, eb, am, ec, ed, ee, L, an int32
	var ao, ef, eg, eh, ei, ej, ek, el, ap, em, a8, en, eo, aq, ep, a9 int32
	var eq, er, ba, bb, es, et, eu, ev, ew, ex, ar, ey, ez, eA, eB, eC int32
	var bc, eD, eE, as, eF, eG, eH, g, h, eI, eJ, eK, eL, eM, bd, eN int32
	var eO, eP, eQ, eR int32
	be = m.G1
	if be == 2 {
		goto l
	}
	j = l0
m:
	bl = m.G1
	if bl == 2 {
		goto n
	}
	d = 0
o:
	bs = m.G1
	if bs != 0 {
		goto p
	}
	at = base.B2i32(2 <= uint32(j))
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	u = j
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	v = u
u:
	bw = m.G1
	au = 0
	if base.B2i32(bw == au)|base.B2i32(d == au) != 0 {
		goto v
	}
	S = v
w:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	T = S
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	q = T
A:
	cQ = m.G1
	if q != 0 {
		goto B
	}
	aO = 1
C:
	if aO != 0 {
		goto D
	}
	D = q
E:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	a5 = D
G:
	J = a5
H:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
	al = J
J:
	d5 = m.G1
	if d5 == 0 {
		goto K
	}
	K = al
L:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	eC = m.G1
	if eC == 0 {
		goto O
	}
	bc = K
P:
	eD = m.G1
	if eD == 0 {
		goto Q
	}
	as = bc
R:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
T:
	eH = m.G1
	if eH == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto m
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = h
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + bd
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = g
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + bd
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
	d = br
	goto o
p:
	at = l2
	goto q
r:
	if at != 0 {
		K = j
		goto L
	}
	u = base.B2i32(j != 1)
	goto s
t:
	if u != 0 {
		T = u
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = bv
	goto u
v:
	N = 0
	bx = m.G1
	if bx == 2 {
		goto V
	}
	c = v
	av = N
	aw = N
W:
	bF = m.G1
	if bF == 2 {
		goto X
	}
	k = N
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	w = av
	i = aw
aa:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
	l = w
ac:
	bR = m.G1
	if l != 0 {
		goto ad
	}
	ay = 1
ae:
	if ay != 0 {
		goto af
	}
	n = l
ag:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto ah
	}
	Q = c
ai:
	bZ = m.G1
	if bZ == 0 {
		goto aj
	}
	x = Q
ak:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 2) != 0 {
		goto al
	}
	aC = x
am:
	b3 = m.G1
	if b3 == 0 {
		goto an
	}
	aD = aC
ao:
	y = aD
	aE = n
ap:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(k == 3) != 0 {
		goto aq
	}
	aF = y
ar:
	b8 = m.G1
	if b8 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ci = m.G1
	if ci == 1 {
		g = v
		h = 0
		goto a
	}
	S = aG
	goto w
V:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 12
	bB = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	bD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c = bC
	av = bE
	aw = bD
	goto W
b:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = B
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(R))) = z
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	aG = 0
	goto g
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	k = bL
	goto Y
Z:
	bN = m.G0
	ax = bN - 16
	m.G0 = ax
	w = base.B2i32(c == 0)
	i = ax
	goto aa
ab:
	if w != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP&31 == 5 {
		y = c
		aE = w
		goto ap
	}
h:
	bQ = *(*int32)(unsafe.Add(a, _consts[27]))
	l = bQ
	goto ac
ad:
	ay = bR
	goto ae
af:
	bS = m.G1
	az = 0
	if base.B2i32(bS == az)|base.B2i32(k == az) != 0 {
		goto at
	}
	P = l
au:
	bV = m.G1
	if bV == 0 {
		goto av
	}
aw:
	n = P
	goto ag
at:
	m.StepsLeft = b - 1
	bT = Fn9946(m, 25246307, 7)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		z = c
		A = l
		B = 0
		goto b
	}
	P = bT
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[27])) = P
	goto aw
ah:
	aA = 0
	m.StepsLeft = b - 1
	bX = Fn11015(m, c, n, aA, aA, c)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bY = m.G1
	if bY == aB {
		z = c
		A = n
		B = aB
		goto b
	}
	Q = bX
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	x = i + 12
	goto ak
al:
	m.StepsLeft = b - 1
	b1 = Fn9568(m, x)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		z = x
		A = n
		B = 2
		goto b
	}
	aC = b1
	goto am
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = b4
	goto ao
aq:
	m.StepsLeft = b - 1
	b6 = Fn5397(m, y)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		z = y
		A = aE
		B = 3
		goto b
	}
	aF = b6
	goto ar
as:
	m.G0 = i + 16
	aG = aF
	goto g
x:
	J = S
	goto H
z:
	o = 0
	cl = m.G1
	if cl == 2 {
		goto ax
	}
	e = 25320173
ay:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto az
	}
	aH = o
aA:
	if base.B2i32(cs == 0)|base.B2i32(aH == 0) != 0 {
		goto aB
	}
aC:
	cB = m.G1
	if cB == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	cP = m.G1
	if cP == aN {
		g = T
		h = aN
		goto a
	}
	q = Y
	goto A
ax:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	e = cr
	goto ay
aE:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + aM
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = e
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aM
	Y = 0
	goto e
az:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aH = cz
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn12505(m)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aE
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	aI = Fn12668(m, e, 61)
	a = m.M
	b = m.StepsLeft
	if e == aI {
		goto aF
	}
	U = aI - e
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(U+e))))
	if cC != 0 {
		p = o
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[28]))
	if V == 0 {
		p = o
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if aJ == 0 {
		p = o
		goto c
	}
	W = aJ
	X = V + 4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cD = Fn12678(m, e, W, U)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto aH
	}
aI:
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	if aL != 0 {
		W = aL
		X = X + 4
		goto aG
	}
	p = o
c:
	Y = p
	goto e
aF:
	Y = 0
	goto e
aJ:
	p = aK + 1
	goto c
aH:
	aK = W + U
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cE == 61 {
		goto aJ
	}
	goto aI
B:
	aO = cQ
	goto C
D:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 2) != 0 {
		goto aK
	}
	C = q
aL:
	dn = m.G1
	if dn|C == 0 {
		bc = C
		goto P
	}
	D = C
	goto E
aK:
	r = 0
	cS = m.G1
	if cS == 2 {
		goto aM
	}
	f = 25311105
aN:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto aO
	}
	aP = r
aP:
	if base.B2i32(cZ == 0)|base.B2i32(aP == 0) != 0 {
		goto aQ
	}
aR:
	c8 = m.G1
	if c8 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dm = m.G1
	if dm == 1 {
		g = q
		h = 2
		goto a
	}
	C = ad
	goto aL
aM:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	f = cY
	goto aN
aT:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + aU
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = f
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + aU
	ad = 0
	goto f
aO:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aP = c6
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn12505(m)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aT
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	aQ = Fn12668(m, f, 61)
	a = m.M
	b = m.StepsLeft
	if f == aQ {
		goto aU
	}
	Z = aQ - f
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+f))))
	if c9 != 0 {
		s = r
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[28]))
	if aa == 0 {
		s = r
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aR == 0 {
		s = r
		goto d
	}
	ab = aR
	ac = aa + 4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	da = Fn12678(m, f, ab, Z)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto aW
	}
aX:
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aT != 0 {
		ab = aT
		ac = ac + 4
		goto aV
	}
	s = r
d:
	ad = s
	goto f
aU:
	ad = 0
	goto f
aY:
	s = aS + 1
	goto d
aW:
	aS = ab + Z
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if db == 61 {
		goto aY
	}
	goto aX
F:
	E = 0
	dp = m.G1
	if dp == 2 {
		goto aZ
	}
	G = D
	ae = E
	af = E
	ag = E
a0:
	dy = m.G1
	if dy == 2 {
		goto a1
	}
	ah = E
a2:
	dF = m.G1
	if dF == 0 {
		goto a3
	}
	H = G
a4:
	dH = m.G1
	aV = 0
	if base.B2i32(dH == aV)|base.B2i32(ah == aV) != 0 {
		goto a5
	}
a6:
	dJ = m.G1
	if dJ == 0 {
		goto a7
	}
	t = H
a8:
	dK = m.G1
	if dK == 0 {
		goto a9
	}
	ai = ae
	aj = af
	ak = ag
ba:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ah == 1) != 0 {
		goto bb
	}
	aY = t
bc:
	dR = m.G1
	if dR == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d1 = m.G1
	if d1 == 1 {
		g = D
		h = 3
		goto a
	}
	a5 = a4
	goto G
aZ:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = du
	ae = dx
	af = dv
	ag = dw
	goto a0
j:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = a3
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	a4 = 0
	goto i
a1:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ah = dE
	goto a2
a3:
	if G != 0 {
		t = G
		goto a8
	}
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	H = dG
	goto a4
a5:
	aW = 0
	m.StepsLeft = b - 1
	Fn5036(m, H, 25235067, aW)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		aZ = H
		a0 = ae
		a1 = af
		a2 = ag
		a3 = aW
		goto j
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	dL = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	dM = Fn12676(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dN = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	ai = dM
	aj = dN
	ak = dL
	goto ba
bb:
	m.StepsLeft = b - 1
	dP = Fn9473(m, ak, t, ai, aj)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dQ = m.G1
	if dQ == aX {
		aZ = t
		a0 = ai
		a1 = aj
		a2 = ak
		a3 = aX
		goto j
	}
	aY = dP
	goto bc
bd:
	a4 = aY
	goto i
I:
	a6 = 1
	m.StepsLeft = b - 1
	d3 = Fn5351(m, J, a6)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == a6 {
		g = J
		h = 4
		goto a
	}
	al = d3
	goto J
K:
	m.StepsLeft = b
	return al
M:
	a7 = 0
	d7 = m.G1
	if d7 == 2 {
		goto be
	}
	L = K
	an = a7
	ao = 1
bf:
	ef = m.G1
	if ef == 2 {
		goto bg
	}
	ap = a7
bh:
	em = m.G1
	a8 = 0
	if base.B2i32(em == a8)|base.B2i32(ap == a8) != 0 {
		goto bi
	}
	aq = L
bj:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(ap == 1) != 0 {
		goto bk
	}
bl:
	er = m.G1
	if er == 0 {
		goto bm
	}
bn:
	eB = m.G1
	if eB == 1 {
		g = K
		h = 5
		goto a
	}
	goto N
be:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(am)))
	ed = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(am)+8))
	L = ec
	an = ed
	ao = ee
	goto bf
k:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bb
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ao
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	goto bn
bg:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	ap = el
	goto bh
bi:
	m.StepsLeft = b - 1
	en = Fn10800(m, L, an, ao)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		ba = L
		bb = 0
		goto k
	}
	aq = en
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5210(m, aq)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	eq = m.G1
	if eq == a9 {
		ba = aq
		bb = a9
		goto k
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	as = eE
	goto R
S:
	m.StepsLeft = b - 1
	Fn5036(m, as, 25184786, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = as
		h = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, aQ, aR, aS, aT, aU, p, aV, aW, aX, ag, h, ah, aY, aZ, a0 int32
	var a1, a2, a3, a4, j, a5, a6, q, c, r, a7, ai, a8, a9, L, ba int32
	var s, bb, t, aj, bc, bd, ak, be, bf, bg, bh, bi, N, bj, al, bk int32
	var bl, bm, bn, bo, bp, bq, am, br, an, bs, u, bt, ao, ap, bu, bv int32
	var e, bw, aq, ar, as, bx, at, by, bz, bA, bB, bC, bD, bE, O, bF int32
	var bG, bH, P, au, bI, av, Q, bJ, v, bK, bL, w, bM, R, bN, bO int32
	var bP, bQ, bR, S, bS, bT, bU, d, aw, ax, bV, bW, bX, bY, bZ, b0 int32
	var b1, k, b2, b3, ay, x, i, b4, b5, b6, l, b7, az, b8, aA, b9 int32
	var ca, T, cb, n, cc, aB, cd, aC, ce, U, cf, y, cg, ch, ci, aD int32
	var cj, ck, aE, z, aF, cl, cm, cn, aG, co, A, B, C, cp, cq, cr int32
	var cs, ct, cu, V, cv, cw, cx, aH, cy, W, cz, aI, cA, X, cB, cC int32
	var cD, cE, cF, cG, Y, cH, cI, cJ, D, Z, aa, cK, cL, cM, cN, cO int32
	var cP, cQ, ab, cR, aJ, cS, cT, ac, cU, aK, cV, cW, aL, aM, cX, cY int32
	var cZ, c0, c1, c2, ad, c3, c4, c5, c6, c7, E, F, G, H, c8, c9 int32
	var da, db, dc, dd, I, de, df, dg int32
	var dh, J, aN, o, di, dj, g, aO, aP, f, ae, K int64
	af = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	ag = l0
	h = l1
	ah = af
	J = 0
h:
	aY = m.G1
	if aY == 2 {
		goto i
	}
	j = af
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	c = ag
	r = ah
l:
	a7 = m.G1
	ai = 0
	if base.B2i32(a7 == ai)|base.B2i32(j == ai) != 0 {
		goto m
	}
	L = r
n:
	ba = m.G1
	if ba != 0 {
		goto o
	}
	s = base.B2i32(L < 0)
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	t = h
	o = J
r:
	aj = 1
	bc = m.G1
	if bc|t == 0 {
		Q = base.I32_wrap_i64(o)<<(uint(aj)%32) | aj
		goto s
	}
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	av = t
u:
	Q = av
s:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	v = Q
	ae = o
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	w = s
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	W = v
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	X = c
C:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ag = aV
	h = aX
	ah = aW
	J = dh
	goto h
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = H
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = K
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = b
	return 0
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	j = a4
	goto j
k:
	a6 = m.G0
	q = a6 - 160
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = h
	c = q
	r = q + 8
	goto l
m:
	m.StepsLeft = b - 1
	a8 = Fn5404(m, h, r)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		E = c
		F = h
		G = r
		K = J
		H = 0
		goto a
	}
	L = a8
	goto n
o:
	s = L
	goto p
q:
	if s != 0 {
		v = h
		ae = J
		goto w
	}
	aN = *(*int64)(unsafe.Add(a, uint32(c)+56))
	t = base.B2i32(2147483647 < uint64(aN+1073741824))
	o = aN
	goto r
t:
	ak = 0
	be = m.G1
	if be == 2 {
		goto G
	}
	g = o
	al = ak
	aO = 0
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	am = ak
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	u = al
	f = aO
L:
	bt = m.G1
	ao = 0
	if base.B2i32(bt == ao)|base.B2i32(am == ao) != 0 {
		goto M
	}
	e = u
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = 1
	bI = m.G1
	if bI == au {
		E = c
		F = t
		G = s
		K = o
		H = au
		goto a
	}
	av = P
	goto u
G:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bi)))
	di = *(*int64)(unsafe.Add(a, uint32(N)))
	dj = *(*int64)(unsafe.Add(a, uint32(N)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(N)+8))
	g = di
	al = bj
	aO = dj
	goto H
P:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(O))) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = f
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	P = 0
	goto c
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	am = bq
	goto J
K:
	if !(uint64(g+1073741824) <= 2147483647) {
		aP = g >> 63
		bs = *(*int32)(unsafe.Add(a, _consts[17]))
		u = bs
		f = aP ^ g - aP
		goto L
	}
	an = 1
	P = base.I32_wrap_i64(g)<<(uint(an)%32) | an
	goto c
M:
	ap = 1
	m.StepsLeft = b - 1
	bu = Fn4174(m, u, 2, ap)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == ap {
		goto P
	}
	e = bu
	goto N
O:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq&16384 != 0 {
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = f
	if 4294967296 <= uint64(f) {
		goto R
	}
	at = base.B2i32(base.I32_wrap_i64(f) != 0)
S:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = at
T:
	if g < 0 {
		goto U
	}
V:
	P = e
	goto c
Q:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto W
	}
	ar = 0
X:
	if 4294967296 <= uint64(f) {
		goto Y
	}
	as = ar
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = aq&-16744449 | as
	goto T
W:
	ar = 32768
	goto X
Y:
	as = 65536
	goto Z
R:
	at = 2
	goto S
U:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = by & -8193
	goto V
v:
	m.G0 = c + 160
	m.StepsLeft = b
	return Q
x:
	bL = *(*int32)(unsafe.Add(a, _consts[29]))
	w = bL
	goto y
z:
	R = 0
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	d = v
	aw = R
	ax = R
ab:
	bV = m.G1
	if bV == 2 {
		goto ac
	}
	k = R
ad:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	x = aw
	i = ax
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	l = x
ah:
	b7 = m.G1
	if l != 0 {
		goto ai
	}
	az = 1
aj:
	if az != 0 {
		goto ak
	}
	n = l
al:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(k == 1) != 0 {
		goto am
	}
	U = d
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	y = U
ap:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(k == 2) != 0 {
		goto aq
	}
	aD = y
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
	aE = aD
at:
	z = aE
	aF = n
au:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 3) != 0 {
		goto av
	}
	aG = z
aw:
	co = m.G1
	if co == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cy = m.G1
	if cy == 1 {
		E = c
		F = v
		G = w
		K = ae
		H = 2
		goto a
	}
	W = aH
	goto A
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d = bS
	aw = bU
	ax = bT
	goto ab
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = C
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(V))) = A
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aH = 0
	goto d
ac:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	k = b1
	goto ad
ae:
	b3 = m.G0
	ay = b3 - 16
	m.G0 = ay
	x = base.B2i32(d == 0)
	i = ay
	goto af
ag:
	if x != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b5&31 == 5 {
		z = d
		aF = x
		goto au
	}
e:
	b6 = *(*int32)(unsafe.Add(a, _consts[27]))
	l = b6
	goto ah
ai:
	az = b7
	goto aj
ak:
	b8 = m.G1
	aA = 0
	if base.B2i32(b8 == aA)|base.B2i32(k == aA) != 0 {
		goto ay
	}
	T = l
az:
	cb = m.G1
	if cb == 0 {
		goto aA
	}
aB:
	n = T
	goto al
ay:
	m.StepsLeft = b - 1
	b9 = Fn9946(m, 25246307, 7)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		A = d
		B = l
		C = 0
		goto b
	}
	T = b9
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[27])) = T
	goto aB
am:
	aB = 0
	m.StepsLeft = b - 1
	cd = Fn11015(m, d, n, aB, aB, d)
	a = m.M
	b = m.StepsLeft
	aC = 1
	ce = m.G1
	if ce == aC {
		A = d
		B = n
		C = aC
		goto b
	}
	U = cd
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	y = i + 12
	goto ap
aq:
	m.StepsLeft = b - 1
	ch = Fn9568(m, y)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		A = y
		B = n
		C = 2
		goto b
	}
	aD = ch
	goto ar
as:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = ck
	goto at
av:
	m.StepsLeft = b - 1
	cm = Fn5397(m, z)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		A = z
		B = aF
		C = 3
		goto b
	}
	aG = cm
	goto aw
ax:
	m.G0 = i + 16
	aH = aG
	goto d
B:
	aI = c + 156
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI))) = W
	cA = *(*int32)(unsafe.Add(a, uint32(c)+156))
	X = cA
	goto C
D:
	cC = m.G1
	if cC == 2 {
		goto aC
	}
	D = 25253788
	Z = w
	aa = X
aD:
	cK = m.G1
	if cK == 2 {
		goto aE
	}
	ab = 0
aF:
	cR = m.G1
	aJ = 0
	if base.B2i32(cR == aJ)|base.B2i32(ab == aJ) != 0 {
		goto aG
	}
	ac = D
aH:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
aJ:
	cW = m.G1
	if cW == 0 {
		goto aK
	}
aL:
	c6 = m.G1
	if c6 == 1 {
		E = X
		F = W
		G = w
		K = ae
		H = 3
		goto a
	}
	goto E
aC:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	D = cH
	Z = cI
	aa = cJ
	goto aD
f:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	goto aL
aE:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ab = cQ
	goto aF
aG:
	m.StepsLeft = b - 1
	cS = Fn5172(m, D, Z, aa)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aL = D
		aM = 0
		goto f
	}
	ac = cS
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5210(m, ac)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cV = m.G1
	if cV == aK {
		aL = ac
		aM = aK
		goto f
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aU, aV, aW, aX, aY, Q, aZ, a0, a1, aj, d, ak, a2, a3, a4 int32
	var a5, a6, a7, a8, n, a9, ba, al, R, h, bb, am, bc, bd, o, be int32
	var an, bf, ao, bg, bh, S, bi, z, bj, T, bk, bl, bm, bn, bo, p int32
	var bp, bq, br, bs, bt, A, U, V, W, X, bu, bv, bw, bx, by, bz int32
	var bA, bB, ap, aq, bC, bD, ar, bE, bF, bG, bH, bI, bJ, bK, q, bL int32
	var bM, bN, as, at, bO, Y, bP, B, bQ, Z, bR, bS, bT, bU, bV, au int32
	var bW, bX, C, av, bY, bZ, b0, b1, b2, b3, b4, aw, b5, ax, f, ay int32
	var b6, b7, b8, az, b9, ca, aa, cb, aA, cc, cd, ce, cf, cg, ch, ci int32
	var aB, cj, ck, cl, aC, cm, aD, cn, co, aE, ab, ac, cp, D, cq, cr int32
	var cs, ct, cu, E, cv, cw, cx, cy, c, aF, aG, r, cz, cA, cB, cC int32
	var cD, cE, cF, i, cG, cH, aH, aI, F, ad, cI, aJ, ae, cJ, aK, cK int32
	var cL, e, cM, G, cN, H, aL, aM, s, af, cO, cP, aN, cQ, t, cR int32
	var cS, cT, I, J, cU, cV, cW, aO, g, j, k, l, cX, cY, cZ, K int32
	var c0, c1, c2, aP, c3, u, v, w, x, y, c4, c5, c6, c7, c8, c9 int32
	var L, da, db, dc, aQ, dd, ag, de, aR, df, dg, aS, dh, aT, N, O int32
	var P, di, dj, dk, dl, dm, dn, ah, do, dp, dq int32
	ai = 0
	aU = m.G1
	if aU == 2 {
		goto i
	}
	aj = l0
	d = l1
	ak = ai
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	n = ai
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	R = aj
	h = ak
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	o = R
p:
	be = m.G1
	if o != 0 {
		goto q
	}
	an = 1
r:
	if an != 0 {
		goto s
	}
	z = o
t:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	Y = z
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	B = Y
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	aD = B
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	aE = d
B:
	ab = aD
	ac = aE
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
	ag = ab
E:
	de = m.G1
	if de == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aj = aZ
	d = a1
	ak = a0
	goto j
b:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = P
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = N
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = h
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	m.StepsLeft = b
	return 0
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	n = a8
	goto l
m:
	ba = m.G0
	al = ba - 16
	m.G0 = al
	R = base.B2i32(d == 0)
	h = al
	goto n
o:
	if R != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = base.B2i32(am&31 == 5)
	if am&31 == 5 {
		ab = bc
		ac = d
		goto C
	}
d:
	bd = *(*int32)(unsafe.Add(a, _consts[27]))
	o = bd
	goto p
q:
	an = be
	goto r
s:
	bf = m.G1
	ao = 0
	if base.B2i32(bf == ao)|base.B2i32(n == ao) != 0 {
		goto G
	}
	S = o
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
J:
	z = S
	goto t
G:
	m.StepsLeft = b - 1
	bg = Fn9946(m, 25246307, 7)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		N = o
		O = d
		P = 0
		goto b
	}
	S = bg
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[27])) = S
	goto J
u:
	T = 0
	bk = m.G1
	if bk == 2 {
		goto K
	}
	A = d
	U = z
	V = T
	W = T
	X = d
L:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto M
	}
	ap = T
N:
	if base.B2i32(bu == 0)|base.B2i32(ap == 0) != 0 {
		goto O
	}
	ar = A
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	bO = m.G1
	if bO == at {
		N = z
		O = d
		P = at
		goto b
	}
	Y = as
	goto v
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	br = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	A = bp
	U = bq
	V = br
	W = bs
	X = bt
	goto L
R:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aq
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = X
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	as = 0
	goto e
M:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ap = bB
	goto N
O:
	aq = 0
	m.StepsLeft = b - 1
	bC = Fn10849(m, A, U, V, W, X, aq)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto R
	}
	ar = bC
	goto P
Q:
	as = ar
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y
	B = h + 12
	goto x
y:
	Z = 0
	bR = m.G1
	if bR == 2 {
		goto S
	}
	C = B
	av = Z
T:
	bY = m.G1
	if bY == 2 {
		goto U
	}
	aw = Z
V:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	f = av
	ay = Z
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
Z:
	b8 = m.G1
	az = 0
	if base.B2i32(b8 == az)|base.B2i32(aw == az) != 0 {
		goto aa
	}
	aa = f
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
ad:
	aA = aa
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cm = m.G1
	if cm == 1 {
		N = B
		O = d
		P = 2
		goto b
	}
	aD = aC
	goto z
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	bX = *(*int32)(unsafe.Add(a, uint32(au)+4))
	C = bW
	av = bX
	goto T
ag:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = C
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = f
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aC = 0
	goto f
U:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aw = b4
	goto V
W:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	f = ax
	ay = base.B2i32(ax == 0)
	goto X
Y:
	if ay != 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b7&31 == 5 {
		aA = f
		goto ae
	}
g:
	goto Z
aa:
	m.StepsLeft = b - 1
	b9 = Fn7622(m, f, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ag
	}
	aa = b9
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	goto ad
af:
	aC = aA
	goto f
A:
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = co
	goto B
D:
	D = 0
	cq = m.G1
	if cq == 2 {
		goto ah
	}
	c = ac
	aF = D
	aG = D
	r = D
ai:
	cz = m.G1
	if cz == 2 {
		goto aj
	}
	i = D
ak:
	cG = m.G1
	if cG == 0 {
		goto al
	}
	F = aF
	ad = aG
am:
	cI = m.G1
	if F != 0 {
		goto an
	}
	aJ = 1
ao:
	ae = 0
	cJ = m.G1
	if base.B2i32(cJ == ae)|base.B2i32(i == ae) != 0 {
		goto ap
	}
	aK = ae
aq:
	if aK != 0 {
		goto ar
	}
	e = ad
as:
	cM = m.G1
	if cM != 0 {
		goto at
	}
	G = base.B2i32(e&-3 == 0)
au:
	cN = m.G1
	if cN == 0 {
		goto av
	}
	s = G
	af = r
aw:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 1) != 0 {
		goto ax
	}
	t = af
ay:
	cR = m.G1
	if cR == 0 {
		goto az
	}
	I = s
	J = e
aA:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 2) != 0 {
		goto aB
	}
	aO = c
aC:
	g = aO
	j = I
	k = J
	l = t
c:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 3) != 0 {
		goto aD
	}
	K = g
aE:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 4) != 0 {
		goto aF
	}
	aP = K
aG:
	c3 = m.G1
	if c3 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		N = ab
		O = ac
		P = 3
		goto b
	}
	ag = aQ
	goto E
ah:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(E)))
	cw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = cv
	aF = cy
	aG = cx
	r = cw
	goto ai
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = y
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = x
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	aQ = 0
	goto h
aj:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	i = cF
	goto ak
al:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 127
	aI = int32(uint32(cH)>>22) & aH
	F = base.B2i32(aI != aH)
	ad = aI
	goto am
an:
	aJ = cI
	goto ao
ap:
	aK = aJ
	goto aq
ar:
	m.StepsLeft = b - 1
	cK = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		u = c
		v = F
		w = ad
		x = r
		y = 0
		goto a
	}
	e = cK
	goto as
at:
	G = F
	goto au
av:
	if G != 0 {
		g = c
		j = G
		k = e
		l = r
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn4617(m)
	a = m.M
	b = m.StepsLeft
	if H == e {
		g = c
		j = H
		k = e
		l = r
		goto c
	}
	m.StepsLeft = b - 1
	aL = Fn4623(m)
	a = m.M
	b = m.StepsLeft
	aM = base.B2i32(aL == 0)
	if aL == 0 {
		g = c
		j = H
		k = e
		l = aM
		goto c
	}
	s = H
	af = aM
	goto aw
ax:
	m.StepsLeft = b - 1
	cP = Fn9494(m, c)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cQ = m.G1
	if cQ == aN {
		u = c
		v = s
		w = e
		x = af
		y = aN
		goto a
	}
	t = cP
	goto ay
az:
	if t != 0 {
		g = c
		j = s
		k = e
		l = t
		goto c
	}
	m.StepsLeft = b - 1
	cS = Fn4568(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cT = Fn4568(m, s)
	a = m.M
	b = m.StepsLeft
	I = cT
	J = cS
	goto aA
aB:
	m.StepsLeft = b - 1
	cV = Fn9519(m, c, J, I)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		u = c
		v = I
		w = J
		x = t
		y = 2
		goto a
	}
	aO = cV
	goto aC
aD:
	m.StepsLeft = b - 1
	cY = Fn5398(m, g)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		u = g
		v = j
		w = k
		x = l
		y = 3
		goto a
	}
	K = cY
	goto aE
aF:
	m.StepsLeft = b - 1
	c1 = Fn9527(m, K)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		u = K
		v = j
		w = k
		x = l
		y = 4
		goto a
	}
	aP = c1
	goto aG
aH:
	aQ = aP
	goto h
F:
	aR = ag + 16
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if df&32 != 0 {
		goto aI
	}
	aS = aR
aJ:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	m.G0 = h + 16
	if dh == 47 {
		goto aK
	}
	aT = 0
aL:
	m.StepsLeft = b
	return aT
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = dg
	goto aJ
aK:
	aT = 6
	goto aL
}
func Fn5646(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ac, ad, ae, af, ag, j, ah, ai, aj, ak, E, F, G, H, al int32
	var am, an, ao, ap, aq, ar, q, as, at, d, r, I, s, J, au, k int32
	var av, l, aw, ax, K, ay, az, aA, aB, L, aC, N, aD, n, O, aE int32
	var c, o, t, h, aF, P, aG, aH, aI, Q, aJ, R, u, v, aK, w int32
	var aL, aM, aN, aO, aP, e, aQ, aR, aS, aT, aU, aV, x, y, z, A int32
	var S, T, aW, aX, aY, aZ, a0, a1, a2, U, a3, a4, B, V, C, D int32
	var a5, W, a6, a7, a8, a9, ba, bb, bc, bd, be, f, bf, bg, bh, X int32
	var bi, bj, Y, Z, aa, bk, bl, bm, bn, bo, bp, p, bq, br, bs int32
	var ab, i int64
	_ = a6
	g = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	E = g
	F = g
	G = g
	H = g
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	q = g
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	c = E
	o = F
	t = G
	h = H
i:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(q == P) != 0 {
		goto j
	}
k:
	aH = m.G1
	if aH == 0 {
		goto l
	}
	u = o
	v = h
m:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = ah
	F = ai
	G = ak
	H = aj
	goto e
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aa
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = t
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	m.StepsLeft = b
	return
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto g
h:
	at = m.G0
	d = at + -64
	m.G0 = d
	r = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if I == r {
		goto r
	}
	k = I
s:
	if k != 0 {
		goto t
	}
u:
	l = k
b:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if aw == 1 {
		goto v
	}
w:
	if l == 0 {
		goto x
	}
	L = l + 328
y:
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aC
z:
	n = N
A:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2800
	O = n + 16
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	c = d
	o = n
	t = aE
	h = O
	goto i
B:
	aD = *(*int32)(unsafe.Add(a, uint32(k+328)))
	n = aD
	goto A
r:
	s = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	if s == 0 {
		l = r
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if J == 0 {
		l = r
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(J+12)))
	k = au
	goto s
t:
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	if av == 0 {
		goto B
	}
	goto u
v:
	ax = *(*int32)(unsafe.Add(a, _consts[31]))
	K = ax + 616
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if ay != 0 {
		L = K
		goto y
	}
	goto w
x:
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+32)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+328)))
	N = aB
	goto z
j:
	m.StepsLeft = b - 1
	Fn5648(m, o)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		Y = o
		Z = h
		aa = 0
		goto a
	}
	goto k
l:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	Q = 32
	aJ = aI | Q
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aJ)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t&Q == 0))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	R = c + 4
	u = R
	v = R
	goto m
n:
	w = 0
	aL = m.G1
	if aL == 2 {
		goto C
	}
	x = 2801
	y = u
	z = 2802
	A = v
	S = w
	T = w
D:
	aW = m.G1
	if aW == 2 {
		goto E
	}
	U = w
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	C = S
	D = T
H:
	a5 = m.G1
	W = 0
	if base.B2i32(a5 == W)|base.B2i32(U == W) != 0 {
		goto I
	}
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = 1
	bi = m.G1
	if bi == X {
		Y = u
		Z = v
		aa = X
		goto a
	}
	goto o
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = aQ
	y = aR
	z = aS
	A = aT
	S = aV
	T = aU
	goto D
L:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 24
	goto c
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	U = a2
	goto F
G:
	a4 = m.G0
	B = a4 - 16
	m.G0 = B
	m.StepsLeft = b - 1
	V = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	C = V
	D = B
	goto H
I:
	m.StepsLeft = b - 1
	a6 = Fn5253(m, C, x, y, z, A)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto L
	}
	goto J
K:
	m.G0 = D + 16
	goto c
p:
	m.G0 = c - -64
	goto q
}
func Fn5659(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, c, B, p int32
	var C, q, r, ao, ap, aq, ar, as, at, au, s, av, aw, D, ax, t int32
	var i, ay, E, u, az, F, v, aA, aB, aC, aD, aE, G, aF, aG, H int32
	var I, aH, aI, aJ, aK, aL, aM, aN, J, aO, aP, K, aQ, k, l, aR int32
	var aS, L, n, aT, N, aU, aV, O, w, aW, aX, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, Q, a6, f, a7, a8, a9, ba, R, g, x, bb, S int32
	var bc, o, y, z, bd, be, T, bf, U, bg, bh, V, j, W, bi, X int32
	var A, bj, Y, Z, aa, ab, ac, bk, bl, bm, bn, bo, bp, h, bq, br int32
	var bs int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	c = l0
	B = d
	p = d
	C = d
	q = d
	r = d
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	s = d
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	t = B
	i = C
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	u = t
n:
	az = m.G1
	F = 0
	if base.B2i32(az == F)|base.B2i32(s == F) != 0 {
		goto o
	}
	f = u
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	g = p
	x = q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	o = f
	y = x
	z = r
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	U = o
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	V = g
x:
	j = V
a:
	if j != 0 {
		goto y
	}
	W = c + 16
z:
	bi = m.G1
	if bi != 0 {
		goto A
	}
	X = W
B:
	A = X
b:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	c = ai
	B = an
	p = aj
	C = ak
	q = al
	r = am
	goto h
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ac
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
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
	s = au
	goto j
k:
	aw = m.G0
	D = aw - 16
	m.G0 = D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t = base.B2i32(ax&1 == 0)
	i = D
	goto l
m:
	if t == 0 {
		goto D
	}
E:
	A = c + 16
	goto b
F:
	u = E
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if E != 0 {
		goto F
	}
	goto E
o:
	v = 0
	aA = m.G1
	if aA == 2 {
		goto G
	}
	H = v
	I = v
H:
	aH = m.G1
	if aH == 2 {
		goto I
	}
	J = v
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	k = H
	l = I
L:
	aR = m.G1
	if aR == 0 {
		goto M
	}
	n = k
N:
	aT = m.G1
	N = 0
	if base.B2i32(aT == N)|base.B2i32(J == N) != 0 {
		goto O
	}
	O = n
P:
	w = O
d:
	aW = m.G1
	if aW == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G1
	if a6 == 1 {
		Y = u
		Z = p
		aa = q
		ab = r
		ac = 0
		goto c
	}
	f = Q
	goto p
G:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	aG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aF
	I = aG
	goto H
R:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	Q = 0
	goto e
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	J = aN
	goto J
K:
	aP = m.G0
	K = aP - 16
	m.G0 = K
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[19]))
	if aS == 0 {
		w = k
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 28490368
	goto d
O:
	m.StepsLeft = b - 1
	aU = Fn11147(m, n)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto R
	}
	O = aU
	goto P
Q:
	m.G0 = l + 16
	Q = w
	goto e
q:
	if f == 0 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if a8 != 0 {
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if a9 == 0 {
		A = c + 16
		goto b
	}
f:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	R = 0
	g = R
	x = base.B2i32(ba&1 == R)
	goto r
s:
	if x != 0 {
		j = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if S == 0 {
		j = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	o = bc
	y = S
	z = i + 12
	goto t
u:
	m.StepsLeft = b - 1
	be = Fn9383(m, y, o, z)
	a = m.M
	b = m.StepsLeft
	T = 1
	bf = m.G1
	if bf == T {
		Y = o
		Z = g
		aa = y
		ab = z
		ac = T
		goto c
	}
	U = be
	goto v
w:
	if U == 0 {
		j = g
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = bh
	goto x
y:
	W = j
	goto z
A:
	X = c
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return A
}
func Fn5849(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ag, ah, ai, aj, ak, o, al, am, H, I, an, ao, ap, aq, ar int32
	var as, at, J, au, av, p, q, K, r, L, aw, g, ax, h, ay, az int32
	var N, aA, aB, aC, aD, O, aE, P, aF, d, Q, aG, e, aH, aI, aJ int32
	var f, aK, aL, aM, s, t, u, v, w, aN, R, i, aO, aP, aQ, aR int32
	var aS, j, aT, aU, aV, S, T, U, aW, aX, aY, aZ, a0, a1, a2, x int32
	var a3, a4, y, V, a5, k, l, z, a6, W, a7, a8, c, a9, A, ba int32
	var bb, bc, X, bd, be, Y, Z, aa, bf, bg, bh, bi, bj, bk, n, bl int32
	var bm, bn, ab, bo, ac, bp, bq, br, bs, bt, bu, bv, B, bw, bx, by int32
	var bz, ad, C, ae, bA, af, D, E, bB, F float64
	G = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	H = l0
	ad = float64(0)
	I = G
h:
	an = m.G1
	if an == 2 {
		goto i
	}
	J = G
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	v = H
	E = ad
	w = I
l:
	aN = m.G1
	R = 0
	if base.B2i32(aN == R)|base.B2i32(J == R) != 0 {
		goto m
	}
	ac = v
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bz = *(*float64)(unsafe.Add(a, uint32(o)+4))
	H = al
	ad = bz
	I = am
	goto h
p:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	*(*float64)(unsafe.Add(a, uint32(B)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = w
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	m.StepsLeft = b
	return 0
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	J = at
	goto j
k:
	av = m.G0
	p = av - 16
	m.G0 = p
	q = 0
	C = float64(0)
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if K == q {
		goto q
	}
	g = K
r:
	if g != 0 {
		goto s
	}
t:
	h = g
b:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if ay == 1 {
		goto u
	}
v:
	if h == 0 {
		goto w
	}
	O = h + 328
x:
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aE
y:
	d = P
z:
	Q = *(*int32)(unsafe.Add(a, uint32(d+560)))
	aG = base.B2i32(Q == 0)
	if Q == 0 {
		u = aG
		D = C
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+584)))
	aH = base.B2i32(e == 0)
	if e == 0 {
		u = aH
		D = C
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+588)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d+568)))
	f = 0
	ae = C
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 0 {
		s = f
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+580)))
	if aK != e {
		s = f
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+576)))
	aM = base.I32_rem_u_s(aL+f, e)
	s = aM
d:
	bA = *(*float64)(unsafe.Add(a, uint32(aJ+s*104+8)))
	af = base.F64_add(ae, bA)
	t = f + 1
	if e != t {
		f = t
		ae = af
		goto A
	}
	u = t
	D = af
c:
	v = u
	E = D
	w = p
	goto l
B:
	aF = *(*int32)(unsafe.Add(a, uint32(g+328)))
	d = aF
	goto z
q:
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = r
	if r == 0 {
		h = q
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if L == 0 {
		h = q
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(L+12)))
	g = aw
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	if ax == 0 {
		goto B
	}
	goto t
u:
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	N = az + 616
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if aA != 0 {
		O = N
		goto x
	}
	goto v
w:
	aB = *(*int32)(unsafe.Add(a, _consts[31]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+32)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+328)))
	P = aD
	goto y
m:
	i = 0
	aO = m.G1
	if aO == 2 {
		goto C
	}
	F = E
	S = i
	T = i
	U = i
D:
	aW = m.G1
	if aW == 2 {
		goto E
	}
	x = i
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	k = S
	l = T
	z = U
H:
	a6 = m.G1
	W = 0
	if base.B2i32(a6 == W)|base.B2i32(x == W) != 0 {
		goto I
	}
	c = k
J:
	a9 = m.G1
	if a9 == 0 {
		goto K
	}
	A = l
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
N:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
a:
	be = m.G1
	if be == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		goto p
	}
	ac = ab
	goto n
C:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aS)))
	bB = *(*float64)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = bB
	S = aV
	T = aT
	U = aU
	goto D
f:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*float64)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ab = 0
	goto e
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	x = a2
	goto F
G:
	a4 = m.G0
	y = a4 - 16
	m.G0 = y
	m.StepsLeft = b - 1
	V = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	a5 = *(*int32)(unsafe.Add(a, _consts[20]))
	k = V
	l = a5
	z = y
	goto H
I:
	m.StepsLeft = b - 1
	a7 = Fn5601(m, k, l, 4, 20)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		Y = k
		Z = l
		aa = 0
		goto f
	}
	c = a7
	goto J
K:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = F
	A = base.B2i32(c == 0)
	goto L
M:
	if A != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bb&8 != 0 {
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	bd = m.G1
	if bd == X {
		Y = c
		Z = A
		aa = X
		goto f
	}
	goto a
P:
	m.G0 = z + 16
	ab = c
	goto e
o:
	m.G0 = w + 16
	m.StepsLeft = b
	return ac
}
func Fn5971(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ap, aq, ar, as, at, f, au, av, aw, ax, ay, c, g, P, Q int32
	var R, az, aA, aB, aC, aD, aE, aF, l, aG, aH, S, T, aI, n, d int32
	var e, aJ, U, V, aK, W, X, aL, aM, aN, aO, aP, z, aQ, aR, aS int32
	var h, A, Y, aT, aU, aV, aW, aX, aY, aZ, Z, a0, i, a1, aa, ab int32
	var a2, a3, o, a4, ac, a5, a6, p, a7, a8, a9, ba, bb, bc, B, bd int32
	var be, bf, C, bg, q, bh, ad, ae, af, bi, ag, bj, ah, r, D, s int32
	var bk, E, bl, bm, bn, bo, bp, t, bq, br, bs, bt, u, F, G, H int32
	var bu, bv, bw, bx, by, bz, bA, bB, ai, aj, bC, bD, ak, bE, bF, bG int32
	var bH, bI, bJ, bK, v, bL, bM, bN, al, am, bO, I, bP, w, x, J int32
	var bQ, bR, an, bS, bT, ao, y, bU, K, L, N, O, bV, bW, bX, bY int32
	var bZ, b0, j, b1, b2, b3 int32
	k = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	c = l0
	g = l1
	P = k
	Q = k
	R = k
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	l = k
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	n = P
	d = Q
	e = R
l:
	aJ = m.G1
	if aJ|e == 0 {
		goto m
	}
	aK = m.G1
	W = 0
	if base.B2i32(aK == W)|base.B2i32(l == W) != 0 {
		goto n
	}
	q = n
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	ae = q
q:
	af = ae
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	r = c
	D = af
	s = e
t:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	I = D
v:
	bP = m.G1
	if bP == 0 {
		y = I
		goto a
	}
	w = r
	x = I
	J = s
e:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
x:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	ao = x
z:
	y = ao
a:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	c = au
	g = ay
	P = av
	Q = aw
	R = ax
	goto h
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = O
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	m.StepsLeft = b
	return 0
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	l = aF
	goto j
k:
	aH = m.G0
	S = aH - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aI = *(*int32)(unsafe.Add(a, _consts[23]))
	n = T
	d = S
	e = base.B2i32(T != aI)
	goto l
m:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	V = base.B2i32(U&16 == 0)
	if U&16 == 0 {
		af = V
		goto r
	}
	w = c
	x = V
	J = e
	goto e
n:
	X = 0
	aL = m.G1
	if aL == 2 {
		goto B
	}
	h = n
	A = 4065
	Y = X
C:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	Z = X
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	i = Y
G:
	a1 = m.G1
	aa = 0
	if base.B2i32(a1 == aa)|base.B2i32(Z == aa) != 0 {
		goto H
	}
	o = h
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		K = c
		L = n
		N = e
		O = 0
		goto b
	}
	q = C
	goto o
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h = aQ
	A = aR
	Y = aS
	goto C
K:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ab
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	C = 0
	goto c
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	Z = aZ
	goto E
F:
	if h != 0 {
		i = 0
		goto G
	}
	C = 1
	goto c
H:
	ab = 0
	m.StepsLeft = b - 1
	a2 = Fn10825(m, h, A, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto K
	}
	o = a2
	goto I
J:
	if o == 0 {
		p = i
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ac == 0 {
		p = i
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a5&15 == 7 {
		p = i
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(uint32(a6)>>20) & 1
d:
	C = p
	goto c
p:
	ad = base.B2i32(q == 0)
	if q == 0 {
		w = c
		x = ad
		J = e
		goto e
	}
	ae = ad
	goto q
s:
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bj&64 == 0 {
		goto L
	}
	ah = 2
	if g == 10 {
		y = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	r = d + 8
	D = ah
	s = ag
	goto t
L:
	y = ag
	goto a
u:
	E = 2
	bl = m.G1
	if bl == E {
		goto M
	}
	u = s
	F = E
	G = r
	H = E
N:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto O
	}
	ai = 0
P:
	if base.B2i32(bu == 0)|base.B2i32(ai == 0) != 0 {
		goto Q
	}
	ak = u
R:
	bE = m.G1
	if bE == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = 1
	bO = m.G1
	if bO == am {
		K = r
		L = D
		N = s
		O = am
		goto b
	}
	I = al
	goto v
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	br = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bq
	F = br
	G = bs
	H = bt
	goto N
T:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aj
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	al = 0
	goto f
O:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ai = bB
	goto P
Q:
	aj = 0
	m.StepsLeft = b - 1
	bC = Fn8058(m, u, F, G, H, aj)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto T
	}
	ak = bC
	goto R
S:
	al = ak
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	goto x
y:
	an = 1
	m.StepsLeft = b - 1
	bS = Fn10834(m, w, 4065, an, d)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == an {
		K = w
		L = x
		N = J
		O = 2
		goto b
	}
	ao = bS
	goto z
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return y
}
func Fn6020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aB, aC, aD, aE, aF, f, aG, aH, aI, aJ, aK, aL, c, p, D int32
	var E, F, G, aM, aN, aO, aP, aQ, aR, aS, q, aT, r, aU, aV, T int32
	var aW, U, aX, s, V, t, l, n, aY, W, u, aZ, a0, a1, a2, a3 int32
	var g, a4, a5, a6, a7, a8, a9, h, v, w, X, Y, Z, ba, bb, bc int32
	var bd, be, bf, bg, H, bh, bi, x, aa, ab, bj, bk, bl, y, o, I int32
	var bm, ac, ad, bn, bo, d, bp, bq, ae, i, J, z, K, br, af, ag int32
	var ah, ai, bs, aj, ak, al, am, an, bt, ao, bu, bv, ap, aq, ar, as int32
	var at, bw, bx, by, bz, bA, bB, j, bC, bD, bE, au, bF, e, bG, bH int32
	var A, av, L, bI, bJ, aw, bK, ax, B, ay, az, aA, bL, bM, bN, N int32
	var O, P, Q, R, bO, bP, bQ, bR, bS, bT, k, bU, bV, bW int32
	var S int64
	C = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	p = l1
	D = l2
	E = l3
	F = C
	G = C
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	q = C
i:
	aT = m.G1
	if aT != 0 {
		goto j
	}
	r = base.B2i32(E == 0)
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	t = r
	l = F
	n = G
m:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(q == W) != 0 {
		goto n
	}
	e = t
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	L = l
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	ax = c
s:
	B = ax
	ay = e
	az = L
	aA = n
t:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(q == 2) != 0 {
		goto u
	}
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	c = aG
	p = aL
	D = aH
	E = aI
	F = aJ
	G = aK
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = R
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = Q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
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
	q = aS
	goto i
j:
	r = E
	goto k
l:
	if r != 0 {
		B = c
		ay = r
		az = F
		aA = G
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, _consts[23]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&32768 == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	U = aW
y:
	aX = base.I32_div_s(p, int32(2))
	s = U + aX
	if 4 < uint32(s) {
		goto c
	}
	if uint32(s) <= 2 {
		goto c
	}
	V = s<<3 + 20
z:
	t = V
	l = s
	n = aV
	goto m
c:
	V = 40
	goto z
x:
	U = int32(uint32(T)>>16) & 15
	goto y
n:
	u = 0
	aZ = m.G1
	if aZ == 2 {
		goto A
	}
	h = n
	v = 8
	w = t
	X = u
	Y = u
	Z = u
B:
	ba = m.G1
	if ba == 2 {
		goto C
	}
	H = u
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	y = X
	o = Y
	I = Z
F:
	bm = m.G1
	ac = 0
	if base.B2i32(bm == ac)|base.B2i32(H == ac) != 0 {
		goto G
	}
	d = w
H:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if d&3 != 0 {
		J = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i&31 != 26 {
		J = i
		goto b
	}
	if i&127002 == 53274 {
		J = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i & -131078
	ag = i
	ah = ae
	ai = o
J:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	aj = ag
	ak = ah
	al = ai
	am = base.B2i32(bs&64 == 0)
K:
	if am != 0 {
		goto L
	}
	an = 1
M:
	if an != 0 {
		goto N
	}
O:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		N = c
		O = t
		P = l
		Q = n
		R = 0
		goto a
	}
	e = au
	goto o
A:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a4
	v = a9
	w = a5
	X = a6
	Y = a7
	Z = a8
	goto B
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = at
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	au = 0
	goto d
C:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	H = bg
	goto D
E:
	bi = m.G0
	x = bi - 16
	m.G0 = x
	m.StepsLeft = b - 1
	aa = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aa
	ab = 12
	bj = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ab)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	y = x
	o = bl
	I = x + ab
	goto F
G:
	ad = 1
	m.StepsLeft = b - 1
	bn = Fn5599(m, o, h, v, ad, w, I)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ad {
		ap = h
		aq = v
		ar = w
		as = o
		at = 0
		goto e
	}
	d = bn
	goto H
I:
	aj = h
	ak = v
	al = o
	am = h
	goto K
b:
	z = int32(uint32(ae-12) >> 2)
	K = 127
	br = base.B2i32(uint32(z) < uint32(K))
	if uint32(z) < uint32(K) {
		goto Q
	}
	af = K
R:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = af<<19 | 1610612736
	ag = J
	ah = z
	ai = br
	goto J
Q:
	af = z
	goto R
L:
	an = bp
	goto M
N:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(H == 1) != 0 {
		goto S
	}
T:
	goto O
S:
	m.StepsLeft = b - 1
	Fn5600(m, d)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bu = m.G1
	if bu == ao {
		ap = aj
		aq = ak
		ar = d
		as = al
		at = ao
		goto e
	}
	goto T
P:
	m.G0 = y + 16
	au = d
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	if 5 <= uint32(l) {
		goto U
	}
	av = l
V:
	L = av
	goto q
U:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bH | 32768
	A = e + 16
	S = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(A))) = S
	av = A
	goto V
r:
	m.StepsLeft = b - 1
	bJ = Fn5957(m, e, c)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bK = m.G1
	if bK == aw {
		N = c
		O = e
		P = L
		Q = n
		R = aw
		goto a
	}
	ax = bJ
	goto s
u:
	m.StepsLeft = b - 1
	Fn6018(m, p, D, B)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		N = B
		O = ay
		P = az
		Q = aA
		R = 2
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return B
}
func Fn6051(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aV, aW, aX, aY, aZ, P, a0, a1, a2, h, aj, Q, a3, a4, a5 int32
	var a6, a7, a8, a9, i, ba, bb, ak, R, al, bc, bd, p, be, bf, S int32
	var am, bg, an, bh, bi, q, ao, ap, bj, aq, r, T, bk, ar, s, bl int32
	var bm, bn, bo, bp, e, bq, br, bs, bt, bu, bv, t, U, V, W, X int32
	var as, bw, bx, by, bz, bA, bB, bC, at, bD, bE, Y, bF, au, bG, bH int32
	var av, bI, bJ, bK, bL, bM, bN, bO, f, bP, bQ, bR, aw, bS, Z, bT int32
	var c, ax, j, bU, k, bV, bW, u, v, ay, az, bX, aA, bY, bZ, b0 int32
	var aB, g, b1, b2, b3, aC, aD, aE, b4, aa, b5, b6, b7, b8, b9, ab int32
	var ca, cb, cc, d, aF, aG, cd, ce, cf, cg, ch, ci, cj, l, ck, aH int32
	var ac, n, cl, cm, w, cn, aI, co, cp, ad, cq, aJ, x, aK, cr, y int32
	var ae, af, cs, aL, ct, cu, z, o, aM, cv, aN, aO, aP, aQ, A, aR int32
	var ag, cw, aS, cx, B, C, cy, cz, D, aT, aU, cA, cB, cC, E, F int32
	var G, H, cD, cE, cF, cG, cH, cI, ah, cJ, cK, cL, cM, cN, I, cO int32
	var cP, cQ, J, K, L, N, cR, cS, cT, cU, cV, cW, ai, cX, cY, cZ int32
	_ = cB
	O = 0
	aV = m.G1
	if aV == 2 {
		goto f
	}
	h = l0
	aj = O
	Q = O
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	i = O
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	p = aj
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	r = p
	T = Q
m:
	bk = m.G1
	ar = 0
	if base.B2i32(bk == ar)|base.B2i32(i == ar) != 0 {
		goto n
	}
	Z = h
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	c = Z
	ax = r
	j = T
q:
	bU = m.G1
	if bU != 0 {
		goto r
	}
	k = base.B2i32(c == 0)
s:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto t
	}
	if k != 0 {
		I = k
		goto c
	}
	if c&3 != 0 {
		I = k
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&2048 != 0 {
		I = u
		goto c
	}
	v = u
	ay = base.B2i32(u&16415 != 16389)
u:
	if ay != 0 {
		goto v
	}
	az = 1
w:
	if az != 0 {
		goto x
	}
	g = v
y:
	b1 = m.G1
	b2 = m.G1
	if b2 != 0 {
		goto z
	}
	if g&32768 != 0 {
		goto A
	}
	aC = int32(uint32(g)>>16) & 15
B:
	aD = base.B2i32(aC == 0)
C:
	if aD != 0 {
		goto D
	}
	aE = 1
E:
	if aE != 0 {
		goto F
	}
G:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	I = g
c:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	cQ = m.G1
	if cQ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	h = a0
	aj = a2
	Q = a1
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = N
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = J
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = L
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	m.StepsLeft = b
	return 0
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i = a9
	goto i
j:
	bb = m.G0
	ak = 16
	R = bb - ak
	m.G0 = R
	m.StepsLeft = b - 1
	al = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = al
	bc = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	bd = Fn10781(m, bc)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + ak
	p = base.B2i32(bd != 0)
	goto k
l:
	if p != 0 {
		c = h
		ax = p
		j = Q
		goto q
	}
	bf = m.G0
	S = bf - 16
	m.G0 = S
	m.StepsLeft = b - 1
	am = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = am
	bg = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	an = Fn10805(m, bg)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto L
	}
	q = 0
M:
	m.G0 = S + 16
	ao = 0
	ap = base.B2i32(q&1 == ao)
	if ap == ao {
		goto N
	}
	m.StepsLeft = b - 1
	bj = Fn9954(m, q)
	a = m.M
	b = m.StepsLeft
	aq = bj
O:
	r = aq
	T = ap
	goto m
L:
	bh = *(*int32)(unsafe.Add(a, uint32(an+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+32)))
	q = bi
	goto M
N:
	aq = q<<8 | 14
	goto O
n:
	s = 0
	bl = m.G1
	if bl == 2 {
		goto P
	}
	t = h
	U = r
	V = s
	W = s
	X = 2893
	as = s
Q:
	bw = m.G1
	if bw == 2 {
		goto R
	}
	at = s
S:
	bD = m.G1
	if bD == 0 {
		goto T
	}
	Y = as
U:
	bF = m.G1
	au = 0
	if base.B2i32(bF == au)|base.B2i32(at == au) != 0 {
		goto V
	}
	av = t
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bS = m.G1
	if bS == 1 {
		J = h
		K = r
		L = T
		N = 0
		goto a
	}
	Z = aw
	goto o
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = bq
	U = br
	V = bs
	W = bt
	X = bu
	as = bv
	goto Q
Y:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
	aw = 0
	goto d
R:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	at = bC
	goto S
T:
	m.StepsLeft = b - 1
	bE = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	Y = bE
	goto U
V:
	m.StepsLeft = b - 1
	bG = Fn4870(m, t, U, V, W, X, Y)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto Y
	}
	av = bG
	goto W
X:
	aw = av
	goto d
p:
	m.StepsLeft = b
	return Z
r:
	k = ax
	goto s
t:
	v = k
	ay = j
	goto u
v:
	az = bV
	goto w
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 1) != 0 {
		goto Z
	}
aa:
	bZ = m.G1
	if bZ != 0 {
		goto ab
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = b0
ac:
	g = aB
	goto y
Z:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bY = m.G1
	if bY == aA {
		J = c
		K = v
		L = j
		N = aA
		goto a
	}
	goto aa
ab:
	aB = v
	goto ac
z:
	aD = g
	goto C
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = b3
	goto B
D:
	aE = b1
	goto E
F:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 2) != 0 {
		goto ad
	}
ae:
	goto G
ad:
	aa = 0
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	d = c
	aF = aa
	aG = aa
ag:
	cd = m.G1
	if cd == 2 {
		goto ah
	}
	l = aa
ai:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	ac = aF
	n = aG
ak:
	cl = m.G1
	if cl == 0 {
		goto al
	}
	w = ac
am:
	cn = m.G1
	aI = 0
	if base.B2i32(cn == aI)|base.B2i32(l == aI) != 0 {
		goto an
	}
	ad = w
ao:
	cq = m.G1
	if cq == 0 {
		goto ap
	}
	y = d
	ae = ad
	af = n
aq:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(l == 1) != 0 {
		goto ar
	}
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
	z = y
	o = ae
	aM = af
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
	aP = o
	aQ = aM
aw:
	A = z
	aR = aP
	ag = aQ
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	B = aR
	C = ag
az:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(l == 2) != 0 {
		goto aA
	}
aB:
	D = A
	aT = B
	aU = C
aC:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(l == 3) != 0 {
		goto aD
	}
e:
	cM = m.G1
	if cM == 1 {
		J = c
		K = g
		L = j
		N = 2
		goto a
	}
	goto ae
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d = ca
	aF = cc
	aG = cb
	goto ag
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = H
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = E
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = G
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	goto e
ah:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	l = cj
	goto ai
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = aH
	n = base.B2i32(uint32(aH) < 4261412864)
	goto ak
al:
	if n != 0 {
		z = d
		o = ac
		aM = n
		goto au
	}
	cm = *(*int32)(unsafe.Add(a, _consts[34]))
	w = cm
	goto am
an:
	m.StepsLeft = b - 1
	co = Fn10645(m, d, w)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		E = d
		F = w
		G = n
		H = 0
		goto b
	}
	ad = co
	goto ao
ap:
	aJ = 1
	x = ad>>(uint(aJ)%32) + aJ
	aK = base.B2i32(uint32(x) < 1073741824)
	if uint32(x) < 1073741824 {
		A = d
		aR = aK
		ag = x
		goto ax
	}
	cr = *(*int32)(unsafe.Add(a, _consts[35]))
	y = cr
	ae = aK
	af = x
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5036(m, y, 25194939, 0)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ct = m.G1
	if ct == aL {
		E = y
		F = ae
		G = af
		H = aL
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(z))) = o + 33554432
	aN = 127
	aO = base.B2i32(uint32(o) < 4227858432)
	if uint32(o) < 4227858432 {
		D = z
		aT = aO
		aU = aN
		goto aC
	}
	aP = aO
	aQ = aN
	goto aw
ay:
	aS = 1
	cx = *(*int32)(unsafe.Add(a, _consts[34]))
	B = cx
	C = ag<<(uint(aS)%32) | aS
	goto az
aA:
	m.StepsLeft = b - 1
	Fn10666(m, A, B, C)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		E = A
		F = B
		G = C
		H = 2
		goto b
	}
	goto aB
aD:
	m.StepsLeft = b - 1
	cB = Fn5254(m, 3048, D, 2889, D)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		E = D
		F = aT
		G = aU
		H = 3
		goto b
	}
	goto e
H:
	m.StepsLeft = b
	return c
I:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		J = c
		K = I
		L = j
		N = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, c, R, S, T, U, V, W, X, q, g int32
	var r, B, C, i, j, Y, Z, aa, ab, ac, ad, ae, k, af, ag, D int32
	var l, n, ah, ai, o, aj, E, F, ak, al, h, am, G, p, an, H int32
	var ao, I, ap, e, aq, ar, s, as, at, J, au, K, t, u, av, aw int32
	var ax, v, ay, w, x, y, z, A, az, aA, aB, aC, aD, aE, d, aF int32
	var aG, aH int32
	f = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	q = l0
	g = l1
	r = l2
	B = f
	C = f
	i = f
	j = f
c:
	Y = m.G1
	if Y == 2 {
		goto d
	}
	k = f
e:
	af = m.G1
	if af == 0 {
		goto f
	}
	l = B
	n = C
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	o = q
i:
	aj = m.G1
	E = 0
	if base.B2i32(aj == E)|base.B2i32(k == E) != 0 {
		goto j
	}
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	h = o
m:
	am = m.G1
	if am == 0 {
		goto n
	}
	p = l
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	e = p
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	t = i
	u = j
s:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
	v = h
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 28
	Q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = R
	g = X
	r = S
	B = T
	C = U
	i = V
	j = W
	goto c
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = A
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 28
	m.StepsLeft = b
	return 0
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = ae
	goto e
f:
	ag = m.G0
	D = ag - 16
	m.G0 = D
	l = base.B2i32(0 <= g)
	n = D
	goto g
h:
	if l != 0 {
		h = q
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ai
	goto i
j:
	F = 0
	m.StepsLeft = b - 1
	Fn5036(m, o, 25356664, F)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		w = o
		x = l
		y = i
		z = j
		A = F
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	G = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	p = G
	goto o
p:
	H = 0
	m.StepsLeft = b - 1
	ao = Fn5598(m, p, H, 32794, 1610612736, H, 16)
	a = m.M
	b = m.StepsLeft
	I = 1
	ap = m.G1
	if ap == I {
		w = h
		x = p
		y = i
		z = j
		A = I
		goto a
	}
	e = ao
	goto q
r:
	ar = m.G0
	s = ar - 16
	m.G0 = s
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if as == 0 {
		goto w
	}
x:
	m.G0 = s + 16
	J = e + 12
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(au)
	K = e + 4
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	t = J
	u = K
	goto s
w:
	m.StepsLeft = b - 1
	at = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = at
	goto x
t:
	m.StepsLeft = b - 1
	aw = Fn5775(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		w = h
		x = e
		y = t
		z = u
		A = 2
		goto a
	}
	v = aw
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = g
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(r)
	m.G0 = n + 16
	m.StepsLeft = b
	return v
}
func Fn6249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bN, bO, bP, bQ, bR, e, bS, bT, bU, bV, bW, bX, z, A, B int32
	var aY, as, aZ, bY, bZ, b0, b1, b2, b3, b4, i, b5, b6, C, D, j int32
	var b7, a0, at, b8, b9, ca, cb, cc, k, cd, ce, cf, cg, ch, l, au int32
	var a1, a2, E, ci, cj, ck, cl, cm, cn, co, F, cp, cq, a3, n, G int32
	var cr, o, cs, a4, a5, ct, cu, av, cv, H, a6, cw, cx, I, J, cy int32
	var cz, a7, cA, a8, K, a9, ba, cB, bb, aw, ax, cC, cD, L, cE, cF int32
	var cG, bc, bd, cH, ay, az, aA, aB, cI, cJ, cK, cL, cM, cN, p, cO int32
	var cP, cQ, be, cR, N, cS, O, cT, bf, bg, q, cU, aC, cV, aD, cW int32
	var P, cX, cY, cZ, c0, c1, aE, c2, c3, c4, Q, aF, bh, c5, c6, c7 int32
	var c8, c9, da, db, bi, dc, dd, R, S, de, bj, aG, df, dg, bk, dh int32
	var bl, di, dj, dk, dl, dm, dn, aH, do, dp, dq, bm, bn, dr, aI, ds int32
	var T, dt, aJ, du, dv, dw, dx, dy, r, dz, dA, dB, dC, dD, s, aK int32
	var bo, bp, U, dE, dF, dG, dH, dI, dJ, dK, V, dL, dM, bq, t, W int32
	var dN, u, dO, br, bs, dP, dQ, aL, dR, X, bt, dS, dT, Y, Z, dU int32
	var dV, bu, dW, bv, aa, bw, bx, dX, by, aM, aN, dY, dZ, ab, d0, d1 int32
	var d2, bz, bA, d3, aO, aP, aQ, aR, d4, d5, d6, d7, d8, d9, v, ea int32
	var eb, ec, bB, ed, ac, ee, f, bC, ef, eg, ad, eh, ei, ej, ek, el int32
	var ae, em, en, eo, ep, d, aS, bD, aT, eq, er, es, et, eu, ev, ew int32
	var w, ex, ey, bE, c, ez, bF, bG, bH, eA, eB, g, eC, af, eD, bI int32
	var ag, x, eE, ah, eF, eG, bJ, eH, ai, eI, bK, bL, eJ, aU, aV, eK int32
	var eL, eM, eN, eO, eP, eQ, bM, aW, eR, eS, eT, eU, aX, eV, eW, eX int32
	var aj, ak, al, am, eY, eZ, e0, e1, e2, e3, an, e4, e5, e6, e7, ao int32
	var e8, ap, aq, ar, e9, fa, fb, fc, fd, fe, h, ff, fg, fh int32
	y = 0
	bN = m.G1
	if bN == 2 {
		goto j
	}
	z = l0
	A = l1
	B = l2
	aY = y
	as = y
	aZ = y
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	i = y
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	D = aY
	j = aZ
o:
	b7 = m.G1
	a0 = 0
	if base.B2i32(b7 == a0)|base.B2i32(i == a0) != 0 {
		goto p
	}
	N = D
q:
	cS = m.G1
	if cS != 0 {
		goto r
	}
	O = base.B2i32(N != -1)
s:
	cT = m.G1
	if cT == 0 {
		goto t
	}
	bf = O
u:
	bg = N
	q = bf
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if cU == 0 {
		goto w
	}
	aD = bg
x:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	aI = aD
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	T = q
B:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	ac = aI
D:
	ee = m.G1
	if base.B2i32(ee == 0)&base.B2i32(ac == -1) != 0 {
		bg = ac
		q = T
		goto v
	}
	f = ac
	bC = T
E:
	ef = m.G1
	if base.B2i32(ef == 0)&base.B2i32(2 < uint32(f)) != 0 {
		ao = f
		goto c
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	ao = f
c:
	e8 = m.G1
	if e8 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = bS
	A = bX
	B = bT
	aY = bU
	as = bV
	aZ = bW
	goto k
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = ar
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 24
	m.StepsLeft = b
	return 0
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	i = b4
	goto m
n:
	b6 = m.G0
	C = b6 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = B
	D = C + 16
	j = C
	goto o
p:
	at = 0
	b8 = m.G1
	if b8 == 2 {
		goto I
	}
	l = z
	au = A
	a1 = D
	a2 = at
	E = at
J:
	ci = m.G1
	if ci == 2 {
		goto K
	}
	F = at
L:
	cp = m.G1
	if cp == 0 {
		goto M
	}
	n = a1
	G = a2
N:
	cr = m.G1
	if cr == 0 {
		goto O
	}
	o = G
P:
	cs = m.G1
	a4 = 0
	if base.B2i32(cs == a4)|base.B2i32(F == a4) != 0 {
		goto Q
	}
	av = l
R:
	cv = m.G1
	if cv == 0 {
		K = av
		a9 = o
		ba = E
		goto S
	}
	H = av
	a6 = o
T:
	cw = m.G1
	if cw == 0 {
		goto U
	}
	I = a6
	J = E
V:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(F == 1) != 0 {
		goto W
	}
	a8 = H
X:
	K = a8
	a9 = I
	ba = J
S:
	cB = m.G1
	if cB == 0 {
		goto Y
	}
	aw = a9
	ax = ba
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	L = aw
ab:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(F == 2) != 0 {
		goto ac
	}
	bc = L
ad:
	bd = bc
ae:
	cH = m.G1
	if cH == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		ap = D
		aq = as
		ar = 0
		goto a
	}
	N = be
	goto q
I:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 20
	cc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	ce = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = cd
	au = ch
	a1 = ce
	a2 = cf
	E = cg
	goto J
d:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aB
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aA
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	be = 0
	goto f
K:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	F = co
	goto L
M:
	cq = m.G0
	a3 = cq - 16
	m.G0 = a3
	n = a3
	G = 0
	goto N
O:
	if G != 0 {
		H = l
		a6 = G
		goto T
	}
	o = n + 12
	goto P
Q:
	a5 = 1
	m.StepsLeft = b - 1
	ct = Fn12504(m, l, o, 28745364, 28745368, a5)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == a5 {
		ay = l
		az = o
		aA = E
		aB = 0
		goto d
	}
	av = ct
	goto R
U:
	cx = *(*int32)(unsafe.Add(a, _consts[36]))
	I = n + 12
	J = cx
	goto V
W:
	m.StepsLeft = b - 1
	cz = Fn12531(m, H, I, 28745364, J)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cA = m.G1
	if cA == a7 {
		ay = H
		az = I
		aA = J
		aB = a7
		goto d
	}
	a8 = cz
	goto X
Y:
	bb = -1
	aw = bb
	ax = base.B2i32(K != bb)
	goto Z
aa:
	if ax != 0 {
		cD = *(*int32)(unsafe.Add(a, _consts[37]))
		L = cD
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	bd = aw
	goto ae
ac:
	m.StepsLeft = b - 1
	cF = Fn12485(m, K, L, au)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ay = K
		az = L
		aA = ax
		aB = 2
		goto d
	}
	bc = cF
	goto ad
af:
	m.G0 = n + 16
	be = bd
	goto f
r:
	O = as
	goto s
t:
	if O != 0 {
		f = N
		bC = O
		goto E
	}
	bf = 0
	goto u
w:
	aC = -1
	cV = *(*int32)(unsafe.Add(a, _consts[29]))
	if cV != 6 {
		ao = aC
		goto c
	}
	if 9999 < uint32(q) {
		ao = aC
		goto c
	}
	aD = aC
	goto x
y:
	P = 0
	cX = m.G1
	if cX == 2 {
		goto ag
	}
	Q = P
	aF = P
	bh = P
ah:
	c5 = m.G1
	if c5 == 2 {
		goto ai
	}
	bi = P
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	S = bh
al:
	de = m.G1
	bj = 0
	if base.B2i32(de == bj)|base.B2i32(bi == bj) != 0 {
		goto am
	}
	bk = aF
an:
	dh = m.G1
	if dh == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = 1
	dr = m.G1
	if dr == bn {
		ap = aD
		aq = q
		ar = bn
		goto a
	}
	aI = bm
	goto z
ag:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	Q = c2
	aF = c4
	bh = c3
	goto ah
ap:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aG
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = Q
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aF
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	bm = 0
	goto g
ai:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bi = db
	goto aj
ak:
	dd = m.G0
	R = dd - 16
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(Q)
	S = R
	goto al
am:
	aG = 0
	m.StepsLeft = b - 1
	df = Fn12432(m, 28445844, aG, S, aG)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto ap
	}
	bk = df
	goto an
ao:
	m.G0 = S + 16
	if bk != 0 {
		goto aq
	}
	bl = 0
ar:
	bm = bl
	goto g
aq:
	bl = Q
	goto ar
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	T = q + 1
	goto B
C:
	aJ = 0
	du = m.G1
	if du == 2 {
		goto as
	}
	s = z
	aK = A
	bo = j
	bp = aJ
	U = aJ
at:
	dE = m.G1
	if dE == 2 {
		goto au
	}
	V = aJ
av:
	dL = m.G1
	if dL == 0 {
		goto aw
	}
	t = bo
	W = bp
ax:
	dN = m.G1
	if dN == 0 {
		goto ay
	}
	u = W
az:
	dO = m.G1
	br = 0
	if base.B2i32(dO == br)|base.B2i32(V == br) != 0 {
		goto aA
	}
	aL = s
aB:
	dR = m.G1
	if dR == 0 {
		aa = aL
		bw = u
		bx = U
		goto aC
	}
	X = aL
	bt = u
aD:
	dS = m.G1
	if dS == 0 {
		goto aE
	}
	Y = bt
	Z = U
aF:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(V == 1) != 0 {
		goto aG
	}
	bv = X
aH:
	aa = bv
	bw = Y
	bx = Z
aC:
	dX = m.G1
	if dX == 0 {
		goto aI
	}
	aM = bw
	aN = bx
aJ:
	dY = m.G1
	if dY == 0 {
		goto aK
	}
	ab = aM
aL:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(V == 2) != 0 {
		goto aM
	}
	bz = ab
aN:
	bA = bz
aO:
	d3 = m.G1
	if d3 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ed = m.G1
	if ed == 1 {
		ap = aI
		aq = T
		ar = 2
		goto a
	}
	ac = bB
	goto D
as:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	dA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = dz
	aK = dD
	bo = dA
	bp = dB
	U = dC
	goto at
e:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aR
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aQ
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 20
	bB = 0
	goto h
au:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	V = dK
	goto av
aw:
	dM = m.G0
	bq = dM - 16
	m.G0 = bq
	t = bq
	W = 0
	goto ax
ay:
	if W != 0 {
		X = s
		bt = W
		goto aD
	}
	u = t + 12
	goto az
aA:
	bs = 1
	m.StepsLeft = b - 1
	dP = Fn12504(m, s, u, 28745364, 28745368, bs)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bs {
		aO = s
		aP = u
		aQ = U
		aR = 0
		goto e
	}
	aL = dP
	goto aB
aE:
	dT = *(*int32)(unsafe.Add(a, _consts[36]))
	Y = t + 12
	Z = dT
	goto aF
aG:
	m.StepsLeft = b - 1
	dV = Fn12531(m, X, Y, 28745364, Z)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dW = m.G1
	if dW == bu {
		aO = X
		aP = Y
		aQ = Z
		aR = bu
		goto e
	}
	bv = dV
	goto aH
aI:
	by = -1
	aM = by
	aN = base.B2i32(aa != by)
	goto aJ
aK:
	if aN != 0 {
		dZ = *(*int32)(unsafe.Add(a, _consts[37]))
		ab = dZ
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	bA = aM
	goto aO
aM:
	m.StepsLeft = b - 1
	d1 = Fn12485(m, aa, ab, aK)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		aO = aa
		aP = ab
		aQ = aN
		aR = 2
		goto e
	}
	bz = d1
	goto aN
aP:
	m.G0 = t + 16
	bB = bA
	goto h
F:
	ad = 0
	eh = m.G1
	if eh == 2 {
		goto aQ
	}
	d = f
	aS = ad
	bD = ad
	aT = ad
aR:
	eq = m.G1
	if eq == 2 {
		goto aS
	}
	w = ad
aT:
	ex = m.G1
	if ex == 0 {
		goto aU
	}
	c = bD
aV:
	ez = m.G1
	bF = 0
	if base.B2i32(ez == bF)|base.B2i32(w == bF) != 0 {
		goto aW
	}
	g = aS
aX:
	eC = m.G1
	if eC != 0 {
		goto aY
	}
	af = base.B2i32(g == -1)
aZ:
	eD = m.G1
	if eD == 0 {
		goto a0
	}
	ag = g
	x = af
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	ah = ag
a3:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(w == 1) != 0 {
		goto a4
	}
	ai = ah
a5:
	eI = m.G1
	if ai != 0 {
		goto a6
	}
	bK = 1
a7:
	if bK == 0 {
		bM = ai
		aW = x
		goto a8
	}
	bL = ai
a9:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
	aU = bL
	aV = x
bb:
	eK = m.G1
	if eK == 0 {
		goto bc
	}
bd:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(w == 2) != 0 {
		goto be
	}
bf:
	eQ = m.G1
	if eQ == 0 {
		goto bg
	}
	bM = aU
	aW = aV
a8:
	eR = m.G1
	if eR == 0 {
		goto bh
	}
	aX = d
bi:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(w == 3) != 0 {
		goto bj
	}
bk:
	eX = m.G1
	if eX == 0 {
		goto bl
	}
i:
	e7 = m.G1
	if e7 == 1 {
		ap = f
		aq = bC
		ar = 3
		goto a
	}
	goto G
aQ:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(ae)))
	en = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	d = em
	aS = eo
	bD = ep
	aT = en
	goto aR
b:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = am
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 16
	goto i
aS:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	w = ew
	goto aT
aU:
	ey = m.G0
	bE = ey - 48
	m.G0 = bE
	c = bE
	goto aV
aW:
	bG = 1
	bH = 0
	m.StepsLeft = b - 1
	eA = Fn12418(m, d, bG, bH)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bG {
		aj = d
		ak = aS
		al = aT
		am = bH
		goto b
	}
	g = eA
	goto aX
aY:
	af = aT
	goto aZ
a0:
	if af != 0 {
		aU = g
		aV = af
		goto bb
	}
	bI = g&-2 | base.B2i32(2 < d)
	ag = base.B2i32(bI == g)
	x = bI
	goto a1
a2:
	if ag != 0 {
		bL = ag
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	ah = c + 32
	goto a3
a4:
	m.StepsLeft = b - 1
	eG = Fn12418(m, d, 2, ah)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eH = m.G1
	if eH == bJ {
		aj = d
		ak = ah
		al = x
		am = bJ
		goto b
	}
	ai = eG
	goto a5
a6:
	bK = eI
	goto a7
ba:
	m.G0 = c + 48
	goto i
bc:
	m.StepsLeft = b - 1
	eL = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.StepsLeft = b - 1
	eN = Fn12540(m, eM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5066(m, 25207630, c)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		aj = d
		ak = aU
		al = aV
		am = 2
		goto b
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	eS = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.StepsLeft = b - 1
	eU = Fn12540(m, eT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aX = c + 16
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5066(m, 25207570, aX)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		aj = aX
		ak = bM
		al = aW
		am = 3
		goto b
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = j + 32
	m.StepsLeft = b
	return ao
}
func Fn6265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ah, ai, aj, ak, al, i, am, an, ao, ap, c, d, j, p, aq int32
	var ar, as, at, au, av, aw, e, ax, H, q, I, ay, az, J, aA, K int32
	var L, r, s, aB, N, t, aC, aD, aE, aF, aG, O, aH, aI, P, Q int32
	var aJ, aK, aL, aM, aN, aO, aP, R, aQ, aR, u, S, v, w, aS, T int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, U, a1, a2, a3, a4, a5, x, k int32
	var a6, a7, V, a8, W, a9, ba, X, Y, y, bb, Z, z, bc, bd, l int32
	var be, bf, bg, A, B, bh, C, bi, bj, bk, bl, bm, aa, bn, bo, ab int32
	var ac, bp, bq, br, bs, bt, bu, bv, ad, bw, bx, D, ae, E, F, by int32
	var af, bz, bA, bB, bC, bD, bE, bF, bG, ag, bH, bI, bJ, bK, bL, bM int32
	var G, bN, bO, bP, f, g, h, bQ, bR, bS, bT, bU, bV, n, bW, bX int32
	var bY int32
	o = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	c = l0
	d = l1
	j = l2
	p = l3
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	e = o
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	q = o
	I = o
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	J = q
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	r = c
	s = d
m:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(e == N) != 0 {
		goto n
	}
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	x = r
	k = s
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	W = k
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	X = x
u:
	Y = X
	y = W
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	Z = Y
	z = y
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	l = Z
z:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	A = l
	B = z
D:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	G = A
H:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	bP = m.G1
	if bP == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = am
	d = an
	j = ao
	p = ap
	goto e
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = h
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = p
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	e = aw
	goto g
h:
	H = *(*int32)(unsafe.Add(a, uint32(d+12)))
	q = H
	I = base.B2i32(H == 0)
	goto i
j:
	if I != 0 {
		Z = c
		z = d
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if az < 0 {
		A = c
		B = d
		goto D
	}
	J = base.B2i32(c == 6)
	goto k
l:
	if J != 0 {
		x = c
		k = d
		goto q
	}
	K = 2
	L = base.B2i32(c != 27)
	if c != 27 {
		Y = L
		y = K
		goto v
	}
	r = L
	s = K
	goto m
n:
	t = 0
	aC = m.G1
	if aC == 2 {
		goto L
	}
	P = t
	Q = t
M:
	aJ = m.G1
	if aJ == 2 {
		goto N
	}
	R = t
O:
	aQ = m.G1
	if aQ == 0 {
		goto P
	}
	v = P
	w = Q
Q:
	aS = m.G1
	T = 0
	if base.B2i32(aS == T)|base.B2i32(R == T) != 0 {
		goto R
	}
S:
	aU = m.G1
	if aU == 0 {
		goto T
	}
b:
	a4 = m.G1
	if a4 == 1 {
		f = r
		g = s
		h = 0
		goto a
	}
	goto o
L:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = aI
	Q = aH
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
	U = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = v
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	goto b
N:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aP
	goto O
P:
	aR = m.G0
	u = aR - 16
	m.G0 = u
	m.StepsLeft = b - 1
	S = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = S
	v = S
	w = u
	goto Q
R:
	m.StepsLeft = b - 1
	Fn10145(m, v)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto U
	}
	goto S
T:
	m.G0 = w + 16
	goto b
p:
	m.StepsLeft = b
	return j
r:
	m.StepsLeft = b - 1
	a7 = Fn6268(m, k, j, p)
	a = m.M
	b = m.StepsLeft
	V = 1
	a8 = m.G1
	if a8 == V {
		f = x
		g = k
		h = V
		goto a
	}
	W = a7
	goto s
t:
	ba = 28745332
	*(*int32)(unsafe.Add(a, _consts[29])) = 6
	X = ba
	goto u
w:
	m.StepsLeft = b
	return y
y:
	bd = *(*int32)(unsafe.Add(a, _consts[10]))
	l = bd
	goto z
A:
	m.StepsLeft = b - 1
	Fn5036(m, l, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		f = l
		g = z
		h = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	C = 0
	bi = m.G1
	if bi == 2 {
		goto V
	}
	ab = C
	ac = C
W:
	bp = m.G1
	if bp == 2 {
		goto X
	}
	ad = C
Y:
	bw = m.G1
	if bw == 0 {
		goto Z
	}
	E = ab
	F = ac
aa:
	by = m.G1
	af = 0
	if base.B2i32(by == af)|base.B2i32(ad == af) != 0 {
		goto ab
	}
ac:
	bA = m.G1
	if bA == 0 {
		goto ad
	}
c:
	bK = m.G1
	if bK == 1 {
		f = A
		g = B
		h = 3
		goto a
	}
	goto F
V:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	bo = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = bo
	ac = bn
	goto W
ae:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = F
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = E
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	goto c
X:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ad = bv
	goto Y
Z:
	bx = m.G0
	D = bx - 16
	m.G0 = D
	m.StepsLeft = b - 1
	ae = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ae
	E = ae
	F = D
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn10145(m, E)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto ae
	}
	goto ac
ad:
	m.G0 = F + 16
	goto c
G:
	bM = *(*int32)(unsafe.Add(a, _consts[10]))
	G = bM
	goto H
I:
	m.StepsLeft = b - 1
	Fn5036(m, G, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		f = G
		g = B
		h = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, ah, c, k, x int32
	var y, z, A, ai, aj, ak, al, am, an, ao, n, ap, aq, ar, B, C int32
	var D, as, E, at, F, G, H, o, i, g, d, I, J, p, au, K int32
	var av, aw, l, ax, L, N, ay, az, q, j, aA, O, r, aB, P, aC int32
	var s, t, u, aD, aE, Q, aF, v, aG, R, w, aH, S, T, U, V int32
	var W, aI, aJ, aK, aL, aM, aN, h, aO, aP, aQ int32
	e = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	c = l0
	k = l1
	x = e
	y = e
	z = e
	A = e
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	n = e
g:
	ap = m.G1
	aq = m.G1
	if aq != 0 {
		goto h
	}
	ar = m.G0
	B = 16
	C = ar - B
	m.G0 = C
	D = c + B
	as = *(*int32)(unsafe.Add(a, uint32(c+12)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&8192 != 0 {
		goto i
	}
	F = D
j:
	G = 127
	H = int32(uint32(E)>>22) & G
	o = H
	i = C
	g = F
	d = as
	I = base.B2i32(H != G)
k:
	if I != 0 {
		goto l
	}
	J = 1
m:
	p = 0
	au = m.G1
	if base.B2i32(au == p)|base.B2i32(n == p) != 0 {
		goto n
	}
	K = p
o:
	if K != 0 {
		goto p
	}
	l = o
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	j = c
s:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	s = l
	t = g
	u = d
u:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	v = j
w:
	aG = m.G1
	if aG != 0 {
		goto x
	}
	R = base.B2i32(v == k)
y:
	w = R
a:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = ac
	k = ad
	x = ae
	y = ah
	z = af
	A = ag
	goto e
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = W
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 24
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
	n = ao
	goto g
h:
	o = x
	i = y
	g = z
	d = A
	I = e
	goto k
i:
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	F = at
	goto j
l:
	J = ap
	goto m
n:
	K = J
	goto o
p:
	m.StepsLeft = b - 1
	av = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		S = c
		T = o
		U = g
		V = d
		W = 0
		goto b
	}
	l = av
	goto q
r:
	L = 0
	if l < L {
		q = L
		goto c
	}
	N = l & 16777215
	ay = *(*int32)(unsafe.Add(a, _consts[38]))
	if ay <= N {
		q = 0
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(N<<4)+uint32(_consts[39])))
	q = az
c:
	j = q
	goto s
t:
	O = 0
	if d == O {
		w = O
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	if r != 1 {
		P = d - 1
		aC = base.I32_rem_s(P, r)
		s = g + (P - aC)
		t = g + d
		u = i + 12
		goto u
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(g+d-1))))
	w = base.B2i32(k == aB)
	goto a
v:
	m.StepsLeft = b - 1
	aE = Fn4606(m, s, t, u, j)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aF = m.G1
	if aF == Q {
		S = j
		T = s
		U = t
		V = u
		W = Q
		goto b
	}
	v = aE
	goto w
x:
	R = v
	goto y
z:
	m.G0 = i + 16
	m.StepsLeft = b
	return w
}
func Fn6341(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aW, aX, aY, aZ, a0, f, a1, a2, a3, a4, a5, a6, c, L, aj int32
	var ak, N, O, a7, a8, a9, ba, bb, bc, bd, i, be, bf, al, bg, p int32
	var bh, q, bi, am, r, bj, P, g, an, ao, ap, aq, Q, ar, as, at int32
	var R, au, av, bk, j, aw, d, k, bl, ax, s, bm, bn, bo, bp, bq int32
	var S, br, bs, bt, ay, az, aA, bu, bv, bw, bx, by, bz, bA, aB, bB int32
	var bC, aC, bD, t, T, l, bE, aD, aE, bF, bG, bH, aF, aG, bI, bJ int32
	var aH, U, aI, u, V, bK, aJ, bL, bM, aK, bN, v, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, W, bW, bX, bY, aL, bZ, w, b0, aM, n, o, b1 int32
	var b2, b3, b4, x, b5, X, b6, b7, aN, b8, y, z, b9, Y, ca, cb int32
	var cc, cd, ce, A, cf, cg, ch, ci, B, Z, aO, aP, cj, ck, cl, cm int32
	var cn, co, cp, aQ, cq, cr, cs, aa, ab, ct, aR, cu, cv, aS, cw, cx int32
	var cy, cz, cA, cB, cC, C, cD, cE, cF, aT, cG, ac, cH, cI, ad, ae int32
	var cJ, cK, cL, cM, cN, cO, D, cP, cQ, cR, cS, af, ag, ah, ai, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, aU, aV, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, E, da, db, dc, dd, de, F, G, H, I, J, K, df, dg int32
	var dh, di, dj, dk, h, dl, dm, dn int32
	_ = c1
	e = 0
	aW = m.G1
	if aW == 2 {
		goto i
	}
	c = l0
	L = e
	aj = e
	ak = e
	N = e
	O = e
j:
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	i = e
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	d = aj
	k = ak
n:
	bl = m.G1
	ax = 0
	if base.B2i32(bl == ax)|base.B2i32(i == ax) != 0 {
		goto o
	}
	w = L
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	n = N
	o = O
r:
	b1 = m.G1
	if b1 == 0 {
		goto s
	}
	x = w
t:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	aN = c
v:
	b8 = m.G1
	if b8 == 0 {
		goto e
	}
	y = aN
	z = x
w:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ac = y
y:
	cH = m.G1
	if cH == 0 {
		goto z
	}
	ad = ac
	ae = d
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
e:
	de = m.G1
	if de == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = a1
	L = a5
	aj = a6
	ak = a2
	N = a3
	O = a4
	goto j
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = K
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 24
	m.StepsLeft = b
	return
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	i = bd
	goto l
m:
	bf = m.G0
	al = bf - 16
	m.G0 = al
	if c&3 == 0 {
		g = c
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bg == 0 {
		goto E
	}
	p = c + 1
	if p&3 == 0 {
		g = p
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bh == 0 {
		j = p
		goto c
	}
	q = c + 2
	if q&3 == 0 {
		g = q
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bi == 0 {
		j = q
		goto c
	}
	am = 3
	r = c + am
	if r&am == 0 {
		g = r
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bj == 0 {
		j = r
		goto c
	}
	P = c + 4
	if P&3 != 0 {
		j = P
		goto c
	}
	g = P
b:
	an = g - 5
	ao = g - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 4
	aq = an + ap
	Q = ao + ap
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	as = -2139062144
	if (16843008-ar|ar)&as == as {
		an = aq
		ao = Q
		goto F
	}
	at = aq
	R = Q
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 1
	av = at + au
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bk != 0 {
		at = av
		R = R + au
		goto G
	}
	j = av
c:
	aw = j - c
H:
	d = aw
	k = al
	goto n
E:
	aw = 0
	goto H
o:
	s = 0
	bm = m.G1
	if bm == 2 {
		goto I
	}
	ay = s
	az = s
	aA = s
J:
	bu = m.G1
	if bu == 2 {
		goto K
	}
	aB = s
L:
	bB = m.G1
	if bB == 0 {
		goto M
	}
	t = ay
	T = az
	l = aA
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	u = t
	V = T
P:
	bK = m.G1
	aJ = 0
	if base.B2i32(bK == aJ)|base.B2i32(aB == aJ) != 0 {
		goto Q
	}
	aK = V
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
T:
	v = u
d:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = m.G1
	if bZ == 1 {
		F = c
		G = L
		H = d
		I = N
		J = O
		K = 0
		goto a
	}
	w = aL
	goto p
I:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	bs = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ay = br
	az = bt
	aA = bs
	goto J
V:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = l
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 12
	aL = 0
	goto f
K:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aB = bA
	goto L
M:
	bC = m.G0
	aC = bC - 16
	m.G0 = aC
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	t = 28502788
	T = bD
	l = aC
	goto N
O:
	if T != 0 {
		v = t
		goto d
	}
	m.StepsLeft = b - 1
	aD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	bG = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+32)))
	if bF == bH {
		v = t
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if aF != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	aG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aG
	bI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	aH = bJ
X:
	U = aH + 308
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if aI != 0 {
		v = U
		goto d
	}
	u = U
	V = aI
	goto P
W:
	aH = aF
	goto X
Q:
	m.StepsLeft = b - 1
	bL = Fn6351(m)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto V
	}
	aK = bL
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	goto T
U:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	m.G0 = l + 16
	aL = bP
	goto f
q:
	aM = *(*int32)(unsafe.Add(a, _consts[40]))
	n = base.B2i32(w == aM)
	o = aM
	goto r
s:
	if n == 0 {
		goto Y
	}
Z:
	b4 = *(*int32)(unsafe.Add(a, _consts[41]))
	x = b4
	goto t
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	if 0 <= b3 {
		y = c
		z = w
		goto w
	}
	goto Z
u:
	X = 1
	m.StepsLeft = b - 1
	b6 = Fn12637(m, c, X, d, x)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == X {
		F = c
		G = x
		H = d
		I = n
		J = o
		K = X
		goto a
	}
	aN = b6
	goto v
x:
	Y = 0
	ca = m.G1
	if ca == 2 {
		goto aa
	}
	B = y
	Z = d
	aO = Y
	aP = Y
ab:
	cj = m.G1
	if cj == 2 {
		goto ac
	}
	aQ = Y
ad:
	cq = m.G1
	if cq == 0 {
		goto ae
	}
	aa = aO
	ab = aP
af:
	ct = m.G1
	aR = 0
	if base.B2i32(ct == aR)|base.B2i32(aQ == aR) != 0 {
		goto ag
	}
	aS = B
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cG = m.G1
	if cG == 1 {
		F = y
		G = z
		H = d
		I = n
		J = o
		K = 2
		goto a
	}
	ac = aT
	goto y
aa:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = cf
	Z = cg
	aO = ci
	aP = ch
	goto ab
aj:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	aT = 0
	goto g
ac:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aQ = cp
	goto ad
ae:
	cr = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	cs = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aa = cr
	ab = cs
	goto af
ag:
	m.StepsLeft = b - 1
	cu = Fn9473(m, aa, B, Z, ab)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aj
	}
	aS = cu
	goto ah
ai:
	aT = aS
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac
	cI = *(*int32)(unsafe.Add(a, _consts[42]))
	ad = cI
	ae = k + 12
	goto A
B:
	cK = m.G1
	if cK == 2 {
		goto ak
	}
	af = z
	ag = ad
	ah = 1
	ai = ae
al:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto am
	}
	aU = 0
an:
	if base.B2i32(cT == 0)|base.B2i32(aU == 0) != 0 {
		goto ao
	}
ap:
	c3 = m.G1
	if c3 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		F = ad
		G = z
		H = ae
		I = n
		J = o
		K = 3
		goto a
	}
	goto e
ak:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	af = cP
	ag = cQ
	ah = cR
	ai = cS
	goto al
aq:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(E))) = af
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ai
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	goto h
am:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aU = c0
	goto an
ao:
	aV = 1
	m.StepsLeft = b - 1
	c1 = Fn10867(m, af, ag, ah, ai, aV)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == aV {
		goto aq
	}
	goto ap
C:
	m.G0 = k + 16
	goto D
}
func Fn6380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL, c, i, r int32
	var s, t, L, aM, aN, aO, aP, aQ, aR, aS, j, aT, ad, aU, aV, k int32
	var aW, u, aX, ae, aY, aZ, af, N, ag, a0, a1, l, v, n, a2, a3 int32
	var O, a4, a5, a6, a7, a8, ah, a9, ba, e, ai, bb, bc, bd, be, bf int32
	var bg, bh, P, bi, aj, w, ak, bj, x, bk, al, bl, bm, Q, bn, o int32
	var am, bo, bp, R, bq, br, an, bs, ao, bt, ap, aq, ar, bu, bv, bw int32
	var bx, by, bz, as, bA, bB, bC, S, at, bD, y, bE, au, f, g, bF int32
	var T, bG, U, av, bH, z, V, A, bI, bJ, bK, W, bL, p, B, C int32
	var D, bM, aw, bN, bO, bP, bQ, bR, X, bS, bT, bU, E, Y, Z, bV int32
	var bW, bX, bY, bZ, b0, b1, aa, b2, ax, b3, b4, ab, b5, ay, b6, b7 int32
	var az, aA, b8, b9, ca, cb, cc, cd, ac, ce, cf, cg, ch, ci, F, G int32
	var H, I, J, K, cj, ck, cl, cm, cn, co, h, cp, cq, cr int32
	q = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	c = l0
	i = l1
	r = l2
	s = q
	t = q
	L = q
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	j = q
j:
	aT = m.G1
	ad = 0
	if base.B2i32(aT == ad)|base.B2i32(j == ad) != 0 {
		goto k
	}
	k = L
l:
	aW = m.G1
	if aW != 0 {
		goto m
	}
	u = base.B2i32(c <= 0)
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	l = u
	v = s
	n = t
p:
	a2 = m.G1
	if a2|v == 0 {
		goto q
	}
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	y = v
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	f = c
	g = y
d:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	z = f
	V = l
	A = n
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	W = z
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	p = W
	B = V
	C = g
	D = A
b:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aG
	i = aL
	r = aH
	s = aI
	t = aJ
	L = aK
	goto h
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = K
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	m.StepsLeft = b
	return 0
i:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	j = aS
	goto j
k:
	m.StepsLeft = b - 1
	aU = Fn7591(m, r)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		F = c
		G = r
		H = s
		I = t
		J = L
		K = 0
		goto a
	}
	k = aU
	goto l
m:
	u = r
	goto n
o:
	if u != 0 {
		p = c
		B = u
		C = s
		D = t
		goto b
	}
	ae = 2
	aY = *(*int32)(unsafe.Add(a, uint32(c<<(uint(ae)%32)+i-4)))
	aZ = m.G0
	af = 16
	N = aZ - af
	m.G0 = N
	m.StepsLeft = b - 1
	ag = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ag
	a0 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	a1 = Fn10780(m, a0)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + af
	l = aY
	v = a1
	n = ae
	goto p
q:
	f = c
	g = 2
	goto d
r:
	O = 0
	a4 = m.G1
	if a4 == 2 {
		goto C
	}
	e = l
	ai = O
D:
	bb = m.G1
	if bb == 2 {
		goto E
	}
	P = O
F:
	bi = m.G1
	if bi == 0 {
		goto G
	}
	w = ai
	ak = O
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
	x = w
J:
	bk = m.G1
	al = 0
	if base.B2i32(bk == al)|base.B2i32(P == al) != 0 {
		goto K
	}
	Q = e
L:
	bn = m.G1
	if bn == 0 {
		goto M
	}
	o = Q
	am = x
N:
	bo = m.G1
	if bo == 0 {
		goto O
	}
	R = am
P:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(P == 1) != 0 {
		goto Q
	}
	ao = o
R:
	bt = m.G1
	if bt == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 1
	bD = m.G1
	if bD == at {
		F = c
		G = l
		H = v
		I = n
		J = k
		K = at
		goto a
	}
	y = S
	goto s
C:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ba = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e = a9
	ai = ba
	goto D
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ar
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	S = 0
	goto c
E:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	P = bh
	goto F
G:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	w = aj
	ak = aj & 32768
	goto H
I:
	if ak != 0 {
		o = e
		am = w
		goto N
	}
	x = int32(uint32(w)>>16) & 15
	goto J
K:
	m.StepsLeft = b - 1
	bl = Fn5956(m, e, x)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		ap = e
		aq = x
		ar = 0
		goto e
	}
	Q = bl
	goto L
M:
	S = Q
	goto c
O:
	bp = *(*int32)(unsafe.Add(a, uint32(o+28)))
	R = bp
	goto P
Q:
	m.StepsLeft = b - 1
	br = Fn5956(m, o, R)
	a = m.M
	b = m.StepsLeft
	an = 1
	bs = m.G1
	if bs == an {
		ap = o
		aq = R
		ar = an
		goto e
	}
	ao = br
	goto R
S:
	S = ao
	goto c
t:
	au = c - 1
	if au != 0 {
		f = au
		g = y
		goto d
	}
	p = 0
	B = l
	C = y
	D = n
	goto b
u:
	T = 1
	if 2 <= uint32(f) {
		goto T
	}
	U = n
	av = T
U:
	if av != f {
		p = f
		B = T
		C = g
		D = U
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	z = bH
	V = T
	A = U
	goto v
T:
	bG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	U = bG
	av = 2
	goto U
w:
	m.StepsLeft = b - 1
	bJ = Fn6507(m, k, z, A, g)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		F = z
		G = V
		H = g
		I = A
		J = k
		K = 2
		goto a
	}
	W = bJ
	goto x
y:
	m.StepsLeft = b
	return W
z:
	aw = 2
	bN = m.G1
	if bN == aw {
		goto V
	}
	E = p
	Y = 1
	Z = aw
W:
	bV = m.G1
	if bV == 2 {
		goto X
	}
	aa = 0
Y:
	b2 = m.G1
	ax = 0
	if base.B2i32(b2 == ax)|base.B2i32(aa == ax) != 0 {
		goto Z
	}
	ab = E
aa:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(aa == 1) != 0 {
		goto ab
	}
ac:
	b7 = m.G1
	if b7 == 0 {
		goto ad
	}
ae:
	ch = m.G1
	if ch == 1 {
		F = p
		G = B
		H = C
		I = D
		J = k
		K = 3
		goto a
	}
	goto A
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	bT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(X)+8))
	E = bS
	Y = bT
	Z = bU
	goto W
f:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aA
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = az
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Z
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	goto ae
X:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aa = b1
	goto Y
Z:
	m.StepsLeft = b - 1
	b3 = Fn10800(m, E, Y, Z)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		az = E
		aA = 0
		goto f
	}
	ab = b3
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5210(m, ab)
	a = m.M
	b = m.StepsLeft
	ay = 1
	b6 = m.G1
	if b6 == ay {
		az = ab
		aA = ay
		goto f
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6397(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO, J, c, ah, ai int32
	var g, aP, aQ, aR, aS, aT, aU, aV, h, aW, aX, aj, n, d, aY, ak int32
	var al, am, K, aZ, an, o, a0, a1, a2, a3, a4, i, a5, a6, a7, a8 int32
	var a9, e, p, L, ao, N, ba, bb, bc, bd, be, bf, bg, q, bh, bi int32
	var r, s, t, bj, ap, bk, bl, u, bm, aq, bn, bo, bp, O, v, P int32
	var w, bq, br, ar, bs, x, bt, bu, as, bv, Q, R, S, T, bw, bx int32
	var by, bz, bA, bB, j, bC, bD, bE, at, bF, U, bG, y, bH, z, bI int32
	var bJ, bK, au, bL, av, V, bM, A, bN, W, bO, bP, bQ, bR, bS, B int32
	var bT, bU, bV, bW, C, X, aw, ax, bX, bY, bZ, b0, b1, b2, b3, ay int32
	var b4, b5, b6, Y, Z, b7, az, b8, b9, aA, ca, cb, cc, cd, ce, cf int32
	var cg, D, ch, ci, cj, aB, ck, aC, aa, cl, cm, ab, ac, cn, co, cp int32
	var cq, cr, cs, E, ct, cu, cv, cw, ad, ae, af, ag, cx, cy, cz, cA int32
	var cB, cC, cD, cE, aD, aE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, F int32
	var cO, cP, cQ, cR, cS, G, H, I, cT, cU, cV, cW, cX, cY, k, cZ int32
	var c0, c1 int32
	_ = cF
	l = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	J = l0
	c = l1
	ah = l
	ai = l
	g = l
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	h = l
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	n = ah
	d = ai
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	K = n
n:
	aZ = m.G1
	an = 0
	if base.B2i32(aZ == an)|base.B2i32(h == an) != 0 {
		goto o
	}
	U = K
p:
	bG = m.G1
	if bG == 0 {
		aa = U
		goto q
	}
	y = U
b:
	bH = m.G1
	if bH != 0 {
		goto r
	}
	z = base.B2i32(c&1 == 0)
s:
	bI = m.G1
	if z|bI != 0 {
		goto t
	}
	V = c >> 1
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	A = V
w:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	aC = A
y:
	aa = aC
q:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	ab = aa
	ac = g
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = aK
	c = aO
	ah = aL
	ai = aM
	g = aN
	goto h
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = I
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = H
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	m.StepsLeft = b
	return 0
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	h = aV
	goto j
k:
	aX = m.G0
	aj = aX - 16
	m.G0 = aj
	n = base.B2i32(c == 0)
	d = aj
	goto l
m:
	if n != 0 {
		y = n
		goto b
	}
	ak = c & 3
	if ak != 0 {
		y = ak
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = base.B2i32(al&31 != 5)
	if al&31 != 5 {
		y = am
		goto b
	}
	K = am
	goto n
o:
	o = 0
	a0 = m.G1
	if a0 == 2 {
		goto E
	}
	e = c
	p = o
	L = 1
	ao = o
	N = o
F:
	ba = m.G1
	if ba == 2 {
		goto G
	}
	q = o
H:
	bh = m.G1
	if bh == 0 {
		goto I
	}
	s = L
	t = ao
J:
	bj = m.G1
	ap = 0
	if base.B2i32(bj == ap)|base.B2i32(q == ap) != 0 {
		goto K
	}
	u = p
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
	v = u
	P = s
	w = N
N:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(q == 1) != 0 {
		goto O
	}
	x = P
P:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(q == 2) != 0 {
		goto Q
	}
R:
	as = x
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		G = K
		H = g
		I = 0
		goto a
	}
	U = at
	goto p
E:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = a5
	p = a9
	L = a6
	ao = a7
	N = a8
	goto F
c:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = T
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	at = 0
	goto d
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	q = bg
	goto H
I:
	bi = m.G0
	r = bi - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	s = r + 12
	t = r
	goto J
K:
	m.StepsLeft = b - 1
	bk = Fn9592(m, e, p, s)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		Q = p
		R = s
		S = N
		T = 0
		goto c
	}
	u = bk
	goto L
M:
	if u == 0 {
		goto U
	}
	aq = e + 16
	bn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bo&32 != 0 {
		goto V
	}
	O = aq
W:
	v = u - O
	P = O
	w = bn
	goto N
U:
	as = 2
	goto S
V:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	O = bp
	goto W
O:
	m.StepsLeft = b - 1
	br = Fn9591(m, e, v, w)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bs = m.G1
	if bs == ar {
		Q = v
		R = P
		S = w
		T = ar
		goto c
	}
	x = br
	goto P
Q:
	m.StepsLeft = b - 1
	Fn9571(m, x, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		Q = v
		R = x
		S = w
		T = 2
		goto c
	}
	goto R
T:
	m.G0 = t + 16
	at = as
	goto d
r:
	z = y
	goto s
t:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
	av = z
Y:
	V = av
	goto u
X:
	m.StepsLeft = b - 1
	bK = Fn7407(m, c)
	a = m.M
	b = m.StepsLeft
	au = 1
	bL = m.G1
	if bL == au {
		G = z
		H = g
		I = au
		goto a
	}
	av = bK
	goto Y
v:
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(V)
	A = d + 11
	goto w
x:
	W = 0
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	C = A
	X = 1
	aw = W
	ax = W
aa:
	bX = m.G1
	if bX == 2 {
		goto ab
	}
	ay = W
ac:
	b4 = m.G1
	if b4 == 0 {
		goto ad
	}
	Y = aw
	Z = ax
ae:
	b7 = m.G1
	az = 0
	if base.B2i32(b7 == az)|base.B2i32(ay == az) != 0 {
		goto af
	}
	aA = C
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G1
	if ck == 1 {
		G = A
		H = g
		I = 2
		goto a
	}
	aC = aB
	goto y
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bT
	X = bU
	aw = bW
	ax = bV
	goto aa
ai:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Y
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	aB = 0
	goto e
ab:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ay = b3
	goto ac
ad:
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	b6 = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	Y = b5
	Z = b6
	goto ae
af:
	m.StepsLeft = b - 1
	b8 = Fn9473(m, Y, C, X, Z)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ai
	}
	aA = b8
	goto ag
ah:
	aB = aA
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	cm = *(*int32)(unsafe.Add(a, _consts[42]))
	ab = cm
	ac = d + 12
	goto A
B:
	co = m.G1
	if co == 2 {
		goto aj
	}
	ad = J
	ae = ab
	af = 1
	ag = ac
ak:
	cx = m.G1
	cy = m.G1
	if cy == 2 {
		goto al
	}
	aD = 0
am:
	if base.B2i32(cx == 0)|base.B2i32(aD == 0) != 0 {
		goto an
	}
ao:
	cH = m.G1
	if cH == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		G = ab
		H = ac
		I = 3
		goto a
	}
	goto C
aj:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(E)))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ad = ct
	ae = cu
	af = cv
	ag = cw
	goto ak
ap:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ag
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	goto f
al:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aD = cE
	goto am
an:
	aE = 1
	m.StepsLeft = b - 1
	cF = Fn10867(m, ad, ae, af, ag, aE)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == aE {
		goto ap
	}
	goto ao
D:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
}
func Fn6444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, t, Q, R, c, h, S, T, U, V, W int32
	var X, Y, d, Z, j, aa, ab, u, v, w, k, ac, x, ad, ae, e int32
	var af, y, ag, z, ah, A, ai, aj, B, ak, al, i, am, an, ao, l int32
	var ap, n, aq, ar, as, at, au, C, av, aw, D, E, ax, ay, az, aA int32
	var aB, aC, aD, F, aE, aF, o, G, p, q, aG, H, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, I, aP, aQ, aR, aS, aT, aU, r, aV, aW, aX, f int32
	var g, aY, aZ, a0, a1, a2, a3, J, a4, a5, a6 int32
	s = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	h = l1
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	d = s
g:
	Z = m.G1
	if Z != 0 {
		goto h
	}
	j = base.B2i32(c == 0)
i:
	aa = m.G1
	ab = m.G1
	if ab != 0 {
		goto j
	}
	if j != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&2048 != 0 {
		goto b
	}
	v = base.B2i32(u&16415 != 16389)
k:
	if v != 0 {
		goto l
	}
	w = 1
m:
	k = 0
	ac = m.G1
	if base.B2i32(ac == k)|base.B2i32(d == k) != 0 {
		goto n
	}
	x = k
o:
	if x != 0 {
		goto p
	}
q:
	ae = m.G1
	if ae == 0 {
		goto r
	}
b:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	B = c
v:
	ak = m.G1
	if ak == 0 {
		goto w
	}
	i = B
x:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	ao = m.G1
	if ao == 0 {
		goto A
	}
	l = i
B:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
	r = l
F:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	R = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = Q
	h = R
	goto e
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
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
	d = Y
	goto g
h:
	j = s
	goto i
j:
	v = j
	goto k
l:
	w = aa
	goto m
n:
	x = w
	goto o
p:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		f = c
		g = 0
		goto a
	}
	goto q
r:
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		B = e
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if af < 0 {
		l = e
		goto B
	}
	y = e + 12
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if h&-3 != 0 {
		goto J
	}
	z = 65536
K:
	*(*int32)(unsafe.Add(a, uint32(y))) = ag&-65537 | z
	m.StepsLeft = b
	return h
J:
	z = 0
	goto K
s:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		f = c
		g = A
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	i = al
	goto x
y:
	m.StepsLeft = b - 1
	Fn5036(m, i, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		f = i
		g = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = 0
	aq = m.G1
	if aq == 2 {
		goto L
	}
	D = n
	E = n
M:
	ax = m.G1
	if ax == 2 {
		goto N
	}
	F = n
O:
	aE = m.G1
	if aE == 0 {
		goto P
	}
	p = D
	q = E
Q:
	aG = m.G1
	H = 0
	if base.B2i32(aG == H)|base.B2i32(F == H) != 0 {
		goto R
	}
S:
	aI = m.G1
	if aI == 0 {
		goto T
	}
c:
	aS = m.G1
	if aS == 1 {
		f = l
		g = 3
		goto a
	}
	goto D
L:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	aw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = aw
	E = av
	goto M
U:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = p
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	goto c
N:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = aD
	goto O
P:
	aF = m.G0
	o = aF - 16
	m.G0 = o
	m.StepsLeft = b - 1
	G = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	p = G
	q = o
	goto Q
R:
	m.StepsLeft = b - 1
	Fn10145(m, p)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto U
	}
	goto S
T:
	m.G0 = q + 16
	goto c
E:
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	r = aU
	goto F
G:
	m.StepsLeft = b - 1
	Fn5036(m, r, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		f = r
		g = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6636(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, R, S, T, U, V, g, W, X, Y, Z, aa, c, E, F, h int32
	var i, ab, ac, ad, ae, af, ag, ah, n, ai, aj, G, e, d, ak, al int32
	var H, I, w, o, j, am, p, x, y, an, J, ao, ap, K, aq, L int32
	var ar, N, q, r, s, as, at, O, au, P, av, aw, Q, k, t, u int32
	var v, ax, ay, az, z, A, B, C, D, aA, aB, aC, aD, aE, aF, l int32
	var aG, aH, aI int32
	f = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	E = f
	F = f
	h = f
	i = f
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	n = f
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	e = E
	d = F
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	w = e
	o = h
	j = i
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	y = w
l:
	an = m.G1
	J = 0
	if base.B2i32(an == J)|base.B2i32(n == J) != 0 {
		goto m
	}
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	K = y
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	q = c
	r = K
	s = o
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	P = q
t:
	av = m.G1
	if av == 0 {
		goto u
	}
	k = P
	t = r
	u = s
	v = j
a:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	az = m.G1
	if az == 0 {
		goto x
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
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = W
	E = aa
	F = X
	h = Y
	i = Z
	goto d
b:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = D
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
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
	n = ah
	goto f
g:
	aj = m.G0
	G = aj - 16
	m.G0 = G
	e = base.B2i32(c == 0)
	d = G
	goto h
i:
	if e != 0 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	if c&3 != 0 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&31 != 12 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	w = I
	o = I
	j = H
	goto j
k:
	p = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 27750592 {
		K = p
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if x != 0 {
		p = x
		goto y
	}
	y = x
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, o, 27750592)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		z = c
		A = y
		B = o
		C = j
		D = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if j&1 == 0 {
		goto z
	}
	N = L
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = N
	r = d + 12
	s = d + 8
	goto r
z:
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ar
	goto A
s:
	m.StepsLeft = b - 1
	at = Fn6597(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	O = 1
	au = m.G1
	if au == O {
		z = q
		A = r
		B = s
		C = j
		D = O
		goto b
	}
	P = at
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	if aw != 0 {
		goto B
	}
	Q = 6
C:
	m.StepsLeft = b
	return Q
B:
	Q = 0
	goto C
v:
	m.StepsLeft = b - 1
	Fn5077(m, k, 25218793)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		z = k
		A = t
		B = u
		C = v
		D = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6642(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aT, aU, aV, aW, aX, s, aY, aZ, a0, a1, c, k, ar, l, a2 int32
	var a3, a4, a5, a6, a7, a8, t, a9, e, ba, bb, as, at, O, f, n int32
	var bc, u, P, Q, bd, au, be, bf, av, bg, aw, bh, R, bi, g, ax int32
	var bj, ay, bk, S, bl, v, bm, bn, bo, bp, bq, w, br, bs, bt, bu int32
	var x, T, az, U, bv, bw, bx, by, bz, bA, bB, y, bC, bD, z, bE int32
	var aA, V, h, i, j, bF, d, bG, aB, aC, A, o, B, W, bH, C int32
	var X, Y, bI, aD, bJ, bK, Z, bL, aE, bM, D, bN, aa, aF, aG, ab int32
	var aH, aI, aJ, bO, aK, ac, ad, ae, bP, bQ, E, bR, aL, bS, bT, p int32
	var F, G, H, bU, bV, bW, af, ag, ah, ai, aj, bX, bY, bZ, b0, b1 int32
	var b2, I, b3, b4, b5, aM, aN, b6, ak, b7, aO, aP, aQ, aR, aS, al int32
	var b8, q, J, K, L, b9, ca, cb, am, an, ao, ap, aq, cc, cd, ce int32
	var cf, cg, ch, N, ci, cj, ck int32
	r = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	c = l0
	k = r
	ar = r
	l = r
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	t = r
i:
	a9 = m.G1
	if a9 != 0 {
		goto j
	}
	e = base.B2i32(c == 0)
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	O = k
	f = e
	n = l
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	Q = O
o:
	bd = m.G1
	au = 0
	if base.B2i32(bd == au)|base.B2i32(t == au) != 0 {
		goto p
	}
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	av = Q
s:
	bg = m.G1
	if bg != 0 {
		goto t
	}
	aw = c + 20
	if n&1 == 0 {
		goto u
	}
	R = aw
v:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(R+9))))
	g = R
	ax = base.B2i32(bi&2 == 0)
w:
	bj = m.G1
	if ax|bj == 0 {
		goto x
	}
	S = av
y:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	ak = g
A:
	b7 = m.G1
	if b7 != 0 {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if aO != 0 {
		goto C
	}
	aP = 0
D:
	aQ = aO
	aR = aP
E:
	aS = aQ
	al = aR
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	q = aS
	J = al
	K = f
	L = n
a:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(t == 2) != 0 {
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
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aY
	k = a1
	ar = aZ
	l = a0
	goto g
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aq
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(N))) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ap
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	m.StepsLeft = b
	return 0
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	t = a8
	goto i
j:
	e = ar
	goto k
l:
	if e != 0 {
		q = c
		J = k
		K = e
		L = l
		goto a
	}
	if c&3 != 0 {
		q = c
		J = k
		K = e
		L = l
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 != 12 {
		q = c
		J = k
		K = e
		L = l
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	O = at
	f = at
	n = as
	goto m
n:
	u = O
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27750592 {
		av = u
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if P != 0 {
		u = P
		goto K
	}
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, f, 27750592)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		am = c
		an = Q
		ao = f
		ap = n
		aq = 0
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g = c
	ax = f
	goto w
u:
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	R = bh
	goto v
x:
	ay = 0
	bk = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bk == 2 {
		aS = g
		al = ay
		goto F
	}
	S = ay
	goto y
z:
	v = 0
	bm = m.G1
	if bm == 2 {
		goto L
	}
	x = g
	T = v
	az = v
	U = v
M:
	bv = m.G1
	if bv == 2 {
		goto N
	}
	y = v
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
	z = az
Q:
	bE = m.G1
	if z != 0 {
		goto R
	}
	aA = 1
S:
	if aA != 0 {
		goto T
	}
	ab = x
	aH = T
	aI = z
	aJ = U
U:
	bO = m.G1
	if bO == 0 {
		goto V
	}
	aK = ab
	ac = aH
	ad = aI
	ae = aJ
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
	E = aK
Y:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(y == 1) != 0 {
		goto Z
	}
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	p = E
	F = ac
	G = ad
	H = ae
c:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(y == 2) != 0 {
		goto ac
	}
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	b6 = m.G1
	if b6 == aN {
		am = g
		an = S
		ao = f
		ap = n
		aq = aN
		goto b
	}
	ak = aM
	goto A
L:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = br
	T = bu
	az = bs
	U = bt
	goto M
d:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aj
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(I))) = af
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ag
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aM = 0
	goto e
N:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	y = bB
	goto O
P:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(x+9))))
	z = base.B2i32(bD&2 == 0)
	goto Q
R:
	aA = bE
	goto S
T:
	V = x
	h = T
	i = z
	j = U
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = m.G1
	if bF == 0 {
		goto ag
	}
	A = V
	o = h
	B = i
	W = j
ah:
	bH = m.G1
	if bH == 0 {
		goto ai
	}
	Y = W
aj:
	bI = m.G1
	aD = 0
	if base.B2i32(bI == aD)|base.B2i32(y == aD) != 0 {
		goto ak
	}
al:
	bK = m.G1
	if bK == 0 {
		goto am
	}
	Z = Y
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	aF = A
	aG = B
ap:
	ab = aF
	aH = o
	aI = aG
	aJ = Z
	goto U
ag:
	d = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if d == 2 {
		aK = d
		ac = h
		ad = i
		ae = j
		goto W
	}
	if d == 0 {
		p = d
		F = h
		G = i
		H = j
		goto c
	}
	if d&3 != 0 {
		p = d
		F = h
		G = i
		H = j
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&31 != 12 {
		p = d
		F = h
		G = i
		H = j
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = aB & -2
	A = d
	o = aB
	B = aC
	W = aC
	goto ah
ai:
	C = W
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27750592 {
		Z = C
		goto an
	}
	X = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if X != 0 {
		C = X
		goto aq
	}
	Y = X
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5076(m, B, 27750592)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		af = A
		ag = o
		ah = B
		ai = Y
		aj = 0
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aE = A + 20
	if o&1 == 0 {
		goto ar
	}
	D = aE
as:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(D+9))))
	aa = bN & 2
	if aa != 0 {
		V = D
		h = o
		i = aa
		j = Z
		goto af
	}
	aF = D
	aG = aa
	goto ap
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	D = bM
	goto as
V:
	aM = ab
	goto e
X:
	bQ = *(*int32)(unsafe.Add(a, _consts[43]))
	E = bQ
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5036(m, E, 25376574, 0)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bS = m.G1
	if bS == aL {
		af = E
		ag = ac
		ah = ad
		ai = ae
		aj = aL
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn5077(m, p, 25218793)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		af = p
		ag = F
		ah = G
		ai = H
		aj = 2
		goto d
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aQ = ak
	aR = S
	goto E
C:
	aP = 6
	goto D
G:
	m.StepsLeft = b
	return al
H:
	m.StepsLeft = b - 1
	Fn5077(m, q, 25218793)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		am = q
		an = J
		ao = K
		ap = L
		aq = 2
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, ag, c, k, l int32
	var H, I, w, ah, ai, aj, ak, al, am, an, i, ao, ap, J, d, n int32
	var aq, f, g, ar, K, as, at, au, o, av, aw, p, ax, ay, L, az int32
	var x, aA, N, aB, aC, O, y, aD, q, aE, aF, aG, z, aH, A, P int32
	var Q, aI, R, aJ, aK, aL, aM, aN, B, aO, aP, aQ, r, C, D, aR int32
	var aS, aT, aU, aV, aW, aX, E, aY, S, aZ, a0, F, a1, T, a2, a3 int32
	var U, V, a4, a5, a6, a7, a8, a9, G, ba, bb, bc, bd, be, s, t int32
	var u, v, bf, bg, bh, bi, bj, bk, h, bl, bm, bn int32
	_ = as
	j = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	c = l0
	k = l1
	l = l2
	H = j
	I = j
	w = j
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	i = j
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	d = H
	n = I
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	f = n
	g = w
j:
	ar = m.G1
	K = 0
	if base.B2i32(ar == K)|base.B2i32(i == K) != 0 {
		goto k
	}
l:
	au = m.G1
	if au != 0 {
		goto m
	}
	o = base.B2i32(c != 3)
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	p = o
p:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	x = p
r:
	aA = m.G1
	if aA == 0 {
		y = x
		goto s
	}
	N = x
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	O = N
v:
	y = O
s:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	q = y
x:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	z = q
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	A = z
	P = f
	Q = g
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 3) != 0 {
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
c:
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
	c = ab
	k = ag
	l = ac
	H = ad
	I = ae
	w = af
	goto d
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = v
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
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
	J = ap - 16
	m.G0 = J
	d = J
	n = base.B2i32(4 <= uint32(c))
	goto h
i:
	if n != 0 {
		A = c
		P = n
		Q = w
		goto B
	}
	f = d + 4
	g = d + 8
	goto j
k:
	m.StepsLeft = b - 1
	as = Fn6677(m, l, c, k, f, g)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		s = c
		t = f
		u = g
		v = 0
		goto a
	}
	goto l
m:
	o = c
	goto n
o:
	if o != 0 {
		N = o
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k+8)))
	p = aw
	goto p
q:
	m.StepsLeft = b - 1
	ay = Fn4567(m, p)
	a = m.M
	b = m.StepsLeft
	L = 1
	az = m.G1
	if az == L {
		s = p
		t = f
		u = g
		v = L
		goto a
	}
	x = ay
	goto r
u:
	aC = *(*int32)(unsafe.Add(a, _consts[44]))
	O = aC
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	q = d + 4
	goto x
y:
	m.StepsLeft = b - 1
	aF = Fn6605(m, l, 3375, q)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		s = q
		t = f
		u = g
		v = 2
		goto a
	}
	z = aF
	goto z
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return z
C:
	R = 0
	aJ = m.G1
	if aJ == 2 {
		goto F
	}
	r = A
	C = R
	D = 3
G:
	aR = m.G1
	if aR == 2 {
		goto H
	}
	E = R
I:
	aY = m.G1
	S = 0
	if base.B2i32(aY == S)|base.B2i32(E == S) != 0 {
		goto J
	}
	F = r
K:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(E == 1) != 0 {
		goto L
	}
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
O:
	bd = m.G1
	if bd == 1 {
		s = A
		t = P
		u = Q
		v = 3
		goto a
	}
	goto D
F:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	r = aO
	C = aP
	D = aQ
	goto G
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = U
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	goto O
H:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	E = aX
	goto I
J:
	m.StepsLeft = b - 1
	aZ = Fn10800(m, r, C, D)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		U = r
		V = 0
		goto b
	}
	F = aZ
	goto K
L:
	m.StepsLeft = b - 1
	Fn5210(m, F)
	a = m.M
	b = m.StepsLeft
	T = 1
	a2 = m.G1
	if a2 == T {
		U = F
		V = T
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ah, ai, aj, ak, al, e, am, an, ao, ap, aq, s, j, D, E int32
	var F, ar, as, at, au, av, aw, ax, t, ay, az, G, u, H, i, f int32
	var k, I, aA, aB, l, aC, J, aD, aE, v, aF, aG, n, aH, aI, aJ int32
	var aK, aL, o, aM, aN, aO, K, L, N, aP, aQ, aR, aS, aT, aU, aV int32
	var w, aW, aX, x, O, aY, p, q, y, aZ, P, a0, a1, c, a2, z int32
	var a3, a4, a5, Q, a6, a7, R, S, T, a8, a9, ba, bb, bc, bd, r int32
	var be, bf, bg, U, V, bh, W, bi, X, Y, bj, bk, bl, bm, bn, bo int32
	var g, bp, bq, br int32
	var bs, A, B, bt, C, Z float64
	var d, aa, ab, ac, ad, ae, af, ag int64
	h = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	s = l0
	j = l2
	D = h
	E = h
	F = h
	A = float64(0)
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	t = h
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	i = D
	f = E
	k = F
	I = h
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	l = s
l:
	aC = m.G1
	J = 0
	if base.B2i32(aC == J)|base.B2i32(t == J) != 0 {
		goto m
	}
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	v = l
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	B = A
r:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
	W = i
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 28
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = *(*float64)(unsafe.Add(a, uint32(e)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = am
	j = aq
	D = an
	E = ao
	F = ap
	A = bs
	goto f
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(g)+20)) = Z
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 28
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
	t = ax
	goto h
i:
	az = m.G0
	G = az - 16
	m.G0 = G
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	H = u + 8
	i = u
	f = G
	k = H
	I = base.B2i32(uint32(H) < uint32(u))
	goto j
k:
	if base.B2i32(I == 0)&base.B2i32(uint32(k) <= uint32(l1)) != 0 {
		v = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aB
	goto l
m:
	m.StepsLeft = b - 1
	Fn5036(m, l, 25358240, f)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		X = l
		Z = A
		Y = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d = *(*int64)(unsafe.Add(a, uint32(v+i)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	aa = 40
	ab = 65280
	ac = 56
	ad = 8
	ae = 4278190080
	af = 24
	ag = 16711680
	B = base.F64_reinterpret_i64(int64(uint64(d)>>(uint(aa)%64))&ab | int64(uint64(d)>>(uint(ac)%64)) | (int64(uint64(d)>>(uint(ad)%64))&ae | int64(uint64(d)>>(uint(af)%64))&ag) | (d&ag<<(uint(af)%64) | d&ae<<(uint(ad)%64) | (d&ab<<(uint(aa)%64) | d<<(uint(ac)%64))))
	goto r
s:
	n = 0
	aH = m.G1
	if aH == 2 {
		goto v
	}
	C = B
	K = n
	L = n
	N = n
w:
	aP = m.G1
	if aP == 2 {
		goto x
	}
	w = n
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	p = K
	q = L
	y = N
A:
	aZ = m.G1
	P = 0
	if base.B2i32(aZ == P)|base.B2i32(w == P) != 0 {
		goto B
	}
	c = p
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	z = q
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(w == 1) != 0 {
		goto H
	}
a:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	bh = m.G1
	if bh == V {
		X = v
		Z = B
		Y = V
		goto b
	}
	W = U
	goto t
v:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aL)))
	bt = *(*float64)(unsafe.Add(a, uint32(o)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	C = bt
	K = aO
	L = aM
	N = aN
	goto w
d:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = T
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*float64)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = y
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
	U = 0
	goto c
x:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	w = aV
	goto y
z:
	aX = m.G0
	x = aX - 16
	m.G0 = x
	m.StepsLeft = b - 1
	O = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = O
	aY = *(*int32)(unsafe.Add(a, _consts[20]))
	p = O
	q = aY
	y = x
	goto A
B:
	m.StepsLeft = b - 1
	a0 = Fn5601(m, p, q, 4, 20)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		R = p
		S = q
		T = 0
		goto d
	}
	c = a0
	goto C
D:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = C
	z = base.B2i32(c == 0)
	goto E
F:
	if z != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a4&8 != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a6 = m.G1
	if a6 == Q {
		R = c
		S = z
		T = Q
		goto d
	}
	goto a
I:
	m.G0 = y + 16
	U = c
	goto c
u:
	m.G0 = f + 16
	m.StepsLeft = b
	return W
}
func Fn6730(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, R, S, T, U, g, V, W, X, Y, Z, c, F, G, h int32
	var i, aa, ab, ac, ad, ae, af, ag, n, ah, ai, H, e, d, aj, ak int32
	var I, J, w, o, j, al, p, x, y, am, K, an, ao, L, ap, N int32
	var aq, O, q, r, s, ar, as, P, at, z, au, av, k, t, u, v int32
	var aw, ax, ay, A, B, C, D, E, az, aA, aB, aC, aD, aE, l, aF int32
	var aG, aH int32
	f = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	c = l0
	F = f
	G = f
	h = f
	i = f
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	n = f
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	e = F
	d = G
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	w = e
	o = h
	j = i
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	y = w
l:
	am = m.G1
	K = 0
	if base.B2i32(am == K)|base.B2i32(n == K) != 0 {
		goto m
	}
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	L = y
p:
	ap = m.G1
	if ap == 0 {
		goto q
	}
	q = c
	r = L
	s = o
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	z = q
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	k = z
	t = r
	u = s
	v = j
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
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = V
	F = Z
	G = W
	h = X
	i = Y
	goto d
b:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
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
	n = ag
	goto f
g:
	ai = m.G0
	H = ai - 16
	m.G0 = H
	e = base.B2i32(c == 0)
	d = H
	goto h
i:
	if e != 0 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	if c&3 != 0 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&31 != 12 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = I & -2
	w = J
	o = J
	j = I
	goto j
k:
	p = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 27750592 {
		L = p
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if x != 0 {
		p = x
		goto y
	}
	y = x
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, o, 27750592)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		A = c
		B = y
		C = o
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
	N = c + 20
	if j&1 == 0 {
		goto z
	}
	O = N
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = O
	r = d + 12
	s = d + 8
	goto r
z:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aq
	goto A
s:
	m.StepsLeft = b - 1
	as = Fn6597(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	P = 1
	at = m.G1
	if at == P {
		A = q
		B = r
		C = s
		D = j
		E = P
		goto b
	}
	z = as
	goto t
u:
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(av != 0) & z
v:
	m.StepsLeft = b - 1
	Fn5077(m, k, 25218793)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		A = k
		B = t
		C = u
		D = v
		E = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ap, aq, ar, as, at, f, au, av, aw, ax, ay, az, aA, j, v int32
	var w, x, S, T, y, aB, aC, aD, aE, aF, aG, aH, U, aI, V, p int32
	var g, W, aJ, z, k, aK, X, q, aL, Y, Z, A, B, C, aM, aN int32
	var D, E, F, G, aO, aa, h, aP, aQ, aR, aS, aT, c, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, l, r, H, n, ab, ac, ad, ae, af, a3 int32
	var a4, a5, a6, a7, a8, a9, s, ba, bb, I, ag, bc, J, bd, ah, K int32
	var L, t, N, O, be, ai, aj, bf, bg, e, bh, bi, u, bj, bk, ak int32
	var bl, bm, bn, bo, bp, bq, br, P, Q, R, bs, bt, bu, bv, bw, bx int32
	var d, by, bz, bA, bB, bC, bD, al, am, an, ao, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, i, bM, bN, bO int32
	o = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	j = l0
	v = l1
	w = l2
	x = l3
	S = o
	T = o
	y = o
h:
	aB = m.G1
	if aB == 2 {
		goto i
	}
	U = o
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	D = v
	E = S
	F = T
	G = y
l:
	aO = m.G1
	aa = 0
	if base.B2i32(aO == aa)|base.B2i32(U == aa) != 0 {
		goto m
	}
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	al = G
p:
	am = E
	an = F
	ao = al
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 28
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = au
	v = aA
	w = av
	x = aw
	S = ax
	T = ay
	y = az
	goto h
s:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 28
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
	U = aH
	goto j
k:
	if j == 0 {
		goto t
	}
	V = j
	p = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if W == 0 {
		q = -1
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	z = aJ
	k = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if aK == v {
		goto w
	}
	X = k + 1
	if W != X {
		z = z + 4
		k = X
		goto v
	}
	q = -1
d:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g+86))))
	if aL&32 == 0 {
		goto x
	}
	Y = p + 1
	Z = *(*int32)(unsafe.Add(a, uint32(g+104)))
	if Z != 0 {
		V = Z
		p = Y
		goto u
	}
	A = q
	B = Y
	C = g
e:
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM - -64)))
	D = aN
	E = A
	F = B
	G = C
	goto l
t:
	A = -1
	B = 0
	C = y
	goto e
w:
	if 0 <= k {
		am = k
		an = p
		ao = g
		goto q
	}
	q = k
	goto d
x:
	A = q
	B = p + 1
	C = g
	goto e
m:
	h = 0
	aP = m.G1
	if aP == 2 {
		goto y
	}
	l = j
	r = D
	H = 25340089
	n = h
	ab = h
	ac = h
	ad = h
	ae = h
	af = h
z:
	a3 = m.G1
	if a3 == 2 {
		goto A
	}
	s = h
B:
	ba = m.G1
	if ba == 0 {
		goto C
	}
	K = ab
	L = ac
	t = ad
	N = ae
	O = af
D:
	be = m.G1
	ai = 0
	if base.B2i32(be == ai)|base.B2i32(s == ai) != 0 {
		goto E
	}
	e = n
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	u = r
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
J:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(s == 1) != 0 {
		goto K
	}
a:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(s == 2) != 0 {
		goto L
	}
M:
	bo = m.G1
	if bo == 0 {
		goto b
	}
N:
	bp = m.G1
	if bp == 0 {
		goto O
	}
b:
	br = m.G1
	if br == 0 {
		goto P
	}
f:
	bB = m.G1
	if bB == 1 {
		goto s
	}
	goto n
y:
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
	l = aU
	r = a2
	H = aV
	n = aW
	ab = aX
	ac = aY
	ad = aZ
	ae = a0
	af = a1
	goto z
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = R
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = O
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 36
	goto f
A:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	s = a9
	goto B
C:
	bb = m.G0
	I = bb - 16
	m.G0 = I
	ag = l + 8
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	J = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	bd = Fn7109(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	if J != 6 {
		goto Q
	}
	ah = 0
R:
	K = J
	L = I
	t = ag
	N = ah
	O = bd
	goto D
Q:
	ah = J
	goto R
E:
	aj = 0
	m.StepsLeft = b - 1
	bf = Fn5035(m, N, O, r, -1, aj, H, n)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		P = r
		Q = n
		R = aj
		goto c
	}
	e = bf
	goto F
G:
	switch K {
	case 0:
		goto N
	default:
		goto b
	case 2:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = e
	u = base.B2i32(e == 0)
	goto H
I:
	if u != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5606(m, l, e)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bl = m.G1
	if bl == ak {
		P = u
		Q = e
		R = ak
		goto c
	}
	goto a
L:
	m.StepsLeft = b - 1
	Fn5268(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		P = u
		Q = e
		R = 2
		goto c
	}
	goto M
O:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 6
	goto b
P:
	m.G0 = L + 16
	goto f
o:
	bD = *(*int32)(unsafe.Add(a, 4))
	al = bD
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	bF = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	m.StepsLeft = b
	return am
}
func Fn6927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, c, f, d, g int32
	var j, al, am, an, ao, ap, aq, ar, k, as, H, at, au, I, l, J int32
	var n, av, aw, K, L, N, ax, ay, o, p, s, az, O, t, aA, aB int32
	var h, aC, P, u, Q, R, S, T, U, V, W, X, Y, aD, q, r int32
	var v, w, aE, x, aF, aG, y, z, Z, A, aH, aa, aI, B, C, D int32
	var E, F, aJ, aK, aL, aM, aN, aO, i, aP, aQ, aR int32
	G = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	c = l0
	f = l1
	d = l2
	g = l3
	j = G
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	k = G
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	o = d
	p = g
	s = j
h:
	az = m.G1
	O = 0
	if base.B2i32(az == O)|base.B2i32(k == O) != 0 {
		goto i
	}
	h = p
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	S = c
	T = o
	U = s
l:
	V = S
	W = T
	X = h
	Y = U
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	q = V
	r = W
	v = X
	w = Y
o:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	y = q
	z = r
	Z = v
	A = w
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
b:
	m.StepsLeft = b
	return
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ag
	f = ak
	d = ah
	g = ai
	j = aj
	goto d
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = F
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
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
	k = ar
	goto f
g:
	if g != 0 {
		V = c
		W = d
		X = g
		Y = j
		goto m
	}
	H = 4
	at = *(*int32)(unsafe.Add(a, uint32(c+H)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+84))))
	if au&31 == H {
		q = c
		r = d
		v = g
		w = j
		goto o
	}
	I = c
	l = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	n = *(*int32)(unsafe.Add(a, uint32(I+J)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n+84))))
	if av&31 == J {
		y = c
		z = d
		Z = n
		A = l
		goto s
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n+86))))
	if aw&32 != 0 {
		goto v
	}
	N = l
w:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+20)))
	o = ay
	p = ax >> 15
	s = N
	goto h
v:
	K = l + 1
	L = *(*int32)(unsafe.Add(a, uint32(n+104)))
	if L != 0 {
		I = L
		l = K
		goto u
	}
	N = K
	goto w
i:
	t = 0
	m.StepsLeft = b - 1
	aA = Fn6733(m, c, p, o, 14, t, t)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		B = c
		C = o
		D = p
		E = s
		F = t
		goto a
	}
	h = aA
	goto j
k:
	P = h + 8
	u = f + 12
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	R = Q + 4
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	S = R
	T = P
	U = u
	goto l
n:
	m.StepsLeft = b
	return
p:
	x = 1
	m.StepsLeft = b - 1
	Fn6745(m, q, f, r, x, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == x {
		B = q
		C = r
		D = v
		E = w
		F = x
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return
t:
	aa = 1
	m.StepsLeft = b - 1
	Fn6745(m, y, f, z, aa, A)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == aa {
		B = y
		C = z
		D = Z
		E = A
		F = 2
		goto a
	}
	goto b
	goto b
}
func Fn6985(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, c, t, G, H int32
	var I, aj, ak, al, am, an, ao, ap, h, aq, ar, u, v, as, J, at int32
	var K, i, j, k, e, au, w, l, av, n, o, L, aw, ax, ay, p int32
	var az, N, aA, aB, aC, x, q, O, P, Q, aD, aE, aF, R, r, s int32
	var y, aG, aH, S, aI, aJ, T, aK, U, V, W, X, z, Y, aL, A int32
	var aM, aN, aO, aP, B, C, D, E, F, aQ, aR, aS, aT, aU, aV, f int32
	var aW, aX, aY int32
	var aZ float64
	_, _, _ = aA, aH, aN
	g = 0
	Z = m.G1
	if Z == 2 {
		goto b
	}
	c = l0
	t = l1
	G = g
	H = g
	I = g
c:
	aj = m.G1
	if aj == 2 {
		goto d
	}
	h = g
e:
	aq = m.G1
	if aq == 0 {
		goto f
	}
	i = t
	j = G
	k = H
	e = I
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	w = i
	l = e
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	n = k
k:
	o = w
	L = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = m.G1
	if aw == 0 {
		goto m
	}
	p = L
n:
	az = m.G1
	N = 0
	if base.B2i32(az == N)|base.B2i32(h == N) != 0 {
		goto o
	}
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	P = o
	Q = p
r:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	R = n
t:
	r = P
	s = R
	y = Q
u:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	aJ = m.G1
	if aJ == 0 {
		goto x
	}
	U = c
	V = s
y:
	W = U
	X = r
	z = V
	Y = y
z:
	aL = m.G1
	if aL != 0 {
		goto A
	}
	A = j + 8
B:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	aP = m.G1
	if aP == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
b:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = ae
	t = af
	G = ai
	H = ag
	I = ah
	goto c
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = F
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
	m.StepsLeft = b
	return
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = ap
	goto e
f:
	ar = m.G0
	u = ar - 16
	m.G0 = u
	v = 12
	aZ = *(*float64)(unsafe.Add(a, uint32(t+v)))
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = aZ
	as = *(*int32)(unsafe.Add(a, uint32(c+v)))
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(J+v)))
	K = at & 7
	i = base.B2i32(K == 0)
	j = u
	k = J
	e = K
	goto g
h:
	if i != 0 {
		W = c
		X = i
		z = k
		Y = e
		goto z
	}
	w = 8 - e
	l = base.B2i32(3 < uint32(e))
	goto i
j:
	if l != 0 {
		r = w
		s = k
		y = l
		goto u
	}
	n = c + 12
	goto k
m:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto n
o:
	m.StepsLeft = b - 1
	aA = Fn9518(m, p, 27751047, 4)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		B = c
		C = o
		D = n
		E = p
		F = 0
		goto a
	}
	goto p
q:
	x = 4
	q = o - x
	O = base.B2i32(uint32(x) < uint32(q))
	if uint32(x) < uint32(q) {
		o = q
		L = O
		goto l
	}
	P = q
	Q = O
	goto r
s:
	aE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	R = aF
	goto t
v:
	m.StepsLeft = b - 1
	aH = Fn9518(m, s, 27751047, r)
	a = m.M
	b = m.StepsLeft
	S = 1
	aI = m.G1
	if aI == S {
		B = c
		C = r
		D = s
		E = y
		F = S
		goto a
	}
	goto w
x:
	T = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	U = T
	V = aK
	goto y
A:
	A = W
	goto B
C:
	m.StepsLeft = b - 1
	aN = Fn9518(m, z, A, 8)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		B = A
		C = X
		D = z
		E = Y
		F = 2
		goto a
	}
	goto D
E:
	m.G0 = j + 16
	goto F
}
func Fn7077(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, L, N, O, P, Q, g, R, S, T, U, h, n, v, w, V int32
	var W, X, Y, Z, aa, ab, o, ac, x, ad, e, p, ae, y, af, z int32
	var ag, ah, b, ai, d, A, B, C, D, aj, E, ak, F, al, am, an int32
	var ao, ap, aq, i, ar, as, at, au, q, r, s, t, av, aw, ax, ay int32
	var az, aA, aB, aC, G, u, aD, aE, aF, aG, aH, aI, aJ, aK, j, aL int32
	var aM, aN, H, aO, aP, I, J, aQ, aR, aS, aT, aU, aV, k, aW, aX int32
	var aY int32
	var f, aZ, a0, a1, a2, K int64
	l = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	h = l0
	n = l1
	v = l
	w = l
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	o = l
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	e = v
	p = w
g:
	ae = m.G1
	if e != 0 {
		goto h
	}
	y = 1
i:
	if y != 0 {
		goto j
	}
	F = e
k:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(o == 1) != 0 {
		goto l
	}
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	n = U
	v = S
	w = T
	goto c
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = J
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	m.StepsLeft = c
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	o = ab
	goto e
f:
	x = h + 16
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	e = base.B2i32(ad&1 == 0)
	p = x
	goto g
h:
	y = ae
	goto i
j:
	af = m.G1
	z = 0
	if base.B2i32(af == z)|base.B2i32(o == z) != 0 {
		goto o
	}
	b = e
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	F = b
	goto k
o:
	m.StepsLeft = c - 1
	ag = Fn5775(m, 40)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		I = e
		J = 0
		goto a
	}
	b = ag
	goto p
q:
	f = *(*int64)(unsafe.Add(a, uint32(p)))
	d = base.I32_wrap_i64(f)
	if d&1 == 0 {
		goto r
	}
	a2 = int64(uint64(f) >> 56)
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(d) >> 24)
	A = 255
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_wrap_i64(int64(uint64(f)>>32)) & A
	B = base.I32_wrap_i64(int64(uint64(f)>>40)) & A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(d)>>8) & 65535
	if f&16384 == 0 {
		goto s
	}
	C = B - 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
u:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	D = 16
	*(*int64)(unsafe.Add(a, uint32(h+D))) = base.I64_extend_i32_u(b)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if n != 0 {
		goto v
	}
	E = D
w:
	ak = aj | E
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ak)
	m.StepsLeft = c
	return b + 24
r:
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	goto u
s:
	C = 0
	goto t
v:
	E = 32
	goto w
l:
	am = m.G1
	if am == 2 {
		goto x
	}
	q = 25298690
	r = 1037
	s = 25281254
	t = 25348982
y:
	av = m.G1
	aw = m.G1
	if aw == 2 {
		goto z
	}
	G = 0
A:
	if base.B2i32(av == 0)|base.B2i32(G == 0) != 0 {
		goto B
	}
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
E:
	H = 1
	aO = m.G1
	if aO == H {
		I = F
		J = H
		goto a
	}
	goto m
x:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	au = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = ar
	r = as
	s = at
	t = au
	goto y
F:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = u
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
	goto E
z:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = aC
	goto A
B:
	u = 0
	m.StepsLeft = c - 1
	Fn5073(m, q, r, s, t, u, u)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, bs, bt, bu, bv, bw, r, bx, by, bz, bA, bB, ae, E, i, aJ int32
	var F, bC, bD, bE, bF, bG, bH, bI, f, bJ, bK, af, j, bL, aK, ag int32
	var bM, bN, bO, bP, bQ, ah, bR, bS, bT, c, aL, aM, bU, bV, bW, bX int32
	var bY, bZ, b0, s, b1, b2, aN, ai, t, b3, b4, aO, aP, aQ, G, b5 int32
	var aR, b6, b7, aj, b8, k, aS, b9, aT, ca, g, u, cb, cc, aU, cd int32
	var H, ce, ak, I, cf, cg, ch, aV, al, aW, ci, am, aX, cj, ck, an int32
	var cl, cm, cn, J, K, L, co, cp, cq, cr, cs, ct, ao, cu, cv, cw int32
	var aY, cx, h, cy, ap, cz, cA, cB, cC, cD, aq, cE, cF, cG, d, aZ int32
	var a0, cH, cI, cJ, cK, cL, cM, cN, v, cO, cP, a1, N, l, cQ, cR int32
	var cS, w, cT, a2, cU, a3, cV, cW, ar, cX, x, cY, a4, cZ, a5, c0 int32
	var as, c1, O, c2, c3, c4, a6, c5, c6, a7, P, a8, c7, c8, c9, a9 int32
	var da, Q, R, S, db, dc, dd, de, df, dg, at, dh, di, dj, ba, bb int32
	var dk, au, dl, bc, dm, av, T, aw, dn, do, ax, dp, dq, y, dr, bd int32
	var ay, be, bf, z, ds, bg, bh, dt, du, U, dv, e, A, B, dw, bi int32
	var dx, az, dy, dz, dA, dB, dC, aA, dD, dE, dF, C, V, bj, dG, dH int32
	var dI, dJ, dK, dL, dM, W, dN, dO, aB, X, dP, bk, dQ, dR, Y, dS int32
	var dT, Z, dU, dV, bl, dW, aC, dX, bm, dY, dZ, aD, aE, aF, aG, d0 int32
	var d1, d2, d3, d4, d5, aH, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, ei, aa, ej, ek, el, em, en, eo, ep, eq, bn, bo, er, es int32
	var bp, et, eu, ev, ew, ex, ey, bq, ez, eA, eB, eC, eD, br, eE, ab int32
	var eF, eG, ac, eH, eI, eJ, aI, eK, eL, eM, n, o, p, q, eN, eO int32
	var eP, eQ, eR, eS, D, eT, eU, eV int32
	var eW, eX int64
	ad = 0
	bs = m.G1
	if bs == 2 {
		goto l
	}
	ae = l0
	E = l1
	i = l2
	aJ = ad
	F = ad
m:
	bC = m.G1
	if bC == 2 {
		goto n
	}
	f = ad
o:
	bJ = m.G1
	if bJ == 0 {
		goto p
	}
	j = aJ
q:
	bL = m.G1
	aK = 0
	if base.B2i32(bL == aK)|base.B2i32(f == aK) != 0 {
		goto r
	}
	h = E
s:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	au = i
u:
	dl = m.G1
	if dl == 0 {
		goto v
	}
	A = au
	B = F
w:
	dw = m.G1
	if B != 0 {
		goto x
	}
	bi = 1
y:
	if bi != 0 {
		goto z
	}
A:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	ab = A
C:
	eF = m.G1
	if eF == 0 {
		goto D
	}
	ac = B
E:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	aI = ab
G:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	eM = m.G1
	if eM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	by = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = bx
	E = bB
	i = by
	aJ = bz
	F = bA
	goto m
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = q
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	m.StepsLeft = b
	return 0
n:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	f = bI
	goto o
p:
	bK = m.G0
	af = bK - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = i
	j = af
	goto q
r:
	ag = 0
	bM = m.G1
	if bM == 2 {
		goto K
	}
	c = E
	aL = ag
	aM = ag
L:
	bU = m.G1
	if bU == 2 {
		goto M
	}
	s = ag
N:
	b1 = m.G1
	if b1 == 0 {
		goto O
	}
	ai = aL
	t = aM
P:
	b3 = m.G1
	if b3|ai == 0 {
		goto Q
	}
	G = ai
R:
	b5 = m.G1
	aR = 0
	if base.B2i32(b5 == aR)|base.B2i32(s == aR) != 0 {
		goto S
	}
	aj = c
T:
	b8 = m.G1
	if b8 == 0 {
		al = aj
		aW = G
		goto U
	}
	k = aj
	aS = G
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	g = k
	u = aS
e:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(s == 1) != 0 {
		goto X
	}
	H = u
Y:
	ce = m.G1
	if base.B2i32(ce == 0)&base.B2i32(H == 2) != 0 {
		am = g
		aX = H
		goto Z
	}
	ak = g
	I = H
aa:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(s == 2) != 0 {
		goto ab
	}
	aV = ak
ac:
	al = aV
	aW = I
U:
	ci = m.G1
	if ci == 0 {
		goto ad
	}
	am = al
	aX = aW
Z:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
	an = am
af:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(s == 3) != 0 {
		goto ag
	}
ah:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cx = m.G1
	if cx == 1 {
		n = E
		o = i
		p = F
		q = 0
		goto a
	}
	h = aY
	goto s
K:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ah)))
	bS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c = bR
	aL = bT
	aM = bS
	goto L
c:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = L
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = t
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	aY = 0
	goto g
M:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	s = b0
	goto N
O:
	b2 = m.G0
	aN = b2 - 16
	m.G0 = aN
	ai = base.B2i32(c&255 == 14)
	t = aN
	goto P
Q:
	b4 = base.B2i32(c == 0)
	if c == 0 {
		g = c
		u = b4
		goto e
	}
	aO = c & 3
	if aO != 0 {
		g = c
		u = aO
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(aP&31 != 20)
	if aP&31 != 20 {
		k = c
		aS = aQ
		goto V
	}
	G = aQ
	goto R
S:
	m.StepsLeft = b - 1
	b6 = Fn9936(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		J = c
		K = G
		L = 0
		goto c
	}
	aj = b6
	goto T
W:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	ca = base.B2i32(aT&31 != 5)
	if aT&31 != 5 {
		g = k
		u = ca
		goto e
	}
	ak = k
	I = k
	goto aa
X:
	m.StepsLeft = b - 1
	cc = Fn7625(m, g, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cd = m.G1
	if cd == aU {
		J = g
		K = u
		L = aU
		goto c
	}
	H = cc
	goto Y
ab:
	m.StepsLeft = b - 1
	cg = Fn9948(m, I)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		J = ak
		K = I
		L = 2
		goto c
	}
	aV = cg
	goto ac
ad:
	m.G0 = t + 16
	aY = al
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	ck = *(*int32)(unsafe.Add(a, _consts[16]))
	an = ck
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5036(m, an, 25250384, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		J = an
		K = aX
		L = 3
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ap = 0
	cz = m.G1
	if cz == 2 {
		goto aj
	}
	d = i
	aZ = ap
	a0 = ap
ak:
	cH = m.G1
	if cH == 2 {
		goto al
	}
	v = ap
am:
	cO = m.G1
	if cO == 0 {
		goto an
	}
	N = aZ
	l = a0
ao:
	cQ = m.G1
	if cQ == 0 {
		goto ap
	}
	w = N
aq:
	cT = m.G1
	if w != 0 {
		goto ar
	}
	a2 = 1
as:
	if a2 != 0 {
		goto at
	}
	x = w
au:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(v == 1) != 0 {
		goto av
	}
	as = d
aw:
	c1 = m.G1
	if c1 == 0 {
		goto ax
	}
	O = as
ay:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(v == 2) != 0 {
		goto az
	}
	a6 = O
aA:
	c5 = m.G1
	if c5 == 0 {
		goto aB
	}
	a7 = a6
aC:
	P = a7
	a8 = x
aD:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(v == 3) != 0 {
		goto aE
	}
	a9 = P
aF:
	da = m.G1
	if da == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bb = 1
	dk = m.G1
	if dk == bb {
		n = h
		o = i
		p = F
		q = bb
		goto a
	}
	au = ba
	goto u
aj:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aq)))
	cF = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d = cE
	aZ = cG
	a0 = cF
	goto ak
d:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = S
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(at))) = Q
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = l
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	ba = 0
	goto h
al:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	v = cN
	goto am
an:
	cP = m.G0
	a1 = cP - 16
	m.G0 = a1
	N = base.B2i32(d == 0)
	l = a1
	goto ao
ap:
	if N != 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if cR&31 == 5 {
		P = d
		a8 = N
		goto aD
	}
i:
	cS = *(*int32)(unsafe.Add(a, _consts[27]))
	w = cS
	goto aq
ar:
	a2 = cT
	goto as
at:
	cU = m.G1
	a3 = 0
	if base.B2i32(cU == a3)|base.B2i32(v == a3) != 0 {
		goto aH
	}
	ar = w
aI:
	cX = m.G1
	if cX == 0 {
		goto aJ
	}
aK:
	x = ar
	goto au
aH:
	m.StepsLeft = b - 1
	cV = Fn9946(m, 25246307, 7)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		Q = d
		R = w
		S = 0
		goto d
	}
	ar = cV
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[27])) = ar
	goto aK
av:
	a4 = 0
	m.StepsLeft = b - 1
	cZ = Fn11015(m, d, x, a4, a4, d)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	c0 = m.G1
	if c0 == a5 {
		Q = d
		R = x
		S = a5
		goto d
	}
	as = cZ
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = as
	O = l + 12
	goto ay
az:
	m.StepsLeft = b - 1
	c3 = Fn9568(m, O)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		Q = O
		R = x
		S = 2
		goto d
	}
	a6 = c3
	goto aA
aB:
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a7 = c6
	goto aC
aE:
	m.StepsLeft = b - 1
	c8 = Fn5397(m, P)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		Q = P
		R = a8
		S = 3
		goto d
	}
	a9 = c8
	goto aF
aG:
	m.G0 = l + 16
	ba = a9
	goto h
v:
	bc = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bc))) = au
	dm = m.G0
	av = dm - 16
	m.G0 = av
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T+8)))
	dn = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if do&128 == 0 {
		goto aL
	}
	ax = 2
	dp = *(*int32)(unsafe.Add(a, uint32(T)))
	dq = *(*int32)(unsafe.Add(a, uint32(T+4)))
	y = aw + 72
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dp+dq<<(uint(ax)%32)) <= uint32(y-16) {
		e = ax
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	bd = *(*int32)(unsafe.Add(a, uint32(dr)))
	if bd&128 != 0 {
		goto aN
	}
	ay = y - 16
aO:
	if ay == 0 {
		goto aP
	}
	be = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bf = Fn7110(m, be)
	a = m.M
	b = m.StepsLeft
	if bf&-3 != 0 {
		e = bf
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn7109(m, be)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, _consts[45]))
	if z == ds {
		goto aQ
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if bg < 10 {
		goto j
	}
	bh = z + 16
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if dt&32 != 0 {
		goto aR
	}
	U = bh
aS:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(U+bg-1))))
	if dv != 41 {
		goto j
	}
	eW = *(*int64)(unsafe.Add(a, uint32(U)))
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(U+8))))
	if eW^8386019631004280104|(eX^32) == 0 {
		e = 2
		goto b
	}
j:
	e = z
b:
	m.G0 = av + 16
	A = e
	B = base.B2i32(e != 2)
	goto w
aL:
	ay = aw + 28
	goto aO
aN:
	if bd&2048 != 0 {
		y = y + 28
		goto aM
	}
	e = ax
	goto b
aP:
	e = 2
	goto b
aQ:
	e = 2
	goto b
aR:
	du = *(*int32)(unsafe.Add(a, uint32(bh)))
	U = du
	goto aS
x:
	bi = dw
	goto y
z:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 2) != 0 {
		goto aT
	}
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
	goto A
aT:
	az = 0
	dy = m.G1
	if dy == 2 {
		goto aW
	}
	C = 25350259
	V = az
	bj = az
aX:
	dG = m.G1
	if dG == 2 {
		goto aY
	}
	W = az
aZ:
	dN = m.G1
	if dN == 0 {
		goto a0
	}
	X = bj
a1:
	dP = m.G1
	bk = 0
	if base.B2i32(dP == bk)|base.B2i32(W == bk) != 0 {
		goto a2
	}
	Y = V
a3:
	dS = m.G1
	if dS == 0 {
		goto a4
	}
	Z = X
a5:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(W == 1) != 0 {
		goto a6
	}
	aC = C
a7:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(W == 2) != 0 {
		goto a8
	}
a9:
	dZ = m.G1
	if dZ == 0 {
		goto ba
	}
bb:
	d9 = m.G1
	if d9 == 1 {
		n = h
		o = A
		p = B
		q = 2
		goto a
	}
	goto aU
aW:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 12
	dC = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	dE = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	C = dD
	V = dF
	bj = dE
	goto aX
f:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = aG
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aF
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	goto bb
aY:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	W = dM
	goto aZ
a0:
	dO = m.G0
	aB = dO - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = V
	X = aB
	goto a1
a2:
	m.StepsLeft = b - 1
	dQ = Fn4616(m)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aD = C
		aE = V
		aF = X
		aG = 0
		goto f
	}
	Y = dQ
	goto a3
a4:
	dT = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = dT
	goto a5
a6:
	m.StepsLeft = b - 1
	dV = Fn9356(m, Y, C, Z)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dW = m.G1
	if dW == bl {
		aD = C
		aE = Y
		aF = Z
		aG = bl
		goto f
	}
	aC = dV
	goto a7
a8:
	bm = 2
	m.StepsLeft = b - 1
	Fn5159(m, bm, aC)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aD = aC
		aE = Y
		aF = Z
		aG = bm
		goto f
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ec = m.G1
	if ec == 2 {
		goto bc
	}
	aa = A
bd:
	ej = m.G1
	ek = m.G1
	if ek == 2 {
		goto be
	}
	bn = 0
bf:
	if base.B2i32(ej == 0)|base.B2i32(bn == 0) != 0 {
		goto bg
	}
	bp = aa
bh:
	et = m.G1
	if et == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eE = m.G1
	if eE == 1 {
		n = h
		o = A
		p = B
		q = 3
		goto a
	}
	ab = br
	goto C
bc:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aa = ei
	goto bd
bj:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bq
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aa
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + bq
	br = 0
	goto k
be:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bn = eq
	goto bf
bg:
	bo = 1
	m.StepsLeft = b - 1
	er = Fn5432(m, aa, bo)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == bo {
		goto bj
	}
	bp = er
	goto bh
bi:
	br = bp
	goto k
D:
	eG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = eG
	goto E
F:
	m.StepsLeft = b - 1
	eI = Fn5423(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		n = h
		o = ab
		p = ac
		q = 4
		goto a
	}
	aI = eI
	goto G
H:
	m.StepsLeft = b - 1
	Fn10692(m, ae, h, aI)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		n = h
		o = aI
		p = ac
		q = 5
		goto a
	}
	goto I
J:
	m.G0 = j + 16
	m.StepsLeft = b
	return 2
}
func Fn7342(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, aY, aZ, a0, a1, F, a2, a3, G, H, a4, a5, a6, a7, a8, a9 int32
	var ba, h, bb, ag, bc, bd, o, be, i, bf, ah, bg, p, bh, bi, bj int32
	var bk, bl, q, bm, bn, bo, ai, aj, ak, bp, bq, br, bs, bt, bu, bv int32
	var I, bw, bx, J, al, by, r, s, K, bz, am, bA, bB, d, bC, L int32
	var bD, bE, bF, an, bG, bH, ao, ap, aq, bI, bJ, bK, bL, bM, bN, t int32
	var bO, bP, bQ, ar, as, bR, N, bS, at, bT, bU, j, au, bV, u, bW int32
	var bX, bY, bZ, b0, v, b1, b2, b3, av, aw, ax, b4, b5, b6, b7, b8 int32
	var b9, ca, O, cb, cc, P, ay, cd, w, x, Q, ce, az, cf, cg, e int32
	var ch, R, ci, cj, ck, aA, cl, cm, aB, aC, aD, cn, co, cp, cq, cr int32
	var cs, y, ct, cu, cv, aE, cw, S, cx, T, cy, aF, cz, z, cA, cB int32
	var cC, cD, cE, A, cF, cG, cH, aG, aH, aI, cI, cJ, cK, cL, cM, cN int32
	var cO, U, cP, cQ, V, aJ, cR, B, C, W, cS, aK, cT, cU, f, cV int32
	var X, cW, cX, cY, aL, cZ, c0, aM, aN, aO, c1, c2, c3, c4, c5, c6 int32
	var D, c7, c8, c9, aP, da, Y, db, aQ, dc, dd, Z, de, df, dg, k int32
	var l, dh, di, dj, dk, dl, dm, aa, dn, do, dp int32
	var dq, ab, dr, c, ds, ac, dt, ad, g, aR, aS, aT, du, ae, aU, E float64
	var dv, af, aV, n float64
	var aW int64
	aX = m.G1
	if aX == 2 {
		goto k
	}
	G = l0
	H = l1
	ab = float64(0)
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	h = 0
n:
	bb = m.G1
	ag = 0
	if base.B2i32(bb == ag)|base.B2i32(h == ag) != 0 {
		goto o
	}
	c = ab
p:
	bd = m.G1
	if bd != 0 {
		goto q
	}
	o = base.F64_gt(base.F64_abs(c), float64(1))
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	i = o
t:
	bf = m.G1
	if i != 0 {
		goto u
	}
	ah = 1
v:
	if ah != 0 {
		goto w
	}
	at = i
x:
	bT = m.G1
	bU = m.G1
	if bU != 0 {
		goto y
	}
	j = base.F64_ne(c, float64(1))
z:
	if j != 0 {
		goto A
	}
	au = 1
B:
	if au != 0 {
		goto C
	}
	T = j
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
	E = c
F:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	Y = T
H:
	db = m.G1
	if db == 0 {
		goto I
	}
	aQ = Y
	aV = E
J:
	dc = m.G1
	if dc == 0 {
		goto K
	}
	Z = aQ
L:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	dg = m.G1
	if dg == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	dq = *(*float64)(unsafe.Add(a, uint32(F)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = a2
	H = a3
	ab = dq
	goto l
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = H
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = n
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 16
	m.StepsLeft = b
	return 0
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	h = ba
	goto n
o:
	m.StepsLeft = b - 1
	dr = Fn7647(m, H)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		k = G
		n = ab
		l = 0
		goto a
	}
	c = dr
	goto p
q:
	o = G
	goto r
s:
	if o != 0 {
		aQ = o
		aV = c
		goto J
	}
	i = base.F64_ne(c, float64(-1))
	goto t
u:
	ah = bf
	goto v
w:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	N = i
Q:
	bS = m.G1
	if bS == 0 {
		goto R
	}
	at = N
	goto x
P:
	p = 0
	bh = m.G1
	if bh == 2 {
		goto S
	}
	ac = math.Float64frombits(uint64(0xfff0000000000000))
	ai = p
	aj = p
	ak = p
T:
	bp = m.G1
	if bp == 2 {
		goto U
	}
	I = p
V:
	bw = m.G1
	if bw == 0 {
		goto W
	}
	r = ai
	s = aj
	K = ak
X:
	bz = m.G1
	am = 0
	if base.B2i32(bz == am)|base.B2i32(I == am) != 0 {
		goto Y
	}
	d = r
Z:
	bC = m.G1
	if bC == 0 {
		goto aa
	}
	L = s
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
ad:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(I == 1) != 0 {
		goto ae
	}
b:
	bH = m.G1
	if bH == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 1
	bR = m.G1
	if bR == as {
		k = i
		n = c
		l = as
		goto a
	}
	N = ar
	goto Q
S:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bl)))
	ds = *(*float64)(unsafe.Add(a, uint32(q)))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ac = ds
	ai = bo
	aj = bm
	ak = bn
	goto T
f:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aq
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*float64)(unsafe.Add(a, uint32(t))) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = K
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	ar = 0
	goto e
U:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	I = bv
	goto V
W:
	bx = m.G0
	J = bx - 16
	m.G0 = J
	m.StepsLeft = b - 1
	al = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = al
	by = *(*int32)(unsafe.Add(a, _consts[20]))
	r = al
	s = by
	K = J
	goto X
Y:
	m.StepsLeft = b - 1
	bA = Fn5601(m, r, s, 4, 20)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		ao = r
		ap = s
		aq = 0
		goto f
	}
	d = bA
	goto Z
aa:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = ac
	L = base.B2i32(d == 0)
	goto ab
ac:
	if L != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bE&8 != 0 {
		goto b
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn10560(m, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	bG = m.G1
	if bG == an {
		ao = d
		ap = L
		aq = an
		goto f
	}
	goto b
af:
	m.G0 = K + 16
	ar = d
	goto e
R:
	m.StepsLeft = b
	return N
y:
	j = at
	goto z
A:
	au = bT
	goto B
C:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto ag
	}
	S = j
ah:
	cx = m.G1
	if cx == 0 {
		goto ai
	}
	T = S
	goto D
ag:
	u = 0
	bW = m.G1
	if bW == 2 {
		goto aj
	}
	ad = math.Float64frombits(uint64(0x7ff0000000000000))
	av = u
	aw = u
	ax = u
ak:
	b4 = m.G1
	if b4 == 2 {
		goto al
	}
	O = u
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	w = av
	x = aw
	Q = ax
ao:
	ce = m.G1
	az = 0
	if base.B2i32(ce == az)|base.B2i32(O == az) != 0 {
		goto ap
	}
	e = w
aq:
	ch = m.G1
	if ch == 0 {
		goto ar
	}
	R = x
as:
	ci = m.G1
	if ci == 0 {
		goto at
	}
au:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(O == 1) != 0 {
		goto av
	}
c:
	cm = m.G1
	if cm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cw = m.G1
	if cw == 1 {
		k = j
		n = c
		l = 2
		goto a
	}
	S = aE
	goto ah
aj:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b0)))
	dt = *(*float64)(unsafe.Add(a, uint32(v)))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ad = dt
	av = b3
	aw = b1
	ax = b2
	goto ak
h:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aD
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*float64)(unsafe.Add(a, uint32(y))) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Q
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 20
	aE = 0
	goto g
al:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	O = ca
	goto am
an:
	cc = m.G0
	P = cc - 16
	m.G0 = P
	m.StepsLeft = b - 1
	ay = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ay
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
	w = ay
	x = cd
	Q = P
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn5601(m, w, x, 4, 20)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aB = w
		aC = x
		aD = 0
		goto h
	}
	e = cf
	goto aq
ar:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = ad
	R = base.B2i32(e == 0)
	goto as
at:
	if R != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cj&8 != 0 {
		goto c
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn10560(m, e)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cl = m.G1
	if cl == aA {
		aB = e
		aC = R
		aD = aA
		goto h
	}
	goto c
aw:
	m.G0 = Q + 16
	aE = e
	goto g
ai:
	m.StepsLeft = b
	return S
E:
	g = base.F64_abs(c)
	aW = base.I64_reinterpret_f64(c)
	aF = base.I32_wrap_i64(int64(uint64(aW)>>52)) & 2047
	if uint32(aF) <= 1021 {
		goto ax
	}
	aS = base.F64_div(g, base.F64_sub(float64(1), g))
	aT = base.F64_add(aS, aS)
ay:
	m.StepsLeft = b - 1
	du = Fn12598(m, aT)
	a = m.M
	b = m.StepsLeft
	ae = base.F64_mul(du, float64(0.5))
az:
	if aW < 0 {
		goto aA
	}
	aU = ae
aB:
	E = aU
	goto F
ax:
	if uint32(aF) < 991 {
		ae = g
		goto az
	}
	aR = base.F64_add(g, g)
	aT = base.F64_add(aR, base.F64_div(base.F64_mul(g, aR), base.F64_sub(float64(1), g)))
	goto ay
aA:
	aU = base.F64_neg(ae)
	goto aB
G:
	z = 0
	cA = m.G1
	if cA == 2 {
		goto aC
	}
	af = E
	aG = z
	aH = z
	aI = z
aD:
	cI = m.G1
	if cI == 2 {
		goto aE
	}
	U = z
aF:
	cP = m.G1
	if cP == 0 {
		goto aG
	}
	B = aG
	C = aH
	W = aI
aH:
	cS = m.G1
	aK = 0
	if base.B2i32(cS == aK)|base.B2i32(U == aK) != 0 {
		goto aI
	}
	f = B
aJ:
	cV = m.G1
	if cV == 0 {
		goto aK
	}
	X = C
aL:
	cW = m.G1
	if cW == 0 {
		goto aM
	}
aN:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(U == 1) != 0 {
		goto aO
	}
d:
	c0 = m.G1
	if c0 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	da = m.G1
	if da == 1 {
		k = T
		n = E
		l = 3
		goto a
	}
	Y = aP
	goto H
aC:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cE)))
	dv = *(*float64)(unsafe.Add(a, uint32(A)))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	af = dv
	aG = cH
	aH = cF
	aI = cG
	goto aD
j:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aO
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*float64)(unsafe.Add(a, uint32(D))) = af
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = W
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	aP = 0
	goto i
aE:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	U = cO
	goto aF
aG:
	cQ = m.G0
	V = cQ - 16
	m.G0 = V
	m.StepsLeft = b - 1
	aJ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aJ
	cR = *(*int32)(unsafe.Add(a, _consts[20]))
	B = aJ
	C = cR
	W = V
	goto aH
aI:
	m.StepsLeft = b - 1
	cT = Fn5601(m, B, C, 4, 20)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		aM = B
		aN = C
		aO = 0
		goto j
	}
	f = cT
	goto aJ
aK:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = af
	X = base.B2i32(f == 0)
	goto aL
aM:
	if X != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cX&8 != 0 {
		goto d
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn10560(m, f)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cZ = m.G1
	if cZ == aL {
		aM = f
		aN = X
		aO = aL
		goto j
	}
	goto d
aP:
	m.G0 = W + 16
	aP = f
	goto i
I:
	m.StepsLeft = b
	return Y
K:
	dd = *(*int32)(unsafe.Add(a, _consts[46]))
	Z = dd
	goto L
M:
	m.StepsLeft = b - 1
	Fn5036(m, Z, 25247393, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		k = Z
		n = aV
		l = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7599(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, c, B, p int32
	var C, q, r, ao, ap, aq, ar, as, at, au, s, av, aw, D, ax, t int32
	var i, ay, E, u, az, F, v, aA, aB, aC, aD, aE, G, aF, aG, H int32
	var I, aH, aI, aJ, aK, aL, aM, aN, J, aO, aP, K, aQ, k, l, aR int32
	var aS, L, n, aT, N, aU, aV, O, w, aW, aX, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, Q, a6, f, a7, a8, a9, ba, R, g, x, bb, S int32
	var bc, o, y, z, bd, be, T, bf, U, bg, bh, V, j, W, bi, X int32
	var A, bj, Y, Z, aa, ab, ac, bk, bl, bm, bn, bo, bp, h, bq, br int32
	var bs int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	c = l0
	B = d
	p = d
	C = d
	q = d
	r = d
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	s = d
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	t = B
	i = C
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	u = t
n:
	az = m.G1
	F = 0
	if base.B2i32(az == F)|base.B2i32(s == F) != 0 {
		goto o
	}
	f = u
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	g = p
	x = q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	o = f
	y = x
	z = r
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	U = o
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	V = g
x:
	j = V
a:
	if j != 0 {
		goto y
	}
	W = c + 16
z:
	bi = m.G1
	if bi != 0 {
		goto A
	}
	X = W
B:
	A = X
b:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	c = ai
	B = an
	p = aj
	C = ak
	q = al
	r = am
	goto h
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ac
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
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
	s = au
	goto j
k:
	aw = m.G0
	D = aw - 16
	m.G0 = D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t = base.B2i32(ax&1 == 0)
	i = D
	goto l
m:
	if t == 0 {
		goto D
	}
E:
	A = c + 16
	goto b
F:
	u = E
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if E != 0 {
		goto F
	}
	goto E
o:
	v = 0
	aA = m.G1
	if aA == 2 {
		goto G
	}
	H = v
	I = v
H:
	aH = m.G1
	if aH == 2 {
		goto I
	}
	J = v
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	k = H
	l = I
L:
	aR = m.G1
	if aR == 0 {
		goto M
	}
	n = k
N:
	aT = m.G1
	N = 0
	if base.B2i32(aT == N)|base.B2i32(J == N) != 0 {
		goto O
	}
	O = n
P:
	w = O
d:
	aW = m.G1
	if aW == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G1
	if a6 == 1 {
		Y = u
		Z = p
		aa = q
		ab = r
		ac = 0
		goto c
	}
	f = Q
	goto p
G:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	aG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aF
	I = aG
	goto H
R:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	Q = 0
	goto e
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	J = aN
	goto J
K:
	aP = m.G0
	K = aP - 16
	m.G0 = K
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[19]))
	if aS == 0 {
		w = k
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 28490368
	goto d
O:
	m.StepsLeft = b - 1
	aU = Fn11147(m, n)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto R
	}
	O = aU
	goto P
Q:
	m.G0 = l + 16
	Q = w
	goto e
q:
	if f == 0 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if a8 != 0 {
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if a9 == 0 {
		A = c + 16
		goto b
	}
f:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	R = 0
	g = R
	x = base.B2i32(ba&1 == R)
	goto r
s:
	if x != 0 {
		j = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if S == 0 {
		j = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	o = bc
	y = S
	z = i + 12
	goto t
u:
	m.StepsLeft = b - 1
	be = Fn9383(m, y, o, z)
	a = m.M
	b = m.StepsLeft
	T = 1
	bf = m.G1
	if bf == T {
		Y = o
		Z = g
		aa = y
		ab = z
		ac = T
		goto c
	}
	U = be
	goto v
w:
	if U == 0 {
		j = g
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = bh
	goto x
y:
	W = j
	goto z
A:
	X = c
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return A
}
func Fn7749(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, az, aA, aB, aC, aD, x, aE, aF, aG, P, b, d, aH, aI, aJ int32
	var aK, aL, aM, aN, e, aO, f, aP, Q, R, y, aQ, S, aR, aS, T int32
	var aT, aU, q, aV, g, aW, U, aX, aY, aZ, a0, a1, V, a2, a3, r int32
	var W, a4, z, a5, a6, a7, a8, a9, ba, bb, bc, X, bd, be, A, bf int32
	var Y, bg, bh, B, bi, bj, bk, bl, bm, bn, Z, bo, bp, bq, aa, ab int32
	var br, h, bs, bt, bu, C, bv, ac, ad, ae, af, ag, D, bw, ah, bx int32
	var by, bz, bA, bB, ai, bC, bD, i, aj, bE, bF, bG, bH, bI, bJ, bK int32
	var ak, bL, bM, E, bN, al, bO, bP, am, bQ, bR, bS, bT, bU, bV, bW int32
	var an, bX, bY, bZ, ao, b0, s, b1, ap, b2, b3, aq, F, t, G, b4 int32
	var u, j, v, b5, ar, b6, b7, b8, b9, ca, H, cb, cc, cd, k, I int32
	var as, ce, cf, cg, ch, ci, cj, ck, J, cl, cm, w, at, cn, au, av int32
	var co, cp, cq, cr, K, cs, aw, ct, cu, ax, ay, cv, cw, cx, cy, cz int32
	var cA, L, cB, cC, cD, cE, cF, l, n, o, p, cG, cH, cI, cJ, cK int32
	var cL, N, cM, cN, cO int32
	O = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	P = l0
	b = l1
	d = O
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	e = O
k:
	aO = m.G1
	if aO != 0 {
		goto l
	}
	f = base.B2i32(b == 0)
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	y = f
o:
	aQ = m.G1
	S = 0
	if base.B2i32(aQ == S)|base.B2i32(e == S) != 0 {
		goto p
	}
	T = y
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	q = T
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	g = q
u:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	h = d
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
	D = g
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	s = D
A:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	aq = b
C:
	F = s
	t = aq
	G = h
c:
	b4 = m.G1
	if b4 == 0 {
		goto D
	}
	u = F
	j = t
	v = G
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	cF = m.G1
	if cF == 0 {
		goto G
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
	x = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	P = aE
	b = aG
	d = aF
	goto i
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = p
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = o
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	m.StepsLeft = c
	return 0
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
	goto k
l:
	f = P
	goto m
n:
	if f != 0 {
		u = f
		j = b
		v = d
		goto b
	}
	if b&3 != 0 {
		u = f
		j = b
		v = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = base.B2i32(Q&31 != 5)
	if Q&31 != 5 {
		u = R
		j = b
		v = d
		goto b
	}
	y = R
	goto o
p:
	m.StepsLeft = c - 1
	aR = Fn5398(m, b)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		l = y
		n = b
		o = d
		p = 0
		goto a
	}
	T = aR
	goto q
r:
	aU = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = base.B2i32(aU <= 0)
	goto s
t:
	if q != 0 {
		F = q
		t = b
		G = d
		goto c
	}
	g = b + 16
	goto u
v:
	U = 0
	aX = m.G1
	if aX == 2 {
		goto H
	}
	r = b
	W = U
I:
	a4 = m.G1
	if a4 != 0 {
		goto J
	}
	z = 0
K:
	a5 = m.G1
	a6 = m.G1
	if a6 == 2 {
		goto L
	}
	X = U
M:
	if base.B2i32(a5 == 0)|base.B2i32(X == 0) != 0 {
		goto N
	}
	A = r
O:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = 1
	br = m.G1
	if br == ab {
		l = g
		n = b
		o = d
		p = ab
		goto a
	}
	h = aa
	goto w
Q:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = r
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = z
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	aa = 0
	goto d
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	r = a2
	W = a3
	goto I
J:
	z = W
	goto K
L:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	X = bc
	goto M
N:
	m.StepsLeft = c - 1
	bd = Fn4561(m, r)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto Q
	}
	A = bd
	goto O
P:
	if A < 0 {
		B = z
		goto e
	}
	Y = A & 16777215
	bg = *(*int32)(unsafe.Add(a, _consts[38]))
	if bg <= Y {
		B = 0
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Y<<4)+uint32(_consts[39])))
	B = bh
e:
	aa = B
	goto d
x:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bt&32 != 0 {
		goto R
	}
	C = g
S:
	bv = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ac = bv + C
	ad = base.B2i32(uint32(ac) <= uint32(C))
	if ad == 0 {
		goto T
	}
	ag = ad
U:
	D = ag
	goto y
R:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	C = bu
	goto S
T:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ac-1))))
	af = base.B2i32(ae == 47)
	if ae == 47 {
		F = af
		t = b
		G = h
		goto c
	}
	ag = af
	goto U
z:
	ah = 0
	bx = m.G1
	if bx == 2 {
		goto V
	}
	i = b
	aj = ah
W:
	bE = m.G1
	if bE == 2 {
		goto X
	}
	ak = ah
Y:
	bL = m.G1
	if bL == 0 {
		goto Z
	}
	E = aj
aa:
	bN = m.G1
	al = 0
	if base.B2i32(bN == al)|base.B2i32(ak == al) != 0 {
		goto ab
	}
	am = i
ac:
	bQ = m.G1
	if bQ == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b0 = m.G1
	if b0 == 1 {
		l = D
		n = b
		o = h
		p = 2
		goto a
	}
	s = ao
	goto A
V:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	bD = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	i = bC
	aj = bD
	goto W
ae:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(an))) = i
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = E
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	ao = 0
	goto f
X:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ak = bK
	goto Y
Z:
	m.StepsLeft = c - 1
	bM = Fn7579(m, i)
	a = m.M
	c = m.StepsLeft
	E = bM
	goto aa
ab:
	m.StepsLeft = c - 1
	bO = Fn9510(m, E, i)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ae
	}
	am = bO
	goto ac
ad:
	ao = am
	goto f
B:
	ap = 1
	m.StepsLeft = c - 1
	b2 = Fn9518(m, s, 25343125, ap)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == ap {
		l = s
		n = b
		o = h
		p = 3
		goto a
	}
	aq = b2
	goto C
D:
	m.StepsLeft = c
	return t
E:
	ar = 0
	b6 = m.G1
	if b6 == 2 {
		goto af
	}
	k = j
	I = 5
	as = ar
ag:
	ce = m.G1
	if ce == 2 {
		goto ah
	}
	J = ar
ai:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto aj
	}
	w = base.B2i32(k != 10)
ak:
	if w != 0 {
		goto al
	}
	at = 1
am:
	if at != 0 {
		goto an
	}
ao:
	cq = m.G1
	if cq == 0 {
		goto ap
	}
	K = w
aq:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(J == 1) != 0 {
		goto ar
	}
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
au:
	cE = m.G1
	if cE == 1 {
		l = u
		n = j
		o = v
		p = 4
		goto a
	}
	goto F
af:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	k = cb
	I = cc
	as = cd
	goto ag
g:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ay
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ax
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	goto au
ah:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	J = ck
	goto ai
aj:
	w = as
	goto ak
al:
	at = cl
	goto am
an:
	cn = m.G1
	au = 0
	if base.B2i32(cn == au)|base.B2i32(J == au) != 0 {
		goto av
	}
aw:
	cp = m.G1
	if cp == 0 {
		goto ax
	}
	goto ao
av:
	av = 0
	m.StepsLeft = c - 1
	Fn5066(m, 25280635, av)
	a = m.M
	c = m.StepsLeft
	co = m.G1
	if co == 1 {
		ax = w
		ay = av
		goto g
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = c - 1
	cr = Fn5080(m, k)
	a = m.M
	c = m.StepsLeft
	K = cr
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn5079(m, k, K, I)
	a = m.M
	c = m.StepsLeft
	aw = 1
	ct = m.G1
	if ct == aw {
		ax = K
		ay = aw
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
}
func Fn7755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, am, an, ao, ap, aq, d, ar, as, at, au, av, aw, g, h, e int32
	var s, O, P, ax, ay, az, aA, aB, aC, aD, j, aE, aF, aG, Q, R int32
	var S, k, l, t, T, U, aH, V, n, aI, aJ, aK, aL, aM, u, aN int32
	var aO, aP, o, v, W, aQ, aR, aS, aT, aU, aV, aW, X, aX, aY, w int32
	var aZ, Y, Z, a0, a1, aa, a2, a3, a4, a5, a6, a7, a8, x, a9, ba int32
	var bb, ab, bc, y, bd, c, be, bf, bg, ac, bh, ad, bi, ae, z, A int32
	var bj, B, bk, bl, af, bm, bn, C, ag, bo, D, bp, bq, br, bs, bt int32
	var p, bu, bv, bw, bx, E, F, ah, ai, by, bz, bA, bB, bC, bD, bE int32
	var aj, bF, bG, q, bH, G, H, I, bI, ak, al, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, r, bS, bT, bU, bV, bW, bX, J, K, L, N, bY int32
	var bZ, b0, b1, b2, b3, f, b4, b5, b6 int32
	_ = bJ
	i = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	g = l0
	h = l1
	e = l2
	s = i
	O = i
	P = i
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	j = i
h:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto i
	}
	aG = m.G0
	Q = aG - 16
	m.G0 = Q
	R = g + 176
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	k = S
	l = Q
	t = R
	T = base.B2i32(S != 2)
j:
	if T != 0 {
		goto k
	}
	U = 1
l:
	if U != 0 {
		goto m
	}
	c = k
n:
	be = m.G1
	if be == 0 {
		goto o
	}
p:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	ad = h
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	z = ad
	A = e
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	C = z
	ag = A
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
a:
	bX = m.G1
	if bX == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ar
	h = aw
	e = as
	s = at
	O = au
	P = av
	goto f
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = N
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	m.StepsLeft = b
	return
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	j = aD
	goto h
i:
	k = s
	l = O
	t = P
	T = s
	goto j
k:
	U = aE
	goto l
m:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(j == V) != 0 {
		goto B
	}
	y = k
C:
	bd = m.G1
	if bd == 0 {
		goto D
	}
E:
	c = y
	goto n
B:
	n = 0
	aI = m.G1
	if aI == 2 {
		goto F
	}
	o = n
	v = n
	W = n
G:
	aQ = m.G1
	if aQ == 2 {
		goto H
	}
	X = n
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
	w = W
K:
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(X == Y) != 0 {
		goto L
	}
	aa = o
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		J = h
		K = e
		L = k
		N = 0
		goto b
	}
	y = ab
	goto C
F:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	o = aN
	v = aO
	W = aP
	goto G
O:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	ab = 0
	goto c
H:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	X = aW
	goto I
J:
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	w = aY
	goto K
L:
	Z = 0
	m.StepsLeft = b - 1
	a0 = Fn9504(m, w, o, v, Z)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto O
	}
	aa = a0
	goto M
N:
	ab = aa
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = y
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	goto p
q:
	m.StepsLeft = b - 1
	bg = Fn9357(m, c, h, e)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bh = m.G1
	if bh == ac {
		J = h
		K = e
		L = c
		N = ac
		goto b
	}
	ad = bg
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c+12)))
	z = ae
	A = base.B2i32(ae <= 0)
	goto t
u:
	if A != 0 {
		goto a
	}
	B = c + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bk&32 != 0 {
		goto P
	}
	af = B
Q:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(af+z-1))))
	if bm != 10 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g+180)))
	C = bn
	ag = B
	goto v
P:
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	af = bl
	goto Q
w:
	D = 0
	bp = m.G1
	if bp == 2 {
		goto R
	}
	E = C
	F = c
	ah = D
	ai = D
S:
	by = m.G1
	if by == 2 {
		goto T
	}
	aj = D
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
	G = F
	H = ah
	I = ai
W:
	bI = m.G1
	ak = 0
	if base.B2i32(bI == ak)|base.B2i32(aj == ak) != 0 {
		goto X
	}
Y:
	bL = m.G1
	if bL == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		J = C
		K = ag
		L = c
		N = 2
		goto b
	}
	goto x
R:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	E = bu
	F = bv
	ah = bx
	ai = bw
	goto S
aa:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	goto d
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aj = bE
	goto U
V:
	bG = m.G0
	q = bG - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	bH = *(*int32)(unsafe.Add(a, _consts[42]))
	G = bH
	H = q + 12
	I = q
	goto W
X:
	al = 1
	m.StepsLeft = b - 1
	bJ = Fn10953(m, E, G, al, H)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == al {
		goto aa
	}
	goto Y
Z:
	m.G0 = I + 16
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(g+176))) = 2
	goto a
z:
	m.G0 = l + 16
	goto A
}
func Fn7773(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, L, N, O, P, Q, f, R, S, T, U, V, c, l, u, v int32
	var w, W, X, Y, Z, aa, ab, ac, n, ad, o, p, ae, q, x, y int32
	var d, af, z, A, B, e, ag, ah, C, r, i, ai, j, aj, D, ak int32
	var al, s, am, an, t, k, ao, E, ap, aq, F, G, ar, as, at, au int32
	var H, av, I, J, K, aw, ax, ay, az, aA, aB, g, aC, aD, aE int32
	h = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	c = l0
	l = l1
	u = h
	v = h
	w = h
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	n = h
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	q = l
	x = u
	y = v
	d = w
i:
	af = m.G1
	if q != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
m:
	as = m.G1
	if as == 0 {
		goto n
	}
b:
	av = m.G1
	if av == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 20
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = R
	l = S
	u = V
	v = T
	w = U
	goto e
c:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = K
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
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
	n = ac
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(c+168)))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+24)))
	ae = base.B2i32(p == 0)
	if p == 0 {
		goto a
	}
	q = base.B2i32(l == 0)
	x = ae
	y = p
	d = o
	goto i
j:
	z = af
	goto k
l:
	A = q
	B = x
	e = y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = m.G1
	if ag == 0 {
		goto q
	}
	r = A
	i = B
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	j = r
t:
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(n == D) != 0 {
		goto u
	}
v:
	al = m.G1
	if al == 0 {
		goto b
	}
	s = j
w:
	am = m.G1
	if am == 0 {
		goto x
	}
	t = s
	k = i
y:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
A:
	aq = m.G1
	if aq == 0 {
		goto B
	}
C:
	ar = m.G1
	if ar == 0 {
		goto b
	}
	goto m
q:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(uint32(ah)>>8)&127 - 14
	r = C
	i = base.B2i32(uint32(C) < 3)
	goto r
s:
	if i != 0 {
		s = r
		goto w
	}
	j = e + 4
	goto t
u:
	m.StepsLeft = b - 1
	Fn7774(m, c, j, 25275242)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		I = j
		J = i
		K = 0
		goto c
	}
	goto v
x:
	an = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[47])))
	t = an
	k = e + 4
	goto y
z:
	m.StepsLeft = b - 1
	Fn7774(m, c, k, t)
	a = m.M
	b = m.StepsLeft
	E = 1
	ap = m.G1
	if ap == E {
		I = t
		J = k
		K = E
		goto c
	}
	goto A
B:
	F = e + 24
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		A = F
		B = k
		e = G
		goto p
	}
	goto C
n:
	at = *(*int32)(unsafe.Add(a, uint32(d+52)))
	au = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if at < au {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if H == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+168))) = H
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+28))) = d
	goto a
}
func Fn7831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, D, E, F, G, H, g, I, J, K, L, f, l, e, v, N int32
	var O, P, Q, R, S, T, h, U, V, i, W, w, X, Y, b, Z int32
	var x, y, aa, z, ab, A, j, n, ac, o, ad, ae, d, af, ag, B int32
	var ah, ai, p, aj, q, r, s, t, ak, al, am, an, ao, ap, k, aq int32
	var ar, as int32
	var C, at, au, av, aw int64
	u = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	f = l0
	l = l1
	e = l2
	v = u
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	h = u
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	i = v
g:
	W = m.G1
	w = 0
	if base.B2i32(W == w)|base.B2i32(h == w) != 0 {
		goto h
	}
	b = i
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	j = f
	n = e
k:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	d = n
m:
	af = m.G1
	if af == 0 {
		goto n
	}
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
	p = j
q:
	aj = m.G1
	if aj == 0 {
		goto r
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
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = I
	l = L
	e = J
	v = K
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = t
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
	m.StepsLeft = c
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	h = T
	goto e
f:
	V = *(*int32)(unsafe.Add(a, uint32(f+204)))
	i = V
	goto g
h:
	m.StepsLeft = c - 1
	X = Fn7366(m, i, 84, 44, 4)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		q = f
		r = e
		s = i
		t = 0
		goto a
	}
	b = X
	goto i
j:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = C
	*(*int64)(unsafe.Add(a, uint32(b+12))) = C
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 21504
	at = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = at
	au = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = au
	x = f + 208
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aa << 15
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	A = z | ab&32767
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	j = A
	n = z
	goto k
l:
	o = 1
	m.StepsLeft = c - 1
	ad = Fn5614(m, o, 16)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == o {
		q = j
		r = n
		s = b
		t = o
		goto a
	}
	d = ad
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	goto o
p:
	B = 1
	m.StepsLeft = c - 1
	ah = Fn5614(m, B, 4)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == B {
		q = j
		r = d
		s = b
		t = 2
		goto a
	}
	p = ah
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	av = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = av
	aw = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = aw
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	m.StepsLeft = c
	return b
}
func Fn7867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, B, C, D, E, F, d, G, H, I, J, K, L, N, g, n int32
	var h, f, i, j, o, O, P, Q, R, S, T, U, p, V, s, q int32
	var W, X, k, Y, Z, l, aa, ab, t, ac, b, ad, u, v, w, ae int32
	var af, x, y, z, ag, ah, ai, aj, ak, al, e, am, an, ao int32
	var A, ap, aq, ar, as, at, au int64
	r = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	g = l0
	n = l1
	h = l2
	f = l3
	i = l4
	j = l5
	o = r
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	p = r
e:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(p == s) != 0 {
		goto f
	}
	k = o
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	l = h
i:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(p == 1) != 0 {
		goto j
	}
	b = l
k:
	ad = m.G1
	if ad == 0 {
		goto l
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
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = G
	n = N
	h = H
	f = I
	i = J
	j = K
	o = L
	goto c
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = z
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 28
	m.StepsLeft = c
	return 0
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	p = U
	goto e
f:
	q = 0
	m.StepsLeft = c - 1
	W = Fn7770(m, g, q, h, q, f)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		x = h
		y = o
		z = q
		goto a
	}
	k = W
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(g+204)))
	l = Z
	goto i
j:
	m.StepsLeft = c - 1
	ab = Fn7366(m, l, 86, 64, 4)
	a = m.M
	c = m.StepsLeft
	t = 1
	ac = m.G1
	if ac == t {
		x = l
		y = k
		z = t
		goto a
	}
	b = ab
	goto k
l:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = A
	*(*int64)(unsafe.Add(a, uint32(b+12))) = A
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 22016
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = n
	u = 32
	*(*int32)(unsafe.Add(a, uint32(k+u))) = b
	v = g + 208
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae&32767 | af<<15
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+u))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = as
	at = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = at
	au = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = au
	m.StepsLeft = c
	return b
}
func Fn7947(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aH, aI, aJ, aK, aL, j, aM, aN, aO, aP, aQ, aR, d, V, W int32
	var X, Y, Z, aS, aT, aU, aV, aW, aX, aY, v, aZ, a0, aa, ab, ac int32
	var ad, ae, af, w, l, g, x, y, a1, z, ag, o, a2, A, B, p int32
	var C, D, a3, ah, h, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, b, n, E, q, F, ai, aj, ak, G, bi, bj, bk int32
	var bl, bm, bn, bo, H, bp, bq, al, br, bs, bt, am, an, bu, bv, r int32
	var s, I, J, bw, ao, bx, by, ap, bz, aq, bA, bB, ar, bC, bD, bE int32
	var t, K, L, N, bF, bG, as, bH, at, bI, au, av, aw, ax, ay, bJ int32
	var bK, bL, bM, bN, bO, f, bP, bQ, bR, bS, bT, O, P, az, bU, bV int32
	var bW, Q, R, S, T, U, bX, aA, bY, u, bZ, aB, aC, aD, aE, aF int32
	var aG, b0, b1, b2, b3, b4, b5, k, b6, b7, b8 int32
	i = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	d = l0
	V = i
	W = i
	X = i
	Y = i
	Z = i
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	v = i
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	w = V
	l = W
	g = X
	x = Y
	y = Z
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	B = w
	p = l
	C = x
	D = y
l:
	a3 = m.G1
	ah = 0
	if base.B2i32(a3 == ah)|base.B2i32(v == ah) != 0 {
		goto m
	}
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
	Q = d
	R = B
	S = p
	T = C
	U = D
p:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	u = R
a:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = aM
	V = aR
	W = aN
	X = aO
	Y = aP
	Z = aQ
	goto f
b:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aG
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aC
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	m.StepsLeft = c
	return 0
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	v = aY
	goto h
i:
	a0 = m.G0
	aa = 16
	ab = a0 - aa
	m.G0 = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d+128)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+aa)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	af = 0
	w = af
	l = ad
	g = ab
	x = ae
	y = base.B2i32(ad|ae == af)
	goto j
k:
	if y != 0 {
		u = w
		goto a
	}
	if l != 0 {
		goto t
	}
	z = 25217435
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d+148)))
	if l != 0 {
		goto v
	}
	o = x
w:
	if o != 0 {
		goto x
	}
	A = -1
y:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	B = z
	p = o
	C = A
	D = ag
	goto l
t:
	z = 25214992
	goto u
v:
	o = l
	goto w
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	A = a2 >> 15
	goto y
m:
	h = 0
	a4 = m.G1
	if a4 == 2 {
		goto z
	}
	b = d
	n = h
	E = 25264396
	q = g
	F = h
	ai = h
	aj = h
	ak = h
	G = h
A:
	bi = m.G1
	if bi == 2 {
		goto B
	}
	H = h
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	r = n
	s = ai
	I = aj
	J = ak
E:
	bw = m.G1
	ao = 0
	if base.B2i32(bw == ao)|base.B2i32(H == ao) != 0 {
		goto F
	}
	ap = r
G:
	bz = m.G1
	if bz == 0 {
		goto H
	}
	t = b
	K = ap
	L = F
	N = G
I:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(H == 1) != 0 {
		goto J
	}
	at = t
K:
	bI = m.G1
	if bI == 0 {
		goto L
	}
c:
	bS = m.G1
	if bS == 1 {
		aB = d
		aC = B
		aD = p
		aE = C
		aF = D
		aG = 0
		goto b
	}
	goto n
z:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 36
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a9
	n = bh
	E = ba
	q = bb
	F = bc
	ai = bd
	aj = be
	ak = bf
	G = bg
	goto A
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ay
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ax
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 36
	goto c
B:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	H = bo
	goto C
D:
	bq = m.G0
	al = bq - 16
	m.G0 = al
	if n != 0 {
		goto M
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bt = *(*int32)(unsafe.Add(a, uint32(b+36)))
	am = bs - bt
	an = b + 144
N:
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+180)))
	r = bv
	s = al
	I = am
	J = bu
	goto E
M:
	br = *(*int32)(unsafe.Add(a, uint32(n+12)))
	am = br
	an = n + 8
	goto N
F:
	m.StepsLeft = c - 1
	bx = Fn6278(m, r)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		au = b
		av = r
		aw = F
		ax = G
		ay = 0
		goto d
	}
	ap = bx
	goto G
H:
	aq = b + 240
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bB = bA | 4096
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	ar = b + 260
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	bD = *(*int32)(unsafe.Add(a, uint32(b+152)))
	bE = *(*int32)(unsafe.Add(a, uint32(b+156)))
	t = bE
	K = ar
	L = bC
	N = bD
	goto I
J:
	m.StepsLeft = c - 1
	bG = Fn5035(m, L, N, J, I, t, E, q)
	a = m.M
	c = m.StepsLeft
	as = 1
	bH = m.G1
	if bH == as {
		au = t
		av = K
		aw = L
		ax = N
		ay = as
		goto d
	}
	at = bG
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	m.G0 = s + 16
	goto c
o:
	O = 1
	P = p + 4
	if P == 0 {
		u = O
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+144)))
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if az != bU {
		u = O
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d+260)))
	bW = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Q = bW
	R = O
	S = P
	T = az
	U = bV
	goto p
q:
	m.StepsLeft = c - 1
	Fn7931(m, g, U, S, T, Q)
	a = m.M
	c = m.StepsLeft
	aA = 1
	bY = m.G1
	if bY == aA {
		aB = Q
		aC = R
		aD = S
		aE = T
		aF = U
		aG = aA
		goto b
	}
	goto r
s:
	m.G0 = g + 16
	m.StepsLeft = c
	return u
}
func Fn8066(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, P, Q, R, S, T, j, U, V, W, g, v, w, X, Y, Z int32
	var aa, ab, ac, ad, k, ae, af, l, x, ag, h, n, y, o, z, ah int32
	var p, A, B, q, ai, e, d, b, C, aj, D, ak, al, am, E, F int32
	var an, G, H, ao, i, r, ap, I, aq, ar, s, as, J, at, au, t int32
	var av, K, aw, ax, L, N, O, ay, az, aA, aB, aC, aD, u, aE, aF int32
	var aG int32
	var aH, aI int64
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	g = l0
	v = f
	w = f
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	k = f
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	d = v
	b = w
	C = f
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	r = d
l:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(k == I) != 0 {
		goto m
	}
	s = r
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	J = s
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	t = g
r:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = U
	v = W
	w = V
	goto f
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = O
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
	m.StepsLeft = c
	return 0
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	k = ad
	goto h
i:
	af = m.G0
	l = af - 16
	m.G0 = l
	x = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	ag = *(*int32)(unsafe.Add(a, uint32(x+8)))
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = y & 2147418113
	if o == 858980353 {
		e = h
		goto a
	}
	if o == 1145307137 {
		e = h
		goto a
	}
	if y&2 == 0 {
		goto v
	}
	B = n
	q = o
w:
	if q == 858980353 {
		e = h
		goto a
	}
	if q == 1145307137 {
		e = h
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B-4)))
	e = ai
a:
	d = e
	b = l
	C = base.B2i32(e == 0)
	goto j
v:
	z = n
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z-4)))
	p = ah & -4
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if A&2 == 0 {
		z = p
		goto x
	}
	B = p
	q = A & 2147418113
	goto w
k:
	if C != 0 {
		J = d
		goto p
	}
	D = d & 3
	switch D - 1 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	if d&255 != 14 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	al = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(al)
	i = d
b:
	r = i
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	ao = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ao)
	i = d
	goto b
z:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(an)
	G = d & -4
	aI = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aI
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	i = H
	goto b
y:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(am)
	E = d & -4
	aH = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aH
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	i = F
	goto b
A:
	if D != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak&31 != 20 {
		goto d
	}
	goto B
m:
	m.StepsLeft = c - 1
	aq = Fn8061(m, b, g)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		L = g
		N = r
		O = 0
		goto c
	}
	s = aq
	goto n
o:
	m.G0 = b + 16
	m.StepsLeft = c
	return s
q:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	t = au
	goto r
s:
	m.StepsLeft = c - 1
	Fn5036(m, t, 25235144, 0)
	a = m.M
	c = m.StepsLeft
	K = 1
	aw = m.G1
	if aw == K {
		L = t
		N = J
		O = K
		goto c
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, av, aw, ax, ay, az, k, aA, aB, aC, aD, d, C, ac, D, aE int32
	var aF, aG, aH, aI, aJ, aK, l, aL, aM, n, o, f, aN, ad, E, aO int32
	var aP, aQ, aR, aS, p, aT, aU, aV, aW, q, g, F, G, aX, aY, aZ int32
	var a0, a1, a2, a3, h, a4, ae, a5, a6, e, a7, a8, H, i, a9, ba int32
	var bb, r, bc, af, bd, be, j, bf, bg, bh, I, bi, ag, bj, bk, bl int32
	var bm, s, t, u, v, bn, bo, bp, bq, br, bs, w, bt, bu, bv, ah int32
	var bw, c, bx, ai, by, aj, bz, bA, x, bB, ak, bC, J, bD, K, al int32
	var bE, bF, y, L, bG, N, bH, bI, O, am, bJ, an, ao, P, bK, Q int32
	var ap, bL, bM, aq, R, bN, bO, bP, bQ, bR, bS, S, bT, bU, bV, z int32
	var T, U, bW, bX, bY, bZ, b0, b1, b2, V, b3, ar, b4, b5, W, b6 int32
	var as, b7, b8, at, au, b9, ca, cb, cc, cd, ce, X, cf, cg, ch, ci int32
	var cj, Y, Z, aa, ab, ck, cl, cm, cn, co, cp, A, cq, cr, cs int32
	B = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	d = l0
	C = l1
	ac = B
	D = B
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	l = B
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	o = C
	f = ac
k:
	aN = m.G1
	ad = 0
	if base.B2i32(aN == ad)|base.B2i32(l == ad) != 0 {
		goto l
	}
	c = D
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	y = d
	L = o
o:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	O = y
q:
	if O != 0 {
		goto r
	}
	am = 0
s:
	bJ = m.G1
	if bJ != 0 {
		goto t
	}
	an = am
u:
	ao = O
	P = an
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	Q = ao
	ap = P
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	R = ap
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 2) != 0 {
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
f:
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
	C = aD
	ac = aB
	D = aC
	goto g
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ab
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aa
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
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
	l = aK
	goto i
j:
	aM = m.G0
	n = aM - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	o = n + 12
	f = n
	goto k
l:
	E = 0
	aO = m.G1
	if aO == 2 {
		goto D
	}
	q = d
	g = o
	F = E
	G = E
E:
	aX = m.G1
	if aX == 2 {
		goto F
	}
	h = E
G:
	a4 = m.G1
	ae = 0
	if base.B2i32(a4 == ae)|base.B2i32(h == ae) != 0 {
		goto H
	}
	e = F
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
	H = g
	i = G
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	r = H
M:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 1) != 0 {
		goto N
	}
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	j = r
Q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto R
	}
	I = i
S:
	bi = m.G1
	if I != 0 {
		goto T
	}
	ag = 1
U:
	if ag == 0 {
		goto c
	}
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 3) != 0 {
		goto V
	}
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
c:
	bm = m.G1
	if bm == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bw = m.G1
	if bw == 1 {
		Y = d
		Z = o
		aa = D
		ab = 0
		goto b
	}
	c = ah
	goto m
D:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aT
	g = aW
	F = aU
	G = aV
	goto E
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = v
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	ah = 0
	goto d
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	h = a3
	goto G
H:
	m.StepsLeft = b - 1
	a5 = Fn9969(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = g
		t = F
		u = G
		v = 0
		goto a
	}
	e = a5
	goto I
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	H = a8
	i = base.B2i32(e == 0)
	goto K
L:
	if i != 0 {
		j = H
		goto Q
	}
	m.StepsLeft = b - 1
	ba = Fn9966(m, e)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bb = Fn8074(m, e)
	a = m.M
	b = m.StepsLeft
	r = bb
	goto M
N:
	m.StepsLeft = b - 1
	Fn8088(m, 25208972, q, r)
	a = m.M
	b = m.StepsLeft
	af = 1
	bd = m.G1
	if bd == af {
		s = r
		t = e
		u = i
		v = af
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	bg = Fn9981(m, j)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		s = j
		t = e
		u = i
		v = 2
		goto a
	}
	I = bg
	goto S
T:
	ag = bi
	goto U
V:
	m.StepsLeft = b - 1
	Fn8088(m, 25208972, q, j)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		s = j
		t = e
		u = I
		v = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ah = e
	goto d
n:
	ai = 0
	if c == ai {
		ao = d
		P = ai
		goto v
	}
	by = base.B2i32(4294967152 <= uint32(c-4048))
	if 4294967152 <= uint32(c-4048) {
		Q = d
		ap = by
		goto x
	}
	aj = d + 20
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if bz&1 == 0 {
		goto Z
	}
	x = aj
aa:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bB == 3 {
		goto ab
	}
	K = x
ac:
	al = 8
	bE = *(*int32)(unsafe.Add(a, uint32(K+al)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bF
	y = f + al
	L = K
	goto o
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	x = bA
	goto aa
ab:
	ak = x
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	J = *(*int32)(unsafe.Add(a, uint32(bC+20)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bD == 3 {
		ak = J
		goto ad
	}
	K = J
	goto ac
p:
	N = 1
	m.StepsLeft = b - 1
	bH = Fn8180(m, y, c, N)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == N {
		Y = y
		Z = L
		aa = c
		ab = N
		goto b
	}
	O = bH
	goto q
r:
	am = 6
	goto s
t:
	an = L
	goto u
w:
	m.G0 = f + 16
	m.StepsLeft = b
	return P
y:
	if c&1 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	bM = Fn9954(m, c)
	a = m.M
	b = m.StepsLeft
	aq = bM
af:
	R = aq
	goto z
ae:
	aq = c<<8 | 14
	goto af
A:
	bO = m.G1
	if bO == 2 {
		goto ag
	}
	z = 25271795
	T = Q
	U = R
ah:
	bW = m.G1
	if bW == 2 {
		goto ai
	}
	V = 0
aj:
	b3 = m.G1
	ar = 0
	if base.B2i32(b3 == ar)|base.B2i32(V == ar) != 0 {
		goto ak
	}
	W = z
al:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(V == 1) != 0 {
		goto am
	}
an:
	b8 = m.G1
	if b8 == 0 {
		goto ao
	}
ap:
	ci = m.G1
	if ci == 1 {
		Y = Q
		Z = R
		aa = c
		ab = 2
		goto b
	}
	goto B
ag:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	z = bT
	T = bU
	U = bV
	goto ah
e:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = au
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(X))) = at
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	goto ap
ai:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	V = b2
	goto aj
ak:
	m.StepsLeft = b - 1
	b4 = Fn9489(m, z)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		at = z
		au = 0
		goto e
	}
	W = b4
	goto al
am:
	m.StepsLeft = b - 1
	Fn8079(m, W, T, U)
	a = m.M
	b = m.StepsLeft
	as = 1
	b7 = m.G1
	if b7 == as {
		at = W
		au = as
		goto e
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8373(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, O, P, Q, R, S, e, T, U, V, W, X, i, E, F, j int32
	var k, Y, Z, aa, ab, ac, ad, ae, f, af, ag, w, G, g, x, ah int32
	var H, I, ai, aj, c, ak, al, J, am, l, an, n, y, K, L, ao int32
	var o, z, ap, A, B, p, q, aq, ar, as, C, D, at, au, av, aw int32
	var N, ax, r, s, t, u, v, ay, az, aA, aB, aC, aD, h, aE, aF int32
	var aG int32
	d = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	i = l0
	E = d
	F = d
	j = d
	k = d
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	f = d
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	g = E
	x = F
h:
	ah = m.G1
	H = 0
	if base.B2i32(ah == H)|base.B2i32(f == H) != 0 {
		goto i
	}
	c = i
j:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(f == 1) != 0 {
		goto k
	}
	l = k
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	o = g
	z = j
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	p = o
	q = z
p:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 2) != 0 {
		goto q
	}
r:
	as = m.G1
	if as == 0 {
		goto s
	}
t:
	C = p
	D = q
b:
	at = m.G1
	if at == 0 {
		goto u
	}
v:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 3) != 0 {
		goto w
	}
	N = c
x:
	ax = m.G1
	if ax == 0 {
		goto y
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
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = T
	E = X
	F = U
	j = V
	k = W
	goto d
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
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
	f = ae
	goto f
g:
	ag = m.G0
	w = ag - 16
	m.G0 = w
	G = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = G
	g = G
	x = w
	goto h
i:
	I = 0
	m.StepsLeft = b - 1
	ai = Fn8328(m, g, i, I)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		r = i
		s = g
		t = j
		u = k
		v = I
		goto a
	}
	c = ai
	goto j
k:
	m.StepsLeft = b - 1
	al = Fn8374(m, c)
	a = m.M
	b = m.StepsLeft
	J = 1
	am = m.G1
	if am == J {
		r = c
		s = g
		t = j
		u = k
		v = J
		goto a
	}
	l = al
	goto l
m:
	n = c + 12
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	K = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(y+4))) = L
	*(*int32)(unsafe.Add(a, uint32(L))) = y
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = n
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	o = base.B2i32(ao != 1)
	z = y
	goto n
o:
	if o != 0 {
		C = o
		D = z
		goto b
	}
	A = c + 8
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		C = A
		D = B
		goto b
	}
	p = A
	q = B
	goto p
q:
	m.StepsLeft = b - 1
	Fn8313(m, q)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		r = c
		s = p
		t = q
		u = l
		v = 2
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto t
u:
	m.StepsLeft = b - 1
	Fn5800(m, c, 24)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	m.StepsLeft = b - 1
	av = Fn8359(m, l)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = c
		s = C
		t = D
		u = l
		v = 3
		goto a
	}
	N = av
	goto x
y:
	m.G0 = x + 16
	m.StepsLeft = b
	return N
}
func Fn8423(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, O, P, Q, R, S, d, T, U, V, W, X, j, t, u, v int32
	var w, Y, Z, aa, ab, ac, ad, ae, x, af, ag, k, y, z, ah, e int32
	var l, g, A, B, C, D, E, F, h, G, ai, n, o, H, I, J int32
	var p, q, r, i, aj, K, ak, L, s, al, N, am, an, ao, ap, aq int32
	var ar, as, at, f, au, av, aw int32
	c = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	j = c
	t = c
	u = c
	v = c
	w = c
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	x = c
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	I = l0
	J = j
	p = t
	q = u
	r = v
	i = w
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	s = J
j:
	al = m.G1
	N = 0
	if base.B2i32(al == N)|base.B2i32(x == N) != 0 {
		goto k
	}
a:
	an = m.G1
	if an == 0 {
		goto l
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
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = T
	t = U
	u = X
	v = V
	w = W
	goto d
m:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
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
	x = ae
	goto f
g:
	ag = m.G0
	k = ag - 16
	m.G0 = k
	y = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	z = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if ah != 0 {
		n = j
		o = z
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = e + 60
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if g == 1 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == g {
		goto p
	}
	G = h
q:
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	ai = base.B2i32(g != h)
	if g != h {
		goto n
	}
	n = ai
	o = z
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = base.B2i32(H&-3 == 0)
	J = n
	p = H
	q = o
	r = k
	i = y
	goto h
o:
	A = 4
	B = *(*int32)(unsafe.Add(a, uint32(e+A)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	*(*int32)(unsafe.Add(a, uint32(C+A))) = B
	D = *(*int32)(unsafe.Add(a, uint32(e+48)))
	E = 0
	F = base.B2i32(D == E)
	if F == E {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn12692(m, e)
	a = m.M
	b = m.StepsLeft
	n = F
	o = 1
	goto b
r:
	m.StepsLeft = b - 1
	Fn12692(m, D)
	a = m.M
	b = m.StepsLeft
	goto s
p:
	G = 3
	goto q
i:
	if I != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if K != 0 {
		goto t
	}
	L = 0
u:
	s = L
	goto j
t:
	ak = *(*int32)(unsafe.Add(a, uint32(K+12)))
	L = ak
	goto u
k:
	m.StepsLeft = b - 1
	Fn8496(m, i, s, p, q)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto m
	}
	goto a
l:
	m.G0 = r + 16
	m.StepsLeft = b
	return 2
}
func Fn8484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ai, aj, ak, al, am, h, an, ao, ap, aq, i, f, k, z, ar int32
	var as, at, au, av, aw, ax, l, ay, az, c, aA, A, B, C, D, n int32
	var e, aB, E, F, aC, aD, aE, aF, aG, aH, aI, aJ, G, H, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, I, J, o, aU, aV, aW, K, L int32
	var aX, p, aY, aZ, a0, a1, a2, q, a3, a4, a5, d, N, O, a6, a7 int32
	var a8, a9, ba, bb, bc, r, bd, P, Q, R, be, S, s, g, bf, bg int32
	var bh, T, U, bi, bj, t, bk, V, u, bl, W, X, bm, bn, v, bo int32
	var bp, bq, Y, w, br, bs, Z, bt, aa, ab, ac, bu, bv, bw, bx, by int32
	var bz, x, bA, bB, bC, ad, bD, bE, ae, bF, bG, bH, bI, af, ag, ah int32
	var bJ, bK, bL, bM, bN, bO, j, bP, bQ, bR int32
	_ = bs
	y = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	i = l0
	f = l1
	k = l2
	z = y
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	l = y
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	n = k
	e = z
i:
	aB = m.G1
	E = 0
	if base.B2i32(aB == E)|base.B2i32(l == E) != 0 {
		goto j
	}
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	K = f
	L = n
m:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = an
	f = ao
	k = ap
	z = aq
	goto e
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ah
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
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
	l = ax
	goto g
h:
	az = m.G0
	c = az - 32
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + 72
	A = f + 76
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = c + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	n = c + 8
	e = c
	goto i
j:
	F = 0
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto q
	}
	G = F
r:
	if base.B2i32(aC == F)|base.B2i32(G == 0) != 0 {
		goto s
	}
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
v:
	aR = m.G1
	if aR == 1 {
		af = f
		ag = n
		ah = 0
		goto b
	}
	goto k
w:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = H
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	goto v
q:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	G = aJ
	goto r
s:
	H = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25272528, H)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto w
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aT == 0 {
		goto x
	}
y:
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	if o != 0 {
		goto z
	}
A:
	K = f - -64
	L = o
	goto m
x:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	*(*int32)(unsafe.Add(a, uint32(J+4))) = I
	goto y
z:
	aU = *(*int32)(unsafe.Add(a, uint32(o+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+320))) = uint8(aW)
	goto A
n:
	p = 0
	aY = m.G1
	if aY == 2 {
		goto B
	}
	d = i
	N = p
	O = p
C:
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	r = p
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	s = N
	g = O
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	u = s
I:
	bl = m.G1
	W = 0
	if base.B2i32(bl == W)|base.B2i32(r == W) != 0 {
		goto J
	}
	v = u
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	w = d
M:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 1) != 0 {
		goto N
	}
a:
	ad = 1
	bD = m.G1
	if bD == ad {
		af = K
		ag = L
		ah = ad
		goto b
	}
	goto o
B:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = a3
	N = a5
	O = a4
	goto C
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ac
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	goto a
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	r = bc
	goto E
F:
	P = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+180)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R&8192 != 0 {
		goto O
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	S = be
P:
	s = S
	g = P
	goto G
O:
	S = int32(uint32(R)>>15) & 127
	goto P
H:
	if s == 0 {
		goto Q
	}
	U = g + 160
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bj = bi & 127
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bj)
	t = d + 16
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bk | 2
	V = t
R:
	u = V
	goto I
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(d+20)))
	T = bg & (bh ^ -1)
	if T != 0 {
		V = T
		goto R
	}
	goto a
J:
	X = 1
	m.StepsLeft = b - 1
	bm = Fn10030(m, g, X)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == X {
		aa = d
		ab = u
		ac = 0
		goto c
	}
	v = bm
	goto K
L:
	if v == 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Y = Fn9148(m, g)
	a = m.M
	b = m.StepsLeft
	if Y == 2 {
		goto a
	}
	w = Y
	goto M
S:
	bp = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if bp&(bq^-1)&10 == 0 {
		goto a
	}
	goto T
N:
	m.StepsLeft = b - 1
	bs = Fn9151(m, w)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bt = m.G1
	if bt == Z {
		aa = w
		ab = v
		ac = Z
		goto c
	}
	goto a
p:
	ae = *(*int32)(unsafe.Add(a, _consts[22]))
	if ae != 0 {
		goto U
	}
V:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + 32
	m.StepsLeft = b
	return bI
U:
	bF = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(bG+320))) = uint8(bH)
	goto V
}
func Fn8495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, N, O, P, Q, R, d, S, T, U, V, W, i, j, w, x int32
	var y, X, Y, Z, aa, ab, ac, ad, e, ae, z, af, A, B, ag, ah int32
	var r, C, ai, k, c, s, t, aj, D, E, ak, al, u, am, an, l int32
	var F, v, ao, ap, G, aq, f, ar, as, at, au, H, av, aw, n, ax int32
	var ay, az, o, aA, I, J, aB, K, L, aC, p, q, aD, aE, aF, aG int32
	var aH, aI, g, aJ, aK, aL int32
	h = 0
	N = m.G1
	if N == 2 {
		goto b
	}
	i = l0
	j = l1
	w = h
	x = h
	y = h
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	e = h
e:
	ae = m.G1
	if ae == 0 {
		goto f
	}
	k = j
	c = w
	s = x
	t = y
g:
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(e == D) != 0 {
		goto h
	}
	u = k
i:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto j
	}
	l = base.B2i32(u == 0)
k:
	if l != 0 {
		goto l
	}
	F = 1
m:
	if F != 0 {
		goto n
	}
	J = l
o:
	aB = m.G1
	if aB != 0 {
		goto p
	}
	K = 10
q:
	L = K
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = S
	j = W
	w = T
	x = U
	y = V
	goto c
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = q
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
	m.StepsLeft = b
	return 0
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	e = ad
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if z != 0 {
		goto t
	}
	A = 0
u:
	B = j + 20
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if ag&1 == 0 {
		goto v
	}
	r = B
w:
	C = r + 4
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	k = ai
	c = A
	s = r
	t = C
	goto g
t:
	af = *(*int32)(unsafe.Add(a, uint32(z+12)))
	A = af
	goto u
v:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	r = ah
	goto w
h:
	E = 0
	m.StepsLeft = b - 1
	ak = Fn8485(m, c, k, E)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		p = k
		q = E
		goto a
	}
	u = ak
	goto i
j:
	l = u
	goto k
l:
	F = am
	goto m
n:
	v = l
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	f = v
z:
	ar = m.G1
	if base.B2i32(ar == 0)&base.B2i32(f != 10) != 0 {
		L = f
		goto r
	}
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	H = f
B:
	av = m.G1
	if av == 0 {
		goto C
	}
	n = H
D:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	o = n
F:
	aA = m.G1
	if o != 0 {
		goto G
	}
	I = 1
H:
	if I == 0 {
		v = o
		goto x
	}
	J = o
	goto o
y:
	m.StepsLeft = b - 1
	ap = Fn8325(m, c, s)
	a = m.M
	b = m.StepsLeft
	G = 1
	aq = m.G1
	if aq == G {
		p = v
		q = G
		goto a
	}
	f = ap
	goto z
A:
	m.StepsLeft = b - 1
	at = Fn8326(m, i, c, 0)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		p = f
		q = 2
		goto a
	}
	H = at
	goto B
C:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	n = aw
	goto D
E:
	m.StepsLeft = b - 1
	ay = Fn8485(m, c, n, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		p = n
		q = 3
		goto a
	}
	o = ay
	goto F
G:
	I = aA
	goto H
p:
	K = J
	goto q
s:
	m.StepsLeft = b
	return L
}
func Fn8871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, l, n, o, A, B, d, p, q, C, D, e, r, s, h int32
	var i, E, t, j, F, u, k, v, w, G, x, H, f, y, I, z int32
	var J, g, K, L int32
	var N, O, P, Q, R, S, T int64
	b = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if c == 0 {
		goto b
	}
	if 2 < c {
		h = c
		i = b
		goto c
	}
	if 2 < b {
		h = c
		i = b
		goto c
	}
	l = 4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+32))))
	o = base.I32_extend8_s(n)
	if o < 0 {
		d = l
		goto d
	}
	if o == 0 {
		goto h
	}
i:
	B = int32(*(*int16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[50]))))
	d = B
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2+32))))
	q = base.I32_extend8_s(p)
	if q < 0 {
		e = l
		goto e
	}
	if q == 0 {
		goto j
	}
k:
	D = int32(*(*int16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[50]))))
	e = D
e:
	if 1 < b {
		goto l
	}
	r = d
m:
	if 1 < c {
		goto n
	}
	s = e
o:
	h = s
	i = r
c:
	E = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	t = 0
	j = i << (uint(base.B2i32(E <= t)) % 32)
	if j <= t {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	u = 0
	k = h << (uint(base.B2i32(F <= u)) % 32)
	if k <= u {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == -1 {
		f = v
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = w - G
	if 99 < uint32(x) {
		f = k
		goto f
	}
	H = int32(*(*int16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[51]))))
	f = k * H
f:
	y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if y == -1 {
		g = v
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = y - I
	if 99 < uint32(z) {
		goto p
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[51]))))
	g = j * J
g:
	if f < g {
		goto b
	}
	if g < f {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(L) <= uint32(K) {
		goto a
	}
b:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = T
a:
	return
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 1 < A {
		d = 20
		goto d
	}
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 1 < C {
		e = 20
		goto e
	}
	goto k
l:
	r = d + 5
	goto m
n:
	s = e + 5
	goto o
p:
	g = j
	goto g
}
func Fn8900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, H, I, J, K, e, L, N, O, P, Q, d, c, f, v int32
	var k, R, S, T, U, V, W, X, w, Y, Z, l, aa, ab, n, ac int32
	var x, ad, ae, y, af, ag, z, A, B, o, p, q, r, C, D, E int32
	var s, ah, h, t, u, ai, aj, ak, F, i, al, am, an, ao, ap, aq int32
	var ar, as, g, at, au, av int32
	_ = ah
	j = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	d = l0
	c = l1
	f = l2
	v = j
	k = j
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	w = j
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	l = v
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	n = l
j:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(w == x) != 0 {
		goto k
	}
	y = d
l:
	af = m.G1
	if af == 0 {
		goto m
	}
a:
	ag = m.G1
	if ag == 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	F = k
q:
	i = F
b:
	al = m.G1
	if al == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = L
	c = Q
	f = N
	v = O
	k = P
	goto d
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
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
	w = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = base.B2i32(1 < Z)
	goto h
i:
	if l != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+24)))
	n = ab
	goto j
k:
	m.StepsLeft = b - 1
	ad = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto s
	}
	y = ad
	goto l
m:
	if 255 < uint32(c) {
		goto a
	}
	if y < 2 {
		goto o
	}
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if z == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A + 4
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != 0 {
		goto u
	}
	u = o
v:
	if uint32(p) <= uint32(u) {
		i = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B+u<<3)))
	i = base.B2i32(uint32(ai) <= uint32(c))
	goto b
t:
	i = 0
	goto b
u:
	q = o
	r = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = q + r
	D = 1
	E = int32(uint32(C) >> (uint(D) % 32))
	s = *(*int32)(unsafe.Add(a, uint32(B+(C<<2|4))))
	ah = base.B2i32(uint32(s) < uint32(c))
	if uint32(s) < uint32(c) {
		goto x
	}
	h = q
y:
	if uint32(s) < uint32(c) {
		goto z
	}
	t = E
A:
	if uint32(h) < uint32(t) {
		q = h
		r = t
		goto w
	}
	u = h
	goto v
x:
	h = E + D
	goto y
z:
	t = r
	goto A
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(c)>>3)+8))))
	F = int32(uint32(ak)>>(uint(c&7)%32)) & 1
	goto q
r:
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.StepsLeft = b
	return i ^ am&1
}
func Fn9140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, S, T, U, V, W, d, X, Y, Z, aa, ab, ac, w, x, c int32
	var g, I, h, ad, ae, af, ag, ah, ai, aj, l, ak, e, al, am, J int32
	var K, y, n, i, an, o, z, A, ao, L, ap, aq, N, ar, O, as int32
	var B, at, p, q, r, au, av, s, aw, ax, P, ay, Q, R, C, az int32
	var j, t, u, v, aA, aB, aC, D, E, F, G, H, aD, aE, aF, aG int32
	var aH, aI, f, aJ, aK, aL int32
	k = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	w = l0
	x = l1
	c = l2
	g = k
	I = k
	h = k
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	l = k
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
	y = g
	n = e
	i = h
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	A = y
l:
	ao = m.G1
	L = 0
	if base.B2i32(ao == L)|base.B2i32(l == L) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	N = A
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	p = c
	q = N
	r = n
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	s = p
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	Q = q
v:
	R = s
	C = Q
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	j = R
	t = C
	u = r
	v = i
a:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	aC = m.G1
	if aC == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = X
	x = ac
	c = Y
	g = aa
	I = Z
	h = ab
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = H
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 24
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
	e = I
	goto h
i:
	if e != 0 {
		j = c
		t = g
		u = e
		v = h
		goto a
	}
	if c&3 != 0 {
		j = c
		t = g
		u = e
		v = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		j = c
		t = g
		u = e
		v = h
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = J & -2
	y = K
	n = K
	i = J
	goto j
k:
	o = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 27862092 {
		N = o
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto B
	}
	A = z
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, n, 27862092)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		D = c
		E = A
		F = n
		G = i
		H = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = c + 20
	if i&1 == 0 {
		goto C
	}
	B = O
D:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	p = B
	q = 2
	r = base.B2i32(at != 1)
	goto r
C:
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	B = as
	goto D
s:
	if r != 0 {
		R = p
		C = q
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	s = av
	goto t
u:
	m.StepsLeft = b - 1
	ax = Fn4840(m, s, w, x)
	a = m.M
	b = m.StepsLeft
	P = 1
	ay = m.G1
	if ay == P {
		D = s
		E = q
		F = r
		G = i
		H = P
		goto b
	}
	Q = ax
	goto v
x:
	m.StepsLeft = b
	return C
y:
	m.StepsLeft = b - 1
	Fn5077(m, j, 25185447)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		D = j
		E = t
		F = u
		G = v
		H = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9184(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, J, K, L, N, O, h, P, Q, R, S, T, c, d, i, B int32
	var j, U, V, W, X, Y, Z, aa, k, ab, e, ac, ad, C, D, y int32
	var f, g, ae, p, z, A, af, E, ag, ah, F, ai, G, aj, H, q int32
	var ak, al, I, am, l, an, ao, ap, aq, r, s, t, ar, as, at, u int32
	var v, w, x, au, av, aw, ax, ay, az, n, aA, aB, aC int32
	o = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	c = l0
	d = l1
	i = o
	B = o
	j = o
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	k = o
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	y = i
	f = e
	g = j
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	A = y
m:
	af = m.G1
	E = 0
	if base.B2i32(af == E)|base.B2i32(k == E) != 0 {
		goto n
	}
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
	F = A
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
	q = F
s:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	l = q
u:
	an = m.G1
	if an == 0 {
		goto v
	}
w:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
a:
	aq = m.G1
	if aq == 0 {
		goto y
	}
	r = l
	s = f
	t = g
c:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	at = m.G1
	if at == 0 {
		goto B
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
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = P
	d = T
	i = Q
	B = R
	j = S
	goto e
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = x
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 20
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
	k = aa
	goto g
h:
	e = B
	goto i
j:
	if e != 0 {
		r = i
		s = e
		t = j
		goto c
	}
	if c&3 != 0 {
		r = i
		s = e
		t = j
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad&31 != 12 {
		r = i
		s = e
		t = j
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	y = D
	f = D
	g = C
	goto k
l:
	p = y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 27862220 {
		F = p
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if z != 0 {
		p = z
		goto C
	}
	A = z
	goto m
n:
	m.StepsLeft = b - 1
	Fn5076(m, f, 27862220)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		u = A
		v = f
		w = g
		x = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	G = c + 20
	if g&1 != 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aj
E:
	q = H
	goto s
D:
	H = G
	goto E
t:
	m.StepsLeft = b - 1
	al = Fn9432(m, q, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	am = m.G1
	if am == I {
		u = q
		v = f
		w = g
		x = I
		goto b
	}
	l = al
	goto u
v:
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn5606(m, c, d)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		u = l
		v = f
		w = g
		x = 2
		goto b
	}
	goto a
y:
	m.StepsLeft = b
	return base.B2i32(l == 0)
z:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25185210)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = r
		v = s
		w = t
		x = 3
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9240(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, t, R, S, T, c, A, e, U, V, W int32
	var X, Y, Z, aa, f, ab, B, u, d, ac, C, D, E, j, g, ad int32
	var v, F, ae, G, af, ag, ah, H, ai, I, aj, k, ak, al, J, am int32
	var w, an, K, x, y, ao, ap, l, aq, ar, as, h, n, o, at, au int32
	var av, p, q, r, s, aw, ax, ay, az, aA, aB, z, aC, aD, aE int32
	i = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	A = i
	e = i
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	f = i
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	u = i
	d = A
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	E = u
	j = d
	g = e
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
l:
	ae = m.G1
	G = 0
	if base.B2i32(ae == G)|base.B2i32(f == G) != 0 {
		goto m
	}
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	k = j
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	w = c
t:
	an = m.G1
	if an == 0 {
		goto u
	}
	K = w
	x = k
	y = g
v:
	ao = m.G1
	if ao == 0 {
		goto w
	}
	l = K
x:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	as = m.G1
	if as == 0 {
		goto A
	}
	h = l
	n = x
	o = y
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	av = m.G1
	if av == 0 {
		goto D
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
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+4))
	T = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = R
	A = S
	e = T
	goto d
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = s
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = r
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
	f = aa
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	u = B
	d = base.B2i32(33554432 <= uint32(B))
	goto h
i:
	if d != 0 {
		K = c
		x = d
		y = e
		goto v
	}
	if c == 0 {
		h = c
		n = d
		o = e
		goto b
	}
	if c&3 != 0 {
		h = c
		n = d
		o = e
		goto b
	}
	if u&31 != 12 {
		h = c
		n = d
		o = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	j = D
	g = C
	goto j
k:
	v = E
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27862220 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if F != 0 {
		v = F
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, j, 27862220)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		p = c
		q = j
		r = g
		s = 0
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
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ai
G:
	aj = *(*int32)(unsafe.Add(a, uint32(I+8)))
	k = aj
	goto r
F:
	I = H
	goto G
s:
	m.StepsLeft = b - 1
	al = Fn9262(m, c, k)
	a = m.M
	b = m.StepsLeft
	J = 1
	am = m.G1
	if am == J {
		p = c
		q = k
		r = g
		s = J
		goto a
	}
	w = al
	goto t
u:
	m.StepsLeft = b
	return w
w:
	ap = *(*int32)(unsafe.Add(a, _consts[35]))
	l = ap
	goto x
y:
	m.StepsLeft = b - 1
	Fn5036(m, l, 25231165, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		p = l
		q = x
		r = y
		s = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn5077(m, h, 25185210)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		p = h
		q = n
		r = o
		s = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aJ, aK, aL, aM, aN, e, aO, aP, aQ, aR, aS, aT, c, J, K int32
	var aa, ab, L, aU, aV, aW, aX, aY, aZ, a0, i, a1, ac, ad, N, j int32
	var a2, ae, k, a3, a4, a5, a6, a7, l, a8, a9, ba, bb, bc, w, af int32
	var ag, ah, ai, bd, be, bf, bg, bh, bi, bj, x, bk, bl, aj, ak, al int32
	var O, bm, bn, n, o, p, y, bo, am, z, bp, an, bq, br, q, bs int32
	var ao, f, ap, bt, aq, A, bu, bv, ar, bw, g, bx, P, by, B, bz int32
	var bA, Q, bB, bC, as, bD, R, S, T, U, bE, bF, bG, bH, bI, bJ int32
	var r, bK, bL, bM, at, bN, d, bO, s, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, au, bY, bZ, t, u, b0, b1, b2, b3, b4, b5, b6, V, b7 int32
	var av, b8, aw, ax, b9, ca, W, cb, C, cc, cd, X, ce, cf, ay, cg int32
	var az, ch, aA, aB, aC, ci, cj, ck, cl, cm, cn, aD, co, cp, cq, Y int32
	var aE, cr, aF, aG, cs, aH, ct, cu, aI, D, cv, cw, cx, E, cy, cz int32
	var cA, Z, cB, cC, cD, F, G, H, I, cE, cF, cG, cH, cI, cJ, h int32
	var cK, cL, cM int32
	v = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	c = l0
	J = l1
	K = l2
	aa = v
	ab = v
	L = v
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	i = v
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	N = aa
	j = ab
l:
	a2 = m.G1
	ae = 0
	if base.B2i32(a2 == ae)|base.B2i32(i == ae) != 0 {
		goto m
	}
	d = N
n:
	bO = m.G1
	if bO != 0 {
		goto o
	}
	s = base.B2i32(c == 0)
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	aF = c
t:
	aG = aF
u:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	D = aG
w:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	E = D
d:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	Z = E
B:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	cD = m.G1
	if cD == 0 {
		goto E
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
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aO
	J = aT
	K = aP
	aa = aQ
	ab = aR
	L = aS
	goto h
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = I
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = H
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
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
	i = a0
	goto j
k:
	ac = m.G0
	ad = ac - 16
	m.G0 = ad
	N = ac
	j = ad
	goto l
m:
	k = 0
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	w = 120
	af = k
	ag = k
	ah = k
	ai = k
G:
	bd = m.G1
	if bd == 2 {
		goto H
	}
	x = k
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	n = af
	o = ag
	p = ah
	y = ai
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	z = w
M:
	bp = m.G1
	an = 0
	if base.B2i32(bp == an)|base.B2i32(x == an) != 0 {
		goto N
	}
	q = n
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	f = z
	ap = q
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	A = ap
S:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
	g = A
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	P = o
W:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	Q = f
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
aa:
	as = g
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bN = m.G1
	if bN == 1 {
		F = c
		G = N
		H = L
		I = 0
		goto a
	}
	d = at
	goto n
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = a8
	af = bc
	ag = a9
	ah = ba
	ai = bb
	goto G
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = U
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = y
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	at = 0
	goto e
H:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	x = bj
	goto I
J:
	bl = m.G0
	aj = bl - 16
	m.G0 = aj
	ak = w + 17
	al = 24
	if uint32(al) < uint32(ak) {
		goto ad
	}
	O = al
ae:
	m.StepsLeft = b - 1
	bm = Fn5755(m, O)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, _consts[7]))
	n = base.B2i32(bm == 0)
	o = O
	p = aj
	y = bn
	goto K
ad:
	O = ak
	goto ae
L:
	if n != 0 {
		f = w
		ap = n
		goto Q
	}
	m.StepsLeft = b - 1
	am = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = am
	z = am
	goto M
N:
	m.StepsLeft = b - 1
	bq = Fn5601(m, z, y, 5, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		R = z
		S = n
		T = o
		U = 0
		goto b
	}
	q = bq
	goto O
P:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(q+16))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(q+12))) = ao
	as = q
	goto ab
R:
	m.StepsLeft = b - 1
	aq = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aq
	A = aq
	goto S
T:
	m.StepsLeft = b - 1
	bv = Fn5601(m, A, y, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bw = m.G1
	if bw == ar {
		R = f
		S = A
		T = o
		U = ar
		goto b
	}
	g = bv
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	P = g + 16
	goto W
X:
	B = 1
	m.StepsLeft = b - 1
	bz = Fn5803(m, B, f, B, B)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == B {
		R = f
		S = g
		T = P
		U = 2
		goto b
	}
	Q = bz
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bC)
	goto aa
ac:
	m.G0 = p + 16
	at = as
	goto e
o:
	s = L
	goto p
q:
	if s != 0 {
		aG = c
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bQ != 1 {
		E = c
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	if bR&1 != 0 {
		E = c
		goto d
	}
	goto r
s:
	bT = m.G1
	if bT == 2 {
		goto af
	}
	t = d
	u = c
ag:
	b0 = m.G1
	if b0 == 2 {
		goto ah
	}
	V = 0
ai:
	b7 = m.G1
	if u != 0 {
		goto aj
	}
	av = 1
ak:
	if av != 0 {
		goto al
	}
	C = t
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
	X = u
ao:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(V == 1) != 0 {
		goto ap
	}
	az = C
aq:
	ch = m.G1
	if ch == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	cr = m.G1
	if cr == aE {
		F = c
		G = d
		H = s
		I = aE
		goto a
	}
	aF = Y
	goto t
af:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	bZ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	t = bY
	u = bZ
	goto ag
f:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	Y = 0
	goto c
ah:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	V = b6
	goto ai
aj:
	av = b7
	goto ak
al:
	b8 = m.G1
	aw = 0
	if base.B2i32(b8 == aw)|base.B2i32(V == aw) != 0 {
		goto as
	}
	W = t
at:
	cb = m.G1
	if cb == 0 {
		goto au
	}
	C = W
	goto am
as:
	ax = 0
	m.StepsLeft = b - 1
	b9 = Fn4593(m, t, ax)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aA = t
		aB = u
		aC = ax
		goto f
	}
	W = b9
	goto at
au:
	Y = W
	goto c
an:
	cd = *(*int32)(unsafe.Add(a, uint32(u+68)))
	X = cd & 16777215
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn4593(m, C, X)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cg = m.G1
	if cg == ay {
		aA = C
		aB = X
		aC = ay
		goto f
	}
	az = cf
	goto aq
ar:
	Y = az
	goto c
v:
	aH = d + 16
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ct&32 != 0 {
		goto av
	}
	aI = aH
aw:
	D = aI
	goto w
av:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cu
	goto aw
x:
	m.StepsLeft = b - 1
	Fn9362(m, d, D, J, K)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		F = D
		G = d
		H = s
		I = 2
		goto a
	}
	goto y
z:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
A:
	cz = *(*int32)(unsafe.Add(a, uint32(E+4)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	cA = *(*int32)(unsafe.Add(a, _consts[52]))
	Z = cA
	goto B
C:
	m.StepsLeft = b - 1
	Fn5036(m, Z, 25205852, j)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		F = Z
		G = d
		H = s
		I = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9424(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, I, J, K, L, N, i, O, P, Q, b, d, q, R, S, T int32
	var U, V, W, X, j, Y, e, Z, r, s, f, t, aa, u, ab, ac int32
	var v, w, x, k, g, ad, y, ae, af, h, ag, l, z, ah, A, ai int32
	var B, C, aj, ak, n, al, D, am, an, E, F, G, H, ao, ap, aq int32
	var ar, as, at, o, au, av, aw int32
	p = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	b = l0
	d = l1
	q = p
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	j = p
f:
	Y = m.G1
	if Y != 0 {
		goto g
	}
	e = base.B2i32(134217728 <= uint32(d))
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	k = d
	g = e
j:
	ad = m.G1
	y = 0
	if base.B2i32(ad == y)|base.B2i32(j == y) != 0 {
		goto k
	}
	h = k
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	B = h
	C = g
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	n = b
p:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	an = m.G1
	if an == 0 {
		goto s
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
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = O
	d = Q
	q = P
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = H
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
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
	j = X
	goto f
g:
	e = q
	goto h
i:
	if e != 0 {
		B = d
		C = e
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 27863776
	r = 32 - base.I32_clz(d)
	s = 2
	if uint32(s) < uint32(r) {
		goto t
	}
	f = s
u:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	t = f << 3
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(aa)
	u = int32(8) << (uint(f) % 32)
	ab = base.B2i32(uint32(d) < 16)
	if uint32(d) < 16 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	v = ac << 2
	w = v
	x = int32(int64(u) + int64(v))
w:
	k = w
	g = x
	goto j
t:
	f = r
	goto u
v:
	w = ab
	x = u
	goto w
k:
	m.StepsLeft = c - 1
	ae = Fn5775(m, g)
	a = m.M
	c = m.StepsLeft
	af = m.G1
	if af == 1 {
		E = b
		F = k
		G = g
		H = 0
		goto b
	}
	h = ae
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(l) < 5 {
		goto a
	}
	z = int32(int64(int32(8)<<(uint(l)%32)) + int64(h))
	if z == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[54])))
	A = ah << 2
	if A == 0 {
		goto a
	}
	base.MemoryFill(m, z, int32(0), A)
a:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ai)
	m.StepsLeft = c
	return b
o:
	ak = *(*int32)(unsafe.Add(a, _consts[35]))
	n = ak
	goto p
q:
	m.StepsLeft = c - 1
	Fn5036(m, n, 25252436, 0)
	a = m.M
	c = m.StepsLeft
	D = 1
	am = m.G1
	if am == D {
		E = n
		F = B
		G = C
		H = D
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9517(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, af, ag, ah, ai, h, aj, ak, al, am, an, c, I, J, u int32
	var v, ao, ap, aq, ar, as, at, au, j, av, K, k, l, aw, L, ax int32
	var N, w, ay, az, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK int32
	var aL, n, aM, O, x, P, aN, aO, Q, aP, aQ, R, aR, aS, aT, y int32
	var aU, aV, aW, aX, aY, S, aZ, a0, a1, a2, a3, a4, a5, e, a6, o int32
	var z, p, q, a7, T, U, r, s, a8, V, a9, ba, W, bb, X, t int32
	var bc, Y, Z, bd, be, A, aa, bf, ab, ac, B, C, bg, bh, bi, bj int32
	var ad, f, bk, D, E, F, G, H, bl, bm, bn, bo, bp, bq, i, br int32
	var bs, bt int32
	g = 0
	ae = m.G1
	if ae == 2 {
		goto g
	}
	c = l0
	I = g
	J = g
	u = g
	v = g
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	j = g
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	k = I
	l = J
l:
	aw = m.G1
	if l != 0 {
		goto m
	}
	L = 1
n:
	if L == 0 {
		f = k
		goto a
	}
	ax = m.G1
	N = 0
	if base.B2i32(ax == N)|base.B2i32(j == N) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	o = k
	z = l
	p = u
	q = v
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	r = o
	s = z
t:
	a8 = m.G1
	if s != 0 {
		goto u
	}
	V = 1
v:
	if V != 0 {
		goto w
	}
	t = r
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	ab = t
	ac = s
z:
	B = ab
	C = ac
A:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	bi = m.G1
	if bi == 0 {
		goto D
	}
	ad = B
E:
	f = ad
a:
	bk = m.G1
	if bk == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aj
	I = an
	J = ak
	u = al
	v = am
	goto h
c:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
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
	j = au
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	k = K
	l = base.B2i32(K&1074288640 == 0)
	goto l
m:
	L = aw
	goto n
o:
	w = 0
	ay = m.G1
	if ay == 2 {
		goto H
	}
	d = c
I:
	aF = m.G1
	if aF == 2 {
		goto J
	}
	n = w
K:
	aM = m.G1
	if aM == 0 {
		goto L
	}
	x = w
	P = w
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
O:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(n == Q) != 0 {
		goto P
	}
b:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(n == 1) != 0 {
		goto Q
	}
R:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
d:
	a4 = m.G1
	if a4 == 1 {
		D = k
		E = l
		F = u
		G = v
		H = 0
		goto c
	}
	goto p
H:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	d = aE
	goto I
e:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + S
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = d
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + S
	goto d
J:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	n = aL
	goto K
L:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O&542720 == 0 {
		goto d
	}
	x = O
	P = base.B2i32(d == 0)
	goto M
N:
	if P != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	if x&16415 != 16389 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x & -16411
	goto O
P:
	m.StepsLeft = b - 1
	Fn5182(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		y = 0
		goto e
	}
	goto b
Q:
	m.StepsLeft = b - 1
	Fn9557(m, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	aR = m.G1
	if aR == R {
		y = R
		goto e
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn9558(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		y = 2
		goto e
	}
	goto d
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&8192 == 0 {
		f = e
		goto a
	}
	if c == 0 {
		f = e
		goto a
	}
	if c&3 != 0 {
		f = e
		goto a
	}
	if e&1073745920 == 0 {
		f = e
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = e
	z = 1
	p = a6
	q = base.B2i32(uint32(e&532676608) < 12582912)
	goto r
s:
	if q != 0 {
		B = o
		C = z
		goto A
	}
	T = 127
	U = int32(uint32(o)>>22) & T
	r = U
	s = base.B2i32(U != T)
	goto t
u:
	V = a8
	goto v
w:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 1) != 0 {
		goto T
	}
	X = r
U:
	t = X
	goto x
T:
	m.StepsLeft = b - 1
	ba = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	bb = m.G1
	if bb == W {
		D = r
		E = s
		F = p
		G = q
		H = W
		goto c
	}
	X = ba
	goto U
y:
	Y = 0
	if t < Y {
		A = Y
		goto f
	}
	Z = t & 16777215
	bd = *(*int32)(unsafe.Add(a, _consts[38]))
	if bd <= Z {
		A = 0
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(Z<<4)+uint32(_consts[39])))
	A = be
f:
	aa = A + 12
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aa
	ac = bf
	goto z
B:
	m.StepsLeft = b - 1
	Fn9463(m, c, p, 0, C)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		D = B
		E = C
		F = p
		G = q
		H = 2
		goto c
	}
	goto C
D:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = bj
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -3145729
	goto G
}
func Fn9584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, E, F, G, H, I, k, J, K, L, N, c, e, s, t, O int32
	var P, Q, R, S, T, U, u, V, v, p, f, q, W, X, l, n int32
	var w, x, h, Y, r, y, Z, z, A, aa, B, C, ab, ac, ad, ae int32
	var af, d, i, ag, D, ah, j, ai, aj, ak, al, am, an, ao, o, ap int32
	var aq, ar int32
	g = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	c = l0
	e = l1
	s = g
	t = g
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	u = g
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	p = g
	f = s
	q = g
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	w = p
	x = q
	h = t
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
m:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(u == B) != 0 {
		goto n
	}
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
c:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	d = f
	i = h
a:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	j = d
b:
	ai = m.G1
	if ai == 0 {
		goto s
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
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = J
	e = N
	s = K
	t = L
	goto e
t:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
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
	u = U
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	p = v & 8192
	f = c + 16
	q = v
	goto i
j:
	if p == 0 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if c == 0 {
		goto v
	}
	if c&3 != 0 {
		goto w
	}
	if q&1073745920 == 0 {
		goto x
	}
	w = n
	x = base.B2i32(e <= 0)
	h = l
	goto k
u:
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = f
	i = X
	goto a
v:
	d = n
	i = l
	goto a
w:
	d = n
	i = l
	goto a
x:
	d = n
	i = l
	goto a
l:
	if x != 0 {
		goto c
	}
	r = w + h
	y = e + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Z != 0 {
		goto m
	}
	z = 1
	A = y - z
	if 2 <= A {
		r = r + z
		y = A
		goto y
	}
	goto c
n:
	C = 0
	m.StepsLeft = b - 1
	Fn9463(m, c, h, C, e)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto t
	}
	goto o
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ad&32 == 0 {
		j = f
		goto b
	}
	goto c
q:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	j = af
	goto b
r:
	D = d + i
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ah)
	if e < 2 {
		j = d
		goto b
	}
	if e == 0 {
		j = d
		goto b
	}
	base.MemoryFill(m, D, int32(0), e)
	m.StepsLeft = b
	return d
s:
	m.StepsLeft = b
	return j
}
func Fn9682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, az, aA, aB, aC, aD, j, aE, aF, aG, aH, aI, f, d, t, ab int32
	var L, aJ, aK, aL, aM, aN, aO, aP, g, aQ, u, aR, aS, h, v, aT int32
	var ac, ad, aU, aV, aW, aX, aY, ae, aZ, a0, c, af, a1, a2, a3, a4 int32
	var a5, a6, a7, k, a8, w, a9, ag, ba, N, bb, ah, bc, bd, x, be int32
	var ai, bf, y, bg, bh, aj, bi, z, bj, i, bk, bl, bm, ak, O, al int32
	var bn, A, P, bo, bp, bq, B, C, D, br, bs, bt, bu, bv, bw, am int32
	var bx, by, bz, an, bA, e, bB, E, bC, ao, F, l, bD, G, bE, bF int32
	var ap, bG, Q, bH, H, bI, bJ, bK, aq, R, S, I, bL, bM, bN, T int32
	var bO, U, ar, as, at, bP, au, bQ, bR, bS, bT, bU, V, bV, bW, bX int32
	var J, W, X, bY, bZ, b0, b1, b2, b3, b4, Y, b5, av, b6, b7, Z int32
	var b8, aw, b9, ca, ax, ay, cb, cc, cd, ce, cf, cg, aa, ch, ci, cj int32
	var ck, cl, n, o, p, q, r, cm, cn, co, cp, cq, cr, s, cs, ct int32
	var cu int32
	K = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	f = l0
	d = l1
	t = l2
	ab = K
	L = K
i:
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	g = K
k:
	aQ = m.G1
	if aQ != 0 {
		goto l
	}
	u = base.B2i32(uint32(f-3) <= 4294967293)
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	h = u
	v = L
o:
	aT = m.G1
	ac = 0
	if base.B2i32(aT == ac)|base.B2i32(g == ac) != 0 {
		goto p
	}
	e = v
q:
	bB = m.G1
	if bB != 0 {
		goto r
	}
	E = base.B2i32(uint32(f) < 2)
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	F = E
	l = d
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	G = F
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	Q = G
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	H = Q
A:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aq = h
C:
	R = H
	S = l
	I = aq
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	T = R
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	U = T
	ar = S
	as = I
	at = e
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	cl = m.G1
	if cl == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = aE
	d = aI
	t = aF
	ab = aG
	L = aH
	goto i
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = r
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	m.StepsLeft = b
	return 0
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto k
l:
	u = ab
	goto m
n:
	if u != 0 {
		U = f
		ar = d
		as = u
		at = L
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	v = aS
	goto o
p:
	ad = 0
	aU = m.G1
	if aU == 2 {
		goto L
	}
	c = v
	af = ad
M:
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	k = ad
O:
	a8 = m.G1
	if a8 != 0 {
		goto P
	}
	w = base.B2i32(c == 0)
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	N = w
S:
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(k == ah) != 0 {
		goto T
	}
	x = N
U:
	be = m.G1
	if be == 0 {
		goto V
	}
	y = x
d:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto W
	}
	z = y
X:
	bj = m.G1
	if base.B2i32(bj == 0)&base.B2i32(z == 2) != 0 {
		A = c
		P = z
		goto e
	}
	i = z
c:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 2) != 0 {
		goto Y
	}
	ak = c
Z:
	O = ak
	al = i
aa:
	bn = m.G1
	if bn == 0 {
		goto ab
	}
	A = O
	P = al
e:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 3) != 0 {
		goto ac
	}
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bA = m.G1
	if bA == 1 {
		n = f
		o = d
		p = h
		q = v
		r = 0
		goto a
	}
	e = an
	goto q
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c = aZ
	af = a0
	goto M
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = D
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	an = 0
	goto f
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	k = a7
	goto O
P:
	w = af
	goto Q
R:
	if w != 0 {
		y = w
		goto d
	}
	ag = c & 3
	if ag != 0 {
		y = ag
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ba&31 - 5 {
	case 0:
		i = c
		goto c
	case 1:
		O = c
		al = c
		goto aa
	default:
	}
	N = c
	goto S
T:
	m.StepsLeft = b - 1
	bc = Fn7625(m, c, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		B = c
		C = N
		D = 0
		goto b
	}
	x = bc
	goto U
V:
	if x != 2 {
		i = x
		goto c
	}
	ai = 2
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 == 6 {
		i = ai
		goto c
	}
	A = c
	P = ai
	goto e
W:
	m.StepsLeft = b - 1
	bh = Fn7625(m, c, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bi = m.G1
	if bi == aj {
		B = c
		C = y
		D = aj
		goto b
	}
	z = bh
	goto X
Y:
	m.StepsLeft = b - 1
	bl = Fn8767(m, i)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		B = c
		C = i
		D = 2
		goto b
	}
	ak = bl
	goto Z
ab:
	an = O
	goto f
ac:
	m.StepsLeft = b - 1
	Fn5039(m, A, 6)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		B = A
		C = P
		D = 3
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	E = f
	goto s
t:
	if E != 0 {
		R = E
		S = d
		I = h
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	F = ao
	l = base.B2i32(ao&1 == 0)
	goto u
v:
	if l != 0 {
		H = F
		goto A
	}
	G = F >> 1
	goto w
x:
	m.StepsLeft = b - 1
	bF = Fn8773(m, e, t, G)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bG = m.G1
	if bG == ap {
		n = G
		o = l
		p = h
		q = e
		r = ap
		goto a
	}
	Q = bF
	goto y
z:
	m.StepsLeft = b
	return Q
B:
	m.StepsLeft = b - 1
	bJ = Fn7407(m, H)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		n = H
		o = l
		p = h
		q = e
		r = 2
		goto a
	}
	aq = bJ
	goto C
E:
	m.StepsLeft = b - 1
	bM = Fn8773(m, e, t, I)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		n = R
		o = S
		p = I
		q = e
		r = 3
		goto a
	}
	T = bM
	goto F
G:
	m.StepsLeft = b
	return T
I:
	au = 2
	bQ = m.G1
	if bQ == au {
		goto af
	}
	J = U
	W = 1
	X = au
ag:
	bY = m.G1
	if bY == 2 {
		goto ah
	}
	Y = 0
ai:
	b5 = m.G1
	av = 0
	if base.B2i32(b5 == av)|base.B2i32(Y == av) != 0 {
		goto aj
	}
	Z = J
ak:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(Y == 1) != 0 {
		goto al
	}
am:
	ca = m.G1
	if ca == 0 {
		goto an
	}
ao:
	ck = m.G1
	if ck == 1 {
		n = U
		o = ar
		p = as
		q = at
		r = 4
		goto a
	}
	goto J
af:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	bW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	J = bV
	W = bW
	X = bX
	goto ag
g:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ay
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	goto ao
ah:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	Y = b4
	goto ai
aj:
	m.StepsLeft = b - 1
	b6 = Fn10800(m, J, W, X)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ax = J
		ay = 0
		goto g
	}
	Z = b6
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5210(m, Z)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b9 = m.G1
	if b9 == aw {
		ax = Z
		ay = aw
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, az, aA, aB, aC, aD, j, aE, aF, aG, aH, aI, f, d, t, ab int32
	var L, aJ, aK, aL, aM, aN, aO, aP, g, aQ, u, aR, aS, h, v, aT int32
	var ac, ad, aU, aV, aW, aX, aY, ae, aZ, a0, c, af, a1, a2, a3, a4 int32
	var a5, a6, a7, k, a8, w, a9, ag, ba, N, bb, ah, bc, bd, x, be int32
	var ai, bf, y, bg, bh, aj, bi, z, bj, i, bk, bl, bm, ak, O, al int32
	var bn, A, P, bo, bp, bq, B, C, D, br, bs, bt, bu, bv, bw, am int32
	var bx, by, bz, an, bA, e, bB, E, bC, ao, F, l, bD, G, bE, bF int32
	var ap, bG, Q, bH, H, bI, bJ, bK, aq, R, S, I, bL, bM, bN, T int32
	var bO, U, ar, as, at, bP, au, bQ, bR, bS, bT, bU, V, bV, bW, bX int32
	var J, W, X, bY, bZ, b0, b1, b2, b3, b4, Y, b5, av, b6, b7, Z int32
	var b8, aw, b9, ca, ax, ay, cb, cc, cd, ce, cf, cg, aa, ch, ci, cj int32
	var ck, cl, n, o, p, q, r, cm, cn, co, cp, cq, cr, s, cs, ct int32
	var cu int32
	K = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	f = l0
	d = l1
	t = l2
	ab = K
	L = K
i:
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	g = K
k:
	aQ = m.G1
	if aQ != 0 {
		goto l
	}
	u = base.B2i32(uint32(f-3) <= 4294967293)
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	h = u
	v = L
o:
	aT = m.G1
	ac = 0
	if base.B2i32(aT == ac)|base.B2i32(g == ac) != 0 {
		goto p
	}
	e = v
q:
	bB = m.G1
	if bB != 0 {
		goto r
	}
	E = base.B2i32(uint32(f) < 2)
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	F = E
	l = d
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	G = F
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	Q = G
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	H = Q
A:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aq = h
C:
	R = H
	S = l
	I = aq
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	T = R
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	U = T
	ar = S
	as = I
	at = e
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	cl = m.G1
	if cl == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = aE
	d = aI
	t = aF
	ab = aG
	L = aH
	goto i
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = r
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	m.StepsLeft = b
	return 0
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto k
l:
	u = ab
	goto m
n:
	if u != 0 {
		U = f
		ar = d
		as = u
		at = L
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	v = aS
	goto o
p:
	ad = 0
	aU = m.G1
	if aU == 2 {
		goto L
	}
	c = v
	af = ad
M:
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	k = ad
O:
	a8 = m.G1
	if a8 != 0 {
		goto P
	}
	w = base.B2i32(c == 0)
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	N = w
S:
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(k == ah) != 0 {
		goto T
	}
	x = N
U:
	be = m.G1
	if be == 0 {
		goto V
	}
	y = x
d:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto W
	}
	z = y
X:
	bj = m.G1
	if base.B2i32(bj == 0)&base.B2i32(z == 2) != 0 {
		A = c
		P = z
		goto e
	}
	i = z
c:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 2) != 0 {
		goto Y
	}
	ak = c
Z:
	O = ak
	al = i
aa:
	bn = m.G1
	if bn == 0 {
		goto ab
	}
	A = O
	P = al
e:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 3) != 0 {
		goto ac
	}
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bA = m.G1
	if bA == 1 {
		n = f
		o = d
		p = h
		q = v
		r = 0
		goto a
	}
	e = an
	goto q
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c = aZ
	af = a0
	goto M
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = D
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	an = 0
	goto f
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	k = a7
	goto O
P:
	w = af
	goto Q
R:
	if w != 0 {
		y = w
		goto d
	}
	ag = c & 3
	if ag != 0 {
		y = ag
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ba&31 - 5 {
	case 0:
		i = c
		goto c
	case 1:
		O = c
		al = c
		goto aa
	default:
	}
	N = c
	goto S
T:
	m.StepsLeft = b - 1
	bc = Fn7625(m, c, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		B = c
		C = N
		D = 0
		goto b
	}
	x = bc
	goto U
V:
	if x != 2 {
		i = x
		goto c
	}
	ai = 2
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 == 6 {
		i = ai
		goto c
	}
	A = c
	P = ai
	goto e
W:
	m.StepsLeft = b - 1
	bh = Fn7625(m, c, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bi = m.G1
	if bi == aj {
		B = c
		C = y
		D = aj
		goto b
	}
	z = bh
	goto X
Y:
	m.StepsLeft = b - 1
	bl = Fn8767(m, i)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		B = c
		C = i
		D = 2
		goto b
	}
	ak = bl
	goto Z
ab:
	an = O
	goto f
ac:
	m.StepsLeft = b - 1
	Fn5039(m, A, 6)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		B = A
		C = P
		D = 3
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	E = f
	goto s
t:
	if E != 0 {
		R = E
		S = d
		I = h
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	F = ao
	l = base.B2i32(ao&1 == 0)
	goto u
v:
	if l != 0 {
		H = F
		goto A
	}
	G = F >> 1
	goto w
x:
	m.StepsLeft = b - 1
	bF = Fn8773(m, e, t, G)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bG = m.G1
	if bG == ap {
		n = G
		o = l
		p = h
		q = e
		r = ap
		goto a
	}
	Q = bF
	goto y
z:
	m.StepsLeft = b
	return Q
B:
	m.StepsLeft = b - 1
	bJ = Fn7407(m, H)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		n = H
		o = l
		p = h
		q = e
		r = 2
		goto a
	}
	aq = bJ
	goto C
E:
	m.StepsLeft = b - 1
	bM = Fn8773(m, e, t, I)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		n = R
		o = S
		p = I
		q = e
		r = 3
		goto a
	}
	T = bM
	goto F
G:
	m.StepsLeft = b
	return T
I:
	au = 2
	bQ = m.G1
	if bQ == au {
		goto af
	}
	J = U
	W = 1
	X = au
ag:
	bY = m.G1
	if bY == 2 {
		goto ah
	}
	Y = 0
ai:
	b5 = m.G1
	av = 0
	if base.B2i32(b5 == av)|base.B2i32(Y == av) != 0 {
		goto aj
	}
	Z = J
ak:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(Y == 1) != 0 {
		goto al
	}
am:
	ca = m.G1
	if ca == 0 {
		goto an
	}
ao:
	ck = m.G1
	if ck == 1 {
		n = U
		o = ar
		p = as
		q = at
		r = 4
		goto a
	}
	goto J
af:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	bW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	J = bV
	W = bW
	X = bX
	goto ag
g:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ay
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	goto ao
ah:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	Y = b4
	goto ai
aj:
	m.StepsLeft = b - 1
	b6 = Fn10800(m, J, W, X)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ax = J
		ay = 0
		goto g
	}
	Z = b6
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5210(m, Z)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b9 = m.G1
	if b9 == aw {
		ax = Z
		ay = aw
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, O, P, Q, R, S, e, T, U, V, W, X, Y, l, d, c int32
	var r, w, x, Z, aa, ab, ac, ad, ae, af, s, ag, ah, y, z, f int32
	var A, i, ai, aj, B, ak, al, t, am, C, D, g, an, n, ao, ap int32
	var E, aq, o, ar, as, p, at, u, au, F, av, q, G, aw, H, I int32
	var j, ax, J, v, ay, K, L, N, az, aA, aB, aC, aD, aE, h, aF int32
	var aG, aH int32
	k = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	l = l0
	d = l1
	c = l2
	r = l3
	w = k
	x = k
f:
	Z = m.G1
	if Z == 2 {
		goto g
	}
	s = k
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	f = w
	A = k
	i = x
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	B = 0
	if base.B2i32(aj == B)|base.B2i32(s == B) != 0 {
		goto m
	}
	t = l
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	C = f
p:
	D = t
	g = C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = m.G1
	if an != 0 {
		goto r
	}
	n = i + 12
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
	o = n
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	u = g
w:
	au = m.G1
	if au == 0 {
		j = u
		goto a
	}
	F = u
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	I = F
z:
	j = I
a:
	ax = m.G1
	if ax != 0 {
		goto A
	}
	J = j - d
B:
	v = J
b:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = T
	d = U
	c = V
	r = W
	w = X
	x = Y
	goto f
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = N
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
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
	s = af
	goto h
i:
	ah = m.G0
	y = ah - 16
	m.G0 = y
	z = 0
	f = z
	A = base.B2i32(d == z)
	i = y
	goto j
k:
	if A != 0 {
		v = f
		goto b
	}
	if uint32(c) <= uint32(d) {
		v = f
		goto b
	}
	goto l
m:
	m.StepsLeft = b - 1
	ak = Fn9564(m, l)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		K = l
		L = f
		N = 0
		goto c
	}
	t = ak
	goto n
o:
	if t != 0 {
		F = f
		goto x
	}
	C = d
	goto p
r:
	n = D
	goto s
t:
	m.StepsLeft = b - 1
	ap = Fn4607(m, g, c, n, r)
	a = m.M
	b = m.StepsLeft
	E = 1
	aq = m.G1
	if aq == E {
		K = n
		L = g
		N = E
		goto c
	}
	o = ap
	goto u
v:
	if uint32(o-9) < 5 {
		goto d
	}
	if o == 0 {
		goto d
	}
	if o != 32 {
		j = g
		goto a
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = g + as
	at = base.B2i32(uint32(p) < uint32(c))
	if uint32(p) < uint32(c) {
		D = at
		g = p
		goto q
	}
	u = p
	goto w
y:
	q = d
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G != 0 {
		goto E
	}
F:
	H = q + 1
	if H != c {
		q = H
		goto D
	}
	I = c
	goto z
E:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[55]))))
	if aw == 0 {
		j = q
		goto a
	}
	goto F
A:
	J = j
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return v
}
func Fn9974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, af, ag, ah, ai, aj, k, ak, al, am, an, l, y, f, N, ao int32
	var ap, aq, ar, as, at, au, g, av, aw, h, d, ax, O, ay, az, aA int32
	var aB, aC, n, aD, aE, aF, aG, c, o, i, z, aH, aI, aJ, aK, aL int32
	var aM, aN, P, aO, aP, A, aQ, Q, B, aR, R, aS, aT, C, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, p, a2, a3, a4, S, a5, D, a6, q, a7 int32
	var E, a8, a9, j, ba, r, bb, F, G, bc, T, bd, be, bf, bg, bh int32
	var U, bi, bj, H, s, bk, bl, bm, bn, bo, bp, bq, V, br, bs, W int32
	var bt, X, bu, bv, bw, bx, by, bz, bA, bB, Y, bC, bD, bE, bF, bG int32
	var e, bH, bI, bJ, Z, bK, bL, bM, bN, bO, aa, bP, bQ, I, t, bR int32
	var bS, bT, bU, bV, bW, bX, ab, bY, bZ, ac, b0, ad, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, ae, b9, ca, cb, cc, cd, J, ce, u, v, w, cf int32
	var cg, ch, ci, cj, ck, x, cl, cm, cn int32
	var K int64
	L = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	l = l0
	y = l1
	f = l2
	N = L
g:
	ao = m.G1
	if ao == 2 {
		goto h
	}
	g = L
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	d = N
k:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(g == O) != 0 {
		goto l
	}
	D = l
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	q = D
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	j = f
q:
	ba = m.G1
	if ba != 0 {
		goto r
	}
	r = base.B2i32(j&1 == 0)
s:
	bb = m.G1
	if bb == 0 {
		goto t
	}
	G = j
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	e = G
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
A:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	cd = m.G1
	if cd == 0 {
		goto D
	}
	J = e
b:
	ce = m.G1
	if ce == 0 {
		goto E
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
	k = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = ak
	y = an
	f = al
	N = am
	goto g
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = w
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(x))) = u
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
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
	g = au
	goto i
j:
	aw = m.G0
	h = aw - 32
	m.G0 = h
	K = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(h))) = K
	d = h
	goto k
l:
	ay = m.G1
	if ay == 2 {
		goto F
	}
	c = d
	o = l
	i = y
	z = f
G:
	aH = m.G1
	if aH == 2 {
		goto H
	}
	P = 0
I:
	aO = m.G1
	if aO == 0 {
		goto J
	}
	A = z
K:
	aQ = m.G1
	if aQ == 0 {
		goto L
	}
	B = o
M:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(P == R) != 0 {
		goto N
	}
O:
	aT = m.G1
	if aT == 0 {
		goto P
	}
	C = B
c:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a5 = m.G1
	if a5 == 1 {
		u = l
		v = f
		w = 0
		goto a
	}
	D = S
	goto m
F:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = aD
	o = aE
	i = aF
	z = aG
	goto G
R:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	S = 0
	goto d
H:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = aN
	goto I
J:
	m.StepsLeft = b - 1
	aP = Fn4557(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c))) = -1073733627
	A = aP
	goto K
L:
	if o != 0 {
		C = o
		goto c
	}
	Q = 25404065
	if i == 0 {
		C = Q
		goto c
	}
	B = Q
	goto M
N:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto R
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = A<<22 | -1073733627
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	*(*int32)(unsafe.Add(a, uint32(c+16))) = C
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aV
	S = c
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	q = d + 24 | 1
	goto o
p:
	E = 1
	m.StepsLeft = b - 1
	a8 = Fn9451(m, 28472744, q, E)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == E {
		u = q
		v = f
		w = E
		goto a
	}
	j = a8
	goto q
r:
	r = q
	goto s
t:
	if r != 0 {
		e = j
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(j&-2)))
	if F&255 == 14 {
		J = F
		goto b
	}
	G = F
	goto u
v:
	T = 0
	bd = m.G1
	if bd == 2 {
		goto S
	}
	H = 25236760
	s = T
T:
	bk = m.G1
	if bk == 2 {
		goto U
	}
	V = T
V:
	br = m.G1
	if br == 0 {
		goto W
	}
X:
	bt = m.G1
	X = 0
	if base.B2i32(bt == X)|base.B2i32(V == X) != 0 {
		goto Y
	}
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
ab:
	bF = m.G1
	if bF == 1 {
		u = r
		v = G
		w = 2
		goto a
	}
	goto w
S:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(U)))
	bj = *(*int32)(unsafe.Add(a, uint32(U)+4))
	H = bi
	s = bj
	goto T
ac:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = H
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = s
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	goto ab
U:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	V = bq
	goto V
W:
	bs = m.G0
	W = bs - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = s
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5064(m, H, s)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto ac
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if e == 0 {
		goto e
	}
	if e&2 != 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if bI&31 == 20 {
		J = e
		goto b
	}
e:
	goto A
B:
	Z = 0
	bK = m.G1
	if bK == 2 {
		goto ad
	}
	I = 25236760
	t = Z
ae:
	bR = m.G1
	if bR == 2 {
		goto af
	}
	ab = Z
ag:
	bY = m.G1
	if bY == 0 {
		goto ah
	}
ai:
	b0 = m.G1
	ad = 0
	if base.B2i32(b0 == ad)|base.B2i32(ab == ad) != 0 {
		goto aj
	}
ak:
	b2 = m.G1
	if b2 == 0 {
		goto al
	}
am:
	cc = m.G1
	if cc == 1 {
		u = r
		v = e
		w = 3
		goto a
	}
	goto C
ad:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	I = bP
	t = bQ
	goto ae
an:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = I
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = t
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	goto am
af:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ab = bX
	goto ag
ah:
	bZ = m.G0
	ac = bZ - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = t
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5064(m, I, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto an
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = d + 32
	m.StepsLeft = b
	return J
}
func Fn10111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, Q, R, S, g, T, U, V, W, H, c, h, i, X int32
	var Y, Z, aa, ab, ac, ad, n, ae, e, af, ag, ah, I, J, w, j int32
	var o, ai, p, x, y, aj, K, ak, al, L, am, N, an, d, z, q int32
	var A, ao, B, ap, aq, r, s, t, ar, as, at, C, D, E, F, au int32
	var av, aw, ax, ay, az, k, aA, aB, aC int32
	var aD, l, aE, f, aF, u, G int64
	v = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	H = l0
	c = l1
	h = v
	i = v
	l = 0
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	n = v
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
	w = e
	j = h
	o = i
	f = l
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	y = w
l:
	aj = m.G1
	K = 0
	if base.B2i32(aj == K)|base.B2i32(n == K) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	L = y
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	q = L
	A = o
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	r = q
	s = j
	t = A
	u = f
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = T
	c = U
	h = W
	i = V
	l = aD
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 24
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
	e = H
	goto h
i:
	if e != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	if c&3 != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[31]))
	aE = *(*int64)(unsafe.Add(a, uint32(ah+192)))
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = I & -2
	w = J
	j = J
	o = I
	f = aE
	goto j
k:
	p = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 27866384 {
		L = p
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if x != 0 {
		p = x
		goto y
	}
	y = x
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, j, 27866384)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		C = y
		D = j
		E = o
		G = f
		F = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = c + 20
	if o&1 == 0 {
		goto z
	}
	d = N
A:
	z = d + 8
	aF = *(*int64)(unsafe.Add(a, uint32(z)))
	if f != aF {
		goto B
	}
C:
	q = d
	A = z
	goto r
z:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	d = an
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto C
s:
	B = 1
	m.StepsLeft = b - 1
	Fn10091(m, q, B)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == B {
		C = q
		D = j
		E = A
		G = f
		F = B
		goto b
	}
	goto t
u:
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25220246)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		C = r
		D = s
		E = t
		G = u
		F = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, Q, R, S, g, T, U, V, W, G, c, h, i, X int32
	var Y, Z, aa, ab, ac, ad, n, ae, e, af, ag, ah, H, I, w, j int32
	var o, ai, p, x, y, aj, J, ak, al, K, am, L, an, d, z, q int32
	var A, ao, N, ap, aq, r, s, t, ar, as, at, B, C, D, E, au int32
	var av, aw, ax, ay, az, k, aA, aB, aC int32
	var aD, l, aE, f, aF, u, F int64
	v = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	G = l0
	c = l1
	h = v
	i = v
	l = 0
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	n = v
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
	w = e
	j = h
	o = i
	f = l
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	y = w
l:
	aj = m.G1
	J = 0
	if base.B2i32(aj == J)|base.B2i32(n == J) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	K = y
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	q = K
	A = o
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	r = q
	s = j
	t = A
	u = f
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = T
	c = U
	h = W
	i = V
	l = aD
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = E
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 24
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
	e = G
	goto h
i:
	if e != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	if c&3 != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[31]))
	aE = *(*int64)(unsafe.Add(a, uint32(ah+192)))
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	w = I
	j = I
	o = H
	f = aE
	goto j
k:
	p = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 27866384 {
		K = p
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if x != 0 {
		p = x
		goto y
	}
	y = x
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, j, 27866384)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		B = y
		C = j
		D = o
		F = f
		E = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if o&1 == 0 {
		goto z
	}
	d = L
A:
	z = d + 8
	aF = *(*int64)(unsafe.Add(a, uint32(z)))
	if f != aF {
		goto B
	}
C:
	q = d
	A = z
	goto r
z:
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	d = an
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto C
s:
	m.StepsLeft = b - 1
	Fn10091(m, q, 2147483647)
	a = m.M
	b = m.StepsLeft
	N = 1
	ap = m.G1
	if ap == N {
		B = q
		C = j
		D = A
		F = f
		E = N
		goto b
	}
	goto t
u:
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25220246)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		B = r
		C = s
		D = t
		F = u
		E = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10120(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, g, R, S, T, U, V, d, c, h, D int32
	var i, W, X, Y, Z, aa, ab, ac, o, ad, ae, t, u, e, af, ag int32
	var E, F, G, j, k, ah, v, H, ai, I, aj, ak, al, J, am, w int32
	var p, x, an, K, ao, ap, q, l, r, s, aq, ar, as, y, z, A int32
	var B, C, at, au, av, aw, ax, ay, n, az, aA, aB int32
	var aC int64
	f = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	c = l1
	h = f
	D = f
	i = f
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	o = f
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	u = f
	e = D
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	G = u
	j = h
	k = i
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	I = 0
	if base.B2i32(ai == I)|base.B2i32(o == I) != 0 {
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
	p = d
	x = c
r:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	q = p
	l = x
	r = j
	s = k
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	as = m.G1
	if as == 0 {
		goto x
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
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = R
	c = S
	h = V
	D = T
	i = U
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = C
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = A
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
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
	t = ae - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	u = base.B2i32(c == 0)
	e = t
	goto h
i:
	if u != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	if c&3 != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	j = F
	k = E
	goto j
k:
	v = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27866448 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if H != 0 {
		v = H
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, j, 27866448)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		y = d
		z = c
		A = j
		B = k
		C = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = c + 20
	if k&1 == 0 {
		goto z
	}
	w = J
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(d+32)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	p = e + 8
	x = w
	goto r
z:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	w = am
	goto A
s:
	m.StepsLeft = b - 1
	Fn10117(m, p)
	a = m.M
	b = m.StepsLeft
	K = 1
	ao = m.G1
	if ao == K {
		y = p
		z = x
		A = j
		B = k
		C = K
		goto b
	}
	goto t
u:
	m.G0 = e + 32
	m.StepsLeft = b
	return 2
v:
	m.StepsLeft = b - 1
	Fn5077(m, l, 25209562)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		y = q
		z = l
		A = r
		B = s
		C = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, g, R, S, T, U, V, d, c, h, D int32
	var i, W, X, Y, Z, aa, ab, ac, o, ad, ae, t, u, e, af, ag int32
	var E, F, G, j, k, ah, v, H, ai, I, aj, ak, al, J, am, w int32
	var p, x, an, K, ao, ap, q, l, r, s, aq, ar, as, y, z, A int32
	var B, C, at, au, av, aw, ax, ay, n, az, aA, aB int32
	var aC int64
	f = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	c = l1
	h = f
	D = f
	i = f
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	o = f
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	u = f
	e = D
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	G = u
	j = h
	k = i
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	I = 0
	if base.B2i32(ai == I)|base.B2i32(o == I) != 0 {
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
	p = d
	x = c
r:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	q = p
	l = x
	r = j
	s = k
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	as = m.G1
	if as == 0 {
		goto x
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
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = R
	c = S
	h = V
	D = T
	i = U
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = C
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = A
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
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
	t = ae - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	u = base.B2i32(c == 0)
	e = t
	goto h
i:
	if u != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	if c&3 != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	j = F
	k = E
	goto j
k:
	v = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27866448 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if H != 0 {
		v = H
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, j, 27866448)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		y = d
		z = c
		A = j
		B = k
		C = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = c + 20
	if k&1 == 0 {
		goto z
	}
	w = J
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(d+32)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	p = e + 8
	x = w
	goto r
z:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	w = am
	goto A
s:
	m.StepsLeft = b - 1
	Fn10122(m, p)
	a = m.M
	b = m.StepsLeft
	K = 1
	ao = m.G1
	if ao == K {
		y = p
		z = x
		A = j
		B = k
		C = K
		goto b
	}
	goto t
u:
	m.G0 = e + 32
	m.StepsLeft = b
	return 2
v:
	m.StepsLeft = b - 1
	Fn5077(m, l, 25209562)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		y = q
		z = l
		A = r
		B = s
		C = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10376(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, az, aA, aB, aC, aD, B, aE, aF, aG, aH, c, N, O, P, aI int32
	var aJ, aK, aL, aM, aN, aO, f, aP, ad, j, aQ, aR, aS, aT, aU, k int32
	var aV, aW, aX, aY, aZ, d, l, n, ae, af, a0, a1, a2, a3, a4, a5 int32
	var a6, C, a7, a8, ag, g, o, a9, ba, ah, ai, Q, p, q, bb, D int32
	var R, S, bc, aj, bd, be, ak, bf, al, bg, E, bh, r, s, t, bi int32
	var am, bj, bk, an, ao, ap, bl, bm, bn, T, bo, bp, bq, U, V, W int32
	var X, br, bs, bt, bu, bv, bw, u, bx, by, bz, aq, bA, Y, bB, ar int32
	var as, h, F, i, bC, e, bD, bE, bF, at, bG, Z, bH, G, bI, bJ int32
	var bK, aa, bL, H, bM, bN, bO, au, I, J, bP, bQ, av, aw, ab, ac int32
	var bR, bS, K, bT, bU, bV, ax, bW, ay, v, w, x, y, z, bX, bY int32
	var bZ, b0, b1, b2, L, b3, b4, b5 int32
	A = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	c = l0
	N = A
	O = A
	P = A
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	f = A
i:
	aP = m.G1
	ad = 0
	if base.B2i32(aP == ad)|base.B2i32(f == ad) != 0 {
		goto j
	}
	Y = N
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	h = Y
	F = O
	i = P
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	e = F
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	Z = c
s:
	bH = m.G1
	if bH == 0 {
		I = Z
		J = e
		goto b
	}
	G = Z
t:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	aa = G
v:
	bL = m.G1
	if bL == 0 {
		I = aa
		J = e
		goto b
	}
	H = aa
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
	au = H
y:
	I = au
	J = e
b:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	ab = I
	ac = h
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	K = ab
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	bV = m.G1
	if bV == 0 {
		goto F
	}
	ax = K
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	aF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = aE
	N = aH
	O = aF
	P = aG
	goto g
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = z
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = y
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	m.StepsLeft = b
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = aO
	goto i
j:
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto I
	}
	d = c
	l = j
	n = j
	ae = j
	af = j
J:
	a0 = m.G1
	if a0 == 2 {
		goto K
	}
	C = j
L:
	a7 = m.G1
	if a7 == 0 {
		goto M
	}
	g = ae
	o = af
N:
	a9 = m.G1
	if a9 == 0 {
		goto O
	}
	Q = l
	p = n
	q = g
P:
	bb = m.G1
	if bb == 0 {
		goto Q
	}
	S = Q
R:
	bc = m.G1
	aj = 0
	if base.B2i32(bc == aj)|base.B2i32(C == aj) != 0 {
		goto S
	}
T:
	be = m.G1
	if be == 0 {
		goto U
	}
	ak = S
V:
	bf = m.G1
	if bf == 0 {
		goto W
	}
	r = ak
	s = p
	t = q
c:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(C == 1) != 0 {
		goto X
	}
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	an = r
	ao = s
	ap = t
aa:
	bl = m.G1
	if bl == 0 {
		goto ab
	}
	T = an
ac:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(C == 2) != 0 {
		goto ad
	}
ae:
	bq = m.G1
	if bq == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bA = m.G1
	if bA == 1 {
		v = c
		w = N
		x = O
		y = P
		z = 0
		goto a
	}
	Y = aq
	goto k
I:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = aV
	l = aW
	n = aZ
	ae = aX
	af = aY
	goto J
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = X
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = V
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	aq = 0
	goto e
K:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	C = a6
	goto L
M:
	a8 = m.G0
	ag = a8 - 16
	m.G0 = ag
	g = base.B2i32(d == 0)
	o = ag
	goto N
O:
	if g != 0 {
		r = l
		s = n
		t = g
		goto c
	}
	if d&3 != 0 {
		r = l
		s = n
		t = g
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba&31 != 12 {
		r = l
		s = n
		t = g
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ai = ah & -2
	Q = ai
	p = ah
	q = ai
	goto P
Q:
	D = Q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27866816 {
		ak = D
		goto V
	}
	R = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if R != 0 {
		D = R
		goto ag
	}
	S = R
	goto R
S:
	m.StepsLeft = b - 1
	Fn5076(m, q, 27866816)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		U = S
		V = p
		W = q
		X = 0
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	al = d + 20
	if p&1 == 0 {
		goto ah
	}
	E = al
ai:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(E+28))))
	if bh&14336 == 6144 {
		an = E
		ao = p
		ap = q
		goto aa
	}
	m.G0 = o + 16
	aq = E
	goto e
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(al)))
	E = bg
	goto ai
X:
	m.StepsLeft = b - 1
	Fn5077(m, d, 25267078)
	a = m.M
	b = m.StepsLeft
	am = 1
	bj = m.G1
	if bj == am {
		U = r
		V = s
		W = t
		X = am
		goto d
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bm = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	bn = Fn7579(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	T = bm
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25386320, o)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		U = T
		V = ao
		W = ap
		X = 2
		goto d
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ar = Y + 28
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	h = ar
	F = as
	i = as & 16384
	goto m
n:
	if i != 0 {
		I = c
		J = F
		goto b
	}
	e = int32(uint32(F)>>11)&7 - 1
	goto o
p:
	switch e {
	case 0:
	case 1:
		G = c
		goto t
	default:
		H = c
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bF = Fn10322(m, c)
	a = m.M
	b = m.StepsLeft
	at = 1
	bG = m.G1
	if bG == at {
		v = c
		w = h
		x = e
		y = i
		z = at
		goto a
	}
	Z = bF
	goto s
u:
	m.StepsLeft = b - 1
	bJ = Fn10340(m, G)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		v = G
		w = h
		x = e
		y = i
		z = 2
		goto a
	}
	aa = bJ
	goto v
x:
	m.StepsLeft = b - 1
	bN = Fn10341(m, H)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		v = H
		w = h
		x = e
		y = i
		z = 3
		goto a
	}
	au = bN
	goto y
z:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	av = 3
	aw = int32(uint32(bQ)>>9) & av
	ab = aw
	ac = base.B2i32(aw != av)
	goto A
B:
	if ac != 0 {
		ax = ab
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, _consts[35]))
	K = bS
	goto C
D:
	m.StepsLeft = b - 1
	Fn5036(m, K, 25183881, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		v = K
		w = ac
		x = J
		y = i
		z = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if ax != 0 {
		goto aj
	}
	ay = 0
ak:
	m.StepsLeft = b
	return ay
aj:
	ay = 6
	goto ak
}
func Fn10408(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, R, S, T, U, V, l, W, X, Y, Z, b, d, B, n, aa int32
	var ab, ac, ad, ae, af, ag, o, ah, ai, C, s, f, aj, g, t, u int32
	var h, p, D, E, F, e, ak, al, am, G, an, ao, v, ap, i, aq int32
	var ar, w, as, at, H, q, j, au, I, J, av, K, aw, ax, ay, az int32
	var aA, aB, aC, L, aD, aE, aF, aG, aH, aI, aJ, N, aK, aL, x, aM int32
	var O, P, aN, aO, aP, aQ, aR, aS, aT, Q, aU, aV, aW, aX, aY, aZ int32
	var a0, y, z, A, a1, a2, a3, a4, a5, a6, r, a7, a8, a9 int32
	k = 0
	R = m.G1
	if R == 2 {
		goto f
	}
	b = l0
	d = l1
	B = k
	n = k
g:
	aa = m.G1
	if aa == 2 {
		goto h
	}
	o = k
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	s = k
	f = B
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	F = s
	e = n
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
o:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(o == G) != 0 {
		goto p
	}
	v = e
q:
	ap = m.G1
	if ap == 0 {
		q = b
		j = v
		goto a
	}
	i = v
b:
	aq = m.G1
	if aq == 0 {
		goto r
	}
s:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	H = i
u:
	q = b
	j = H
a:
	au = m.G1
	if au == 0 {
		goto v
	}
	I = q
	J = j
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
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
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = W
	d = X
	B = Z
	n = Y
	goto g
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = A
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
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
	o = ag
	goto i
j:
	ai = m.G0
	C = ai - 16
	m.G0 = C
	s = base.B2i32(d&1 == 0)
	f = C
	goto k
l:
	if s != 0 {
		E = n
		goto d
	}
	g = d >> 1
	if g == 0 {
		I = b
		J = n
		goto w
	}
	t = 1
	if b&t == 0 {
		E = t
		goto d
	}
	u = b >> 1
	if base.B2i32(u == -1073741824)&base.B2i32(g == -1) != 0 {
		q = u
		j = t
		goto a
	}
	h = base.I32_rem_s(u, g)
	if 0 < g {
		goto A
	}
	if h <= 0 {
		p = h
		goto e
	}
B:
	p = h + g
e:
	D = 1
	q = p
	j = p<<(uint(D)%32) | D
	goto a
d:
	F = base.B2i32(b == 0)
	e = E
	goto m
A:
	if h < 0 {
		goto B
	}
	p = h
	goto e
n:
	if F != 0 {
		i = e
		goto b
	}
	if b&3 != 0 {
		i = e
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al&31 != 10 {
		i = e
		goto b
	}
	goto o
p:
	m.StepsLeft = c - 1
	an = Fn4261(m, b, d)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		y = b
		z = e
		A = 0
		goto c
	}
	v = an
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	goto s
t:
	w = 1
	m.StepsLeft = c - 1
	as = Fn10834(m, b, 37, w, f)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == w {
		y = b
		z = i
		A = w
		goto c
	}
	H = as
	goto u
v:
	m.G0 = f + 16
	m.StepsLeft = c
	return j
x:
	K = 0
	aw = m.G1
	if aw == 2 {
		goto C
	}
	L = K
D:
	aD = m.G1
	if aD == 2 {
		goto E
	}
	N = K
F:
	aK = m.G1
	if aK == 0 {
		goto G
	}
	x = L
H:
	aM = m.G1
	O = 0
	if base.B2i32(aM == O)|base.B2i32(N == O) != 0 {
		goto I
	}
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
L:
	aZ = m.G1
	if aZ == 1 {
		y = I
		z = J
		A = 2
		goto c
	}
	goto y
C:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	L = aC
	goto D
M:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + Q
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = x
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + Q
	goto L
E:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto F
G:
	aL = *(*int32)(unsafe.Add(a, _consts[56]))
	x = aL
	goto H
I:
	P = 0
	m.StepsLeft = c - 1
	Fn5036(m, x, 25341776, P)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10502(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ab, ac, ad, ae, af, v, ag, ah, ai, c, h, E, aj, ak, al int32
	var am, an, ao, ap, i, aq, d, ar, as, F, G, H, e, f, at, w int32
	var I, au, J, av, aw, ax, K, ay, o, L, p, az, N, aA, aB, aC int32
	var aD, aE, O, aF, aG, q, P, aH, aI, aJ, aK, aL, aM, aN, Q, aO int32
	var aP, R, j, aQ, aR, x, S, aS, y, T, z, aT, U, aU, aV, A int32
	var aW, aX, aY, aZ, a0, a1, a2, V, a3, a4, a5, W, X, a6, B, a7 int32
	var g, k, l, a8, a9, ba, Y, Z, aa, bb, bc, C, bd, be, bf, r int32
	var s, t, u, bg, bh, bi, bj, bk, bl, D, bm, bn, bo int32
	n = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	c = l0
	h = n
	E = n
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	i = n
h:
	aq = m.G1
	if aq != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	H = n
	e = h
	f = d
l:
	at = m.G1
	if at == 0 {
		goto m
	}
n:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(i == J) != 0 {
		goto o
	}
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	p = c
t:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	B = p
v:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	g = B
	k = e
	l = f
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	Y = g
	Z = k
	aa = l
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	C = Y
C:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	bf = m.G1
	if bf == 0 {
		goto F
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
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c = ag
	h = ai
	E = ah
	goto f
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = u
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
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
	i = ap
	goto h
i:
	d = E
	goto j
k:
	if d != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	if c&3 != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		g = c
		k = h
		l = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	H = G
	e = F
	f = G
	goto l
m:
	w = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27868992 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if I != 0 {
		w = I
		goto G
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, f, 27868992)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		r = c
		s = e
		t = f
		u = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	K = c + 20
	if e&1 == 0 {
		goto H
	}
	o = K
I:
	if o == 0 {
		Y = o
		Z = e
		aa = f
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(o+100)))
	if L == 0 {
		goto J
	}
	p = L
	goto t
H:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	o = ay
	goto I
J:
	m.StepsLeft = b
	return 2
u:
	N = 0
	aA = m.G1
	if aA == 2 {
		goto K
	}
	q = p
	P = N
L:
	aH = m.G1
	if aH == 2 {
		goto M
	}
	Q = N
N:
	aO = m.G1
	if aO == 0 {
		goto O
	}
	j = P
P:
	aQ = m.G1
	if aQ == 0 {
		goto Q
	}
	z = q
R:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(Q == U) != 0 {
		goto S
	}
T:
	aV = m.G1
	if aV == 0 {
		goto U
	}
	A = z
c:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	a6 = m.G1
	if a6 == X {
		r = p
		s = e
		t = f
		u = X
		goto a
	}
	B = W
	goto v
K:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = aF
	P = aG
	goto L
W:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = j
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	W = 0
	goto d
M:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Q = aN
	goto N
O:
	aP = m.G0
	R = aP - 16
	m.G0 = R
	j = R
	goto P
Q:
	if q == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q+68)))
	x = aR & 16777215
	S = base.B2i32(255 < uint32(x))
	if S == 0 {
		goto Y
	}
	T = S
Z:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	z = T
	goto R
X:
	A = 2
	goto c
Y:
	aS = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	y = Fn3994(m, aS, x)
	a = m.M
	b = m.StepsLeft
	if y != 2 {
		A = y
		goto c
	}
	T = y
	goto Z
S:
	m.StepsLeft = b - 1
	Fn5066(m, 25183959, j)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = j + 16
	W = A
	goto d
w:
	m.StepsLeft = b
	return B
x:
	m.StepsLeft = b - 1
	Fn5077(m, g, 25172602)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = g
		s = k
		t = l
		u = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bc = *(*int32)(unsafe.Add(a, _consts[16]))
	C = bc
	goto C
D:
	m.StepsLeft = b - 1
	Fn5036(m, C, 25215169, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = C
		s = Z
		t = aa
		u = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10503(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ab, ac, ad, ae, af, v, ag, ah, ai, c, h, E, aj, ak, al int32
	var am, an, ao, ap, i, aq, d, ar, as, F, G, H, e, f, at, w int32
	var I, au, J, av, aw, ax, K, ay, o, L, p, az, N, aA, aB, aC int32
	var aD, aE, O, aF, aG, q, P, aH, aI, aJ, aK, aL, aM, aN, Q, aO int32
	var aP, R, j, aQ, aR, x, S, aS, y, T, z, aT, U, aU, aV, A int32
	var aW, aX, aY, aZ, a0, a1, a2, V, a3, a4, a5, W, X, a6, B, a7 int32
	var g, k, l, a8, a9, ba, Y, Z, aa, bb, bc, C, bd, be, bf, r int32
	var s, t, u, bg, bh, bi, bj, bk, bl, D, bm, bn, bo int32
	n = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	c = l0
	h = n
	E = n
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	i = n
h:
	aq = m.G1
	if aq != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	H = n
	e = h
	f = d
l:
	at = m.G1
	if at == 0 {
		goto m
	}
n:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(i == J) != 0 {
		goto o
	}
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	p = c
t:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	B = p
v:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	g = B
	k = e
	l = f
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	Y = g
	Z = k
	aa = l
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	C = Y
C:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	bf = m.G1
	if bf == 0 {
		goto F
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
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c = ag
	h = ai
	E = ah
	goto f
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = u
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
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
	i = ap
	goto h
i:
	d = E
	goto j
k:
	if d != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	if c&3 != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		g = c
		k = h
		l = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	H = G
	e = F
	f = G
	goto l
m:
	w = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27868992 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if I != 0 {
		w = I
		goto G
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, f, 27868992)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		r = c
		s = e
		t = f
		u = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	K = c + 20
	if e&1 == 0 {
		goto H
	}
	o = K
I:
	if o == 0 {
		Y = o
		Z = e
		aa = f
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(o+104)))
	if L == 0 {
		goto J
	}
	p = L
	goto t
H:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	o = ay
	goto I
J:
	m.StepsLeft = b
	return 2
u:
	N = 0
	aA = m.G1
	if aA == 2 {
		goto K
	}
	q = p
	P = N
L:
	aH = m.G1
	if aH == 2 {
		goto M
	}
	Q = N
N:
	aO = m.G1
	if aO == 0 {
		goto O
	}
	j = P
P:
	aQ = m.G1
	if aQ == 0 {
		goto Q
	}
	z = q
R:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(Q == U) != 0 {
		goto S
	}
T:
	aV = m.G1
	if aV == 0 {
		goto U
	}
	A = z
c:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	a6 = m.G1
	if a6 == X {
		r = p
		s = e
		t = f
		u = X
		goto a
	}
	B = W
	goto v
K:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = aF
	P = aG
	goto L
W:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = j
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	W = 0
	goto d
M:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Q = aN
	goto N
O:
	aP = m.G0
	R = aP - 16
	m.G0 = R
	j = R
	goto P
Q:
	if q == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q+68)))
	x = aR & 16777215
	S = base.B2i32(255 < uint32(x))
	if S == 0 {
		goto Y
	}
	T = S
Z:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	z = T
	goto R
X:
	A = 2
	goto c
Y:
	aS = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	y = Fn3994(m, aS, x)
	a = m.M
	b = m.StepsLeft
	if y != 2 {
		A = y
		goto c
	}
	T = y
	goto Z
S:
	m.StepsLeft = b - 1
	Fn5066(m, 25183959, j)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = j + 16
	W = A
	goto d
w:
	m.StepsLeft = b
	return B
x:
	m.StepsLeft = b - 1
	Fn5077(m, g, 25172602)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = g
		s = k
		t = l
		u = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bc = *(*int32)(unsafe.Add(a, _consts[16]))
	C = bc
	goto C
D:
	m.StepsLeft = b - 1
	Fn5036(m, C, 25215169, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = C
		s = Z
		t = aa
		u = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, z, f, j, A, B, C, h, i, N, g, O, D, p, q, E int32
	var k, d, c, l, F, P, r, s, t, G, H, I, u, J, v, w int32
	var Q, x, y, n, o, K, L int32
	e = 0
	if l2 < e {
		goto e
	}
	if l2 == 1 {
		goto b
	}
	if 36 < uint32(l2) {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if z != 0 {
		goto f
	}
	p = l0
	q = e
c:
	if l2 != 0 {
		goto g
	}
	E = 10
h:
	k = l0
	d = E
	c = p
	l = q
a:
	F = 1
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	r = int32(*(*int8)(unsafe.Add(b, uint32(P)+uint32(_consts[58]))))
	if r == -1 {
		goto i
	}
	if d <= r {
		y = F
		n = c
		o = e
		goto d
	}
	s = 0
	t = r
	G = c
	H = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	u = t + d*s
	if uint32(u) < uint32(t) {
		goto k
	}
	J = H
l:
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(d)*base.I64_extend_i32_u(s))>>32)) != 0 {
		goto m
	}
	v = J
n:
	w = G + 1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	x = int32(*(*int8)(unsafe.Add(b, uint32(Q)+uint32(_consts[58]))))
	if x == -1 {
		goto o
	}
	if x < d {
		s = u
		t = x
		G = w
		H = v
		goto j
	}
o:
	y = base.B2i32(v == 0)
	n = w
	o = u
d:
	if l1 != 0 {
		goto p
	}
q:
	if y == 0 {
		goto r
	}
	if l != 0 {
		goto s
	}
	L = o
t:
	m.StepsLeft = a
	return L
e:
	*(*int32)(unsafe.Add(b, _consts[29])) = 28
	m.StepsLeft = a
	return 0
f:
	f = l0 + 1
	j = z
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j&255 != 32 {
		goto v
	}
w:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	B = f + 1
	if A != 0 {
		f = B
		j = A
		goto u
	}
	p = B - 1
	q = e
	goto c
b:
	*(*int32)(unsafe.Add(b, _consts[29])) = 28
	m.StepsLeft = a
	return 0
x:
	switch j&255 - 43 {
	case 0:
		C = f
		goto y
	default:
	case 2:
		goto z
	}
	C = f - 1
y:
	h = C
	i = 0
A:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if N != 48 {
		goto B
	}
	g = h + 1
	switch l2 {
	case 0, 16:
		goto C
	default:
		k = g
		d = l2
		c = g
		l = i
		goto a
	}
v:
	if uint32(base.I32_extend8_s(j)-14) < 4294967291 {
		goto x
	}
	goto w
z:
	h = f
	i = 1
	goto A
B:
	p = h
	q = i
	goto c
C:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if O|32 == 120 {
		goto D
	}
	if l2 != 0 {
		goto E
	}
	D = 8
F:
	k = g
	d = D
	c = g
	l = i
	goto a
D:
	k = g
	d = 16
	c = h + 2
	l = i
	goto a
E:
	D = 16
	goto F
g:
	E = l2
	goto h
i:
	y = F
	n = c
	o = e
	goto d
k:
	J = I
	goto l
m:
	v = I
	goto n
p:
	if c == n {
		goto G
	}
	K = n
H:
	*(*int32)(unsafe.Add(b, uint32(l1))) = K
	goto q
G:
	K = k
	goto H
r:
	*(*int32)(unsafe.Add(b, _consts[29])) = 68
	m.StepsLeft = a
	return -1
s:
	L = 0 - o
	goto t
}
func Fn10559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, ae, c, k int32
	var l, v, D, E, w, af, ag, ah, ai, aj, ak, al, n, am, an, F int32
	var f, o, ao, G, ap, aq, p, ar, q, as, r, at, H, I, au, J int32
	var K, j, s, av, L, x, aw, N, y, O, ax, ay, t, u, az, aA int32
	var P, aB, Q, g, h, aC, aD, aE, aF, aG, R, S, aH, z, A, B int32
	var C, aI, aJ, aK, aL, aM, aN, e, aO, aP, aQ int32
	i = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	c = l0
	k = l1
	l = l2
	v = i
	D = i
	E = i
	w = i
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	n = i
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	f = D
	o = E
j:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(n == G) != 0 {
		goto k
	}
	p = v
l:
	ar = m.G1
	if ar != 0 {
		goto m
	}
	q = base.B2i32(p != 2)
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	r = p
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	t = r
	u = f
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	Q = u
t:
	g = t
	h = Q
a:
	aC = m.G1
	if aC == 0 {
		goto u
	}
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	R = g
x:
	S = R
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 28
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = Y
	k = ae
	l = Z
	v = aa
	D = ab
	E = ac
	w = ad
	goto f
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = C
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 28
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
	n = al
	goto h
i:
	an = m.G0
	F = an - 16
	m.G0 = F
	f = 2
	o = F
	goto j
k:
	m.StepsLeft = b - 1
	ap = Fn10553(m, c, k)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		z = v
		A = f
		B = w
		C = 0
		goto c
	}
	p = ap
	goto l
m:
	q = w
	goto n
o:
	if q != 0 {
		S = p
		goto y
	}
	r = base.B2i32(c == 0)
	goto p
q:
	if r != 0 {
		g = r
		h = f
		goto a
	}
	H = c & 3
	if H != 0 {
		g = H
		h = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	au = base.B2i32(I&31 != 3)
	if I&31 != 3 {
		g = au
		h = f
		goto a
	}
	J = 0
	if c == J {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	j = c + 4
b:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto A
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if av&8220 != 0 {
		goto B
	}
	N = s
C:
	y = N
D:
	O = *(*int32)(unsafe.Add(a, _consts[59]))
	ax = base.B2i32(y == O)
	if y == O {
		g = ax
		h = J
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+4)))
	t = o + 15
	u = ay
	goto r
d:
	switch c {
	case 0:
		j = 28506244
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
	K = 28507740
H:
	j = K
	goto b
F:
	j = 28506240
	goto b
E:
	j = 28506236
	goto b
G:
	K = 28506172
	goto H
A:
	y = 0
	goto D
B:
	L = s
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(L+20)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if aw&8220 != 0 {
		L = x
		goto I
	}
	N = x
	goto C
s:
	m.StepsLeft = b - 1
	aA = Fn10559(m, u, t, l)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		z = t
		A = u
		B = q
		C = P
		goto c
	}
	Q = aA
	goto t
u:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aD)
	goto v
w:
	m.StepsLeft = b - 1
	aF = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		z = g
		A = h
		B = q
		C = 2
		goto c
	}
	R = aF
	goto x
z:
	m.G0 = o + 16
	m.StepsLeft = b
	return S
}
func Fn10674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ao, ap, aq, ar, as, n, at, au, av, aw, c, f, C, D, ax int32
	var ay, az, aA, aB, aC, aD, z, aE, aF, E, o, g, aG, F, G, p int32
	var H, aH, I, aI, h, aJ, J, aK, aL, q, aM, K, r, s, aN, aO int32
	var L, aP, A, aQ, N, O, t, P, aR, i, u, aS, aT, Q, R, S int32
	var aU, d, v, j, w, T, aV, U, V, k, W, X, Y, aW, Z, aa int32
	var ab, ac, B, aX, ad, ae, af, ag, ah, aY, aZ, ai, a0, e, aj, ak int32
	var x, a1, al, am, an, a2, a3, a4, a5, a6, a7, y, a8, a9, ba int32
	l = 0
	ao = m.G1
	if ao == 2 {
		goto g
	}
	c = l0
	f = l1
	C = l
	D = l
h:
	ax = m.G1
	if ax == 2 {
		goto i
	}
	z = l
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	o = C
	g = D
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	p = o
	H = l
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	h = p
p:
	aJ = m.G1
	J = 0
	if base.B2i32(aJ == J)|base.B2i32(z == J) != 0 {
		goto q
	}
	q = c
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	r = q
	s = h
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(z == 1) != 0 {
		goto u
	}
	A = r
v:
	aQ = m.G1
	if aQ == 0 {
		goto w
	}
	O = A
	t = s
x:
	if t&131072 != 0 {
		goto y
	}
	P = 1610612736
z:
	aR = m.G1
	if aR == 0 {
		R = t
		S = P
		goto A
	}
	i = O
	u = t
b:
	aS = m.G1
	if aS != 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Q = aT
C:
	R = u
	S = Q
A:
	aU = m.G1
	if aU == 0 {
		goto D
	}
	ak = R
E:
	x = ak
c:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = at
	f = au
	C = av
	D = aw
	goto h
d:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = an
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	m.StepsLeft = b
	return 0
i:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	z = aD
	goto j
k:
	aF = m.G0
	E = aF - 16
	m.G0 = E
	o = base.B2i32(c == 0)
	g = E
	goto l
m:
	if o != 0 {
		i = c
		u = o
		goto b
	}
	F = c & 3
	if F != 0 {
		i = c
		u = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = G
	H = base.B2i32(G&31 != 26)
	goto n
o:
	if base.B2i32(H == 0)&base.B2i32(p&127002 != 53274) != 0 {
		O = c
		t = p
		goto x
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aI = base.B2i32(I&4 == 0)
	if I&4 == 0 {
		i = c
		u = aI
		goto b
	}
	h = 0
	goto p
q:
	m.StepsLeft = b - 1
	aK = Fn10629(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		al = c
		am = h
		an = 0
		goto d
	}
	q = aK
	goto r
s:
	if q == 0 {
		x = h
		goto c
	}
	K = q + 12
	if K == 0 {
		x = h
		goto c
	}
	r = K
	s = g + 12
	goto t
u:
	m.StepsLeft = b - 1
	aO = Fn9383(m, r, f, s)
	a = m.M
	b = m.StepsLeft
	L = 1
	aP = m.G1
	if aP == L {
		al = r
		am = s
		an = L
		goto d
	}
	A = aO
	goto v
w:
	if A != 0 {
		goto G
	}
	N = 0
H:
	x = N
	goto c
G:
	N = 6
	goto H
y:
	P = 1879048193
	goto z
B:
	Q = i
	goto C
D:
	d = 0
	if 174 < uint32(f) {
		goto I
	}
	v = f
J:
	j = *(*int32)(unsafe.Add(a, _consts[60]))
	w = j + S&524287*20
	T = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if T == 0 {
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if uint32(aV) < 10 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[61]))
	V = U + T<<4 - 16
	if V == 0 {
		e = d
		goto a
	}
	k = V
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if v != W {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ag = j + aW&524287*20
M:
	ah = 20
	aY = base.I32_div_s(ag-j, ah)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+aY&524287*ah+16))))
	ai = 1
	a0 = aZ - ai
	*(*uint8)(unsafe.Add(a, uint32(g+11))) = uint8(a0)
	e = ai
a:
	if e != 0 {
		goto N
	}
	aj = d
O:
	ak = aj
	goto E
I:
	v = int32(uint32(f) >> 4)
	goto J
e:
	ab = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ab == 524287 {
		e = d
		goto a
	}
	ac = ab
	B = w
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if aX == v {
		ag = B
		goto M
	}
	ad = 524287
	ae = j + ac&ad*20
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if af != ad {
		ac = af
		B = ae
		goto P
	}
	e = d
	goto a
Q:
	e = d
	goto a
f:
	aa = U + Z<<4 - 16
	if aa != 0 {
		k = aa
		goto K
	}
	goto Q
L:
	if uint32(v) < uint32(W) {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if Y != 0 {
		Z = Y
		goto f
	}
	e = d
	goto a
R:
	X = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if X == 0 {
		e = d
		goto a
	}
	Z = X
	goto f
N:
	aj = 6
	goto O
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
}
func Fn10746(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, c, d, V, W int32
	var X, aK, aL, aM, aN, aO, aP, aQ, i, aR, aS, Y, e, D, aT, aU int32
	var aV, E, aW, aX, F, aY, aZ, Z, a0, a1, j, k, G, H, a2, aa int32
	var l, a3, a4, a5, a6, a7, n, a8, a9, ba, bb, I, ab, ac, ad, bc int32
	var bd, be, bf, bg, bh, bi, J, bj, bk, K, bl, o, p, L, q, bm int32
	var ae, bn, bo, r, bp, bq, af, ag, br, bs, ah, bt, ai, aj, bu, ak int32
	var al, bv, bw, bx, by, bz, bA, s, bB, bC, bD, am, bE, t, bF, bG int32
	var bH, u, v, bI, w, bJ, bK, bL, bM, bN, x, bO, bP, bQ, bR, N int32
	var an, ao, ap, bS, bT, bU, bV, bW, bX, bY, O, bZ, b0, P, b1, y int32
	var z, Q, A, b2, aq, b3, b4, B, b5, b6, ar, as, b7, b8, at, b9 int32
	var au, av, ca, aw, ax, cb, cc, cd, ce, cf, cg, C, ch, ci, cj, ay int32
	var az, ck, R, cl, cm, cn, co, cp, S, T, U, cq, cr, cs, ct, cu int32
	var cv, g, cw, cx, cy int32
	h = 0
	aA = m.G1
	if aA == 2 {
		goto k
	}
	c = l0
	d = l1
	V = h
	W = h
	X = h
l:
	aK = m.G1
	if aK == 2 {
		goto m
	}
	i = h
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	e = W
	D = X
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	k = c
	G = V
	H = D
r:
	a2 = m.G1
	aa = 0
	if base.B2i32(a2 == aa)|base.B2i32(i == aa) != 0 {
		goto s
	}
	t = k
t:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	v = d
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	R = v
x:
	cl = m.G1
	if cl == 0 {
		goto y
	}
z:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	co = m.G1
	if co == 0 {
		goto C
	}
a:
	cp = m.G1
	if cp == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
k:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = aF
	d = aG
	V = aJ
	W = aH
	X = aI
	goto l
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = U
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	m.StepsLeft = b
	return
m:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = aQ
	goto n
o:
	aS = m.G0
	Y = aS - 16
	m.G0 = Y
	e = Y
	D = base.B2i32(c == 0)
	goto p
q:
	if D != 0 {
		goto a
	}
	if c == d {
		goto a
	}
	if c&3 != 0 {
		E = c
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 28 {
		E = c
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = aV
e:
	if d&3 != 0 {
		F = d
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&31 != 28 {
		F = d
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	F = aX
f:
	if E == F {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[35]))
	if l2&1 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aZ = Fn9954(m, l2)
	a = m.M
	b = m.StepsLeft
	Z = aZ
G:
	if c == 0 {
		j = c
		goto c
	}
	if c&3 != 0 {
		j = c
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&31 != 28 {
		j = c
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = a1
c:
	k = j
	G = Z
	H = aY
	goto r
F:
	Z = l2<<8 | 14
	goto G
s:
	l = 0
	a3 = m.G1
	if a3 == 2 {
		goto H
	}
	I = k
	ab = l
	ac = l
	ad = l
I:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	J = l
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	o = I
	p = ab
	L = ac
	q = ad
M:
	bm = m.G1
	ae = 0
	if base.B2i32(bm == ae)|base.B2i32(J == ae) != 0 {
		goto N
	}
	r = o
O:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto P
	}
	af = base.B2i32(r == 2)
Q:
	if af != 0 {
		goto R
	}
	ag = 1
S:
	if ag != 0 {
		goto T
	}
	aj = p
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bE = m.G1
	if bE == 1 {
		S = k
		T = d
		U = 0
		goto b
	}
	t = am
	goto t
H:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = a8
	ab = ba
	ac = bb
	ad = a9
	goto I
h:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = al
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	am = 0
	goto g
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	J = bi
	goto K
L:
	bk = m.G0
	K = bk - 16
	m.G0 = K
	m.StepsLeft = b - 1
	bl = Fn7578(m, I)
	a = m.M
	b = m.StepsLeft
	o = bl
	p = 2
	L = K
	q = K + 15
	goto M
N:
	m.StepsLeft = b - 1
	bn = Fn10559(m, o, q, 4920)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ak = o
		al = 0
		goto h
	}
	r = bn
	goto O
P:
	af = q
	goto Q
R:
	ag = bp
	goto S
T:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(J == 1) != 0 {
		goto W
	}
	ai = p
X:
	aj = ai
	goto U
W:
	m.StepsLeft = b - 1
	bs = Fn9513(m, r)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bt = m.G1
	if bt == ah {
		ak = r
		al = ah
		goto h
	}
	ai = bs
	goto X
V:
	m.G0 = L + 16
	am = aj
	goto g
u:
	if d == 0 {
		u = d
		goto d
	}
	if d&3 != 0 {
		u = d
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&31 != 28 {
		u = d
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	u = bH
d:
	v = u
	goto v
w:
	w = 0
	bJ = m.G1
	if bJ == 2 {
		goto Y
	}
	N = v
	an = w
	ao = w
	ap = w
Z:
	bS = m.G1
	if bS == 2 {
		goto aa
	}
	O = w
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	y = N
	z = an
	Q = ao
	A = ap
ad:
	b2 = m.G1
	aq = 0
	if base.B2i32(b2 == aq)|base.B2i32(O == aq) != 0 {
		goto ae
	}
	B = y
af:
	b5 = m.G1
	b6 = m.G1
	if b6 != 0 {
		goto ag
	}
	ar = base.B2i32(B == 2)
ah:
	if ar != 0 {
		goto ai
	}
	as = 1
aj:
	if as != 0 {
		goto ak
	}
	av = z
al:
	ca = m.G1
	if ca == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	az = 1
	ck = m.G1
	if ck == az {
		S = t
		T = v
		U = az
		goto b
	}
	R = ay
	goto x
Y:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	N = bO
	an = bQ
	ao = bR
	ap = bP
	goto Z
j:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ax
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	ay = 0
	goto i
aa:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	O = bY
	goto ab
ac:
	b0 = m.G0
	P = b0 - 16
	m.G0 = P
	m.StepsLeft = b - 1
	b1 = Fn7578(m, N)
	a = m.M
	b = m.StepsLeft
	y = b1
	z = 2
	Q = P
	A = P + 15
	goto ad
ae:
	m.StepsLeft = b - 1
	b3 = Fn10559(m, y, A, 4920)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		aw = y
		ax = 0
		goto j
	}
	B = b3
	goto af
ag:
	ar = A
	goto ah
ai:
	as = b5
	goto aj
ak:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(O == 1) != 0 {
		goto an
	}
	au = z
ao:
	av = au
	goto al
an:
	m.StepsLeft = b - 1
	b8 = Fn9513(m, B)
	a = m.M
	b = m.StepsLeft
	at = 1
	b9 = m.G1
	if b9 == at {
		aw = B
		ax = at
		goto j
	}
	au = b8
	goto ao
am:
	m.G0 = Q + 16
	ay = av
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	goto z
A:
	m.StepsLeft = b - 1
	Fn5036(m, H, 25385172, e)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		S = t
		T = R
		U = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	goto E
}
func Fn10786(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, D, E, F, G int32
	var l, ai, aj, ak, al, am, an, ao, h, ap, aq, n, o, ar, p, d int32
	var q, i, as, H, I, at, au, av, aw, ax, r, ay, az, aA, s, t int32
	var u, aB, aC, aD, aE, aF, aG, aH, J, aI, j, aJ, K, aK, aL, L int32
	var aM, aN, aO, aP, aQ, aR, aS, v, aT, aU, aV, N, aW, b, aX, k int32
	var aY, aZ, O, a0, a1, a2, P, Q, w, a3, a4, a5, R, a6, S, x int32
	var T, U, a7, V, y, a8, a9, W, X, ba, z, A, B, C, bb, bc int32
	var bd, be, bf, bg, g, bh, bi, bj int32
	e = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	D = e
	E = e
	F = e
	G = e
	l = e
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	h = e
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	p = D
	d = E
	q = F
	i = G
i:
	as = m.G1
	H = 0
	if base.B2i32(as == H)|base.B2i32(h == H) != 0 {
		goto j
	}
	b = p
k:
	aX = m.G1
	if aX != 0 {
		goto l
	}
	k = base.B2i32(d == 0)
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	a1 = m.G1
	if a1 == 0 {
		w = d
		goto b
	}
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	Q = d
t:
	w = Q
b:
	a3 = m.G1
	a4 = m.G1
	if a4 != 0 {
		goto u
	}
	a5 = 2
	*(*uint8)(unsafe.Add(a, uint32(b+16))) = uint8(a5)
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = R
	a6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	S = *(*int32)(unsafe.Add(a, uint32(a6+156)))
	x = S
	T = base.B2i32(S == R)
v:
	if T != 0 {
		goto w
	}
	U = 1
x:
	if U != 0 {
		goto y
	}
	X = b
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = ad
	E = ah
	F = ae
	G = af
	l = ag
	goto e
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	m.StepsLeft = c
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	h = ao
	goto g
h:
	aq = m.G0
	n = aq - 16
	m.G0 = n
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	ar = *(*int32)(unsafe.Add(a, _consts[62]))
	p = o
	d = ar
	q = n
	i = o
	goto i
j:
	I = 2
	at = m.G1
	if at == I {
		goto B
	}
	s = 1
	t = I
	u = 20
C:
	aB = m.G1
	if aB == 2 {
		goto D
	}
	J = 0
E:
	aI = m.G1
	if aI == 0 {
		goto F
	}
	j = s
G:
	aJ = m.G1
	K = 0
	if base.B2i32(aJ == K)|base.B2i32(J == K) != 0 {
		goto H
	}
	L = j
I:
	aM = m.G1
	if aM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = m.G1
	if aW == 1 {
		z = p
		A = d
		B = l
		C = 0
		goto a
	}
	b = N
	goto k
B:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = ay
	t = az
	u = aA
	goto C
K:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	N = 0
	goto c
D:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	J = aH
	goto E
F:
	j = s<<12 | 0 | 26
	goto G
H:
	m.StepsLeft = c - 1
	aK = Fn5602(m, t, j, u)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto K
	}
	L = aK
	goto I
J:
	N = L
	goto c
l:
	k = l
	goto m
n:
	if k != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	if d&3 != 0 {
		w = d
		goto b
	}
	goto o
p:
	m.StepsLeft = c - 1
	Fn5606(m, b, d)
	a = m.M
	c = m.StepsLeft
	O = 1
	a0 = m.G1
	if a0 == O {
		z = b
		A = d
		B = k
		C = O
		goto a
	}
	goto q
s:
	P = b + 8
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = P
	goto t
u:
	x = w
	T = i
	goto v
w:
	U = a3
	goto x
y:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	W = b
M:
	X = W
	goto z
L:
	V = 2
	y = 0
	m.StepsLeft = c - 1
	a8 = Fn10783(m, x, V, y, b, y, y)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		z = b
		A = x
		B = k
		C = V
		goto a
	}
	W = a8
	goto M
A:
	m.G0 = q + 16
	m.StepsLeft = c
	return X
}
func Fn10800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aI, aJ, aK, aL, aM, s, aN, aO, aP, aQ, E, f, g, ac, aR int32
	var aS, aT, aU, aV, aW, aX, d, aY, aZ, h, t, i, a0, ad, u, a1 int32
	var a2, a3, a4, a5, j, a6, a7, a8, a9, ba, F, v, ae, G, af, bb int32
	var bc, bd, be, bf, bg, bh, H, bi, ag, I, J, K, bj, ah, bk, bl int32
	var e, bm, ai, bn, bo, aj, L, bp, ak, bq, br, al, am, an, bs, bt int32
	var bu, bv, bw, bx, k, by, bz, bA, ao, bB, c, bC, w, bD, l, bE int32
	var ap, bF, N, bG, bH, O, bI, P, bJ, bK, aq, bL, bM, bN, bO, bP int32
	var x, bQ, bR, bS, bT, Q, R, n, ar, bU, bV, bW, bX, bY, bZ, b0 int32
	var as, b1, b2, S, T, b3, at, b4, b5, au, b6, b7, b8, b9, ca, cb int32
	var cc, y, cd, ce, cf, av, cg, aw, z, ch, ax, ci, cj, ay, ck, cl int32
	var U, cm, az, cn, co, cp, cq, cr, V, cs, ct, cu, W, X, aA, cv int32
	var cw, cx, cy, cz, cA, cB, Y, cC, cD, o, cE, A, B, cF, aB, cG int32
	var cH, aC, cI, C, cJ, Z, cK, cL, aD, cM, aE, aF, cN, cO, cP, cQ int32
	var cR, cS, aa, cT, cU, cV, aG, cW, aH, cX, p, q, r, cY, cZ, c0 int32
	var c1, c2, c3, D, c4, c5, c6 int32
	ab = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	E = l0
	f = l1
	g = l2
	ac = ab
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	d = ab
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	t = E
	i = ac
m:
	a0 = m.G1
	ad = 0
	if base.B2i32(a0 == ad)|base.B2i32(d == ad) != 0 {
		goto n
	}
	c = t
o:
	bC = m.G1
	if bC != 0 {
		goto p
	}
	w = base.B2i32(f == g)
q:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	l = w
s:
	bE = m.G1
	if l != 0 {
		goto t
	}
	ap = 1
u:
	if ap != 0 {
		goto v
	}
	P = l
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	aw = P
A:
	z = aw
b:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	ay = z
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	U = ay
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
	aH = c
G:
	cX = m.G1
	if cX == 0 {
		goto H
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
	s = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	E = aN
	f = aQ
	g = aO
	ac = aP
	goto i
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = r
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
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
	d = aX
	goto k
l:
	aZ = m.G0
	h = aZ - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	t = h + 16
	i = h
	goto m
n:
	u = 0
	a1 = m.G1
	if a1 == 2 {
		goto I
	}
	F = 25295954
	v = t
	ae = u
	G = u
	af = u
J:
	bb = m.G1
	if bb == 2 {
		goto K
	}
	H = u
L:
	bi = m.G1
	if bi == 0 {
		goto M
	}
	J = ae
	K = af
N:
	bj = m.G1
	ah = 0
	if base.B2i32(bj == ah)|base.B2i32(H == ah) != 0 {
		goto O
	}
	e = J
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
	L = G
R:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(H == 1) != 0 {
		goto S
	}
T:
	br = m.G1
	if br == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		p = t
		q = f
		r = 0
		goto a
	}
	c = ao
	goto o
I:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = a6
	v = ba
	ae = a7
	G = a8
	af = a9
	goto J
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = an
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	ao = 0
	goto c
K:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	H = bh
	goto L
M:
	ag = m.G0
	I = ag - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	J = ag
	K = I
	goto N
O:
	m.StepsLeft = b - 1
	bk = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		al = J
		am = G
		an = 0
		goto d
	}
	e = bk
	goto P
Q:
	ai = e + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bn&32 != 0 {
		goto V
	}
	aj = ai
W:
	L = aj
	goto R
V:
	bo = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bo
	goto W
S:
	m.StepsLeft = b - 1
	Fn9362(m, e, L, F, v)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bq = m.G1
	if bq == ak {
		al = e
		am = L
		an = ak
		goto d
	}
	goto T
U:
	m.G0 = K + 16
	ao = e
	goto c
p:
	w = f
	goto q
r:
	if w != 0 {
		z = w
		goto b
	}
	l = base.B2i32(g != -1)
	goto s
t:
	ap = bE
	goto u
v:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 1) != 0 {
		goto X
	}
	O = l
Y:
	bI = m.G1
	if bI == 0 {
		z = O
		goto b
	}
	P = O
	goto w
X:
	N = 1
	m.StepsLeft = b - 1
	bG = Fn9518(m, c, 25348875, N)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == N {
		p = c
		q = l
		r = N
		goto a
	}
	O = bG
	goto Y
x:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	goto y
z:
	aq = 0
	bL = m.G1
	if bL == 2 {
		goto Z
	}
	Q = c
	R = 25294750
	n = i
	ar = aq
aa:
	bU = m.G1
	if bU == 2 {
		goto ab
	}
	as = aq
ac:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	T = ar
ae:
	b3 = m.G1
	at = 0
	if base.B2i32(b3 == at)|base.B2i32(as == at) != 0 {
		goto af
	}
	au = n
ag:
	b6 = m.G1
	if b6 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cg = m.G1
	if cg == 1 {
		p = c
		q = P
		r = 2
		goto a
	}
	aw = av
	goto A
Z:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = bQ
	R = bR
	n = bS
	ar = bT
	goto aa
ai:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	av = 0
	goto e
ab:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	as = b0
	goto ac
ad:
	b2 = m.G0
	S = b2 - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = n
	T = S
	goto ae
af:
	m.StepsLeft = b - 1
	b4 = Fn9357(m, Q, R, n)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ai
	}
	au = b4
	goto ag
ah:
	m.G0 = T + 16
	av = au
	goto e
B:
	ax = 1
	m.StepsLeft = b - 1
	ci = Fn9518(m, c, 25366969, ax)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == ax {
		p = c
		q = z
		r = 3
		goto a
	}
	ay = ci
	goto C
D:
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	U = cl
	goto E
F:
	az = 0
	cn = m.G1
	if cn == 2 {
		goto aj
	}
	W = U
	X = c
	aA = az
ak:
	cv = m.G1
	if cv == 2 {
		goto al
	}
	Y = az
am:
	cC = m.G1
	if cC == 0 {
		goto an
	}
	A = X
	B = aA
ao:
	cF = m.G1
	aB = 0
	if base.B2i32(cF == aB)|base.B2i32(Y == aB) != 0 {
		goto ap
	}
	aC = A
aq:
	cI = m.G1
	if cI != 0 {
		goto ar
	}
	C = B + 8
as:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(Y == 1) != 0 {
		goto at
	}
	aD = C
au:
	cM = m.G1
	if cM == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cW = m.G1
	if cW == 1 {
		p = c
		q = U
		r = 4
		goto a
	}
	aH = aG
	goto G
aj:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	ct = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = cs
	X = cu
	aA = ct
	goto ak
g:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aF
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = B
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	aG = 0
	goto f
al:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	Y = cB
	goto am
an:
	cD = m.G0
	o = cD - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = X
	m.StepsLeft = b - 1
	cE = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cE
	A = o + 8
	B = o
	goto ao
ap:
	m.StepsLeft = b - 1
	cG = Fn9568(m, A)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aE = A
		aF = 0
		goto g
	}
	aC = cG
	goto aq
ar:
	C = aC
	goto as
at:
	Z = 1
	m.StepsLeft = b - 1
	cK = Fn7613(m, Z, C, W)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == Z {
		aE = C
		aF = Z
		goto g
	}
	aD = cK
	goto au
av:
	m.G0 = B + 16
	aG = aD
	goto f
H:
	m.G0 = i + 32
	m.StepsLeft = b
	return aH
}
func Fn10853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, G, H, I, J, K, d, L, N, O, P, Q, R, S, T, f int32
	var c, g, j, k, p, w, q, U, V, W, X, Y, Z, aa, l, ab int32
	var x, h, ac, n, ad, y, z, A, ae, af, i, ag, ah, B, C, ai int32
	var aj, D, ak, r, al, s, am, E, an, ao, F, ap, t, u, v, aq int32
	var ar, as, at, au, av, e, aw, ax, ay int32
	o = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	f = l0
	c = l1
	g = l2
	j = l3
	k = l4
	p = l5
	w = o
	q = o
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	l = o
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	n = w
i:
	ad = m.G1
	y = 0
	if base.B2i32(ad == y)|base.B2i32(l == y) != 0 {
		goto j
	}
	i = n
k:
	ag = m.G1
	ah = m.G1
	if ah != 0 {
		goto l
	}
	B = base.B2i32(i == 0)
m:
	if B != 0 {
		goto n
	}
	C = 1
o:
	if C != 0 {
		goto p
	}
	s = f
q:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(l == 2) != 0 {
		goto r
	}
	F = s
s:
	ap = m.G1
	if ap == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 32
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = L
	c = T
	g = N
	j = O
	k = P
	p = Q
	w = R
	q = S
	goto e
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = v
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 32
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
	l = aa
	goto g
h:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	h = c + 4
a:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	n = ac
	goto i
c:
	switch c {
	case 0:
		h = 28506244
		goto a
	default:
	case 2:
		goto u
	case 6:
		goto v
	}
	if c&1 != 0 {
		goto w
	}
	x = 28507740
x:
	h = x
	goto a
v:
	h = 28506240
	goto a
u:
	h = 28506236
	goto a
w:
	x = 28506172
	goto x
j:
	z = 0
	A = 1
	m.StepsLeft = b - 1
	ae = Fn10848(m, n, g, z, A)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == A {
		t = f
		u = n
		v = z
		goto b
	}
	i = ae
	goto k
l:
	B = q
	goto m
n:
	C = ag
	goto o
p:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	r = f
z:
	al = m.G1
	if al == 0 {
		goto A
	}
	s = r
	goto q
y:
	m.StepsLeft = b - 1
	aj = Fn10858(m, f, c, g, j, k, i, p)
	a = m.M
	b = m.StepsLeft
	D = 1
	ak = m.G1
	if ak == D {
		t = f
		u = i
		v = D
		goto b
	}
	r = aj
	goto z
A:
	m.StepsLeft = b
	return r
r:
	E = 1
	m.StepsLeft = b - 1
	an = Fn10867(m, c, g, j, k, E)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == E {
		t = s
		u = i
		v = 2
		goto b
	}
	F = an
	goto s
t:
	m.StepsLeft = b
	return F
}
func Fn10883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bq, br, bs, bt, bu, j, bv, bw, bx, by, bz, R, k, c, aA int32
	var aB, bA, bB, bC, bD, bE, bF, bG, e, bH, bI, l, y, bJ, S, n int32
	var bK, T, aC, bL, bM, U, aD, bN, bO, V, aE, bP, bQ, aF, z, bR int32
	var W, X, A, f, Y, bS, aG, B, bT, bU, bV, bW, bX, o, bY, bZ int32
	var b0, b1, b2, Z, C, aH, aa, aI, b3, b4, b5, b6, b7, b8, b9, ab int32
	var ca, aJ, ac, ad, ae, cb, aK, cc, cd, g, ce, aL, cf, cg, aM, af int32
	var ch, aN, ci, cj, aO, aP, aQ, ck, cl, cm, cn, co, cp, p, cq, cr int32
	var cs, aR, ct, d, cu, ag, cv, cw, cx, cy, cz, D, cA, cB, cC, cD int32
	var h, E, aS, aT, cE, cF, cG, cH, cI, cJ, cK, ah, cL, aU, ai, F int32
	var cM, aV, aW, cN, cO, q, cP, aX, cQ, cR, aj, ak, cS, aY, cT, aZ int32
	var cU, a0, G, cV, a1, a2, a3, cW, cX, cY, cZ, c0, c1, H, c2, c3 int32
	var c4, a4, a5, c5, i, c6, I, c7, a6, a7, al, am, c8, a8, c9, da int32
	var db, dc, dd, J, de, df, dg, dh, an, ao, r, a9, di, dj, dk, dl int32
	var dm, dn, do, ba, dp, dq, ap, aq, dr, bb, ds, dt, bc, du, dv, dw int32
	var dx, dy, dz, dA, K, dB, dC, dD, bd, dE, be, bf, ar, dF, dG, L int32
	var dH, bg, dI, dJ, dK, dL, dM, as, dN, dO, dP, at, au, bh, dQ, dR int32
	var dS, dT, dU, dV, dW, av, dX, dY, s, dZ, N, O, d0, bi, d1, d2 int32
	var bj, d3, P, d4, aw, d5, d6, bk, d7, bl, bm, d8, d9, ea, eb, ec int32
	var ed, ax, ee, ef, eg, bn, eh, ay, ei, ej, ek, el, em, en, eo, ep int32
	var az, eq, er, es, et, eu, ev, ew, ex, bo, ey, ez, eA, eB, eC, eD int32
	var eE, bp, eF, eG, eH, eI, eJ, eK, eL, t, u, v, w, eM, eN, eO int32
	var eP, eQ, eR, x, eS, eT, eU int32
	Q = 0
	bq = m.G1
	if bq == 2 {
		goto l
	}
	R = l0
	k = l1
	c = l2
	aA = Q
	aB = Q
m:
	bA = m.G1
	if bA == 2 {
		goto n
	}
	e = Q
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	A = R
	f = aA
	Y = aB
q:
	bS = m.G1
	aG = 0
	if base.B2i32(bS == aG)|base.B2i32(e == aG) != 0 {
		goto r
	}
	d = A
s:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	i = c
u:
	c6 = m.G1
	if c6 != 0 {
		goto v
	}
	I = base.B2i32(i == 2)
w:
	c7 = m.G1
	if c7 == 0 {
		goto x
	}
	al = I
	am = i
y:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	be = al
A:
	bf = be
	ar = am
B:
	dF = m.G1
	if dF == 0 {
		goto C
	}
	L = bf
D:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	ay = d
F:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	eL = m.G1
	if eL == 0 {
		goto I
	}
	m.StepsLeft = b
	return
l:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 20
	bu = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = bv
	k = bz
	c = bw
	aA = bx
	aB = by
	goto m
a:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = w
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Y
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 20
	m.StepsLeft = b
	return
n:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	e = bG
	goto o
p:
	bI = m.G0
	l = bI - 32
	m.G0 = l
	y = 0
	bJ = m.G0
	S = bJ - 16
	if 174 < uint32(c) {
		goto J
	}
	n = c
K:
	if n == 0 {
		W = y
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(bK) <= uint32(n) {
		W = y
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	aC = T + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if bL&1 == 0 {
		goto L
	}
	U = aC
M:
	aD = int32(uint32(n) >> 9)
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(bN) <= uint32(aD) {
		z = y
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = *(*int32)(unsafe.Add(a, uint32(bO+aD<<2)))
	if V == 0 {
		z = y
		goto d
	}
	aE = V + 20
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if bP&1 == 0 {
		goto N
	}
	aF = aE
O:
	z = aF + n&511<<3 + 8
d:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = S + 12
	if z == 0 {
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z+4)))
	W = bR
c:
	X = W
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = X
	A = l + 16
	f = l
	Y = X
	goto q
J:
	n = int32(uint32(c) >> 4)
	goto K
L:
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	U = bM
	goto M
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bQ
	goto O
P:
	X = 0
	goto Q
r:
	B = 0
	bT = m.G1
	if bT == 2 {
		goto R
	}
	Z = 25203865
	C = A
	aH = B
	aa = B
	aI = B
S:
	b3 = m.G1
	if b3 == 2 {
		goto T
	}
	ab = B
U:
	ca = m.G1
	if ca == 0 {
		goto V
	}
	ad = aH
	ae = aI
W:
	cb = m.G1
	aK = 0
	if base.B2i32(cb == aK)|base.B2i32(ab == aK) != 0 {
		goto X
	}
	g = ad
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
	af = aa
aa:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ab == 1) != 0 {
		goto ab
	}
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ct = m.G1
	if ct == 1 {
		t = A
		u = k
		v = c
		w = 0
		goto a
	}
	d = aR
	goto s
R:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Z = bY
	C = b2
	aH = bZ
	aa = b0
	aI = b1
	goto S
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aQ
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ae
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	aR = 0
	goto e
T:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ab = b9
	goto U
V:
	aJ = m.G0
	ac = aJ - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = C
	ad = aJ
	ae = ac
	goto W
X:
	m.StepsLeft = b - 1
	cc = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aO = ad
		aP = aa
		aQ = 0
		goto f
	}
	g = cc
	goto Y
Z:
	aL = g + 16
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cf&32 != 0 {
		goto ae
	}
	aM = aL
af:
	af = aM
	goto aa
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cg
	goto af
ab:
	m.StepsLeft = b - 1
	Fn9362(m, g, af, Z, C)
	a = m.M
	b = m.StepsLeft
	aN = 1
	ci = m.G1
	if ci == aN {
		aO = g
		aP = af
		aQ = aN
		goto f
	}
	goto ac
ad:
	m.G0 = ae + 16
	aR = g
	goto e
t:
	ag = 0
	cv = m.G1
	if cv == 2 {
		goto ag
	}
	h = k
	E = c
	aS = ag
	aT = ag
ah:
	cE = m.G1
	if cE == 2 {
		goto ai
	}
	ah = ag
aj:
	cL = m.G1
	if cL == 0 {
		goto ak
	}
	ai = aS
	F = aT
al:
	cM = m.G1
	aV = 0
	if base.B2i32(cM == aV)|base.B2i32(ah == aV) != 0 {
		goto am
	}
	q = ai
an:
	cP = m.G1
	if cP == 0 {
		goto ao
	}
	aj = h
	ak = q
ap:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(ah == 1) != 0 {
		goto aq
	}
	a0 = ak
ar:
	G = a0
b:
	cV = m.G1
	if cV == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = 1
	c5 = m.G1
	if c5 == a5 {
		t = d
		u = k
		v = c
		w = a5
		goto a
	}
	i = a4
	goto u
ag:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = cA
	E = cD
	aS = cB
	aT = cC
	goto ah
h:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = a3
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	a4 = 0
	goto g
ai:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ah = cK
	goto aj
ak:
	aU = *(*int32)(unsafe.Add(a, _consts[62]))
	ai = aU
	F = base.B2i32(aU != h)
	goto al
am:
	aW = 0
	m.StepsLeft = b - 1
	cN = Fn10717(m, h, E, F, aW)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		a1 = h
		a2 = ai
		a3 = aW
		goto h
	}
	q = cN
	goto an
ao:
	if F != 0 {
		G = q
		goto b
	}
	if q != 2 {
		G = q
		goto b
	}
	aX = 2
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cQ&31 != 3 {
		G = aX
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, _consts[62]))
	aj = cR
	ak = aX
	goto ap
aq:
	aY = 0
	m.StepsLeft = b - 1
	cT = Fn10717(m, aj, E, aY, aY)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cU = m.G1
	if cU == aZ {
		a1 = aj
		a2 = ak
		a3 = aZ
		goto h
	}
	a0 = cT
	goto ar
as:
	a4 = G
	goto g
v:
	I = k
	goto w
x:
	if I != 0 {
		bf = I
		ar = i
		goto B
	}
	m.StepsLeft = b - 1
	a6 = Fn3994(m, i, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn3994(m, i, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	al = a6
	am = a7
	goto y
z:
	a8 = 0
	c9 = m.G1
	if c9 == 2 {
		goto at
	}
	an = d
	ao = 25264347
	r = f
	a9 = a8
au:
	di = m.G1
	if di == 2 {
		goto av
	}
	ba = a8
aw:
	dp = m.G1
	if dp == 0 {
		goto ax
	}
	aq = a9
ay:
	dr = m.G1
	bb = 0
	if base.B2i32(dr == bb)|base.B2i32(ba == bb) != 0 {
		goto az
	}
	bc = r
aA:
	du = m.G1
	if du == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dE = m.G1
	if dE == 1 {
		t = d
		u = al
		v = am
		w = 2
		goto a
	}
	be = bd
	goto A
at:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	df = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	an = de
	ao = df
	r = dg
	a9 = dh
	goto au
aC:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aq
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	bd = 0
	goto i
av:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ba = do
	goto aw
ax:
	dq = m.G0
	ap = dq - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = r
	aq = ap
	goto ay
az:
	m.StepsLeft = b - 1
	ds = Fn9357(m, an, ao, r)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aC
	}
	bc = ds
	goto aA
aB:
	m.G0 = aq + 16
	bd = bc
	goto i
C:
	dG = *(*int32)(unsafe.Add(a, _consts[16]))
	L = dG
	goto D
E:
	bg = 0
	dI = m.G1
	if dI == 2 {
		goto aD
	}
	at = L
	au = d
	bh = bg
aE:
	dQ = m.G1
	if dQ == 2 {
		goto aF
	}
	av = bg
aG:
	dX = m.G1
	if dX == 0 {
		goto aH
	}
	N = au
	O = bh
aI:
	d0 = m.G1
	bi = 0
	if base.B2i32(d0 == bi)|base.B2i32(av == bi) != 0 {
		goto aJ
	}
	bj = N
aK:
	d3 = m.G1
	if d3 != 0 {
		goto aL
	}
	P = O + 8
aM:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(av == 1) != 0 {
		goto aN
	}
	bk = P
aO:
	d7 = m.G1
	if d7 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eh = m.G1
	if eh == 1 {
		t = d
		u = L
		v = ar
		w = 3
		goto a
	}
	ay = bn
	goto F
aD:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	dO = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = dN
	au = dP
	bh = dO
	goto aE
k:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bm
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = O
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	bn = 0
	goto j
aF:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	av = dW
	goto aG
aH:
	dY = m.G0
	s = dY - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = au
	m.StepsLeft = b - 1
	dZ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dZ
	N = s + 8
	O = s
	goto aI
aJ:
	m.StepsLeft = b - 1
	d1 = Fn9568(m, N)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bl = N
		bm = 0
		goto k
	}
	bj = d1
	goto aK
aL:
	P = bj
	goto aM
aN:
	aw = 1
	m.StepsLeft = b - 1
	d5 = Fn7613(m, aw, P, at)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == aw {
		bl = P
		bm = aw
		goto k
	}
	bk = d5
	goto aO
aP:
	m.G0 = O + 16
	bn = bk
	goto j
G:
	ej = m.G1
	if ej == 2 {
		goto aQ
	}
	az = ay
aR:
	eq = m.G1
	er = m.G1
	if er == 2 {
		goto aS
	}
	bo = 0
aT:
	if base.B2i32(eq == 0)|base.B2i32(bo == 0) != 0 {
		goto aU
	}
aV:
	ez = m.G1
	if ez == 0 {
		goto aW
	}
aX:
	eK = m.G1
	if eK == 1 {
		t = ay
		u = L
		v = ar
		w = 4
		goto a
	}
	goto H
aQ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	az = ep
	goto aR
aY:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + bp
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = az
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + bp
	goto aX
aS:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bo = ex
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5234(m, az, 6, 10)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		goto aY
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11038(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ag, ah, ai, aj, ak, i, al, am, an, ao, s, I, J, K, ap int32
	var aq, ar, as, at, au, av, t, aw, ax, L, j, u, ay, N, O, P int32
	var d, e, Q, v, k, R, az, S, aA, w, T, l, f, x, y, g int32
	var h, z, A, aB, U, V, W, aC, aD, aE, aF, aG, B, aH, aI, aJ int32
	var n, C, D, aK, aL, aM, aN, aO, aP, aQ, E, aR, X, aS, aT, F int32
	var aU, Y, aV, aW, Z, aa, aX, aY, aZ, a0, a1, a2, G, a3, a4, a5 int32
	var a6, a7, o, ab, a8, H, a9, p, q, ba, bb, ac, bc, ad, ae, af int32
	var bd, be, bf, bg, bh, bi, r, bj, bk, bl int32
	c = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	s = l0
	I = c
	J = c
	K = c
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	t = c
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	d = s
	e = I
	Q = c
	v = J
	k = K
	R = c
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	z = d
	A = e
k:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(t == U) != 0 {
		goto l
	}
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	o = z
	ab = A
o:
	a8 = m.G1
	if a8 != 0 {
		goto p
	}
	H = k + 12
q:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
	ac = o
s:
	bc = m.G1
	if bc == 0 {
		goto t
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
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = al
	I = am
	J = ao
	K = an
	goto e
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = af
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = v
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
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
	t = av
	goto g
h:
	ax = m.G0
	L = 16
	j = ax - L
	m.G0 = j
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	ay = *(*int32)(unsafe.Add(a, uint32(u+8)))
	N = *(*int32)(unsafe.Add(a, uint32(ay+L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = O & 2147418113
	d = N
	e = P
	Q = base.B2i32(P == 858980353)
	v = u
	k = j
	R = O
	goto i
j:
	if Q != 0 {
		g = d
		h = e
		goto a
	}
	if e == 1145307137 {
		g = d
		h = e
		goto a
	}
	if R&2 == 0 {
		goto u
	}
	l = d
	f = e
v:
	if f == 858980353 {
		g = l
		h = f
		goto a
	}
	x = base.B2i32(f == 1145307137)
	if f == 1145307137 {
		g = l
		h = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l-4)))
	if y != 0 {
		o = y
		ab = x
		goto o
	}
	g = y
	h = x
a:
	z = g
	A = h
	goto k
u:
	S = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S-4)))
	w = aA & -4
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if T&2 == 0 {
		S = w
		goto w
	}
	l = w
	f = T & 2147418113
	goto v
l:
	V = 2
	W = 0
	aC = m.G1
	if aC == V {
		goto x
	}
	n = 25235144
	C = V
	D = W
y:
	aK = m.G1
	if aK == 2 {
		goto z
	}
	E = W
A:
	aR = m.G1
	X = 0
	if base.B2i32(aR == X)|base.B2i32(E == X) != 0 {
		goto B
	}
	F = n
C:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(E == 1) != 0 {
		goto D
	}
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
G:
	a6 = m.G1
	if a6 == 1 {
		ad = z
		ae = A
		af = 0
		goto b
	}
	goto m
x:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	aI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = aH
	C = aI
	D = aJ
	goto y
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aa
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
	goto G
z:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	E = aQ
	goto A
B:
	m.StepsLeft = b - 1
	aS = Fn11132(m, n, C, D)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Z = n
		aa = 0
		goto c
	}
	F = aS
	goto C
D:
	m.StepsLeft = b - 1
	Fn5210(m, F)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aV = m.G1
	if aV == Y {
		Z = F
		aa = Y
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	H = ab
	goto q
r:
	p = 1
	q = 0
	m.StepsLeft = b - 1
	ba = Fn11032(m, v, o, p, H, q, q, q, q, p)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == p {
		ad = o
		ae = H
		af = p
		goto b
	}
	ac = ba
	goto s
t:
	m.G0 = k + 16
	m.StepsLeft = b
	return ac
}
func Fn11045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, G, H, I, J, K, d, L, N, O, P, Q, R, S, T, U int32
	var l, g, n, o, f, p, q, r, z, V, W, X, Y, Z, aa, ab int32
	var h, ac, ad, A, c, ae, af, i, ag, B, C, ah, ai, j, aj, ak int32
	var al, D, am, k, an, E, s, t, ao, ap, aq, F, ar, u, v, w int32
	var x, as, at, au, av, aw, ax, e, ay, az, aA int32
	y = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	l = l0
	g = l1
	n = l2
	o = l3
	f = l4
	p = l5
	q = l6
	r = l7
	z = y
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	h = y
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	c = z
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	i = l
i:
	ag = m.G1
	B = 0
	if base.B2i32(ag == B)|base.B2i32(h == B) != 0 {
		goto j
	}
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	j = i
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
o:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	k = f
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	s = j
	t = g
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	F = k
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 36
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = L
	g = U
	n = N
	o = O
	f = P
	p = Q
	q = R
	r = S
	z = T
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = x
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 36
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
	h = ab
	goto e
f:
	ad = m.G0
	A = ad - 32
	m.G0 = A
	c = A
	goto g
h:
	if f != 0 {
		j = l
		goto m
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	i = af
	goto i
j:
	C = 0
	m.StepsLeft = b - 1
	Fn5036(m, i, 25230050, C)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		u = i
		v = g
		w = f
		x = C
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	goto o
p:
	m.StepsLeft = b - 1
	al = Fn8050(m, f, r, p, q)
	a = m.M
	b = m.StepsLeft
	D = 1
	am = m.G1
	if am == D {
		u = j
		v = g
		w = f
		x = D
		goto a
	}
	k = al
	goto q
r:
	E = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	s = c + 8
	t = E
	goto s
t:
	m.StepsLeft = b - 1
	ap = Fn11041(m, 5019, s, k, t)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		u = s
		v = t
		w = k
		x = 2
		goto a
	}
	F = ap
	goto u
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return F
}
func Fn11104(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bE, bF, bG, bH, bI, B, bJ, bK, bL, bM, h, aa, ab, aE, bN int32
	var bO, bP, bQ, bR, bS, bT, i, bU, bV, aF, j, bW, aG, ac, bX, bY int32
	var bZ, b0, b1, aH, b2, b3, aI, ad, b4, b5, b6, b7, b8, b9, ca, ae int32
	var cb, cc, C, cd, aJ, ce, cf, d, cg, ch, af, ci, cj, aK, ck, cl int32
	var cm, aL, aM, aN, cn, co, cp, cq, cr, cs, aO, ct, cu, cv, aP, cw int32
	var e, cx, D, cy, q, cz, cA, cB, cC, cD, k, cE, cF, cG, cH, cI int32
	var cJ, E, ag, aQ, aR, aS, aT, cK, cL, cM, cN, cO, cP, cQ, aU, cR int32
	var aV, aW, cS, aX, aY, aZ, ah, a0, F, ai, a1, aj, cT, cU, a2, f int32
	var ak, cV, cW, cX, cY, cZ, a3, al, am, c0, a4, a5, c1, c2, c3, an int32
	var a6, a7, c4, c5, c6, c7, c8, c9, da, db, l, dc, dd, de, G, a8 int32
	var df, ao, dg, dh, H, a9, ap, ba, di, bb, dj, dk, bc, r, I, dl int32
	var s, dm, dn, do, dp, dq, n, dr, ds, dt, du, dv, dw, J, aq, bd int32
	var be, bf, bg, dx, dy, dz, dA, dB, dC, dD, bh, dE, bi, bj, dF, bk int32
	var bl, bm, ar, bn, K, as, bo, at, dG, dH, bp, g, au, dI, dJ, dK int32
	var dL, dM, bq, av, aw, dN, br, bs, dO, dP, dQ, ax, bt, bu, dR, dS int32
	var dT, dU, dV, dW, dX, dY, o, dZ, d0, d1, L, d2, N, d3, bv, ay int32
	var az, d4, d5, d6, aA, d7, aB, d8, d9, ea, eb, ec, aC, ed, ee, ef int32
	var c, bw, t, eg, eh, ei, ej, ek, el, em, u, en, v, eo, O, P int32
	var Q, ep, bx, eq, by, er, es, et, bz, p, eu, ev, R, bA, ew, bB int32
	var ex, ey, ez, bC, eA, S, T, eB, bD, eC, eD, eE, U, V, eF, eG int32
	var eH, W, X, Y, eI, eJ, eK, eL, eM, eN, aD, eO, eP, eQ, eR, eS int32
	var w, x, y, z, eT, eU, eV, eW, eX, eY, Z, eZ, e0, e1 int32
	_, _, _ = cj, c1, dO
	A = 0
	bE = m.G1
	if bE == 2 {
		goto k
	}
	h = l0
	aa = A
	ab = A
	aE = A
l:
	bN = m.G1
	if bN == 2 {
		goto m
	}
	i = A
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	j = aE
p:
	bW = m.G1
	aG = 0
	if base.B2i32(bW == aG)|base.B2i32(i == aG) != 0 {
		goto q
	}
	e = ab
r:
	cx = m.G1
	if cx == 0 {
		goto s
	}
	D = aa
t:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	ao = D
v:
	dg = m.G1
	dh = m.G1
	if dh != 0 {
		goto w
	}
	H = base.B2i32(ao == 0)
x:
	if H != 0 {
		goto y
	}
	a9 = 1
z:
	if a9 != 0 {
		goto A
	}
	ay = h
	az = H
B:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
	aA = ay
D:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 4) != 0 {
		goto E
	}
F:
	eS = m.G1
	if eS == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = bJ
	aa = bM
	ab = bL
	aE = bK
	goto l
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = z
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = y
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	m.StepsLeft = b
	return 0
m:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	i = bT
	goto n
o:
	bV = m.G0
	aF = bV - 16
	m.G0 = aF
	j = aF
	goto p
q:
	ac = 0
	bX = m.G1
	if bX == 2 {
		goto H
	}
	aI = ac
	ad = ac
I:
	b4 = m.G1
	if b4 == 2 {
		goto J
	}
	ae = ac
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
	C = aI
M:
	cd = m.G1
	aJ = 0
	if base.B2i32(cd == aJ)|base.B2i32(ae == aJ) != 0 {
		goto N
	}
	d = C
O:
	cg = m.G1
	if cg == 0 {
		goto P
	}
	af = ad
Q:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ae == 1) != 0 {
		goto R
	}
S:
	cl = m.G1
	if cl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cw = m.G1
	if cw == 1 {
		w = h
		x = aa
		y = ab
		z = 0
		goto a
	}
	e = aP
	goto r
H:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = b2
	ad = b3
	goto I
j:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aN
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	aP = 0
	goto i
J:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ae = ca
	goto K
L:
	cc = *(*int32)(unsafe.Add(a, _consts[23]))
	C = cc
	goto M
N:
	m.StepsLeft = b - 1
	ce = Fn5602(m, C, 8, 40)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aL = C
		aM = ad
		aN = 0
		goto j
	}
	d = ce
	goto O
P:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ch | 16777216
	af = d + 16
	goto Q
R:
	m.StepsLeft = b - 1
	cj = Fn9367(m, af, 27749632, 0)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ck = m.G1
	if ck == aK {
		aL = d
		aM = af
		aN = aK
		goto j
	}
	goto S
T:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cm | 32768
	m.StepsLeft = b - 1
	Fn5608(m, d)
	a = m.M
	b = m.StepsLeft
	aP = d
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	D = j + 12
	goto t
u:
	q = 0
	cz = m.G1
	if cz == 2 {
		goto U
	}
	E = h
	ag = D
	aQ = q
	aR = q
	aS = q
	aT = q
V:
	cK = m.G1
	if cK == 2 {
		goto W
	}
	aU = q
X:
	cR = m.G1
	if cR == 0 {
		goto Y
	}
	aY = E
	aZ = aQ
	ah = aR
	a0 = aT
Z:
	F = aY
	ai = aZ
	a1 = aS
	aj = a0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto ab
	}
	f = ai
	ak = a1
ac:
	cV = m.G1
	if cV == 0 {
		goto ad
	}
	al = f
	am = ak
ae:
	c0 = m.G1
	a4 = 0
	if base.B2i32(c0 == a4)|base.B2i32(aU == a4) != 0 {
		goto af
	}
b:
	c3 = m.G1
	if c3 == 0 {
		goto ag
	}
ah:
	c5 = m.G1
	if c5 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = 1
	df = m.G1
	if df == a8 {
		w = h
		x = D
		y = e
		z = a8
		goto a
	}
	ao = G
	goto v
U:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 24
	cD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	E = cE
	ag = cF
	aQ = cG
	aR = cJ
	aS = cH
	aT = cI
	goto V
aj:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = a5
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ah
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	G = 0
	goto c
W:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aU = cQ
	goto X
Y:
	if E == 0 {
		goto ak
	}
	aV = E + 4
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	cS = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	if cS == 0 {
		goto al
	}
	aX = 0
	aY = aX
	aZ = aW
	ah = aV
	a0 = aX
	goto Z
ak:
	G = 0
	goto c
al:
	G = 1
	goto c
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	a2 = *(*int32)(unsafe.Add(a, uint32(cU+F)))
	f = a2
	ak = base.B2i32(a2 == 0)
	goto ac
ad:
	if ak != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cW = Fn9966(m, f)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cX = Fn8048(m, f)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if f&1 != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	cZ = Fn9954(m, f)
	a = m.M
	b = m.StepsLeft
	a3 = cZ
an:
	al = a3
	am = cY
	goto ae
am:
	a3 = f<<8 | 14
	goto an
af:
	a5 = 0
	m.StepsLeft = b - 1
	c1 = Fn5961(m, am, al, 5037, a5)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aj
	}
	goto b
ag:
	an = aj + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	c4 = base.B2i32(uint32(an) < uint32(a7))
	if uint32(an) < uint32(a7) {
		F = F + 4
		ai = a6
		a1 = c4
		aj = an
		goto aa
	}
	goto ah
ai:
	G = 1
	goto c
w:
	H = ao
	goto x
y:
	a9 = dg
	goto z
A:
	ap = h
	ba = H
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = m.G1
	if di == 0 {
		goto ap
	}
	r = ap
	I = ba
aq:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(i == 2) != 0 {
		goto ar
	}
	N = I
as:
	d3 = m.G1
	if N != 0 {
		goto at
	}
	bv = 1
au:
	if bv == 0 {
		ap = r
		ba = N
		goto ao
	}
	ay = r
	az = N
	goto B
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bb+86))))
	if dj&32 != 0 {
		goto av
	}
	bc = 0
aw:
	r = bc
	I = j + 12
	goto aq
av:
	dk = *(*int32)(unsafe.Add(a, uint32(bb+104)))
	bc = dk
	goto aw
ar:
	s = 0
	dm = m.G1
	if dm == 2 {
		goto ax
	}
	J = r
	aq = I
	bd = s
	be = s
	bf = s
	bg = s
ay:
	dx = m.G1
	if dx == 2 {
		goto az
	}
	bh = s
aA:
	dE = m.G1
	if dE == 0 {
		goto aB
	}
	bl = J
	bm = bd
	ar = be
	bn = bg
aC:
	K = bl
	as = bm
	bo = bf
	at = bn
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG == 0 {
		goto aE
	}
	g = as
	au = bo
aF:
	dI = m.G1
	if dI == 0 {
		goto aG
	}
	av = g
	aw = au
aH:
	dN = m.G1
	br = 0
	if base.B2i32(dN == br)|base.B2i32(bh == br) != 0 {
		goto aI
	}
d:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
aK:
	dS = m.G1
	if dS == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d2 = m.G1
	if d2 == 1 {
		w = r
		x = I
		y = e
		z = 2
		goto a
	}
	N = L
	goto as
ax:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 24
	dq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	ds = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	du = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = dr
	aq = ds
	bd = dt
	be = dw
	bf = du
	bg = dv
	goto ay
aM:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bs
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ar
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	L = 0
	goto e
az:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bh = dD
	goto aA
aB:
	if J == 0 {
		goto aN
	}
	bi = J + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	dF = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	if dF == 0 {
		goto aO
	}
	bk = 0
	bl = bk
	bm = bj
	ar = bi
	bn = bk
	goto aC
aN:
	L = 0
	goto e
aO:
	L = 1
	goto e
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(as+24)))
	bp = *(*int32)(unsafe.Add(a, uint32(dH+K)))
	g = bp
	au = base.B2i32(bp == 0)
	goto aF
aG:
	if au != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	dJ = Fn9966(m, g)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	dK = Fn8048(m, g)
	a = m.M
	b = m.StepsLeft
	if dK != 0 {
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if g&1 != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	dM = Fn9954(m, g)
	a = m.M
	b = m.StepsLeft
	bq = dM
aQ:
	av = bq
	aw = dL
	goto aH
aP:
	bq = g<<8 | 14
	goto aQ
aI:
	bs = 0
	m.StepsLeft = b - 1
	dO = Fn5961(m, aw, av, 5037, bs)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aM
	}
	goto d
aJ:
	ax = at + 1
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	dR = base.B2i32(uint32(ax) < uint32(bu))
	if uint32(ax) < uint32(bu) {
		K = K + 4
		as = bt
		bo = dR
		at = ax
		goto aD
	}
	goto aK
aL:
	L = 1
	goto e
at:
	bv = d3
	goto au
C:
	m.StepsLeft = b - 1
	d5 = Fn6001(m, e)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		w = ay
		x = az
		y = e
		z = 3
		goto a
	}
	aA = d5
	goto D
E:
	aB = 0
	d8 = m.G1
	if d8 == 2 {
		goto aR
	}
	c = e
	bw = aB
	t = aB
aS:
	eg = m.G1
	if eg == 2 {
		goto aT
	}
	u = aB
aU:
	en = m.G1
	if en != 0 {
		goto aV
	}
	v = base.B2i32(c == 0)
aW:
	eo = m.G1
	if eo == 0 {
		goto aX
	}
	P = v
	Q = t
aY:
	ep = m.G1
	if Q != 0 {
		goto aZ
	}
	bx = 1
a0:
	if bx != 0 {
		goto a1
	}
	p = P
a2:
	eu = m.G1
	ev = m.G1
	if ev != 0 {
		goto a3
	}
	R = base.B2i32(uint32(p) < 33554432)
a4:
	if R != 0 {
		goto a5
	}
	bA = 1
a6:
	if bA != 0 {
		goto a7
	}
a8:
	ez = m.G1
	if ez == 0 {
		goto a9
	}
	S = p
	T = R
ba:
	eB = m.G1
	if T != 0 {
		goto bb
	}
	bD = 1
bc:
	if bD != 0 {
		goto bd
	}
be:
	eE = m.G1
	if eE == 0 {
		goto f
	}
	U = S
	V = T
h:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(u == 3) != 0 {
		goto bf
	}
bg:
	eH = m.G1
	if eH == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eR = m.G1
	if eR == 1 {
		w = aA
		x = az
		y = e
		z = 4
		goto a
	}
	goto F
aR:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aC)))
	ee = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	c = ed
	bw = ee
	t = ef
	goto aS
g:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Y
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = X
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	goto f
aT:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	u = em
	goto aU
aV:
	v = bw
	goto aW
aX:
	if v != 0 {
		U = v
		V = t
		goto h
	}
	if c&3 != 0 {
		U = v
		V = t
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&2048 != 0 {
		U = O
		V = t
		goto h
	}
	P = O
	Q = base.B2i32(O&16415 != 16389)
	goto aY
aZ:
	bx = ep
	goto a0
a1:
	eq = m.G1
	by = 0
	if base.B2i32(eq == by)|base.B2i32(u == by) != 0 {
		goto bi
	}
bj:
	es = m.G1
	if es != 0 {
		goto bk
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = et
bl:
	p = bz
	goto a2
bi:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		W = P
		X = Q
		Y = 0
		goto g
	}
	goto bj
bk:
	bz = P
	goto bl
a3:
	R = Q
	goto a4
a5:
	bA = eu
	goto a6
a7:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(u == 1) != 0 {
		goto bm
	}
bn:
	ey = m.G1
	if ey == 0 {
		goto f
	}
	goto a8
bm:
	m.StepsLeft = b - 1
	Fn5944(m, c, 2895, 0)
	a = m.M
	b = m.StepsLeft
	bB = 1
	ex = m.G1
	if ex == bB {
		W = p
		X = R
		Y = bB
		goto g
	}
	goto bn
a9:
	if p&32768 != 0 {
		bC = c + 16
		m.StepsLeft = b - 1
		Fn9378(m, bC)
		a = m.M
		b = m.StepsLeft
		eA = *(*int32)(unsafe.Add(a, uint32(c)))
		S = bC
		T = base.B2i32(eA&-33521664 != 32768)
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p & 16809983
	goto f
bb:
	bD = eB
	goto bc
bd:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(u == 2) != 0 {
		goto bo
	}
bp:
	goto be
bo:
	m.StepsLeft = b - 1
	Fn9421(m, S)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		W = S
		X = T
		Y = 2
		goto g
	}
	goto bp
bf:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		W = U
		X = V
		Y = 3
		goto g
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = j + 16
	m.StepsLeft = b
	return aA
}
func Fn11234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, h, i, j int32
	var o, c, x, ae, af, ag, ah, ai, aj, ak, p, al, y, e, z, am int32
	var q, A, B, C, D, an, E, r, ao, f, k, ap, F, G, aq, ar int32
	var s, as, H, t, at, I, au, av, aw, ax, ay, J, az, aA, u, K int32
	var aB, aC, aD, aE, aF, aG, aH, L, aI, aJ, l, aK, v, w, aL, N int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, O, aU, aV, aW, P, aX, aY, Q int32
	var R, S, aZ, a0, a1, a2, a3, a4, g, a5, a6, a7 int32
	n = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	h = l0
	i = l1
	j = l2
	o = l3
	c = l4
	x = n
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	p = n
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	e = x
	z = n
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	k = e
k:
	ap = m.G1
	F = 0
	if base.B2i32(ap == F)|base.B2i32(p == F) != 0 {
		goto l
	}
	s = h
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	H = s
	t = k
o:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 24
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = Y
	i = Z
	j = aa
	o = ab
	c = ac
	x = ad
	goto e
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = S
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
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
	p = ak
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(j+16)))
	e = y
	z = base.B2i32(y <= 0)
	goto i
j:
	if z != 0 {
		goto c
	}
	if 1073741824 <= uint32(e) {
		H = h
		t = e
		goto o
	}
	q = e << 2
	if q == 0 {
		goto c
	}
	A = 4
	B = *(*int32)(unsafe.Add(a, uint32(i+A)))
	base.MemoryCopy(m, B-q-A, (0-e)<<2+B, q)
c:
	C = 4
	D = i + C
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = an - C
	E = c & 3
	switch E - 1 {
	case 0:
		goto s
	default:
	case 2:
		f = 4982
		goto a
	}
	if c&255 != 14 {
		goto t
	}
u:
	f = 4985
a:
	k = f
	goto k
s:
	f = 4983
	goto a
t:
	r = 4984
	if c == 0 {
		f = r
		goto a
	}
	if E != 0 {
		f = r
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 != 20 {
		f = r
		goto a
	}
	goto u
l:
	G = 0
	m.StepsLeft = b - 1
	aq = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, h, i, j, o, G, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		Q = h
		R = k
		S = G
		goto b
	}
	s = aq
	goto m
n:
	m.StepsLeft = b
	return s
p:
	I = 0
	au = m.G1
	if au == 2 {
		goto v
	}
	u = 4
	K = I
w:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	L = I
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	v = u
	w = K
A:
	aL = m.G1
	N = 0
	if base.B2i32(aL == N)|base.B2i32(L == N) != 0 {
		goto B
	}
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
E:
	P = 1
	aX = m.G1
	if aX == P {
		Q = H
		R = t
		S = P
		goto b
	}
	goto q
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	u = az
	K = aA
	goto w
F:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	goto E
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	L = aH
	goto y
z:
	aJ = m.G0
	l = aJ - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aK
	w = l
	goto A
B:
	m.StepsLeft = b - 1
	Fn5036(m, v, 25349837, w)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, h, F, b, k, l, n, o, p, q, r, ap, aq, ar, as, at int32
	var au, av, s, aw, ax, i, ay, az, t, u, G, H, I, aA, J, K int32
	var aB, j, v, aC, L, N, aD, aE, g, w, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, x, y, z, A, B, C, D, E, aO, aP, O, aQ, P int32
	var aR, Q, R, S, T, U, V, W, X, Y, Z, aS, aT, aU, aV, aW int32
	var aX, e, aY, aZ, a0 int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	h = l0
	F = l1
	b = l2
	k = l3
	l = f
	n = f
	o = f
	p = f
	q = f
	r = f
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	s = f
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	i = F
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	j = h
	v = i
j:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(s == L) != 0 {
		goto k
	}
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	g = j
	w = v
a:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	x = w
	y = b
	z = l
	A = n
	B = o
	C = p
	D = q
	E = r
o:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	P = g
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 40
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
	ao = *(*int32)(unsafe.Add(a, uint32(d)+36))
	h = af
	F = ag
	b = ah
	k = ai
	l = ao
	n = aj
	o = ak
	p = al
	q = am
	r = an
	goto d
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = Z
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 40
	m.StepsLeft = c
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	s = av
	goto f
g:
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	i = ax
	goto h
i:
	if i != 0 {
		g = h
		w = i
		goto a
	}
	az = m.G0
	t = 16
	u = az - t
	m.G0 = u
	m.StepsLeft = c - 1
	G = Fn11093(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G+28)))
	I = *(*int32)(unsafe.Add(a, uint32(H+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(H+t)))
	J = *(*int32)(unsafe.Add(a, uint32(aA+32)))
	m.G0 = u + t
	K = base.B2i32(J == I)
	if J == I {
		g = h
		w = K
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[65]))
	j = aB
	v = K
	goto j
k:
	N = 0
	m.StepsLeft = c - 1
	Fn5036(m, j, 25209633, N)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		Q = j
		R = v
		S = b
		T = l
		U = n
		V = o
		W = p
		X = q
		Y = r
		Z = N
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aN = *(*int32)(unsafe.Add(a, uint32(b+28)))
	x = aG
	y = aN
	z = aM
	A = aH
	B = aI
	C = aJ
	D = aK
	E = aL
	goto o
p:
	m.StepsLeft = c - 1
	aP = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, x, A, B, C, D, E, z, y)
	a = m.M
	c = m.StepsLeft
	O = 1
	aQ = m.G1
	if aQ == O {
		Q = g
		R = x
		S = y
		T = z
		U = A
		V = B
		W = C
		X = D
		Y = E
		Z = O
		goto b
	}
	P = aP
	goto q
r:
	m.StepsLeft = c
	return P
}
func Fn11362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, H, I, J, K, L, b, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, g, u, c, h, v, w, x, y, z, A, B, C int32
	var D, aa, ab, ac, ad, ae, af, ag, E, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, i, j, k, l, n, o, p, q, r, s, t int32
	var at, F, au, av, G, aw, ax, ay, az, aA, aB, aC, d, aD, aE, aF int32
	e = 0
	H = m.G1
	if H == 2 {
		goto a
	}
	g = l0
	u = l1
	c = l2
	h = l3
	v = e
	w = e
	x = e
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
b:
	aa = m.G1
	if aa == 2 {
		goto c
	}
	E = e
d:
	ah = m.G1
	if ah == 0 {
		goto e
	}
	i = u
	j = c
	k = v
	l = w
	n = x
	o = y
	p = z
	q = A
	r = B
	s = C
	t = D
f:
	at = m.G1
	F = 0
	if base.B2i32(at == F)|base.B2i32(E == F) != 0 {
		goto g
	}
	G = g
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 52
	L = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = N
	u = O
	c = P
	h = Q
	v = Z
	w = R
	x = S
	y = T
	z = U
	A = V
	B = W
	C = X
	D = Y
	goto b
j:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = k
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 52
	m.StepsLeft = f
	return 0
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	E = ag
	goto d
e:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	al = *(*int32)(unsafe.Add(a, uint32(c+12)))
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+36)))
	as = *(*int32)(unsafe.Add(a, uint32(c+40)))
	i = ai
	j = as
	k = ar
	l = aj
	n = ak
	o = al
	p = am
	q = an
	r = ao
	s = ap
	t = aq
	goto f
g:
	m.StepsLeft = f - 1
	au = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, k, j)
	a = m.M
	f = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto j
	}
	G = au
	goto h
i:
	m.StepsLeft = f
	return G
}
func Fn11522(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, A int32
	var B, X, Y, Z, aa, ab, ac, ad, l, ae, af, C, d, h, ag, ah int32
	var D, E, F, i, n, ai, t, G, aj, H, ak, al, am, I, an, J int32
	var ao, o, p, ap, aq, K, ar, u, as, at, v, L, j, q, r, au int32
	var av, aw, w, x, y, z, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	A = e
	B = e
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
	d = A
	h = B
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	F = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	H = 0
	if base.B2i32(aj == H)|base.B2i32(l == H) != 0 {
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
	o = c
	p = n
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = S
	s = T
	g = W
	A = U
	B = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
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
	C = af - 16
	m.G0 = C
	d = base.B2i32(c == 0)
	h = C
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	F = E
	i = D
	n = E
	goto j
k:
	t = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27872644 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if G != 0 {
		t = G
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, n, 27872644)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		w = c
		x = i
		y = n
		z = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if i&1 != 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	o = h + 12
	p = ao
	goto r
z:
	J = I
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn9383(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	K = 1
	ar = m.G1
	if ar == K {
		w = o
		x = i
		y = p
		z = K
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if u != 0 {
		goto B
	}
	v = 10
C:
	if v == 10 {
		goto D
	}
	L = v
E:
	m.StepsLeft = b
	return L
B:
	v = at
	goto C
D:
	L = 2
	goto E
v:
	m.StepsLeft = b - 1
	Fn5077(m, j, 25223301)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		w = j
		x = q
		y = r
		z = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11524(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, z int32
	var A, X, Y, Z, aa, ab, ac, ad, l, ae, af, B, d, h, ag, ah int32
	var C, D, E, i, n, ai, t, F, aj, G, ak, al, am, H, an, I int32
	var ao, o, p, ap, aq, J, ar, u, as, at, K, L, j, q, r, au int32
	var av, aw, v, w, x, y, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	z = e
	A = e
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
	d = z
	h = A
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	E = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	G = 0
	if base.B2i32(aj == G)|base.B2i32(l == G) != 0 {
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
	o = c
	p = n
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = S
	s = T
	g = W
	z = U
	A = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = y
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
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
	B = af - 16
	m.G0 = B
	d = base.B2i32(c == 0)
	h = B
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	i = C
	n = D
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27872644 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, n, 27872644)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		v = c
		w = i
		x = n
		y = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if i&1 != 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	I = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	o = h + 12
	p = ao
	goto r
z:
	I = H
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn9383(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		v = o
		w = i
		x = p
		y = J
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if at != 10 {
		goto B
	}
	K = 0
C:
	if u != 0 {
		goto D
	}
	L = 0
E:
	m.StepsLeft = b
	return L
B:
	K = 6
	goto C
D:
	L = K
	goto E
v:
	m.StepsLeft = b - 1
	Fn5077(m, j, 25223301)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = j
		w = q
		x = r
		y = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11534(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, A int32
	var B, X, Y, Z, aa, ab, ac, ad, l, ae, af, C, d, h, ag, ah int32
	var D, E, F, i, n, ai, t, G, aj, H, ak, al, am, I, an, J int32
	var ao, o, p, ap, aq, K, ar, u, as, at, v, L, j, q, r, au int32
	var av, aw, w, x, y, z, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	A = e
	B = e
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
	d = A
	h = B
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	F = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	H = 0
	if base.B2i32(aj == H)|base.B2i32(l == H) != 0 {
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
	o = c
	p = n
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = S
	s = T
	g = W
	A = U
	B = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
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
	C = af - 16
	m.G0 = C
	d = base.B2i32(c == 0)
	h = C
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	F = E
	i = D
	n = E
	goto j
k:
	t = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27872716 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if G != 0 {
		t = G
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, n, 27872716)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		w = c
		x = i
		y = n
		z = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if i&1 != 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	o = h + 12
	p = ao
	goto r
z:
	J = I
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn9383(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	K = 1
	ar = m.G1
	if ar == K {
		w = o
		x = i
		y = p
		z = K
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if u != 0 {
		goto B
	}
	v = 10
C:
	if v == 10 {
		goto D
	}
	L = v
E:
	m.StepsLeft = b
	return L
B:
	v = at
	goto C
D:
	L = 2
	goto E
v:
	m.StepsLeft = b - 1
	Fn5077(m, j, 25223210)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		w = j
		x = q
		y = r
		z = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11537(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, z int32
	var A, X, Y, Z, aa, ab, ac, ad, l, ae, af, B, d, h, ag, ah int32
	var C, D, E, i, n, ai, t, F, aj, G, ak, al, am, H, an, I int32
	var ao, o, p, ap, aq, J, ar, u, as, at, K, L, j, q, r, au int32
	var av, aw, v, w, x, y, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	z = e
	A = e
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
	d = z
	h = A
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	E = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	G = 0
	if base.B2i32(aj == G)|base.B2i32(l == G) != 0 {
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
	o = c
	p = n
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = S
	s = T
	g = W
	z = U
	A = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = y
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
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
	B = af - 16
	m.G0 = B
	d = base.B2i32(c == 0)
	h = B
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	i = C
	n = D
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27872716 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, n, 27872716)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		v = c
		w = i
		x = n
		y = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if i&1 != 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	I = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	o = h + 12
	p = ao
	goto r
z:
	I = H
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn9383(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		v = o
		w = i
		x = p
		y = J
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if at != 10 {
		goto B
	}
	K = 0
C:
	if u != 0 {
		goto D
	}
	L = 0
E:
	m.StepsLeft = b
	return L
B:
	K = 6
	goto C
D:
	L = K
	goto E
v:
	m.StepsLeft = b - 1
	Fn5077(m, j, 25223210)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = j
		w = q
		x = r
		y = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar int64
	i = 0
	B = m.G1
	if B == 2 {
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
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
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
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 44) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 44
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn11565(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 28
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar int64
	i = 0
	B = m.G1
	if B == 2 {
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
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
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
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 44) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 44
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn11565(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 34
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar int64
	i = 0
	B = m.G1
	if B == 2 {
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
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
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
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 44) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 44
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn11565(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 61
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar int64
	i = 0
	B = m.G1
	if B == 2 {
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
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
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
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 44) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 44
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn11565(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 76
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar int64
	i = 0
	B = m.G1
	if B == 2 {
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
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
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
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 44) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 44
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn11565(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 78
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar int64
	i = 0
	B = m.G1
	if B == 2 {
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
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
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
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 44) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 44
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn11565(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 94
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar int64
	i = 0
	B = m.G1
	if B == 2 {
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
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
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
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 44) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 44
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn11565(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 96
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar int64
	i = 0
	B = m.G1
	if B == 2 {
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
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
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
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 44) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 44
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn11565(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 99
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11902(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var e, l, f, w, P, n, c, o, x, y, g, d, h, z, A, Q int32
	var B, C, p, D, q, E, F, G, H, R, i, j, r, I, s, J int32
	var K int32
	var S, T, t, L, U, V, W, u, N, X, Y, Z, v, O, aa, ab int64
	var k int64
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) < uint32(l) {
		goto c
	}
	c = l
	o = f
d:
	if c == 0 {
		goto a
	}
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	if c != 1 {
		goto e
	}
	E = e
	F = e
f:
	G = F << 2
	H = g + G
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(G+y))))
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	v = Y + (Z + base.I64_extend_i32_u(E))
	R = base.B2i32(999999999 < uint64(v))
	if 999999999 < uint64(v) {
		goto g
	}
	O = 0
h:
	aa = O + v
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(aa)
	i = R
i:
	if uint32(o) <= uint32(c) {
		s = i
		goto b
	}
	if i == 0 {
		s = i
		goto b
	}
	j = g + c<<2
	r = c + 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	k = ab + 1
	if k != 1000000000 {
		goto k
	}
	I = 0
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if k != 1000000000 {
		goto m
	}
	if uint32(r) < uint32(o) {
		j = j + 4
		r = r + 1
		goto j
	}
m:
	s = base.B2i32(k == 1000000000)
b:
	if s == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + K
	*(*int32)(unsafe.Add(a, uint32(g+J<<2))) = K
a:
	m.StepsLeft = b
	return
c:
	w = (l - f) << 2
	if w != 0 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	c = n
	o = n
	goto d
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	base.MemoryFill(m, P+f<<2, int32(0), w)
	goto o
e:
	d = g
	h = y
	z = e
	A = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	t = S + (T + base.I64_extend_i32_u(z))
	Q = base.B2i32(999999999 < uint64(t))
	if 999999999 < uint64(t) {
		goto q
	}
	L = 0
r:
	U = L + t
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(U)
	B = 4
	C = d + B
	V = int64(*(*uint32)(unsafe.Add(a, uint32(h+B))))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	u = V + (W + base.I64_extend_i32_u(Q))
	p = base.B2i32(999999999 < uint64(u))
	if 999999999 < uint64(u) {
		goto s
	}
	N = 0
t:
	X = N + u
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(X)
	D = 8
	q = A + 2
	if c&-2 != q {
		d = d + D
		h = h + D
		z = p
		A = q
		goto p
	}
	if c&1 == 0 {
		i = p
		goto i
	}
	E = p
	F = q
	goto f
q:
	L = 3294967296
	goto r
s:
	N = 3294967296
	goto t
g:
	O = 3294967296
	goto h
k:
	I = base.I32_wrap_i64(k)
	goto l
}
func Fn12002(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, al, am, an, ao, ap, k, aq, ar, as, at, au, d, g, K, L int32
	var w, av, aw, ax, ay, az, aA, aB, o, aC, aD, N, aE, c, p, aF int32
	var O, aG, P, Q, aH, aI, aJ, aK, aL, aM, aN, R, aO, aP, aQ, aR int32
	var aS, aT, aU, S, aV, aW, h, x, aX, T, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, U, a6, a7, a8, a9, ba, bb, bc, bd, V, be, W, X, y int32
	var Y, bf, bg, q, r, s, bh, bi, Z, bj, t, bk, bl, aa, z, bm int32
	var bn, bo, bp, bq, i, br, bs, bt, bu, bv, bw, u, A, B, C, D int32
	var ab, bx, by, bz, bA, bB, bC, bD, ac, bE, ad, e, ae, bF, bG, E int32
	var af, ag, v, bH, ah, bI, bJ, ai, f, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, j, bS, bT, bU, aj, bV, ak, bW, F, G, H, I, J, bX, bY int32
	var bZ, b0, b1, b2, l, b3, b4, b5 int32
	var b6, b7 int64
	_ = aY
	n = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	d = l0
	g = l1
	K = n
	L = n
	w = n
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	o = n
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	c = K
	p = L
i:
	aF = m.G1
	if p != 0 {
		goto j
	}
	O = 1
k:
	if O != 0 {
		goto l
	}
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	q = g
	r = p
	s = w
o:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	t = d
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
s:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
	ak = t
u:
	bW = m.G1
	if bW == 0 {
		goto v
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
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = aq
	g = au
	K = ar
	L = as
	w = at
	goto e
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = J
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	m.StepsLeft = b
	return 0
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	o = aB
	goto g
h:
	aD = m.G0
	N = aD - 32
	m.G0 = N
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	c = N
	p = base.B2i32(aE == 60)
	goto i
j:
	O = aF
	goto k
l:
	aG = m.G1
	P = 0
	if base.B2i32(aG == P)|base.B2i32(o == P) != 0 {
		goto w
	}
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	goto m
w:
	Q = 0
	aH = m.G1
	if aH == 2 {
		goto z
	}
	R = Q
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	S = Q
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	x = R
E:
	aX = m.G1
	T = 0
	if base.B2i32(aX == T)|base.B2i32(S == T) != 0 {
		goto F
	}
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
I:
	bb = m.G1
	if bb == 1 {
		F = d
		G = g
		H = p
		I = w
		J = 0
		goto a
	}
	goto x
z:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = aN
	goto A
J:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + U
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = x
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + U
	goto I
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	S = aU
	goto C
D:
	aW = m.G0
	h = aW - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 4229
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25258790
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(h))) = 25303544
	x = h
	goto E
F:
	m.StepsLeft = b - 1
	aY = Fn12631(m, 28475104, 25402088, x)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto J
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn12484(m)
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
	V = d + 28
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	W = 1
	X = be + W
	*(*int32)(unsafe.Add(a, uint32(V))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 59
	y = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Y = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y - y
	bf = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y - bf
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y - W
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bg
	r = c + 12
	s = X
	goto o
p:
	m.StepsLeft = b - 1
	bi = Fn12001(m, d, r)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bj = m.G1
	if bj == Z {
		F = d
		G = q
		H = r
		I = s
		J = Z
		goto a
	}
	t = bi
	goto q
r:
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = b6
	goto s
t:
	aa = 2
	z = 0
	bm = m.G1
	if bm == aa {
		goto K
	}
	u = q
	A = s
	B = aa
	C = c
	D = t
	ab = z
L:
	bx = m.G1
	if bx == 2 {
		goto M
	}
	ac = z
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	e = ab
	ae = z
P:
	bF = m.G1
	if bF == 0 {
		goto Q
	}
R:
	bH = m.G1
	ah = 0
	if base.B2i32(bH == ah)|base.B2i32(ac == ah) != 0 {
		goto S
	}
	ai = e
T:
	f = ai
U:
	bK = m.G1
	if bK == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bV = m.G1
	if bV == 1 {
		F = t
		G = q
		H = r
		I = s
		J = 2
		goto a
	}
	ak = aj
	goto u
K:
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
	u = br
	A = bw
	B = bs
	C = bt
	D = bu
	ab = bv
	goto L
W:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	aj = 0
	goto b
M:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ac = bD
	goto N
O:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	e = ad
	ae = base.B2i32(ad == 0)
	goto P
Q:
	if ae != 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	E = *(*int32)(unsafe.Add(a, uint32(e+8)))
	af = bG - E
	ag = e + E
	v = (-12 - ag) & 3
	if uint32(af) < uint32(v) {
		goto c
	}
	if !(uint32(af-v) < 20) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = v + E + 20
		f = v + (ag + 12)
		goto U
	}
c:
	goto R
S:
	m.StepsLeft = b - 1
	bI = Fn11565(m, u, 20, 4)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto W
	}
	ai = bI
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(B)
	bL = 69
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bL)
	b7 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b7
	aj = f
	goto b
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return ak
}
func Fn12142(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.StepsLeft
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	a := m.M
	var e, ak, al, am, an, ao, b, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, l, h, J, K, L, N, O, P, Q, R, az, aA, aB, aC, aD int32
	var aE, aF, S, aG, aH, T, i, U, V, aI, W, aJ, X, aK, aL, aM int32
	var Y, Z, r, n, s, t, u, v, w, x, y, z, aN, aa, A, aO int32
	var aP, aQ, aR, aS, f, aT, aU, aV, aW, aX, aY, aZ, a0, a1, o, B int32
	var C, D, E, F, G, H, ab, a2, a3, a4, a5, a6, a7, a8, ac, a9 int32
	var ad, j, ae, ba, bb, I, af, ag, p, bc, ah, bd, be, ai, c, bf int32
	var bg, bh, bi, bj, bk, bl, bm, g, bn, bo, bp, aj, bq, q, br, bs int32
	var bt, bu, bv, bw, bx, by, d, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI int64
	e = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	l = l0
	h = l1
	J = e
	K = e
	L = e
	N = e
	O = e
	P = e
	Q = e
	R = e
d:
	az = m.G1
	if az == 2 {
		goto e
	}
	S = e
f:
	aG = m.G1
	if aG == 0 {
		goto g
	}
	r = l
	n = h
	s = J
	t = K
	u = L
	v = N
	w = O
	x = P
	y = Q
	z = R
h:
	aN = m.G1
	aa = 0
	if base.B2i32(aN == aa)|base.B2i32(S == aa) != 0 {
		goto i
	}
	q = n
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 40
	ao = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ap
	h = aq
	J = ay
	K = ar
	L = as
	N = at
	O = au
	P = av
	Q = aw
	R = ax
	goto d
l:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 40
	m.StepsLeft = k
	return 0
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	S = aF
	goto f
g:
	aH = m.G0
	T = 32
	i = aH - T
	m.G0 = i
	U = 28
	V = l + U
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aI + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	aJ = *(*int32)(unsafe.Add(a, uint32(h+U)))
	X = 16
	aK = *(*int32)(unsafe.Add(a, uint32(h+X)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = 8
	Z = h + Y
	bC = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(h+20)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(h+T)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bE
	r = aM
	n = i + 24
	s = i + Y
	t = i
	u = Z
	v = W
	w = aJ
	x = aK
	y = aL
	z = i + X
	goto h
i:
	A = 0
	aO = m.G1
	if aO == 2 {
		goto m
	}
	o = r
	B = v
	C = y
	D = n
	E = x
	F = z
	G = w
	H = s
	ab = A
n:
	a2 = m.G1
	if a2 == 2 {
		goto o
	}
	ac = A
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	j = ab
	ae = A
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
t:
	bc = m.G1
	ah = 0
	if base.B2i32(bc == ah)|base.B2i32(ac == ah) != 0 {
		goto u
	}
	ai = j
v:
	c = ai
w:
	bf = m.G1
	if bf == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bq = m.G1
	if bq == 1 {
		goto l
	}
	q = aj
	goto j
m:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = aT
	B = a1
	C = aU
	D = aV
	E = aW
	F = aX
	G = aY
	H = aZ
	ab = a0
	goto n
y:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 36
	aj = 0
	goto a
o:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ac = a8
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	j = ad
	ae = base.B2i32(ad == 0)
	goto r
s:
	if ae != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	I = *(*int32)(unsafe.Add(a, uint32(j+8)))
	af = bb - I
	ag = j + I
	p = (-12 - ag) & 3
	if uint32(af) < uint32(p) {
		goto b
	}
	if !(uint32(af-p) < 40) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = p + I + 40
		c = p + (ag + 12)
		goto w
	}
b:
	goto t
u:
	m.StepsLeft = k - 1
	bd = Fn11565(m, o, 40, 4)
	a = m.M
	k = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto y
	}
	ai = bd
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(C)
	bg = 22
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bg)
	bF = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bH
	aj = c
	goto a
k:
	bs = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if bs == 0 {
		goto z
	}
A:
	m.G0 = t + 32
	m.StepsLeft = k
	return q
z:
	bI = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(q+20))) = bI
	goto A
}
func Fn12186(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, H, I, J, K, L, g, N, O, P, Q, h, c, i, A, R int32
	var S, T, U, V, W, X, e, Y, j, Z, B, C, aa, k, y, ab int32
	var D, ac, ad, l, E, ae, n, af, o, ag, F, ah, ai, d, aj, G int32
	var ak, f, p, al, am, q, an, ao, ap, r, aq, z, ar, as, at, au int32
	var s, t, u, v, av, aw, ax, ay, az, aA, w, aB, aC, aD int32
	_ = as
	x = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	h = l0
	c = l1
	i = x
	A = x
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	e = x
f:
	Y = m.G1
	if Y != 0 {
		goto g
	}
	j = base.B2i32(1114111 < uint32(c))
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	k = h
	y = j
j:
	ab = m.G1
	D = 0
	if base.B2i32(ab == D)|base.B2i32(e == D) != 0 {
		goto k
	}
l:
	ad = m.G1
	if ad == 0 {
		goto m
	}
	l = k
	E = y
n:
	ae = m.G1
	if ae != 0 {
		goto o
	}
	n = base.B2i32(127 < uint32(c))
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	o = l
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	d = o
v:
	aj = m.G1
	if aj == 0 {
		goto w
	}
	f = i
	p = n
x:
	al = m.G1
	if al == 0 {
		goto y
	}
	q = d
z:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	ap = m.G1
	if ap == 0 {
		goto C
	}
	r = q
b:
	aq = m.G1
	if aq != 0 {
		goto D
	}
	z = r + 20
E:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	au = m.G1
	if au == 0 {
		goto H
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
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = N
	c = O
	i = Q
	A = P
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = v
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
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
	e = X
	goto f
g:
	j = A
	goto h
i:
	if j == 0 {
		goto I
	}
	C = j
J:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	k = aa
	y = C
	goto j
I:
	B = base.B2i32(c&-2048 != 55296)
	if c&-2048 != 55296 {
		l = h
		E = B
		goto n
	}
	C = B
	goto J
k:
	m.StepsLeft = b - 1
	Fn12172(m, k, 251)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		s = k
		t = i
		u = y
		v = 0
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return 0
o:
	n = E
	goto p
q:
	if n != 0 {
		d = l
		goto v
	}
	o = l + 20
	goto r
s:
	m.StepsLeft = b - 1
	Fn11580(m, o, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	ah = m.G1
	if ah == F {
		s = o
		t = i
		u = n
		v = F
		goto a
	}
	goto t
u:
	m.StepsLeft = b
	return 1
w:
	G = d + 12
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	f = ak
	p = G
	goto x
y:
	if f == 0 {
		goto K
	}
	if f == 27879584 {
		r = d
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	q = am
	goto z
K:
	*(*int32)(unsafe.Add(a, uint32(p))) = 27879584
	r = d
	goto b
A:
	m.StepsLeft = b - 1
	Fn12172(m, q, 257)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		s = q
		t = f
		u = p
		v = 2
		goto a
	}
	goto B
C:
	m.StepsLeft = b
	return 0
D:
	z = r
	goto E
F:
	m.StepsLeft = b - 1
	as = Fn11590(m, z, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		s = z
		t = f
		u = p
		v = 3
		goto a
	}
	goto G
H:
	m.StepsLeft = b
	return 1
}
func Fn12284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, R, S, T, U, V, d, W, X, Y, Z, aa, ab, f, n, g int32
	var x, y, z, ac, ad, ae, af, ag, ah, ai, o, aj, ak, A, al, h int32
	var q, i, am, B, an, C, ao, ap, r, aq, j, ar, as, s, at, au int32
	var t, av, D, aw, ax, ay, az, aA, aB, aC, c, aD, aE, aF, aG, aH int32
	var aI, aJ, E, aK, F, aL, aM, aN, G, aO, aP, H, I, aQ, aR, aS int32
	var aT, aU, aV, J, aW, aX, aY, aZ, a0, K, a1, k, a2, L, a3, a4 int32
	var N, O, P, p, a5, Q, u, v, w, a6, a7, a8, a9, ba, bb, e int32
	var bc, bd, be int32
	l = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	f = l0
	n = l1
	g = l2
	x = l
	y = l
	z = l
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	o = l
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	h = x
	q = y
	i = z
i:
	am = m.G1
	if h != 0 {
		goto j
	}
	B = 1
k:
	if B != 0 {
		goto l
	}
	j = h
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
o:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	t = g
q:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(o == 2) != 0 {
		goto r
	}
	k = j
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = W
	n = ab
	g = X
	x = Y
	y = Z
	z = aa
	goto e
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = w
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 24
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
	o = ai
	goto g
h:
	ak = m.G0
	A = ak - 16
	m.G0 = A
	al = *(*int32)(unsafe.Add(a, _consts[66]))
	h = al
	q = 0
	i = A
	goto i
j:
	B = am
	goto k
l:
	an = m.G1
	C = 0
	if base.B2i32(an == C)|base.B2i32(o == C) != 0 {
		goto u
	}
	r = h
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
x:
	j = r
	goto m
u:
	m.StepsLeft = b - 1
	ao = Fn9946(m, 25190849, 4)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		u = g
		v = h
		w = 0
		goto a
	}
	r = ao
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[66])) = r
	goto x
n:
	*(*int32)(unsafe.Add(a, uint32(i))) = n<<1 - 11
	goto o
p:
	s = 1
	m.StepsLeft = b - 1
	at = Fn10834(m, g, j, s, i)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == s {
		u = g
		v = j
		w = s
		goto a
	}
	t = at
	goto q
r:
	D = 0
	aw = m.G1
	if aw == 2 {
		goto y
	}
	c = t
z:
	aD = m.G1
	if aD == 2 {
		goto A
	}
	E = D
B:
	aK = m.G1
	if aK != 0 {
		goto C
	}
	F = base.B2i32(c == 0)
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
F:
	aN = m.G1
	G = 0
	if base.B2i32(aN == G)|base.B2i32(E == G) != 0 {
		goto G
	}
	H = c
H:
	I = H
I:
	aQ = m.G1
	if aQ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a1 = m.G1
	if a1 == 1 {
		u = t
		v = j
		w = 2
		goto a
	}
	k = K
	goto s
y:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	c = aC
	goto z
K:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + J
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = c
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + J
	K = 0
	goto b
A:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	E = aJ
	goto B
C:
	F = D
	goto D
E:
	if F != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&31 == 5 {
		I = c
		goto I
	}
c:
	goto F
G:
	m.StepsLeft = b - 1
	aO = Fn7625(m, c, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto K
	}
	H = aO
	goto H
J:
	K = I
	goto b
t:
	if k != 2 {
		goto L
	}
	Q = q
M:
	m.G0 = i + 16
	m.StepsLeft = b
	return Q
L:
	L = k + 16
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if a3&32 != 0 {
		goto N
	}
	N = L
O:
	O = n - 1
	P = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if uint32(P) < uint32(O) {
		goto P
	}
	p = O
Q:
	if p != 0 {
		goto R
	}
S:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(a5)
	Q = f
	goto M
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = a4
	goto O
P:
	p = P
	goto Q
R:
	base.MemoryCopy(m, f, N, p)
	goto S
}
func Fn12641(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a7, a8, a9, ba, bb, n, bc, bd, be, bf, bg, c, ai, aj, ak int32
	var al, bh, bi, bj, bk, bl, bm, bn, h, bo, am, an, ao, ap, aq, bp int32
	var bq, br, bs, bt, o, d, G, H, bu, bv, bw, x, bx, y, by, ar int32
	var z, bz, I, i, as, at, au, av, J, aw, ax, ay, K, az, aA, bA int32
	var p, aB, j, bB, aC, aD, bC, bD, L, bE, aE, bF, bG, bH, bI, bJ int32
	var N, bK, bL, bM, q, e, aF, bN, bO, bP, bQ, bR, bS, bT, aG, bU int32
	var O, bV, P, bW, Q, bX, aH, bY, bZ, aI, b0, b1, b2, b3, b4, b5 int32
	var b6, R, b7, b8, b9, S, aJ, ca, T, cb, aK, cc, cd, ce, cf, cg int32
	var U, ch, ci, cj, r, f, aL, ck, cl, cm, cn, co, cp, cq, aM, cr int32
	var V, cs, W, ct, X, cu, aN, cv, cw, aO, cx, cy, cz, cA, cB, cC int32
	var cD, Y, cE, cF, cG, Z, cH, aP, aa, A, cI, cJ, B, cK, C, cL int32
	var aQ, D, cM, ab, k, aR, aS, aT, aU, ac, aV, aW, aX, ad, aY, aZ int32
	var cN, s, a0, E, cO, a1, cP, cQ, cR, a2, cS, cT, cU, cV, cW, ae int32
	var cX, cY, cZ, F, g, a3, c0, c1, c2, c3, c4, c5, c6, a4, c7, a5 int32
	var c8, af, c9, ag, da, a6, db, dc, dd, de, df, dg, dh, di, dj, ah int32
	var dk, dl, dm, dn, do, t, u, v, dp, dq, dr, ds, dt, du, w, dv int32
	var dw, dx int32
	_, _ = cP, db
	l = 0
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	c = l0
	ai = l
	aj = l
	ak = l
	al = l
k:
	bh = m.G1
	if bh == 2 {
		goto l
	}
	h = l
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	o = ai
	d = aj
	G = ak
	H = al
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	j = o
q:
	bB = m.G1
	aC = 0
	if base.B2i32(bB == aC)|base.B2i32(h == aC) != 0 {
		goto r
	}
	L = c
s:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	T = L
u:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	aP = T
w:
	aa = aP
	A = j
i:
	cI = m.G1
	if cI == 0 {
		goto x
	}
	E = aa
y:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 4) != 0 {
		goto B
	}
C:
	do = m.G1
	if do == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bc
	ai = bg
	aj = bd
	ak = be
	al = bf
	goto k
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = v
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(w))) = t
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = H
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	m.StepsLeft = b
	return
l:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	h = bn
	goto m
n:
	am = *(*int32)(unsafe.Add(a, _consts[29]))
	an = *(*int32)(unsafe.Add(a, _consts[67]))
	if an == 0 {
		goto F
	}
	ap = an
G:
	if uint32(am) <= 76 {
		goto H
	}
	aq = 0
I:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[68]))))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	br = Fn12560(m, bp+28445920, bq)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, _consts[69]))
	bt = *(*int32)(unsafe.Add(a, _consts[70]))
	o = base.B2i32(c == 0)
	d = br
	G = bs
	H = bt
	goto o
F:
	ao = 28745412
	*(*int32)(unsafe.Add(a, _consts[67])) = ao
	ap = ao
	goto G
H:
	aq = am
	goto I
p:
	if o != 0 {
		aa = c
		A = o
		goto i
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bv == 0 {
		aa = c
		A = o
		goto i
	}
	if c&3 == 0 {
		i = c
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bw == 0 {
		goto J
	}
	x = c + 1
	if x&3 == 0 {
		i = x
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bx == 0 {
		p = x
		goto c
	}
	y = c + 2
	if y&3 == 0 {
		i = y
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if by == 0 {
		p = y
		goto c
	}
	ar = 3
	z = c + ar
	if z&ar == 0 {
		i = z
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bz == 0 {
		p = z
		goto c
	}
	I = c + 4
	if I&3 != 0 {
		p = I
		goto c
	}
	i = I
b:
	as = i - 5
	at = i - 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 4
	av = as + au
	J = at + au
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = -2139062144
	if (16843008-aw|aw)&ax == ax {
		as = av
		at = J
		goto K
	}
	ay = av
	K = J
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	aA = ay + az
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bA != 0 {
		ay = aA
		K = K + az
		goto L
	}
	p = aA
c:
	aB = p - c
M:
	j = aB
	goto q
J:
	aB = 0
	goto M
r:
	aD = 1
	m.StepsLeft = b - 1
	bC = Fn12637(m, c, j, aD, 28475104)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == aD {
		t = c
		u = j
		v = 0
		goto a
	}
	L = bC
	goto s
t:
	aE = 0
	bF = m.G1
	if bF == 2 {
		goto N
	}
	q = 58
	e = 28475104
	aF = aE
O:
	bN = m.G1
	if bN == 2 {
		goto P
	}
	aG = aE
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	Q = aF
S:
	bX = m.G1
	aH = 0
	if base.B2i32(bX == aH)|base.B2i32(aG == aH) != 0 {
		goto T
	}
	aI = q
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = 1
	ca = m.G1
	if ca == aJ {
		t = L
		u = j
		v = aJ
		goto a
	}
	T = S
	goto u
N:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = bK
	e = bM
	aF = bL
	goto O
W:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	S = 0
	goto f
P:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aG = bT
	goto Q
R:
	O = q & 255
	bV = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if O == bV {
		goto X
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if P != bW {
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = P + 1
		*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(q)
		S = O
		goto f
	}
X:
	Q = O
	goto S
T:
	m.StepsLeft = b - 1
	bY = Fn12632(m, e, Q)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto W
	}
	aI = bY
	goto U
V:
	S = aI
	goto f
v:
	aK = 0
	cc = m.G1
	if cc == 2 {
		goto Y
	}
	r = 32
	f = 28475104
	aL = aK
Z:
	ck = m.G1
	if ck == 2 {
		goto aa
	}
	aM = aK
ab:
	cr = m.G1
	if cr == 0 {
		goto ac
	}
	X = aL
ad:
	cu = m.G1
	aN = 0
	if base.B2i32(cu == aN)|base.B2i32(aM == aN) != 0 {
		goto ae
	}
	aO = r
af:
	cx = m.G1
	if cx == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G1
	if cH == 1 {
		t = T
		u = j
		v = 2
		goto a
	}
	aP = Z
	goto w
Y:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(U)+4))
	r = ch
	f = cj
	aL = ci
	goto Z
ah:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	Z = 0
	goto g
aa:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aM = cq
	goto ab
ac:
	V = r & 255
	cs = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if V == cs {
		goto ai
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if W != ct {
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = W + 1
		*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(r)
		Z = V
		goto g
	}
ai:
	X = V
	goto ad
ae:
	m.StepsLeft = b - 1
	cv = Fn12632(m, f, X)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ah
	}
	aO = cv
	goto af
ag:
	Z = aO
	goto g
x:
	if d&3 == 0 {
		k = d
		goto d
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cJ == 0 {
		goto aj
	}
	B = d + 1
	if B&3 == 0 {
		k = B
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cK == 0 {
		s = B
		goto e
	}
	C = d + 2
	if C&3 == 0 {
		k = C
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cL == 0 {
		s = C
		goto e
	}
	aQ = 3
	D = d + aQ
	if D&aQ == 0 {
		k = D
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cM == 0 {
		s = D
		goto e
	}
	ab = d + 4
	if ab&3 != 0 {
		s = ab
		goto e
	}
	k = ab
d:
	aR = k - 5
	aS = k - 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = 4
	aU = aR + aT
	ac = aS + aT
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	aW = -2139062144
	if (16843008-aV|aV)&aW == aW {
		aR = aU
		aS = ac
		goto ak
	}
	aX = aU
	ad = ac
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 1
	aZ = aX + aY
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cN != 0 {
		aX = aZ
		ad = ad + aY
		goto al
	}
	s = aZ
e:
	a0 = s - d
am:
	E = a0
	goto y
aj:
	a0 = 0
	goto am
z:
	a1 = 1
	m.StepsLeft = b - 1
	cP = Fn12637(m, d, E, a1, 28475104)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == a1 {
		t = E
		u = A
		v = 3
		goto a
	}
	goto A
B:
	a2 = 0
	cS = m.G1
	if cS == 2 {
		goto an
	}
	F = 10
	g = 28475104
	a3 = a2
ao:
	c0 = m.G1
	if c0 == 2 {
		goto ap
	}
	a4 = a2
aq:
	c7 = m.G1
	if c7 == 0 {
		goto ar
	}
	ag = a3
as:
	da = m.G1
	a6 = 0
	if base.B2i32(da == a6)|base.B2i32(a4 == a6) != 0 {
		goto at
	}
au:
	dd = m.G1
	if dd == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dn = m.G1
	if dn == 1 {
		t = E
		u = A
		v = 4
		goto a
	}
	goto C
an:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ae)))
	cY = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	F = cX
	g = cZ
	a3 = cY
	goto ao
av:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	goto h
ap:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a4 = c6
	goto aq
ar:
	a5 = F & 255
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if a5 == c8 {
		goto aw
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if af != c9 {
		*(*int32)(unsafe.Add(a, uint32(g)+20)) = af + 1
		*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(F)
		goto h
	}
aw:
	ag = a5
	goto as
at:
	m.StepsLeft = b - 1
	db = Fn12632(m, g, ag)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto av
	}
	goto au
D:
	*(*int32)(unsafe.Add(a, _consts[70])) = H
	*(*int32)(unsafe.Add(a, _consts[69])) = G
	goto E
}
