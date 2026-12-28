package p122

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p112"
	"math"
	"unsafe"
)

func Fn93(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn116(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		m.StepsLeft = a - 1
		Fn2967(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn117(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a << 4
}
func Fn119(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		m.StepsLeft = a - 1
		Fn2967(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn120(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a << 2
}
func Fn121(m *base.Module, l0 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	y = Fn2800(m, k)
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn123(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	m.StepsLeft = a - 1
	Fn2967(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+356))
	m.StepsLeft = a - 1
	Fn2967(m, e)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+356)) = c
	m.StepsLeft = a
	return
}
func Fn124(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	return b<<4 + c<<2
}
func Fn177(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		if e != 0 {
		} else {
			m.StepsLeft = a - 1
			Fn2967(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 10
}
func Fn179(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, aw, z, ai, A, aj, ax, r, ay, B, az, aA, C, aB, aC int32
	var aD, aE, aF, aG, j, d, D, aH, E, ak, F, al, aI, s, aJ, G int32
	var aK, aL, H, aM, aN, aO, aP, aQ, aR, k, e, I, aS, J, am, K int32
	var an, aT, t, aU, L, aV, aW, N, aX, aY, aZ, a0, a1, a2, l, f int32
	var O, a3, P, ao, Q, ap, a4, u, a5, R, a6, a7, S, a8, a9, ba int32
	var bb, bc, bd, n, g, T, be, U, aq, V, ar, bf, v, bg, W, bh int32
	var bi, X, bj, bk, bl, bm, bn, bo, o, h, Y, bp, Z, as, aa, at int32
	var bq, w, br, ab, bs, bt, ac, bu, bv, bw, bx, by, bz, p, i, ad int32
	var bA, ae, au, af, av, bB, x, bC, ag, bD, bE, ah, bF, bG, bH, bI int32
	var bJ, bK, q int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 0
	aw = m.G0
	z = aw - 16
	m.G0 = z
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if ai == y {
		goto w
	}
	r = ai
x:
	if r != 0 {
		goto y
	}
z:
	B = r
h:
	m.StepsLeft = b - 1
	az = Fn2800(m, B)
	a = m.M
	b = m.StepsLeft
	C = az
A:
	if c == 0 {
		j = c
		goto a
	}
	if c&3 != 0 {
		j = c
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if aB == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+36)))
	if aD == C {
		goto i
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if aE&128 == 0 {
		j = c
		goto a
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 30 {
		j = c
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = aG
a:
	m.G0 = z + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = 0
	aH = m.G0
	E = aH - 16
	m.G0 = E
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if ak == D {
		goto B
	}
	s = ak
C:
	if s != 0 {
		goto D
	}
E:
	G = s
j:
	m.StepsLeft = b - 1
	aK = Fn2800(m, G)
	a = m.M
	b = m.StepsLeft
	H = aK
F:
	if d == 0 {
		k = d
		goto b
	}
	if d&3 != 0 {
		k = d
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if aM == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+36)))
	if aO == H {
		goto k
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if aP&128 == 0 {
		k = d
		goto b
	}
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ&31 != 30 {
		k = d
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	k = aR
b:
	m.G0 = E + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	aS = m.G0
	J = aS - 16
	m.G0 = J
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if am == I {
		goto G
	}
	t = am
H:
	if t != 0 {
		goto I
	}
J:
	L = t
l:
	m.StepsLeft = b - 1
	aV = Fn2800(m, L)
	a = m.M
	b = m.StepsLeft
	N = aV
K:
	if e == 0 {
		l = e
		goto c
	}
	if e&3 != 0 {
		l = e
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if aX == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+36)))
	if aZ == N {
		goto m
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if a0&128 == 0 {
		l = e
		goto c
	}
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1&31 != 30 {
		l = e
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	l = a2
c:
	m.G0 = J + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = 0
	a3 = m.G0
	P = a3 - 16
	m.G0 = P
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if ao == O {
		goto L
	}
	u = ao
M:
	if u != 0 {
		goto N
	}
O:
	R = u
n:
	m.StepsLeft = b - 1
	a6 = Fn2800(m, R)
	a = m.M
	b = m.StepsLeft
	S = a6
P:
	if f == 0 {
		n = f
		goto d
	}
	if f&3 != 0 {
		n = f
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if a8 == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+36)))
	if ba == S {
		goto o
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	if bb&128 == 0 {
		n = f
		goto d
	}
o:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc&31 != 30 {
		n = f
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f+8)))
	n = bd
d:
	m.G0 = P + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = 0
	be = m.G0
	U = be - 16
	m.G0 = U
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if aq == T {
		goto Q
	}
	v = aq
R:
	if v != 0 {
		goto S
	}
T:
	W = v
p:
	m.StepsLeft = b - 1
	bh = Fn2800(m, W)
	a = m.M
	b = m.StepsLeft
	X = bh
U:
	if g == 0 {
		o = g
		goto e
	}
	if g&3 != 0 {
		o = g
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if bj == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+36)))
	if bl == X {
		goto q
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	if bm&128 == 0 {
		o = g
		goto e
	}
q:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if bn&31 != 30 {
		o = g
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g+8)))
	o = bo
e:
	m.G0 = U + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 0
	bp = m.G0
	Z = bp - 16
	m.G0 = Z
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if as == Y {
		goto V
	}
	w = as
W:
	if w != 0 {
		goto X
	}
Y:
	ab = w
r:
	m.StepsLeft = b - 1
	bs = Fn2800(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = bs
Z:
	if h == 0 {
		p = h
		goto f
	}
	if h&3 != 0 {
		p = h
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if bu == 0 {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+36)))
	if bw == ac {
		goto s
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if bx&128 == 0 {
		p = h
		goto f
	}
s:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if by&31 != 30 {
		p = h
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h+8)))
	p = bz
f:
	m.G0 = Z + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ad = 0
	bA = m.G0
	ae = bA - 16
	m.G0 = ae
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if au == ad {
		goto aa
	}
	x = au
ab:
	if x != 0 {
		goto ac
	}
t:
	ag = x
u:
	m.StepsLeft = b - 1
	bD = Fn2800(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = bD
ad:
	if i == 0 {
		q = i
		goto g
	}
	if i&3 != 0 {
		q = i
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if bF == 0 {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+36)))
	if bH == ah {
		goto v
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ah+16))))
	if bI&128 == 0 {
		q = i
		goto g
	}
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bJ&31 != 30 {
		q = i
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	q = bK
g:
	m.G0 = ae + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
	m.StepsLeft = b
	return
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(r+328)))
	C = aA
	goto A
w:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	if A == 0 {
		B = y
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if aj == 0 {
		B = y
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	r = ax
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	if ay == 0 {
		goto ae
	}
	goto z
af:
	aL = *(*int32)(unsafe.Add(a, uint32(s+328)))
	H = aL
	goto F
B:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	if F == 0 {
		G = D
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if al == 0 {
		G = D
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(al+12)))
	s = aI
	goto C
D:
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if aJ == 0 {
		goto af
	}
	goto E
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(t+328)))
	N = aW
	goto K
G:
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	if K == 0 {
		L = I
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if an == 0 {
		L = I
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(an+12)))
	t = aT
	goto H
I:
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	if aU == 0 {
		goto ag
	}
	goto J
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(u+328)))
	S = a7
	goto P
L:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Q
	if Q == 0 {
		R = O
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	if ap == 0 {
		R = O
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	u = a4
	goto M
N:
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a5 == 0 {
		goto ah
	}
	goto O
ai:
	bi = *(*int32)(unsafe.Add(a, uint32(v+328)))
	X = bi
	goto U
Q:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = V
	if V == 0 {
		W = T
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if ar == 0 {
		W = T
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	v = bf
	goto R
S:
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	if bg == 0 {
		goto ai
	}
	goto T
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(w+328)))
	ac = bt
	goto Z
V:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	if aa == 0 {
		ab = Y
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if at == 0 {
		ab = Y
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(at+12)))
	w = bq
	goto W
X:
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	if br == 0 {
		goto aj
	}
	goto Y
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(x+328)))
	ah = bE
	goto ad
aa:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	if af == 0 {
		ag = ad
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if av == 0 {
		ag = ad
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(av+12)))
	x = bB
	goto ab
ac:
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	if bC == 0 {
		goto ak
	}
	goto t
	goto t
}
func Fn188(m *base.Module, l0 int32) int32 {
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
		c = 18652948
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
	b = 18654428
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	return e
e:
	b = 18652876
	goto f
}
func Fn200(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 1
	if uint32(l0) <= uint32(b) {
		c = b
	} else {
		c = l0
	}
	m.StepsLeft = a - 1
	d = Fn8209(m, c)
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn201(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != 0 {
		m.StepsLeft = a - 1
		Fn8210(m, l0)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn202(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, b, c int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	d = Fn8202(m, l0)
	a = m.StepsLeft
	b = d + 1
	m.StepsLeft = a - 1
	c = Fn8209(m, b)
	a = m.StepsLeft
	if c == 0 {
	} else {
		if b == 0 {
		} else {
			base.MemoryCopy(m, c, l0, b)
		}
	}
	m.StepsLeft = a
	return c
}
func Fn205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			n = Fn8212(m, d, f)
			a = m.M
			b = m.StepsLeft
			c = n
		} else {
			m.StepsLeft = b - 1
			o = Fn8209(m, f)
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
func Fn210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, e, a, g, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if c == d {
		f = 0
	} else {
		e = d - c
		if uint32(l2) < uint32(e) {
			a = l2
		} else {
			a = e
		}
		if a != 0 {
			base.MemoryCopy(m, l1, c, a)
		} else {
		}
		g = *(*int32)(unsafe.Add(b, uint32(l0)+60))
		*(*int32)(unsafe.Add(b, uint32(l0)+60)) = g + a
		f = a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = f
	return 1
}
func Fn269(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn336(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn453(m *base.Module, l0 int32) int32 {
	return 33
}
func Fn550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var k, d, e, b, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	e = k - d
	if e != 0 {
		goto a
	}
	b = d<<2 + 16
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0+b)))
	g = *(*int32)(unsafe.Add(c, uint32(l1+b)))
	if f != g {
		goto c
	}
	i = 4
	if 24 < b+i {
		b = b - i
		goto b
	}
	j = 0
d:
	m.StepsLeft = a
	return j
a:
	j = e
	goto d
c:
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
func Fn551(m *base.Module, l0 int32) int32 {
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
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn603(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn604(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn606(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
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
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	Fn1927(m, 16897797, 17176088)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn609(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	if uint32(l0) < 128 {
		return 1
	}
	if 16777215 < uint32(l0) {
		return -401
	}
	a = 8421504
	if l0&a == a {
		return 3
	}
	if l0&16744576 == 32896 {
		b = 2
	} else {
		b = -400
	}
	return b
}
func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if uint32(l0) < 15 {
		return -2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	b = l0 - 15
	if 5 < uint32(b) {
		return -6
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return 0
}
func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127) | base.B2i32(a&254 == 142)
}
func Fn620(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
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
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	Fn1927(m, 16921363, 17179812)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))))
	d = g
	e = 1
	goto b
}
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[8]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn626(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return 1
}
func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[9]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8210(m, l1)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[3]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn2890(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn2800(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2890(m, p, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[9]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8210(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[3]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn2890(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn2800(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2890(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 0
}
func Fn650(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, i, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 5 <= uint32(b) {
		g = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[10])))
		d = g << 2
	} else {
		d = 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 5 <= uint32(c) {
		i = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[10])))
		e = i << 2
	} else {
		e = 0
	}
	return int32(int64(d)+int64(int32(12)<<(uint(b)%32))) + 24 + (int32(int64(e)+int64(int32(12)<<(uint(c)%32))) + 24) + 24
}
func Fn675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 == 20 {
		goto a
	}
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&-15 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e + 1
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return
}
func Fn736(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
c:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn2890(m, p, d)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	q = Fn2800(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, q, d)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if j == 0 {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c = n
	goto e
}
func Fn742(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	return 2
}
func Fn839(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	if l0 == 0 {
	} else {
		a = *(*int32)(unsafe.Add(b, uint32(l0)))
		switch int32(uint32(a)>>8)&127 - 19 {
		case 0, 2:
			*(*int32)(unsafe.Add(b, uint32(l0))) = a&32767 | l1<<15
		default:
		}
	}
	return
}
func Fn851(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, ar, c, as, t, R, u, v, S, T, U, w, k, x, l, V int32
	var at, y, au, av, e, n, f, W, aw, z, X, ax, Y, Z, aa, ay int32
	var o, ab, az, ac, A, aA, g, p, d, B, C, D, aB, aC, h, q int32
	var i, ad, aD, E, ae, aE, af, ag, aF, r, ah, aG, ai, F, G, aH int32
	var H, aI, aj, ak, I, al, am, J, s, aJ, an, ao, aK, ap, K, aL int32
	var aq, aM, L, N, aN, j, O, P, aO int32
	Q = 0
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if l1 == Q {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(as)>>8)&127 - 25 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aO | -2147483648
	goto a
o:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if 2 <= uint32(D) {
		goto p
	}
	aj = D
q:
	ak = 0
	if aj != 1 {
		j = ak
		goto b
	}
	if uint32(d) < 3904 {
		goto h
	}
	if d&14 != 0 {
		goto h
	}
	if 4294967285 < uint32(int32(uint32(d)>>4)-253) {
		j = ak
		goto b
	}
h:
	I = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+236)))
	if al == I {
		L = I
		goto i
	}
	am = al
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	s = *(*int32)(unsafe.Add(a, uint32(am+J)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+84))))
	an = aJ & 31
	if base.B2i32(uint32(J) <= uint32(an-J))&base.B2i32(an != 2) != 0 {
		L = I
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ao == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s+24)))
	ap = ao
	K = aK
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	if d != aL {
		goto t
	}
	L = 1
i:
	O = L
j:
	if O == 0 {
		goto a
	}
	goto g
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = c + 12
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	S = *(*int32)(unsafe.Add(a, uint32(v)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if U == u {
		e = T
		n = S
		f = u
		goto e
	}
	w = T
	k = S
	x = U
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 2 <= uint32(l) {
		goto v
	}
	if l != 1 {
		e = w
		n = k
		f = x
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	m.StepsLeft = b - 1
	av = Fn3784(m, t, au)
	a = m.M
	b = m.StepsLeft
	p = av
f:
	if p != 0 {
		goto g
	}
	goto a
e:
	if uint32(e) < 2 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W <= 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aw
	X = W
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if t == ax {
		goto x
	}
	Y = X - 1
	if Y != 0 {
		z = z + 4
		X = Y
		goto w
	}
k:
	Z = 0
	if uint32(f) < 2 {
		g = Z
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa <= 0 {
		g = Z
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	ab = aa
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o+ay)))
	if az == t {
		goto z
	}
	ac = ab - 1
	if ac != 0 {
		o = o + 4
		ab = ac
		goto y
	}
	p = 0
	goto f
v:
	V = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if k != 0 {
		goto A
	}
	y = 0
B:
	if l != 0 {
		w = V
		k = y
		x = l
		goto u
	}
	e = V
	n = y
	f = u
	goto e
A:
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	y = at
	goto B
x:
	p = 1
	goto f
c:
	p = g
	goto f
z:
	A = 1
	if R == 0 {
		g = A
		goto c
	}
	if n == 0 {
		g = A
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aA + o
	g = A
	goto c
b:
	O = j
	goto j
C:
	N = 1
	if B == 0 {
		j = N
		goto b
	}
	if h == 0 {
		j = N
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aN + r
	j = N
	goto b
p:
	aB = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	h = aB
	q = D
	i = aC
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < 2 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ad <= 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	E = aD
	ae = ad
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if d == aE {
		goto F
	}
	af = ae - 1
	if af != 0 {
		E = E + 4
		ae = af
		goto E
	}
l:
	ag = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if 0 < ag {
		goto G
	}
H:
	F = *(*int32)(unsafe.Add(a, uint32(q+12)))
	G = 0
	if B == G {
		H = G
		goto m
	}
	if h == 0 {
		H = G
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	H = aH
m:
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if 1 < uint32(F) {
		h = H
		q = F
		i = aI
		goto D
	}
	aj = F
	goto q
F:
	O = 1
	goto j
G:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	ah = ag
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r+aF)))
	if aG == d {
		goto C
	}
	ai = ah - 1
	if ai != 0 {
		r = r + 4
		ah = ai
		goto I
	}
	goto H
d:
	aM = *(*int32)(unsafe.Add(a, uint32(s+104)))
	am = aM
	goto r
t:
	aq = ap - 1
	if aq != 0 {
		ap = aq
		K = K + 4
		goto s
	}
	goto d
	goto d
}
func Fn864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, h, i, d, j, e int32
	var k int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(b)+28))
		c = f
	} else {
		c = l0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g + h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d)+28))
		e = j
	} else {
		e = l1
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = k
	return l0
}
func Fn889(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	switch int32(uint32(b)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 42, 50, 51, 52:
		a = 1
	default:
		a = 0
	}
	return a
}
func Fn900(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	return b - c
}
func Fn912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, b, g, h, d, i int32
	if l1 == -1 {
	} else {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
		f = e & 65471
		*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(f)
		c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		b = c - 1
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
		g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if uint32(b) <= uint32(g) {
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if h != 10 {
			} else {
				d = c - 2
				i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				if i != 13 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
				}
			}
		}
	}
	return
}
func Fn913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var l, h, n, o, i, b, j, c, p, k, q, r, e, f, s, t int32
	var x, u, v, w, y, z, g int32
	l = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
func Fn930(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 9 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
		a = 0
	case 23:
		goto f
	}
g:
	return a
d:
	a = 102
	goto g
e:
	return 114
c:
	return 118
a:
	return 116
b:
	return 110
f:
	return 115
}
func Fn967(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, n, f, g, d, h, i, j, o, e, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		m.StepsLeft = a
		return 0
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+108))
	f = n + 280
	g = *(*int32)(unsafe.Add(b, uint32(c)+128))
	if g != 0 {
		d = g
		h = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = h + 32
			j = *(*int32)(unsafe.Add(b, uint32(d)+4))
			if j != 0 {
				o = *(*int32)(unsafe.Add(b, uint32(j)+8))
				e = o<<2 + i
			} else {
				e = i
			}
			k = *(*int32)(unsafe.Add(b, uint32(d)+12))
			if k != 0 {
				d = k
				h = e
				continue
			}
			break
			break
		}
		l = e
	} else {
		l = f
	}
	m.StepsLeft = a
	return l
}
func Fn980(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 3285377520
	return 1
}
func Fn984(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int64
	if l0 == 0 {
		return 0
	}
	b = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	c = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	d = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	base.MemoryFill(m, l0+32, int32(0), int32(72))
	return 1
}
func Fn988(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	if l0 == 0 {
		return 0
	}
	b = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b
	c = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	d = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	e = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	f = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	g = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	base.MemoryFill(m, l0 - -64, int32(0), int32(144))
	return 1
}
func Fn992(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	if l0 == 0 {
		return 0
	}
	b = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b
	c = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	d = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	e = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	f = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	g = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	base.MemoryFill(m, l0 - -64, int32(0), int32(144))
	return 1
}
func Fn993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, x, l, y, n, o, p, z int64
	var g, q, r, c, h, f, s, i, t, u, v, j, w, e int32
	if l2 == 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	g = int32(uint32(base.I32_wrap_i64(d))>>3) & 127
	if g != 0 {
		goto c
	}
	h = l1
	f = l2
d:
	if 128 <= uint32(f) {
		goto e
	}
	w = h
	e = f
f:
	if e == 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
h:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	o = n + base.I64_extend_i32_u(e<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = o
	if uint64(o) < uint64(n) {
		goto b
	}
a:
	m.StepsLeft = b
	return
b:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = z + 1
	goto a
i:
	if l2 != 0 {
		goto j
	}
k:
	p = d + base.I64_extend_i32_u(l2<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = p
	if uint64(d) <= uint64(p) {
		goto a
	}
	goto b
c:
	q = l0 + 80
	r = q + g
	c = 128 - g
	if uint32(l2) < uint32(c) {
		goto i
	}
	if c != 0 {
		goto l
	}
m:
	k = d + base.I64_extend_i32_u(c<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = k
	if uint64(k) < uint64(d) {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn989(m, l0, q)
	a = m.M
	b = m.StepsLeft
	h = l1 + c
	f = l2 - c
	goto d
l:
	base.MemoryCopy(m, r, l1, c)
	goto m
n:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = x + 1
	goto o
e:
	s = l0 + 80
	i = h
	t = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryCopy(m, s, i, int32(128))
	m.StepsLeft = b - 1
	Fn989(m, l0, s)
	a = m.M
	b = m.StepsLeft
	l = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = l + 1024
	if 18446744073709550592 <= uint64(l) {
		goto q
	}
r:
	u = 128
	v = i + u
	j = t - u
	if 127 < uint32(j) {
		i = v
		t = j
		goto p
	}
	w = v
	e = j
	goto f
q:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = y + 1
	goto r
g:
	base.MemoryCopy(m, l0+80, w, e)
	goto h
j:
	base.MemoryCopy(m, r, l1, l2)
	goto k
}
func Fn996(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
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
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	Fn1927(m, 16894820, 17276996)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, h, i, j, g int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	if b < 0 {
		d = -1
		if b == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[32])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|b<<8)+uint32(_consts[31]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn999(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, b, g, c, d int32
	if uint32(l0) <= 255 {
		a = 1
		f = *(*int32)(unsafe.Add(e, uint32(l0<<2)+uint32(_consts[32])))
		if f == a {
			b = a
		} else {
			b = -400
		}
		return b
	}
	if uint32(l0) <= 65535 {
		g = int32(*(*uint8)(unsafe.Add(e, uint32(l0&255)+uint32(_consts[33]))))
		if g != 0 {
			c = 2
		} else {
			c = -400
		}
		d = c
	} else {
		d = -401
	}
	return d
}
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, b int32
	a = l0
	if a&65280 != 0 {
		d = int32(uint32(a) >> 8)
		*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(d)
		b = l1 + 1
	} else {
		b = l1
	}
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(a)
	return b - l1 + 1
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, u, l, n, d, o, e, f, g, p, q, r, h, v, c, i int32
	var j, w, s, t int32
	_ = v
	if uint32(l1) <= 14 {
		if uint32(l0) <= 127 {
			k = 1
			u = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(k)%32))+uint32(_consts[34]))))
			m.StepsLeft = a
			return int32(uint32(u)>>(uint(l1)%32)) & k
		}
		m.StepsLeft = a
		return base.B2i32(l1 == 12) | base.B2i32(l1&13 == 5)
	}
	l = l1 - 15
	if uint32(l) <= 5 {
		n = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[35])))
		d = 0
		o = n + 4
		e = *(*int32)(unsafe.Add(b, uint32(n)))
		if e != 0 {
			f = e
			g = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				p = f + g
				q = 1
				r = int32(uint32(p) >> (uint(q) % 32))
				h = *(*int32)(unsafe.Add(b, uint32(o+(p<<2|4))))
				v = base.B2i32(uint32(h) < uint32(l0))
				if uint32(h) < uint32(l0) {
					c = r + q
				} else {
					c = g
				}
				if uint32(h) < uint32(l0) {
					i = f
				} else {
					i = r
				}
				if uint32(c) < uint32(i) {
					f = i
					g = c
					continue
				}
				break
				break
			}
			j = c
		} else {
			j = d
		}
		if uint32(j) < uint32(e) {
			w = *(*int32)(unsafe.Add(b, uint32(o+j<<3)))
			s = base.B2i32(uint32(w) <= uint32(l0))
		} else {
			s = d
		}
		t = s
	} else {
		t = -6
	}
	m.StepsLeft = a
	return t
}
func Fn1006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if uint32(l0) < 15 {
		return -2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	b = l0 - 15
	if 5 < uint32(b) {
		return -6
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return 0
}
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))))
	return base.B2i32(c == 0)
}
func Fn1076(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, l, e, n, j, f, g, k, o, c, p, q, d, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h - i
	if h == i {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	l = m.G0
	e = l - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn8210(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = e + 16
	goto d
e:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == 0 {
		goto f
	}
	c = j
g:
	if c == 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p != 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn2890(m, q, l0)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	r = Fn2800(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, r, l0)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if k == 0 {
		d = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	c = o
	goto g
}
func Fn1077(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn1132(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g int32
	var d int64
	c = l0 + 16
	if c != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		if 0 < e {
			f = *(*int32)(unsafe.Add(b, uint32(l0+24)))
			m.StepsLeft = a - 1
			Fn8210(m, f)
			b = m.M
			a = m.StepsLeft
			g = *(*int32)(unsafe.Add(b, uint32(l0+28)))
			m.StepsLeft = a - 1
			Fn8210(m, g)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		d = 0
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
		*(*int64)(unsafe.Add(b, uint32(c))) = d
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn1133(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = l0 + 16
	if a == 0 {
		b = 0
	} else {
		c = *(*int32)(unsafe.Add(d, uint32(a)))
		b = c<<3 + 16
	}
	return b - 16
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, o, p, q, e, r, f, c, g, j, s, t, k, u int32
	var v, l, n, w, x, y, z, A, B, C, D, E, F, P, G, H int32
	var I, Q, J, K, R, S, L, T, U, V, W, X, N, Y int32
	var O int64
	h = 0
	i = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d <= h {
		goto b
	}
	o = d & 3
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if 4 <= uint32(d) {
		goto c
	}
	u = h
d:
	v = u << 2
	l = q + v
	n = v + p
	w = o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	y = 4
	z = w - 1
	if z != 0 {
		l = l + y
		n = n + y
		w = z
		goto e
	}
b:
	A = 4
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B == 0 {
		goto f
	}
	if A <= B {
		goto g
	}
	F = l0 + 24
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 16
	m.StepsLeft = b - 1
	H = Fn8212(m, P, G)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	I = l0 + 28
	Q = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	J = Fn8212(m, Q, G)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = A
g:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 1
	L = 0
i:
	if L == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
c:
	e = 0
	r = h
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + q
	c = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	g = e + p
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	j = 4
	*(*int32)(unsafe.Add(a, uint32(f+j))) = c
	*(*int32)(unsafe.Add(a, uint32(g+j))) = c
	s = 8
	*(*int32)(unsafe.Add(a, uint32(f+s))) = c
	*(*int32)(unsafe.Add(a, uint32(g+s))) = c
	t = 12
	*(*int32)(unsafe.Add(a, uint32(f+t))) = c
	*(*int32)(unsafe.Add(a, uint32(g+t))) = c
	k = r + j
	if d&2147483644 != k {
		e = e + 16
		r = k
		goto l
	}
	if o == 0 {
		goto b
	}
	u = k
	goto d
a:
	K = l0 + 24
	R = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn8210(m, R)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	m.StepsLeft = b - 1
	Fn8210(m, S)
	a = m.M
	b = m.StepsLeft
	O = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = O
	*(*int64)(unsafe.Add(a, uint32(i))) = O
	L = -5
	goto i
f:
	C = 16
	m.StepsLeft = b - 1
	D = Fn8209(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = D
	m.StepsLeft = b - 1
	E = Fn8209(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = E
	if D == 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	goto a
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if T == 1 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(X))) = l1
	N = l1 + l2
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(Y))) = N
	goto k
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + l1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = W + (l1 + l2)
	goto n
}
func Fn1139(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return a
}
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if c == 0 {
		return 1
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if uint32((d-33)&255) < 94 {
		a = 64
	} else {
		a = 7
	}
	return a
}
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b == 0 {
		return 0
	}
	c = 66
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(c)
	d = 10267
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(d)
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	return 3
}
func Fn1144(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if b != 0 {
		a = 3
	} else {
		a = 0
	}
	return a
}
func Fn1145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(b)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	return 2
}
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d int32
	b = 146
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(b)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(d)
	return 3
}
func Fn1152(m *base.Module) {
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
	e = 17282528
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
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn7436(m, r)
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
	aO = Fn6685(m, q, p)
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
		aT = *(*int32)(unsafe.Add(a, _consts[36]))
		B = aT
		V = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if aS == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	goto d
D:
	m.StepsLeft = b - 1
	Fn7439(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto E
A:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16879434, c)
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
	f = 17282620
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
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn7436(m, w)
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
	by = Fn6685(m, v, u)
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
		bD = *(*int32)(unsafe.Add(a, _consts[36]))
		I = bD
		ad = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	if bC == 0 {
		goto X
	}
Y:
	m.G0 = d + 16
	goto e
X:
	m.StepsLeft = b - 1
	Fn7439(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	m.StepsLeft = b - 1
	Fn2345(m, I, 16879434, d)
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
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn1168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, b, h, E, o, p, F, G, H, I, J, K, q, L, N, O int32
	var d, r, P, s, t, Q, R, i, u, j, S, T, U, V, W, X int32
	var Y, e, c, k, Z, v, w, aa, ab, ac, ad, ae, af, x, ag, ah int32
	var ai, f, y, aj, z, A, ak, al, l, B, n, am, an, ao, ap, aq int32
	var ar, as, g, C int32
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch D - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		C = 0
	}
e:
	return C
d:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if c == 0 {
		goto f
	}
	if 7 < uint32(c) {
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	v = Z
h:
	w = 2
	aa = int32(uint32(v)>>6)&3 | c<<(uint(w)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ac = ab&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(ac)
	g = w
a:
	C = g
	goto e
c:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 0 {
		goto i
	}
	if 7 < uint32(b) {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	o = E
k:
	p = 2
	F = int32(uint32(o)>>6)&3 | b<<(uint(p)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	H = G&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(H)
	e = p
b:
	return e
j:
	if b&248 != 216 {
		goto l
	}
	d = 2
	r = 12
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	s = 6
	t = b<<(uint(d)%32)&r | int32(uint32(P)>>(uint(s)%32)) + 1
	Q = int32(uint32(t)>>(uint(d)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	i = 4
	u = 48
	j = 128
	S = int32(uint32(R)>>(uint(d)%32))&15 | t<<(uint(i)%32)&u | j
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	W = T<<(uint(i)%32)&u | U<<(uint(d)%32)&r | int32(uint32(V)>>(uint(s)%32)) | j
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	Y = X&63 | j
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(Y)
	e = i
	goto b
i:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if h < 0 {
		o = h
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(h)
	e = 1
	goto b
l:
	I = int32(uint32(b)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	q = 128
	L = J<<2&60 | int32(uint32(K)>>6) | q
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	O = N&63 | q
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(O)
	e = 3
	goto b
g:
	if c&248 != 216 {
		goto m
	}
	f = 2
	y = 12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	z = 6
	A = c<<(uint(f)%32)&y | int32(uint32(aj)>>(uint(z)%32)) + 1
	ak = int32(uint32(A)>>(uint(f)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = 4
	B = 48
	n = 128
	am = int32(uint32(al)>>(uint(f)%32))&15 | A<<(uint(l)%32)&B | n
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aq = an<<(uint(l)%32)&B | ao<<(uint(f)%32)&y | int32(uint32(ap)>>(uint(z)%32)) | n
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	as = ar&63 | n
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(as)
	g = l
	goto a
f:
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if k < 0 {
		v = k
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(k)
	g = 1
	goto a
m:
	ad = int32(uint32(c)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	x = 128
	ag = ae<<2&60 | int32(uint32(af)>>6) | x
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ai = ah&63 | x
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(ai)
	g = 3
	goto a
}
func Fn1169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, C, D, b, c, n, E, F, t, G, H, I, u, J, K, L int32
	var N, o, d, O, p, v, P, Q, R, w, S, T, U, V, W, e int32
	var f, g, h, q, X, Y, x, Z, aa, ab, y, ac, ad, ae, af, r int32
	var i, ag, s, z, ah, ai, aj, A, ak, al, am, an, ao, j, k, l int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B == 0 {
		C = 65534
		*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(C)
		D = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
		b = l3 + 2
		c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		n = base.I32_extend8_s(c)
		if 0 <= n {
			E = 0
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
			F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			e = F
			f = 2
			g = 1
		} else {
			if c&224 == 192 {
				t = 2
				G = int32(uint32(n)>>(uint(t)%32)) & 7
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
				H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				e = H&63 | I<<6
				f = t
				g = 1
			} else {
				if c&240 == 224 {
					u = 2
					J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					K = int32(uint32(J)>>(uint(u)%32)) ^ 32 | n<<4
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					e = L ^ -128 | N<<6
					f = u
					g = 1
				} else {
					o = 4
					d = 2
					O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					p = 3
					v = c<<(uint(d)%32)&28 | int32(uint32(O)>>(uint(o)%32))&p - 1
					P = int32(uint32(v)>>(uint(d)%32)) | 216
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
					Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					w = 6
					S = int32(uint32(Q)>>(uint(o)%32)) + 248 | (R<<(uint(d)%32)&60 | v<<(uint(w)%32))
					*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(S)
					T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					U = int32(uint32(T)>>(uint(d)%32))&p | 220
					*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(U)
					V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
					W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					e = V&127 | W<<(uint(w)%32)
					f = o
					g = p
				}
			}
		}
		*(*uint8)(unsafe.Add(a, uint32(g+b))) = uint8(e)
		return f + 2
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = base.I32_extend8_s(h)
	if 0 <= q {
		X = 0
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(X)
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		j = Y
		k = 2
		l = 1
	} else {
		if h&224 == 192 {
			x = 2
			Z = int32(uint32(q)>>(uint(x)%32)) & 7
			*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(Z)
			aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			j = aa&63 | ab<<6
			k = x
			l = 1
		} else {
			if h&240 == 224 {
				y = 2
				ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				ad = int32(uint32(ac)>>(uint(y)%32)) ^ 32 | q<<4
				*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
				ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				j = ae ^ -128 | af<<6
				k = y
				l = 1
			} else {
				r = 4
				i = 2
				ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				s = 3
				z = h<<(uint(i)%32)&28 | int32(uint32(ag)>>(uint(r)%32))&s - 1
				ah = int32(uint32(z)>>(uint(i)%32)) | 216
				*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ah)
				ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				A = 6
				ak = int32(uint32(ai)>>(uint(r)%32)) + 248 | (aj<<(uint(i)%32)&60 | z<<(uint(A)%32))
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(ak)
				al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				am = int32(uint32(al)>>(uint(i)%32))&s | 220
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(am)
				an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
				ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				j = an&127 | ao<<(uint(A)%32)
				k = r
				l = s
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(l+l3))) = uint8(j)
	return k
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, l, b, f, y, n, o, z, A, B, C, D, E, p, F, G int32
	var H, q, I, J, g, K, h, L, N, O, P, Q, R, c, r, d int32
	var i, S, s, t, T, U, V, W, X, Y, u, Z, aa, ab, v, ac int32
	var ad, j, ae, k, af, ag, ah, ai, aj, ak, e, w int32
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch x - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		w = 0
	}
e:
	return w
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if r == 0 {
		goto f
	}
	v = 2
	ac = int32(uint32(r)>>(uint(v)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	j = 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	k = 128
	af = ad<<(uint(j)%32)&48 | int32(uint32(ae)>>(uint(j)%32)) | k
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ai = ag<<(uint(v)%32)&60 | int32(uint32(ah)>>6) | k
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ak = aj&63 | k
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(ak)
	e = j
a:
	w = e
	goto e
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if l == 0 {
		goto g
	}
	q = 2
	I = int32(uint32(l)>>(uint(q)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	g = 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	h = 128
	L = J<<(uint(g)%32)&48 | int32(uint32(K)>>(uint(g)%32)) | h
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	P = N<<(uint(q)%32)&60 | int32(uint32(O)>>6) | h
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	R = Q&63 | h
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(R)
	c = g
b:
	return c
g:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if b == 0 {
		goto h
	}
	if 7 < uint32(b) {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	n = y
j:
	o = 2
	z = int32(uint32(n)>>6)&3 | b<<(uint(o)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	B = A&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(B)
	c = o
	goto b
i:
	C = int32(uint32(b)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	p = 128
	F = D<<2&60 | int32(uint32(E)>>6) | p
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	H = G&63 | p
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(H)
	c = 3
	goto b
h:
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	if f < 0 {
		n = f
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(f)
	c = 1
	goto b
f:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if d == 0 {
		goto k
	}
	if 7 < uint32(d) {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = S
m:
	t = 2
	T = int32(uint32(s)>>6)&3 | d<<(uint(t)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	V = U&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(V)
	e = t
	goto a
l:
	W = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = 128
	Z = X<<2&60 | int32(uint32(Y)>>6) | u
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ab = aa&63 | u
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(ab)
	e = 3
	goto a
k:
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if i < 0 {
		s = i
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(i)
	e = 1
	goto a
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, e, b, f, d, g, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, h, i, A, B, C, D, E, F, c int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = -131072
		k = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
		e = 8
		b = l3 + 4
	} else {
		e = 4
		b = l3
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(d)
	if f <= g {
		l = 0
		*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(l)
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		c = n
	} else {
		if d&224 == 192 {
			o = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(o)
			p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			q = int32(uint32(p)>>2) & 7
			*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(q)
			r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			c = r&63 | s<<6
		} else {
			if d&240 == 224 {
				t = 0
				*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(t)
				u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				w = int32(uint32(u)>>2) ^ 32 | v<<4
				*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(w)
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				c = x ^ -128 | y<<6
			} else {
				z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				h = 4
				i = 2
				A = int32(uint32(z)>>(uint(h)%32))&3 | g<<(uint(i)%32)&28
				*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
				B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				D = int32(uint32(B)>>(uint(i)%32))&15 | C<<(uint(h)%32)
				*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(D)
				E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
				F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				c = E&63 | F<<6
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(c)
	return e
}
func Fn1173(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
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
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	Fn1927(m, 16909167, 17872136)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d int32
	a = l0 + 1
	if uint32(l1) <= uint32(a) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if d == 0 {
		return 1
	}
a:
	return 0
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = b << 8
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if b&252 == 216 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		e = 768
		return f | g<<8&e | (c&e|d)<<10 + 65536
	}
	return c | d
}
func Fn1177(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 65535 < uint32(l0) {
		a = 4
	} else {
		a = 2
	}
	return a
}
func Fn1178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, b, d, e, g int32
	a = l0
	if 65536 <= uint32(a) {
		*(*uint8)(unsafe.Add(c, uint32(l1)+3)) = uint8(a)
		f = int32(uint32(a)>>8)&3 | 220
		*(*uint8)(unsafe.Add(c, uint32(l1)+2)) = uint8(f)
		b = int32(uint32(a)>>10) + 55232
		d = 4
	} else {
		b = a
		d = 2
	}
	e = 8
	g = b<<(uint(e)%32) | int32(uint32(b&65280)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(c, uint32(l1))) = uint16(g)
	return d
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var c, a, d, f, e, b int32
	if uint32(l1) <= uint32(l0) {
		b = l1
	} else {
		if uint32(l2) <= uint32(l1) {
			b = l1
		} else {
			c = 1
			a = l1 - base.B2i32((l1-l0)&-2147483647 == c)
			if uint32(l0+c) < uint32(a) {
				d = -2
			} else {
				d = 0
			}
			f = int32(*(*uint8)(unsafe.Add(g, uint32(a))))
			if f&252 == 220 {
				e = d
			} else {
				e = 0
			}
			b = a + e
		}
	}
	return b
}
func Fn1182(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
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
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	Fn1927(m, 16904717, 17872212)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, a, c, f, d int32
	b = 2
	a = l1 - l0
	if a < b {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+1)))
	if c&248 == 216 {
		goto b
	}
	d = b
c:
	return d
a:
	return -2
b:
	if c&220 != 216 {
		goto d
	}
	if uint32(a) <= 3 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+3)))
	if f&252 == 220 {
		return 4
	}
d:
	d = -1
	goto c
e:
	return a - 5
}
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d int32
	a = l0 + 1
	if uint32(l1) <= uint32(a) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if d == 0 {
		return 1
	}
a:
	return 0
}
func Fn1185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	c = b << 8
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b&252 == 216 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		e = 768
		return f | g<<8&e | (c&e|d)<<10 + 65536
	}
	return c | d
}
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = l0
	if 65536 <= uint32(a) {
		*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(a)
		e = int32(uint32(a)>>8)&3 | 220
		*(*uint8)(unsafe.Add(b, uint32(l1)+3)) = uint8(e)
		c = 4
		d = int32(uint32(a)>>10) + 55232
	} else {
		c = 2
		d = a
	}
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(d)
	return c
}
func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var c, a, d, f, e, b int32
	if uint32(l1) <= uint32(l0) {
		b = l1
	} else {
		c = 1
		a = l1 - base.B2i32((l1-l0)&-2147483647 == c)
		if uint32(l2) <= uint32(a+c) {
			b = a
		} else {
			if uint32(l0+1) < uint32(a) {
				d = -2
			} else {
				d = 0
			}
			f = int32(*(*uint8)(unsafe.Add(g, uint32(a)+1)))
			if f&252 == 220 {
				e = d
			} else {
				e = 0
			}
			b = a + e
		}
	}
	return b
}
func Fn1189(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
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
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	Fn1927(m, 16909184, 17872288)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, i, j, e, f, k, g, h, a int32
	c = -1
	if uint32(l1) < uint32(l0) {
		a = c
		goto a
	}
	d = l1 - l0
	if d <= 3 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = i<<16 | j<<24
	if 1114111 < uint32(e) {
		a = c
		goto a
	}
	f = 4
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if k&248 == 216 {
		goto c
	}
	g = f
d:
	if e != 0 {
		goto e
	}
	h = g
f:
	a = h
a:
	return a
b:
	return d - 5
c:
	g = -1
	goto d
e:
	h = f
	goto f
}
func Fn1191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = l0 + 3
	if uint32(l1) <= uint32(b) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f == 0 {
		return 1
	}
a:
	return 0
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 16711935
	return base.I32_rotr(a&b, int32(8)) | base.I32_rotr(a, int32(24))&b
}
func Fn1193(m *base.Module, l0 int32, l1 int32) int32 {
	return 4
}
func Fn1194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = 16711935
	*(*int32)(unsafe.Add(b, uint32(l1))) = base.I32_rotr(l0, int32(24))&a | base.I32_rotr(l0&a, int32(8))
	return 4
}
func Fn1196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a int32
	if uint32(l0) < uint32(l1) {
		b = base.I32_rem_s(l1-l0, int32(4))
		a = l1 - b
	} else {
		a = l1
	}
	return a
}
func Fn1197(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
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
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	Fn1927(m, 16904734, 17872364)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var b, c, d, e, a int32
	b = -1
	if uint32(l1) < uint32(l0) {
		a = b
		goto a
	}
	c = l1 - l0
	if c <= 3 {
		goto b
	}
	d = *(*int32)(unsafe.Add(f, uint32(l0)))
	if 1114111 < uint32(d) {
		a = b
		goto a
	}
	if d&2095104 == 55296 {
		goto c
	}
	e = 4
d:
	a = e
a:
	return a
b:
	return c - 5
c:
	e = -1
	goto d
}
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = l0 + 3
	if uint32(l1) <= uint32(b) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f == 0 {
		return 1
	}
a:
	return 0
}
func Fn1200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	return 4
}
func Fn1203(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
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
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	Fn1927(m, 16920680, 17872440)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn1207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[38]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1209(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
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
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	Fn1927(m, 16901366, 17873568)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, h, i, j, g int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	if b < 0 {
		d = -1
		if b == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[40])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|b<<8)+uint32(_consts[39]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn1212(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, b, g, c, d int32
	if uint32(l0) <= 255 {
		a = 1
		f = *(*int32)(unsafe.Add(e, uint32(l0<<2)+uint32(_consts[40])))
		if f == a {
			b = a
		} else {
			b = -400
		}
		return b
	}
	if uint32(l0) <= 65535 {
		g = int32(*(*uint8)(unsafe.Add(e, uint32(l0&255)+uint32(_consts[41]))))
		if g != 0 {
			c = 2
		} else {
			c = -400
		}
		d = c
	} else {
		d = -401
	}
	return d
}
func Fn1217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, u, l, n, d, o, e, f, g, p, q, r, h, v, c, i int32
	var j, w, s, t int32
	_ = v
	if uint32(l1) <= 14 {
		if uint32(l0) <= 127 {
			k = 1
			u = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(k)%32))+uint32(_consts[34]))))
			m.StepsLeft = a
			return int32(uint32(u)>>(uint(l1)%32)) & k
		}
		m.StepsLeft = a
		return base.B2i32(l1 == 12) | base.B2i32(l1&13 == 5)
	}
	l = l1 - 15
	if uint32(l) <= 5 {
		n = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[42])))
		d = 0
		o = n + 4
		e = *(*int32)(unsafe.Add(b, uint32(n)))
		if e != 0 {
			f = e
			g = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				p = f + g
				q = 1
				r = int32(uint32(p) >> (uint(q) % 32))
				h = *(*int32)(unsafe.Add(b, uint32(o+(p<<2|4))))
				v = base.B2i32(uint32(h) < uint32(l0))
				if uint32(h) < uint32(l0) {
					c = r + q
				} else {
					c = g
				}
				if uint32(h) < uint32(l0) {
					i = f
				} else {
					i = r
				}
				if uint32(c) < uint32(i) {
					f = i
					g = c
					continue
				}
				break
				break
			}
			j = c
		} else {
			j = d
		}
		if uint32(j) < uint32(e) {
			w = *(*int32)(unsafe.Add(b, uint32(o+j<<3)))
			s = base.B2i32(uint32(w) <= uint32(l0))
		} else {
			s = d
		}
		t = s
	} else {
		t = -6
	}
	m.StepsLeft = a
	return t
}
func Fn1218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if uint32(l0) < 15 {
		return -2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	b = l0 - 15
	if 5 < uint32(b) {
		return -6
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return 0
}
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))))
	return base.B2i32(c == 0)
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn8209(m, l1*l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1251(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn8210(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1345(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c & -65
	return 2
}
func Fn1347(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[9]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8210(m, l1)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[3]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn2890(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn2800(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2890(m, p, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn1389(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return
}
func Fn1407(m *base.Module, l0 int32) int32 {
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
func Fn1412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&12288 != 4096 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f&12288 != 4096 {
		goto a
	}
	b = 16
	g = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	if g != h {
		goto a
	}
	c = 12
	i = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	if i == j {
		d = 6
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn1422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l2
	return l0
}
func Fn1438(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l1)))
	if a&8192 != 0 {
		b = int32(uint32(a)>>15) & 127
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l1+12)))
		b = e
	}
	if b <= l2>>1 {
		c = 6
	} else {
		c = 0
	}
	return c
}
func Fn1450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if c&32 != 0 {
		b = l1 + 12
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1+20)))
		b = d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+l2<<1&-4)))
	return e
}
func Fn1451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l2 | 1 + 2
}
func Fn1452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b&8192 == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		if c != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(l1+20)))
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			return f
		}
		return 2
	}
	if b&4161536 == 0 {
		return 2
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	return d
}
func Fn1453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, g, e, f, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b&8192 == 0 {
		goto a
	}
	d = int32(uint32(b)>>15) & 127
	if d == 0 {
		goto b
	}
	e = d
	f = l1 + 12
c:
	h = *(*int32)(unsafe.Add(a, uint32(f+e<<2-4)))
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	e = c
	f = g
	goto c
a:
	c = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if c != 0 {
		goto d
	}
	return 2
b:
	return 2
}
func Fn1514(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&8192 != 0 {
		b = int32(uint32(a)>>15) & 127
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l0+12)))
		b = e
	}
	if b != 0 {
		c = 0
	} else {
		c = 6
	}
	return c
}
func Fn1601(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 4
}
func Fn1602(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, l, c, g, r, h, n, i, o, s, f, t, j, u, v int32
	var k, w, x, y, z, A, B, d, p, C int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	e = l0 + 4
	l = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
	r = m.G0
	h = r - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n == g {
		goto h
	}
	f = n
i:
	if f != 0 {
		goto j
	}
b:
	j = f
c:
	m.StepsLeft = b - 1
	u = Fn2800(m, j)
	a = m.M
	b = m.StepsLeft
	k = u
k:
	if c == 0 {
		d = c
		goto a
	}
	if c&3 != 0 {
		d = c
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	y = *(*int32)(unsafe.Add(a, uint32(x+36)))
	if y == k {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if z&128 == 0 {
		d = c
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&31 != 30 {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = B
a:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	p = l + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(p) < uint32(C) {
		e = e + 4
		l = p
		goto g
	}
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(f+328)))
	k = v
	goto k
h:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	if i == 0 {
		j = g
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if o == 0 {
		j = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(o+12)))
	f = s
	goto i
j:
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if t == 0 {
		goto l
	}
	goto b
	goto b
}
func Fn1688(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var r, aF, aG, k, s, l, t, b, n, u, v, f, aH int32
	var w, x, y, z, A, B, o, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, p, T, U, V, c, aI, W, aJ, X int64
	var aK, Y, aL, Z, aM, aa, aN, ab, aO, q, ac, g, ad, ae, h, af int64
	var d, ag, ah, i, ai, aj, ak, al, j, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r&16384 == 0 {
		goto g
	}
	k = l0 + 12
	s = int32(uint32(r)>>15) & 511
h:
	l = s << 2
	w = *(*int64)(unsafe.Add(a, _consts[44]))
	x = w ^ 7816392313619706465
	y = w ^ 8317987319222330741
	t = l & -8
	b = k + t
	z = *(*int64)(unsafe.Add(a, _consts[45]))
	A = z ^ 8387220255154660723
	B = z ^ 7237128888997146477
	if t != 0 {
		goto i
	}
	p = B
	T = x
	U = y
	V = A
j:
	c = base.I64_extend_i32_u(l) << 56
	switch l&7 - 1 {
	case 0:
		ab = c
		goto a
	case 1:
		aa = c
		goto b
	case 2:
		Z = c
		goto c
	case 3:
		Y = c
		goto d
	case 4:
		X = c
		goto e
	case 5:
		W = c
		goto f
	case 6:
		goto k
	default:
		q = c
	}
l:
	ac = q ^ V
	g = 16
	ad = T + ac
	ae = base.I64_rotl(ac, g) ^ ad
	h = 21
	af = p + U
	d = 32
	ag = ae + base.I64_rotl(af, d)
	ah = base.I64_rotl(ae, h) ^ ag
	i = 13
	ai = af ^ base.I64_rotl(p, i)
	aj = ad + ai
	ak = base.I64_rotl(aj, d) ^ 255 + ah
	al = base.I64_rotl(ah, g) ^ ak
	j = 17
	am = aj ^ base.I64_rotl(ai, j)
	an = am + (q ^ ag)
	ao = base.I64_rotl(an, d) + al
	ap = base.I64_rotl(al, h) ^ ao
	aq = an ^ base.I64_rotl(am, i)
	ar = aq + ak
	as = base.I64_rotl(ar, d) + ap
	at = base.I64_rotl(ap, g) ^ as
	au = base.I64_rotl(aq, j) ^ ar
	av = au + ao
	aw = base.I64_rotl(av, d) + at
	ax = base.I64_rotl(at, h) ^ aw
	ay = base.I64_rotl(au, i) ^ av
	az = ay + as
	aA = base.I64_rotl(az, d) + ax
	aB = base.I64_rotl(ay, j) ^ az
	aC = base.I64_rotl(aB, i) ^ (aB + aw)
	aD = aC + aA
	aE = base.I64_rotl(base.I64_rotl(ax, g)^aA, h) ^ base.I64_rotl(aC, j) ^ base.I64_rotl(aD, d) ^ aD
	v = base.I32_wrap_i64(int64(uint64(aE)>>(uint(d)%64)) ^ aE)
	f = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = e
	return (int32(uint32(v)>>(uint(f)%32))&1073741824|(int32(uint32(aH)>>13)&f^v&1073741823))<<(uint(f)%32) | f
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = aF
	s = aG
	goto h
i:
	n = k
	o = B
	C = x
	D = y
	E = A
m:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	F = *(*int64)(unsafe.Add(a, uint32(n)))
	G = F ^ E
	H = G + C
	I = o + D
	J = I ^ base.I64_rotl(o, int64(13))
	K = H + J
	L = K ^ base.I64_rotl(J, int64(17))
	N = base.I64_rotl(G, int64(16)) ^ H
	O = 32
	P = N + base.I64_rotl(I, O)
	Q = base.I64_rotl(N, int64(21)) ^ P
	R = base.I64_rotl(K, O)
	S = F ^ P
	u = n + 8
	if u != b {
		n = u
		o = L
		C = R
		D = S
		E = Q
		goto m
	}
	p = L
	T = R
	U = S
	V = Q
	goto j
a:
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = ab | aO
	goto l
b:
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ab = aN<<8 | aa
	goto a
c:
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	aa = aM<<16 | Z
	goto b
d:
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	Z = aL<<24 | Y
	goto c
e:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	Y = aK<<32 | X
	goto d
f:
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	X = aJ<<40 | W
	goto e
k:
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	W = aI<<48 | c
	goto f
}
func Fn1690(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return int32(uint32(a)>>13) & 1
}
func Fn1694(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d, g int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&16384 == b {
		goto a
	}
	if c&16744448 == 0 {
		goto b
	}
	d = l0 + 12
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	return (b - g&1) & 6
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = f
	goto c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		goto d
	}
	return 0
b:
	return 0
}
func Fn1695(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&16384 == 0 {
		goto b
	}
	if b&16744448 == 0 {
		goto a
	}
	c = l0 + 12
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g&1 != 0 {
		d = 0
		goto d
	}
a:
	d = 6
d:
	return d
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = f
	goto c
}
func Fn1701(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 6
	return
}
func Fn1706(m *base.Module, l0 int32) {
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
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bV = Fn2800(m, Q)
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
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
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
	b5 = Fn2800(m, V)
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
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	cf = Fn2800(m, aa)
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
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	cA = Fn2800(m, al)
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
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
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
	cK = Fn2800(m, aq)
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
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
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
	cU = Fn2800(m, av)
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
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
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
	c4 = Fn2800(m, aA)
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
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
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
	de = Fn2800(m, aF)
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
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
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
	do = Fn2800(m, aK)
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
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bA = Fn2800(m, E)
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
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	D = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bz = *(*int32)(unsafe.Add(a, _consts[3]))
	if bz == 0 {
		goto aQ
	}
	goto aO
P:
	H = 0
	bI = m.G0
	I = bI - 16
	m.G0 = I
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bL = Fn2800(m, K)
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
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	J = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	if bK == 0 {
		goto aW
	}
	goto aU
aX:
	bW = *(*int32)(unsafe.Add(a, uint32(r+328)))
	R = bW
	goto V
R:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	if bU == 0 {
		goto aX
	}
	goto U
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(s+328)))
	W = b6
	goto aa
W:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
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
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	if b4 == 0 {
		goto aY
	}
	goto Z
aZ:
	cg = *(*int32)(unsafe.Add(a, uint32(t+328)))
	ab = cg
	goto af
ab:
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ce = *(*int32)(unsafe.Add(a, _consts[3]))
	if ce == 0 {
		goto aZ
	}
	goto ae
ag:
	ad = 0
	cn = m.G0
	ae = cn - 16
	m.G0 = ae
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	cq = Fn2800(m, ag)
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
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	af = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	if cp == 0 {
		goto a5
	}
	goto a3
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(v+328)))
	am = cB
	goto am
ai:
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cz = *(*int32)(unsafe.Add(a, _consts[3]))
	if cz == 0 {
		goto a6
	}
	goto al
a7:
	cL = *(*int32)(unsafe.Add(a, uint32(w+328)))
	ar = cL
	goto ar
an:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if cJ == 0 {
		goto a7
	}
	goto aq
a8:
	cV = *(*int32)(unsafe.Add(a, uint32(x+328)))
	aw = cV
	goto aw
as:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cT = *(*int32)(unsafe.Add(a, _consts[3]))
	if cT == 0 {
		goto a8
	}
	goto av
a9:
	c5 = *(*int32)(unsafe.Add(a, uint32(y+328)))
	aB = c5
	goto aB
ax:
	az = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c3 = *(*int32)(unsafe.Add(a, _consts[3]))
	if c3 == 0 {
		goto a9
	}
	goto aA
ba:
	df = *(*int32)(unsafe.Add(a, uint32(z+328)))
	aG = df
	goto aG
aC:
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dd = *(*int32)(unsafe.Add(a, _consts[3]))
	if dd == 0 {
		goto ba
	}
	goto aF
bb:
	dp = *(*int32)(unsafe.Add(a, uint32(A+328)))
	aL = dp
	goto aK
aH:
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dn = *(*int32)(unsafe.Add(a, _consts[3]))
	if dn == 0 {
		goto bb
	}
	goto C
	goto C
}
func Fn1715(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[46]))
	return a
}
func Fn1716(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn1717(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[48]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn1721(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[49])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn1731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[9]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8210(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 2
c:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[3]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn2890(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn2800(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2890(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == 0 {
	} else {
		if l1&1 != 0 {
		} else {
			m.StepsLeft = a - 1
			Fn2967(m, l1)
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn1733(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, j, f, c, g, d, k, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if e != 0 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if 5 <= uint32(b) {
			j = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[10])))
			f = j << 2
		} else {
			f = 0
		}
		c = int32(int64(f)+int64(int32(12)<<(uint(b)%32))) + 100
	} else {
		c = 76
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if g != 0 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		if 5 <= uint32(d) {
			k = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[10])))
			h = k << 2
		} else {
			h = 0
		}
		i = int32(int64(h)+int64(int32(12)<<(uint(d)%32))) + 24 + c
	} else {
		i = c
	}
	return i
}
func Fn1738(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+78))))
	if d&12 == 4 {
		c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
		e = *(*int32)(unsafe.Add(b, uint32(c+12)))
		m.StepsLeft = a - 1
		Fn2893(m, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2893(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l1 == 0 {
		m.StepsLeft = a - 1
		Fn2967(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn1751(m *base.Module, l0 int64) int32 {
	a := m.M
	var f, b, c, d, g, h, e int32
	var i int64
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		e = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		g = *(*int32)(unsafe.Add(a, uint32(d+28)))
		h = *(*int32)(unsafe.Add(a, uint32(g+12)))
		e = h
	}
	i = *(*int64)(unsafe.Add(a, uint32(e+8)))
	m.G0 = b + 16
	return base.B2i32(l0 == i)
}
func Fn1844(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn1845(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn1915(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	return a & 16777215
}
func Fn1916(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+71))))
	return a & 1
}
func Fn1926(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, e, f, a int32
	b = 0
	if l0 < b {
		a = b
	} else {
		c = l0 & 16777215
		e = *(*int32)(unsafe.Add(d, _consts[50]))
		if e <= c {
			a = 0
		} else {
			f = *(*int32)(unsafe.Add(d, uint32(c<<4)+uint32(_consts[51])))
			a = f
		}
	}
	return a
}
func Fn1930(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	c = *(*int32)(unsafe.Add(a, uint32(b&16777215<<4)+uint32(_consts[52])))
	return base.B2i32(c == 0)
}
func Fn1937(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+72)))
	return a & 1
}
func Fn1950(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[53]))
	if b == l0 {
		return 16939730
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	return c
}
func Fn1964(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 127 {
		b = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+uint32(_consts[54]))))
		a = b
	} else {
		a = l0
	}
	return a
}
func Fn1967(m *base.Module) int32 {
	b := m.M
	var c, d, e, f, g, a int32
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[55]))
	if d < c {
		a = c
	} else {
		e = d & 16777215
		f = *(*int32)(unsafe.Add(b, _consts[50]))
		if f <= e {
			a = 0
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(e<<4)+uint32(_consts[51])))
			a = g
		}
	}
	return a
}
func Fn1972(m *base.Module) int32 {
	a := m.M
	var b, e, f, g, h, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[56]))
	if b != 0 {
		d = b
	} else {
		e = *(*int32)(unsafe.Add(a, _consts[57]))
		if e < 0 {
			d = b
		} else {
			f = e & 16777215
			g = *(*int32)(unsafe.Add(a, _consts[50]))
			if f < g {
				h = *(*int32)(unsafe.Add(a, uint32(f<<4)+uint32(_consts[51])))
				c = h
			} else {
				c = 0
			}
			*(*int32)(unsafe.Add(a, _consts[56])) = c
			d = c
		}
	}
	return d
}
func Fn1985(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn2139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 10
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn2148(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[58]))))
	return int32(uint32(a)>>3) & 1
}
func Fn2155(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	return d
}
func Fn2170(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	return d
}
func Fn2184(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, d, f, g int32
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(d+28)))
	g = *(*int32)(unsafe.Add(a, uint32(f+244)))
	m.G0 = b + c
	return g
}
func Fn2192(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aN, v, Z, w, aa, aO, o, aP, x, aQ, aR, y, f, aS, aT int32
	var aU, aV, aW, ab, c, z, aX, A, aY, B, ac, C, ad, aZ, p, a0 int32
	var D, a1, a2, E, g, a3, a4, a5, a6, a7, ae, a8, d, q, a9, af int32
	var ag, F, ba, ah, G, ai, aj, h, l, ak, H, bb, al, bc, I, bd int32
	var am, be, an, ao, bf, ap, bg, bh, aq, ar, J, bi, K, bj, L, as int32
	var N, at, bk, r, bl, O, bm, bn, P, i, bo, bp, bq, br, bs, au int32
	var av, aw, Q, bt, R, ax, S, ay, bu, s, bv, T, bw, bx, U, j int32
	var by, bz, bA, bB, bC, az, bD, e, t, bE, aA, aB, V, bF, aC, W int32
	var aD, aE, k, n, aF, X, bG, aG, bH, Y, bI, aH, bJ, aI, aJ, bK int32
	var aK, bL, bM, aL, aM int32
	u = 0
	aN = m.G0
	v = aN - 16
	m.G0 = v
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if Z == u {
		goto r
	}
	o = Z
s:
	if o != 0 {
		goto t
	}
u:
	x = o
e:
	m.StepsLeft = b - 1
	aQ = Fn2800(m, x)
	a = m.M
	b = m.StepsLeft
	y = aQ
v:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if f == 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if aS == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+36)))
	if aU == y {
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if aV&128 == 0 {
		goto a
	}
f:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW&31 != 30 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ab == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = ab
a:
	m.G0 = v + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	if c == 0 {
		goto g
	}
	z = c + 12
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if aX != 0 {
		goto w
	}
	a8 = m.G0
	d = a8 - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if q == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+52)))
	af = 2
	ag = q + a9<<(uint(af)%32)
	F = *(*int32)(unsafe.Add(a, uint32(c+56)))
	ba = *(*int32)(unsafe.Add(a, uint32(F+4)))
	ah = (ba - q) >> (uint(af) % 32)
	if 0 < ah {
		goto x
	}
y:
	if F == ag {
		goto h
	}
	h = F
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ak = 12
	m.StepsLeft = b - 1
	Fn2882(m, h+ak)
	a = m.M
	b = m.StepsLeft
	H = h + 8
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bb
	m.StepsLeft = b - 1
	Fn2882(m, d+ak)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if al != bc {
		goto A
	}
B:
	I = h + 20
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd
	m.StepsLeft = b - 1
	Fn2882(m, d+8)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if am != be {
		goto C
	}
D:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if an&2 != 0 {
		goto i
	}
	ao = 4
	bf = *(*int32)(unsafe.Add(a, uint32(l-ao)))
	ap = bf & -4
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bg&ao != 0 {
		goto E
	}
	aq = an
F:
	if aq&4 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2882(m, l+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2882(m, l-8)
	a = m.M
	b = m.StepsLeft
i:
	ar = h + 28
	if ar != ag {
		h = ar
		goto z
	}
h:
	m.StepsLeft = b - 1
	Fn2882(m, c+108)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2882(m, c+140)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2882(m, c+144)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
g:
	J = l0 + 12
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if bi != 0 {
		goto G
	}
H:
	av = 16
	aw = l0 + av
	Q = 0
	bt = m.G0
	R = bt - av
	m.G0 = R
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	if ax == Q {
		goto I
	}
	s = ax
J:
	if s != 0 {
		goto K
	}
L:
	T = s
j:
	m.StepsLeft = b - 1
	bw = Fn2800(m, T)
	a = m.M
	b = m.StepsLeft
	U = bw
M:
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	if j == 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if by == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+36)))
	if bA == U {
		goto k
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if bB&128 == 0 {
		goto b
	}
k:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if bC&31 != 30 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if az == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = az
b:
	m.G0 = R + 16
	bD = m.G0
	e = bD - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if t == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aA = 2
	aB = t + bE<<(uint(aA)%32)
	V = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bF = *(*int32)(unsafe.Add(a, uint32(V+4)))
	aC = (bF - t) >> (uint(aA) % 32)
	if 0 < aC {
		goto N
	}
O:
	if V == aB {
		goto l
	}
	k = V
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aF = 12
	m.StepsLeft = b - 1
	Fn2882(m, k+aF)
	a = m.M
	b = m.StepsLeft
	X = k + 8
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bG
	m.StepsLeft = b - 1
	Fn2882(m, e+aF)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if aG != bH {
		goto Q
	}
R:
	Y = k + 20
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bI
	m.StepsLeft = b - 1
	Fn2882(m, e+8)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aH != bJ {
		goto S
	}
T:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if aI&2 != 0 {
		goto m
	}
	aJ = 4
	bK = *(*int32)(unsafe.Add(a, uint32(n-aJ)))
	aK = bK & -4
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bL&aJ != 0 {
		goto U
	}
	aL = aI
V:
	if aL&4 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn2882(m, n+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2882(m, n-8)
	a = m.M
	b = m.StepsLeft
m:
	aM = k + 28
	if aM != aB {
		k = aM
		goto P
	}
l:
	m.StepsLeft = b - 1
	Fn2882(m, l0+108)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2882(m, l0+140)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2882(m, l0+144)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 16
	m.StepsLeft = b
	return
W:
	aR = *(*int32)(unsafe.Add(a, uint32(o+328)))
	y = aR
	goto v
r:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	if w == 0 {
		x = u
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if aa == 0 {
		x = u
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	o = aO
	goto s
t:
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	if aP == 0 {
		goto W
	}
	goto u
w:
	A = 0
	aY = m.G0
	B = aY - 16
	m.G0 = B
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if ac == A {
		goto X
	}
	p = ac
Y:
	if p != 0 {
		goto Z
	}
aa:
	D = p
n:
	m.StepsLeft = b - 1
	a1 = Fn2800(m, D)
	a = m.M
	b = m.StepsLeft
	E = a1
ab:
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if a3 == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+36)))
	if a5 == E {
		goto o
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if a6&128 == 0 {
		goto c
	}
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a7&31 != 30 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ae == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
c:
	m.G0 = B + 16
	goto g
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(p+328)))
	E = a2
	goto ab
X:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	if C == 0 {
		D = A
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if ad == 0 {
		D = A
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	p = aZ
	goto Y
Z:
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a0 == 0 {
		goto ac
	}
	goto aa
x:
	G = q
	ai = ah
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn2882(m, G)
	a = m.M
	b = m.StepsLeft
	aj = ai - 1
	if aj != 0 {
		G = G + 4
		ai = aj
		goto ad
	}
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(H))) = al
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(I))) = am
	goto D
E:
	m.StepsLeft = b - 1
	Fn2882(m, ap+4)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = bh
	goto F
G:
	K = 0
	bj = m.G0
	L = bj - 16
	m.G0 = L
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if as == K {
		goto ae
	}
	r = as
af:
	if r != 0 {
		goto ag
	}
ah:
	O = r
p:
	m.StepsLeft = b - 1
	bm = Fn2800(m, O)
	a = m.M
	b = m.StepsLeft
	P = bm
ai:
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	if i == 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if bo == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+36)))
	if bq == P {
		goto q
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if br&128 == 0 {
		goto d
	}
q:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if bs&31 != 30 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if au == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au
d:
	m.G0 = L + 16
	goto H
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(r+328)))
	P = bn
	goto ai
ae:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	if N == 0 {
		O = K
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if at == 0 {
		O = K
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(at+12)))
	r = bk
	goto af
ag:
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	if bl == 0 {
		goto aj
	}
	goto ah
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(s+328)))
	U = bx
	goto M
I:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	if S == 0 {
		T = Q
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if ay == 0 {
		T = Q
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	s = bu
	goto J
K:
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	if bv == 0 {
		goto ak
	}
	goto L
N:
	W = t
	aD = aC
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn2882(m, W)
	a = m.M
	b = m.StepsLeft
	aE = aD - 1
	if aE != 0 {
		W = W + 4
		aD = aE
		goto al
	}
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH
	goto T
U:
	m.StepsLeft = b - 1
	Fn2882(m, aK+4)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = bM
	goto V
}
func Fn2193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, j, f, D, E, F, n, G, o, H, I, J, p, g, q int32
	var K, L, N, r, O, s, t, P, b, u, e, k, h, Q, R, S int32
	var v, T, w, U, V, W, x, i, y, X, Y, Z, z, aa, A, B int32
	var ab, c, C int32
	var ac, ad, ae, af int64
	if l0 == 0 {
		goto c
	}
	l = l0 + 140
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	j = 1
	if d == 0 {
		b = j
		goto a
	}
	if d&3 != 0 {
		b = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if D == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if E == l1 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if F&128 == 0 {
		b = j
		goto a
	}
d:
	n = 0
	ac = *(*int64)(unsafe.Add(a, uint32(f+8)))
	G = *(*int32)(unsafe.Add(a, uint32(f+4)))
	o = base.I32_wrap_i64(int64(uint64(ac*base.I64_extend_i32_u(d-G)) >> 48))
	H = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(o)>>3)&8188+316)))
	if int32(uint32(H)>>(uint(o)%32))&1 == n {
		b = n
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+776))))
	if I != 1 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if J&32 != 0 {
		b = 1
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+780)))
	g = *(*int32)(unsafe.Add(a, uint32(p&-65536)))
	q = g + 28
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	L = K | 2
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(L)
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+776))) = uint8(N)
	r = 1
	ad = *(*int64)(unsafe.Add(a, uint32(g+8)))
	O = *(*int32)(unsafe.Add(a, uint32(g+4)))
	s = base.I32_wrap_i64(int64(uint64(ad*base.I64_extend_i32_u(p-O)) >> 48))
	t = g + int32(uint32(s)>>3)&8188 + 1084
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = int32(int64(P) | int64(r<<(uint(s)%32)))
	b = r
a:
	u = b
g:
	if u != 0 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l))) = 42949672970
c:
	return
f:
	u = 1
	goto g
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	k = 1
	if e == 0 {
		c = k
		goto b
	}
	if e&3 != 0 {
		c = k
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if Q == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if R == l1 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if S&128 == 0 {
		c = k
		goto b
	}
e:
	v = 0
	ae = *(*int64)(unsafe.Add(a, uint32(h+8)))
	T = *(*int32)(unsafe.Add(a, uint32(h+4)))
	w = base.I32_wrap_i64(int64(uint64(ae*base.I64_extend_i32_u(e-T)) >> 48))
	U = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(w)>>3)&8188+316)))
	if int32(uint32(U)>>(uint(w)%32))&1 == v {
		c = v
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+776))))
	if V != 1 {
		goto j
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if W&32 != 0 {
		c = 1
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+780)))
	i = *(*int32)(unsafe.Add(a, uint32(x&-65536)))
	y = i + 28
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Y = X | 2
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(Y)
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+776))) = uint8(Z)
	z = 1
	af = *(*int64)(unsafe.Add(a, uint32(i+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
	A = base.I32_wrap_i64(int64(uint64(af*base.I64_extend_i32_u(x-aa)) >> 48))
	B = i + int32(uint32(A)>>3)&8188 + 1084
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(ab) | int64(z<<(uint(A)%32)))
	c = z
b:
	C = c
k:
	if C != 0 {
		goto c
	}
	goto i
j:
	C = 1
	goto k
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, d, a int32
	b = 0
	if l0&255 == 14 {
		a = b
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l0&3 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	if d&31 == 20 {
		a = b
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, uint32(l2))) = 0
	a = 1
a:
	return a
}
func Fn2335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l1+8)))
	if b != 2 {
		a = l1
	} else {
		a = 0
	}
	return a
}
func Fn2339(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn2340(m *base.Module, l0 int32) int32 {
	return 8
}
func Fn2341(m *base.Module, l0 int32) int32 {
	return 4
}
func Fn2350(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[61]))
	return base.B2i32(int32(uint32(a)>>(uint(l0)%32))&1 == 0)
}
func Fn2362(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0&1 != 0 {
		m.StepsLeft = a
		return l0<<8 | 14
	}
	m.StepsLeft = a - 1
	b = Fn6298(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2366(m *base.Module) {
	a := m.M
	switch int32(-3) {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[62])) = 28
	default:
		*(*int32)(unsafe.Add(a, _consts[63])) = 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d-b)))
	return base.B2i32(e == 2)
}
func Fn2479(m *base.Module) int32 {
	d := m.M
	var e, b, a, c int32
	e = m.G0
	b = 16
	a = e - b
	m.G0 = a
	c = *(*int32)(unsafe.Add(d, _consts[1]))
	*(*int32)(unsafe.Add(d, uint32(a)+12)) = c
	m.G0 = a + b
	return c
}
func Fn2495(m *base.Module) int32 {
	c := m.StepsLeft
	a := m.M
	var d, q, j, e, k, r, f, l, g, n, s, h, o, p, i, t int32
	var b int32
	d = 0
	q = m.G0
	j = 16
	e = q - j
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	r = *(*int32)(unsafe.Add(a, uint32(k+8)))
	f = *(*int32)(unsafe.Add(a, uint32(r+j)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l & 2147418113
	if g == 858980353 {
		b = d
	} else {
		if g == 1145307137 {
			b = d
		} else {
			if l&2 == 0 {
				n = f
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					s = *(*int32)(unsafe.Add(a, uint32(n-4)))
					h = s & -4
					o = *(*int32)(unsafe.Add(a, uint32(h)))
					if o&2 == 0 {
						n = h
						continue
					}
					break
					break
				}
				p = h
				i = o & 2147418113
			} else {
				p = f
				i = g
			}
			if i == 858980353 {
				b = d
			} else {
				if i == 1145307137 {
					b = d
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(p-4)))
					b = t
				}
			}
		}
	}
	m.G0 = e + 16
	m.StepsLeft = c
	return base.B2i32(b != 0)
}
func Fn2496(m *base.Module) int32 {
	a := m.M
	var e, c, b, d, f, g, h int32
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	g = *(*int32)(unsafe.Add(a, uint32(f+c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	m.G0 = b + 16
	return int32(uint32(h)>>10) & 1
}
func Fn2503(m *base.Module) int32 {
	c := m.StepsLeft
	a := m.M
	var s, n, f, o, t, g, u, h, i, v, w, j, x, p, d, e int32
	var y, k, z, q, b, l, A, B, r int32
	s = m.G0
	n = 16
	f = s - n
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	t = *(*int32)(unsafe.Add(a, uint32(o+8)))
	g = *(*int32)(unsafe.Add(a, uint32(t+n)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u&2 == 0 {
		goto b
	}
	p = g
c:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if e == d {
		b = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	switch int32(uint32(y)>>12)&31 - 2 {
	case 0:
		goto d
	default:
		b = d
	case 4:
		goto e
	}
a:
	l = b
f:
	if l != 0 {
		goto g
	}
	r = 0
h:
	m.G0 = f + 16
	m.StepsLeft = c
	return r
b:
	h = g
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if i != 0 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(h-4)))
	j = w & -4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x&2 == 0 {
		h = j
		goto i
	}
	p = j
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v&126976 == 24576 {
		b = i
		goto a
	}
	goto k
d:
	k = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if k == 0 {
		b = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z&126976 == 24576 {
		goto l
	}
	q = 0
m:
	b = q
	goto a
e:
	l = e
	goto f
l:
	q = k
	goto m
g:
	A = *(*int32)(unsafe.Add(a, uint32(l+8)))
	B = *(*int32)(unsafe.Add(a, uint32(A+32)))
	r = B
	goto h
}
func Fn2504(m *base.Module) int32 {
	c := m.StepsLeft
	a := m.M
	var s, n, f, o, t, g, u, h, i, v, w, j, x, p, d, e int32
	var y, k, z, q, b, l, A, r int32
	s = m.G0
	n = 16
	f = s - n
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	t = *(*int32)(unsafe.Add(a, uint32(o+8)))
	g = *(*int32)(unsafe.Add(a, uint32(t+n)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u&2 == 0 {
		goto b
	}
	p = g
c:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if e == d {
		b = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	switch int32(uint32(y)>>12)&31 - 2 {
	case 0:
		goto d
	default:
		b = d
	case 4:
		goto e
	}
a:
	l = b
f:
	if l != 0 {
		goto g
	}
	r = 0
h:
	m.G0 = f + 16
	m.StepsLeft = c
	return r
b:
	h = g
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if i != 0 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(h-4)))
	j = w & -4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x&2 == 0 {
		h = j
		goto i
	}
	p = j
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v&126976 == 24576 {
		b = i
		goto a
	}
	goto k
d:
	k = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if k == 0 {
		b = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z&126976 == 24576 {
		goto l
	}
	q = 0
m:
	b = q
	goto a
e:
	l = e
	goto f
l:
	q = k
	goto m
g:
	A = *(*int32)(unsafe.Add(a, uint32(l+12)))
	r = A
	goto h
}
func Fn2505(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var u, g, d, v, h, i, w, j, k, x, y, l, z, p, e, f int32
	var A, n, B, q, c, o, C, r, s, D, E, t int32
	u = m.G0
	g = u - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn2512(m *base.Module) int32 {
	b := m.M
	var e, c, a, d, f int32
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	f = *(*int32)(unsafe.Add(b, uint32(d+76)))
	m.G0 = a + c
	return f
}
func Fn2516(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var t, h, b, i, u, v, n, o, e, j, w, x, p, y, z, k int32
	var f, A, q, c, r, g, B, s, l int32
	t = m.G0
	h = t - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	i = 2
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	n = u + v<<(uint(i)%32)
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if uint32(o) < uint32(n) {
		goto e
	}
f:
	c = 0
a:
	if c != 0 {
		goto g
	}
	r = b + 76
h:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if g == 0 {
		l = i
		goto c
	}
	if g&3 != 0 {
		l = i
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B&31 != 1 {
		goto i
	}
	s = g
j:
	l = s
c:
	m.G0 = h + 16
	m.StepsLeft = d
	return l
e:
	e = o
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+16)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w&128 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+8)))
	p = 4
	y = *(*int32)(unsafe.Add(a, uint32(x+p)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+84))))
	switch z&31 - p {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
b:
	q = e + 28
	if uint32(q) < uint32(n) {
		e = q
		goto k
	}
	goto f
m:
	k = j - 12
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if f == 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A&31 == 26 {
		goto b
	}
	c = k
	goto a
l:
	c = j - 12
	goto a
d:
	if f&1 == 0 {
		c = k
		goto a
	}
	goto b
g:
	r = c
	goto h
i:
	s = 2
	goto j
}
func Fn2520(m *base.Module, l0 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	E = Fn6298(m, i)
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
func Fn2544(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = l0
	return
}
func Fn2548(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[9]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8210(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 2
c:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[3]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn2890(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn2800(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2890(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn2615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, k, l, r, n, g, c, o, h, i, j, d, p, e, f int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 4
	l = *(*int32)(unsafe.Add(a, uint32(q+k)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(r+k)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if c == 0 {
		e = g
		f = c
		goto a
	}
	if g != c {
		e = g
		f = c
		goto a
	}
	o = 1
	h = l + o
	i = n + o
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		e = j
		f = d
		goto a
	}
	p = 1
	if j == d {
		h = h + p
		i = i + p
		goto b
	}
	e = j
	f = d
a:
	m.StepsLeft = b
	return f - e
}
func Fn2648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, e, d, c int32
	if uint32(l1) <= uint32(l0) {
		c = l0
		goto a
	}
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	if e != 47 {
		c = b
		goto a
	}
	d = b + 1
	if d != l1 {
		b = d
		goto b
	}
	c = l1
a:
	m.StepsLeft = a
	return c
}
func Fn2655(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(a == 47)
}
func Fn2778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = 52
	return -1
}
func Fn2780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = 58
	return -1
}
func Fn2787(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = 52
	return -1
}
func Fn2788(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = 58
	return -1
}
func Fn2790(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = 28
	return -1
}
func Fn2800(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	d = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	b = e + 616
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		c = b
		goto d
	}
	goto b
c:
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g+32)))
	i = *(*int32)(unsafe.Add(a, uint32(h+328)))
	return i
}
func Fn2810(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b+16))))
	return c
}
func Fn2821(m *base.Module) {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[1]))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	} else {
	}
	m.G0 = a + 16
	return
}
func Fn2846(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, b int32
	d = *(*int32)(unsafe.Add(c, uint32(l1)))
	a = *(*int32)(unsafe.Add(c, uint32(d+44)))
	if uint32(l0) < uint32(a) {
		b = -1
	} else {
		b = base.B2i32(uint32(a+65536) <= uint32(l0))
	}
	return b
}
func Fn2851(m *base.Module, l0 int32) int32 {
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
	Fn8210(m, h)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	m.StepsLeft = a - 1
	Fn8210(m, i)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	m.StepsLeft = a - 1
	Fn8210(m, j)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(l0+32)))
	m.StepsLeft = a - 1
	Fn8210(m, k)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	m.StepsLeft = a - 1
	Fn8210(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn2853(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	if a&31 != 26 {
		goto a
	}
	if a&127002 == 53274 {
		goto a
	}
	if a&131072 != 0 {
		goto b
	}
	b = 1610612736
c:
	return b
a:
	d = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	return d
b:
	b = 1879048193
	goto c
}
func Fn2856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+77))))
	if b == 1 {
		c = *(*int32)(unsafe.Add(a, uint32(l3)))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0+72))))
		*(*int32)(unsafe.Add(a, uint32(l3))) = c + d<<2 + 4
	} else {
	}
	return
}
func Fn2858(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, e, f, b int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = m.G0
	*(*int32)(unsafe.Add(c, uint32(a+12))) = e - 4
	f = *(*int32)(unsafe.Add(c, uint32(a)+12))
	if uint32(l0) < uint32(f) {
		b = 1
	} else {
		b = -1
	}
	*(*int32)(unsafe.Add(c, _consts[65])) = b
	m.G0 = a + 16
	return b
}
func Fn2859(m *base.Module, l0 int32) int32 {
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
func Fn2883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, c, f, g, h, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
func Fn2894(m *base.Module, l0 int32) {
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
	A = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	t = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	if aA == 0 {
		goto q
	}
	goto h
i:
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	C = aC + 616
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD != 0 {
		D = C
		goto l
	}
	goto j
k:
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn2902(m *base.Module) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[1]))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	} else {
	}
	m.G0 = a + 16
	return 0
}
func Fn2904(m *base.Module, l0 int32, l1 int32) {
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
func Fn2912(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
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
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	Fn2921(m)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn2914(m *base.Module) int32 {
	a := m.M
	var d, o, e, g, f, h, p, b, q, c, r, s, i, t, u, v int32
	var w, j, x, k, y, l, n, z int32
	d = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	n = 16
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	m.G0 = e + n
	return int32(uint32(z) >> 7)
l:
	y = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = y
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q == 0 {
		goto l
	}
	goto e
f:
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	i = s + 616
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t != 0 {
		j = i
		goto i
	}
	goto g
h:
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(u+32)))
	w = *(*int32)(unsafe.Add(a, uint32(v+328)))
	k = w
	goto j
}
func Fn2916(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	g = *(*int32)(unsafe.Add(a, uint32(f+36)))
	h = *(*int32)(unsafe.Add(a, uint32(g+1404)))
	m.G0 = b + 16
	return h
}
func Fn2917(m *base.Module) int32 {
	a := m.M
	var c, d, f, g, h, i, j, e, k, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == c {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(d+584)))
	if h != 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[66]))
	if i != 0 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, f, j, g, k, o, e, p, h, q, r, i, s, t, u int32
	var v, w, x, c, l int32
	d = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == d {
		goto d
	}
	e = j
e:
	if e != 0 {
		goto f
	}
g:
	h = e
b:
	m.StepsLeft = b - 1
	q = Fn2800(m, h)
	a = m.M
	b = m.StepsLeft
	i = q
h:
	if l1 == 0 {
		c = l1
		goto a
	}
	if l1&3 != 0 {
		c = l1
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		c = l1
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w&31 != 30 {
		c = l1
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	c = x
a:
	m.G0 = f + 16
	if c != l1 {
		goto i
	}
	l = d
j:
	m.StepsLeft = b
	return l
k:
	r = *(*int32)(unsafe.Add(a, uint32(e+328)))
	i = r
	goto h
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	e = o
	goto e
f:
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn2923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, n, f, j, g, k, o, d, p, h, q, r, i, b, s, t int32
	var u, v, w, l int32
	e = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == e {
		goto e
	}
	d = j
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = c - 1
	q = Fn2800(m, h)
	a = m.M
	c = m.StepsLeft
	i = q
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w&31 != 30 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if l == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
a:
	m.G0 = f + 16
	m.StepsLeft = c
	return 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = r
	goto h
e:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = o
	goto f
g:
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn2924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, i, r, j, s, y, e, z, k, A, B, l, C, D, E int32
	var F, G, H, c, f, I, n, t, o, u, J, g, K, p, L, N int32
	var q, O, P, Q, R, S, T, d, v, w int32
	h = 0
	x = m.G0
	i = x - 16
	m.G0 = i
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r == h {
		goto g
	}
	e = r
h:
	if e != 0 {
		goto i
	}
j:
	k = e
c:
	m.StepsLeft = b - 1
	A = Fn2800(m, k)
	a = m.M
	b = m.StepsLeft
	l = A
k:
	if l0 == 0 {
		c = l0
		goto a
	}
	if l0&3 != 0 {
		c = l0
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if E == l {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if F&128 == 0 {
		c = l0
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G&31 != 30 {
		c = l0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = H
a:
	m.G0 = i + 16
	if c == l0 {
		goto l
	}
	w = 4
m:
	m.StepsLeft = b
	return w
n:
	B = *(*int32)(unsafe.Add(a, uint32(e+328)))
	l = B
	goto k
g:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	if j == 0 {
		k = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if s == 0 {
		k = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(s+12)))
	e = y
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if z == 0 {
		goto n
	}
	goto j
l:
	f = 0
	I = m.G0
	n = I - 16
	m.G0 = n
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if t == f {
		goto o
	}
	g = t
p:
	if g != 0 {
		goto q
	}
r:
	p = g
e:
	m.StepsLeft = b - 1
	L = Fn2800(m, p)
	a = m.M
	b = m.StepsLeft
	q = L
s:
	if l1 == 0 {
		d = l1
		goto b
	}
	if l1&3 != 0 {
		d = l1
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+36)))
	if Q == q {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if R&128 == 0 {
		d = l1
		goto b
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S&31 != 30 {
		d = l1
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = T
b:
	m.G0 = n + 16
	if d != l1 {
		goto t
	}
	v = f
u:
	w = v
	goto m
v:
	N = *(*int32)(unsafe.Add(a, uint32(g+328)))
	q = N
	goto s
o:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	if o == 0 {
		p = f
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if u == 0 {
		p = f
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+12)))
	g = J
	goto p
q:
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if K == 0 {
		goto v
	}
	goto r
t:
	v = 4
	goto u
}
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, h, r, i, s, y, e, z, j, A, B, k, c, C, D int32
	var E, F, G, t, l, H, n, u, o, v, I, f, J, p, K, L int32
	var q, d, N, O, P, Q, R, w int32
	g = 0
	x = m.G0
	h = x - 16
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r == g {
		goto h
	}
	e = r
i:
	if e != 0 {
		goto j
	}
k:
	j = e
c:
	m.StepsLeft = b - 1
	A = Fn2800(m, j)
	a = m.M
	b = m.StepsLeft
	k = A
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if E == k {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if F&128 == 0 {
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&31 != 30 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if t == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
a:
	m.G0 = h + 16
	l = 0
	H = m.G0
	n = H - 16
	m.G0 = n
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u == l {
		goto m
	}
	f = u
n:
	if f != 0 {
		goto o
	}
e:
	p = f
f:
	m.StepsLeft = b - 1
	K = Fn2800(m, p)
	a = m.M
	b = m.StepsLeft
	q = K
p:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if N == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	P = *(*int32)(unsafe.Add(a, uint32(O+36)))
	if P == q {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if Q&128 == 0 {
		goto b
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R&31 != 30 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if w == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return 0
q:
	B = *(*int32)(unsafe.Add(a, uint32(e+328)))
	k = B
	goto l
h:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	if i == 0 {
		j = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if s == 0 {
		j = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(s+12)))
	e = y
	goto i
j:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if z == 0 {
		goto q
	}
	goto k
r:
	L = *(*int32)(unsafe.Add(a, uint32(f+328)))
	q = L
	goto p
m:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	if o == 0 {
		p = l
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if v == 0 {
		p = l
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(v+12)))
	f = I
	goto n
o:
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if J == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn2926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, f, j, g, k, o, e, p, h, q, r, i, s, t, u int32
	var v, w, x, c, l int32
	d = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == d {
		goto d
	}
	e = j
e:
	if e != 0 {
		goto f
	}
g:
	h = e
b:
	m.StepsLeft = b - 1
	q = Fn2800(m, h)
	a = m.M
	b = m.StepsLeft
	i = q
h:
	if l0 == 0 {
		c = l0
		goto a
	}
	if l0&3 != 0 {
		c = l0
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		c = l0
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w&31 != 30 {
		c = l0
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = x
a:
	m.G0 = f + 16
	if c != l0 {
		goto i
	}
	l = d
j:
	m.StepsLeft = b
	return l
k:
	r = *(*int32)(unsafe.Add(a, uint32(e+328)))
	i = r
	goto h
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	e = o
	goto e
f:
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn2927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, n, f, j, g, k, o, d, p, h, q, r, i, b, s, t int32
	var u, v, w, l int32
	e = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == e {
		goto e
	}
	d = j
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = c - 1
	q = Fn2800(m, h)
	a = m.M
	c = m.StepsLeft
	i = q
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w&31 != 30 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if l == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
a:
	m.G0 = f + 16
	m.StepsLeft = c
	return 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = r
	goto h
e:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = o
	goto f
g:
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn2935(m *base.Module) int32 {
	a := m.M
	var d, n, e, g, f, h, o, b, p, c, q, r, i, s, t, u int32
	var v, j, w, k, x, l, y int32
	d = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p == 0 {
		goto l
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	i = r + 616
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		j = i
		goto i
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t+32)))
	v = *(*int32)(unsafe.Add(a, uint32(u+328)))
	k = v
	goto j
}
func Fn2953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[68])) = l1
	*(*int32)(unsafe.Add(a, _consts[69])) = l0
	return
}
func Fn2970(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var d, e, f, b, c, i int32
	var g int64
	d = 1
	g = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(l0)
	e = base.I32_wrap_i64(g)
	if uint32(d|l0) < 65536 {
		b = e
	} else {
		if base.I32_wrap_i64(int64(uint64(g)>>32)) != 0 {
			f = -1
		} else {
			f = e
		}
		b = f
	}
	m.StepsLeft = a - 1
	c = Fn8209(m, b)
	h = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		i = int32(*(*uint8)(unsafe.Add(h, uint32(c-4))))
		if i&3 == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), b)
			}
		}
	}
	m.StepsLeft = a
	return c
}
func Fn2980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	} else {
	}
	f = *(*int32)(unsafe.Add(a, _consts[70]))
	m.G0 = b + 16
	return f
}
func Fn2981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, c, d, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	} else {
	}
	c = l2 & -3
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(base.B2i32(c != d))
	if c != 0 {
		e = 6
	} else {
		e = d
	}
	if l2&1 != 0 {
		f = l2
	} else {
		f = e
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = f
	m.G0 = b + 16
	return l2
}
func Fn2986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, h, e, d int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(f+16)))
	c = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if c == b {
		d = b
	} else {
		if c&3 != 0 {
			d = b
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			if h&31 == 8 {
				e = 6
			} else {
				e = 0
			}
			d = e
		}
	}
	return d
}
func Fn2990(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, g, a, d, h, i, e, b int32
	f = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(c, uint32(f+16)))
	a = *(*int32)(unsafe.Add(c, uint32(g-12)))
	if a&255 == 14 {
		b = 0
	} else {
		d = 6
		if a == 0 {
			b = d
		} else {
			if a&3 != 0 {
				b = d
			} else {
				h = *(*int32)(unsafe.Add(c, uint32(a)))
				if h&31 == 20 {
					b = 0
				} else {
					i = *(*int32)(unsafe.Add(c, uint32(a)))
					if i&31 != 8 {
						e = 6
					} else {
						e = 0
					}
					b = e
				}
			}
		}
	}
	return b
}
func Fn3015(m *base.Module, l0 int32, l1 int32) {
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
func Fn3039(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, n, f, j, g, k, o, d, p, h, q, r, i, b, s, t int32
	var u, v, w, l int32
	e = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == e {
		goto e
	}
	d = j
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = c - 1
	q = Fn2800(m, h)
	a = m.M
	c = m.StepsLeft
	i = q
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w&31 != 30 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if l == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
a:
	m.G0 = f + 16
	m.StepsLeft = c
	return 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = r
	goto h
e:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = o
	goto f
g:
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn3040(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b&31 == 30 {
		a = 4
	} else {
		a = 0
	}
	return a
}
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0+78))))
	if c&12 == 4 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+16)))
		m.StepsLeft = a - 1
		Fn6324(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l1 == 0 {
		m.StepsLeft = a - 1
		Fn2967(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3051(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, d, c, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		if l0&3 != 0 {
			b = a
		} else {
			d = *(*int32)(unsafe.Add(e, uint32(l0)))
			if d&31 == 30 {
				c = 4
			} else {
				c = 0
			}
			b = c
		}
	}
	return b
}
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
func Fn3058(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+400)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+312)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+224)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	return b + (c + (d + (e + f)))
}
func Fn3060(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto a
	}
	d = c
b:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto c
	}
d:
	o = m.G1
	if o == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return 0
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto b
c:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto f
	}
	goto d
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3074(m *base.Module, l0 float64) int32 {
	e := m.StepsLeft
	b := m.M
	var au, a, o, p, j, q int32
	var r, s float64
	var t, u, k, v, w, x, y, z, A, B, C, D, l, E, F, G int64
	var H, I, J, c, av, K, aw, L, ax, N, ay, O, az, P, aA, Q int64
	var aB, n, R, f, S, T, g, U, d, V, W, h, X, Y, Z, aa int64
	var i, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at int64
	au = m.G0
	a = au - 16
	m.G0 = a
	r = float64(0)
	if base.F64_eq(l0, r) != 0 {
		goto g
	}
	s = l0
h:
	*(*float64)(unsafe.Add(b, uint32(a)+8)) = s
	o = 8
	t = *(*int64)(unsafe.Add(b, _consts[44]))
	p = a + 16
	u = *(*int64)(unsafe.Add(b, _consts[45]))
	j = a + o
	k = u ^ 7237128888997146477
	v = t ^ 7816392313619706465
	w = t ^ 8317987319222330741
	x = u ^ 8387220255154660723
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	y = *(*int64)(unsafe.Add(b, uint32(j)))
	z = y ^ x
	A = z + v
	B = k + w
	C = B ^ base.I64_rotl(k, int64(13))
	D = A + C
	l = D ^ base.I64_rotl(C, int64(17))
	E = base.I64_rotl(z, int64(16)) ^ A
	F = 32
	G = E + base.I64_rotl(B, F)
	H = base.I64_rotl(E, int64(21)) ^ G
	I = base.I64_rotl(D, F)
	J = y ^ G
	q = j + 8
	if q != p {
		j = q
		k = l
		v = I
		w = J
		x = H
		goto i
	}
	c = base.I64_extend_i32_u(o) << 56
	switch int32(-1) {
	case 0:
		Q = c
		goto a
	case 1:
		P = c
		goto b
	case 2:
		O = c
		goto c
	case 3:
		N = c
		goto d
	case 4:
		L = c
		goto e
	case 5:
		K = c
		goto f
	case 6:
		goto j
	default:
		n = c
	}
k:
	R = n ^ H
	f = 16
	S = I + R
	T = base.I64_rotl(R, f) ^ S
	g = 21
	U = l + J
	d = 32
	V = T + base.I64_rotl(U, d)
	W = base.I64_rotl(T, g) ^ V
	h = 13
	X = U ^ base.I64_rotl(l, h)
	Y = S + X
	Z = base.I64_rotl(Y, d) ^ 255 + W
	aa = base.I64_rotl(W, f) ^ Z
	i = 17
	ab = Y ^ base.I64_rotl(X, i)
	ac = ab + (n ^ V)
	ad = base.I64_rotl(ac, d) + aa
	ae = base.I64_rotl(aa, g) ^ ad
	af = ac ^ base.I64_rotl(ab, h)
	ag = af + Z
	ah = base.I64_rotl(ag, d) + ae
	ai = base.I64_rotl(ae, f) ^ ah
	aj = base.I64_rotl(af, i) ^ ag
	ak = aj + ad
	al = base.I64_rotl(ak, d) + ai
	am = base.I64_rotl(ai, g) ^ al
	an = base.I64_rotl(aj, h) ^ ak
	ao = an + ah
	ap = base.I64_rotl(ao, d) + am
	aq = base.I64_rotl(an, i) ^ ao
	ar = base.I64_rotl(aq, h) ^ (aq + al)
	as = ar + ap
	at = base.I64_rotl(base.I64_rotl(am, f)^ap, g) ^ base.I64_rotl(ar, i) ^ base.I64_rotl(as, d) ^ as
	m.G0 = a + 16
	m.StepsLeft = e
	return base.I32_wrap_i64(int64(uint64(at)>>(uint(d)%64)) ^ at)
g:
	s = r
	goto h
a:
	aB = int64(*(*uint8)(unsafe.Add(b, uint32(p))))
	n = Q | aB
	goto k
b:
	aA = int64(*(*uint8)(unsafe.Add(b, uint32(a+17))))
	Q = aA<<8 | P
	goto a
c:
	az = int64(*(*uint8)(unsafe.Add(b, uint32(a+18))))
	P = az<<16 | O
	goto b
d:
	ay = int64(*(*uint8)(unsafe.Add(b, uint32(a+19))))
	O = ay<<24 | N
	goto c
e:
	ax = int64(*(*uint8)(unsafe.Add(b, uint32(a+20))))
	N = ax<<32 | L
	goto d
f:
	aw = int64(*(*uint8)(unsafe.Add(b, uint32(a+21))))
	L = aw<<40 | K
	goto e
j:
	av = int64(*(*uint8)(unsafe.Add(b, uint32(a+22))))
	K = av<<48 | c
	goto f
}
func Fn3082(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if c&128 != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+36)))
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
		if 5 <= uint32(e) {
		} else {
		}
		m.StepsLeft = a - 1
		Fn2967(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&32768 == 0 {
		b = int32(uint32(a)>>16) & 15
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l0+28)))
		b = e
	}
	c = 1
	return b<<(uint(c)%32) | c
}
func Fn3133(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&32768 == 0 {
		b = int32(uint32(a)>>16) & 15
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l0+28)))
		b = e
	}
	c = 1
	return b<<(uint(c)%32) | c
}
func Fn3134(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&32768 == 0 {
		return int32(uint32(a)>>16) & 15
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	return c
}
func Fn3135(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, f, c, d int32
	a = 0
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	if b&32768 == a {
		c = int32(uint32(b)>>16) & 15
	} else {
		f = *(*int32)(unsafe.Add(e, uint32(l0+28)))
		c = f
	}
	if c != 0 {
		d = a
	} else {
		d = 6
	}
	return d
}
func Fn3145(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a << 7 >> 31 & 6
}
func Fn3146(m *base.Module, l0 int32) int32 {
	c := m.M
	var o, a, p int32
	var d, f, b, g, h, e, i, j, k, l, n, q, r int64
	o = m.G0
	a = o - 16
	m.G0 = a
	p = *(*int32)(unsafe.Add(c, _consts[72]))
	d = base.I64_extend_i32_u(p+l0) + 2198850233
	f = 0
	b = 32
	g = 772520036
	h = int64(uint64(d) >> (uint(b) % 64))
	e = 4294967295
	i = 3924458997
	j = d & e
	k = i * j
	l = int64(uint64(k)>>(uint(b)%64)) + i*h
	n = j*g + l&e
	*(*int64)(unsafe.Add(c, uint32(a)+8)) = d*f + f + g*h + int64(uint64(l)>>(uint(b)%64)) + int64(uint64(n)>>(uint(b)%64))
	*(*int64)(unsafe.Add(c, uint32(a))) = k&e | n<<(uint(b)%64)
	q = *(*int64)(unsafe.Add(c, uint32(a)))
	r = *(*int64)(unsafe.Add(c, uint32(a)+8))
	m.G0 = a + 16
	return base.I32_wrap_i64(q ^ r)
}
func Fn3151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	if l3 != 0 {
		a = 1
	} else {
		*(*int32)(unsafe.Add(b, uint32(l1))) = l2
		a = 0
	}
	return a
}
func Fn3172(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, d, e, a int32
	b = 2
	if l0 == 0 {
		a = b
	} else {
		if l0&3 != 0 {
			a = b
		} else {
			d = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
			if d&64 == 0 {
				a = b
			} else {
				e = *(*int32)(unsafe.Add(c, uint32(l0+12)))
				a = e
			}
		}
	}
	return a
}
func Fn3207(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn3264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	return 1
}
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = 2
	if l1 == a {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn3294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn3303(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		d = 0
		*(*int32)(unsafe.Add(b, uint32(l0))) = d
		if c == d {
		} else {
			e = c + 4
			g = *(*int32)(unsafe.Add(b, uint32(e)))
			*(*int64)(unsafe.Add(b, uint32(e))) = 0
			m.StepsLeft = a - 1
			Fn2967(m, g)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn3312(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	return
}
func Fn3315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn3349(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, s, f, c, t, g, n, u, v, h, o, w, x, i, p int32
	var y, z, q, e, A, j, r, B, k int32
	l = 2
	if l0 == 0 {
		k = l
		goto a
	}
	d = 0
	s = m.G0
	f = s - 16
	if 174 < uint32(l0) {
		goto d
	}
	c = l0
e:
	if c == 0 {
		j = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(t) <= uint32(c) {
		j = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	n = g + 20
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if u&1 == 0 {
		goto f
	}
	h = n
g:
	o = int32(uint32(c) >> 9)
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(w) <= uint32(o) {
		e = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = *(*int32)(unsafe.Add(a, uint32(x+o<<2)))
	if i == 0 {
		e = d
		goto c
	}
	p = i + 20
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if y&1 != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	q = z
i:
	e = q + c&511<<3 + 8
c:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	if e == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	j = A
b:
	r = j
k:
	if r == 0 {
		k = l
		goto a
	}
	if l0&1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	B = Fn6298(m, l0)
	a = m.M
	b = m.StepsLeft
	k = B
a:
	m.StepsLeft = b
	return k
d:
	c = int32(uint32(l0) >> 4)
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	h = v
	goto g
h:
	q = p
	goto i
j:
	r = 0
	goto k
l:
	m.StepsLeft = b
	return l0<<8 | 14
}
func Fn3353(m *base.Module, l0 int32) int32 {
	return 16
}
func Fn3428(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn3445(m *base.Module) {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 18649476
	e = *(*int32)(unsafe.Add(a, _consts[75]))
	b = 20
	f = *(*int32)(unsafe.Add(a, uint32(e+b)))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(f+12))) = c
	g = *(*int32)(unsafe.Add(a, _consts[75]))
	h = *(*int32)(unsafe.Add(a, uint32(g+b)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = c
	return
}
func Fn3453(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[75]))
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	return d
}
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, d, r, c, s, t, u, v, j, w, x, f, y, k, z, g int32
	var A, B, l, e, C, D, n, E, F, o, p, h, G, H, i int32
	q = m.G0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(q-16)+12)) = d
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto g
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v&2147418113 == 1717960705 {
		goto h
	}
	j = c + 28
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(j) < uint32(w+x<<2) {
		c = j
		goto f
	}
a:
	o = d + 68
i:
	p = 2
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	if h == 0 {
		i = p
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G&126976 != 8192 {
		i = p
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = H
d:
	m.StepsLeft = b
	return i
e:
	o = e - 8
	goto i
b:
	C = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if C == e {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	n = 5
	if D&n != n {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if F&1 == 0 {
		goto e
	}
	goto a
h:
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if l == 0 {
		goto a
	}
	e = l
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y&2 != 0 {
		e = f
		goto b
	}
	k = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(k-4)))
	g = z & -4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A&2 == 0 {
		k = g
		goto k
	}
	e = g
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if t != 0 {
		goto j
	}
	goto c
	goto c
}
func Fn3546(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	return c
}
func Fn3569(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c+42))))
	if d != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn3576(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	d = *(*int32)(unsafe.Add(b, uint32(c+12)))
	a = 1
	return d<<(uint(a)%32) | a
}
func Fn3583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c+20)))
	e = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b = 1
	return e<<(uint(b)%32) | b
}
func Fn3588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	return d
}
func Fn3657(m *base.Module, l0 int32) int32 {
	return 44
}
func Fn3760(m *base.Module, l0 int32) {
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
				Fn8210(m, d)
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
					*(*int32)(unsafe.Add(a, _consts[62])) = 28
				} else {
					m.StepsLeft = b - 1
					Fn8210(m, f-24)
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
func Fn3761(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, a, e, c int32
	b = *(*int32)(unsafe.Add(d, uint32(l0+8)))
	if b&512 != 0 {
		a = 16
	} else {
		a = 20
	}
	if b&6 != 0 {
		e = *(*int32)(unsafe.Add(d, uint32(l0+4)))
		c = e + a
	} else {
		c = a
	}
	return c
}
func Fn3762(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, p, g, q, h, l, i, n, r, e, s, j, t, u, k int32
	var b, v, w, x, y, z, o int32
	f = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 2 {
		goto b
	}
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p&31 == 5 {
		goto b
	}
c:
	g = 0
	q = m.G0
	h = q - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l == g {
		goto g
	}
	e = l
h:
	if e != 0 {
		goto i
	}
d:
	j = e
e:
	m.StepsLeft = c - 1
	t = Fn2800(m, j)
	a = m.M
	c = m.StepsLeft
	k = t
j:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	x = *(*int32)(unsafe.Add(a, uint32(w+36)))
	if x == k {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if y&128 == 0 {
		goto a
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z&31 != 30 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if o == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
a:
	m.G0 = h + 16
b:
	m.StepsLeft = c
	return
k:
	u = *(*int32)(unsafe.Add(a, uint32(e+328)))
	k = u
	goto j
g:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	if i == 0 {
		j = g
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if n == 0 {
		j = g
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(n+12)))
	e = r
	goto h
i:
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if s == 0 {
		goto k
	}
	goto d
	goto d
}
func Fn3763(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		base.MemoryCopy(m, c, d, b)
	} else {
	}
	return 0
}
func Fn3784(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2+l1<<2))) = l0
	return 0
}
func Fn3848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == d {
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = l0
		b = 2
	} else {
		b = 1
	}
	return b
}
func Fn3858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b&-2+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c - (d + e)
	return 0
}
func Fn3915(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i int32
	e = l0 + 8
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(c+20)))
		g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		if 5 <= uint32(g) {
		} else {
		}
		m.StepsLeft = a - 1
		Fn2967(m, f)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2967(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(e))) = 0
	} else {
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		h = *(*int32)(unsafe.Add(b, uint32(d+20)))
		i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
		if 5 <= uint32(i) {
		} else {
		}
		m.StepsLeft = a - 1
		Fn2967(m, h)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2967(m, d)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3916(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, j, f, c, g, d, k, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if 5 <= uint32(b) {
			j = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[10])))
			f = j << 2
		} else {
			f = 0
		}
		c = int32(int64(f)+int64(int32(12)<<(uint(b)%32))) + 24
	} else {
		c = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 0 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		if 5 <= uint32(d) {
			k = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[10])))
			h = k << 2
		} else {
			h = 0
		}
		i = int32(int64(h)+int64(int32(12)<<(uint(d)%32))) + 24 + c
	} else {
		i = c
	}
	return i
}
func Fn3949(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3950(m *base.Module, l0 int32) int32 {
	return 72
}
func Fn3984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	var e, f, g, h, i, j int32
	if l1 != 0 {
		c = *(*int64)(unsafe.Add(b, uint32(l0+16)))
		e = base.I32_wrap_i64(c)
		if e&1 == 0 {
			f = *(*int32)(unsafe.Add(b, uint32(e+12)))
			g = 0
			if g < f {
				h = f ^ -1
			} else {
				h = g
			}
			j = h
		} else {
			d = int64(uint64(c) >> 56)
			if d == 0 {
				i = 0
			} else {
				i = base.I32_wrap_i64(d) ^ -1
			}
			j = i
		}
		m.StepsLeft = a - 1
		Fn2967(m, l1+j<<2)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3993(m *base.Module, l0 int32) {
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
func Fn4007(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, _consts[76])))
	return base.I32_extend16_s(a<<8) >> 14
}
func Fn4020(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, c, g, d, h, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	a = *(*int32)(unsafe.Add(b, uint32(f+28)))
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	if a == 0 {
		goto a
	}
	if a&3 != 0 {
		goto a
	}
	if c&31 == 5 {
		e = a
		goto b
	}
a:
	if c&8192 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(a+20)))
	d = g
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h
b:
	return e
c:
	d = a + 12
	goto d
}
func Fn4021(m *base.Module, l0 int32) int32 {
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
func Fn4039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, e, c int32
	if l0 != l1 {
		a = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if a == 0 {
			} else {
				if a&3 != 0 {
				} else {
					e = *(*int32)(unsafe.Add(d, uint32(a)))
					if e&389151 != 307226 {
					} else {
						*(*int32)(unsafe.Add(d, uint32(a+12))) = 4007
					}
				}
			}
			c = a + l2
			if l1 != c {
				a = c
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 0
}
func Fn4040(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, k, l, n, d, e, o, p, q, r, s int32
	var t int32
	c = 0
	f = m.G1
	g = m.G1
	if g == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(f == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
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
	d = n
	goto c
d:
	e = 0
	m.StepsLeft = b - 1
	Fn2909(m, 2481, e)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn4041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, e, c int32
	if l0 != l1 {
		a = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if a == 0 {
			} else {
				if a&3 != 0 {
				} else {
					e = *(*int32)(unsafe.Add(d, uint32(a)))
					if e&651295 != 569370 {
					} else {
						*(*int32)(unsafe.Add(d, uint32(a+12))) = 4007
					}
				}
			}
			c = a + l2
			if l1 != c {
				a = c
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 0
}
func Fn4086(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == 0 {
		b = *(*int32)(unsafe.Add(a, _consts[9]))
		f = *(*int32)(unsafe.Add(a, uint32(b+184)))
		g = *(*int32)(unsafe.Add(a, uint32(b+44)))
		if f != g {
		} else {
		}
		c = b + 48
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = d
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if i == 0 {
			*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
		} else {
		}
	} else {
	}
	return 2
}
func Fn4095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	return 0
}
func Fn4097(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, b, d, g int32
	e = l0
	f = m.G0
	c = 16
	b = f - c
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	g = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(g+260))) = uint8(e)
	m.G0 = b + c
	return
}
func Fn4120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == 0 {
	} else {
		if l1&3 != 0 {
		} else {
			m.StepsLeft = a - 1
			Fn2967(m, l1)
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 2
}
func Fn4136(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		return c & 31
	}
a:
	a = base.I32_rotl(l0, int32(31))
	if base.B2i32(uint32(a) <= 5)&(int32(base.Ui32(int32(43))>>(uint(a)%32))&1) != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[77])))
		return d
	}
	return l0&1 | 20
}
func Fn4140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2967(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn4141(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[10])))
		c = d << 2
	} else {
		c = 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return int32(int64(c)+int64(int32(12)<<(uint(a)%32))) + 24 + e<<4
}
func Fn4165(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, p, i, c, q, d, r, j, e, s, f, t, k, g, u int32
	var h, v, l, n int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+124))))
	if o == 1 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
		if 5 <= uint32(b) {
			p = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[10])))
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
			r = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[10])))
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
			t = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[10])))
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
			v = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[10])))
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
func Fn4218(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, f, j, g, h, k, l, e, n, o int32
	c = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) < 5 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c+20)))
		f = int32(int64(i) + int64(int32(12)<<(uint(d)%32)))
		if f == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[10])))
			g = j << 2
			if g == 0 {
			} else {
				base.MemoryFill(m, f, int32(0), g)
			}
		}
	}
	h = c + 3
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = k + 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(l)
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	n = *(*int32)(unsafe.Add(a, uint32(e+20)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 5 <= uint32(o) {
	} else {
	}
	m.StepsLeft = b - 1
	Fn2967(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
	m.StepsLeft = b
	return
}
func Fn4219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0+4))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1 << 8 & 32512
	return
}
func Fn4225(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	m.StepsLeft = a - 1
	Fn4226(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[9]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8210(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[3]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn2890(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn2800(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2890(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn4240(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, f, j, u, g, k, l, v, n, o, p, h, i, q, w, r int32
	var b, d, s, t int32
	if l0&1 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&16384 == 0 {
		goto f
	}
	g = 1
	k = e & 16744448
	if k == 0 {
		b = g
		goto a
	}
	l = l0 + 12
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto g
	}
	d = 0
b:
	s = d
h:
	if s != 0 {
		goto i
	}
	t = 0
j:
	m.StepsLeft = c
	return t
e:
	s = base.B2i32(l0 == 1)
	goto h
a:
	d = b
	goto b
c:
	b = 1
	goto a
d:
	i = h<<2 + p - 4
	q = h
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		goto l
	}
	r = q - 1
	if r != 0 {
		i = i - 4
		q = r
		goto k
	}
	goto c
g:
	if k == 32768 {
		b = g
		goto a
	}
	o = int32(uint32(e)>>15) & 511
	if o == 0 {
		b = g
		goto a
	}
	p = l
	h = o
	goto d
m:
	n = 1
	if f != n {
		p = j
		h = f
		goto d
	}
	b = n
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == 0 {
		goto m
	}
	d = 0
	goto b
l:
	d = 0
	goto b
i:
	t = 6
	goto j
}
func Fn4251(m *base.Module, l0 float64, l1 float64) int32 {
	var a int32
	if base.F64_ne(l0, l0)|base.F64_ne(l1, l1) != 0 {
		return 2
	}
	if base.F64_eq(l0, l1) != 0 {
		return 1
	}
	if base.F64_gt(l0, l1) != 0 {
		return 3
	}
	if base.F64_lt(l0, l1) != 0 {
		a = -1
	} else {
		a = 2
	}
	return a
}
func Fn4256(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, f, d, e, b int32
	var g, h float64
	a = 0
	if l1 == a {
		b = a
	} else {
		if l1&3 != 0 {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(c, uint32(l1)))
			if f&31 != 4 {
				b = a
			} else {
				d = 12
				g = *(*float64)(unsafe.Add(c, uint32(l0+d)))
				h = *(*float64)(unsafe.Add(c, uint32(l1+d)))
				if base.F64_eq(g, h) != 0 {
					e = 6
				} else {
					e = 0
				}
				b = e
			}
		}
	}
	return b
}
func Fn4258(m *base.Module, l0 int32) int32 {
	d := m.M
	var a float64
	var b, c int32
	a = *(*float64)(unsafe.Add(d, uint32(l0+12)))
	if base.F64_lt(a, float64(0)) != 0 {
		b = -1
	} else {
		b = 3
	}
	if base.F64_ne(base.F64_abs(a), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = 2
	} else {
		c = b
	}
	return c
}
func Fn4259(m *base.Module, l0 int32) int32 {
	c := m.M
	var b int64
	var a int32
	b = *(*int64)(unsafe.Add(c, uint32(l0+12)))
	if uint64(b&9223372036854775807) < 9218868437227405312 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4287(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, g, e, h, b int32
	if l0&1 != 0 {
		goto b
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&16384 == c {
		goto c
	}
	if d&16744448 == 0 {
		goto d
	}
	e = l0 + 12
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	b = (c - h&1) & 6
a:
	return b
b:
	return l0 << 30 >> 31 & 6
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	e = g
	goto e
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	b = 0
	goto a
}
func Fn4323(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 1
	} else {
		a = 2
	}
	return a
}
func Fn4366(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, f, g float64
	var j, b, h, i, c int32
	e = *(*float64)(unsafe.Add(d, uint32(l0+12)))
	j = m.G0
	b = j - 16
	m.G0 = b
	f = float64(0)
	if base.F64_eq(e, f) != 0 {
		g = f
	} else {
		g = e
	}
	*(*float64)(unsafe.Add(d, uint32(b)+8)) = g
	h = 8
	m.StepsLeft = a - 1
	i = Fn5135(m, b+h, h)
	d = m.M
	a = m.StepsLeft
	m.G0 = b + 16
	c = 1
	m.StepsLeft = a
	return (int32(uint32(i)>>(uint(c)%32))&1073741824|i&1073741823)<<(uint(c)%32) | c
}
func Fn4371(m *base.Module, l0 int32) int32 {
	c := m.M
	var a float64
	var b int32
	a = *(*float64)(unsafe.Add(c, uint32(l0+12)))
	if base.F64_ne(a, a) != 0 {
		b = 6
	} else {
		b = 0
	}
	return b
}
func Fn4382(m *base.Module, l0 int32) float64 {
	b := m.M
	var a float64
	a = *(*float64)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn4387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, d, h, e int32
	if l1&1 != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c&16384 == 0 {
		goto c
	}
	if c&16744448 == 0 {
		goto a
	}
	d = l1 + 12
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h&1 != 0 {
		e = 0
		goto e
	}
a:
	e = 6
e:
	return e
b:
	if l1&2 != 0 {
		goto f
	}
	b = 6
g:
	return b
f:
	b = 0
	goto g
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	d = g
	goto d
}
func Fn4388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, e, h, b int32
	if l1&1 != 0 {
		goto b
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d&16384 == c {
		goto c
	}
	if d&16744448 == 0 {
		goto d
	}
	e = l1 + 12
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	b = (c - h&1) & 6
a:
	return b
b:
	return l1 << 30 >> 31 & 6
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	e = g
	goto e
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	b = 0
	goto a
}
func Fn4392(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, f, j, u, g, k, l, v, n, o, p, h, i, q, w, r int32
	var b, d, s, t int32
	if l1&1 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e&16384 == 0 {
		goto f
	}
	g = 1
	k = e & 16744448
	if k == 0 {
		b = g
		goto a
	}
	l = l1 + 12
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto g
	}
	d = 0
b:
	s = d
h:
	if s != 0 {
		goto i
	}
	t = 0
j:
	m.StepsLeft = c
	return t
e:
	s = base.B2i32(l1 == 1)
	goto h
a:
	d = b
	goto b
c:
	b = 1
	goto a
d:
	i = h<<2 + p - 4
	q = h
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		goto l
	}
	r = q - 1
	if r != 0 {
		i = i - 4
		q = r
		goto k
	}
	goto c
g:
	if k == 32768 {
		b = g
		goto a
	}
	o = int32(uint32(e)>>15) & 511
	if o == 0 {
		b = g
		goto a
	}
	p = l
	h = o
	goto d
m:
	n = 1
	if f != n {
		p = j
		h = f
		goto d
	}
	b = n
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == 0 {
		goto m
	}
	d = 0
	goto b
l:
	d = 0
	goto b
i:
	t = 6
	goto j
}
func Fn4399(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b float64
	var a int32
	b = *(*float64)(unsafe.Add(c, uint32(l1+12)))
	if base.F64_eq(b, float64(0)) != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4400(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b float64
	var a int32
	b = *(*float64)(unsafe.Add(c, uint32(l1+12)))
	if base.F64_gt(b, float64(0)) != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4401(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b float64
	var a int32
	b = *(*float64)(unsafe.Add(c, uint32(l1+12)))
	if base.F64_lt(b, float64(0)) != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4402(m *base.Module, l0 int32) int32 {
	a := m.M
	if l0 == 0 {
	} else {
		if l0&3 != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
		}
	}
	return l0
}
func Fn4405(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4406(m *base.Module, l0 int32) int32 {
	var a int32
	if l0&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn4407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	if l2&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn4409(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, d, b, g, e int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	f = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if f&8220 != 0 {
		d = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = *(*int32)(unsafe.Add(c, uint32(d+20)))
			g = int32(*(*uint16)(unsafe.Add(c, uint32(b))))
			if g&8220 != 0 {
				d = b
				continue
			}
			break
			break
		}
		e = b
	} else {
		e = l0
	}
	m.StepsLeft = a
	return e
}
func Fn4422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 3
}
func Fn4431(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	a = 0
	c = *(*int32)(unsafe.Add(d, uint32(l0)))
	if c&2048 == a {
		b = a
		goto b
	}
a:
	b = 6
b:
	return b
}
func Fn4432(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[79]))
	return a
}
func Fn4433(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[80]))
	return a
}
func Fn4434(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[81]))
	return a
}
func Fn4441(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, d, f, g, b int32
	c = 2
	e = *(*int32)(unsafe.Add(a, _consts[82]))
	if l0 == e {
		b = c
	} else {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0+88))))
		if d == 0 {
			b = c
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			g = *(*int32)(unsafe.Add(a, uint32(f+d<<2-4)))
			b = g
		}
	}
	return b
}
func Fn4490(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4491(m *base.Module, l0 int32) int32 {
	return 6
}
func Fn4509(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b&8223 == 8194 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4513(m *base.Module, l0 int32, l1 int32) int32 {
	return 6
}
func Fn4514(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn4518(m *base.Module, l0 int32, l1 int32) int32 {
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
		a = 18652948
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
	f = 18654428
h:
	a = f
	goto a
f:
	a = 18652944
	goto a
e:
	a = 18652940
	goto a
g:
	f = 18652876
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
func Fn4520(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, c, b int32
	if l1 == 0 {
		goto a
	}
	if l1&3 != 0 {
		goto a
	}
	a = 0
	c = *(*int32)(unsafe.Add(d, uint32(l1)))
	if c&2048 == a {
		b = a
		goto b
	}
a:
	b = 6
b:
	return b
}
func Fn4540(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	if b != 0 {
		m.StepsLeft = a - 1
		Fn2967(m, b)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4541(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a << 2
}
func Fn4556(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, h, t, o, i, j, p, u, c, v, w, f, x, y, k int32
	var z, q, l, n, r, A, d, B, C, g, D int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = m.G0
	h = s - 16
	m.G0 = h
	if e == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	if t != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn8210(m, e)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = h + 16
	y = m.G0
	k = y - 16
	m.G0 = k
	if l0 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	if z != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn8210(m, l0)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = k + 16
	goto f
g:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o == 0 {
		goto i
	}
	c = o
j:
	if c == 0 {
		f = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if v != 0 {
		f = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn2890(m, w, e)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	x = Fn2800(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, x, e)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	j = 0
	if i == j {
		f = j
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if p == 0 {
		f = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+12)))
	c = u
	goto j
h:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q == 0 {
		goto k
	}
	d = q
l:
	if d == 0 {
		g = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if B != 0 {
		g = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn2890(m, C, l0)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	D = Fn2800(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, D, l0)
	a = m.M
	b = m.StepsLeft
	goto d
k:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	n = 0
	if l == n {
		g = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if r == 0 {
		g = n
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+12)))
	d = A
	goto l
}
func Fn4654(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, ar, c, as, t, R, u, v, S, T, U, w, k, x, l, V int32
	var at, y, au, av, e, n, f, W, aw, z, X, ax, Y, Z, aa, ay int32
	var o, ab, az, ac, A, aA, g, p, d, B, C, D, aB, aC, h, q int32
	var i, ad, aD, E, ae, aE, af, ag, aF, r, ah, aG, ai, F, G, aH int32
	var H, aI, aj, ak, I, al, am, J, s, aJ, an, ao, aK, ap, K, aL int32
	var aq, aM, L, N, aN, j, O, P, aO int32
	Q = 0
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if l1 == Q {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(as)>>8)&127 - 25 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aO | -2147483648
	goto a
o:
	d = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	B = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if 2 <= uint32(D) {
		goto p
	}
	aj = D
q:
	ak = 0
	if aj != 1 {
		j = ak
		goto b
	}
	if uint32(d) < 3904 {
		goto h
	}
	if d&14 != 0 {
		goto h
	}
	if 4294967285 < uint32(int32(uint32(d)>>4)-253) {
		j = ak
		goto b
	}
h:
	I = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+236)))
	if al == I {
		L = I
		goto i
	}
	am = al
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	s = *(*int32)(unsafe.Add(a, uint32(am+J)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+84))))
	an = aJ & 31
	if base.B2i32(uint32(J) <= uint32(an-J))&base.B2i32(an != 2) != 0 {
		L = I
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ao == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s+24)))
	ap = ao
	K = aK
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	if d != aL {
		goto t
	}
	L = 1
i:
	O = L
j:
	if O == 0 {
		goto a
	}
	goto g
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	R = c + 12
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = *(*int32)(unsafe.Add(a, uint32(v+8)))
	U = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if U == u {
		goto u
	}
	w = S
	k = T
	x = U
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if 2 <= uint32(l) {
		goto w
	}
	if l != 1 {
		e = w
		n = k
		f = x
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+236)))
	m.StepsLeft = b - 1
	av = Fn3784(m, t, au)
	a = m.M
	b = m.StepsLeft
	p = av
f:
	if p != 0 {
		goto g
	}
	goto a
e:
	if uint32(e) < 2 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if W <= 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aw
	X = W
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if t == ax {
		goto y
	}
	Y = X - 1
	if Y != 0 {
		z = z + 4
		X = Y
		goto x
	}
k:
	Z = 0
	if uint32(f) < 2 {
		g = Z
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aa <= 0 {
		g = Z
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	ab = aa
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o+ay)))
	if az == t {
		goto A
	}
	ac = ab - 1
	if ac != 0 {
		o = o + 4
		ab = ac
		goto z
	}
	p = 0
	goto f
u:
	e = S
	n = T
	f = u
	goto e
w:
	V = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if k != 0 {
		goto B
	}
	y = 0
C:
	if l != 0 {
		w = V
		k = y
		x = l
		goto v
	}
	e = V
	n = y
	f = u
	goto e
B:
	at = *(*int32)(unsafe.Add(a, uint32(k+12)))
	y = at
	goto C
y:
	p = 1
	goto f
c:
	p = g
	goto f
A:
	A = 1
	if R == 0 {
		g = A
		goto c
	}
	if n == 0 {
		g = A
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aA + o
	g = A
	goto c
b:
	O = j
	goto j
D:
	N = 1
	if B == 0 {
		j = N
		goto b
	}
	if h == 0 {
		j = N
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aN + r
	j = N
	goto b
p:
	aB = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	h = aB
	q = D
	i = aC
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < 2 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ad <= 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	E = aD
	ae = ad
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if d == aE {
		goto G
	}
	af = ae - 1
	if af != 0 {
		E = E + 4
		ae = af
		goto F
	}
l:
	ag = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if 0 < ag {
		goto H
	}
I:
	F = *(*int32)(unsafe.Add(a, uint32(q+12)))
	G = 0
	if B == G {
		H = G
		goto m
	}
	if h == 0 {
		H = G
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	H = aH
m:
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if 1 < uint32(F) {
		h = H
		q = F
		i = aI
		goto E
	}
	aj = F
	goto q
G:
	O = 1
	goto j
H:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	ah = ag
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r+aF)))
	if aG == d {
		goto D
	}
	ai = ah - 1
	if ai != 0 {
		r = r + 4
		ah = ai
		goto J
	}
	goto I
d:
	aM = *(*int32)(unsafe.Add(a, uint32(s+104)))
	am = aM
	goto r
t:
	aq = ap - 1
	if aq != 0 {
		ap = aq
		K = K + 4
		goto s
	}
	goto d
	goto d
}
func Fn4667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, e, b, f, k, l, c, n, g, o, h, i int32
	var p int64
	d = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d+28)))
		e = j
	} else {
		e = l0
	}
	b = 28
	f = l0 + b
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + l
	c = 32
	*(*int32)(unsafe.Add(a, uint32(e+c))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	if g != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(g+28)))
		h = o
	} else {
		h = l1
	}
	*(*int32)(unsafe.Add(a, uint32(n+b))) = h
	i = 12
	p = *(*int64)(unsafe.Add(a, uint32(l1+i)))
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = p
	return l0
}
func Fn4709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = d - c
	e = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = e - c
	return l1
}
func Fn4715(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+156)))
	return a
}
func Fn4716(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l0+240))))
	return int32(uint32(a)>>7) & 1
}
func Fn4720(m *base.Module, l0 int32, l1 int32) {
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
func Fn4728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4756(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, e, a, b int32
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if uint32(d) <= 1 {
		e = *(*int32)(unsafe.Add(c, uint32(l0+8)))
		if e == l0+20 {
			a = 32
		} else {
			a = 16
		}
		b = a
	} else {
		b = 8
	}
	return b
}
func Fn4758(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = g & -2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 17997472 {
		e = 6
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(b+52)))
	if d != 0 {
		b = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
}
func Fn4761(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = l0 + 20
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if d&1 != 0 {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		c = e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	return f << 30 >> 31 & 6
}
func Fn4763(m *base.Module, l0 int32) int32 {
	return 28
}
func Fn4765(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-3904) < 144)
}
func Fn4790(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = g & -2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 17997600 {
		e = 6
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(b+52)))
	if d != 0 {
		b = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
}
func Fn4807(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if c == 2857 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+12)))
		a = d
	} else {
		a = 0
	}
	return a
}
func Fn4877(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, g, h, e, c, f, i, j, k int32
	d = l0 + 20
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
	if g&1 == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(d)))
		e = h
	} else {
		e = d
	}
	c = e
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		if f != 3 {
			break
		}
		j = *(*int32)(unsafe.Add(b, uint32(c+4)))
		k = *(*int32)(unsafe.Add(b, uint32(j+20)))
		c = k
		continue
		break
	}
	if f == 2 {
		m.StepsLeft = a
		return 10
	}
	i = *(*int32)(unsafe.Add(b, uint32(c+4)))
	m.StepsLeft = a
	return i
}
func Fn4886(m *base.Module) {
	a := m.M
	var e, c, b, d, f int32
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(f+144))) = 2
	m.G0 = b + c
	return
}
func Fn4888(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = 58
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = -1
	return 0
}
func Fn4901(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var l, g, n, o, h, b, i, c, p, j, q, r, e, f, s, t int32
	var w, k, x, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == 0 {
		goto c
	}
	o = 1
	h = l + o
	b = l1
	i = g - o
	c = n
d:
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
	if i == 0 {
		e = b
		f = c
		goto a
	}
	j = 1
	q = b + j
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		h = h + j
		b = q
		i = i - j
		c = r
		goto d
	}
	e = q
	f = 0
a:
	s = e
	t = f
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	k = t - w
f:
	if k != 0 {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	if x != 0 {
		goto h
	}
	u = 0
i:
	v = u
j:
	m.StepsLeft = d
	return v
b:
	k = 0
	goto f
c:
	s = l1
	t = 0
	goto e
g:
	v = k
	goto j
h:
	u = -1
	goto i
}
func Fn4911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	return b - c
}
func Fn4912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	return b - c
}
func Fn4919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, d, f, g int32
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(d+28)))
	g = *(*int32)(unsafe.Add(a, uint32(f+144)))
	m.G0 = b + c
	return g
}
func Fn4928(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, d, f, g int32
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(d+28)))
	g = *(*int32)(unsafe.Add(a, uint32(f+144)))
	m.G0 = b + c
	return g
}
func Fn4955(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, b, f, a, d, g, h int32
	e = *(*int32)(unsafe.Add(c, _consts[83]))
	if e < 0 {
		goto b
	}
	g = e
c:
	h = 1
	return g<<(uint(h)%32) | h
b:
	b = int32(*(*int16)(unsafe.Add(c, _consts[84])))
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, _consts[62])) = 28
	a = -1
a:
	if a < 0 {
		goto e
	}
	d = a
f:
	*(*int32)(unsafe.Add(c, _consts[83])) = d
	g = d
	goto c
d:
	if -2 < b {
		goto g
	}
	switch b&255 - 1 {
	case 0:
		f = 200809
		goto h
	case 1:
		goto i
	default:
	case 3:
		goto j
	case 5, 6:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	}
g:
	f = b
h:
	a = f
	goto a
l:
	a = 0
	goto a
k:
	a = 1
	goto a
m:
	a = 2147483647
	goto a
j:
	a = 65536
	goto a
i:
	a = 131072
	goto a
e:
	d = 65536
	goto f
}
func Fn4960(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, u, v, w, h, c, x, y, z, A, B int32
	var i, C, D, j, k, E, F, G, H, I, J, K, l, L, N, d int32
	var O, P, Q, e, f, R, n, S, T, U, V, W, X, Y, Z, o int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	g = 0
	p = m.G1
	q = m.G1
	if q == 2 {
		goto a
	}
	h = g
b:
	if base.B2i32(p == g)|base.B2i32(h == 0) != 0 {
		goto c
	}
d:
	ae = m.G1
	if ae == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	m.StepsLeft = b
	return 0
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = w
	goto b
c:
	c = 0
	x = m.G1
	if x == 2 {
		goto g
	}
	j = c
	k = c
h:
	E = m.G1
	if E == 2 {
		goto i
	}
	l = c
j:
	L = m.G1
	if L == 0 {
		goto k
	}
	e = j
	f = k
l:
	R = m.G1
	n = 0
	if base.B2i32(R == n)|base.B2i32(l == n) != 0 {
		goto m
	}
n:
	T = m.G1
	if T == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 1 {
		goto f
	}
	goto d
g:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = D
	k = C
	goto h
q:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
	goto p
i:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto j
k:
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	P = Fn2503(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn6283(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	e = O
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn2345(m, e, 16859295, f)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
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
func Fn4966(m *base.Module, l0 int32) int32 {
	return 96
}
func Fn4979(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	e := m.M
	var c, h, i, d, f, g, a int32
	c = 0
	if l0 == c {
		a = c
		goto a
	}
	if l0&3 != 0 {
		a = c
		goto a
	}
	h = *(*int32)(unsafe.Add(e, uint32(l0)))
	if h&31 != 12 {
		a = c
		goto a
	}
	i = *(*int32)(unsafe.Add(e, uint32(l0+16)))
	d = i & -2
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = base.B2i32(d == 17998200)
	if d == 17998200 {
		a = f
		goto a
	}
	g = *(*int32)(unsafe.Add(e, uint32(d+52)))
	if g != 0 {
		d = g
		goto b
	}
	a = f
a:
	m.StepsLeft = b
	return a
}
func Fn4992(m *base.Module) int32 {
	a := m.M
	var f, b, c, d, e, g, h, i int32
	f = m.G0
	b = 16
	c = f - b
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d+28)))
	g = *(*int32)(unsafe.Add(a, uint32(e+12)))
	h = *(*int32)(unsafe.Add(a, uint32(e+b)))
	i = *(*int32)(unsafe.Add(a, uint32(h+32)))
	m.G0 = c + b
	return base.B2i32(i == g)
}
func Fn4994(m *base.Module, l0 int32) {
	b := m.M
	var a, c int32
	a = l0 + 172
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
	return
}
func Fn4995(m *base.Module, l0 int32) {
	b := m.M
	var a, c int32
	a = l0 + 172
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c - 1
	return
}
func Fn5004(m *base.Module, l0 int32) int32 {
	return l0 + 36
}
func Fn5005(m *base.Module, l0 int32, l1 int32) {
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
func Fn5057(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = 4
	d = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	*(*int32)(unsafe.Add(b, uint32(e+c))) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0+48)))
	if f != 0 {
		m.StepsLeft = a - 1
		Fn8210(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn8210(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn5075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+256)))
	return c
}
func Fn5076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+260)))
	return c
}
func Fn5077(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l1+20)))
	d = *(*int32)(unsafe.Add(b, uint32(c+264)))
	if d == 3 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn5078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, g, h, i, j, d, k, l, n, o, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c+28)))
		h = *(*int32)(unsafe.Add(a, uint32(g+12)))
		i = 1
		*(*uint8)(unsafe.Add(a, uint32(h+320))) = uint8(i)
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+120)))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn5086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	c = *(*int32)(unsafe.Add(a, uint32(b+32)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn5087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, g, h, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c+12)))
		d = f
	} else {
		d = b
	}
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if d == h {
		e = 6
	} else {
		e = b
	}
	return e
}
func Fn5089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+80)))
	return c
}
func Fn5108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == 0 {
		h = 0
	} else {
		d = 0
		e = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = d + 28
			g = *(*int32)(unsafe.Add(b, uint32(e+16)))
			if g != 0 {
				d = f
				e = g
				continue
			}
			break
			break
		}
		h = f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = h + i + 20
	m.StepsLeft = a
	return 0
}
func Fn5111(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c+20)))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(e) {
	} else {
	}
	m.StepsLeft = a - 1
	Fn2967(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2967(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5112(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		return 4
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(a) {
		e = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[10])))
		d = e << 2
	} else {
		d = 0
	}
	return int32(int64(d)+int64(int32(12)<<(uint(a)%32))) + 28
}
func Fn5134(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[72]))
	return a + l0
}
func Fn5162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var x, d, y, c, h, i, j, e, k, l, n, o, p, q, r, s int32
	var z, A, B, C, D, t, f, E, F, u, R, S, G, H, T, v int32
	var I, J, K, g, L, w, U, N, O, V, P, Q int32
	x = 4
	d = l0 + x
	y = 19650218
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	h = x
	j = y
	k = l0 + 20
	n = 1
	c = h
	i = j
	e = k
	l = n
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		o = 30
		p = 1812433253
		q = c + (int32(uint32(i)>>(uint(o)%32))^i)*p - 3
		*(*int32)(unsafe.Add(a, uint32(e-12))) = q
		r = c + (int32(uint32(q)>>(uint(o)%32))^q)*p - 2
		*(*int32)(unsafe.Add(a, uint32(e-8))) = r
		s = c + (int32(uint32(r)>>(uint(o)%32))^r)*p - 1
		*(*int32)(unsafe.Add(a, uint32(e-4))) = s
		if base.B2i32(c == 624) == 0 {
			z = (int32(uint32(s)>>30) ^ s) * 1812433253
			*(*int32)(unsafe.Add(a, uint32(e))) = c + z
			A = 4
			h = c + A
			j = z + (l + 3)
			k = e + 16
			n = l + A
			c = h
			i = j
			e = k
			l = n
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2504))) = 1
	B = l0 + 2500
	*(*int32)(unsafe.Add(a, uint32(B))) = B
	C = 624
	if l2 <= C {
		D = C
	} else {
		D = l2
	}
	t = 1
	f = 0
	E = D
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		F = 2
		u = d + t<<(uint(F)%32)
		R = *(*int32)(unsafe.Add(a, uint32(l1+f<<(uint(F)%32))))
		S = *(*int32)(unsafe.Add(a, uint32(u)))
		G = *(*int32)(unsafe.Add(a, uint32(u-4)))
		*(*int32)(unsafe.Add(a, uint32(u))) = R + f + (S ^ (int32(uint32(G)>>30)^G)*1664525)
		H = t + 1
		if 624 <= H {
			T = *(*int32)(unsafe.Add(a, uint32(l0+2496)))
			*(*int32)(unsafe.Add(a, uint32(d))) = T
			v = 1
		} else {
			v = H
		}
		I = f + 1
		if I < l2 {
			J = I
		} else {
			J = 0
		}
		K = E - 1
		if K != 0 {
			t = v
			f = J
			E = K
			continue
		}
		break
		break
	}
	g = v
	L = -623
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		w = d + g<<2
		U = *(*int32)(unsafe.Add(a, uint32(w)))
		N = *(*int32)(unsafe.Add(a, uint32(w-4)))
		*(*int32)(unsafe.Add(a, uint32(w))) = U ^ (int32(uint32(N)>>30)^N)*1566083941 - g
		O = g + 1
		if 624 <= O {
			V = *(*int32)(unsafe.Add(a, uint32(l0+2496)))
			*(*int32)(unsafe.Add(a, uint32(d))) = V
			P = 1
		} else {
			P = O
		}
		Q = L + 1
		if Q != 0 {
			g = P
			L = Q
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
	m.StepsLeft = b
	return
}
func Fn5164(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, q, j, L, r, N, O, f, s, c, P, t, g, u, v, k int32
	var d, Q, w, x, y, l, h, z, A, B, R, i, n, C, S, D int32
	var E, T, F, o, G, p, H, I, J, K int32
	e = l0 + 4
	q = 0
	j = l0 + 2504
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	if q < r {
		N = *(*int32)(unsafe.Add(a, uint32(l0+2500)))
		p = N
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 624
		O = *(*int32)(unsafe.Add(a, uint32(e)))
		f = q
		s = O
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = e + f
			P = *(*int32)(unsafe.Add(a, uint32(c+1588)))
			t = c + 4
			g = *(*int32)(unsafe.Add(a, uint32(t)))
			u = 1
			*(*int32)(unsafe.Add(a, uint32(c))) = P ^ (0-g&u)&-1727483681 ^ int32(uint32(g&2147483646|s&-2147483648)>>(uint(u)%32))
			if f == 904 {
				break
			}
			T = *(*int32)(unsafe.Add(a, uint32(c+1592)))
			F = 8
			o = *(*int32)(unsafe.Add(a, uint32(c+F)))
			G = 1
			*(*int32)(unsafe.Add(a, uint32(t))) = T ^ (0-o&G)&-1727483681 ^ int32(uint32(o&2147483646|g&-2147483648)>>(uint(G)%32))
			f = f + F
			s = o
			continue
			break
		}
		v = g
		k = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			d = c + k
			Q = *(*int32)(unsafe.Add(a, uint32(d-904)))
			w = 0
			x = 8
			y = d + x
			l = *(*int32)(unsafe.Add(a, uint32(y)))
			h = 1
			z = -1727483681
			A = 2147483646
			B = -2147483648
			*(*int32)(unsafe.Add(a, uint32(d+4))) = Q ^ (w-l&h)&z ^ int32(uint32(l&A|v&B)>>(uint(h)%32))
			R = *(*int32)(unsafe.Add(a, uint32(d-900)))
			i = *(*int32)(unsafe.Add(a, uint32(d+12)))
			*(*int32)(unsafe.Add(a, uint32(y))) = R ^ (w-i&h)&z ^ int32(uint32(i&A|l&B)>>(uint(h)%32))
			n = k + x
			if n != 1584 {
				v = i
				k = n
				continue
			}
			break
			break
		}
		C = c + n
		S = *(*int32)(unsafe.Add(a, uint32(C-904)))
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		E = 1
		*(*int32)(unsafe.Add(a, uint32(C+4))) = S ^ (0-D&E)&-1727483681 ^ int32(uint32(D&2147483646|i&-2147483648)>>(uint(E)%32))
		p = e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2500))) = p + 4
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = int32(uint32(H)>>11) ^ H
	J = I<<7&-1658038656 ^ I
	K = J<<15&-272236544 ^ J
	m.StepsLeft = b
	return int32(uint32(K)>>18) ^ K
}
func Fn5165(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn5166(m *base.Module, l0 int32) int32 {
	return 2508
}
func Fn5198(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		if l0&3 != 0 {
			b = a
		} else {
			c = *(*int32)(unsafe.Add(d, uint32(l0)))
			b = c >> 31 & 6
		}
	}
	return b
}
func Fn5272(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0+12)))
	if a&1 != 0 {
		b = base.B2i32(1 < a)
	} else {
		e = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
		b = int32(uint32(e&32) >> 5)
	}
	if b != 0 {
		c = 6
	} else {
		c = 0
	}
	return c
}
func Fn5273(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0+12)))
	if a&1 != 0 {
		b = int32(uint32(a) >> 31)
	} else {
		e = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
		b = base.B2i32(e&32 == 0)
	}
	if b != 0 {
		c = 6
	} else {
		c = 0
	}
	return c
}
func Fn5290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, e, h, i, f, j, k, g int32
	c = l0
	d = l1
	e = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	f = 1
	j = int32(*(*int8)(unsafe.Add(b, uint32(i)+uint32(_consts[86]))))
	k = int32(*(*int8)(unsafe.Add(b, uint32(h)+uint32(_consts[86]))))
	g = j - k
	if g == 0 {
		c = c + f
		d = d + f
		e = e - f
		goto a
	}
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
}
func Fn5293(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, v, w, x, h, c, y, z, A, B, C int32
	var i, D, E, j, k, F, G, H, I, J, K, L, l, N, O, d int32
	var n, e, f, P, o, Q, R, S, T, U, V, W, X, p, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah int32
	g = 0
	q = m.G1
	r = m.G1
	if r == 2 {
		goto b
	}
	h = g
c:
	if base.B2i32(q == g)|base.B2i32(h == 0) != 0 {
		goto d
	}
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	m.StepsLeft = b
	return 0
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	h = x
	goto c
d:
	c = 0
	y = m.G1
	if y == 2 {
		goto h
	}
	j = c
	k = c
i:
	F = m.G1
	if F == 2 {
		goto j
	}
	l = c
k:
	N = m.G1
	if N == 0 {
		goto l
	}
	e = j
	f = k
m:
	P = m.G1
	o = 0
	if base.B2i32(P == o)|base.B2i32(l == o) != 0 {
		goto n
	}
o:
	R = m.G1
	if R == 0 {
		goto p
	}
a:
	ab = m.G1
	if ab == 1 {
		goto g
	}
	goto e
h:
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
	goto i
q:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 8
	goto a
j:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	l = L
	goto k
l:
	O = m.G0
	d = O - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	e = n
	f = d
	goto m
n:
	m.StepsLeft = b - 1
	Fn6440(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto q
	}
	goto o
p:
	m.G0 = f + 16
	goto a
f:
	m.StepsLeft = b
	return 2
}
func Fn5300(m *base.Module, l0 int32) {
	b := m.StepsLeft
	d := m.M
	var g, a, e, c, f int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(d, uint32(l0)))
	a = g
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = a | 4096
	if e == a {
		goto a
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a == c {
		goto c
	}
	f = c
d:
	*(*int32)(unsafe.Add(d, uint32(l0))) = f
	if a != c {
		a = c
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	f = e
	goto d
}
func Fn5301(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	if l0 == 0 {
	} else {
		if l0&3 != 0 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = b & -4097
		}
	}
	return
}
func Fn5344(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, e, v, d, w, x, y, z, l, A, B, i, C, n, D, j int32
	var E, F, o, f, G, H, p, I, J, q, r, k, K, L, c, N int32
	var g, s, h, t int32
	u = m.G0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u-16)+12)) = e
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	d = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(d+16)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z&2147418113 == 1717960705 {
		goto i
	}
	l = d + 28
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(l) < uint32(A+B<<2) {
		d = l
		goto f
	}
b:
	q = e + 68
j:
	r = 2
	k = *(*int32)(unsafe.Add(a, uint32(q)))
	if k == 0 {
		c = r
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K&126976 != 8192 {
		c = r
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k+12)))
	c = L
d:
	if c == 2 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	g = N
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = g | 4096
	if s == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == h {
		goto l
	}
	t = h
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if g != h {
		g = h
		goto k
	}
a:
	m.StepsLeft = b
	return c
e:
	q = f - 8
	goto j
c:
	G = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	if G == f {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	p = 5
	if H&p != p {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if J&1 == 0 {
		goto e
	}
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(d+8)))
	o = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if o == 0 {
		goto b
	}
	f = o
	goto c
n:
	i = *(*int32)(unsafe.Add(a, uint32(d+16)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if C&2 != 0 {
		f = i
		goto c
	}
	n = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(n-4)))
	j = D & -4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E&2 == 0 {
		n = j
		goto o
	}
	f = j
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if x != 0 {
		goto n
	}
	goto h
l:
	t = s
	goto m
}
func Fn5350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, l, n, o, d, e, f, p, q, r, s int32
	var t, u, v int32
	c = 0
	g = m.G1
	h = m.G1
	if h == 2 {
		goto a
	}
	d = c
b:
	if base.B2i32(g == c)|base.B2i32(d == 0) != 0 {
		goto c
	}
d:
	q = m.G1
	if q == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 4
	m.StepsLeft = b
	return 0
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	d = o
	goto b
c:
	e = 1
	f = 0
	m.StepsLeft = b - 1
	Fn2356(m, e, 16850202, f)
	a = m.M
	b = m.StepsLeft
	p = m.G1
	if p == e {
		goto f
	}
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, l, n, o, d, e, f, p, q, r, s int32
	var t, u int32
	c = 0
	g = m.G1
	h = m.G1
	if h == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(g == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u + 4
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
	d = o
	goto c
d:
	e = 1
	f = 0
	m.StepsLeft = b - 1
	Fn2356(m, e, 16879230, f)
	a = m.M
	b = m.StepsLeft
	p = m.G1
	if p == e {
		goto e
	}
	goto a
	goto a
}
func Fn5366(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b&65536 != 0 {
		a = 6
		goto b
	}
a:
	a = 0
b:
	return a
}
func Fn5412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn8209(m, l1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c == 0 {
		m.StepsLeft = a
		return -5
	}
b:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = d
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = l1
	m.StepsLeft = a
	return d
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto b
}
func Fn5416(m *base.Module, l0 int32) int32 {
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
func Fn5417(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn5421(m *base.Module, l0 int32) int32 {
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
	l = Fn5421(m, y)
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
func Fn5451(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((b-65)&255) < 26 {
		goto a
	}
	if 25 < uint32((b-97)&255) {
		d = 0
		goto b
	}
	c = -32
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = c + e
	d = 1
b:
	return d
a:
	c = 32
	goto c
}
func Fn5467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return -2
}
func Fn5468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) < uint32(l1) {
		goto b
	}
a:
	a = 0
c:
	return a
b:
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if b == 10 {
		a = 1
		goto c
	}
	goto a
	goto a
}
func Fn5469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 1
}
func Fn5471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return a
}
func Fn5472(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 255 < uint32(l0) {
		a = -400
	} else {
		a = 1
	}
	return a
}
func Fn5473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b int32
	a = l0
	if uint32(a) <= 255 {
		*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(a)
		b = 1
	} else {
		b = -400
	}
	return b
}
func Fn5474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return l1
}
func Fn5475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn5476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 127 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[34]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn5487(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f int32
	var c int64
	if l0 != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0)))
		if 0 < d {
			e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
			m.StepsLeft = a - 1
			Fn8210(m, e)
			b = m.M
			a = m.StepsLeft
			f = *(*int32)(unsafe.Add(b, uint32(l0+12)))
			m.StepsLeft = a - 1
			Fn8210(m, f)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, x, y, N, c, d, j, e, k, O, z, A, P, B, C, D int32
	var E, F, G, H, I, l, f, g, n, Q, R, o, p, q, r, s int32
	var J, t, S, h, u, v, T, i, K int32
	var L int64
	_ = S
	w = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if w != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	d = l1 + 1
	j = 0
	e = d >> 16
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if k != 0 {
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = 4
	P = *(*int32)(unsafe.Add(a, uint32(c+A)))
	B = P - 1
	L = base.I64_extend_i32_s(e) * -7046029254386353131
	C = B & base.I32_wrap_i64(int64(uint64(L)>>32)^L)
	D = z + C<<(uint(A)%32)
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E < 0 {
		i = j
		goto a
	}
	if e != E {
		goto e
	}
	l = D
f:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l
	f = l
g:
	g = d & 65535
	n = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if Q == -1 {
		goto h
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if o < p {
		goto i
	}
	v = o
j:
	if p <= v {
		i = j
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(n+v<<1))))
	i = base.B2i32(T == d&65535)
a:
	K = i
k:
	m.StepsLeft = b
	return K
b:
	x = 1
	y = l1 + x
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w+y>>3))))
	m.StepsLeft = b
	return int32(uint32(N)>>(uint(y&7)%32)) & x
c:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O == e {
		f = k
		goto g
	}
	goto d
e:
	F = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = (F + 1) & B
	H = z + G<<4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I < 0 {
		i = j
		goto a
	}
	if e != I {
		F = G
		goto l
	}
	l = H
	goto f
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(g)>>3)))))
	K = int32(uint32(R)>>(uint(d&7)%32)) & 1
	goto k
i:
	q = p
	r = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = base.I32_div_s(q+r, int32(2))
	J = 1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(n+s<<(uint(J)%32)))))
	S = base.B2i32(uint32(t) < uint32(g))
	if uint32(t) < uint32(g) {
		goto n
	}
	h = r
o:
	if uint32(t) < uint32(g) {
		goto p
	}
	u = s
q:
	if h < u {
		q = u
		r = h
		goto m
	}
	v = h
	goto j
n:
	h = s + J
	goto o
p:
	u = q
	goto q
}
func Fn5501(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn8210(m, c)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l1+20)))
	m.StepsLeft = a - 1
	Fn8210(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn8210(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn8210(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn5507(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	if a == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(a+12)))
	return c
}
func Fn5509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, e, i, f, c, j, k, g, l, h, n, o int32
	d = l1 + 8
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= e {
		i = *(*int32)(unsafe.Add(a, uint32(l1+20)))
		f = 0
		c = i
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
				f = g
				c = c + 4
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
func Fn5514(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	m.StepsLeft = a - 1
	b = Fn8209(m, 44)
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		d = 8
		*(*int32)(unsafe.Add(c, uint32(b))) = d
		*(*int32)(unsafe.Add(c, uint32(b+d))) = 0
		*(*int32)(unsafe.Add(c, uint32(b+4))) = l0
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn5515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, d, g int32
	m.StepsLeft = a - 1
	b = Fn8209(m, 44)
	c = m.M
	a = m.StepsLeft
	if b == 0 {
	} else {
		e = 8
		*(*int32)(unsafe.Add(c, uint32(b))) = e
		f = 0
		*(*int32)(unsafe.Add(c, uint32(b+e))) = f
		*(*int32)(unsafe.Add(c, uint32(b+4))) = l1
		if l0 == f {
		} else {
			d = l0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = *(*int32)(unsafe.Add(c, uint32(d+8)))
				if g != 0 {
					d = g
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(c, uint32(d+8))) = b
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5517(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a int32
	m.StepsLeft = b - 1
	a = Fn8209(m, 44)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		*(*int64)(unsafe.Add(c, uint32(a))) = 6
		*(*int32)(unsafe.Add(c, uint32(a+8))) = l0
		*(*int64)(unsafe.Add(c, uint32(a+12))) = 0
		*(*int32)(unsafe.Add(c, uint32(a+40))) = 0
		*(*int64)(unsafe.Add(c, uint32(a+20))) = 4294967295
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn5519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, e, A, g, f, i, r, s, t, u, B, h, C, v int32
	var D, E, k, w, F, j, x, G, H, l, d, y, I, n, J, z int32
	var o, K, L, N, O, P int32
	m.StepsLeft = b - 1
	c = Fn8209(m, 44)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	q = c + 20
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	e = l1 - l0
	if p < e {
		goto g
	}
h:
	l = 0
c:
	if l == 0 {
		goto i
	}
	if c == 0 {
		goto d
	}
	d = c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(y-8) {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5512(m, J)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		d = z
		goto j
	}
d:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = A - g
	i = f + e
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = 0
	if base.B2i32(i < 24)&base.B2i32(r <= s) == s {
		goto l
	}
	w = g + f
	if e != 0 {
		goto m
	}
n:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(F)
e:
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H + f + e
	goto h
b:
	x = j + f
	if e != 0 {
		goto o
	}
p:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = t
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	goto e
l:
	t = i + 16
	if t <= r {
		goto q
	}
	if c+20 == g {
		goto r
	}
	v = i + 17
	if g != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	E = Fn8209(m, v)
	a = m.M
	b = m.StepsLeft
	k = E
t:
	if k != 0 {
		j = k
		goto b
	}
	l = -5
	goto c
q:
	u = g + f
	if e != 0 {
		goto u
	}
v:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(B)
	goto e
u:
	base.MemoryCopy(m, u, l0, e)
	goto v
r:
	m.StepsLeft = b - 1
	h = Fn8209(m, i+17)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto w
	}
	if f <= 0 {
		j = h
		goto b
	}
	if f != 0 {
		goto x
	}
y:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(C)
	j = h
	goto b
w:
	l = -5
	goto c
x:
	base.MemoryCopy(m, h, g, f)
	goto y
s:
	m.StepsLeft = b - 1
	D = Fn8212(m, g, v)
	a = m.M
	b = m.StepsLeft
	k = D
	goto t
m:
	base.MemoryCopy(m, w, l0, e)
	goto n
o:
	base.MemoryCopy(m, x, l0, e)
	goto p
i:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
z:
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5512(m, P)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	O = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn8210(m, O)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5512(m, N)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5512(m, L)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	o = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if o == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn8210(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, o)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	switch y {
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
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if I == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if n == 0 {
		goto a
	}
	if n == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8210(m, n)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn5524(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = l1
	return
}
func Fn5533(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a int32
	m.StepsLeft = c - 1
	a = Fn8209(m, 44)
	b = m.M
	c = m.StepsLeft
	if a != 0 {
		*(*int64)(unsafe.Add(b, uint32(a))) = 6
		*(*int64)(unsafe.Add(b, uint32(a+8))) = 1
		*(*int32)(unsafe.Add(b, uint32(a+40))) = 0
		*(*int64)(unsafe.Add(b, uint32(a+20))) = 4294967295
		if l1 != 0 {
			*(*int32)(unsafe.Add(b, uint32(a+4))) = 1024
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(a+16))) = l0
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn5536(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a int32
	m.StepsLeft = b - 1
	a = Fn8209(m, 44)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		*(*int64)(unsafe.Add(c, uint32(a))) = 6
		*(*int64)(unsafe.Add(c, uint32(a+8))) = 2
		*(*int32)(unsafe.Add(c, uint32(a+40))) = 0
		*(*int64)(unsafe.Add(c, uint32(a+20))) = 4294967295
		*(*int32)(unsafe.Add(c, uint32(a+16))) = l0
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn5559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, f, h, b, i int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(g-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = h
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+312)))
	return i
}
func Fn5560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, e, f, i, b, g int32
	h = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(h-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = i
		}
	}
	if l0&-3 != 0 {
		g = 6
	} else {
		g = l0
	}
	*(*int32)(unsafe.Add(a, uint32(b+312))) = g
	return
}
func Fn5561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, e, f, j, b, g, k, h int32
	i = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(i-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = j
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+312)))
	if uint32(g) <= 6 {
		k = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[88])))
		h = k
	} else {
		h = 2
	}
	return h
}
func Fn5562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, f, h, b, i int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(g-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = h
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+316)))
	return i
}
func Fn5563(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, e, f, h, b int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(g-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = h
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b+316))) = l0
	return
}
func Fn5565(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	c = *(*int32)(unsafe.Add(a, uint32(b+552)))
	return c
}
func Fn5615(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3750763034362895579
	return
}
func Fn5617(m *base.Module, l0 int32) int64 {
	d := m.M
	var a, b, c int64
	a = 1
	b = *(*int64)(unsafe.Add(d, uint32(l0)))
	if uint64(b) <= uint64(a) {
		c = a
	} else {
		c = b
	}
	return c
}
func Fn5622(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, n, f, g, c, h, i, j, o, d, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(e+108)))
	f = n + 280
	g = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if g != 0 {
		c = g
		h = f
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = h + 32
			j = *(*int32)(unsafe.Add(a, uint32(c+4)))
			if j != 0 {
				o = *(*int32)(unsafe.Add(a, uint32(j+8)))
				d = o<<2 + i
			} else {
				d = i
			}
			k = *(*int32)(unsafe.Add(a, uint32(c+12)))
			if k != 0 {
				c = k
				h = d
				continue
			}
			break
			break
		}
		l = d
	} else {
		l = f
	}
	m.StepsLeft = b
	return l
}
func Fn5623(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn4226(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2893(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5632(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 2
	*(*int32)(unsafe.Add(b, uint32(l0+244))) = a
	return a
}
func Fn5633(m *base.Module) int32 {
	a := m.M
	var f, b, c, d, g, h, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c+28)))
	g = *(*int32)(unsafe.Add(a, uint32(d+248)))
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(d+244)))
		e = h
	} else {
		e = 2
	}
	m.G0 = b + 16
	return e
}
func Fn5635(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+248)))
	if c != 0 {
		a = 2
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0+244)))
		a = d
	}
	return a
}
func Fn5741(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if 5 <= uint32(c) {
	} else {
	}
	m.StepsLeft = a - 1
	Fn2967(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5742(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[10])))
		b = d<<2 + 24
	} else {
		b = 24
	}
	return int32(int64(b)+int64(int32(8)<<(uint(a)%32))) - 24
}
func Fn5744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, f, j, g, k, o, e, p, h, q, r, i, s, t, u int32
	var v, w, x, c, l int32
	d = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == d {
		goto d
	}
	e = j
e:
	if e != 0 {
		goto f
	}
g:
	h = e
b:
	m.StepsLeft = b - 1
	q = Fn2800(m, h)
	a = m.M
	b = m.StepsLeft
	i = q
h:
	if l0 == 0 {
		c = l0
		goto a
	}
	if l0&3 != 0 {
		c = l0
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		c = l0
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w&31 != 30 {
		c = l0
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = x
a:
	m.G0 = f + 16
	if c != l0 {
		goto i
	}
	l = d
j:
	m.StepsLeft = b
	return l
k:
	r = *(*int32)(unsafe.Add(a, uint32(e+328)))
	i = r
	goto h
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	e = o
	goto e
f:
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn5751(m *base.Module) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, _consts[89]))
	d = *(*int32)(unsafe.Add(b, _consts[90]))
	if d != 0 {
		a = c
	} else {
		a = 0
	}
	return a
}
func Fn5770(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, _consts[89]))
	d = *(*int32)(unsafe.Add(b, _consts[90]))
	if d != 0 {
		a = c << 4
	} else {
		a = 0
	}
	return a
}
func Fn5771(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 31 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[91])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn5774(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g int32
	_ = f
	d = *(*int32)(unsafe.Add(a, _consts[62]))
	b = l0 << 2
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = e + c
	f = 18654348
	g = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = g + c
	if 65 <= uint32(l0) {
		*(*int32)(unsafe.Add(a, _consts[62])) = 28
	} else {
		switch l0 - 9 {
		case 0, 10:
			*(*int32)(unsafe.Add(a, _consts[62])) = 28
		default:
			*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[94]))) = 3453
		}
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = d
	return
}
func Fn5813(m *base.Module, l0 int32) {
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
			g = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[10])))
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
func Fn5814(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 5 <= uint32(d) {
	} else {
	}
	m.StepsLeft = a - 1
	Fn2967(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5815(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 5 <= uint32(d) {
	} else {
	}
	m.StepsLeft = a - 1
	Fn2967(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5816(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[10])))
		b = d << 2
	} else {
		b = 0
	}
	return int32(int64(b) + int64(int32(12)<<(uint(a)%32)))
}
func Fn5817(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[10])))
		b = d << 2
	} else {
		b = 0
	}
	return int32(int64(b)+int64(int32(12)<<(uint(a)%32))) + 24
}
func Fn5839(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = l1*1520566272 | int32(uint32(l1*-862048943)>>15) ^ l0
	return int32(uint32(a*461845907)>>21) | a*967612416
}
func Fn5840(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = l0 + l1
	b = int32(uint32(a*-862048943)>>15) | a*1520566272 ^ l0
	return int32(uint32(b*461845907)>>21) | b*967612416
}
func Fn5841(m *base.Module, l0 int32) int32 {
	var a, b, c int32
	a = 16
	b = (int32(uint32(l0)>>(uint(a)%32)) ^ l0) * -2048144789
	c = (int32(uint32(b)>>13) ^ b) * -1028477387
	return int32(uint32(c)>>(uint(a)%32)) ^ c
}
func Fn5842(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != l1)
}
func Fn5843(m *base.Module, l0 int32) int32 {
	var a int32
	a = 3
	return l0<<(uint(a)%32) | int32(uint32(l0)>>11) ^ int32(uint32(l0)>>(uint(a)%32))
}
func Fn5848(m *base.Module, l0 int32) {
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
			g = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[10])))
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
func Fn5850(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if 5 <= uint32(c) {
	} else {
	}
	m.StepsLeft = a - 1
	Fn2967(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5851(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[10])))
		b = d<<2 + 24
	} else {
		b = 24
	}
	return int32(int64(b) + int64(int32(8)<<(uint(a)%32)))
}
func Fn5862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, b, k, h, i, j, c, l, d, e int32
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l1))))
	b = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if b == 0 {
		d = g
		e = b
		goto a
	}
	if g != b {
		d = g
		e = b
		goto a
	}
	k = 1
	h = l0 + k
	i = l1 + k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(i))))
	c = int32(*(*uint8)(unsafe.Add(f, uint32(h))))
	if c == 0 {
		d = j
		e = c
		goto a
	}
	l = 1
	if j == c {
		h = h + l
		i = i + l
		goto b
	}
	d = j
	e = c
a:
	m.StepsLeft = a
	return e - d
}
func Fn5863(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var a9, o, ba, p, bb, R, q, bc, z, f, S, T, U, V, A, W int32
	var X, Y, B, Z, aa, bd, j, c, g, ab, d, ac, r, ad, ae, C int32
	var D, af, s, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, E, be, av, bf, aw, bg, ax, k, F, ay, G, t, u, v int32
	var az, aA, aB, aC, aD, H, I, J, K, w, aE, aF, aG, L, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, N, h, x, e int32
	var O, aV, bh, l, bi, aW, bj, aX, bk, aY, P, aZ, i, n, y, a0 int32
	var bl, a1, bm, a2, bn, a3, Q, a4, a5, a6, a7, a8 int32
	_ = bh
	if l0&3 == 0 {
		f = l0
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a9 == 0 {
		goto l
	}
	o = l0 + 1
	if o&3 == 0 {
		f = o
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ba == 0 {
		j = o
		goto b
	}
	p = l0 + 2
	if p&3 == 0 {
		f = p
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bb == 0 {
		j = p
		goto b
	}
	R = 3
	q = l0 + R
	if q&R == 0 {
		f = q
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bc == 0 {
		j = q
		goto b
	}
	z = l0 + 4
	if z&3 != 0 {
		j = z
		goto b
	}
	f = z
a:
	S = f - 5
	T = f - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	A = T + U
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = A
		goto m
	}
	Y = V
	B = A
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bd != 0 {
		Y = aa
		B = B + Z
		goto n
	}
	j = aa
b:
	c = j - l0
o:
	g = -2128831035
	ab = 0
	if uint32(c) < 4 {
		goto p
	}
	d = l0 & 3
	switch d - 1 {
	case 0:
		goto q
	case 1:
		av = ab
		goto d
	case 2:
		aw = ab
		goto e
	default:
	}
	ac = 4
	r = c - ac
	if r&ac != 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = int32(uint32(ad*-862048943)>>15) | ad*1520566272 ^ g
	C = l0 + 4
	D = int32(uint32(ae*461845907)>>21) | ae*967612416
	af = r
s:
	if uint32(r) < 4 {
		i = C
		n = D
		y = r
		goto c
	}
	s = C
	ag = D
	ah = af
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aj = -862048943
	ak = 15
	al = 1520566272
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	an = int32(uint32(am*aj)>>(uint(ak)%32)) | am*al ^ ag
	ao = 461845907
	ap = 21
	aq = 967612416
	ar = int32(uint32(ai*aj)>>(uint(ak)%32)) | ai*al ^ (int32(uint32(an*ao)>>(uint(ap)%32)) | an*aq)
	as = int32(uint32(ar*ao)>>(uint(ap)%32)) | ar*aq
	at = 8
	au = s + at
	E = ah - at
	if 3 < uint32(E) {
		s = au
		ag = as
		ah = E
		goto t
	}
	i = au
	n = as
	y = E
c:
	a0 = 0
	switch y - 1 {
	case 0:
		a2 = a0
		goto f
	case 1:
		a1 = a0
		goto g
	case 2:
		goto u
	default:
		a4 = n
	}
v:
	a5 = c ^ a4
	a6 = 16
	a7 = (int32(uint32(a5)>>(uint(a6)%32)) ^ a5) * -2048144789
	a8 = (int32(uint32(a7)>>13) ^ a7) * -1028477387
	m.StepsLeft = b
	return int32(uint32(a8)>>(uint(a6)%32)) ^ a8
l:
	c = 0
	goto o
h:
	a4 = (a3 ^ Q - base.I32_rotl(Q, int32(7))) * 461845907
	goto v
p:
	i = l0
	n = g
	y = c
	goto c
e:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ax = 3
	k = d << (uint(ax) % 32)
	F = (aw | bg) << (uint(k) % 32)
	ay = 4
	G = ay - d
	t = G << (uint(ax) % 32)
	u = l0 + G
	v = c - G
	if uint32(v) < uint32(ay) {
		h = u
		x = g
		e = v
		O = F
		goto i
	}
	az = c + d
	if az&4 == 0 {
		goto w
	}
	H = u
	I = g
	J = v
	K = F
x:
	if az&-4 == 8 {
		h = H
		x = I
		e = J
		O = K
		goto i
	}
	w = H
	aE = I
	aF = J
	aG = K
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = int32(int64(L<<(uint(t)%32)) | int64(int32(uint32(aH)>>(uint(k)%32))))
	aJ = -862048943
	aK = 15
	aL = 1520566272
	aM = int32(int64(int32(uint32(aG)>>(uint(k)%32))) | int64(aH<<(uint(t)%32)))
	aN = int32(uint32(aM*aJ)>>(uint(aK)%32)) | aM*aL ^ aE
	aO = 461845907
	aP = 21
	aQ = 967612416
	aR = int32(uint32(aI*aJ)>>(uint(aK)%32)) | aI*aL ^ (int32(uint32(aN*aO)>>(uint(aP)%32)) | aN*aQ)
	aS = int32(uint32(aR*aO)>>(uint(aP)%32)) | aR*aQ
	aT = 8
	aU = w + aT
	N = aF - aT
	if 3 < uint32(N) {
		w = aU
		aE = aS
		aF = N
		aG = L
		goto y
	}
	h = aU
	x = aS
	e = N
	O = L
i:
	aV = 0
	bh = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto z
	}
	l = d
A:
	switch l - 1 {
	case 0:
		aX = aV
		goto j
	case 1:
		aW = aV
		goto k
	case 2:
		goto B
	default:
		aY = l
	}
C:
	P = int32(int64(aY<<(uint(t)%32)) | int64(int32(uint32(O)>>(uint(k)%32))))
	if uint32(e) < uint32(d) {
		a3 = x
		Q = P
		goto h
	}
	aZ = P*1520566272 | int32(uint32(P*-862048943)>>15) ^ x
	i = h + l
	n = int32(uint32(aZ*461845907)>>21) | aZ*967612416
	y = e - l
	goto c
d:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	aw = bf<<8 | av
	goto e
q:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	av = be << 16
	goto d
r:
	C = l0
	D = g
	af = c
	goto s
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = int32(int64(int32(uint32(F)>>(uint(k)%32))) | int64(aA<<(uint(t)%32)))
	aC = int32(uint32(aB*-862048943)>>15) | aB*1520566272 ^ g
	aD = 4
	H = u + aD
	I = int32(uint32(aC*461845907)>>21) | aC*967612416
	J = v - aD
	K = aA
	goto x
z:
	l = e
	goto A
j:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aY = aX | bk
	goto C
k:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	aX = bj<<8 | aW
	goto j
B:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	aW = bi << 16
	goto k
f:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	a3 = n
	Q = a2 | bn
	goto h
g:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	a2 = bm<<8 | a1
	goto f
u:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	a1 = bl << 16
	goto g
}
func Fn5864(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var d, c, b, e, f, g, h int32
	d = int32(*(*uint8)(unsafe.Add(i, uint32(l0))))
	if d == 0 {
		m.StepsLeft = a
		return -2128831035
	}
	c = l0 + 1
	b = d
	e = -2128831035
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32((b-65)&255) < 26 {
			f = b | 32
		} else {
			f = b
		}
		g = (f ^ e) * 16777619
		h = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
		if h != 0 {
			c = c + 1
			b = h
			e = g
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return g
}
func Fn5870(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	m.StepsLeft = a - 1
	Fn2967(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5871(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a<<3 + 20
}
func Fn5872(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, a int32
	b = 1
	if l0 == 0 {
		a = b
	} else {
		if l0&3 != 0 {
			a = b
		} else {
			c = *(*int32)(unsafe.Add(d, uint32(l0)))
			a = base.B2i32(c&1073876992 == 0)
		}
	}
	return a
}
func Fn5934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, e, c, b int32
	a = 0
	if l1 == a {
		b = a
	} else {
		if l1&3 != 0 {
			b = a
		} else {
			e = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+1)))
			if e&1 != 0 {
				b = a
			} else {
				c = 1
				*(*uint8)(unsafe.Add(d, uint32(l2))) = uint8(c)
				b = c
			}
		}
	}
	return b
}
func Fn6049(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+12)))
	if b != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn6217(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, c int32
	if l0 != 0 {
		b = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			c = *(*int32)(unsafe.Add(d, uint32(b+8)))
			m.StepsLeft = a - 1
			Fn2967(m, b)
			d = m.M
			a = m.StepsLeft
			if c != 0 {
				b = c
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
func Fn6229(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&1040384 != 0 {
		return int32(uint32(a)>>13) & 127
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return c
}
func Fn6280(m *base.Module) {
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
	Fn2872(m, 18620560)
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
	Fn2872(m, 18620564)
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
func Fn6281(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, l, f, n, j, g, h, k, o, c, p, q, e, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i&1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 2
c:
	d = i & -2
	l = m.G0
	f = l - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f + 16
	goto d
e:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == 0 {
		goto f
	}
	c = j
g:
	if c == 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p != 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn2890(m, q, d)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	r = Fn2800(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, r, d)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	c = o
	goto g
}
func Fn6304(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 10) & base.B2i32(174 < uint32(l0))
}
func Fn6305(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 12) & base.B2i32(174 < uint32(l0))
}
func Fn6306(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 2) & base.B2i32(174 < uint32(l0))
}
func Fn6307(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 0) & base.B2i32(174 < uint32(l0))
}
func Fn6308(m *base.Module, l0 int32) int32 {
	d := m.M
	var c, a, b int32
	if l0&255 == 14 {
		goto a
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0+20)))
	a = c
b:
	b = base.B2i32(a&14 == 10)
c:
	return b
a:
	if uint32(l0) < 44800 {
		b = 0
		goto c
	}
	a = int32(uint32(l0) >> 8)
	goto b
}
func Fn6309(m *base.Module, l0 int32) int32 {
	d := m.M
	var c, a, b int32
	if l0&255 == 14 {
		goto a
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0+20)))
	a = c
b:
	b = base.B2i32(a&14 == 8)
c:
	return b
a:
	if uint32(l0) < 44800 {
		b = 0
		goto c
	}
	a = int32(uint32(l0) >> 8)
	goto b
}
func Fn6323(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn2890(m, p, d)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	q = Fn2800(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, q, d)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if j == 0 {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c = n
	goto e
}
func Fn6324(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, h, t, o, i, j, p, u, c, v, w, f, x, y, k int32
	var z, q, l, n, r, A, d, B, C, g, D int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = m.G0
	h = s - 16
	m.G0 = h
	if e == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	if t != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn8210(m, e)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = h + 16
	y = m.G0
	k = y - 16
	m.G0 = k
	if l0 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn8210(m, l0)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = k + 16
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o == 0 {
		goto g
	}
	c = o
h:
	if c == 0 {
		f = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if v != 0 {
		f = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn2890(m, w, e)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	x = Fn2800(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, x, e)
	a = m.M
	b = m.StepsLeft
	goto c
g:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	j = 0
	if i == j {
		f = j
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if p == 0 {
		f = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+12)))
	c = u
	goto h
f:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q == 0 {
		goto i
	}
	d = q
j:
	if d == 0 {
		g = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if B != 0 {
		g = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn2890(m, C, l0)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	D = Fn2800(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, D, l0)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	n = 0
	if l == n {
		g = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if r == 0 {
		g = n
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+12)))
	d = A
	goto j
}
func Fn6325(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn6326(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn6334(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a << 3
}
func Fn6343(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = l0 + 20
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if d&1 != 0 {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		c = e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	return f
}
func Fn6357(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	if l0&1 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	d = l0 & -2
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[9]))
	if l != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn8210(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	goto d
e:
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if i == 0 {
		goto f
	}
	c = i
g:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[3]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn2890(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn2800(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2890(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(g+28)))
	if j == 0 {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(j+12)))
	c = n
	goto g
}
func Fn6359(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, l, h, f, g, i, n, c, o, p, d, q int32
	j = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	m.StepsLeft = a - 1
	Fn2967(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.G0
	e = k - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[9]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8210(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[3]))
	if o != 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn2890(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn2800(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2890(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = n
	goto e
}
func Fn6360(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 8
}
func Fn6361(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, p, f, q, v, g, w, h, x, i, r, j, s, y, d int32
	var z, k, A, B, l, c, C, D, E, F, G, t, H, n, u int32
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < o {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	p = o
	f = e
	q = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = v + f
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w != 0 {
		goto h
	}
	n = p
i:
	u = q + 1
	if u < n {
		p = n
		f = f + 4
		q = u
		goto g
	}
	goto f
h:
	h = 0
	x = m.G0
	i = x - 16
	m.G0 = i
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r == h {
		goto j
	}
	d = r
k:
	if d != 0 {
		goto l
	}
b:
	k = d
c:
	m.StepsLeft = b - 1
	A = Fn2800(m, k)
	a = m.M
	b = m.StepsLeft
	l = A
m:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if E == l {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if F&128 == 0 {
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&31 != 30 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if t == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t
a:
	m.G0 = i + 16
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = H
	goto i
n:
	B = *(*int32)(unsafe.Add(a, uint32(d+328)))
	l = B
	goto m
j:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	if j == 0 {
		k = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if s == 0 {
		k = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(s+12)))
	d = y
	goto k
l:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if z == 0 {
		goto n
	}
	goto b
	goto b
}
func Fn6363(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != 0 {
		m.StepsLeft = a - 1
		Fn2967(m, l0)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn6364(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 8
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 8
}
func Fn6365(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, d, l, f, s, g, n, h, o, t, e, u, i, v, w int32
	var j, c, x, y, z, A, B, p, q, C int32
	k = 0
	if l0 == k {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto b
	}
	d = l0 + 12
	l = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 4 {
		goto b
	}
	f = 0
	s = m.G0
	g = s - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n == f {
		goto g
	}
	e = n
h:
	if e != 0 {
		goto i
	}
c:
	i = e
d:
	m.StepsLeft = b - 1
	v = Fn2800(m, i)
	a = m.M
	b = m.StepsLeft
	j = v
j:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	z = *(*int32)(unsafe.Add(a, uint32(y+36)))
	if z == j {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if A&128 == 0 {
		goto a
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&31 != 30 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if p == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
a:
	m.G0 = g + 16
	q = l + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(q) < uint32(C) {
		d = d + 8
		l = q
		goto f
	}
b:
	m.StepsLeft = b
	return
k:
	w = *(*int32)(unsafe.Add(a, uint32(e+328)))
	j = w
	goto j
g:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	if h == 0 {
		i = f
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if o == 0 {
		i = f
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(o+12)))
	e = t
	goto h
i:
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if u == 0 {
		goto k
	}
	goto c
	goto c
}
func Fn6398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	return a << 14 >> 31 & 6
}
func Fn6421(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	return 2
}
func Fn6449(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, f, d, e, g, c, j int32
	var h, k int64
	i = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn6459(m *base.Module) int32 {
	d := m.M
	var a, c, e, b int32
	a = 0
	c = *(*int32)(unsafe.Add(d, _consts[95]))
	if c == a {
		b = a
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(c+168)))
		if e != 0 {
			b = a
		} else {
			b = 1
		}
	}
	return b
}
func Fn6463(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, f, d int32
	a = 1
	b = l0 + 84
	c = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	if c&a != 0 {
		d = a
	} else {
		f = c | 1
		*(*uint8)(unsafe.Add(e, uint32(b))) = uint8(f)
		d = 0
	}
	return d
}
func Fn6471(m *base.Module) int32 {
	a := m.M
	var e, c, b, d, f, g int32
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(d+28)))
	g = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.G0 = b + c
	return g
}
func Fn6478(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	c = *(*int32)(unsafe.Add(a, uint32(b+560)))
	return c
}
func Fn6486(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, d, g, h, e, i, j int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		e = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		g = *(*int32)(unsafe.Add(a, uint32(d+28)))
		h = *(*int32)(unsafe.Add(a, uint32(g+12)))
		e = h
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+232)))
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.G0 = b + 16
	return j
}
func Fn6487(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, d, f, g int32
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(d+28)))
	g = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.G0 = b + c
	return g
}
func Fn6493(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, d, f, g, h int32
	e = m.G0
	b = 16
	c = e - b
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(d+28)))
	g = *(*int32)(unsafe.Add(a, uint32(f+b)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+200))))
	m.G0 = c + b
	return h << 30 >> 31 & 6
}
func Fn6494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, b, d, h, i, e, j, f, k int32
	g = m.G0
	c = 16
	b = g - c
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = *(*int32)(unsafe.Add(a, uint32(d+28)))
	i = *(*int32)(unsafe.Add(a, uint32(h+c)))
	e = i + 200
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l1&-3 != 0 {
		f = 2
	} else {
		f = 0
	}
	k = j&253 | f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k)
	m.G0 = b + 16
	return l1
}
func Fn6495(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, d, f, g, h int32
	e = m.G0
	b = 16
	c = e - b
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(d+28)))
	g = *(*int32)(unsafe.Add(a, uint32(f+b)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+200))))
	m.G0 = c + b
	return h << 29 >> 31 & 6
}
func Fn6496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, b, d, h, i, e, j, f, k int32
	g = m.G0
	c = 16
	b = g - c
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = *(*int32)(unsafe.Add(a, uint32(d+28)))
	i = *(*int32)(unsafe.Add(a, uint32(h+c)))
	e = i + 200
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l1&-3 != 0 {
		f = 4
	} else {
		f = 0
	}
	k = j&251 | f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k)
	m.G0 = b + 16
	return l1
}
func Fn6497(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, d, e, g, h, i int32
	f = m.G0
	b = 16
	c = f - b
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = 28
	g = *(*int32)(unsafe.Add(a, uint32(d+e)))
	h = *(*int32)(unsafe.Add(a, uint32(g+b)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+200))))
	m.G0 = c + b
	return i << (uint(e) % 32) >> 31 & 6
}
func Fn6498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, b, d, h, i, e, j, f, k int32
	g = m.G0
	c = 16
	b = g - c
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = *(*int32)(unsafe.Add(a, uint32(d+28)))
	i = *(*int32)(unsafe.Add(a, uint32(h+c)))
	e = i + 200
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l1&-3 != 0 {
		f = 8
	} else {
		f = 0
	}
	k = j&247 | f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k)
	m.G0 = b + 16
	return l1
}
func Fn6543(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[95]))
	return base.B2i32(a != 0)
}
func Fn6545(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	c = *(*int32)(unsafe.Add(a, uint32(b+572)))
	return c
}
func Fn6549(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n int64
	var o, f, d, j, p, q, g, r, k, h, i, l, s, c, t, u int32
	var e, v int32
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = o + 208
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d != 0 {
		goto e
	}
f:
	if d == 0 {
		goto c
	}
	j = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
c:
	q = m.G0
	g = q - 16
	m.G0 = g
	if l0 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	if r != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn8210(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	if l0 != d {
		f = d + 12
		goto d
	}
	goto f
g:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == 0 {
		goto h
	}
	c = k
i:
	if c == 0 {
		e = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if t != 0 {
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn2890(m, u, l0)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	v = Fn2800(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, v, l0)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	i = 0
	if h == i {
		e = i
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if l == 0 {
		e = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l+12)))
	c = s
	goto i
}
func Fn6551(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	if c != 0 {
		m.StepsLeft = a - 1
		Fn2967(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6552(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a<<2 + 40
}
func Fn6554(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a<<2 + 56
}
func Fn6556(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, k, e, p, f, l, g, n, q, d, r, h, s, t, i, b int32
	var u, v, w, x, y, o int32
	j = 16
	k = l0 + j
	e = 0
	p = m.G0
	f = p - j
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l == e {
		goto e
	}
	d = l
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = c - 1
	s = Fn2800(m, h)
	a = m.M
	c = m.StepsLeft
	i = s
h:
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	w = *(*int32)(unsafe.Add(a, uint32(v+36)))
	if w == i {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if x&128 == 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y&31 != 30 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if o == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o
a:
	m.G0 = f + 16
	m.StepsLeft = c
	return
i:
	t = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = t
	goto h
e:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if n == 0 {
		h = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(n+12)))
	d = q
	goto f
g:
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if r == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn6558(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, g, f, d, c, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e+160))))
	f = 3
	if g&f == f {
		goto a
	}
	d = e + 220
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != h {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
a:
	m.StepsLeft = b
	return 2
}
func Fn6563(m *base.Module) {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[96])) = a
	*(*uint8)(unsafe.Add(b, _consts[97])) = uint8(a)
	return
}
func Fn6683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2967(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = int32(*(*int8)(unsafe.Add(d, uint32(o)+uint32(_consts[98]))))
	if f == -1 {
		i = a
		j = c
		goto b
	}
	if 7 < f {
		i = a
		j = c
		goto b
	}
	g = a + 1
	h = c<<3 + f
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
func Fn6761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = int32(*(*int8)(unsafe.Add(d, uint32(o)+uint32(_consts[98]))))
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
func Fn6794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, f, d, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	e = h - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(c+28)))
		if f != 0 {
			d = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = *(*int32)(unsafe.Add(b, uint32(d+12)))
				m.StepsLeft = a - 1
				Fn2967(m, d)
				b = m.M
				a = m.StepsLeft
				if g != 0 {
					d = g
					continue
				}
				break
				break
			}
		} else {
		}
		m.StepsLeft = a - 1
		Fn2967(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn6804(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, d, k, l, n, f, t, g, o, h, p, u, e, v, i, w int32
	var x, j, b, y, z, A, B, C, q, r, D int32
	s = m.G0
	d = s - 16
	m.G0 = d
	k = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	n = d + 12
	f = 0
	t = m.G0
	g = t - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o == f {
		goto f
	}
	e = o
g:
	if e != 0 {
		goto h
	}
c:
	i = e
d:
	m.StepsLeft = c - 1
	w = Fn2800(m, i)
	a = m.M
	c = m.StepsLeft
	j = w
i:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if y == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	A = *(*int32)(unsafe.Add(a, uint32(z+36)))
	if A == j {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if B&128 == 0 {
		goto a
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C&31 != 30 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if q == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q
a:
	m.G0 = g + 16
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if r == D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
j:
	x = *(*int32)(unsafe.Add(a, uint32(e+328)))
	j = x
	goto i
f:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	if h == 0 {
		i = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if p == 0 {
		i = f
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+12)))
	e = u
	goto g
h:
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if v == 0 {
		goto j
	}
	goto c
	goto c
}
func Fn6807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	if l1 == 0 {
		return 2
	}
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	return a
}
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	return
}
func Fn6821(m *base.Module, l0 int32) int32 {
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
				Fn2967(m, d)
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
func Fn6827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, c, a int32
	b = 0
	if base.B2i32(l0&14 == 2)&base.B2i32(174 < uint32(l0)) != 0 {
		a = b
	} else {
		if base.B2i32(l0&14 == 12)&base.B2i32(174 < uint32(l0)) != 0 {
			a = b
		} else {
			c = 1
			*(*uint8)(unsafe.Add(d, uint32(l2))) = uint8(c)
			a = c
		}
	}
	return a
}
func Fn6867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 8
	return 0
}
func Fn6922(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	if l0 == 0 {
		a = l0
	} else {
		if l0&3 != 0 {
			a = l0
		} else {
			c = *(*int32)(unsafe.Add(b, uint32(l0)))
			if c&31 != 28 {
				a = l0
			} else {
				d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
				a = d
			}
		}
	}
	return a
}
func Fn6935(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g, h, i int32
	e = l0 + 16
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != e {
		c = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			d = *(*int32)(unsafe.Add(b, uint32(c)))
			g = 4
			h = c + g
			i = *(*int32)(unsafe.Add(b, uint32(h)))
			*(*int32)(unsafe.Add(b, uint32(d+g))) = i
			*(*int32)(unsafe.Add(b, uint32(i))) = d
			*(*int32)(unsafe.Add(b, uint32(h))) = c
			*(*int32)(unsafe.Add(b, uint32(c))) = c
			if d != e {
				c = d
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6937(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = 4
	e = *(*int32)(unsafe.Add(b, uint32(l0+d)))
	*(*int32)(unsafe.Add(b, uint32(c+d))) = e
	*(*int32)(unsafe.Add(b, uint32(e))) = c
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6939(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[99])) = l0
	return
}
func Fn6940(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return int32(uint32(c)>>10) & 1
}
func Fn6941(m *base.Module, l0 int32) int32 {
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
func Fn6944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if l0&255 != 14 {
		goto c
	}
b:
	b = 2
a:
	return b
c:
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	if l0&3 != 0 {
		b = a
		goto a
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0)))
	if c&31 != 20 {
		b = a
		goto a
	}
	goto b
	goto b
}
func Fn6985(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 4007
	return
}
func Fn7008(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn7014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn7026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, F, r, x, s, y, G, i, H, t, I, J, j, k int32
	var K, L, N, O, P, l, Q, R, z, S, e, f, T, u, A, v int32
	var B, U, n, V, w, W, X, o, p, Y, Z, aa, ab, ac, q, ad int32
	var ae, C, af, c, D, E int32
	var ag, ah int64
	if l3 == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 0
	F = m.G0
	r = F - 16
	m.G0 = r
	if g == h {
		e = h
		goto a
	}
	if g&3 != 0 {
		e = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if x == 0 {
		goto h
	}
	i = x
i:
	if i != 0 {
		goto j
	}
k:
	t = i
c:
	m.StepsLeft = b - 1
	I = Fn2800(m, t)
	a = m.M
	b = m.StepsLeft
	j = I
l:
	k = 0
	K = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if K == k {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	N = *(*int32)(unsafe.Add(a, uint32(L+36)))
	if N == j {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if O&128 == 0 {
		e = k
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(j+1340)))
	if P == 0 {
		e = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l+28))))
	if Q&1 == 0 {
		e = k
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l+8)))
	R = *(*int32)(unsafe.Add(a, uint32(l+4)))
	z = base.I32_wrap_i64(int64(uint64(ag*base.I64_extend_i32_u(g-R)) >> 48))
	S = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(z)>>3)&8188+316)))
	e = int32(uint32(S^-1)>>(uint(z)%32)) & 1
a:
	m.G0 = r + 16
	if e != 0 {
		goto m
	}
	f = 0
	T = m.G0
	u = T - 16
	m.G0 = u
	if d == f {
		c = f
		goto b
	}
	if d&3 != 0 {
		c = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if A == 0 {
		goto n
	}
	n = A
o:
	if n != 0 {
		goto p
	}
q:
	w = n
e:
	m.StepsLeft = b - 1
	W = Fn2800(m, w)
	a = m.M
	b = m.StepsLeft
	o = W
r:
	p = 0
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if Y == p {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+36)))
	if aa == o {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if ab&128 == 0 {
		c = p
		goto b
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(o+1340)))
	if ac == 0 {
		c = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q+28))))
	if ad&1 == 0 {
		c = p
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(q+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(q+4)))
	C = base.I32_wrap_i64(int64(uint64(ah*base.I64_extend_i32_u(d-ae)) >> 48))
	af = *(*int32)(unsafe.Add(a, uint32(q+int32(uint32(C)>>3)&8188+316)))
	c = int32(uint32(af^-1)>>(uint(C)%32)) & 1
b:
	m.G0 = u + 16
	if c != 0 {
		goto s
	}
	D = d
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	if c != 0 {
		goto u
	}
	E = 1
v:
	m.StepsLeft = b
	return E
g:
	m.StepsLeft = b
	return 1
w:
	J = *(*int32)(unsafe.Add(a, uint32(i+328)))
	j = J
	goto l
h:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	if s == 0 {
		t = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if y == 0 {
		t = h
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(y+12)))
	i = G
	goto i
j:
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if H == 0 {
		goto w
	}
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return 2
x:
	X = *(*int32)(unsafe.Add(a, uint32(n+328)))
	o = X
	goto r
n:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	if v == 0 {
		w = f
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if B == 0 {
		w = f
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(B+12)))
	n = U
	goto o
p:
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	if V == 0 {
		goto x
	}
	goto q
s:
	D = f
	goto t
u:
	E = 2
	goto v
}
func Fn7027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c | 8388608
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		b = 2
	} else {
		b = 0
	}
	return b
}
func Fn7028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = d | 8388608
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn7030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, e, q, j, n, k, o, r, f, s, l, t, u, g, h, v int32
	var w, x, y, z, i, A, B, p, C, d, D int32
	var E int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		m.StepsLeft = c
		return 0
	}
	e = 0
	q = m.G0
	j = q - 16
	m.G0 = j
	if b == e {
		d = e
		goto a
	}
	if b&3 != 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n == 0 {
		goto d
	}
	f = n
e:
	if f != 0 {
		goto f
	}
g:
	l = f
b:
	m.StepsLeft = c - 1
	t = Fn2800(m, l)
	a = m.M
	c = m.StepsLeft
	g = t
h:
	h = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if v == h {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	x = *(*int32)(unsafe.Add(a, uint32(w+36)))
	if x == g {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if y&128 == 0 {
		d = h
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g+1340)))
	if z == 0 {
		d = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i+28))))
	if A&1 == 0 {
		d = h
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(i+8)))
	B = *(*int32)(unsafe.Add(a, uint32(i+4)))
	p = base.I32_wrap_i64(int64(uint64(E*base.I64_extend_i32_u(b-B)) >> 48))
	C = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(p)>>3)&8188+316)))
	d = int32(uint32(C^-1)>>(uint(p)%32)) & 1
a:
	m.G0 = j + 16
	if d != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	m.StepsLeft = c
	return 1
j:
	u = *(*int32)(unsafe.Add(a, uint32(f+328)))
	g = u
	goto h
d:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	if k == 0 {
		l = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if o == 0 {
		l = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(o+12)))
	f = r
	goto e
f:
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if s == 0 {
		goto j
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = c
	return 2
}
func Fn7031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, a int32
	if l3 != 0 {
		goto b
	}
a:
	a = 1
c:
	return a
b:
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b == l2 {
		a = 2
		goto c
	}
	goto a
	goto a
}
func Fn7033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, u, v, w, h, c, x, y, z, A, B int32
	var i, C, D, j, k, E, F, G, H, I, J, K, l, L, N, d int32
	var O, P, Q, e, f, R, n, S, T, U, V, W, X, Y, Z, o int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	g = 0
	p = m.G1
	q = m.G1
	if q == 2 {
		goto a
	}
	h = g
b:
	if base.B2i32(p == g)|base.B2i32(h == 0) != 0 {
		goto c
	}
d:
	ae = m.G1
	if ae == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	m.StepsLeft = b
	return 0
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = w
	goto b
c:
	c = 0
	x = m.G1
	if x == 2 {
		goto g
	}
	j = c
	k = c
h:
	E = m.G1
	if E == 2 {
		goto i
	}
	l = c
j:
	L = m.G1
	if L == 0 {
		goto k
	}
	e = j
	f = k
l:
	R = m.G1
	n = 0
	if base.B2i32(R == n)|base.B2i32(l == n) != 0 {
		goto m
	}
n:
	T = m.G1
	if T == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 1 {
		goto f
	}
	goto d
g:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = D
	k = C
	goto h
q:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
	goto p
i:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto j
k:
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	P = Fn2503(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn6283(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	e = O
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn2345(m, e, 16859295, f)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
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
func Fn7034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, u, v, w, h, c, x, y, z, A, B int32
	var i, C, D, j, k, E, F, G, H, I, J, K, l, L, N, d int32
	var O, P, Q, e, f, R, n, S, T, U, V, W, X, Y, Z, o int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	g = 0
	p = m.G1
	q = m.G1
	if q == 2 {
		goto a
	}
	h = g
b:
	if base.B2i32(p == g)|base.B2i32(h == 0) != 0 {
		goto c
	}
d:
	ae = m.G1
	if ae == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	m.StepsLeft = b
	return 0
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = w
	goto b
c:
	c = 0
	x = m.G1
	if x == 2 {
		goto g
	}
	j = c
	k = c
h:
	E = m.G1
	if E == 2 {
		goto i
	}
	l = c
j:
	L = m.G1
	if L == 0 {
		goto k
	}
	e = j
	f = k
l:
	R = m.G1
	n = 0
	if base.B2i32(R == n)|base.B2i32(l == n) != 0 {
		goto m
	}
n:
	T = m.G1
	if T == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 1 {
		goto f
	}
	goto d
g:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = D
	k = C
	goto h
q:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
	goto p
i:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto j
k:
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	P = Fn2503(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn6283(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	e = O
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn2345(m, e, 16859295, f)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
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
func Fn7043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, d, b, h, i, e int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	g = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	d = f + g<<2
	if uint32(l1) < uint32(d) {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(b+16)))
	i = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if i&128 == 0 {
		goto d
	}
	e = b + 28
	if uint32(e) < uint32(d) {
		b = e
		goto c
	}
	goto b
d:
	m.StepsLeft = a
	return b
}
func Fn7063(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0+68)))
	if a != -1 {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn7081(m *base.Module) int32 {
	a := m.M
	var g, c, d, e, f, h, b int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(g-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = h
		}
	}
	return b + 312
}
func Fn7119(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 30 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[100])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn7147(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn2890(m, p, d)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	q = Fn2800(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, q, d)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if j == 0 {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c = n
	goto e
}
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	if l3 != 0 {
		a = 1
	} else {
		*(*int32)(unsafe.Add(b, uint32(l1))) = 6
		a = 0
	}
	return a
}
func Fn7177(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[1])) = l0
	return
}
func Fn7180(m *base.Module) {
	a := m.M
	var b, c int32
	_ = b
	b = 18655976
	c = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = c + 1
	return
}
func Fn7183(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e&2 != 0 {
		d = 0
	} else {
		c = 4
		f = *(*int32)(unsafe.Add(a, uint32(b-c)))
		g = *(*int32)(unsafe.Add(a, uint32(f&-4+c)))
		d = g
	}
	return d
}
func Fn7215(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d | 4096
	return
}
func Fn7223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, c int32
	if l1&1 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		if 5 <= uint32(b) {
			e = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[10])))
			c = e<<2 + 24
		} else {
			c = 24
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = d + int32(int64(c)+int64(int32(8)<<(uint(b)%32)))
	} else {
	}
	return 0
}
func Fn7229(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if b == 0 {
		return 264
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	return d<<3 + 280
}
func Fn7230(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, e, o, f, k, g, l, p, d, q, h, r, s, i, b, t int32
	var u, v, w, x, n int32
	j = l0 + 8
	e = 0
	o = m.G0
	f = o - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == e {
		goto e
	}
	d = k
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = c - 1
	r = Fn2800(m, h)
	a = m.M
	c = m.StepsLeft
	i = r
h:
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	v = *(*int32)(unsafe.Add(a, uint32(u+36)))
	if v == i {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if w&128 == 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x&31 != 30 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if n == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
a:
	m.G0 = f + 16
	m.StepsLeft = c
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = s
	goto h
e:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if l == 0 {
		h = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l+12)))
	d = p
	goto f
g:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn7231(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	return
}
func Fn7235(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[102])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(base.B2i32(l1&-3 != 0))
	return l1
}
func Fn7252(m *base.Module) int32 {
	a := m.M
	var g, c, d, e, f, h, b int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(g-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = h
		}
	}
	return b + 316
}
func Fn7279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn7349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 12
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + d*b + b
	return 0
}
func Fn7352(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a << 2
}
func Fn7353(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, t, e, n, u, o, f, v, g, p, h, q, w, d, x int32
	var i, y, z, j, c, A, B, C, D, E, r, s, F int32
	k = 0
	l = l0 + 4
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	e = k
	n = k
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = u + e
	f = 0
	v = m.G0
	g = v - 16
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if p == f {
		goto h
	}
	d = p
i:
	if d != 0 {
		goto j
	}
b:
	i = d
c:
	m.StepsLeft = b - 1
	y = Fn2800(m, i)
	a = m.M
	b = m.StepsLeft
	j = y
k:
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if A == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	C = *(*int32)(unsafe.Add(a, uint32(B+36)))
	if C == j {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if D&128 == 0 {
		goto a
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&31 != 30 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if r == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r
a:
	m.G0 = g + 16
	s = n + 1
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(s) < uint32(F) {
		e = e + 4
		n = s
		goto g
	}
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(d+328)))
	j = z
	goto k
h:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	if h == 0 {
		i = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if q == 0 {
		i = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+12)))
	d = w
	goto i
j:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if x == 0 {
		goto l
	}
	goto b
	goto b
}
func Fn7354(m *base.Module, l0 int32, l1 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[0]))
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
	P = Fn2800(m, p)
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
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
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
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	if O == 0 {
		goto t
	}
	goto h
j:
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if S == f {
		goto u
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(q+584)))
	if U != 0 {
		d = f
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[66]))
	if V != 0 {
		d = f
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
func Fn7393(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, d, e, f, a int32
	b = 2
	if l0 == 0 {
		a = b
	} else {
		if l0&3 != 0 {
			a = b
		} else {
			d = *(*int32)(unsafe.Add(c, uint32(l0)))
			if d&31 != 26 {
				a = b
			} else {
				e = *(*int32)(unsafe.Add(c, uint32(l0+12)))
				if e != 2 {
					a = b
				} else {
					if d&262144 != 0 {
						a = b
					} else {
						f = *(*int32)(unsafe.Add(c, uint32(l0+4)))
						a = f
					}
				}
			}
		}
	}
	return a
}
func Fn7395(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, v, h, w, i, j, k, x, l, n, c, d, o, e, f, p int32
	var y, q, r, s, t, g int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn7397(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = g & -2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 18013944 {
		e = 1
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(b+52)))
	if d != 0 {
		b = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
}
func Fn7401(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = g & -2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 18014008 {
		e = 1
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(b+52)))
	if d != 0 {
		b = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
}
func Fn7430(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, e, o, f, k, g, l, p, d, q, h, r, s, i, b, t int32
	var u, v, w, x, n int32
	j = l0 + 4
	e = 0
	o = m.G0
	f = o - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == e {
		goto e
	}
	d = k
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = c - 1
	r = Fn2800(m, h)
	a = m.M
	c = m.StepsLeft
	i = r
h:
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	v = *(*int32)(unsafe.Add(a, uint32(u+36)))
	if v == i {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if w&128 == 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x&31 != 30 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if n == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
a:
	m.G0 = f + 16
	m.StepsLeft = c
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = s
	goto h
e:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if l == 0 {
		h = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l+12)))
	d = p
	goto f
g:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn7435(m *base.Module) int32 {
	a := m.M
	var h, b, i, d, e, f, g, j, c, k int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		c = d
	} else {
		e = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn7441(m *base.Module) {
	a := m.M
	var b, e, c, g, h, i, j, d, f int32
	b = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn7442(m *base.Module) {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[0]))
	if a != 0 {
	} else {
	}
	return
}
func Fn7449(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(g, uint32(l0)))
	if b == 0 {
		m.StepsLeft = a
		return 0
	}
	c = 0
	d = b
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = c + 28
		f = *(*int32)(unsafe.Add(g, uint32(d+16)))
		if f != 0 {
			c = e
			d = f
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return e
}
func Fn7490(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, l, d, c, n, e, o, p, f, g, h, i, q int32
	_ = k
	j = m.G0
	b = j - 16
	m.G0 = b
	k = 18661316
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = int32(int64(l) | int64(int32(1)<<(uint(l0)%32)))
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c != 0 {
		g = c
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(d+32)))
		e = *(*int32)(unsafe.Add(a, uint32(n+228)))
		if e != 0 {
			f = e
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(d+36)))
			p = *(*int32)(unsafe.Add(a, uint32(o+24)))
			f = p
		}
		g = f
	}
	h = 16
	i = g + h
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q | 4
	m.G0 = b + h
	return
}
func Fn7491(m *base.Module, l0 int32, l1 int32) {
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
func Fn7517(m *base.Module, l0 int32) int32 {
	var a int32
	a = 3
	return l0<<(uint(a)%32) | int32(uint32(l0)>>11) ^ int32(uint32(l0)>>(uint(a)%32))
}
func Fn7518(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c+20)))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(e) {
	} else {
	}
	m.StepsLeft = a - 1
	Fn2967(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2967(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7519(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		return 0
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(a) {
		e = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[10])))
		d = e << 2
	} else {
		d = 0
	}
	return int32(int64(d)+int64(int32(12)<<(uint(a)%32))) + 24
}
func Fn7523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, C, D, E, j, F, k, G, H, I, l, e, n, J, K int32
	var L, o, N, p, q, O, b, r, s, i, f, P, Q, R, t, S int32
	var u, T, U, V, v, g, w, W, X, Y, x, Z, y, z, aa, c int32
	var A, B int32
	var ab, ac, ad, ae int64
	h = 1
	if l0 == 0 {
		b = h
		goto a
	}
	if l0&3 != 0 {
		b = h
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if D == l2 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if E&128 == 0 {
		b = h
		goto a
	}
c:
	j = 0
	ab = *(*int64)(unsafe.Add(a, uint32(d+8)))
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	k = base.I32_wrap_i64(int64(uint64(ab*base.I64_extend_i32_u(l0-F)) >> 48))
	G = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(k)>>3)&8188+316)))
	if int32(uint32(G)>>(uint(k)%32))&1 == j {
		b = j
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2+776))))
	if H != 1 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I&32 != 0 {
		b = 1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2+780)))
	e = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	n = e + 28
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	K = J | 2
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(K)
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+776))) = uint8(L)
	o = 1
	ac = *(*int64)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	p = base.I32_wrap_i64(int64(uint64(ac*base.I64_extend_i32_u(l-N)) >> 48))
	q = e + int32(uint32(p)>>3)&8188 + 1084
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = int32(int64(O) | int64(o<<(uint(p)%32)))
	b = o
a:
	r = b
f:
	if r != 0 {
		goto g
	}
h:
	B = 2
i:
	return B
e:
	r = 1
	goto f
g:
	s = 0
	i = 1
	if l1 == s {
		c = i
		goto b
	}
	if l1&3 != 0 {
		c = i
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if P == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if Q == l2 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if R&128 == 0 {
		c = i
		goto b
	}
d:
	t = 0
	ad = *(*int64)(unsafe.Add(a, uint32(f+8)))
	S = *(*int32)(unsafe.Add(a, uint32(f+4)))
	u = base.I32_wrap_i64(int64(uint64(ad*base.I64_extend_i32_u(l1-S)) >> 48))
	T = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(u)>>3)&8188+316)))
	if int32(uint32(T)>>(uint(u)%32))&1 == t {
		c = t
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2+776))))
	if U != 1 {
		goto j
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V&32 != 0 {
		c = 1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2+780)))
	g = *(*int32)(unsafe.Add(a, uint32(v&-65536)))
	w = g + 28
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = W | 2
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(X)
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+776))) = uint8(Y)
	x = 1
	ae = *(*int64)(unsafe.Add(a, uint32(g+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(g+4)))
	y = base.I32_wrap_i64(int64(uint64(ae*base.I64_extend_i32_u(v-Z)) >> 48))
	z = g + int32(uint32(y)>>3)&8188 + 1084
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = int32(int64(aa) | int64(x<<(uint(y)%32)))
	c = x
b:
	A = c
k:
	if A != 0 {
		B = s
		goto i
	}
	goto h
j:
	A = 1
	goto k
}
func Fn7528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, e, c, q, r, s, g, t, h, u, v, w, i, d, j, x int32
	var y, z, k, A, l, n, B, b, o, p int32
	var C, D int64
	f = 0
	e = 1
	if l0 == f {
		b = e
		goto a
	}
	if l0&3 != 0 {
		b = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if r == l2 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if s&128 == 0 {
		b = e
		goto a
	}
b:
	g = 0
	C = *(*int64)(unsafe.Add(a, uint32(c+8)))
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	h = base.I32_wrap_i64(int64(uint64(C*base.I64_extend_i32_u(l0-t)) >> 48))
	u = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(h)>>3)&8188+316)))
	if int32(uint32(u)>>(uint(h)%32))&1 == g {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2+776))))
	if v != 1 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w&32 != 0 {
		b = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2+780)))
	d = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	j = d + 28
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = x | 2
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(y)
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+776))) = uint8(z)
	k = 1
	D = *(*int64)(unsafe.Add(a, uint32(d+8)))
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	l = base.I32_wrap_i64(int64(uint64(D*base.I64_extend_i32_u(i-A)) >> 48))
	n = d + int32(uint32(l)>>3)&8188 + 1084
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(B) | int64(k<<(uint(l)%32)))
	b = k
a:
	o = b
d:
	if o != 0 {
		goto e
	}
	p = 2
f:
	return p
c:
	o = 1
	goto d
e:
	p = f
	goto f
}
func Fn7535(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(c)))
			m.StepsLeft = a - 1
			Fn2967(m, c)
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
			m.StepsLeft = a - 1
			Fn2967(m, d)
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
func Fn7536(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(c)))
			m.StepsLeft = a - 1
			Fn2967(m, c)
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
			m.StepsLeft = a - 1
			Fn2967(m, d)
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
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7539(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn7546(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7547(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	var d, b, c, e, g, f int32
	d = l0 >> 31
	b = l0 ^ d - d
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = c + 1
		g = base.I32_div_u_s(b, int32(10))
		if 9 < uint32(b) {
			b = g
			c = e
			continue
		}
		break
		break
	}
	if l0 < 0 {
		f = c + 2
	} else {
		f = e
	}
	m.StepsLeft = a
	return f & 255
}
func Fn7554(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn7555(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	m.StepsLeft = a - 1
	Fn2967(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, g, h, e, d int32
	c = 0
	if l1 <= c {
		d = c
		goto a
	}
	b = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l0+b))))
	h = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[104]))))
	if h&1 == 0 {
		d = b
		goto a
	}
	e = b + 1
	if l1 != e {
		b = e
		goto b
	}
	d = l1
a:
	m.StepsLeft = a
	return d
}
func Fn7558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var d, b, c, i, j, e, f, g int32
	d = 0
	if l1 <= d {
		goto a
	}
	b = l0 - 1
	c = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(h, uint32(b+l1))))
	j = int32(*(*uint8)(unsafe.Add(h, uint32(i)+uint32(_consts[104]))))
	if j&1 == 0 {
		g = c
		goto c
	}
	e = 1
	f = c + e
	if l1 != f {
		b = b - e
		c = f
		goto b
	}
	g = l1
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
}
func Fn7559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, g, h, e, d int32
	c = 0
	if l1 <= c {
		d = c
		goto a
	}
	b = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l0+b))))
	h = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[104]))))
	if h&4 == 0 {
		d = b
		goto a
	}
	e = b + 1
	if l1 != e {
		b = e
		goto b
	}
	d = l1
a:
	m.StepsLeft = a
	return d
}
func Fn7560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[105]))))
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
func Fn7561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var c, b, f, e, d int32
	c = 0
	if l1 <= c {
		d = c
		goto a
	}
	b = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(g, uint32(l0+b))))
	if uint32((f-58)&255) < 246 {
		d = b
		goto a
	}
	e = b + 1
	if l1 != e {
		b = e
		goto b
	}
	d = l1
a:
	m.StepsLeft = a
	return d
}
func Fn7562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[105]))))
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
func Fn7563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, g, h, e, d int32
	c = 0
	if l1 <= c {
		d = c
		goto a
	}
	b = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l0+b))))
	h = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[105]))))
	if h&64 == 0 {
		d = b
		goto a
	}
	e = b + 1
	if l1 != e {
		b = e
		goto b
	}
	d = l1
a:
	m.StepsLeft = a
	return d
}
func Fn7564(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&248 == 48)
}
func Fn7565(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32((l0-48)&255) < 10)
}
func Fn7566(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[105]))))
	return int32(uint32(a&64) >> 6)
}
func Fn7576(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn7577(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 12
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c*a)+uint32(_consts[106]))))
	return d
}
func Fn7584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, f, g, d, e int32
	if uint32(l0) <= 130047 {
		a = 3
		c = 8
		f = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(l0)>>(uint(c)%32)))+uint32(_consts[107]))))
		g = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(l0)>>(uint(a)%32))&31|f<<5)+uint32(_consts[108]))))
		d = int32(*(*uint8)(unsafe.Add(b, uint32(l0&7|g<<(uint(a)%32))+uint32(_consts[109]))))
		e = base.B2i32(uint32(int32(uint32(d&240)>>4)) <= uint32(l1)) & int32(uint32(d&c)>>(uint(a)%32))
	} else {
		e = 0
	}
	return e
}
func Fn7598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7609(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = (l0 - 1) & 65535
	if uint32(a) <= 151 {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[110])))
		b = c
	} else {
		b = 16976656
	}
	return b
}
func Fn7651(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, c, f, i, j, g, k, l int32
	d = 0
	e = l0 + 32
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h != 0 {
		c = d
		f = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = *(*int32)(unsafe.Add(b, uint32(l0+36)))
			j = *(*int32)(unsafe.Add(b, uint32(i+c+4)))
			m.StepsLeft = a - 1
			Fn2967(m, j)
			b = m.M
			a = m.StepsLeft
			g = f + 1
			k = *(*int32)(unsafe.Add(b, uint32(e)))
			if uint32(g) < uint32(k) {
				c = c + 12
				f = g
				continue
			}
			break
			break
		}
	} else {
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	m.StepsLeft = a - 1
	Fn2967(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7652(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3325
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
	return
}
func Fn7653(m *base.Module, l0 int32) int32 {
	return l0 + 8
}
func Fn7654(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	a = l0 + 8
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	return
}
func Fn7655(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	a = l0 + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	return
}
func Fn7656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	return
}
func Fn7657(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	if l1 != 0 {
		a = 1
	} else {
		a = -1
	}
	*(*uint8)(unsafe.Add(b, uint32(l0+45))) = uint8(a)
	return
}
func Fn7658(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+44))) = uint8(a)
	return
}
func Fn7660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	c := m.M
	var a, h, n, i, g, j, k, l, o, e, p, q, d, b int32
	a = 0
	h = 4
	if l1 == a {
		d = h
		goto b
	}
	if l2 == 3 {
		goto f
	}
	if uint32(l2) < 5 {
		b = a
		goto a
	}
	k = 4
	l = l2 - k
	m.StepsLeft = f - 1
	o = Fn7561(m, l1+k, l)
	c = m.M
	f = m.StepsLeft
	if o != l {
		goto d
	}
	e = *(*int32)(unsafe.Add(c, uint32(l1)))
	if e <= 775106098 {
		goto g
	}
	if e == 775106099 {
		goto h
	}
	if e == 775237171 {
		goto c
	}
	if e != 775171635 {
		goto d
	}
i:
	d = 2
b:
	*(*int32)(unsafe.Add(c, uint32(l0+40))) = d
	b = 1
a:
	m.StepsLeft = f
	return b
c:
	d = 3
	goto b
e:
	d = 4
	goto b
d:
	if l2 != 6 {
		b = a
		goto a
	}
	p = *(*int32)(unsafe.Add(c, uint32(l1)))
	if p != 1702125932 {
		b = a
		goto a
	}
	q = *(*int32)(unsafe.Add(c, uint32(l1+2)))
	if q != 1953719668 {
		b = a
		goto a
	}
	goto e
f:
	n = int32(*(*uint16)(unsafe.Add(c, uint32(l1))))
	switch n - 11827 {
	case 0:
		goto j
	case 1:
	default:
		b = a
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(c, uint32(l1+1))))
	if j == 12590 {
		d = h
		goto b
	}
	if j != 12334 {
		b = a
		goto a
	}
	goto c
j:
	i = 1
	g = int32(*(*uint16)(unsafe.Add(c, uint32(l1+i))))
	if g == 13102 {
		d = i
		goto b
	}
	if g == 13614 {
		goto c
	}
	if g == 13358 {
		goto i
	}
	b = a
	goto a
g:
	if e == 774909492 {
		goto c
	}
	if e == 774975028 {
		goto e
	}
	goto d
h:
	d = 1
	goto b
}
func Fn7661(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	c := m.M
	var a, o, g, i, p, j, h, k, l, n, q, e, r, s, d, b int32
	a = 0
	o = m.G0
	g = o - 16
	m.G0 = g
	i = 4
	if l0 == a {
		d = i
		goto b
	}
	if l1 == 3 {
		goto f
	}
	if uint32(l1) < 5 {
		b = a
		goto a
	}
	l = 4
	n = l1 - l
	m.StepsLeft = f - 1
	q = Fn7561(m, l0+l, n)
	c = m.M
	f = m.StepsLeft
	if q != n {
		goto d
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	if e <= 775106098 {
		goto g
	}
	if e == 775106099 {
		goto h
	}
	if e == 775237171 {
		goto c
	}
	if e != 775171635 {
		goto d
	}
i:
	d = 2
b:
	*(*int32)(unsafe.Add(c, uint32(g+12))) = d
	b = 1
a:
	m.G0 = g + 16
	m.StepsLeft = f
	return b
c:
	d = 3
	goto b
e:
	d = 4
	goto b
d:
	if l1 != 6 {
		b = a
		goto a
	}
	r = *(*int32)(unsafe.Add(c, uint32(l0)))
	if r != 1702125932 {
		b = a
		goto a
	}
	s = *(*int32)(unsafe.Add(c, uint32(l0+2)))
	if s != 1953719668 {
		b = a
		goto a
	}
	goto e
f:
	p = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch p - 11827 {
	case 0:
		goto j
	case 1:
	default:
		b = a
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(c, uint32(l0+1))))
	if k == 12590 {
		d = i
		goto b
	}
	if k != 12334 {
		b = a
		goto a
	}
	goto c
j:
	j = 1
	h = int32(*(*uint16)(unsafe.Add(c, uint32(l0+j))))
	if h == 13102 {
		d = j
		goto b
	}
	if h == 13614 {
		goto c
	}
	if h == 13358 {
		goto i
	}
	b = a
	goto a
g:
	if e == 774909492 {
		goto c
	}
	if e == 774975028 {
		goto e
	}
	goto d
h:
	d = 1
	goto b
}
func Fn7662(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 1
	return
}
func Fn7663(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 4
	return
}
func Fn7664(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+48))) = uint8(a)
	return
}
func Fn7665(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+50))))
	return a
}
func Fn7666(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+46))) = uint8(a)
	return
}
func Fn7667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = l1
	return
}
func Fn7669(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	return a + l1*12
}
func Fn7671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a + l1<<3
}
func Fn7672(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+8))) = uint8(a)
	return
}
func Fn7675(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+172)))
	return a
}
func Fn7676(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+176)))
	return a
}
func Fn7677(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+452)))
	return a
}
func Fn7678(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn7680(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+336)))
	return base.B2i32(a == 18021532)
}
func Fn7683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7570(m, l0+364, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7685(m *base.Module, l0 int32) int32 {
	return l0 + 256
}
func Fn7686(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, i, e, c, j, g, k, s, l, h, n, o, p int32
	var t, q, r, u int64
	f = *(*int32)(unsafe.Add(b, uint32(l0+180)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+176)))
	if f != d {
		goto a
	}
	o = d
b:
	p = *(*int32)(unsafe.Add(b, uint32(l0+172)))
	m.StepsLeft = a - 1
	u = Fn7943(m, p, o-p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return u
a:
	i = 10
	e = f
	c = d - f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < 8 {
		goto d
	}
	j = 8
	t = *(*int64)(unsafe.Add(b, uint32(e)))
	q = t ^ base.I64_extend_i32_u(i)*72340172838076673
	r = -9187201950435737472
	if (72340172838076672-q|q)&r == r {
		e = e + j
		c = c - j
		goto c
	}
e:
	g = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = g + e
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if s == i {
		h = k
		goto g
	}
	l = g + 1
	if c != l {
		g = l
		goto f
	}
h:
	h = 0
g:
	if h != 0 {
		goto i
	}
	n = d
j:
	o = n
	goto b
d:
	if c == 0 {
		goto h
	}
	goto e
i:
	n = h + 1
	goto j
}
func Fn7687(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+216)))
	return a
}
func Fn7688(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+240)))
	return a
}
func Fn7689(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+276)))
	return a
}
func Fn7690(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+268)))
	return a
}
func Fn7691(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+372)))
	return a
}
func Fn7720(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, i, d, j, k, e, l, f, n, g, o, p, h, q int32
	r = *(*int32)(unsafe.Add(b, uint32(l0+432)))
	m.StepsLeft = a - 1
	Fn2967(m, r)
	b = m.M
	a = m.StepsLeft
	c = l0 + 4
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if i != 0 {
		d = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			j = *(*int32)(unsafe.Add(b, uint32(d)))
			m.StepsLeft = a - 1
			Fn2967(m, d)
			b = m.M
			a = m.StepsLeft
			if j != 0 {
				d = j
				continue
			}
			break
			break
		}
	} else {
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if k != 0 {
		e = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			l = *(*int32)(unsafe.Add(b, uint32(e)))
			m.StepsLeft = a - 1
			Fn2967(m, e)
			b = m.M
			a = m.StepsLeft
			if l != 0 {
				e = l
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	f = l0 + 16
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	if n != 0 {
		g = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			o = *(*int32)(unsafe.Add(b, uint32(g)))
			m.StepsLeft = a - 1
			Fn2967(m, g)
			b = m.M
			a = m.StepsLeft
			if o != 0 {
				g = o
				continue
			}
			break
			break
		}
	} else {
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if p != 0 {
		h = p
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			q = *(*int32)(unsafe.Add(b, uint32(h)))
			m.StepsLeft = a - 1
			Fn2967(m, h)
			b = m.M
			a = m.StepsLeft
			if q != 0 {
				h = q
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 0
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7792(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, n, o, p, q, c, k, r, s, d, h, e, f, t, g, i int32
	var l int32
	_ = t
	j = l0 + 380
	n = *(*int32)(unsafe.Add(a, uint32(l0+212)))
	if n == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+200)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	c = p - q
	k = 0
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+388)))
	d = k
	h = r - 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(uint32(h-d)>>1) + d
	f = *(*int32)(unsafe.Add(a, uint32(s+e<<2)))
	if f == c {
		l = e
		goto c
	}
	t = base.B2i32(uint32(f) < uint32(c))
	if uint32(f) < uint32(c) {
		goto d
	}
	g = d
e:
	if uint32(f) < uint32(c) {
		goto f
	}
	i = e - 1
g:
	if uint32(g) <= uint32(i) {
		d = g
		h = i
		goto b
	}
	l = g - 1
c:
	m.StepsLeft = b
	return k + l
a:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b
	return o - 1
d:
	g = e + 1
	goto e
f:
	i = h
	goto g
}
func Fn7802(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[111])))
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
func Fn7930(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	switch d - 2 {
	case 0:
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a - 1
		Fn2967(m, e)
		b = m.M
		a = m.StepsLeft
	default:
	case 2:
		c = *(*int32)(unsafe.Add(b, uint32(l0+12)))
		f = *(*int32)(unsafe.Add(b, uint32(c+8)))
		m.StepsLeft = a - 1
		Fn2967(m, f)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2967(m, c)
		b = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a - 1
	Fn2967(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7935(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+16)))
		m.StepsLeft = a - 1
		Fn2967(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn7939(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, i, b, c, f, g, h int32
	e = *(*int32)(unsafe.Add(d, uint32(l0+4)))
	if e == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(d, uint32(l0)))
	b = i
	c = e - 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*int8)(unsafe.Add(d, uint32(b))))
	g = 0
	if f < g {
		goto c
	}
	h = 1
	if c != 0 {
		b = b + h
		c = c - h
		goto b
	}
c:
	m.StepsLeft = a
	return base.B2i32(g <= f)
a:
	m.StepsLeft = a
	return 1
}
func Fn7940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	return a>>7 | 1
}
func Fn7991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, t, l, d, n, e, f, g, o, p, q, h, u, c, i, j int32
	var v, r, s int32
	_ = u
	if 255 < uint32(l0) {
		goto a
	}
	if !(14 < uint32(l1)) {
		k = 1
		t = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(k)%32))+uint32(_consts[113]))))
		m.StepsLeft = a
		return int32(uint32(t)>>(uint(l1)%32)) & k
	}
a:
	if uint32(l1) <= 695 {
		goto b
	}
	s = -6
c:
	m.StepsLeft = a
	return s
b:
	l = *(*int32)(unsafe.Add(b, uint32(l1<<2)+uint32(_consts[112])))
	d = 0
	n = l + 4
	e = *(*int32)(unsafe.Add(b, uint32(l)))
	if e != 0 {
		goto d
	}
	j = d
e:
	if uint32(j) < uint32(e) {
		goto f
	}
	r = d
g:
	s = r
	goto c
d:
	f = e
	g = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = f + g
	p = 1
	q = int32(uint32(o) >> (uint(p) % 32))
	h = *(*int32)(unsafe.Add(b, uint32(n+(o<<2|4))))
	u = base.B2i32(uint32(h) < uint32(l0))
	if uint32(h) < uint32(l0) {
		goto i
	}
	c = g
j:
	if uint32(h) < uint32(l0) {
		goto k
	}
	i = q
l:
	if uint32(c) < uint32(i) {
		f = i
		g = c
		goto h
	}
	j = c
	goto e
i:
	c = q + p
	goto j
k:
	i = f
	goto l
f:
	v = *(*int32)(unsafe.Add(b, uint32(n+j<<3)))
	r = base.B2i32(uint32(v) <= uint32(l0))
	goto g
}
func Fn7992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if l0 <= 695 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[112])))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn8000(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if uint32(l0) < 128 {
		return 1
	}
	if uint32(l0) < 2048 {
		return 2
	}
	if uint32(l0) < 65536 {
		return 3
	}
	if uint32(l0) < 1114112 {
		return 4
	}
	if 4294967293 < uint32(l0) {
		a = 1
	} else {
		a = -401
	}
	return a
}
func Fn8003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	if l0 <= 695 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[112])))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn8004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, d, e, c int32
	if uint32(l1) <= uint32(l0) {
		c = l1
		goto a
	}
	if uint32(l2) <= uint32(l1) {
		c = l1
		goto a
	}
	b = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = b - 1
	if uint32(b) <= uint32(l0) {
		goto c
	}
	e = int32(*(*int8)(unsafe.Add(f, uint32(b))))
	if e < -64 {
		b = d
		goto b
	}
c:
	c = d + 1
a:
	m.StepsLeft = a
	return c
}
func Fn8005(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(a)
	return a
}
func Fn8007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d, i int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e == 1 {
		f = 10
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
		b = 1
		c = l0 + b
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		h = g | 4
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
		d = b
	} else {
		d = 0
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	return d
}
func Fn8008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var b, c, e, j, k, f, d, g, h int32
	if l2 != 0 {
		goto b
	}
a:
	h = 0
c:
	m.StepsLeft = a
	return h
b:
	b = l0
	c = l1
	e = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
	k = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
	f = j - k
	if f != 0 {
		h = f
		goto c
	}
	d = 1
	g = e - d
	if g != 0 {
		b = b + d
		c = c + d
		e = g
		goto d
	}
	goto a
	goto a
}
func Fn8011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l0 + 65556
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l2
	return
}
func Fn8015(m *base.Module) int32 {
	a := m.M
	var b, c int32
	_ = b
	b = 18818000
	c = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = 0
	return c
}
func Fn8016(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[115])) = 16877255
	return 0
}
func Fn8018(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if l1 != c {
		*(*int32)(unsafe.Add(b, _consts[62])) = 28
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn8210(m, l0-24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	if 65 <= uint32(l0) {
		*(*int32)(unsafe.Add(a, _consts[62])) = 28
		return 3461
	}
	switch l0 - 9 {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[62])) = 28
		return 3461
	default:
		b = l0 << 2
		c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = l1
		return c
	}
}
func Fn8024(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var l, n, b, D, f, E, g, F, o, h, G, i, d, p, q, r int32
	var s, j, t, u, v, k, w, x, H, e, y, z, A, B, C, I int32
	l = 18586336
	if 4294967232 <= uint32(l0-65) {
		goto d
	}
	C = l
e:
	I = *(*int32)(unsafe.Add(c, _consts[116]))
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, _consts[116])) = 18818372
c:
	m.StepsLeft = a
	return C
d:
	n = l0
	b = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b&3 == 0 {
		d = b
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if D == 0 {
		goto g
	}
	f = b + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if E == 0 {
		e = f
		goto b
	}
	g = b + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if F == 0 {
		e = g
		goto b
	}
	o = 3
	h = b + o
	if h&o == 0 {
		d = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if G == 0 {
		e = h
		goto b
	}
	i = b + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
a:
	p = d - 5
	q = d - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	j = q + r
	t = *(*int32)(unsafe.Add(c, uint32(j)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = j
		goto h
	}
	v = s
	k = j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	H = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if H != 0 {
		v = x
		k = k + w
		goto i
	}
	e = x
b:
	y = e - b
j:
	z = 1
	A = y + b + z
	B = n - z
	if B != 0 {
		n = B
		b = A
		goto f
	}
	C = A
	goto e
g:
	y = 0
	goto j
	goto c
}
func Fn8037(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return
}
func Fn8057(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = base.I32_rotl(l0-4096, int32(20))
	if uint32(a) <= 11 {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[117])))
		b = c
	} else {
		b = 0
	}
	return b
}
func Fn8079(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, c, l, n, o, d, p, q, r, s int32
	var t, u int32
	e = m.G1
	if e == 2 {
		goto b
	}
	c = 0
c:
	l = m.G1
	if l == 0 {
		goto d
	}
e:
	o = m.G1
	d = 0
	if base.B2i32(o == d)|base.B2i32(c == d) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u + 4
	m.StepsLeft = b
	return
b:
	f = m.G2
	g = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h - 4
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	c = k
	goto c
d:
	n = *(*int32)(unsafe.Add(a, _consts[118]))
	if n != -1 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	Fn8080(m)
	a = m.M
	b = m.StepsLeft
	p = m.G1
	if p == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn8081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aj, q, h, ak, i, al, j, am, C, k, an, r, e, D, E int32
	var F, G, s, H, I, J, t, K, L, ao, g, N, ap, O, P, Q int32
	var u, R, S, T, v, U, w, V, x, W, X, d, f, l, Y, Z int32
	var aa, y, ab, ac, z, n, ad, A, o, p, B, ae, af, ag, ah, ai int32
	c = *(*int32)(unsafe.Add(b, _consts[119]))
	if l0 == 0 {
		goto g
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ak == 0 {
		goto h
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if al == 0 {
		g = i
		goto c
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if am == 0 {
		g = j
		goto c
	}
	C = 3
	k = c + C
	if k&C == 0 {
		e = k
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if an == 0 {
		g = k
		goto c
	}
	r = c + 4
	if r&3 != 0 {
		g = r
		goto c
	}
	e = r
b:
	D = e - 5
	E = e - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 4
	G = D + F
	s = E + F
	H = *(*int32)(unsafe.Add(b, uint32(s)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = s
		goto i
	}
	J = G
	t = s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 1
	L = J + K
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if ao != 0 {
		J = L
		t = t + K
		goto j
	}
	g = L
c:
	N = g - c
k:
	if uint32(l1) < uint32(N+1) {
		goto l
	}
	if (c^l0)&3 != 0 {
		goto m
	}
	if c&3 == 0 {
		d = c
		f = l0
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(O)
	if O == 0 {
		goto a
	}
	P = 1
	Q = l0 + P
	u = c + P
	if u&3 == 0 {
		goto n
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(R)
	if R == 0 {
		goto a
	}
	S = 2
	T = l0 + S
	v = c + S
	if v&3 == 0 {
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	*(*uint8)(unsafe.Add(b, uint32(T))) = uint8(U)
	if U == 0 {
		goto a
	}
	w = 3
	V = l0 + w
	x = c + w
	if x&w == 0 {
		goto p
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(W)
	if W == 0 {
		goto a
	}
	X = 4
	d = c + X
	f = l0 + X
d:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	Y = -2139062144
	if (16843008-l|l)&Y != Y {
		A = d
		o = l
		p = f
		goto e
	}
	Z = d
	aa = l
	y = f
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(y))) = aa
	ab = 4
	ac = y + ab
	z = Z + ab
	n = *(*int32)(unsafe.Add(b, uint32(z)))
	ad = -2139062144
	if (16843008-n|n)&ad == ad {
		Z = z
		aa = n
		y = ac
		goto q
	}
	A = z
	o = n
	p = ac
e:
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(o)
	if o&255 == 0 {
		goto a
	}
	B = A + 1
	ae = p
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 1
	ag = ae + af
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	*(*uint8)(unsafe.Add(b, uint32(ag))) = uint8(ah)
	if ah != 0 {
		B = B + af
		ae = ag
		goto r
	}
a:
	ai = l0
s:
	m.StepsLeft = a
	return ai
g:
	m.StepsLeft = a - 1
	aj = Fn8202(m, c)
	b = m.M
	a = m.StepsLeft
	q = aj + 1
	m.StepsLeft = a - 1
	h = Fn8209(m, q)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto f
	}
	if q == 0 {
		goto f
	}
	base.MemoryCopy(m, h, c, q)
f:
	if h != 0 {
		ai = h
		goto s
	}
	*(*int32)(unsafe.Add(b, _consts[62])) = 48
	m.StepsLeft = a
	return 0
h:
	N = 0
	goto k
l:
	*(*int32)(unsafe.Add(b, _consts[62])) = 68
	m.StepsLeft = a
	return 0
m:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	A = c
	o = ap
	p = l0
	goto e
n:
	d = u
	f = Q
	goto d
o:
	d = v
	f = T
	goto d
p:
	d = x
	f = V
	goto d
}
func Fn8093(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = 52
	return -1
}
func Fn8102(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(b - c)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	return
}
func Fn8105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	} else {
	}
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	} else {
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	} else {
	}
	if l3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 18589574
	} else {
	}
	return
}
func Fn8106(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[62])) = 61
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
	*(*int32)(unsafe.Add(a, uint32(F))) = 18589574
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
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[120]))))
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
func Fn8131(m *base.Module, l0 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, B, C, D, o, p, q, E, F, d, h, G, H, I, J, K float64
	var i, r, j, s, e, t, u, v, w, x, c, y float64
	var k, l, L, n int64
	var f, z, A int32
	g = base.F64_add(l0, float64(-1416.0996898839683))
	k = base.I64_reinterpret_f64(g)
	f = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if uint32(f-969) < 63 {
		goto c
	}
	if uint32(f) < 969 {
		goto d
	}
	if uint32(f) < 1033 {
		z = 0
		goto b
	}
	if k == -4503599627370496 {
		goto e
	}
	if f == 2047 {
		goto f
	}
	if k < 0 {
		goto g
	}
	m.StepsLeft = b - 1
	C = Fn8136(m, 0)
	a = m.M
	b = m.StepsLeft
	c = C
a:
	y = float64(2.247116418577895e+307)
	m.StepsLeft = b
	return base.F64_mul(base.F64_mul(c, y), y)
b:
	D = *(*float64)(unsafe.Add(a, _consts[121]))
	o = *(*float64)(unsafe.Add(a, _consts[122]))
	p = base.F64_add(base.F64_mul(g, D), o)
	q = base.F64_sub(p, o)
	E = *(*float64)(unsafe.Add(a, _consts[123]))
	F = *(*float64)(unsafe.Add(a, _consts[124]))
	d = base.F64_add(base.F64_mul(q, E), base.F64_add(base.F64_mul(q, F), g))
	h = base.F64_mul(d, d)
	G = *(*float64)(unsafe.Add(a, _consts[125]))
	H = *(*float64)(unsafe.Add(a, _consts[126]))
	I = *(*float64)(unsafe.Add(a, _consts[127]))
	J = *(*float64)(unsafe.Add(a, _consts[128]))
	l = base.I64_reinterpret_f64(p)
	A = base.I32_wrap_i64(l) << 4 & 2032
	K = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[129])))
	i = base.F64_add(base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(d, G), H)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(d, I), J)), base.F64_add(K, d)))
	L = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[130])))
	n = L + l<<45
	if z == 0 {
		goto h
	}
	x = base.F64_reinterpret_i64(n)
	c = base.F64_add(base.F64_mul(x, i), x)
	goto a
c:
	z = f
	goto b
d:
	c = float64(1)
	goto a
e:
	c = float64(0)
	goto a
f:
	c = base.F64_add(g, float64(1))
	goto a
g:
	m.StepsLeft = b - 1
	B = Fn8135(m, 0)
	a = m.M
	b = m.StepsLeft
	c = B
	goto a
h:
	if l&2147483648 == 0 {
		goto i
	}
	j = base.F64_reinterpret_i64(n + 4602678819172646912)
	s = base.F64_mul(j, i)
	e = base.F64_add(s, j)
	if base.F64_lt(e, float64(1)) != 0 {
		goto j
	}
	v = e
k:
	w = base.F64_mul(v, float64(2.2250738585072014e-308))
l:
	c = w
	goto a
i:
	r = base.F64_reinterpret_i64(n - 4544132024016830464)
	w = base.F64_mul(base.F64_add(base.F64_mul(r, i), r), float64(5.486124068793689e+303))
	goto l
j:
	t = float64(1)
	u = base.F64_add(e, t)
	v = base.F64_add(base.F64_add(u, base.F64_add(base.F64_add(s, base.F64_sub(j, e)), base.F64_add(e, base.F64_sub(t, u)))), float64(-1))
	goto k
}
func Fn8134(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
func Fn8135(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(1.2882297539194267e-231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn8136(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(3.105036184601418e+231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn8140(m *base.Module, l0 float64, l1 int32) float64 {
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
		p = Fn8140(m, base.F64_mul(c, float64(1.8446744073709552e+19)), l1)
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
func Fn8143(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn8149(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn8151(m *base.Module, l0 int64) int32 {
	var b, c, a int32
	var d, e int64
	b = base.I32_wrap_i64(int64(uint64(l0)>>52)) & 2047
	if uint32(b) < 1023 {
		a = 0
	} else {
		if 1075 < uint32(b) {
			a = 2
		} else {
			d = 1
			e = d << (uint(base.I64_extend_i32_u(1075-b)) % 64)
			if (e-d)&l0 != 0 {
				a = 0
			} else {
				if l0&e == 0 {
					c = 2
				} else {
					c = 1
				}
				a = c
			}
		}
	}
	return a
}
func Fn8163(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c - 1 | c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&8 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = d | 32
		return -1
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + e
	return 0
}
func Fn8167(m *base.Module, l0 int32) int32 {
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
	i = Fn8196(m, l0, h)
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
	l = Fn8196(m, l0, k)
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
func Fn8178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if l1 == 2 {
		goto b
	}
	if 1 < uint32(l1) {
		c = b
		goto c
	}
	if l1 != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 10
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e | 64
	c = 0
c:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto a
}
func Fn8191(m *base.Module, l0 int32, l1 int32) {
	if l1 != 0 {
		base.MemoryFill(m, l0, int32(0), l1)
	} else {
	}
	return
}
func Fn8193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, c, d, e int32
	b = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto b
	}
	c = b - 1
	d = c + l0
	e = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if e != l1&255 {
		b = c
		goto a
	}
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn8195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, D, e, r, f, s, t, g, u, d, j, v, k, w, x int32
	var y, l, n, z, o, A, i, B, c, h, E, C int32
	p = l1 & 255
	if p != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	D = Fn8202(m, l0)
	b = m.M
	a = m.StepsLeft
	h = D + l0
c:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == l1&255 {
		goto f
	}
	C = 0
g:
	m.StepsLeft = a
	return C
a:
	h = c
	goto c
b:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	v = -2139062144
	if (16843008-j|j)&v != v {
		o = d
		goto d
	}
	k = d
	w = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w ^ p*16843009
	y = -2139062144
	if (16843008-x|x)&y != y {
		o = k
		goto d
	}
	l = k + 4
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	z = -2139062144
	if (16843008-n|n)&z == z {
		k = l
		w = n
		goto h
	}
	o = l
d:
	A = o - 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = A + 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if B == 0 {
		c = i
		goto a
	}
	if B != l1&255 {
		A = i
		goto i
	}
	c = i
	goto a
j:
	e = l0 + 1
	if e&3 == 0 {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r == 0 {
		c = e
		goto a
	}
	if r == l1&255 {
		c = e
		goto a
	}
	f = l0 + 2
	if f&3 == 0 {
		goto l
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s == 0 {
		c = f
		goto a
	}
	if s == l1&255 {
		c = f
		goto a
	}
	t = 3
	g = l0 + t
	if g&t == 0 {
		goto m
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if u == 0 {
		c = g
		goto a
	}
	if u == l1&255 {
		c = g
		goto a
	}
	d = l0 + 4
	goto b
e:
	if l0&3 == 0 {
		d = l0
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q == 0 {
		goto n
	}
	if q != l1&255 {
		goto j
	}
	h = l0
	goto c
n:
	h = l0
	goto c
k:
	d = e
	goto b
l:
	d = f
	goto b
m:
	d = g
	goto b
f:
	C = h
	goto g
}
func Fn8197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, b, k, h, i, j, c, l, d, e int32
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l1))))
	b = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if b == 0 {
		d = g
		e = b
		goto a
	}
	if g != b {
		d = g
		e = b
		goto a
	}
	k = 1
	h = l0 + k
	i = l1 + k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(i))))
	c = int32(*(*uint8)(unsafe.Add(f, uint32(h))))
	if c == 0 {
		d = j
		e = c
		goto a
	}
	l = 1
	if j == c {
		h = h + l
		i = i + l
		goto b
	}
	d = j
	e = c
a:
	m.StepsLeft = a
	return e - d
}
func Fn8200(m *base.Module, l0 int32) int32 {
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
	l = Fn8209(m, k)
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
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8205(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	e := m.M
	var w, Q, x, h, y, z, i, R, A, j, B, C, k, S, r, l int32
	var D, E, n, T, F, G, a, b, d, U, o, s, V, H, I, J int32
	var K, t, u, p, f, g, q, L, W, N, O, v, P int32
	w = 0
	if l0&3 == w {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if Q == 0 {
		goto f
	}
	x = 1
	h = l1 - x
	y = 0
	z = base.B2i32(h != y)
	i = l0 + x
	if i&3 == y {
		a = i
		b = h
		d = z
		goto a
	}
	if h == 0 {
		a = i
		b = h
		d = z
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(e, uint32(i))))
	if R == 0 {
		f = i
		g = h
		goto b
	}
	A = 2
	j = l1 - A
	B = 0
	C = base.B2i32(j != B)
	k = l0 + A
	if k&3 == B {
		a = k
		b = j
		d = C
		goto a
	}
	if j == 0 {
		a = k
		b = j
		d = C
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	if S == 0 {
		f = k
		g = j
		goto b
	}
	r = 3
	l = l1 - r
	D = 0
	E = base.B2i32(l != D)
	n = l0 + r
	if n&r == D {
		a = n
		b = l
		d = E
		goto a
	}
	if l == 0 {
		a = n
		b = l
		d = E
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(e, uint32(n))))
	if T == 0 {
		f = n
		g = l
		goto b
	}
	F = 4
	G = l1 - F
	a = l0 + F
	b = G
	d = base.B2i32(G != 0)
a:
	if d == 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	if U == 0 {
		u = a
		p = b
		goto e
	}
	if uint32(b) < 4 {
		u = a
		p = b
		goto e
	}
	o = a
	s = b
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = *(*int32)(unsafe.Add(e, uint32(o)))
	H = V ^ 0
	I = -2139062144
	if (16843008-H|H)&I != I {
		f = o
		g = s
		goto b
	}
	J = 4
	K = o + J
	t = s - J
	if 3 < uint32(t) {
		o = K
		s = t
		goto g
	}
	u = K
	p = t
e:
	if p == 0 {
		goto d
	}
	f = u
	g = p
b:
	q = f
	L = g
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = int32(*(*uint8)(unsafe.Add(e, uint32(q))))
	if 0 == W {
		goto i
	}
	N = 1
	O = L - N
	if O != 0 {
		q = q + N
		L = O
		goto h
	}
d:
	v = 0
j:
	if v != 0 {
		goto k
	}
	P = l1
l:
	m.StepsLeft = c
	return P
c:
	a = l0
	b = l1
	d = base.B2i32(l1 != w)
	goto a
f:
	f = l0
	g = l1
	goto b
i:
	v = q
	goto j
k:
	P = v - l0
	goto l
}
func Fn8206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var A, e, B, f, C, l, g, D, h, c, n, o, p, q, i, r int32
	var s, t, j, u, v, E, d, w, k, x, y, F, z int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A == 0 {
		goto c
	}
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if B == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if C == 0 {
		d = f
		goto b
	}
	l = 3
	g = l0 + l
	if g&l == 0 {
		c = g
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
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
	n = c - 5
	o = c - 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	i = o + p
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = i
		goto d
	}
	t = q
	j = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E != 0 {
		t = v
		j = j + u
		goto e
	}
	d = v
b:
	w = d - l0
f:
	k = w + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto h
	}
	x = k - 1
	y = x + l0
	F = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if F != l1&255 {
		k = x
		goto g
	}
	z = y
i:
	m.StepsLeft = a
	return z
c:
	w = 0
	goto f
h:
	z = 0
	goto i
}
func Fn8208(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c int32
	if l0 == 0 {
		goto b
	}
	a = 16
	b = int32(uint32(l0) >> (uint(a) % 32))
	if l0-b<<(uint(a)%32) != 0 {
		goto a
	}
	if l0 < 0 {
		goto a
	}
	c = base.MemoryGrow(m, b)
	d = m.M
	if c == -1 {
		goto c
	}
	return c << 16
b:
	return base.MemorySize(m) << 16
a:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(d, _consts[62])) = 48
	return -1
}
func Fn8211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var d, e, f, b, c, i int32
	var g int64
	d = 0
	if l0 == d {
		b = d
	} else {
		g = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
		e = base.I32_wrap_i64(g)
		if uint32(l0|l1) < 65536 {
			b = e
		} else {
			if base.I32_wrap_i64(int64(uint64(g)>>32)) != 0 {
				f = -1
			} else {
				f = e
			}
			b = f
		}
	}
	m.StepsLeft = a - 1
	c = Fn8209(m, b)
	h = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		i = int32(*(*uint8)(unsafe.Add(h, uint32(c-4))))
		if i&3 == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), b)
			}
		}
	}
	m.StepsLeft = a
	return c
}
func Fn8214(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, d int32
	if l0 == 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(e, uint32(l0-4)))
	b = a & 3
	if b == 1 {
		goto a
	}
	c = -8
	if b != 0 {
		goto b
	}
	d = c
c:
	return a&c + d
a:
	return 0
b:
	d = -4
	goto c
}
func Fn8217(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var a, b, c, d int64
	var e, f int32
	a = l1 & 9223372036854775807
	b = 9223090561878065152
	if a == b {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(b) < uint64(a))
	}
	c = l3 & 9223372036854775807
	d = 9223090561878065152
	if c == d {
		f = base.B2i32(l2 != 0)
	} else {
		f = base.B2i32(uint64(d) < uint64(c))
	}
	return e | f
}
func Fn8219(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b int32
	var f, g int64
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	m.StepsLeft = a - 1
	Fn8215(m, b, l1, l2, l3, l4^int64(-9223372036854775807-1))
	c = m.M
	a = m.StepsLeft
	f = *(*int64)(unsafe.Add(c, uint32(b)+8))
	g = *(*int64)(unsafe.Add(c, uint32(b)))
	*(*int64)(unsafe.Add(c, uint32(l0))) = g
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f
	m.G0 = b + d
	m.StepsLeft = a
	return
}
func Fn8220(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 != 0 {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3+-64)) % 64)
	} else {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = l2<<(uint(c)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-l3))%64))
		}
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn8221(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 != 0 {
		a = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(l3+-64)) % 64))
		b = 0
	} else {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l2<<(uint(base.I64_extend_i32_u(64-l3))%64) | int64(uint64(l1)>>(uint(c)%64))
			b = int64(uint64(l2) >> (uint(c) % 64))
		}
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn8222(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
func Fn8223(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	m.G1 = 1
	m.G2 = l0
	b = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(c) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
func Fn8224(m *base.Module) {
	a := m.M
	var b, c, d, e int32
	m.G1 = 0
	b = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(c) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
func Fn8225(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	m.G1 = 2
	m.G2 = l0
	b = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(c) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
func Fn8226(m *base.Module) int32 {
	var a int32
	a = m.G1
	return a
}
