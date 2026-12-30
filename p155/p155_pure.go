package p155

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p145"
	"math"
	"unsafe"
)

func Fn45(m *base.Module, l0 int32, l1 int32) int64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var A, B, C, D, E, F, G, H, I, J, K, bg, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var u, ag, v, ah, ai, aj, ak int64
	var bh, b, g, k, c, o, p, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, h, s, aE, i, l, d int32
	var q, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, bi, bj, bk, j, n, e, r, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bl, bm, bn, bo int32
	var bp, t, x, y, w, bq, z, br, bf int32
	A = 0
	bh = m.G0
	b = bh - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + l1
	if l1 <= 0 {
		goto e
	}
g:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	g = b + 8
	k = b + 24
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(o) <= uint32(c) {
		h = 0
		goto c
	}
	p = 1
	al = c + p
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	am = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	B = base.I64_extend_i32_u(am & 127)
	*(*int64)(unsafe.Add(a, uint32(k))) = B
	if 0 <= am {
		h = p
		goto c
	}
	if uint32(o) <= uint32(al) {
		goto h
	}
	an = c + 2
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	C = base.I64_extend_i32_u(ao&127)<<7 | B
	*(*int64)(unsafe.Add(a, uint32(k))) = C
	if 0 <= ao {
		h = p
		goto c
	}
	if uint32(o) <= uint32(an) {
		goto i
	}
	ap = c + 3
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	D = base.I64_extend_i32_u(aq&127)<<14 | C
	*(*int64)(unsafe.Add(a, uint32(k))) = D
	if 0 <= aq {
		h = p
		goto c
	}
	if uint32(o) <= uint32(ap) {
		goto j
	}
	ar = c + 4
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	E = base.I64_extend_i32_u(as&127)<<21 | D
	*(*int64)(unsafe.Add(a, uint32(k))) = E
	if 0 <= as {
		h = p
		goto c
	}
	if uint32(o) <= uint32(ar) {
		goto k
	}
	at = c + 5
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	F = base.I64_extend_i32_u(au&127)<<28 | E
	*(*int64)(unsafe.Add(a, uint32(k))) = F
	if 0 <= au {
		h = p
		goto c
	}
	if uint32(o) <= uint32(at) {
		goto l
	}
	av = c + 6
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	aw = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	G = base.I64_extend_i32_u(aw&127)<<35 | F
	*(*int64)(unsafe.Add(a, uint32(k))) = G
	if 0 <= aw {
		h = p
		goto c
	}
	if uint32(o) <= uint32(av) {
		goto m
	}
	ax = c + 7
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	H = base.I64_extend_i32_u(ay&127)<<42 | G
	*(*int64)(unsafe.Add(a, uint32(k))) = H
	if 0 <= ay {
		h = p
		goto c
	}
	if uint32(o) <= uint32(ax) {
		goto n
	}
	az = c + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	I = base.I64_extend_i32_u(aA&127)<<49 | H
	*(*int64)(unsafe.Add(a, uint32(k))) = I
	if 0 <= aA {
		h = p
		goto c
	}
	if uint32(o) <= uint32(az) {
		goto o
	}
	aB = c + 9
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	J = base.I64_extend_i32_u(aC&127)<<56 | I
	*(*int64)(unsafe.Add(a, uint32(k))) = J
	if 0 <= aC {
		h = p
		goto c
	}
	if uint32(o) <= uint32(aB) {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 10
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aD)<<63 | J
	h = base.B2i32(0 <= aD)
c:
	s = h
d:
	if s == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bg = int64(uint64(K) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(bg)
	aE = base.I32_wrap_i64(K) & 7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	switch aE {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	case 5:
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = bp
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	x = t
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(y) < uint32(x) {
		goto u
	}
	if uint32(x) < uint32(y) {
		goto g
	}
e:
	m.StepsLeft = f - 1
	u = Fn54(m)
	a = m.M
	f = m.StepsLeft
	if u != 0 {
		goto v
	}
	ak = A
w:
	m.G0 = b + 32
	m.StepsLeft = f
	return ak
h:
	s = 0
	goto d
i:
	s = 0
	goto d
j:
	s = 0
	goto d
k:
	s = 0
	goto d
l:
	s = 0
	goto d
m:
	s = 0
	goto d
n:
	s = 0
	goto d
o:
	s = 0
	goto d
s:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = bo + 4
	goto f
r:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	j = b + 8
	n = b + 24
	*(*int64)(unsafe.Add(a, uint32(n))) = W
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(r) <= uint32(e) {
		goto a
	}
	aX = e + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	aY = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	X = base.I64_extend_i32_u(aY & 127)
	*(*int64)(unsafe.Add(a, uint32(n))) = X
	if 0 <= aY {
		goto a
	}
	if uint32(r) <= uint32(aX) {
		goto a
	}
	aZ = e + 2
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	Y = base.I64_extend_i32_u(a0&127)<<7 | X
	*(*int64)(unsafe.Add(a, uint32(n))) = Y
	if 0 <= a0 {
		goto a
	}
	if uint32(r) <= uint32(aZ) {
		goto a
	}
	a1 = e + 3
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	Z = base.I64_extend_i32_u(a2&127)<<14 | Y
	*(*int64)(unsafe.Add(a, uint32(n))) = Z
	if 0 <= a2 {
		goto a
	}
	if uint32(r) <= uint32(a1) {
		goto a
	}
	a3 = e + 4
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	aa = base.I64_extend_i32_u(a4&127)<<21 | Z
	*(*int64)(unsafe.Add(a, uint32(n))) = aa
	if 0 <= a4 {
		goto a
	}
	if uint32(r) <= uint32(a3) {
		goto a
	}
	a5 = e + 5
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	ab = base.I64_extend_i32_u(a6&127)<<28 | aa
	*(*int64)(unsafe.Add(a, uint32(n))) = ab
	if 0 <= a6 {
		goto a
	}
	if uint32(r) <= uint32(a5) {
		goto a
	}
	a7 = e + 6
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	ac = base.I64_extend_i32_u(a8&127)<<35 | ab
	*(*int64)(unsafe.Add(a, uint32(n))) = ac
	if 0 <= a8 {
		goto a
	}
	if uint32(r) <= uint32(a7) {
		goto a
	}
	a9 = e + 7
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	ba = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	ad = base.I64_extend_i32_u(ba&127)<<42 | ac
	*(*int64)(unsafe.Add(a, uint32(n))) = ad
	if 0 <= ba {
		goto a
	}
	if uint32(r) <= uint32(a9) {
		goto a
	}
	bb = e + 8
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	bc = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	ae = base.I64_extend_i32_u(bc&127)<<49 | ad
	*(*int64)(unsafe.Add(a, uint32(n))) = ae
	if 0 <= bc {
		goto a
	}
	if uint32(r) <= uint32(bb) {
		goto a
	}
	bd = e + 9
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	be = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	af = base.I64_extend_i32_u(be&127)<<56 | ae
	*(*int64)(unsafe.Add(a, uint32(n))) = af
	if 0 <= be {
		goto a
	}
	if uint32(r) <= uint32(bd) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = e + 10
	bl = int32(*(*int8)(unsafe.Add(a, uint32(e)+9)))
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(bl)<<63 | af
a:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = bm + bn
	goto f
q:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = bk + 8
	goto f
p:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	i = b + 8
	l = b + 24
	*(*int64)(unsafe.Add(a, uint32(l))) = L
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(q) <= uint32(d) {
		goto b
	}
	aF = d + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	N = base.I64_extend_i32_u(aG & 127)
	*(*int64)(unsafe.Add(a, uint32(l))) = N
	if 0 <= aG {
		goto b
	}
	if uint32(q) <= uint32(aF) {
		goto b
	}
	aH = d + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	O = base.I64_extend_i32_u(aI&127)<<7 | N
	*(*int64)(unsafe.Add(a, uint32(l))) = O
	if 0 <= aI {
		goto b
	}
	if uint32(q) <= uint32(aH) {
		goto b
	}
	aJ = d + 3
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	P = base.I64_extend_i32_u(aK&127)<<14 | O
	*(*int64)(unsafe.Add(a, uint32(l))) = P
	if 0 <= aK {
		goto b
	}
	if uint32(q) <= uint32(aJ) {
		goto b
	}
	aL = d + 4
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	aM = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	Q = base.I64_extend_i32_u(aM&127)<<21 | P
	*(*int64)(unsafe.Add(a, uint32(l))) = Q
	if 0 <= aM {
		goto b
	}
	if uint32(q) <= uint32(aL) {
		goto b
	}
	aN = d + 5
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	R = base.I64_extend_i32_u(aO&127)<<28 | Q
	*(*int64)(unsafe.Add(a, uint32(l))) = R
	if 0 <= aO {
		goto b
	}
	if uint32(q) <= uint32(aN) {
		goto b
	}
	aP = d + 6
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	S = base.I64_extend_i32_u(aQ&127)<<35 | R
	*(*int64)(unsafe.Add(a, uint32(l))) = S
	if 0 <= aQ {
		goto b
	}
	if uint32(q) <= uint32(aP) {
		goto b
	}
	aR = d + 7
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	T = base.I64_extend_i32_u(aS&127)<<42 | S
	*(*int64)(unsafe.Add(a, uint32(l))) = T
	if 0 <= aS {
		goto b
	}
	if uint32(q) <= uint32(aR) {
		goto b
	}
	aT = d + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	aU = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	U = base.I64_extend_i32_u(aU&127)<<49 | T
	*(*int64)(unsafe.Add(a, uint32(l))) = U
	if 0 <= aU {
		goto b
	}
	if uint32(q) <= uint32(aT) {
		goto b
	}
	aV = d + 9
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	V = base.I64_extend_i32_u(aW&127)<<56 | U
	*(*int64)(unsafe.Add(a, uint32(l))) = V
	if 0 <= aW {
		goto b
	}
	if uint32(q) <= uint32(aV) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d + 10
	bi = int32(*(*int8)(unsafe.Add(a, uint32(d)+9)))
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bi)<<63 | V
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = bj
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	goto e
v:
	m.StepsLeft = f - 1
	w = Fn12702(m, 128)
	a = m.M
	f = m.StepsLeft
	bq = 8
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bq)
	if 128 <= uint64(u) {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(u)
	aj = 2
y:
	ak = aj | base.I64_extend_i32_u(w)<<32
	goto w
x:
	z = w + 1
	ag = 2
	v = u
z:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	br = base.I32_wrap_i64(v) | 128
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(br)
	bf = z + 1
	ah = ag + 1
	ai = int64(uint64(v) >> 7)
	if 16383 < uint64(v) {
		z = bf
		ag = ah
		v = ai
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(ai)
	aj = ah
	goto y
}
func Fn103(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, l, H, I, J, c, e, q, K, L, N int32
	var O, P, Q, R, n, S, d, T, U, r, s, t, g, h, V, o int32
	var u, W, v, X, Y, Z, w, aa, i, ab, ac, ad, ae, x, j, k int32
	var af, y, ag, ah, z, A, B, ai, aj, ak, al, am, an, p, ao, ap int32
	var aq int32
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
	n = f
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
	if base.B2i32(W == v)|base.B2i32(n == v) != 0 {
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
	j = g
	k = h
a:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = H
	e = J
	q = I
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
	p = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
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
	n = R
	goto f
g:
	d = q
	goto h
i:
	if d != 0 {
		j = e
		k = d
		goto a
	}
	if c&3 != 0 {
		j = e
		k = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		j = e
		k = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = r & -2
	t = s
	g = r
	h = s
	goto j
k:
	o = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 25588880 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if u != 0 {
		o = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5088(m, h, 25588880)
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
	if g&1 == 0 {
		goto v
	}
	i = w
w:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+336))
	if ab != 0 {
		goto x
	}
y:
	x = 0
z:
	m.StepsLeft = b
	return x
v:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	i = aa
	goto w
x:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+356))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+352))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<4-12)))
	if ae != 0 {
		x = 6
		goto z
	}
	goto y
r:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25217200)
	a = m.M
	b = m.StepsLeft
	y = 1
	ag = m.G1
	if ag == y {
		z = j
		A = k
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn135(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, O, P, Q, R, S, d, T, U, V, W, X, Y, c, k, l int32
	var v, w, x, Z, aa, ab, ac, ad, ae, af, y, ag, n, z, o, ah int32
	var h, A, ai, aj, i, p, f, ak, B, al, am, an, ao, ap, q, aq int32
	var ar, as, j, r, s, at, au, av, aw, ax, ay, az, aA, C, D, aB int32
	var aC, E, aD, aE, aF, aG, aH, aI, aJ, t, aK, aL, aM, F, aN, G int32
	var aO, H, I, J, K, u, aP, L, N, aQ, aR, aS, aT, aU, aV, e int32
	var aW, aX, aY int32
	g = 0
	O = m.G1
	if O == 2 {
		goto b
	}
	c = l0
	k = l1
	l = l2
	v = g
	w = g
	x = g
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	y = g
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	i = v
	p = w
	f = x
g:
	ak = m.G1
	B = 0
	if base.B2i32(ak == B)|base.B2i32(y == B) != 0 {
		goto h
	}
	G = i
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
b:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = T
	k = U
	l = V
	v = Y
	w = W
	x = X
	goto c
l:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	m.StepsLeft = b
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	y = af
	goto e
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(n) < uint32(z) {
		goto m
	}
	o = z
n:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = o
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ah) < uint32(h) {
		goto p
	}
q:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	i = o
	p = aj
	f = h
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	o = n
	goto n
p:
	A = h - 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ai != 10 {
		h = A
		goto o
	}
	goto q
h:
	al = m.G1
	if al == 2 {
		goto r
	}
	j = f
	r = i
	s = p
s:
	at = m.G1
	au = m.G1
	if au == 2 {
		goto t
	}
	C = 0
u:
	if base.B2i32(at == 0)|base.B2i32(C == 0) != 0 {
		goto v
	}
	E = j
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aN = m.G1
	if aN == 1 {
		goto l
	}
	G = F
	goto i
r:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	j = aq
	r = ar
	s = as
	goto s
y:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = D
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	F = 0
	goto a
t:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	C = aA
	goto u
v:
	D = 0
	m.StepsLeft = b - 1
	aB = Fn9573(m, j, r, s, D)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto y
	}
	E = aB
	goto w
x:
	F = E
	goto a
j:
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(I) < uint32(f) {
		goto z
	}
	N = H
A:
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	goto k
z:
	J = H
	K = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = K - 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	L = J + base.B2i32(aP == 10)
	if uint32(I) < uint32(u) {
		J = L
		K = u
		goto B
	}
	N = L
	goto A
}
func Fn517(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, z, A, B, C, D, h, E, F, G, b, k, l, H, I, J int32
	var K, L, N, O, n, P, Q, o, i, d, R, S, p, q, r, s int32
	var t, u, v, T, f, U, w, x, V, W, y, e, X, Y, Z, aa int32
	var ab, ac, ad, j, ae, af, ag int32
	g = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	b = l0
	k = g
	l = g
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	n = g
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	i = k
	d = l
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	f = i
j:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(n == w) != 0 {
		goto k
	}
	y = f
l:
	e = y
a:
	X = m.G1
	if X == 0 {
		goto m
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
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = E
	k = G
	l = F
	goto d
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 12
	m.StepsLeft = c
	return 0
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	n = O
	goto f
g:
	Q = m.G0
	o = Q - 16
	m.G0 = o
	i = base.B2i32(b == 0)
	d = o
	goto h
i:
	if i != 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	r = S & 31
o:
	s = 0
	switch r - 10 {
	case 0:
		e = s
		goto a
	default:
	case 5:
		goto p
	case 11:
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	f = T
	goto j
b:
	p = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(p)%32)&43 != 0 {
		goto s
	}
	q = 0
t:
	if q != 0 {
		goto r
	}
	r = b&1 | 20
	goto o
s:
	q = base.B2i32(uint32(p) <= 5)
	goto t
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if u&1 == 0 {
		e = s
		goto a
	}
	if uint32(u) < 2 {
		goto u
	}
	v = 0
v:
	e = v
	goto a
q:
	if uint32(b) < 2 {
		goto w
	}
	t = 0
x:
	e = t
	goto a
w:
	t = 6
	goto x
u:
	v = 6
	goto v
k:
	x = 1
	m.StepsLeft = c - 1
	V = Fn10846(m, b, f, x, d)
	a = m.M
	c = m.StepsLeft
	W = m.G1
	if W == x {
		goto n
	}
	y = V
	goto l
m:
	m.G0 = d + 16
	m.StepsLeft = c
	return e
}
func Fn536(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, f, ac, ad, ae, af, e, B, p, q, ag int32
	var ah, ai, aj, ak, al, am, k, an, ao, C, d, ap, D, aq, ar, g int32
	var as, at, au, E, F, av, G, aw, ax, ay, az, aA, H, aB, c, r int32
	var l, aC, aD, n, aE, aF, s, I, J, K, L, N, t, aG, aH, O int32
	var u, P, Q, R, v, S, T, U, V, aI, w, x, aJ, aK, aL, aM int32
	var aN, aO, h, aP, aQ, aR int32
	var aS, i, aT, y, z, aU, W, o, A float64
	j = 0
	X = m.G1
	if X == 2 {
		goto b
	}
	e = l0
	B = j
	i = float64(0)
	p = j
	q = j
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	k = j
e:
	an = m.G1
	if an == 0 {
		goto f
	}
	d = B
g:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(k == D) != 0 {
		goto h
	}
	g = p
i:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	E = au & 128
k:
	if E != 0 {
		goto l
	}
	F = 1
m:
	if F != 0 {
		goto n
	}
	z = i
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
	W = z
q:
	o = W
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aS = *(*float64)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = ac
	B = af
	i = aS
	p = ad
	q = ae
	goto c
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = x
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	m.StepsLeft = b
	return 0
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	k = am
	goto e
f:
	ao = m.G0
	C = ao - 16
	m.G0 = C
	d = C
	goto g
h:
	m.StepsLeft = b - 1
	aq = Fn486(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		A = i
		w = p
		x = 0
		goto a
	}
	g = aq
	goto i
j:
	E = q
	goto k
l:
	F = as
	goto m
n:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	y = i
u:
	ax = m.G1
	if ax == 0 {
		o = y
		goto r
	}
	z = y
	goto o
t:
	m.StepsLeft = b - 1
	aT = Fn490(m, e)
	a = m.M
	b = m.StepsLeft
	G = 1
	aw = m.G1
	if aw == G {
		A = i
		w = g
		x = G
		goto a
	}
	y = aT
	goto u
p:
	m.StepsLeft = b - 1
	aU = Fn493(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		A = z
		w = g
		x = 2
		goto a
	}
	W = aU
	goto q
s:
	H = d + 12
	aB = m.G0
	c = aB - 32
	m.G0 = c
	m.StepsLeft = b - 1
	Fn491(m, g, o, H, c+20, c+16)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.F64_ne(o, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto v
	}
	n = r - 1
	if n < 0 {
		goto w
	}
	aF = base.I32_div_u_s(n, int32(100))
	s = aF
x:
	I = n * 1461
	J = 2
	if n < 0 {
		goto y
	}
	K = int32(uint32(I) >> (uint(J) % 32))
z:
	L = K - s + s>>2 + 1721426
A:
	N = L + 6
	t = N - 0
	if t <= -2 {
		goto B
	}
	aH = base.I32_rem_u_s(t+1, int32(7))
	O = aH
C:
	u = O - N + g
	if u <= -8 {
		goto D
	}
	v = 7
	S = u + v
	T = base.I32_div_u_s(S, v)
	U = S - T*v
	V = T
E:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = V
	*(*int32)(unsafe.Add(a, uint32(d+4))) = U
	m.G0 = c + 32
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return aI
v:
	l = 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aC = Fn515(m, r, 1, l, o, c+28, c+24, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto G
	}
H:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = aD
	goto A
G:
	if l != 30 {
		l = l + 1
		goto F
	}
	goto H
w:
	aE = base.I32_div_u_s(0-r, int32(100))
	s = aE ^ -1
	goto x
y:
	K = I >> (uint(J) % 32)
	goto z
B:
	aG = base.I32_rem_u_s(-2-t, int32(7))
	O = 6 - aG
	goto C
D:
	P = -8 - u
	Q = 7
	R = base.I32_div_u_s(P, Q)
	U = R*Q - P + 6
	V = R ^ -1
	goto E
}
func Fn537(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, f, ac, ad, ae, af, e, B, p, q, ag int32
	var ah, ai, aj, ak, al, am, k, an, ao, C, d, ap, D, aq, ar, g int32
	var as, at, au, E, F, av, G, aw, ax, ay, az, aA, H, aB, c, r int32
	var l, aC, aD, n, aE, aF, s, I, J, K, L, N, t, aG, aH, O int32
	var u, P, Q, R, v, S, T, U, V, aI, w, x, aJ, aK, aL, aM int32
	var aN, aO, h, aP, aQ, aR int32
	var aS, i, aT, y, z, aU, W, o, A float64
	j = 0
	X = m.G1
	if X == 2 {
		goto b
	}
	e = l0
	B = j
	i = float64(0)
	p = j
	q = j
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	k = j
e:
	an = m.G1
	if an == 0 {
		goto f
	}
	d = B
g:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(k == D) != 0 {
		goto h
	}
	g = p
i:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	E = au & 128
k:
	if E != 0 {
		goto l
	}
	F = 1
m:
	if F != 0 {
		goto n
	}
	z = i
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
	W = z
q:
	o = W
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aS = *(*float64)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = ac
	B = af
	i = aS
	p = ad
	q = ae
	goto c
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = x
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	m.StepsLeft = b
	return 0
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	k = am
	goto e
f:
	ao = m.G0
	C = ao - 16
	m.G0 = C
	d = C
	goto g
h:
	m.StepsLeft = b - 1
	aq = Fn486(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		A = i
		w = p
		x = 0
		goto a
	}
	g = aq
	goto i
j:
	E = q
	goto k
l:
	F = as
	goto m
n:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	y = i
u:
	ax = m.G1
	if ax == 0 {
		o = y
		goto r
	}
	z = y
	goto o
t:
	m.StepsLeft = b - 1
	aT = Fn490(m, e)
	a = m.M
	b = m.StepsLeft
	G = 1
	aw = m.G1
	if aw == G {
		A = i
		w = g
		x = G
		goto a
	}
	y = aT
	goto u
p:
	m.StepsLeft = b - 1
	aU = Fn493(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		A = z
		w = g
		x = 2
		goto a
	}
	W = aU
	goto q
s:
	H = d + 12
	aB = m.G0
	c = aB - 32
	m.G0 = c
	m.StepsLeft = b - 1
	Fn491(m, g, o, H, c+20, c+16)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.F64_ne(o, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto v
	}
	n = r - 1
	if n < 0 {
		goto w
	}
	aF = base.I32_div_u_s(n, int32(100))
	s = aF
x:
	I = n * 1461
	J = 2
	if n < 0 {
		goto y
	}
	K = int32(uint32(I) >> (uint(J) % 32))
z:
	L = K - s + s>>2 + 1721426
A:
	N = L + 6
	t = N - 1
	if t <= -2 {
		goto B
	}
	aH = base.I32_rem_u_s(t+1, int32(7))
	O = aH
C:
	u = O - N + g
	if u <= -8 {
		goto D
	}
	v = 7
	S = u + v
	T = base.I32_div_u_s(S, v)
	U = S - T*v
	V = T
E:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = V
	*(*int32)(unsafe.Add(a, uint32(d+4))) = U
	m.G0 = c + 32
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return aI
v:
	l = 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aC = Fn515(m, r, 1, l, o, c+28, c+24, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto G
	}
H:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = aD
	goto A
G:
	if l != 30 {
		l = l + 1
		goto F
	}
	goto H
w:
	aE = base.I32_div_u_s(0-r, int32(100))
	s = aE ^ -1
	goto x
y:
	K = I >> (uint(J) % 32)
	goto z
B:
	aG = base.I32_rem_u_s(-2-t, int32(7))
	O = 6 - aG
	goto C
D:
	P = -8 - u
	Q = 7
	R = base.I32_div_u_s(P, Q)
	U = R*Q - P + 6
	V = R ^ -1
	goto E
}
func Fn720(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, w, x, y, z, A, h, B, C, D, b, k, l, E, F, G int32
	var H, I, J, K, n, L, N, o, i, d, O, P, p, q, r, Q int32
	var R, e, S, s, t, T, U, u, V, v, f, W, X, Y, Z, aa int32
	var ab, ac, j, ad, ae, af int32
	g = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	b = l0
	k = g
	l = g
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	n = g
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	i = k
	d = l
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	e = i
j:
	S = m.G1
	s = 0
	if base.B2i32(S == s)|base.B2i32(n == s) != 0 {
		goto k
	}
	u = b
l:
	V = m.G1
	if V != 0 {
		goto m
	}
	v = base.B2i32(u&-3 != 0)
n:
	f = v
a:
	W = m.G1
	if W == 0 {
		goto o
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
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = B
	k = D
	l = C
	goto d
p:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 12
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
	n = K
	goto f
g:
	N = m.G0
	o = N - 16
	m.G0 = o
	i = base.B2i32(b == 0)
	d = o
	goto h
i:
	if i != 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	r = P & 31
q:
	switch r - 10 {
	case 0:
		f = 0
		goto a
	default:
	case 5:
		goto r
	case 11:
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	e = R
	goto j
b:
	p = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(p)%32)&43 != 0 {
		goto u
	}
	q = 0
v:
	if q != 0 {
		goto t
	}
	r = b&1 | 20
	goto q
u:
	q = base.B2i32(uint32(p) <= 5)
	goto v
r:
	Q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = base.B2i32(Q == 1)
	goto a
s:
	f = base.B2i32(uint32(b) < 2)
	goto a
k:
	t = 1
	m.StepsLeft = c - 1
	T = Fn10846(m, b, e, t, d)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == t {
		goto p
	}
	u = T
	goto l
m:
	v = e
	goto n
o:
	m.G0 = d + 16
	m.StepsLeft = c
	return f
}
func Fn755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, ar, as, bG, at, au, k, R, av, aw, i, ax, ay, az, aA, aB int32
	var aC, aD, B, aE, aF, bH, bI, S, l, bJ, aG, aH, C, D, n, aI int32
	var aJ, aK, j, bK, q, aL, T, U, aM, aN, aO, aP, V, W, r, E int32
	var s, X, t, aQ, Y, aR, Z, d, c, u, bL, bM, F, bN, v, aa int32
	var bO, w, bP, ab, ac, aS, o, bQ, ad, e, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, ae, G, af, a2, H, a3, ag, a4, a5, ah, I, bR, a6 int32
	var ai, x, g, y, a7, a8, bS, bT, bU, bV, z, bW, J, p, bX, aj int32
	var f, a9, ba, bb, bc, bd, be, K, bf, L, ak, bg, N, bh, al, bi int32
	var bj, am, O, bY, bk, an, h, P, bl, bm, bn int32
	var A, bo, bp, bZ, bq, b0, Q, br, b1, bs, b2, bt, ao, bu, bv, b3 int64
	var bw, bx, ap, by, bz, b4, b5, bA, bB, bC, bD, b6, b7, bE, bF int64
	_, _ = bK, bO
	aq = 0
	ar = l1 & 3
	if ar != 0 {
		goto p
	}
	n = l0
q:
	aI = int32(uint32(l1) >> 2)
	if aI == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if aJ != 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	if aK != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	j = Fn12702(m, 28)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto u
	}
	if n != 0 {
		bm = n
		goto f
	}
a:
	bn = 0
v:
	m.StepsLeft = b
	return bn
p:
	as = 0
	bG = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[4])))
	at = l0 + 20
	au = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k <= au {
		goto w
	}
	R = k
x:
	av = R & 3
	A = base.I64_extend_i32_s(bG)
	bo = base.I64_extend_i32_s(as)
	if 4 <= k {
		goto y
	}
	aD = at
	bu = bo
z:
	B = aD
	bv = bu
	aE = av
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bw = b3*A + bv
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(bw)
	bx = int64(uint64(bw) >> 32)
	aF = aE - 1
	if aF != 0 {
		B = B + 4
		bv = bx
		aE = aF
		goto A
	}
	ap = bx
B:
	if ap == 0 {
		goto C
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < bH {
		goto D
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = bI + 1
	m.StepsLeft = b - 1
	l = Fn12701(m, int32(int64(int32(4)<<(uint(S)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = S
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = int32(1) << (uint(S) % 32)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = bJ<<2 + 8
	if aG != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn12704(m, l0)
	a = m.M
	b = m.StepsLeft
	C = l
H:
	*(*uint32)(unsafe.Add(a, uint32(C+k<<2+20))) = uint32(ap)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k + 1
	D = C
g:
	if D == 0 {
		bn = as
		goto v
	}
	n = D
	goto q
w:
	R = au
	goto x
y:
	aw = R & 2147483644
	i = at
	bp = bo
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	bq = bZ*A + bp
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(bq)
	ax = 4
	ay = i + ax
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	Q = 32
	br = b0*A + int64(uint64(bq)>>(uint(Q)%64))
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(br)
	az = i + 8
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(az))))
	bs = b1*A + int64(uint64(br)>>(uint(Q)%64))
	*(*uint32)(unsafe.Add(a, uint32(az))) = uint32(bs)
	aA = i + 12
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(aA))))
	bt = b2*A + int64(uint64(bs)>>(uint(Q)%64))
	*(*uint32)(unsafe.Add(a, uint32(aA))) = uint32(bt)
	ao = int64(uint64(bt) >> (uint(Q) % 64))
	aB = i + 16
	aC = aw - ax
	if aC != 0 {
		aw = aC
		i = aB
		bp = ao
		goto I
	}
	if av == 0 {
		ap = ao
		goto B
	}
	aD = aB
	bu = ao
	goto z
C:
	D = l0
	goto g
D:
	C = l0
	goto H
E:
	m.StepsLeft = b - 1
	Fn12704(m, l0)
	a = m.M
	b = m.StepsLeft
	D = 0
	goto g
F:
	aH = 12
	base.MemoryCopy(m, l+aH, l0+aH, aG)
	goto G
r:
	m.StepsLeft = b
	return n
f:
	m.StepsLeft = b - 1
	Fn12705(m, bm)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	V = n
	r = n
	s = aM
	t = aO
	Y = aN
	Z = aI
	aP = V
	W = r
	E = s
	X = t
	aQ = Y
	aR = Z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto J
	}
	d = W
	c = E
	u = aR
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u&1 == 0 {
		goto K
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bL == 0 {
		goto L
	}
M:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bN != 0 {
		goto j
	}
	if 1 < F {
		goto j
	}
N:
	m.StepsLeft = b - 1
	v = Fn12701(m, 24)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 0
	by = 4294967296
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = by
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = by
	x = v
c:
	if d != 0 {
		goto P
	}
Q:
	if x == 0 {
		goto a
	}
	g = x
R:
	y = int32(uint32(u) >> 1)
	if y == 0 {
		goto S
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7 != 0 {
		d = g
		c = a7
		u = y
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8 != 0 {
		d = g
		c = a8
		u = y
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bS == 0 {
		goto T
	}
U:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bV != 0 {
		goto k
	}
	if 1 < bU {
		goto k
	}
V:
	m.StepsLeft = b - 1
	z = Fn12701(m, 24)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 0
	bC = 4294967296
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = bC
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = bC
	h = z
d:
	if h != 0 {
		goto X
	}
	if g == 0 {
		goto a
	}
	bm = g
	goto f
e:
	aM = T
	aN = U
	aO = 1
	goto h
s:
	T = aJ
	U = aq
	goto e
t:
	T = aK
	U = aq
	goto e
u:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 2684354560001
	bK = 28478912
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q != 0 {
		goto Y
	}
	aL = j
Z:
	*(*int32)(unsafe.Add(a, _consts[3])) = aL
	if q == 0 {
		T = j
		U = q
		goto e
	}
	aM = j
	aN = q
	aO = 0
	goto h
Y:
	aL = q
	goto Z
J:
	m.StepsLeft = b - 1
	Fn12705(m, E)
	a = m.M
	b = m.StepsLeft
	r = aP
	s = aQ
	t = 1
	W = r
	E = s
	X = t
	goto i
aa:
	V = g
	r = g
	s = h
	t = 0
	Y = P
	Z = y
	aP = V
	W = r
	E = s
	X = t
	aQ = Y
	aR = Z
	goto i
K:
	g = d
	goto R
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bO = base.B2i32(aa < F)
	if aa < F {
		goto ab
	}
	w = d
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aa < F {
		goto ad
	}
	ab = c
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	o = ac + aS
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ad = bP + base.B2i32(bQ < o)
	m.StepsLeft = b - 1
	e = Fn12701(m, int32(int64(int32(4)<<(uint(ad)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(1) << (uint(ad) % 32)
	aT = o << 2
	aU = e + 20
	if o <= 0 {
		goto l
	}
	aV = e + aT + 20
	aW = e + 24
	if uint32(aW) < uint32(aV) {
		goto ag
	}
	aX = aW
ah:
	aY = (aX-e-21)&-4 + 4
	if aY == 0 {
		goto l
	}
	base.MemoryFill(m, aU, int32(0), aY)
l:
	if 0 < ac {
		goto ai
	}
aj:
	if o <= 0 {
		ai = o
		goto m
	}
	ah = e + aT + 16
	I = o
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bR != 0 {
		ai = I
		goto m
	}
	a6 = 1
	if a6 < I {
		ah = ah - 4
		I = I - a6
		goto ak
	}
	ai = 0
m:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	x = e
	goto c
L:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bM < 2 {
		goto N
	}
	goto M
O:
	x = 0
	goto c
ab:
	w = c
	goto ac
ad:
	ab = d
	goto ae
af:
	x = 0
	goto c
ag:
	aX = aV
	goto ah
ai:
	aZ = 20
	a0 = ab + aZ
	a1 = 2
	ae = w + aZ
	G = aU
	af = a0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a2 != 0 {
		goto am
	}
an:
	a4 = 4
	a5 = af + a4
	if uint32(a5) < uint32(a0+ac<<(uint(a1)%32)) {
		G = G + a4
		af = a5
		goto al
	}
	goto aj
am:
	H = 0
	bz = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = H + G
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(a3))))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(H+ae))))
	bA = bz + b4 + b5*base.I64_extend_i32_u(a2)
	*(*uint32)(unsafe.Add(a, uint32(a3))) = uint32(bA)
	bB = int64(uint64(bA) >> 32)
	ag = H + 4
	if uint32(ae+ag) < uint32(ae+aS<<(uint(a1)%32)) {
		H = ag
		bz = bB
		goto ao
	}
	*(*uint32)(unsafe.Add(a, uint32(ag+G))) = uint32(bB)
	goto an
P:
	m.StepsLeft = b - 1
	Fn12705(m, d)
	a = m.M
	b = m.StepsLeft
	goto Q
S:
	m.StepsLeft = b
	return g
k:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = J + J
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = bW + base.B2i32(bX < p)
	m.StepsLeft = b - 1
	f = Fn12701(m, int32(int64(int32(4)<<(uint(aj)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(1) << (uint(aj) % 32)
	a9 = p << 2
	ba = f + 20
	if p <= 0 {
		goto n
	}
	bb = f + a9 + 20
	bc = f + 24
	if uint32(bc) < uint32(bb) {
		goto aq
	}
	bd = bc
ar:
	be = (bd-f-21)&-4 + 4
	if be == 0 {
		goto n
	}
	base.MemoryFill(m, ba, int32(0), be)
n:
	if 0 < J {
		goto as
	}
at:
	if p <= 0 {
		an = p
		goto o
	}
	am = f + a9 + 16
	O = p
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(am)))
	if bY != 0 {
		an = O
		goto o
	}
	bk = 1
	if bk < O {
		am = am - 4
		O = O - bk
		goto au
	}
	an = 0
o:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = an
	h = f
	goto d
T:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bT < 2 {
		goto V
	}
	goto U
W:
	h = 0
	goto d
ap:
	h = 0
	goto d
aq:
	bd = bb
	goto ar
as:
	K = c + 20
	bf = K + J<<2
	L = ba
	ak = K
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bg != 0 {
		goto aw
	}
ax:
	bi = 4
	bj = ak + bi
	if uint32(bj) < uint32(bf) {
		L = L + bi
		ak = bj
		goto av
	}
	goto at
aw:
	N = 0
	bD = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = N + L
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(bh))))
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(N+K))))
	bE = bD + b6 + b7*base.I64_extend_i32_u(bg)
	*(*uint32)(unsafe.Add(a, uint32(bh))) = uint32(bE)
	bF = int64(uint64(bE) >> 32)
	al = N + 4
	if uint32(K+al) < uint32(bf) {
		N = al
		bD = bF
		goto ay
	}
	*(*uint32)(unsafe.Add(a, uint32(al+L))) = uint32(bF)
	goto ax
X:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		goto az
	}
	bl = h
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if P != 0 {
		goto aa
	}
	d = g
	c = h
	u = y
	goto b
az:
	bl = P
	goto aA
}
func Fn959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.StepsLeft
	e := m.M
	var l, p, n, c, o, a, q, r, s, u, f, d, b, h, i, t int32
	var j, k int32
	l = *(*int32)(unsafe.Add(e, uint32(l0)))
	p = *(*int32)(unsafe.Add(e, uint32(l1)))
	if uint32(l2) <= uint32(p) {
		goto d
	}
	if uint32(l4) <= uint32(l3) {
		goto e
	}
	n = p
	c = l
	o = l3
f:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	*(*int32)(unsafe.Add(e, uint32(l1))) = n + 1
	a = int32(*(*uint8)(unsafe.Add(e, uint32(n))))
	if a == 242 {
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(e, uint32(a<<1)+uint32(_consts[5]))))
	if s&1024 == 0 {
		goto c
	}
	if c&540672 == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(e, uint32(a)+uint32(_consts[6]))))
	d = u
	b = c | 262144
a:
	*(*uint8)(unsafe.Add(e, uint32(o))) = uint8(d)
	if b&32768 != 0 {
		goto h
	}
	h = b
i:
	i = o + 1
	t = *(*int32)(unsafe.Add(e, uint32(l1)))
	if uint32(l2) <= uint32(t) {
		j = h
		k = i
		goto b
	}
	if uint32(i) < uint32(l4) {
		n = t
		c = h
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
	if c&8192 != 0 {
		goto j
	}
	q = c & 524288
	if q != 0 {
		goto k
	}
	r = -14
l:
	d = r
	b = int32(uint32(q)>>1) | c
	goto a
j:
	d = 211
	b = c | 262144
	goto a
k:
	r = -13
	goto l
c:
	if a&223 == 192 {
		d = a
		b = c
		goto a
	}
	if s&64 == 0 {
		d = a
		b = c
		goto a
	}
	if c&8192 == 0 {
		d = a
		b = c
		goto a
	}
	f = c | 262144
	if a == 220 {
		goto m
	}
	if uint32((a+35)&255) <= 2 {
		goto n
	}
	if a == 252 {
		goto o
	}
	if uint32((a+3)&255) <= 1 {
		goto p
	}
	d = a - 32
	b = f
	goto a
m:
	d = 182
	b = f
	goto a
n:
	d = a - 37
	b = f
	goto a
o:
	d = 188
	b = f
	goto a
p:
	d = a - 63
	b = f
	goto a
h:
	h = b ^ 57344
	goto i
}
func Fn997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, C, k, D, E int32
	var F, ak, al, am, an, ao, ap, aq, p, ar, as, G, H, d, q, f int32
	var r, at, au, s, t, av, I, aw, ax, u, ay, v, w, J, l, K int32
	var az, x, aA, aB, aC, aD, aE, y, aF, aG, aH, g, L, N, aI, aJ int32
	var aK, aL, aM, aN, aO, O, aP, P, aQ, n, o, aR, Q, z, aS, aT int32
	var c, aU, A, R, aV, S, T, aW, aX, aY, aZ, a0, a1, B, a2, a3 int32
	var a4, U, V, a5, W, h, a6, X, Y, Z, a7, a8, a9, ba, bb, bc int32
	var i, bd, be, bf int32
	j = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	C = l0
	k = l1
	D = j
	E = j
	F = j
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	p = j
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	d = C
	q = D
	f = E
	r = F
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	s = q
	t = r
k:
	av = m.G1
	I = 0
	if base.B2i32(av == I)|base.B2i32(p == I) != 0 {
		goto l
	}
	u = k
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	l = d
	K = u
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	W = l
q:
	h = W
a:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = af
	k = aj
	D = ag
	E = ah
	F = ai
	goto e
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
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
	p = aq
	goto g
h:
	as = m.G0
	G = as - 16
	m.G0 = G
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	d = 2
	q = H
	f = G
	r = base.B2i32(H == 0)
	goto i
j:
	if r != 0 {
		h = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = au
	t = f + 12
	goto k
l:
	m.StepsLeft = b - 1
	aw = Fn9395(m, s, k, t)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		X = d
		Y = k
		Z = 0
		goto b
	}
	u = aw
	goto m
n:
	if u == 0 {
		h = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(0 <= w+1073741824) {
		l = w
		K = v
		goto o
	}
	J = 1
	h = w<<(uint(J)%32) | J
	goto a
p:
	x = 0
	aA = m.G1
	if aA == 2 {
		goto s
	}
	g = l
	L = x
	N = x
t:
	aI = m.G1
	if aI == 2 {
		goto u
	}
	O = x
v:
	aP = m.G1
	if aP == 0 {
		goto w
	}
	n = L
	o = N
x:
	aR = m.G1
	Q = 0
	if base.B2i32(aR == Q)|base.B2i32(O == Q) != 0 {
		goto y
	}
	c = n
z:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a5 = m.G1
	if a5 == V {
		X = l
		Y = K
		Z = V
		goto b
	}
	W = U
	goto q
s:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	g = aF
	L = aG
	N = aH
	goto t
B:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	U = 0
	goto c
u:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = aO
	goto v
w:
	P = g >> 31
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	n = aQ
	o = P ^ g - P
	goto x
y:
	z = 1
	m.StepsLeft = b - 1
	aS = Fn4186(m, n, z, z)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == z {
		goto B
	}
	c = aS
	goto z
A:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&16384 != 0 {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = o
	S = A
	T = 1
D:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = T
	if g < 0 {
		goto E
	}
F:
	U = c
	goto c
C:
	R = A&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = R
	T = o
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = S & -8193
	goto F
r:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
}
func Fn1230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, v, w, d, x, y, z, A, B, C, f, k, g int32
	var h, i, n, D, E, F, G, H, I, J, o, K, L, j, N, p int32
	var O, P, b, Q, q, R, S, T, U, V, W, X, Y, e, Z, aa int32
	var ab int32
	var r, ac, ad, ae, af, ag, ah int64
	l = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	k = l1
	g = l2
	h = l3
	i = l4
	n = l
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	o = l
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	j = n
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = j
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
	k = y
	g = z
	h = A
	i = B
	n = C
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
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
	j = L
	goto f
g:
	m.StepsLeft = c - 1
	O = Fn7378(m, j, 5, 64, 4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 1280
	ac = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = q + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	m.StepsLeft = c
	return b
}
func Fn1266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, v, w, x, y, z, c, A, B, C, D, E, F, G, f, j int32
	var k, h, l, g, o, H, I, J, K, L, N, O, p, P, Q, i int32
	var R, q, S, T, b, U, r, s, t, V, W, X, Y, Z, aa, ab int32
	var ac, d, ad, ae, af int32
	var u, ag, ah int64
	n = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	f = l0
	j = l1
	k = l2
	h = l3
	l = l4
	g = l5
	o = n
b:
	H = m.G1
	if H == 2 {
		goto c
	}
	p = n
d:
	P = m.G1
	if P == 0 {
		goto e
	}
	i = o
f:
	R = m.G1
	q = 0
	if base.B2i32(R == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = i
h:
	U = m.G1
	if U == 0 {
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
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = A
	j = B
	k = C
	h = D
	l = E
	g = F
	o = G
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 28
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
	p = O
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+204))
	i = Q
	goto f
g:
	m.StepsLeft = e - 1
	S = Fn7378(m, i, 105, 40, 4)
	a = m.M
	e = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto j
	}
	b = S
	goto h
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = u
	*(*int64)(unsafe.Add(a, uint32(b+12))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26880
	ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if h != 0 {
		goto k
	}
	r = -1
l:
	if k != 0 {
		goto m
	}
	s = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = t + 1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V&32767 | W<<15
	m.StepsLeft = e
	return b
k:
	r = h
	goto l
m:
	s = r
	goto n
}
func Fn1269(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ce, a8, ab, r, ac, B, cf, ad, t, cg, ae, a9, ch, ci, af int32
	var ba, cj, ck, ag, bb, cl, cm, bc, C, cn, ah, D, bd, co, s, ai int32
	var E, cp, aj, u, cq, ak, be, cr, cs, al, bf, ct, cu, am, bg, cv int32
	var cw, bh, F, cx, an, G, bi, cy, bj, cz, ao, cA, ap, bk, k, cB int32
	var bl, aq, H, ar, as, bm, cC, I, at, au, bn, cD, bo, cE, av, cF int32
	var aw, cG, cH, bp, bq, cI, cJ, cK, cL, br, cM, cN, cO, cP, cQ, cR int32
	var c, J, bs, v, bt, ax, bu, l, cS, bv, ay, K, az, aA, bw, cT int32
	var L, aB, aC, bx, cU, by, cV, aD, cW, aE, cX, cY, bz, bA, cZ, c0 int32
	var c1, c2, bB, c3, c4, c5, c6, c7, c8, d, N, bC, w, bD, n, c9 int32
	var bE, aF, O, aG, aH, bF, da, P, aI, aJ, bG, db, bH, dc, aK, dd int32
	var aL, de, df, bI, bJ, dg, dh, di, dj, bK, dk, dl, dm, dn, do, dp int32
	var e, Q, bL, x, aM, bM, o, dq, bN, aN, R, aO, aP, bO, dr, S int32
	var aQ, aR, bP, ds, bQ, dt, aS, du, aT, dv, dw, bR, bS, dx, dy, dz int32
	var dA, bT, dB, dC, dD, dE, dF, dG, f, T, bU, y, bV, p, dH, bW int32
	var aU, U, aV, aW, bX, dI, V, aX, aY, bY, dJ, bZ, dK, aZ, dL, a0 int32
	var dM, dN, b0, b1, dO, dP, dQ, dR, b2, dS, dT, dU, dV, dW, dX, g int32
	var W, b3, z, b4, q, dY, b5, a1, X, a2, a3, b6, dZ, Y, a4, a5 int32
	var b7, d0, b8, d1, a6, d2, a7, d3, d4, b9, ca, d5, d6, d7, d8, cb int32
	var d9, ea, eb, ec, ed, ee, h, Z, cc, A, i, aa, cd int32
	if 4294967293 < uint32(l0-1) {
		goto T
	}
	j = l0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = int32(uint32(ce)>>8) & 127
	switch a8 - 105 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	ab = 0
	switch a8 - 25 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		i = ab
	case 18:
		goto aa
	case 20:
		aa = 24
		goto h
	}
a:
	m.StepsLeft = b
	return i
T:
	m.StepsLeft = b
	return 0
ab:
	m.StepsLeft = b
	return 0
h:
	cd = *(*int32)(unsafe.Add(a, uint32(j+aa)))
	if uint32(cd-1) < 4294967294 {
		j = cd
		goto U
	}
	goto ab
ac:
	aa = 32
	goto h
B:
	i = 1
	goto a
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if 4294967293 < uint32(b4-1) {
		goto ad
	}
	q = b4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	b5 = int32(uint32(dY)>>8) & 127
	switch b5 - 105 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	a1 = 0
	switch b5 - 25 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
		h = a1
	case 18:
		goto ak
	case 20:
		Z = 24
		goto i
	}
b:
	A = h
j:
	if A == 0 {
		goto ac
	}
	goto B
X:
	aM = 1
	bM = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if 4294967293 < uint32(bM-aM) {
		goto al
	}
	o = bM
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	bN = int32(uint32(dq)>>8) & 127
	switch bN - 105 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	default:
	}
	aN = 0
	switch bN - 25 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
		f = aN
	case 18:
		goto as
	case 20:
		T = 24
		goto k
	}
c:
	y = f
l:
	if y != 0 {
		i = aM
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if 4294967293 < uint32(bV-1) {
		goto at
	}
	p = bV
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	bW = int32(uint32(dH)>>8) & 127
	switch bW - 105 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	default:
	}
	aU = 0
	switch bW - 25 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
		g = aU
	case 18:
		goto aA
	case 20:
		W = 24
		goto m
	}
d:
	z = g
n:
	if z != 0 {
		i = aM
		goto a
	}
	aa = 36
	goto h
V:
	ax = 1
	bu = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if 4294967293 < uint32(bu-ax) {
		goto aB
	}
	l = bu
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	bv = int32(uint32(cS)>>8) & 127
	switch bv - 105 {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	ay = 0
	switch bv - 25 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
		d = ay
	case 18:
		goto aI
	case 20:
		N = 24
		goto o
	}
e:
	w = d
p:
	if w != 0 {
		i = ax
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if 4294967293 < uint32(bD-1) {
		goto aJ
	}
	n = bD
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	bE = int32(uint32(c9)>>8) & 127
	switch bE - 105 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	}
	aF = 0
	switch bE - 25 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
		e = aF
	case 18:
		goto aQ
	case 20:
		Q = 24
		goto q
	}
f:
	x = e
r:
	if x != 0 {
		i = ax
		goto a
	}
	aa = 36
	goto h
aa:
	ap = j
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if 4294967293 < uint32(bk-1) {
		goto aS
	}
	k = bk
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = int32(uint32(cB)>>8) & 127
	switch bl - 105 {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	default:
	}
	aq = 0
	switch bl - 25 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
		c = aq
	case 18:
		goto aZ
	case 20:
		J = 24
		goto s
	}
g:
	v = c
t:
	if v != 0 {
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if bt != 0 {
		ap = bt
		goto aR
	}
	m.StepsLeft = b
	return 0
u:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	m.StepsLeft = b
	return base.B2i32(cA != 95)
C:
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	ao = cz
	goto u
Z:
	s = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if s == 3889 {
		i = ab
		goto a
	}
	ai = 1
	if uint32(s) < 175 {
		i = ai
		goto a
	}
	if s&14 != 0 {
		i = ai
		goto a
	}
	E = 0
	cp = m.G0
	aj = cp - 16
	if 174 < uint32(s) {
		goto a0
	}
	u = s
a1:
	if u == 0 {
		an = E
		goto D
	}
	cq = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(cq) <= uint32(u) {
		an = E
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	be = ak + 20
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if cr&1 == 0 {
		goto a2
	}
	al = be
a3:
	bf = int32(uint32(u) >> 9)
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(ct) <= uint32(bf) {
		F = E
		goto E
	}
	cu = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = *(*int32)(unsafe.Add(a, uint32(cu+bf<<2)))
	if am == 0 {
		F = E
		goto E
	}
	bg = am + 20
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(am+16))))
	if cv&1 == 0 {
		goto a4
	}
	bh = bg
a5:
	F = bh + u&511<<3 + 8
E:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aj + 12
	if F == 0 {
		goto a6
	}
	cx = *(*int32)(unsafe.Add(a, uint32(F+4)))
	an = cx
D:
	G = an
a7:
	if G == 0 {
		i = ai
		goto a
	}
	bi = G + 16
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if cy&32 == 0 {
		ao = bi
		goto u
	}
	bj = bi
	goto C
Y:
	r = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if r == 3889 {
		i = ab
		goto a
	}
	ac = 1
	if uint32(r) < 175 {
		i = ac
		goto a
	}
	if r&14 != 0 {
		i = ac
		goto a
	}
	B = 0
	cf = m.G0
	ad = cf - 16
	if 174 < uint32(r) {
		goto a8
	}
	t = r
a9:
	if t == 0 {
		ah = B
		goto F
	}
	cg = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(cg) <= uint32(t) {
		ah = B
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	a9 = ae + 20
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if ch&1 == 0 {
		goto ba
	}
	af = a9
bb:
	ba = int32(uint32(t) >> 9)
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(cj) <= uint32(ba) {
		C = B
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(ck+ba<<2)))
	if ag == 0 {
		C = B
		goto G
	}
	bb = ag + 20
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if cl&1 == 0 {
		goto bc
	}
	bc = bb
bd:
	C = bc + t&511<<3 + 8
G:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ad + 12
	if C == 0 {
		goto be
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ah = cn
F:
	D = ah
bf:
	if D == 0 {
		i = ac
		goto a
	}
	bd = D + 16
	co = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if co&32 != 0 {
		bj = bd
		goto C
	}
	ao = bd
	goto u
a8:
	t = int32(uint32(r) >> 4)
	goto a9
ba:
	ci = *(*int32)(unsafe.Add(a, uint32(a9)))
	af = ci
	goto bb
bc:
	cm = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cm
	goto bd
be:
	D = 0
	goto bf
a0:
	u = int32(uint32(s) >> 4)
	goto a1
a2:
	cs = *(*int32)(unsafe.Add(a, uint32(be)))
	al = cs
	goto a3
a4:
	cw = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = cw
	goto a5
a6:
	G = 0
	goto a7
aS:
	v = 0
	goto t
bg:
	v = 0
	goto t
s:
	bs = *(*int32)(unsafe.Add(a, uint32(k+J)))
	if uint32(bs-1) < 4294967294 {
		k = bs
		goto aT
	}
	goto bg
bh:
	J = 32
	goto s
H:
	c = 1
	goto g
aV:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	cR = Fn1269(m, cQ)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		goto bh
	}
	goto H
aW:
	br = 1
	cM = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	cN = Fn1269(m, cM)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		c = br
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	cP = Fn1269(m, cO)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		c = br
		goto g
	}
	J = 36
	goto s
aU:
	bq = 1
	cI = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	cJ = Fn1269(m, cI)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		c = bq
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	cL = Fn1269(m, cK)
	a = m.M
	b = m.StepsLeft
	if cL != 0 {
		c = bq
		goto g
	}
	J = 36
	goto s
aZ:
	aw = k
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	m.StepsLeft = b - 1
	cH = Fn1269(m, cG)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		goto H
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	if bp != 0 {
		aw = bp
		goto bi
	}
	v = 0
	goto t
v:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	v = base.B2i32(cF != 95)
	goto t
I:
	cE = *(*int32)(unsafe.Add(a, uint32(bo)))
	av = cE
	goto v
aY:
	I = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if I == 3889 {
		c = aq
		goto g
	}
	at = 1
	if uint32(I) < 175 {
		c = at
		goto g
	}
	if I&14 != 0 {
		c = at
		goto g
	}
	m.StepsLeft = b - 1
	au = Fn9945(m, I)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		c = at
		goto g
	}
	bn = au + 16
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if cD&32 == 0 {
		av = bn
		goto v
	}
	bo = bn
	goto I
aX:
	H = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if H == 3889 {
		c = aq
		goto g
	}
	ar = 1
	if uint32(H) < 175 {
		c = ar
		goto g
	}
	if H&14 != 0 {
		c = ar
		goto g
	}
	m.StepsLeft = b - 1
	as = Fn9945(m, H)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		c = ar
		goto g
	}
	bm = as + 16
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if cC&32 != 0 {
		bo = bm
		goto I
	}
	av = bm
	goto v
aB:
	w = 0
	goto p
bj:
	w = 0
	goto p
o:
	bC = *(*int32)(unsafe.Add(a, uint32(l+N)))
	if uint32(bC-1) < 4294967294 {
		l = bC
		goto aC
	}
	goto bj
bk:
	N = 32
	goto o
J:
	d = 1
	goto e
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	c8 = Fn1269(m, c7)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto bk
	}
	goto J
aF:
	bB = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	c4 = Fn1269(m, c3)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		d = bB
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	c6 = Fn1269(m, c5)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		d = bB
		goto e
	}
	N = 36
	goto o
aD:
	bA = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	c0 = Fn1269(m, cZ)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		d = bA
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	c2 = Fn1269(m, c1)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		d = bA
		goto e
	}
	N = 36
	goto o
aI:
	aE = l
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	m.StepsLeft = b - 1
	cY = Fn1269(m, cX)
	a = m.M
	b = m.StepsLeft
	if cY != 0 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	if bz != 0 {
		aE = bz
		goto bl
	}
	w = 0
	goto p
w:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	w = base.B2i32(cW != 95)
	goto p
K:
	cV = *(*int32)(unsafe.Add(a, uint32(by)))
	aD = cV
	goto w
aH:
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L == 3889 {
		d = ay
		goto e
	}
	aB = 1
	if uint32(L) < 175 {
		d = aB
		goto e
	}
	if L&14 != 0 {
		d = aB
		goto e
	}
	m.StepsLeft = b - 1
	aC = Fn9945(m, L)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		d = aB
		goto e
	}
	bx = aC + 16
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if cU&32 == 0 {
		aD = bx
		goto w
	}
	by = bx
	goto K
aG:
	K = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if K == 3889 {
		d = ay
		goto e
	}
	az = 1
	if uint32(K) < 175 {
		d = az
		goto e
	}
	if K&14 != 0 {
		d = az
		goto e
	}
	m.StepsLeft = b - 1
	aA = Fn9945(m, K)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		d = az
		goto e
	}
	bw = aA + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if cT&32 != 0 {
		by = bw
		goto K
	}
	aD = bw
	goto w
aJ:
	x = 0
	goto r
bm:
	x = 0
	goto r
q:
	bL = *(*int32)(unsafe.Add(a, uint32(n+Q)))
	if uint32(bL-1) < 4294967294 {
		n = bL
		goto aK
	}
	goto bm
bn:
	Q = 32
	goto q
L:
	e = 1
	goto f
aM:
	do = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	dp = Fn1269(m, do)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto bn
	}
	goto L
aN:
	bK = 1
	dk = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	dl = Fn1269(m, dk)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		e = bK
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	dn = Fn1269(m, dm)
	a = m.M
	b = m.StepsLeft
	if dn != 0 {
		e = bK
		goto f
	}
	Q = 36
	goto q
aL:
	bJ = 1
	dg = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	dh = Fn1269(m, dg)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		e = bJ
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	dj = Fn1269(m, di)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		e = bJ
		goto f
	}
	Q = 36
	goto q
aQ:
	aL = n
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	m.StepsLeft = b - 1
	df = Fn1269(m, de)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if bI != 0 {
		aL = bI
		goto bo
	}
	x = 0
	goto r
x:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	x = base.B2i32(dd != 95)
	goto r
M:
	dc = *(*int32)(unsafe.Add(a, uint32(bH)))
	aK = dc
	goto x
aP:
	P = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if P == 3889 {
		e = aF
		goto f
	}
	aI = 1
	if uint32(P) < 175 {
		e = aI
		goto f
	}
	if P&14 != 0 {
		e = aI
		goto f
	}
	m.StepsLeft = b - 1
	aJ = Fn9945(m, P)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		e = aI
		goto f
	}
	bG = aJ + 16
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if db&32 == 0 {
		aK = bG
		goto x
	}
	bH = bG
	goto M
aO:
	O = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if O == 3889 {
		e = aF
		goto f
	}
	aG = 1
	if uint32(O) < 175 {
		e = aG
		goto f
	}
	if O&14 != 0 {
		e = aG
		goto f
	}
	m.StepsLeft = b - 1
	aH = Fn9945(m, O)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		e = aG
		goto f
	}
	bF = aH + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if da&32 != 0 {
		bH = bF
		goto M
	}
	aK = bF
	goto x
al:
	y = 0
	goto l
bp:
	y = 0
	goto l
k:
	bU = *(*int32)(unsafe.Add(a, uint32(o+T)))
	if uint32(bU-1) < 4294967294 {
		o = bU
		goto am
	}
	goto bp
bq:
	T = 32
	goto k
N:
	f = 1
	goto c
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	dG = Fn1269(m, dF)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		goto bq
	}
	goto N
ap:
	bT = 1
	dB = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	dC = Fn1269(m, dB)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		f = bT
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	dE = Fn1269(m, dD)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		f = bT
		goto c
	}
	T = 36
	goto k
an:
	bS = 1
	dx = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	dy = Fn1269(m, dx)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		f = bS
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	dA = Fn1269(m, dz)
	a = m.M
	b = m.StepsLeft
	if dA != 0 {
		f = bS
		goto c
	}
	T = 36
	goto k
as:
	aT = o
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	m.StepsLeft = b - 1
	dw = Fn1269(m, dv)
	a = m.M
	b = m.StepsLeft
	if dw != 0 {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	if bR != 0 {
		aT = bR
		goto br
	}
	y = 0
	goto l
y:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	y = base.B2i32(du != 95)
	goto l
O:
	dt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aS = dt
	goto y
ar:
	S = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if S == 3889 {
		f = aN
		goto c
	}
	aQ = 1
	if uint32(S) < 175 {
		f = aQ
		goto c
	}
	if S&14 != 0 {
		f = aQ
		goto c
	}
	m.StepsLeft = b - 1
	aR = Fn9945(m, S)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		f = aQ
		goto c
	}
	bP = aR + 16
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	if ds&32 == 0 {
		aS = bP
		goto y
	}
	bQ = bP
	goto O
aq:
	R = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if R == 3889 {
		f = aN
		goto c
	}
	aO = 1
	if uint32(R) < 175 {
		f = aO
		goto c
	}
	if R&14 != 0 {
		f = aO
		goto c
	}
	m.StepsLeft = b - 1
	aP = Fn9945(m, R)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		f = aO
		goto c
	}
	bO = aP + 16
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	if dr&32 != 0 {
		bQ = bO
		goto O
	}
	aS = bO
	goto y
at:
	z = 0
	goto n
bs:
	z = 0
	goto n
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(p+W)))
	if uint32(b3-1) < 4294967294 {
		p = b3
		goto au
	}
	goto bs
bt:
	W = 32
	goto m
P:
	g = 1
	goto d
aw:
	dW = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	dX = Fn1269(m, dW)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto bt
	}
	goto P
ax:
	b2 = 1
	dS = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	dT = Fn1269(m, dS)
	a = m.M
	b = m.StepsLeft
	if dT != 0 {
		g = b2
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	dV = Fn1269(m, dU)
	a = m.M
	b = m.StepsLeft
	if dV != 0 {
		g = b2
		goto d
	}
	W = 36
	goto m
av:
	b1 = 1
	dO = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	dP = Fn1269(m, dO)
	a = m.M
	b = m.StepsLeft
	if dP != 0 {
		g = b1
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	dR = Fn1269(m, dQ)
	a = m.M
	b = m.StepsLeft
	if dR != 0 {
		g = b1
		goto d
	}
	W = 36
	goto m
aA:
	a0 = p
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	m.StepsLeft = b - 1
	dN = Fn1269(m, dM)
	a = m.M
	b = m.StepsLeft
	if dN != 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if b0 != 0 {
		a0 = b0
		goto bu
	}
	z = 0
	goto n
z:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	z = base.B2i32(dL != 95)
	goto n
Q:
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aZ = dK
	goto z
az:
	V = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if V == 3889 {
		g = aU
		goto d
	}
	aX = 1
	if uint32(V) < 175 {
		g = aX
		goto d
	}
	if V&14 != 0 {
		g = aX
		goto d
	}
	m.StepsLeft = b - 1
	aY = Fn9945(m, V)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		g = aX
		goto d
	}
	bY = aY + 16
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	if dJ&32 == 0 {
		aZ = bY
		goto z
	}
	bZ = bY
	goto Q
ay:
	U = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if U == 3889 {
		g = aU
		goto d
	}
	aV = 1
	if uint32(U) < 175 {
		g = aV
		goto d
	}
	if U&14 != 0 {
		g = aV
		goto d
	}
	m.StepsLeft = b - 1
	aW = Fn9945(m, U)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		g = aV
		goto d
	}
	bX = aW + 16
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if dI&32 != 0 {
		bZ = bX
		goto Q
	}
	aZ = bX
	goto z
ad:
	A = 0
	goto j
bv:
	A = 0
	goto j
i:
	cc = *(*int32)(unsafe.Add(a, uint32(q+Z)))
	if uint32(cc-1) < 4294967294 {
		q = cc
		goto ae
	}
	goto bv
bw:
	Z = 32
	goto i
R:
	h = 1
	goto b
ag:
	ed = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = b - 1
	ee = Fn1269(m, ed)
	a = m.M
	b = m.StepsLeft
	if ee == 0 {
		goto bw
	}
	goto R
ah:
	cb = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = b - 1
	ea = Fn1269(m, d9)
	a = m.M
	b = m.StepsLeft
	if ea != 0 {
		h = cb
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)+32))
	m.StepsLeft = b - 1
	ec = Fn1269(m, eb)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		h = cb
		goto b
	}
	Z = 36
	goto i
af:
	ca = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = b - 1
	d6 = Fn1269(m, d5)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		h = ca
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	m.StepsLeft = b - 1
	d8 = Fn1269(m, d7)
	a = m.M
	b = m.StepsLeft
	if d8 != 0 {
		h = ca
		goto b
	}
	Z = 36
	goto i
ak:
	a7 = q
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	m.StepsLeft = b - 1
	d4 = Fn1269(m, d3)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	if b9 != 0 {
		a7 = b9
		goto bx
	}
	A = 0
	goto j
A:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	A = base.B2i32(d2 != 95)
	goto j
S:
	d1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	a6 = d1
	goto A
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if Y == 3889 {
		h = a1
		goto b
	}
	a4 = 1
	if uint32(Y) < 175 {
		h = a4
		goto b
	}
	if Y&14 != 0 {
		h = a4
		goto b
	}
	m.StepsLeft = b - 1
	a5 = Fn9945(m, Y)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		h = a4
		goto b
	}
	b7 = a5 + 16
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	if d0&32 == 0 {
		a6 = b7
		goto A
	}
	b8 = b7
	goto S
ai:
	X = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if X == 3889 {
		h = a1
		goto b
	}
	a2 = 1
	if uint32(X) < 175 {
		h = a2
		goto b
	}
	if X&14 != 0 {
		h = a2
		goto b
	}
	m.StepsLeft = b - 1
	a3 = Fn9945(m, X)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		h = a2
		goto b
	}
	b6 = a3 + 16
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1)))
	if dZ&32 != 0 {
		b8 = b6
		goto S
	}
	a6 = b6
	goto A
}
func Fn1292(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aW, aX, aY, aZ, a0, C, a1, a2, a3, c, ak, al, a4, a5, a6 int32
	var a7, a8, a9, ba, am, bb, bc, an, p, d, bd, q, D, be, ao, bf int32
	var ap, aq, E, bg, r, e, ar, bh, F, as, bi, at, au, bj, G, av int32
	var bk, aw, H, bl, ax, ay, bm, bn, I, J, K, L, bo, az, aA, N int32
	var O, P, s, aB, bp, aC, bq, br, f, g, aD, bs, Q, aE, bt, aF int32
	var aG, aH, bu, R, aI, bv, aJ, S, t, T, u, bw, U, h, bx, V int32
	var aK, by, bz, W, aL, bA, bB, X, aM, bC, bD, aN, v, bE, Y, aO int32
	var Z, bF, aP, aa, bG, bH, bI, bJ, bK, i, bL, bM, bN, bO, bP, w int32
	var x, j, aQ, ab, bQ, bR, bS, bT, bU, bV, bW, y, bX, bY, ac, k int32
	var bZ, aR, b0, b1, z, b2, b3, b4, l, A, b5, aS, b6, b7, aT, b8 int32
	var ad, b9, ae, ca, cb, aU, cc, cd, ce, af, ag, ah, ai, cf, cg, ch int32
	var ci, cj, ck, n, cl, cm, cn, co, cp, aV, o, cq, cr, cs, ct, cu int32
	var cv, cw, aj, cx, cy, cz int32
	_ = cc
	B = 0
	aW = m.G1
	if aW == 2 {
		goto q
	}
	c = l0
	ak = B
	al = B
r:
	a4 = m.G1
	if a4 == 2 {
		goto s
	}
	am = B
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	p = ak
	d = al
v:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	Z = p
x:
	bF = m.G1
	aP = 0
	if base.B2i32(bF == aP)|base.B2i32(am == aP) != 0 {
		goto y
	}
z:
	cp = m.G1
	if cp != 0 {
		goto A
	}
	aV = 0
B:
	o = aV
a:
	cq = m.G1
	if cq == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 12
	a0 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = a1
	ak = a2
	al = a3
	goto r
D:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = c
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = d
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	m.StepsLeft = b
	return 0
s:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	am = ba
	goto t
u:
	bc = m.G0
	an = bc - 16
	m.G0 = an
	p = base.B2i32(uint32(l1) < 175)
	d = an
	goto v
w:
	if p != 0 {
		T = p
		goto b
	}
	q = 1
	D = int32(uint32(l1)>>(uint(q)%32)) & 7
	if 6 < uint32(D) {
		T = q
		goto b
	}
	if int32(1)<<(uint(D)%32)&106 != 0 {
		o = q
		goto a
	}
	if D != 0 {
		T = q
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ao = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if uint32(ao) < 2 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if bf == 0 {
		goto h
	}
	ap = 1
	if uint32(l1) < 3904 {
		goto i
	}
	if l1&14 != 0 {
		goto i
	}
	if 4294967285 < uint32(int32(uint32(l1)>>4)-253) {
		o = ap
		goto a
	}
i:
	aq = *(*int32)(unsafe.Add(a, uint32(c+128)))
	E = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if 2 <= uint32(E) {
		goto E
	}
	ax = E
F:
	ay = 0
	if ax != 1 {
		I = ay
		goto c
	}
	if uint32(l1) < 3904 {
		goto j
	}
	if l1&14 != 0 {
		goto j
	}
	if 4294967285 < uint32(int32(uint32(l1)>>4)-253) {
		I = ay
		goto c
	}
j:
	bm = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	bn = Fn6768(m, l1, bm)
	a = m.M
	b = m.StepsLeft
	J = bn
k:
	if J != 0 {
		o = ap
		goto a
	}
h:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bo = *(*int32)(unsafe.Add(a, uint32(L)+8))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if aA == K {
		goto G
	}
	N = az
	O = bo
	P = aA
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if 2 <= uint32(s) {
		goto I
	}
	if s != 1 {
		f = N
		g = P
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	br = Fn7976(m, c, l1, bq)
	a = m.M
	b = m.StepsLeft
	t = br
e:
	o = base.B2i32(t != 0)
	goto a
b:
	u = 0
	bw = m.G0
	U = bw - 16
	if 174 < uint32(l1) {
		goto J
	}
	h = l1
K:
	if h == 0 {
		Y = u
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bx) <= uint32(h) {
		Y = u
		goto l
	}
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = V
	aK = V + 20
	by = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if by&1 == 0 {
		goto L
	}
	W = aK
M:
	aL = int32(uint32(h) >> 9)
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bA) <= uint32(aL) {
		v = u
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = *(*int32)(unsafe.Add(a, uint32(bB+aL<<2)))
	if X == 0 {
		v = u
		goto m
	}
	aM = X + 20
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	if bC&1 == 0 {
		goto N
	}
	aN = aM
O:
	v = aN + h&511<<3 + 8
m:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = U + 12
	if v == 0 {
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v+4)))
	Y = bE
l:
	aO = Y
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	Z = T
	goto x
c:
	J = I
	goto k
R:
	I = 1
	goto c
E:
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	r = E
	e = bg
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < 2 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ar <= 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	F = bh
	as = ar
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if l1 == bi {
		goto U
	}
	at = as - 1
	if at != 0 {
		F = F + 4
		as = at
		goto T
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if 0 < au {
		goto V
	}
W:
	H = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if 1 < uint32(H) {
		r = H
		e = bl
		goto S
	}
	ax = H
	goto F
U:
	J = 1
	goto k
V:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	G = 0
	av = au
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G+bj)))
	if bk == l1 {
		goto R
	}
	aw = av - 1
	if aw != 0 {
		G = G + 4
		av = aw
		goto X
	}
	goto W
d:
	if uint32(f) < 2 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aD <= 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = bs
	aE = aD
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if l1 == bt {
		goto Z
	}
	aF = aE - 1
	if aF != 0 {
		Q = Q + 4
		aE = aF
		goto Y
	}
o:
	aG = 0
	if uint32(g) < 2 {
		S = aG
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH <= 0 {
		S = aG
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	R = 0
	aI = aH
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(R+bu)))
	if bv == l1 {
		goto ab
	}
	aJ = aI - 1
	if aJ != 0 {
		R = R + 4
		aI = aJ
		goto aa
	}
	t = 0
	goto e
G:
	f = az
	g = K
	goto d
I:
	aB = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O != 0 {
		goto ac
	}
	aC = 0
ad:
	if s != 0 {
		N = aB
		O = aC
		P = s
		goto H
	}
	f = aB
	g = K
	goto d
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aC = bp
	goto ad
Z:
	t = 1
	goto e
f:
	t = S
	goto e
ab:
	S = 1
	goto f
J:
	h = int32(uint32(l1) >> 4)
	goto K
L:
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	W = bz
	goto M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = bD
	goto O
P:
	aO = 0
	goto Q
y:
	aa = 0
	bG = m.G1
	if bG == 2 {
		goto ae
	}
	w = c
	x = 25185724
	j = d
	aQ = aa
	ab = aa
af:
	bQ = m.G1
	if bQ == 2 {
		goto ag
	}
	y = aa
ah:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
	k = aQ
aj:
	bZ = m.G1
	aR = 0
	if base.B2i32(bZ == aR)|base.B2i32(y == aR) != 0 {
		goto ak
	}
	z = x
al:
	b2 = m.G1
	if b2 == 0 {
		goto am
	}
	l = j
	A = ab
an:
	b5 = m.G1
	if l != 0 {
		goto ao
	}
	aS = 1
ap:
	if aS != 0 {
		goto aq
	}
	ae = l
ar:
	ca = m.G1
	if ca == 0 {
		goto as
	}
at:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(y == 2) != 0 {
		goto au
	}
av:
	ce = m.G1
	if ce == 0 {
		goto aw
	}
p:
	co = m.G1
	if co == 1 {
		goto D
	}
	goto z
ae:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = bL
	x = bP
	j = bM
	aQ = bN
	ab = bO
	goto af
g:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ai
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ah
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	goto p
ag:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	y = bW
	goto ah
ai:
	bY = m.G0
	ac = bY - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = j
	k = ac
	goto aj
ak:
	m.StepsLeft = b - 1
	b0 = Fn9377(m, x, j)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		af = x
		ag = j
		ah = ab
		ai = 0
		goto g
	}
	z = b0
	goto al
am:
	m.StepsLeft = b - 1
	b3 = Fn1351(m, w)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, _consts[11]))
	l = b4
	A = b3
	goto an
ao:
	aS = b5
	goto ap
aq:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(y == 1) != 0 {
		goto ax
	}
	ad = l
ay:
	b9 = m.G1
	if b9 == 0 {
		goto az
	}
aA:
	ae = ad
	goto ar
ax:
	m.StepsLeft = b - 1
	b7 = Fn9958(m, 25213041, 13)
	a = m.M
	b = m.StepsLeft
	aT = 1
	b8 = m.G1
	if b8 == aT {
		af = z
		ag = l
		ah = A
		ai = aT
		goto g
	}
	ad = b7
	goto ay
az:
	*(*int32)(unsafe.Add(a, _consts[11])) = ad
	goto aA
as:
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	goto at
au:
	aU = 1
	m.StepsLeft = b - 1
	cc = Fn10846(m, A, ae, aU, k)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aU {
		af = z
		ag = ae
		ah = A
		ai = 2
		goto g
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1302(m, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = k + 16
	goto p
A:
	aV = Z
	goto B
C:
	m.G0 = d + 16
	m.StepsLeft = b
	return o
}
func Fn1377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)+44))
	l = *(*int32)(unsafe.Add(a, uint32(d)+40))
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
	G = *(*int32)(unsafe.Add(a, uint32(d)+156))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+48))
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
func Fn1403(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, U, V, W, X, Y, d, Z, aa, ab, ac, ad, e, j, f, G int32
	var r, ae, af, ag, ah, ai, aj, ak, k, al, am, s, g, an, H, t int32
	var ao, ap, aq, ar, as, l, at, au, av, aw, u, v, w, x, ax, ay int32
	var az, aA, aB, aC, aD, y, aE, I, aF, aG, c, aH, J, aI, aJ, K int32
	var z, aK, L, aL, aM, N, O, P, aN, aO, aP, aQ, aR, aS, n, aT int32
	var aU, aV, Q, aW, o, aX, aY, aZ, h, p, a0, R, a1, a2, S, a3 int32
	var A, a4, B, a5, a6, T, a7, a8, a9, ba, bb, C, D, E, F, bc int32
	var bd, be, bf, bg, bh, i, bi, bj, bk int32
	_ = a7
	q = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	e = l0
	j = l1
	f = l2
	G = q
	r = q
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	k = q
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	g = G
i:
	an = m.G1
	H = 0
	if base.B2i32(an == H)|base.B2i32(k == H) != 0 {
		goto j
	}
	o = j
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	h = f
	p = r
m:
	a0 = m.G1
	if h != 0 {
		goto n
	}
	R = 1
o:
	if R != 0 {
		goto p
	}
	B = h
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
s:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
u:
	a9 = m.G1
	if a9 == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = Z
	j = ad
	f = aa
	G = ab
	r = ac
	goto e
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = F
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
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
	k = ak
	goto g
h:
	am = m.G0
	s = am - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	g = s
	goto i
j:
	t = 0
	ao = m.G1
	if ao == 2 {
		goto x
	}
	u = j
	v = f
	w = t
	x = t
y:
	ax = m.G1
	if ax == 2 {
		goto z
	}
	y = t
A:
	aE = m.G1
	I = 0
	if base.B2i32(aE == I)|base.B2i32(y == I) != 0 {
		goto B
	}
	c = x
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	z = w
E:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(y == 1) != 0 {
		goto F
	}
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
		C = j
		D = f
		E = r
		F = 0
		goto a
	}
	o = Q
	goto k
x:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = at
	v = aw
	w = au
	x = av
	goto y
c:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = P
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	Q = 0
	goto b
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	y = aD
	goto A
B:
	m.StepsLeft = b - 1
	aF = Fn9523(m, 120)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		N = w
		O = x
		P = 0
		goto c
	}
	c = aF
	goto C
D:
	J = c + 16
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aI&32 != 0 {
		goto I
	}
	K = J
J:
	z = K
	goto E
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aJ
	goto J
F:
	m.StepsLeft = b - 1
	Fn9374(m, c, z, u, v)
	a = m.M
	b = m.StepsLeft
	L = 1
	aL = m.G1
	if aL == L {
		N = z
		O = c
		P = L
		goto c
	}
	goto G
H:
	Q = c
	goto b
l:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+256))
	aZ = *(*int32)(unsafe.Add(a, _consts[11]))
	h = aZ
	p = aY
	goto m
n:
	R = a0
	goto o
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
	A = h
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
N:
	B = A
	goto q
K:
	m.StepsLeft = b - 1
	a2 = Fn9958(m, 25213041, 13)
	a = m.M
	b = m.StepsLeft
	S = 1
	a3 = m.G1
	if a3 == S {
		C = o
		D = h
		E = p
		F = S
		goto a
	}
	A = a2
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[11])) = A
	goto N
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto s
t:
	T = 1
	m.StepsLeft = b - 1
	a7 = Fn10846(m, p, B, T, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == T {
		C = o
		D = B
		E = p
		F = 2
		goto a
	}
	goto u
v:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	bb = ba | 4096
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(bb)
	m.G0 = g + 16
	goto w
}
func Fn1417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, E, F, G, H, g, I, J, K, L, c, h, e, q, N int32
	var O, P, Q, R, S, T, o, U, d, V, W, r, s, t, i, j int32
	var X, p, u, Y, v, Z, aa, ab, w, ac, x, ad, y, ae, af, k int32
	var l, ag, z, ah, ai, A, B, C, aj, ak, al, am, an, ao, n, ap int32
	var aq, ar int32
	f = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	h = l1
	e = f
	q = f
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	o = f
f:
	U = m.G1
	if U != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	t = f
	i = e
	j = d
j:
	X = m.G1
	if X == 0 {
		goto k
	}
l:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(o == v) != 0 {
		goto m
	}
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
p:
	ab = m.G1
	if ab == 0 {
		goto q
	}
	k = i
	l = j
a:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(o == 1) != 0 {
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
	h = J
	e = L
	q = K
	goto d
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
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
	o = T
	goto f
g:
	d = q
	goto h
i:
	if d != 0 {
		k = e
		l = d
		goto a
	}
	if c&3 != 0 {
		k = e
		l = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&31 != 12 {
		k = e
		l = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = r & -2
	t = s
	i = r
	j = s
	goto j
k:
	p = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 25739464 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if u != 0 {
		p = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5088(m, j, 25739464)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		A = i
		B = j
		C = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = c + 20
	if i&1 != 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ad + 240
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	af = ae&65279 | base.B2i32(h&-3 != 0)<<8&256
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(af)
	m.StepsLeft = b
	return h
v:
	x = w
	goto w
r:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25217266)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		A = k
		B = l
		C = z
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1504(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ab, ac, ad, ae, af, u, ag, ah, ai, d, v, w, aj, ak, al int32
	var am, an, ao, ap, i, aq, H, j, ar, as, at, au, av, k, aw, ax int32
	var ay, az, c, e, h, I, aA, aB, aC, aD, aE, aF, aG, x, aH, f int32
	var aI, aJ, J, K, L, l, n, aK, y, N, aL, O, aM, aN, aO, P int32
	var aP, Q, o, p, aQ, aR, z, aS, R, aT, aU, S, T, U, V, aV int32
	var aW, aX, aY, aZ, a0, q, a1, a2, a3, W, a4, g, a5, r, a6, a7 int32
	var a8, X, a9, Y, ba, bb, Z, bc, s, bd, aa, be, bf, A, bg, bh int32
	var B, bi, bj, bk, C, D, E, F, bl, bm, bn, bo, bp, bq, G, br int32
	var bs, bt int32
	t = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	d = l0
	v = t
	w = t
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	i = t
i:
	aq = m.G1
	H = 0
	if base.B2i32(aq == H)|base.B2i32(i == H) != 0 {
		goto j
	}
	g = v
k:
	a5 = m.G1
	if a5 != 0 {
		goto l
	}
	r = base.B2i32(g == 0)
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	s = d
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	A = s
c:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	B = A
t:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	bk = m.G1
	if bk == 0 {
		goto w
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
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = ag
	v = ai
	w = ah
	goto g
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = F
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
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
	j = 0
	ar = m.G1
	if ar == 2 {
		goto x
	}
	c = d
	e = 25743740
	h = j
	I = j
y:
	aA = m.G1
	if aA == 2 {
		goto z
	}
	x = j
A:
	aH = m.G1
	if aH != 0 {
		goto B
	}
	f = base.B2i32(c == 0)
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	L = j
	l = h
	n = f
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
G:
	aL = m.G1
	O = 0
	if base.B2i32(aL == O)|base.B2i32(x == O) != 0 {
		goto H
	}
I:
	aN = m.G1
	if aN == 0 {
		goto J
	}
K:
	aO = m.G1
	if aO == 0 {
		goto L
	}
	o = l
	p = n
b:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	z = e
N:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = m.G1
	if a4 == 1 {
		C = d
		D = v
		E = w
		F = 0
		goto a
	}
	g = W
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
	c = aw
	e = ax
	h = az
	I = ay
	goto y
e:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = V
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = T
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	W = 0
	goto d
z:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	x = aG
	goto A
B:
	f = I
	goto C
D:
	if f != 0 {
		o = h
		p = f
		goto b
	}
	if c&3 != 0 {
		o = h
		p = f
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&31 != 12 {
		o = h
		p = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = J & -2
	L = K
	l = J
	n = K
	goto E
F:
	y = L
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == y {
		goto K
	}
	N = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if N != 0 {
		y = N
		goto R
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn5088(m, n, e)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		S = e
		T = l
		U = n
		V = 0
		goto e
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	P = c + 20
	if l&1 != 0 {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aP
T:
	W = Q
	goto d
S:
	Q = P
	goto T
M:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aR
	goto N
O:
	m.StepsLeft = b - 1
	Fn5089(m, c, z)
	a = m.M
	b = m.StepsLeft
	R = 1
	aT = m.G1
	if aT == R {
		S = z
		T = o
		U = p
		V = R
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	r = w
	goto m
n:
	if r != 0 {
		bc = *(*int32)(unsafe.Add(a, _consts[12]))
		s = bc
		goto o
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if a7&1 == 0 {
		A = d
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+16)))
	a9 = base.B2i32(X&1 == 0)
	if X&1 == 0 {
		A = a9
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y != 2 {
		goto U
	}
V:
	Z = 6
W:
	m.StepsLeft = b
	return Z
U:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb < ba {
		Z = 0
		goto W
	}
	goto V
p:
	m.StepsLeft = b - 1
	Fn5048(m, s, 25238196, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		C = s
		D = g
		E = r
		F = aa
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bh = *(*int32)(unsafe.Add(a, _consts[12]))
	B = bh
	goto t
u:
	m.StepsLeft = b - 1
	Fn5048(m, B, 25252107, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		C = B
		D = g
		E = r
		F = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, d, au, av, aw, ax, ay, h, t, u, v int32
	var I, az, aA, aB, aC, aD, aE, aF, w, aG, i, aH, J, K, j, e int32
	var L, k, aI, aJ, l, aK, N, aL, aM, x, aN, O, P, y, n, Q int32
	var o, z, A, B, aO, R, C, S, T, U, aP, V, p, W, X, Y int32
	var aQ, D, aR, aS, aT, aU, aV, E, aW, aX, aY, f, Z, aa, aZ, a0 int32
	var a1, a2, a3, a4, a5, ab, a6, ac, a7, q, r, a8, ad, F, a9, ba int32
	var c, bb, G, ae, bc, af, ag, bd, be, bf, bg, bh, bi, H, bj, bk int32
	var bl, ah, ai, bm, aj, bn, ak, al, am, an, ao, bo, bp, bq, br, bs int32
	var bt, g, bu, bv, bw int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	h = l0
	t = l1
	u = l2
	v = s
	I = s
d:
	az = m.G1
	if az == 2 {
		goto e
	}
	w = s
f:
	aG = m.G1
	if aG != 0 {
		goto g
	}
	i = base.B2i32(0 < h)
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	J = h
	K = i
j:
	j = J
	e = t
	L = v
	k = K
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = m.G1
	if aI == 0 {
		goto l
	}
	l = L
m:
	aK = m.G1
	N = 0
	if base.B2i32(aK == N)|base.B2i32(w == N) != 0 {
		goto n
	}
	x = l
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	o = j
	z = e
	A = x
	B = k
q:
	aO = m.G1
	R = 0
	if base.B2i32(aO == R)&base.B2i32(o+1073741824 < R) != 0 {
		p = o
		W = z
		X = A
		Y = B
		goto r
	}
	C = o
	S = z
	T = A
	U = B
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	p = C
	W = S
	X = T
	Y = U
r:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	aj = p
v:
	bn = m.G1
	if bn == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = au
	t = ay
	u = av
	v = ax
	I = aw
	goto d
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ao
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = am
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	m.StepsLeft = b
	return 0
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	w = aF
	goto f
g:
	i = I
	goto h
i:
	if i != 0 {
		J = 0
		K = h + 1
		goto j
	}
	C = 0
	S = t
	T = v
	U = i
	goto s
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	l = aJ
	goto m
n:
	m.StepsLeft = b - 1
	aL = Fn1552(m, u, l)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		ak = j
		al = e
		am = l
		an = k
		ao = 0
		goto a
	}
	x = aL
	goto o
p:
	O = j + x
	P = e + 4
	y = 1
	n = k - y
	Q = base.B2i32(uint32(y) < uint32(n))
	if uint32(y) < uint32(n) {
		j = O
		e = P
		L = Q
		k = n
		goto k
	}
	o = O
	z = P
	A = Q
	B = n
	goto q
t:
	V = 1
	m.StepsLeft = b
	return C<<(uint(V)%32) | V
u:
	D = 0
	aR = m.G1
	if aR == 2 {
		goto x
	}
	f = p
	Z = D
	aa = D
y:
	aZ = m.G1
	if aZ == 2 {
		goto z
	}
	ab = D
A:
	a6 = m.G1
	if a6 == 0 {
		goto B
	}
	q = Z
	r = aa
C:
	a8 = m.G1
	ad = 0
	if base.B2i32(a8 == ad)|base.B2i32(ab == ad) != 0 {
		goto D
	}
	c = q
E:
	bb = m.G1
	if bb == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ai = 1
	bm = m.G1
	if bm == ai {
		ak = p
		al = W
		am = X
		an = Y
		ao = ai
		goto a
	}
	aj = ah
	goto v
x:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f = aW
	Z = aX
	aa = aY
	goto y
G:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	ah = 0
	goto b
z:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ab = a5
	goto A
B:
	ac = f >> 31
	a7 = *(*int32)(unsafe.Add(a, _consts[8]))
	q = a7
	r = ac ^ f - ac
	goto C
D:
	F = 1
	m.StepsLeft = b - 1
	a9 = Fn4186(m, q, F, F)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == F {
		goto G
	}
	c = a9
	goto E
F:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&16384 != 0 {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = r
	af = G
	ag = 1
I:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ag
	if f < 0 {
		goto J
	}
K:
	ah = c
	goto b
H:
	ae = G&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	af = ae
	ag = r
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = af & -8193
	goto K
w:
	m.StepsLeft = b
	return aj
}
func Fn1964(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, J, K, L, N, O, g, P, Q, R, S, c, x, y, z, T int32
	var U, V, W, X, Y, Z, d, aa, A, B, u, h, i, ab, C, e int32
	var D, ac, ad, j, ae, E, af, ag, k, F, G, H, v, l, ah, ai int32
	var n, aj, I, ak, al, am, o, an, ao, ap, aq, w, ar, as, p, q int32
	var r, s, at, au, av, aw, ax, ay, t, az, aA, aB int32
	f = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	x = f
	y = f
	z = f
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	d = f
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	u = x
	h = y
	i = z
h:
	ab = m.G1
	if i != 0 {
		goto i
	}
	C = 1
j:
	if C != 0 {
		goto k
	}
	v = u
	l = i
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
	n = v
n:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	o = n
r:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	w = c
v:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
b:
	m.StepsLeft = b
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = P
	x = Q
	y = S
	z = R
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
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
	d = Z
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	B = c + 8
	u = A
	h = B
	i = base.B2i32(A == B)
	goto h
i:
	C = ab
	goto j
k:
	e = u
	D = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = m.G1
	if ac == 0 {
		goto y
	}
	j = D
z:
	ae = m.G1
	E = 0
	if base.B2i32(ae == E)|base.B2i32(d == E) != 0 {
		goto A
	}
B:
	ag = m.G1
	if ag == 0 {
		goto C
	}
	G = e
	H = j
D:
	v = G
	l = H
	goto l
y:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = ad
	goto z
A:
	m.StepsLeft = b - 1
	Fn5681(m, j)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		p = c
		q = e
		r = j
		s = 0
		goto a
	}
	goto B
C:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = base.B2i32(h != k)
	if h != k {
		e = k
		D = F
		goto x
	}
	G = k
	H = F
	goto D
m:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+16))
	n = ai
	goto n
o:
	m.StepsLeft = b - 1
	Fn5681(m, n)
	a = m.M
	b = m.StepsLeft
	I = 1
	ak = m.G1
	if ak == I {
		p = c
		q = n
		r = l
		s = I
		goto a
	}
	goto p
q:
	am = *(*int32)(unsafe.Add(a, uint32(c)+52))
	o = am
	goto r
s:
	m.StepsLeft = b - 1
	Fn5681(m, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = c
		q = o
		r = l
		s = 2
		goto a
	}
	goto t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w = aq
	goto v
w:
	m.StepsLeft = b - 1
	Fn5681(m, w)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		p = w
		q = o
		r = l
		s = 3
		goto a
	}
	goto b
	goto b
}
func Fn2687(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, b, v, w int32
	var n, o, p, q, r, s, t, u, x, c int64
	d = l1 + 4
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	n = base.I64_extend_i32_u(e) & 255
	if 0 <= e {
		c = n
		b = d
	} else {
		f = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
		o = base.I64_extend_i32_u(f)&255 ^ n<<7
		if f < 0 {
			g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
			p = base.I64_extend_i32_u(g)&255 ^ o<<7
			if g < 0 {
				h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
				q = base.I64_extend_i32_u(h)&255 ^ p<<7 ^ 270548992
				if 0 <= h {
					c = q
					b = l1 + 7
				} else {
					i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
					r = base.I64_extend_i32_u(i)&255 ^ q<<7 ^ 16384
					if 0 <= i {
						c = r
						b = l1 + 8
					} else {
						j = int32(*(*int8)(unsafe.Add(a, uint32(l1)+9)))
						s = base.I64_extend_i32_u(j)&255 ^ r<<7 ^ 16384
						if 0 <= j {
							c = s
							b = l1 + 9
						} else {
							k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
							t = base.I64_extend_i32_u(k)&255 ^ s<<7 ^ 16384
							if 0 <= k {
								c = t
								b = l1 + 10
							} else {
								l = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
								u = base.I64_extend_i32_u(l)&255 ^ t<<7 ^ 16384
								if 0 <= l {
									c = u
									b = l1 + 11
								} else {
									x = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
									c = x | u<<8 ^ 32768
									b = l1 + 12
								}
							}
						}
					}
				}
			} else {
				c = p ^ 2113536
				b = l1 + 6
			}
		} else {
			c = o & 16383
			b = l1 + 5
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 0
	w = (b-d+1)&255 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(w)
	return
}
func Fn2724(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, A, B, C, D, E, o, F, G, c, p, H, I, J, K, L int32
	var N, O, d, P, q, e, r, Q, R, f, S, s, T, U, t, V int32
	var u, W, X, g, Y, Z, h, aa, ab, v, ac, j, ad, ae, af, ag int32
	var ah, w, x, y, ai, aj, k, ak, al, l, n, am, an, ao, ap, aq int32
	var ar, z, as, at, au int32
	_, _ = ae, ag
	i = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	c = l0
	p = i
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	d = i
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	e = p
	r = i
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	f = e
j:
	S = m.G1
	s = 0
	if base.B2i32(S == s)|base.B2i32(d == s) != 0 {
		goto k
	}
	t = f
l:
	V = m.G1
	if V == 0 {
		goto m
	}
n:
	u = t
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	g = u
q:
	Y = m.G1
	if Y == 0 {
		goto r
	}
	h = g
s:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	j = h
u:
	ad = m.G1
	if ad == 0 {
		goto v
	}
	x = j
w:
	y = x
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	k = y
z:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
b:
	m.StepsLeft = b
	return
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = F
	p = G
	goto d
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = n
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 8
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
	d = O
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = q
	r = base.B2i32(q == 0)
	goto h
i:
	if r != 0 {
		u = e
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = R
	goto j
k:
	m.StepsLeft = b - 1
	T = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		l = f
		n = 0
		goto a
	}
	t = T
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto n
p:
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	g = base.B2i32(X == 0)
	goto q
r:
	if g != 0 {
		y = g
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	h = Z
	goto s
t:
	m.StepsLeft = b - 1
	ab = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	ac = m.G1
	if ac == v {
		l = h
		n = v
		goto a
	}
	j = ab
	goto u
v:
	ae = 28480744
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = af - j
	ag = 28480780
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	w = ah - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = w
	x = w
	goto w
y:
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	k = aj
	goto z
A:
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		l = k
		n = 2
		goto a
	}
	goto b
	goto b
}
func Fn2932(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, C, D, E, F, G, d, H, I, J, K, L, b, k, s, t int32
	var u, N, O, P, Q, R, S, T, v, U, V, l, n, W, w, X int32
	var Y, Z, o, aa, ab, p, q, r, g, ac, x, ad, ae, h, af, ag int32
	var y, i, ah, ai, aj, ak, al, am, an, e, ao, ap, aq int32
	var ar, z, A, B, j int64
	f = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	b = l0
	k = l1
	s = f
	t = f
	z = 0
	u = f
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	v = f
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	l = t
	n = u
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	p = k
	q = s
	r = l
	j = z
	g = n
i:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(v == x) != 0 {
		goto j
	}
	h = p
k:
	af = m.G1
	if af == 0 {
		goto l
	}
m:
	i = g
a:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 28
	G = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = H
	k = I
	s = L
	t = J
	z = ar
	u = K
	goto c
o:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 28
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
	v = T
	goto e
f:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	l = V
	n = 0
	goto g
h:
	if l != 0 {
		i = n
		goto a
	}
	w = 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X != 0 {
		i = w
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Z + k
	A = 100
	aa = base.B2i32(100 < uint32(o))
	if 100 < uint32(o) {
		goto p
	}
	B = A
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = aa
	q = ab
	r = Y
	j = B
	g = w
	goto i
p:
	B = base.I64_extend_i32_u(o) + A
	goto q
j:
	m.StepsLeft = c - 1
	ad = Fn2279(m, q, j)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto o
	}
	h = ad
	goto k
l:
	if h == 0 {
		goto r
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		i = g
		goto a
	}
	base.MemoryCopy(m, h, r, y)
	goto m
r:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(ag)
	m.StepsLeft = c
	return 0
n:
	m.StepsLeft = c
	return i
}
func Fn2988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, as, at, au, av, aw, i, ax, ay, az, aA, aB, r, d, j, z int32
	var A, aC, aD, aE, aF, aG, aH, aI, B, aJ, aK, s, aL, V, W, aM int32
	var aN, aO, aP, aQ, C, aR, aS, aT, t, k, D, aU, aV, aW, aX, aY int32
	var aZ, a0, E, a1, X, a2, a3, e, a4, a5, Y, a6, a7, a8, a9, Z int32
	var aa, ba, bb, bc, bd, be, bf, F, bg, bh, bi, G, bj, H, bk, I int32
	var bl, ab, bm, u, J, bn, bo, v, bp, K, bq, br, bs, bt, bu, l int32
	var bv, bw, bx, by, f, c, n, ac, bz, bA, bB, bC, bD, bE, bF, w int32
	var bG, ad, bH, g, ae, bI, bJ, bK, bL, bM, af, bN, bO, h, bP, ag int32
	var bQ, ah, bR, bS, bT, x, ai, bU, bV, bW, L, N, bX, aj, o, bY int32
	var ak, O, P, Q, R, bZ, b0, b1, b2, b3, b4, p, b5, b6, b7, S int32
	var al, b8, am, b9, ca, T, an, ao, ap, aq, cb, cc, cd, ce, cf, cg int32
	var q, ch, ci, cj int32
	var ck, ar, U int64
	y = 0
	as = m.G1
	if as == 2 {
		goto i
	}
	r = l0
	d = l1
	j = l2
	z = y
	A = y
j:
	aC = m.G1
	if aC == 2 {
		goto k
	}
	B = y
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	s = r
n:
	aL = m.G1
	V = 0
	if base.B2i32(aL == V)|base.B2i32(B == V) != 0 {
		goto o
	}
	H = s
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	I = H
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	u = z
	J = A
t:
	bn = m.G1
	if bn == 0 {
		goto u
	}
	v = I
v:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(B == 1) != 0 {
		goto w
	}
	am = v
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
z:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = ax
	d = aB
	j = ay
	z = az
	A = aA
	goto j
e:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aq
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ap
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	m.StepsLeft = b
	return 0
k:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	B = aI
	goto l
m:
	if d != 0 {
		I = r
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aK
	goto n
o:
	W = 0
	aM = m.G1
	if aM == 2 {
		goto B
	}
	t = s
	k = j
	D = W
C:
	aU = m.G1
	if aU == 2 {
		goto D
	}
	E = W
E:
	a1 = m.G1
	X = 0
	if base.B2i32(a1 == X)|base.B2i32(E == X) != 0 {
		goto F
	}
	e = D
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
I:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(E == 1) != 0 {
		goto J
	}
K:
	a7 = m.G1
	if a7 == 0 {
		goto L
	}
M:
	a8 = m.G1
	if a8 == 0 {
		goto N
	}
f:
	a9 = m.G1
	if a9 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bj = m.G1
	if bj == 1 {
		an = s
		ao = z
		ap = A
		aq = 0
		goto e
	}
	H = G
	goto p
B:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	t = aR
	k = aT
	D = aS
	goto C
g:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aa
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Z
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	G = 0
	goto a
D:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	E = a0
	goto E
F:
	m.StepsLeft = b - 1
	a2 = Fn2279(m, t, 72)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		Z = D
		aa = 0
		goto g
	}
	e = a2
	goto G
H:
	if e != 0 {
		goto M
	}
	if k == 0 {
		goto f
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn2255(m, t, k)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a6 = m.G1
	if a6 == Y {
		Z = e
		aa = Y
		goto g
	}
	goto K
L:
	G = e
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	goto f
O:
	G = e
	goto a
q:
	m.StepsLeft = b
	return H
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = ab
	J = base.B2i32(ab < bm)
	goto t
u:
	if J != 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	v = bo
	goto v
w:
	K = 0
	bq = m.G1
	if bq == 2 {
		goto P
	}
	f = v
	c = d
	n = j
	ac = K
	ar = 0
Q:
	bz = m.G1
	if bz == 2 {
		goto R
	}
	w = K
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
	g = ac
	ae = K
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	U = ar
W:
	bM = m.G1
	af = 0
	if base.B2i32(bM == af)|base.B2i32(w == af) != 0 {
		goto X
	}
	h = g
Y:
	bP = m.G1
	if h != 0 {
		goto Z
	}
	ag = 1
aa:
	if ag == 0 {
		o = h
		goto ab
	}
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(w == 1) != 0 {
		goto ac
	}
ad:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto ae
	}
	x = base.B2i32(n == 0)
af:
	if x != 0 {
		goto ag
	}
	ai = 1
ah:
	if ai != 0 {
		goto ai
	}
aj:
	bW = m.G1
	if bW == 0 {
		goto ak
	}
	L = x
	N = h
h:
	bX = m.G1
	if bX != 0 {
		goto al
	}
	aj = L
am:
	o = aj
ab:
	bY = m.G1
	if bY == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	al = 1
	b8 = m.G1
	if b8 == al {
		an = v
		ao = u
		ap = J
		aq = al
		goto e
	}
	am = S
	goto x
P:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 24
	bu = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = *(*int64)(unsafe.Add(a, uint32(l)+16))
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = bv
	c = by
	n = bw
	ac = bx
	ar = ck
	goto Q
c:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = R
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Q
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = U
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
	S = 0
	goto b
R:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	w = bF
	goto S
T:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad << 1
	bH = *(*int32)(unsafe.Add(a, uint32(f)+380))
	g = ad<<5 | 8
	ae = base.B2i32(uint32(bH) <= uint32(c))
	goto U
V:
	if ae != 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(bJ) <= uint32(c) {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if uint32(c) < uint32(bK) {
		goto d
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	if uint32(g) <= uint32(bL) {
		L = c
		N = g
		goto h
	}
d:
	U = base.I64_extend_i32_u(g)
	goto W
ao:
	if 129 <= uint32(g) {
		goto d
	}
	L = c
	N = g
	goto h
X:
	m.StepsLeft = b - 1
	bN = Fn2280(m, f, c, U)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		P = c
		Q = g
		R = 0
		goto c
	}
	h = bN
	goto Y
Z:
	ag = bP
	goto aa
ac:
	m.StepsLeft = b - 1
	Fn2500(m, f, c)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bR = m.G1
	if bR == ah {
		P = c
		Q = h
		R = ah
		goto c
	}
	goto ad
ae:
	x = c
	goto af
ag:
	ai = bS
	goto ah
ai:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(w == 2) != 0 {
		goto ap
	}
aq:
	goto aj
ap:
	m.StepsLeft = b - 1
	Fn2255(m, f, n)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		P = x
		Q = h
		R = 2
		goto c
	}
	goto aq
ak:
	S = 0
	goto b
al:
	aj = N
	goto am
an:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	O = o + ak<<4
	*(*int32)(unsafe.Add(a, uint32(O+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(O+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(O+8))) = n
	S = o
	goto b
y:
	m.StepsLeft = b
	return am
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	T = d + u<<4
	*(*int32)(unsafe.Add(a, uint32(T+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(T+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(T+8))) = j
	m.StepsLeft = b
	return d
}
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, f, A, B, C, D, g, h, e, c, E, F int32
	var G, H, I, J, K, k, L, i, N, p, l, O, q, P, Q, R int32
	var n, S, r, T, U, d, V, W, X, Y, o, Z, aa, s, t, u int32
	var ab, ac, ad, ae, af, ag, j, ah, ai, aj int32
	v = m.G1
	if v == 2 {
		goto c
	}
	g = l0
	h = l1
	e = l2
	c = l3
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	k = 0
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	i = h
h:
	N = m.G1
	if i != 0 {
		goto i
	}
	p = 1
j:
	l = 0
	O = m.G1
	if base.B2i32(O == l)|base.B2i32(k == l) != 0 {
		goto k
	}
	q = l
l:
	if q != 0 {
		goto m
	}
n:
	Q = m.G1
	if Q == 0 {
		goto o
	}
	n = i
p:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	U = m.G1
	if U == 0 {
		goto s
	}
	d = n
t:
	V = m.G1
	if V == 0 {
		goto u
	}
a:
	m.StepsLeft = b
	return
c:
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
	g = A
	h = B
	e = C
	c = D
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
	j = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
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
	k = K
	goto f
g:
	if h != 0 {
		d = h
		goto t
	}
	i = base.B2i32(e == 0)
	goto h
i:
	p = N
	goto j
k:
	q = p
	goto l
m:
	m.StepsLeft = b - 1
	Fn2255(m, g, e)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		t = i
		u = 0
		goto b
	}
	goto n
o:
	R = base.B2i32(c == 0)
	if c == 0 {
		goto a
	}
	n = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn2255(m, g, c)
	a = m.M
	b = m.StepsLeft
	r = 1
	T = m.G1
	if T == r {
		t = n
		u = r
		goto b
	}
	goto r
s:
	m.StepsLeft = b
	return
u:
	if c != 0 {
		goto v
	}
	o = 1
w:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z | aa&4194824
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if s < o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s + 1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W | X&4194824
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = Y + 1
	goto w
}
func Fn3019(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, B, C, D, E, F, e, G, H, I, J, K, d, f, p, q int32
	var r, L, N, O, P, Q, R, S, k, T, U, s, l, b, V, t int32
	var n, i, W, X, j, Y, u, Z, aa, ab, v, ac, ad, o, ae, w int32
	var af, ag, x, y, z, ah, ai, aj, ak, al, am, g, an, ao, ap int32
	var A int64
	_ = Z
	h = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	d = l0
	f = l1
	p = h
	q = h
	r = h
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	k = h
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	l = p
	b = q
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	n = l
	i = r
j:
	W = m.G1
	if W == 0 {
		goto k
	}
	j = i
l:
	Y = m.G1
	u = 0
	if base.B2i32(Y == u)|base.B2i32(k == u) != 0 {
		goto m
	}
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
p:
	v = j
q:
	ac = m.G1
	if ac == 0 {
		goto r
	}
	o = d
s:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
a:
	ag = m.G1
	if ag == 0 {
		goto u
	}
v:
	m.StepsLeft = c
	return
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 20
	F = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = G
	f = H
	p = K
	q = I
	r = J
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
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 20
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
	k = S
	goto f
g:
	U = m.G0
	s = U - 32
	m.G0 = s
	l = base.B2i32(f == 0)
	b = s
	goto h
i:
	if l != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
	n = t
	i = base.B2i32(uint32(t) < 2)
	goto j
k:
	if i != 0 {
		v = i
		goto q
	}
	X = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(X)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1470
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	j = b + 4
	goto l
m:
	m.StepsLeft = c - 1
	Z = Fn2478(m, j, f)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		x = d
		y = j
		z = 0
		goto b
	}
	goto n
o:
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(n)
	goto p
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ad
	goto s
t:
	m.StepsLeft = c - 1
	Fn2255(m, o, f)
	a = m.M
	c = m.StepsLeft
	w = 1
	af = m.G1
	if af == w {
		x = o
		y = v
		z = w
		goto b
	}
	goto a
u:
	m.G0 = b + 32
	goto v
}
func Fn3083(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, D, E, F, G, H, c, I, J, K, L, N, n, d, s, t int32
	var u, O, P, Q, R, S, T, U, o, V, W, v, X, p, e, f int32
	var Y, w, x, Z, aa, ab, j, k, l, ac, y, q, ad, ae, r, af int32
	var ag, z, ah, ai, A, g, aj, B, C, ak, al, am, an, ao, ap, h int32
	var aq, ar, as int32
	i = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	n = l0
	d = l1
	s = i
	t = i
	u = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	o = i
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	p = s
	e = t
	f = u
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	j = n
	k = p
	l = e
j:
	ac = m.G1
	y = 0
	if base.B2i32(ac == y)|base.B2i32(o == y) != 0 {
		goto k
	}
	r = j
l:
	af = m.G1
	if af == 0 {
		goto m
	}
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
p:
	ai = m.G1
	if ai != 0 {
		goto q
	}
	A = 2
r:
	g = A
a:
	aj = m.G1
	if aj == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = I
	d = N
	s = J
	t = K
	u = L
	goto d
b:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = C
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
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
	W = m.G0
	v = W - 16
	m.G0 = v
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = base.B2i32(X != 172)
	e = 0
	f = v
	goto h
i:
	if p != 0 {
		g = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+388))
	if Z == 0 {
		g = e
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+201)))
	if aa != 0 {
		g = e
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = ab
	k = w
	l = 0
	goto j
k:
	q = 0
	m.StepsLeft = b - 1
	ad = Fn3060(m, k, 31, q, j, q)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		B = j
		C = q
		goto b
	}
	r = ad
	goto l
m:
	if r == 0 {
		g = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	goto n
o:
	m.StepsLeft = b - 1
	Fn2323(m, k, 25308040, f)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		B = r
		C = z
		goto b
	}
	goto p
q:
	A = l
	goto r
s:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
}
func Fn3095(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var c, d, N, O, h, r, s, e, t, u, v, w, P, x, y, Q int32
	var z, i, j, A, B, C, R, D, E, f, F, G, H, k, I, J int32
	var S, l, T, U int32
	var n, o, K, g, p, L, q int64
	c = 0
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+52)))
	if d == c {
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(b, uint32(O)+4))
	r = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != r {
		goto c
	}
	A = c
	B = c
d:
	C = int32(*(*int16)(unsafe.Add(b, uint32(s+B<<1))))
	if 0 <= C {
		goto e
	}
	D = r
f:
	E = A + D
g:
	f = E << 2
	n = base.I64_extend_i32_u(f)
	if 8 <= uint32(f) {
		goto h
	}
	if f == 0 {
		goto i
	}
	l = 30
	q = n << 1
a:
	T = int32(*(*uint16)(unsafe.Add(b, uint32(base.I32_wrap_i64(q)&7<<1)+uint32(_consts[18]))))
	U = l + T - 10
	*(*uint16)(unsafe.Add(b, uint32(l0)+48)) = uint16(U)
	m.StepsLeft = a
	return
b:
	N = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+48)) = uint16(N)
	m.StepsLeft = a
	return
c:
	e = s
	t = c
	u = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = int32(*(*int16)(unsafe.Add(b, uint32(e))))
	if 0 <= w {
		goto k
	}
	x = v
l:
	y = int32(*(*int16)(unsafe.Add(b, uint32(e+2))))
	if 0 <= y {
		goto m
	}
	z = v
n:
	i = z + (t + x)
	j = u + 2
	if d&65534 != j {
		e = e + 4
		t = i
		u = j
		goto j
	}
	if d&1 == 0 {
		E = i
		goto g
	}
	A = i
	B = j
	goto d
k:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(h+w*12)+6)))
	x = P
	goto l
m:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(h+y*12)+6)))
	z = Q
	goto n
e:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(h+C*12)+6)))
	D = R
	goto f
h:
	F = 40
	if 256 <= uint32(f) {
		goto o
	}
	k = F
	g = n
p:
	if uint64(g) < 16 {
		l = k
		q = g
		goto a
	}
	I = k
	p = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int64(uint64(p) >> 1)
	J = I + 10
	if 31 < uint64(p) {
		I = J
		p = L
		goto q
	}
	l = J
	q = L
	goto a
o:
	G = F
	o = n
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int64(uint64(o) >> 4)
	H = G + 40
	if 4095 < uint64(o) {
		G = H
		o = K
		goto r
	}
	k = H
	g = K
	goto p
i:
	S = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+48)) = uint16(S)
	m.StepsLeft = a
	return
}
func Fn3193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, O, P, Q, R, S, h, T, U, V, W, k, p, d, x, X int32
	var Y, Z, aa, ab, ac, ad, y, ae, af, l, ag, n, ah, z, o, ai int32
	var q, e, A, B, C, D, r, E, F, G, s, H, I, aj, i, J int32
	var t, f, ak, K, al, am, b, an, L, ao, u, ap, aq, ar, as, at int32
	var au, av, j, aw, ax, ay int32
	var az, N, v, g int64
	w = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	k = l0
	p = l1
	d = l2
	x = w
	N = 0
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	y = w
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	f = x
	v = N
i:
	ak = m.G1
	K = 0
	if base.B2i32(ak == K)|base.B2i32(y == K) != 0 {
		goto j
	}
	b = k
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = *(*int64)(unsafe.Add(a, uint32(h)+16))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = T
	p = W
	d = U
	x = V
	N = az
	goto e
m:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = v
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 24
	m.StepsLeft = c
	return 0
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	y = ad
	goto g
h:
	if d != 0 {
		goto n
	}
	t = 0
o:
	f = t
	v = base.I64_extend_i32_u(t + 53)
	goto i
n:
	if d&3 == 0 {
		e = d
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if af == 0 {
		goto p
	}
	l = d + 1
	if l&3 == 0 {
		e = l
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag == 0 {
		i = l
		goto b
	}
	n = d + 2
	if n&3 == 0 {
		e = n
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ah == 0 {
		i = n
		goto b
	}
	z = 3
	o = d + z
	if o&z == 0 {
		e = o
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 0 {
		i = o
		goto b
	}
	q = d + 4
	if q&3 != 0 {
		i = q
		goto b
	}
	e = q
a:
	A = e - 5
	B = e - 4
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = 4
	D = A + C
	r = B + C
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = r
		goto q
	}
	G = D
	s = r
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = 1
	I = G + H
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aj != 0 {
		G = I
		s = s + H
		goto r
	}
	i = I
b:
	J = i - d
s:
	t = J & 1073741823
	goto o
p:
	J = 0
	goto s
j:
	m.StepsLeft = c - 1
	al = Fn2279(m, k, v)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto m
	}
	b = al
	goto k
l:
	if b != 0 {
		goto t
	}
u:
	m.StepsLeft = c
	return b
t:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	ao = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(ao)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	u = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if f == L {
		goto c
	}
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, u, d, f)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(u+f))) = uint8(ap)
	goto u
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, f, I, J, K, L, c, d, k, g, N int32
	var O, P, Q, R, S, T, l, U, V, W, r, X, e, s, t, n int32
	var Y, u, Z, aa, ab, o, ac, ad, v, ae, h, w, x, af, y, ag int32
	var z, ah, A, ai, p, aj, ak, i, B, C, al, am, an, ao, ap, aq int32
	var j, ar, as, at int32
	q = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	d = l1
	k = l2
	g = l3
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	l = q
f:
	U = m.G1
	V = m.G1
	if V != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = W + k*12
	X = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	e = r
	s = base.B2i32(X == 0)
h:
	if s != 0 {
		goto i
	}
	t = 1
j:
	n = 0
	Y = m.G1
	if base.B2i32(Y == n)|base.B2i32(l == n) != 0 {
		goto k
	}
	u = n
l:
	if u != 0 {
		goto m
	}
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	o = d
p:
	ac = m.G1
	ad = m.G1
	if ad != 0 {
		goto q
	}
	if o != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+112))
	h = v
	w = base.B2i32(v < ae)
r:
	if w != 0 {
		goto s
	}
	x = 1
t:
	if x != 0 {
		goto u
	}
	p = c
v:
	aj = m.G1
	if aj == 0 {
		goto w
	}
a:
	m.StepsLeft = b
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = I
	d = J
	k = K
	g = L
	goto d
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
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
	l = T
	goto f
g:
	e = k
	s = q
	goto h
i:
	t = U
	goto j
k:
	u = t
	goto l
m:
	m.StepsLeft = b - 1
	Fn3305(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		B = d
		C = 0
		goto b
	}
	goto n
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	o = base.B2i32(ab != 69)
	goto p
q:
	h = o
	w = e
	goto r
s:
	x = ac
	goto t
u:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	A = c
y:
	ai = m.G1
	if ai == 0 {
		goto z
	}
	p = A
	goto v
x:
	y = 0
	m.StepsLeft = b - 1
	ag = Fn2494(m, c, 88, g, y, y)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		B = h
		C = z
		goto b
	}
	A = ag
	goto y
z:
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = h + 1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+104))
	i = ak + h*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = 88
	goto a
}
func Fn3326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, v, w, x, y, z, c, A, B, C, D, d, e, f, p, E int32
	var F, G, H, I, J, K, q, L, N, g, k, r, l, h, O, s int32
	var P, Q, R, S, i, n, t, u, T, U, V, W, X, Y, j, Z int32
	var aa, ab int32
	o = 0
	v = m.G1
	if v == 2 {
		goto d
	}
	d = l0
	e = l3
	f = l4
	p = o
e:
	E = m.G1
	if E == 2 {
		goto f
	}
	q = o
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	h = p
i:
	O = m.G1
	s = 0
	if base.B2i32(O == s)|base.B2i32(q == s) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 16
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = A
	e = B
	f = C
	p = D
	goto e
n:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 16
	m.StepsLeft = b
	return
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = K
	goto g
h:
	N = m.G0
	g = N - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k&32 != 0 {
		l = 25195244
		goto b
	}
	if k&4 != 0 {
		l = 25189343
		goto b
	}
	if k&8 != 0 {
		goto o
	}
	r = 25197593
p:
	l = r
b:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	h = g
	goto i
o:
	r = 25195607
	goto p
j:
	m.StepsLeft = b - 1
	Fn2323(m, d, 25202734, h)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto n
	}
	goto k
l:
	if e != 0 {
		goto q
	}
r:
	if f == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	i = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if n&81920 != 0 {
		goto a
	}
	if n&3 == 0 {
		goto t
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u != 0 {
		i = u
		goto s
	}
a:
	m.G0 = h + 16
	goto m
q:
	R = 122
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(R)
	goto r
u:
	if n&1073741824 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = t
	goto a
t:
	t = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if 0 < t {
		goto u
	}
	goto c
	goto c
}
func Fn3349(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, f, c, h, W, y, z, A, r, o, s, B, C, D, t, g int32
	var d, i, X, E, F, G, u, p, v, H, I, Y, Z, J, K, w int32
	var L, N, O, P, j, k, e, Q, R, x, S, T, U, V, l, n int32
	q = 0
	if l0 == q {
		goto f
	}
	f = l0
	c = q
	h = q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch W - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto g
	default:
	case 76:
		goto h
	case 78, 137, 143:
		goto i
	case 82:
		goto j
	case 86:
		l = c
		n = h
		goto b
	case 119:
		goto k
	case 121, 133, 136:
		goto l
	case 122:
		goto m
	}
	l = c
	n = 1
b:
	m.StepsLeft = a
	return l | n
f:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return c | 7
h:
	m.StepsLeft = a
	return c | 6
k:
	m.StepsLeft = a
	return c | 4
j:
	m.StepsLeft = a
	return c | 2
i:
	V = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if V != 0 {
		f = V
		goto d
	}
	l = c
	n = h
	goto b
m:
	r = *(*int32)(unsafe.Add(b, uint32(f)+20))
	o = *(*int32)(unsafe.Add(b, uint32(r)))
	if 2 <= o {
		goto n
	}
	x = h
o:
	if o&1 == 0 {
		l = c
		n = x
		goto b
	}
	S = c | x
	T = 0
	U = *(*int32)(unsafe.Add(b, uint32(r+o<<4-8)))
	if U != 0 {
		f = U
		c = S
		h = T
		goto d
	}
	l = S
	n = T
	goto b
g:
	m.StepsLeft = a - 1
	y = Fn3191(m, f)
	b = m.M
	a = m.StepsLeft
	if y == 66 {
		goto p
	}
	z = 7
q:
	if 66 < y {
		goto r
	}
	A = z
s:
	m.StepsLeft = a
	return A | c
p:
	z = 6
	goto q
r:
	A = 5
	goto s
n:
	s = r + 24
	B = h
	C = 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(s)))
	t = 0
	if D == t {
		goto u
	}
	g = D
	d = t
	i = t
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch X - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto v
	default:
	case 76:
		goto w
	case 78, 137, 143:
		goto x
	case 82:
		goto y
	case 86:
		j = d
		k = i
		goto c
	case 119:
		goto z
	case 121, 133, 136:
		goto A
	case 122:
		goto B
	}
	j = d
	k = 1
c:
	e = j | k
a:
	Q = e | B
	R = C + 2
	if R < o {
		s = s + 32
		B = Q
		C = R
		goto t
	}
	x = Q
	goto o
u:
	e = 0
	goto a
A:
	e = d | 7
	goto a
w:
	e = d | 6
	goto a
z:
	e = d | 4
	goto a
y:
	e = d | 2
	goto a
x:
	P = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if P != 0 {
		g = P
		goto e
	}
	j = d
	k = i
	goto c
B:
	u = *(*int32)(unsafe.Add(b, uint32(g)+20))
	p = *(*int32)(unsafe.Add(b, uint32(u)))
	if 2 <= p {
		goto C
	}
	w = i
D:
	if p&1 == 0 {
		j = d
		k = w
		goto c
	}
	L = d | w
	N = 0
	O = *(*int32)(unsafe.Add(b, uint32(u+p<<4-8)))
	if O != 0 {
		g = O
		d = L
		i = N
		goto e
	}
	j = L
	k = N
	goto c
v:
	m.StepsLeft = a - 1
	E = Fn3191(m, g)
	b = m.M
	a = m.StepsLeft
	if E == 66 {
		goto E
	}
	F = 7
F:
	if 66 < E {
		goto G
	}
	G = F
H:
	e = G | d
	goto a
E:
	F = 6
	goto F
G:
	G = 5
	goto H
C:
	v = u + 24
	H = i
	I = 1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(v)))
	m.StepsLeft = a - 1
	Z = Fn3349(m, Y)
	b = m.M
	a = m.StepsLeft
	J = Z | H
	K = I + 2
	if K < p {
		v = v + 32
		H = J
		I = K
		goto I
	}
	w = J
	goto D
}
func Fn3520(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var t, b, i, j, k, l, n, o, p, q, r int32
	var s int64
	var c, d, u, v, w, x, y, e, f, z, A, B, C, D, g, h float64
	var E, F, G, H, I float64
	t = m.G0
	b = t - 32
	if uint64(l1-4503599627370496) <= 18437736874454810624 {
		s = base.I64_rem_s(l1, int64(16384))
		c = base.F64_convert_i64_s(l1 - s)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
		d = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(d, c)
		i = base.F64_gt(base.F64_abs(d), base.F64_abs(c))
		if i != 0 {
			j = b + 16
		} else {
			j = b + 24
		}
		u = *(*float64)(unsafe.Add(a, uint32(j)))
		v = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if i != 0 {
			k = b + 24
		} else {
			k = b + 16
		}
		w = *(*float64)(unsafe.Add(a, uint32(k)))
		x = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(v, base.F64_add(w, base.F64_sub(u, x)))
		y = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = y
		e = base.F64_convert_i64_s(s)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
		f = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = f
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(f, e)
		l = base.F64_gt(base.F64_abs(f), base.F64_abs(e))
		if l != 0 {
			n = b + 16
		} else {
			n = b + 24
		}
		z = *(*float64)(unsafe.Add(a, uint32(n)))
		A = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if l != 0 {
			o = b + 24
		} else {
			o = b + 16
		}
		B = *(*float64)(unsafe.Add(a, uint32(o)))
		C = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(A, base.F64_add(B, base.F64_sub(z, C)))
		D = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = D
		return
	}
	g = base.F64_convert_i64_s(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(h, g)
	p = base.F64_gt(base.F64_abs(h), base.F64_abs(g))
	if p != 0 {
		q = b + 16
	} else {
		q = b + 24
	}
	E = *(*float64)(unsafe.Add(a, uint32(q)))
	F = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		r = b + 24
	} else {
		r = b + 16
	}
	G = *(*float64)(unsafe.Add(a, uint32(r)))
	H = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(F, base.F64_add(G, base.F64_sub(E, H)))
	I = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	return
}
func Fn3646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, B, C, D, E, F, e, G, H, I, J, f, d, j, u, K int32
	var L, N, O, P, Q, R, v, S, c, T, k, U, V, g, W, X int32
	var Y, l, n, w, Z, x, aa, y, o, p, q, ab, z, ac, ad, r int32
	var s, h, ae, A, af, ag, ah, ai, aj, ak, al, i, am, an, ao int32
	t = 0
	B = m.G1
	if B == 2 {
		goto a
	}
	f = l0
	d = l1
	j = l2
	u = t
b:
	K = m.G1
	if K == 2 {
		goto c
	}
	v = t
d:
	S = m.G1
	if S != 0 {
		goto e
	}
	c = d - 8
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	o = f
	p = d
	q = j
h:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(v == z) != 0 {
		goto i
	}
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
	r = o
	s = p
	h = q
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
a:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = G
	d = H
	j = I
	u = J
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
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	m.StepsLeft = b
	return
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	v = R
	goto d
e:
	c = u
	goto f
g:
	if j == 0 {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+56))
	X = *(*int32)(unsafe.Add(a, uint32(d-4)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+52))
	l = W + X&(Y-1)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	w = n + 16
	Z = base.B2i32(n != c)
	if n != c {
		l = w
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	aa = *(*int32)(unsafe.Add(a, uint32(g)+48))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = y
	o = y
	p = x
	q = Z
	goto h
p:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(U) <= uint32(V) {
		r = f
		s = d
		h = k
		goto l
	}
	goto q
i:
	m.StepsLeft = b - 1
	Fn3647(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto o
	}
	goto j
k:
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = h + 20
	A = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = A
	af = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = af + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = c
	goto n
}
func Fn3705(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, i, B, C, j, f, D, E, F, G, H, I int32
	var J, p, K, c, g, L, N, q, e, O, P, Q, R, S, h, k int32
	var T, r, s, U, V, t, W, X, Y, Z, aa, ab, ac, l, ad, ae int32
	var af int32
	var ag, u, ah, v, ai, d, n int64
	var o float64
	_ = R
	w = m.G1
	if w == 2 {
		goto b
	}
	j = l0
	f = l1
	u = 0
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	p = 0
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	h = j
	k = f
	n = u
g:
	T = m.G1
	r = 0
	if base.B2i32(T == r)|base.B2i32(p == r) != 0 {
		goto h
	}
	t = h
i:
	W = m.G1
	if W == 0 {
		goto j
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
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int64)(unsafe.Add(a, uint32(i)+8))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = B
	f = C
	u = ag
	goto c
k:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = s
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = n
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
	p = J
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(g))%64)&1347440720 == 0 {
		goto l
	}
	if g&36 != 0 {
		goto m
	}
	if g&8 != 0 {
		goto n
	}
	v = 0
	if g&18 == 0 {
		d = v
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 0 {
		d = v
		goto a
	}
	N = m.G0
	q = 16
	e = N - q
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	m.StepsLeft = b - 1
	R = Fn2472(m, O, e+8, P, Q)
	a = m.M
	b = m.StepsLeft
	ai = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + q
	d = ai
a:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h = S
	k = f + 8
	n = d
	goto g
l:
	m.StepsLeft = b
	return 0
m:
	ah = *(*int64)(unsafe.Add(a, uint32(c)))
	d = ah
	goto a
n:
	o = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(o, float64(-9.223372036854775e+18)) != 0 {
		goto o
	}
	if base.F64_gt(o, float64(9.223372036854775e+18)) != 0 {
		goto p
	}
	d = base.I64_trunc_sat_f64_s(o)
	goto a
o:
	d = int64(-9223372036854775807 - 1)
	goto a
p:
	d = 9223372036854775807
	goto a
h:
	s = 0
	m.StepsLeft = b - 1
	U = Fn3721(m, h, n, k, s)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto k
	}
	t = U
	goto i
j:
	m.StepsLeft = b
	return t
}
func Fn3740(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, c, h, o, t, u, d, i, p, v, w, e, j, q, x, y int32
	var f, k, r, z, A, g, l, s, B, C int32
	n = 0
	if l0 == n {
		goto c
	}
	c = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[19]))))
	if h == o {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[20]))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[20]))))
	if t == u {
		goto b
	}
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0+d))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[21]))))
	if i != p {
		goto g
	}
	if i == 0 {
		goto a
	}
h:
	d = d + 1
	goto f
c:
	m.StepsLeft = a
	return 0
b:
	c = c + 1
	goto d
a:
	m.StepsLeft = a
	return 1
e:
	if h == 0 {
		goto a
	}
	goto b
i:
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0+e))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[22]))))
	if j == q {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[20]))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[20]))))
	if x != y {
		goto l
	}
m:
	e = e + 1
	goto j
g:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[20]))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[20]))))
	if v == w {
		goto h
	}
	goto i
l:
	f = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[23]))))
	if k == r {
		goto o
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[20]))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[20]))))
	if z != A {
		goto p
	}
q:
	f = f + 1
	goto n
k:
	if j == 0 {
		goto a
	}
	goto m
p:
	g = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0+g))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[24]))))
	if l != s {
		goto s
	}
	if l == 0 {
		goto a
	}
t:
	g = g + 1
	goto r
o:
	if k == 0 {
		goto a
	}
	goto q
s:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[20]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[20]))))
	if B == C {
		goto t
	}
	m.StepsLeft = a
	return 0
}
func Fn3744(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, z, A, B, C, i, D, E, F, c, q, r, G, H, I int32
	var J, K, L, N, d, O, P, s, Q, R, e, j, S, t, T, U int32
	var V, f, W, X, g, Y, Z, u, aa, k, ab, ac, ad, ae, af, v int32
	var w, x, ag, ah, l, ai, aj, n, o, ak, al, am, an, ao, ap, p int32
	var aq, ar, as int32
	_, _ = ac, ae
	h = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	c = l0
	q = h
	r = h
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	d = h
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	e = q
	j = r
h:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(d == t) != 0 {
		goto i
	}
j:
	U = m.G1
	if U == 0 {
		goto k
	}
	f = e
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	g = f
n:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	k = g
p:
	ab = m.G1
	if ab == 0 {
		goto q
	}
	w = k
r:
	x = w
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
	l = x
u:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
a:
	m.StepsLeft = b
	return
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = D
	q = F
	r = E
	goto d
b:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = o
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 12
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto f
g:
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		goto w
	}
	s = 8
x:
	Q = *(*int32)(unsafe.Add(a, uint32(s+c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = R
	j = Q
	goto h
w:
	s = 24
	goto x
i:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		n = e
		o = 0
		goto b
	}
	goto j
k:
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	f = base.B2i32(V == 0)
	goto l
m:
	if f != 0 {
		x = f
		goto s
	}
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	g = X
	goto n
o:
	m.StepsLeft = b - 1
	Z = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	u = 1
	aa = m.G1
	if aa == u {
		n = g
		o = u
		goto b
	}
	k = Z
	goto p
q:
	ac = 28480744
	ad = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ad - k
	ae = 28480780
	af = *(*int32)(unsafe.Add(a, _consts[17]))
	v = af - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = v
	w = v
	goto r
t:
	ah = *(*int32)(unsafe.Add(a, _consts[14]))
	l = ah
	goto u
v:
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		n = l
		o = 2
		goto b
	}
	goto a
	goto a
}
func Fn3791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, h, X, c, Y, Z, aa, v, w, x, k, y, ab, z, l, ac int32
	var ad, ae, b, A, n, B, C, D, d, o, E, F, G, p, H, f int32
	var I, i, J, q, K, L, r, j, N, O, P, Q, R, S, af, T int32
	var e, ag, s, t, u, U, V, ah, g int32
	W = m.G0
	h = W - 16
	m.G0 = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if X == 0 {
		goto e
	}
f:
	m.G0 = h + 16
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	if Z == 1 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	b = ae + c
	A = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	n = A & 255
	if 0 <= A {
		goto h
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	C = B & 255
	if 0 <= B {
		goto i
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= D {
		goto j
	}
	d = h + 8
	o = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= o {
		goto k
	}
	E = 255
	F = o & E
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	p = G & E
	if 0 <= G {
		goto l
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	f = (H&127 | F<<14) & 2080895
	if 0 <= H {
		goto m
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	i = (p<<14 | I&127) & 2080895
	if 0 <= I {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	q = J | f<<14
	K = base.I32_extend8_s(J)
	if 0 <= K {
		goto o
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	r = L&255 | i<<14
	j = i | f<<7
	if 0 <= L {
		goto p
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	O = N&255 | q<<14
	if 0 <= N {
		goto q
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	R = Q&255 | r<<14
	S = O & 2080895
	if 0 <= Q {
		goto r
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	T = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(R<<8&532709120|(af|S<<(uint(T)%32))) | base.I64_extend_i32_u(int32(uint32(K)>>3)&T|j<<4)<<32
	e = 9
a:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = e
	t = ag & 2147483647
c:
	u = t
	U = s + c
s:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(u) >> (uint(V) % 32))
	ah = u & V
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(ah)
	g = U
b:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(g)
	goto f
g:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if v < x {
		goto t
	}
	k = x
u:
	if k <= c {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y+c))))
	if ab != 0 {
		goto w
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(z)
	l = c + z
	if k <= l {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+y))))
	if ac != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	g = c + 2
	goto b
t:
	k = v
	goto u
v:
	g = c
	goto b
w:
	g = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	g = l
	goto b
h:
	u = n
	U = c + 1
	goto s
i:
	s = 2
	t = n<<7&16256 | C
	goto c
j:
	s = 3
	t = C<<7&16256 | n<<14&2080768 | D
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(o) & 255
	e = 1
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(F<<7&16256 | p)
	e = 2
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(f | p<<7&16256)
	e = 3
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(i | f<<7)
	e = 4
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(q|i<<7) | base.I64_extend_i32_u(int32(uint32(f)>>18))<<32
	e = 5
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(r|q<<7&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	e = 6
	goto a
q:
	P = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(O&-266354561|r<<(uint(P)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>11))<<32
	e = P
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(R&-266354561|S<<7) | base.I64_extend_i32_u(int32(uint32(j)>>4))<<32
	e = 8
	goto a
}
func Fn3905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var u, j, v, k, e, f, D, l, n, o, p, E, w, x, F, b int32
	var y, q, z, r, g, h, G, d, s, t, H, A, I, B, C, i int32
	_, _ = D, G
	if l0 <= 127 {
		goto c
	}
	if uint32(l0) <= 65535 {
		goto d
	}
	B = 40
	if uint32(l0-66560) < uint32(B) {
		goto e
	}
	C = l0
f:
	i = C
a:
	m.StepsLeft = a
	return i
c:
	if uint32(l0-65) < 26 {
		goto g
	}
	u = l0
h:
	m.StepsLeft = a
	return u
g:
	u = l0 | 32
	goto h
d:
	j = 0
	v = -1
	k = 162
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(uint32(j+k) >> 1)
	f = int32(*(*uint16)(unsafe.Add(c, uint32(e<<2)+uint32(_consts[25]))))
	D = base.B2i32(uint32(l0) < uint32(f))
	if uint32(l0) < uint32(f) {
		goto j
	}
	l = e
k:
	if uint32(l0) < uint32(f) {
		goto l
	}
	n = k
m:
	if uint32(l0) < uint32(f) {
		goto n
	}
	o = e + 1
o:
	if o <= n {
		j = o
		v = l
		k = n
		goto i
	}
	p = l << 2
	E = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[26]))))
	w = int32(*(*uint16)(unsafe.Add(c, uint32(p)+uint32(_consts[25]))))
	if uint32(E+w) <= uint32(l0) {
		b = l0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[27]))))
	if x&(l0^w)&1 != 0 {
		b = l0
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(c, uint32(x&254)+uint32(_consts[28]))))
	b = (F + l0) & 65535
b:
	if l1 == 0 {
		i = b
		goto a
	}
	y = 0
	q = 125
	z = y
	r = y
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = base.I32_div_s(q+r, int32(2))
	h = int32(*(*uint16)(unsafe.Add(c, uint32(g<<1)+uint32(_consts[29]))))
	G = base.B2i32(uint32(b<<3|7) < uint32(h))
	if uint32(b<<3|7) < uint32(h) {
		goto q
	}
	d = g
r:
	if uint32(b<<3|7) < uint32(h) {
		goto s
	}
	s = q
t:
	if uint32(b<<3|7) < uint32(h) {
		goto u
	}
	t = g + 1
v:
	if t <= s {
		q = s
		z = d
		r = t
		goto p
	}
	if l1 != 2 {
		goto w
	}
x:
	A = int32(*(*uint16)(unsafe.Add(c, uint32(d<<1)+uint32(_consts[29]))))
	if uint32(int32(uint32(A)>>3)+A&7) < uint32(b) {
		i = b
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(c, uint32(d)+uint32(_consts[30]))))
	m.StepsLeft = a
	return I & 127
j:
	l = v
	goto k
l:
	n = e - 1
	goto m
n:
	o = j
	goto o
q:
	d = z
	goto r
s:
	s = g - 1
	goto t
u:
	t = r
	goto v
w:
	H = int32(*(*int8)(unsafe.Add(c, uint32(d)+uint32(_consts[30]))))
	if H < 0 {
		i = b
		goto a
	}
	goto x
e:
	C = l0 + B
	goto f
}
func Fn3911(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, C, D, E, F, k, G, H, I, c, t, u, J, K, L int32
	var N, O, P, Q, d, R, v, e, f, S, T, g, U, w, V, l int32
	var W, X, h, Y, Z, i, aa, ab, x, ac, n, ad, ae, af, ag, ah int32
	var y, z, A, ai, aj, o, ak, al, p, q, r, am, an, ao, ap, aq int32
	var ar, s, as, at, au int32
	_, _ = ae, ag
	j = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	t = j
	u = j
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	d = j
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	e = t
	f = u
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	g = f
j:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(d == w) != 0 {
		goto k
	}
l:
	l = g
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	h = e
o:
	Y = m.G1
	if Y == 0 {
		goto p
	}
	i = h
q:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	n = i
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
	z = n
u:
	A = z
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
	o = A
x:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
a:
	m.StepsLeft = b
	return
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = G
	t = I
	u = H
	goto d
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = r
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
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
	d = Q
	goto f
g:
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = v
	f = base.B2i32(v == 0)
	goto h
i:
	if f != 0 {
		l = f
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = T
	goto j
k:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		p = e
		q = g
		r = 0
		goto b
	}
	goto l
n:
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	h = base.B2i32(X == 0)
	goto o
p:
	if h != 0 {
		A = h
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	i = Z
	goto q
r:
	m.StepsLeft = b - 1
	ab = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		p = i
		q = l
		r = x
		goto b
	}
	n = ab
	goto s
t:
	ae = 28480744
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = af - n
	ag = 28480780
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	y = ah - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = y
	z = y
	goto u
w:
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	o = aj
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		p = o
		q = l
		r = 2
		goto b
	}
	goto a
	goto a
}
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, X, Y, Z, aa, ab, j, ac, ad, ae, af, c, e, d, D, ag int32
	var ah, ai, aj, ak, al, am, k, an, ao, E, f, ap, F, G, H, I int32
	var q, l, aq, J, ar, as, g, at, au, K, r, L, av, aw, n, ax int32
	var N, ay, az, aA, aB, aC, h, aD, aE, aF, aG, aH, s, t, u, v int32
	var O, aI, aJ, aK, aL, aM, aN, aO, P, aP, aQ, Q, w, x, R, aR int32
	var aS, aT, S, aU, y, aV, T, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var i, a5, a6, a7, U, a8, a9, z, V, ba, bb, bc, W, bd, A, B int32
	var C, be, bf, bg, bh, bi, bj, o, bk, bl, bm int32
	_ = aW
	p = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	c = l0
	e = l1
	d = l2
	D = p
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	k = p
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	E = p
	f = D
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	l = f
k:
	aq = m.G1
	J = 0
	if base.B2i32(aq == J)|base.B2i32(k == J) != 0 {
		goto l
	}
	g = d
m:
	at = m.G1
	if at == 0 {
		goto n
	}
	n = l
o:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	z = g
	V = n
s:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
	W = c
u:
	bd = m.G1
	if bd == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = ac
	e = ad
	d = ae
	D = af
	goto e
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = C
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	m.StepsLeft = b
	return 0
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	k = am
	goto g
h:
	ao = *(*int32)(unsafe.Add(a, _consts[31]))
	E = base.B2i32(ao != d)
	f = 0
	goto i
j:
	if E != 0 {
		z = d
		V = f
		goto s
	}
	if c <= 0 {
		q = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F&1 == 0 {
		q = f
		goto b
	}
	G = F >> 1
	H = 0
	if H < G {
		goto w
	}
	I = H
x:
	q = I
b:
	l = q
	goto k
w:
	I = G
	goto x
l:
	m.StepsLeft = b - 1
	ar = Fn3976(m, d, l)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		A = d
		B = l
		C = 0
		goto a
	}
	g = ar
	goto m
n:
	au = m.G0
	K = 16
	r = au - K
	m.G0 = r
	m.StepsLeft = b - 1
	L = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	av = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	aw = Fn10792(m, av)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + K
	n = base.B2i32(aw != 0)
	goto o
p:
	N = 0
	ay = m.G1
	if ay == 2 {
		goto y
	}
	s = g
	t = c
	u = e
	v = n
	O = N
z:
	aI = m.G1
	if aI == 2 {
		goto A
	}
	P = N
B:
	aP = m.G1
	if aP == 0 {
		goto C
	}
	y = O
D:
	aV = m.G1
	T = 0
	if base.B2i32(aV == T)|base.B2i32(P == T) != 0 {
		goto E
	}
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
c:
	U = 1
	a8 = m.G1
	if a8 == U {
		A = g
		B = n
		C = U
		goto a
	}
	goto q
y:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = aD
	t = aE
	u = aF
	v = aG
	O = aH
	goto z
H:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
	goto c
A:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	P = aO
	goto B
C:
	aQ = m.G0
	Q = 16
	w = aQ - Q
	m.G0 = w
	m.StepsLeft = b - 1
	x = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	R = x + 8
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	aS = Fn10793(m, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x+80))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(aT+Q)))
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aU | 2048
	y = w
	goto D
E:
	m.StepsLeft = b - 1
	aW = Fn11034(m, s, 3281, t, u, v)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto H
	}
	goto F
G:
	m.G0 = y + 16
	goto c
r:
	m.StepsLeft = b
	return g
t:
	m.StepsLeft = b - 1
	bb = Fn7623(m, c, e, z)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		A = z
		B = V
		C = 2
		goto a
	}
	W = bb
	goto u
v:
	m.StepsLeft = b
	return W
}
func Fn4070(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, T, U, V, W, X, l, Y, Z, aa, d, b, x, ab, ac, ad int32
	var ae, af, ag, ah, y, ai, n, z, aj, f, o, A, B, ak, C, D int32
	var al, E, F, am, G, an, H, p, ao, I, J, ap, aq, ar, as, at int32
	var g, au, av, aw, ax, ay, i, q, j, r, s, az, aA, aB, aC, aD int32
	var aE, aF, t, aG, K, aH, aI, u, aJ, aK, v, aL, aM, L, aN, N int32
	var aO, O, P, Q, aP, aQ, aR, aS, aT, aU, h, aV, aW, aX, R, aY int32
	var S, e, aZ, a0, a1, a2, a3, a4, a5, w, a6, a7, a8 int32
	k = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	d = l0
	b = l1
	x = k
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	y = k
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	n = x
	z = k
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	p = n
k:
	ao = m.G1
	I = 0
	if base.B2i32(ao == I)|base.B2i32(y == I) != 0 {
		goto l
	}
	S = p
m:
	e = S
a:
	aZ = m.G1
	if aZ == 0 {
		goto n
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
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = Y
	b = aa
	x = Z
	goto e
o:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	m.StepsLeft = c
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	y = ah
	goto g
h:
	n = 6
	z = base.B2i32(d == b)
	goto i
j:
	if z != 0 {
		e = n
		goto a
	}
	f = 0
	if b == f {
		e = f
		goto a
	}
	if b&3 != 0 {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&31 != 7 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = A & 8192
	if B != 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	C = ak
q:
	D = o & 8192
	if D != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = al
s:
	if E != C {
		e = f
		goto a
	}
	F = 6
	if B != 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+20)))
	G = am
u:
	if D != 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+20)))
	H = an
w:
	if G == H {
		e = F
		goto a
	}
	p = F
	goto k
p:
	C = int32(uint32(A)>>15) & 127
	goto q
r:
	E = int32(uint32(o)>>15) & 127
	goto s
t:
	G = d + 12
	goto u
v:
	H = b + 12
	goto w
l:
	J = 0
	ap = m.G1
	if ap == 2 {
		goto x
	}
	i = 2026
	q = d
	j = b
	r = b
	s = J
y:
	az = m.G1
	if az == 2 {
		goto z
	}
	t = J
A:
	aG = m.G1
	K = 0
	if base.B2i32(aG == K)|base.B2i32(t == K) != 0 {
		goto B
	}
	u = j
C:
	aJ = m.G1
	if aJ == 0 {
		goto D
	}
	v = s
E:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(t == 1) != 0 {
		goto F
	}
	N = i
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
		goto o
	}
	S = R
	goto m
x:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = au
	q = ay
	j = av
	r = aw
	s = ax
	goto y
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
	R = 0
	goto b
z:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	t = aF
	goto A
B:
	m.StepsLeft = c - 1
	aH = Fn5663(m, j)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		O = j
		P = s
		Q = 0
		goto c
	}
	u = aH
	goto C
D:
	m.StepsLeft = c - 1
	aK = Fn5269(m)
	a = m.M
	c = m.StepsLeft
	v = aK
	goto E
F:
	m.StepsLeft = c - 1
	aM = Fn10218(m, i, q, u, r, 0, v)
	a = m.M
	c = m.StepsLeft
	L = 1
	aN = m.G1
	if aN == L {
		O = u
		P = v
		Q = L
		goto c
	}
	N = aM
	goto G
H:
	R = N
	goto b
n:
	m.StepsLeft = c
	return e
}
func Fn4169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, C, D, E, F, G, e, H, I, J, K, s, b, k, t, L int32
	var N, O, P, Q, R, S, u, T, l, U, n, o, f, v, w, V int32
	var g, W, x, X, Y, y, Z, aa, z, p, h, ab, q, A, ac, r int32
	var ad, B, ae, i, af, ag, ah, ai, aj, ak, j, al, am, an int32
	d = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	s = l0
	b = l1
	k = l2
	t = d
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	u = d
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	o = s
	f = t
	v = d
	w = d
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	g = o
i:
	W = m.G1
	x = 0
	if base.B2i32(W == x)|base.B2i32(u == x) != 0 {
		goto j
	}
	y = f
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
	z = g
m:
	p = z
	h = y
n:
	ab = m.G1
	if ab == 0 {
		goto o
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
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = H
	b = I
	k = J
	t = K
	goto c
p:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
	m.StepsLeft = c
	return 0
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	u = S
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l&8192 != 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+12)))
	n = U
r:
	o = l
	f = 0
	v = base.B2i32(n < 2)
	w = n
	goto g
q:
	n = int32(uint32(l)>>15) & 127
	goto r
h:
	if v != 0 {
		p = o
		h = f
		goto n
	}
	g = w - 1
	goto i
j:
	m.StepsLeft = c - 1
	X = Fn8521(m, k, g)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto p
	}
	y = X
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	z = aa
	goto m
o:
	q = 2
	A = p & 8192
	if A != 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+12)))
	r = ac
t:
	if r == 0 {
		i = q
		goto a
	}
	if h < 0 {
		i = q
		goto a
	}
	if r <= h {
		i = q
		goto a
	}
	if A != 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+20)))
	B = ad
v:
	ae = *(*int32)(unsafe.Add(a, uint32(B+h<<2)))
	i = ae
a:
	m.StepsLeft = c
	return i
s:
	r = int32(uint32(p)>>15) & 127
	goto t
u:
	B = b + 12
	goto v
}
func Fn4230(m *base.Module, l0 int64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, v, w, x, y, z, g, A, j, B, C, D, E, F, G, H int32
	var k, I, l, J, f, K, n, o, L, N, b, O, p, q, r, P int32
	var s, Q, R, S, T, U, V, W, h, X, Y, Z int32
	var aa, ab, e, t, u, c int64
	i = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	e = l0
	j = i
	t = 0
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	k = i
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	f = j
	c = t
f:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(k == n) != 0 {
		goto g
	}
	b = f
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 20
	z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	ab = *(*int64)(unsafe.Add(a, uint32(g)+12))
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = aa
	j = A
	t = ab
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
	*(*int64)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = c
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = d
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	k = H
	goto d
e:
	if !(uint64(e+1073741824) <= 2147483647) {
		u = e >> 63
		J = *(*int32)(unsafe.Add(a, _consts[8]))
		f = J
		c = u ^ e - u
		goto f
	}
	l = 1
	m.StepsLeft = d
	return base.I32_wrap_i64(e)<<(uint(l)%32) | l
g:
	o = 1
	m.StepsLeft = d - 1
	L = Fn4186(m, f, 2, o)
	a = m.M
	d = m.StepsLeft
	N = m.G1
	if N == o {
		goto j
	}
	b = L
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&16384 != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(P))) = c
	if 4294967296 <= uint64(c) {
		goto l
	}
	s = base.B2i32(base.I32_wrap_i64(c) != 0)
m:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
n:
	if e < 0 {
		goto o
	}
p:
	m.StepsLeft = d
	return b
k:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = c
	if base.I32_wrap_i64(c) != 0 {
		goto q
	}
	q = 0
r:
	if 4294967296 <= uint64(c) {
		goto s
	}
	r = q
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = p&-16744449 | r
	goto n
q:
	q = 32768
	goto r
s:
	r = 65536
	goto t
l:
	s = 2
	goto m
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q & -8193
	goto p
}
func Fn4257(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, P, Q, R, S, T, U, V, r, W, X, Y, Z, aa, ab, ac int32
	var s, ad, c, e, g, t, ae, u, v, af, w, ag, x, h, ah, y int32
	var z, A, i, j, B, ai, aj, C, k, D, E, F, d, l, ak, G int32
	var H, al, am, an, ao, ap, I, aq, ar, n, J, as, at, au, av, aw int32
	var ax, ay, K, az, aA, f, aB, o, p, aC, L, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, N, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, O, aV int32
	var aW, aX, aY, aZ int32
	q = 0
	P = m.G1
	if P == 2 {
		goto b
	}
	r = q
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	s = q
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	l = r
g:
	ak = m.G1
	G = 0
	if base.B2i32(ak == G)|base.B2i32(s == G) != 0 {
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
b:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	r = V
	goto c
k:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + O
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = l
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + O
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
	s = ac
	goto e
f:
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	if l1&3 != 0 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e&31 != 10 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if (e^g)&8192 != 0 {
		d = c
		goto a
	}
	t = g & 16384
	if t == 0 {
		goto l
	}
	u = int32(uint32(g)>>15) & 511
m:
	v = e & 16384
	if v == 0 {
		goto n
	}
	w = int32(uint32(e)>>15) & 511
o:
	if u != w {
		d = c
		goto a
	}
	if t != 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	x = ag
q:
	if v != 0 {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if 1073741824 <= uint32(h) {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	y = h
	z = ah
t:
	A = y << 2
	if A != 0 {
		goto u
	}
v:
	E = 0
w:
	if E != 0 {
		goto x
	}
	F = 6
y:
	d = F
a:
	m.StepsLeft = b
	return d
s:
	l = h
	goto g
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = ae
	goto m
n:
	af = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	w = af
	goto o
p:
	x = l0 + 12
	goto q
r:
	y = int32(uint32(e)>>15) & 511
	z = l1 + 12
	goto t
u:
	i = x
	j = z
	B = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = ai - aj
	if C != 0 {
		E = C
		goto w
	}
	k = 1
	D = B - k
	if D != 0 {
		i = i + k
		j = j + k
		B = D
		goto z
	}
	goto v
x:
	F = 0
	goto y
h:
	H = 0
	al = m.G1
	if al == 2 {
		goto A
	}
	n = 4
	J = H
B:
	as = m.G1
	if as == 2 {
		goto C
	}
	K = H
D:
	az = m.G1
	if az == 0 {
		goto E
	}
	o = n
	p = J
F:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(K == L) != 0 {
		goto G
	}
H:
	aE = m.G1
	if aE == 0 {
		goto I
	}
J:
	aO = m.G1
	if aO == 1 {
		goto k
	}
	goto i
A:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = aq
	J = ar
	goto B
K:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(N))) = o
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = p
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	goto J
C:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	K = ay
	goto D
E:
	aA = m.G0
	f = aA - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	aB = *(*int32)(unsafe.Add(a, _consts[32]))
	o = aB
	p = f
	goto F
G:
	m.StepsLeft = b - 1
	Fn5048(m, o, 25349984, p)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto K
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4490(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ac, ad, ae, af, ag, D, ah, ai, u, E, aj, ak, al, am, an int32
	var ao, ap, F, aq, c, G, ar, as, at, e, l, H, au, f, I, av int32
	var aw, v, w, ax, J, n, ay, az, aA, aB, aC, h, aD, aE, aF, aG int32
	var aH, g, o, K, L, N, aI, aJ, aK, aL, aM, aN, aO, x, aP, aQ int32
	var d, O, i, p, q, aR, P, aS, aT, j, aU, y, aV, z, r, aW int32
	var aX, Q, s, R, aY, A, aZ, a0, B, a1, S, T, U, a2, V, W int32
	var X, a3, a4, a5, a6, a7, a8, k, a9, ba, bb, Y, bc, Z, bd, aa int32
	var C, be, bf, bg, bh, bi, bj, bk, ab, bl, bm, bn int32
	var bo float64
	t = 0
	ac = m.G1
	if ac == 2 {
		goto h
	}
	u = l0
	E = t
i:
	aj = m.G1
	if aj == 2 {
		goto j
	}
	F = t
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	e = u
	l = E
	H = t
m:
	au = m.G1
	if au == 0 {
		goto n
	}
	w = l
o:
	ax = m.G1
	J = 0
	if base.B2i32(ax == J)|base.B2i32(F == J) != 0 {
		goto p
	}
	Z = e
q:
	bd = m.G1
	if bd != 0 {
		goto r
	}
	aa = base.B2i32(Z != 0)
s:
	C = aa
b:
	be = m.G1
	if be == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+4))
	u = ah
	E = ai
	goto i
u:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = w
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	m.StepsLeft = b
	return 0
j:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	F = ap
	goto k
l:
	c = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if c&1 != 0 {
		goto c
	}
	G = c & 2
	if c == 0 {
		goto d
	}
	if G != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ar&31 - 4 {
	case 0:
		goto v
	default:
	case 6:
		goto c
	case 11:
		goto w
	}
d:
	at = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	e = c
	l = at & 32
	H = G
	goto m
w:
	as = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b
	return base.B2i32(as == 1)
v:
	bo = *(*float64)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b
	return base.F64_eq(bo, float64(0))
c:
	m.StepsLeft = b
	return base.B2i32(c == 1)
n:
	if l != 0 {
		v = l
		goto e
	}
	f = 0
	if base.B2i32(H == f) == base.B2i32(e == f) {
		C = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	av = *(*int32)(unsafe.Add(a, _consts[35]))
	if I == av {
		v = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, _consts[36]))
	if aw == I {
		C = f
		goto b
	}
	v = f
e:
	w = v
	goto o
p:
	n = 0
	ay = m.G1
	if ay == 2 {
		goto x
	}
	g = e
	o = 1
	K = n
	L = n
	N = n
y:
	aI = m.G1
	if aI == 2 {
		goto z
	}
	x = n
A:
	aP = m.G1
	if aP == 0 {
		goto B
	}
	i = K
	p = L
	q = N
C:
	aR = m.G1
	P = 0
	if base.B2i32(aR == P)|base.B2i32(x == P) != 0 {
		goto D
	}
	j = p
E:
	aU = m.G1
	if aU != 0 {
		goto F
	}
	y = base.B2i32(j == 0)
G:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	R = j
I:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(x == 1) != 0 {
		goto J
	}
	B = g
K:
	a1 = m.G1
	if a1 != 0 {
		goto L
	}
	if B&-3 != 0 {
		goto M
	}
	S = 0
N:
	T = S
O:
	U = T
P:
	a2 = m.G1
	if a2 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = m.G1
	if bc == 1 {
		goto u
	}
	Z = Y
	goto q
x:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = aD
	o = aH
	K = aE
	L = aF
	N = aG
	goto y
g:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = X
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = W
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	Y = 0
	goto f
z:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = aO
	goto A
B:
	aQ = m.G0
	d = aQ - 32
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 303130
	i = d
	p = O
	q = d + 8
	goto C
D:
	m.StepsLeft = b - 1
	aS = Fn10845(m, p, g, 140, q)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		V = p
		W = q
		X = 0
		goto g
	}
	j = aS
	goto E
F:
	y = q
	goto G
H:
	if y != 0 {
		s = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if z == 0 {
		s = z
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aW&15 != 1 {
		s = r
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aX != 3689 {
		s = r
		goto a
	}
	if g == o {
		goto R
	}
	Q = 0
S:
	U = Q
	goto P
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	R = s
	goto I
R:
	Q = 6
	goto S
J:
	A = 1
	m.StepsLeft = b - 1
	aZ = Fn10846(m, g, 140, A, i)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == A {
		V = R
		W = y
		X = A
		goto g
	}
	B = aZ
	goto K
L:
	T = B
	goto O
M:
	S = 6
	goto N
Q:
	m.G0 = i + 32
	Y = U
	goto f
r:
	aa = w
	goto s
t:
	m.StepsLeft = b
	return C
}
func Fn4506(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aa, ab, ac, ad, ae, B, af, ag, b, C, ah, ai, aj, ak, al int32
	var am, an, D, ao, E, ap, aq, ar, as, k, F, at, e, G, au, av int32
	var t, u, aw, H, l, ax, ay, az, aA, aB, g, aC, aD, aE, aF, aG int32
	var f, n, I, J, K, aH, aI, aJ, aK, aL, aM, aN, v, aO, aP, d int32
	var L, h, o, p, aQ, N, aR, aS, i, aT, w, aU, x, q, aV, aW int32
	var O, r, P, aX, y, aY, aZ, z, a0, Q, R, S, a1, T, U, V int32
	var a2, a3, a4, a5, a6, a7, j, a8, a9, ba, W, bb, X, bc, Y, A int32
	var bd, be, bf, bg, bh, bi, bj, Z, bk, bl, bm int32
	var bn float64
	s = 0
	aa = m.G1
	if aa == 2 {
		goto g
	}
	b = l0
	C = s
h:
	ah = m.G1
	if ah == 2 {
		goto i
	}
	D = s
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	k = C
	F = s
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	u = k
n:
	aw = m.G1
	H = 0
	if base.B2i32(aw == H)|base.B2i32(D == H) != 0 {
		goto o
	}
	X = b
p:
	bc = m.G1
	if bc != 0 {
		goto q
	}
	Y = base.B2i32(X != 0)
r:
	A = Y
c:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b = af
	C = ag
	goto h
t:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = b
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = u
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	m.StepsLeft = c
	return 0
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	D = an
	goto j
k:
	if b&1 == 0 {
		goto u
	}
v:
	m.StepsLeft = c
	return base.B2i32(b == 1)
b:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	k = as & 32
	F = E
	goto l
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aq&31 - 4 {
	case 0:
		goto x
	default:
		goto b
	case 11:
		goto y
	}
u:
	E = b & 2
	if b == 0 {
		goto b
	}
	if E != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap&31 != 10 {
		goto w
	}
	goto v
y:
	ar = *(*int32)(unsafe.Add(a, uint32(b+12)))
	m.StepsLeft = c
	return base.B2i32(ar == 1)
x:
	bn = *(*float64)(unsafe.Add(a, uint32(b+12)))
	m.StepsLeft = c
	return base.F64_eq(bn, float64(0))
m:
	if k != 0 {
		t = k
		goto d
	}
	e = 0
	if base.B2i32(F == e) == base.B2i32(b == e) {
		A = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	au = *(*int32)(unsafe.Add(a, _consts[35]))
	if G == au {
		t = e
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[36]))
	if av == G {
		A = e
		goto c
	}
	t = e
d:
	u = t
	goto n
o:
	l = 0
	ax = m.G1
	if ax == 2 {
		goto z
	}
	f = b
	n = 1
	I = l
	J = l
	K = l
A:
	aH = m.G1
	if aH == 2 {
		goto B
	}
	v = l
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	h = I
	o = J
	p = K
E:
	aQ = m.G1
	N = 0
	if base.B2i32(aQ == N)|base.B2i32(v == N) != 0 {
		goto F
	}
	i = o
G:
	aT = m.G1
	if aT != 0 {
		goto H
	}
	w = base.B2i32(i == 0)
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
	P = i
K:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(v == 1) != 0 {
		goto L
	}
	z = f
M:
	a0 = m.G1
	if a0 != 0 {
		goto N
	}
	if z&-3 != 0 {
		goto O
	}
	Q = 0
P:
	R = Q
Q:
	S = R
R:
	a1 = m.G1
	if a1 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bb = m.G1
	if bb == 1 {
		goto t
	}
	X = W
	goto p
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = aC
	n = aG
	I = aD
	J = aE
	K = aF
	goto A
f:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = V
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	W = 0
	goto e
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	v = aN
	goto C
D:
	aP = m.G0
	d = aP - 32
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 303130
	h = d
	o = L
	p = d + 8
	goto E
F:
	m.StepsLeft = c - 1
	aR = Fn10845(m, o, f, 140, p)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		T = o
		U = p
		V = 0
		goto f
	}
	i = aR
	goto G
H:
	w = p
	goto I
J:
	if w != 0 {
		r = i
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if x == 0 {
		r = x
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(x+8)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aV&15 != 1 {
		r = q
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aW != 3689 {
		r = q
		goto a
	}
	if f == n {
		goto T
	}
	O = 0
U:
	S = O
	goto R
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	P = r
	goto K
T:
	O = 6
	goto U
L:
	y = 1
	m.StepsLeft = c - 1
	aY = Fn10846(m, f, 140, y, h)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == y {
		T = P
		U = w
		V = y
		goto f
	}
	z = aY
	goto M
N:
	R = z
	goto Q
O:
	Q = 6
	goto P
S:
	m.G0 = h + 32
	W = S
	goto e
q:
	Y = u
	goto r
s:
	m.StepsLeft = c
	return A
}
func Fn4509(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, R, S, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, ae int32
	var l, af, x, ag, y, n, o, ah, p, ai, z, aj, ak, f, al, q int32
	var am, A, e, an, g, ao, ap, aq, ar, as, h, at, au, av, B, C int32
	var D, aw, ax, ay, az, aA, aB, aC, r, aD, aE, s, E, aF, i, j int32
	var t, aG, F, aH, aI, d, aJ, u, aK, aL, aM, G, aN, aO, H, I int32
	var J, aP, aQ, aR, aS, aT, aU, k, aV, aW, aX, K, L, aY, N, aZ int32
	var O, P, a0, a1, a2, a3, a4, Q, a5, a6, a7, a8, a9 int32
	var ba, bb, v float64
	w = 0
	R = m.G1
	if R == 2 {
		goto g
	}
	c = l0
h:
	Y = m.G1
	if Y == 2 {
		goto i
	}
	l = w
j:
	af = m.G1
	if af != 0 {
		goto k
	}
	x = c & 1
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
n:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(l == z) != 0 {
		goto o
	}
	f = c
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	q = f
r:
	am = m.G1
	if am == 0 {
		goto s
	}
	e = q
a:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	N = e
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	c = X
	goto h
d:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + Q
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = O
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + Q
	m.StepsLeft = b
	return 0
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	l = ae
	goto j
k:
	x = w
	goto l
m:
	if x == 0 {
		goto w
	}
	n = int32(uint32(c) >> 31)
x:
	if n != 0 {
		e = n
		goto a
	}
	m.StepsLeft = b
	return 1
c:
	goto n
y:
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o&1 != 0 {
		goto z
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	p = base.B2i32(ah&32 == 0)
A:
	if p != 0 {
		e = p
		goto a
	}
	m.StepsLeft = b
	return 1
B:
	n = base.B2i32(y&8192 == 0)
	goto x
w:
	if c == 0 {
		goto c
	}
	if c&2 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y&31 - 4 {
	case 0:
		q = c
		goto r
	default:
		goto c
	case 6:
		goto B
	case 11:
		goto y
	}
z:
	p = int32(uint32(o) >> 31)
	goto A
o:
	m.StepsLeft = b - 1
	aj = Fn7396(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		O = c
		P = 0
		goto d
	}
	f = aj
	goto p
q:
	if f != 0 {
		e = f
		goto a
	}
	m.StepsLeft = b
	return 1
s:
	ba = *(*float64)(unsafe.Add(a, uint32(q+12)))
	A = base.F64_lt(ba, float64(0))
	if A != 0 {
		e = A
		goto a
	}
	m.StepsLeft = b
	return 1
t:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto C
	}
	v = float64(3.141592653589793)
	B = g
	C = g
	D = g
D:
	aw = m.G1
	if aw == 2 {
		goto E
	}
	r = g
F:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	i = B
	j = C
	t = D
H:
	aG = m.G1
	F = 0
	if base.B2i32(aG == F)|base.B2i32(r == F) != 0 {
		goto I
	}
	d = i
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
	u = j
L:
	aK = m.G1
	if aK == 0 {
		goto M
	}
N:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(r == 1) != 0 {
		goto O
	}
b:
	aO = m.G1
	if aO == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = 1
	aY = m.G1
	if aY == L {
		O = e
		P = L
		goto d
	}
	N = K
	goto u
C:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	bb = *(*float64)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = bb
	B = av
	C = at
	D = au
	goto D
f:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*float64)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
	K = 0
	goto e
E:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	r = aC
	goto F
G:
	aE = m.G0
	s = aE - 16
	m.G0 = s
	m.StepsLeft = b - 1
	E = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	aF = *(*int32)(unsafe.Add(a, _consts[37]))
	i = E
	j = aF
	t = s
	goto H
I:
	m.StepsLeft = b - 1
	aH = Fn5613(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		H = i
		I = j
		J = 0
		goto f
	}
	d = aH
	goto J
K:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = v
	u = base.B2i32(d == 0)
	goto L
M:
	if u != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aL&8 != 0 {
		goto b
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn10572(m, d)
	a = m.M
	b = m.StepsLeft
	G = 1
	aN = m.G1
	if aN == G {
		H = d
		I = u
		J = G
		goto f
	}
	goto b
P:
	m.G0 = t + 16
	K = d
	goto e
v:
	m.StepsLeft = b
	return N
}
func Fn4585(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, an, ao, ap, aq, ar, h, as, at, au, av, e, E, u, F, aw int32
	var ax, ay, az, aA, aB, aC, v, aD, aE, G, aF, i, c, aG, j, aH int32
	var H, f, aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, l, I, J, K int32
	var aR, aS, aT, aU, aV, aW, aX, L, aY, aZ, w, N, O, P, Q, R int32
	var a0, n, a1, S, o, T, p, a2, U, a3, V, W, X, Y, Z, a4 int32
	var x, y, a5, aa, z, a6, a7, a8, a9, ba, bb, bc, bd, q, be, bf int32
	var bg, bh, ab, bi, ac, r, A, bj, ad, s, B, bk, bl, ae, bm, af int32
	var bn, bo, ag, ah, C, bp, bq, d, br, ai, bs, bt, D, bu, aj, bv int32
	var ak, al, am, bw, bx, by, bz, bA, bB, t, bC, bD, bE int32
	g = 0
	an = m.G1
	if an == 2 {
		goto h
	}
	e = l0
	E = g
	u = g
	F = g
i:
	aw = m.G1
	if aw == 2 {
		goto j
	}
	v = g
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	i = E
	c = F
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	j = i
o:
	aH = m.G1
	H = 0
	if base.B2i32(aH == H)|base.B2i32(v == H) != 0 {
		goto p
	}
q:
	ab = j
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	r = ab
	A = u
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	s = r
	B = A
v:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(v == 1) != 0 {
		goto w
	}
	af = e
x:
	bn = m.G1
	if bn == 0 {
		goto y
	}
	ah = s
z:
	C = ah
a:
	bp = m.G1
	if bp == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = as
	E = at
	u = av
	F = au
	goto i
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = am
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = al
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	m.StepsLeft = b
	return 0
j:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	v = aC
	goto k
l:
	aE = m.G0
	G = aE - 16
	m.G0 = G
	aF = *(*int32)(unsafe.Add(a, _consts[38]))
	i = aF
	c = G
	goto m
n:
	if i != 0 {
		ab = i
		goto r
	}
	j = c + 8
	goto o
p:
	f = 0
	aI = m.G1
	if aI == 2 {
		goto B
	}
	l = j
	I = f
	J = f
	K = f
C:
	aR = m.G1
	if aR == 2 {
		goto D
	}
	L = f
E:
	aY = m.G1
	if aY == 0 {
		goto F
	}
	S = f
	o = I
	T = J
	p = K
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
	y = T
I:
	a5 = m.G1
	aa = 0
	if base.B2i32(a5 == aa)|base.B2i32(L == aa) != 0 {
		goto J
	}
c:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
d:
	bh = m.G1
	if bh == 1 {
		ak = j
		al = u
		am = 0
		goto b
	}
	goto q
B:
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
	I = aQ
	J = aO
	K = aP
	goto C
L:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	goto d
D:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	L = aX
	goto E
F:
	aZ = m.G0
	w = aZ - 16
	m.G0 = w
	N = *(*int32)(unsafe.Add(a, _consts[39]))
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	if O != 0 {
		n = O
		goto e
	}
	m.StepsLeft = b - 1
	P = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if R == Q {
		n = Q
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(R+12)))
	n = a0
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(N+44)))
	S = base.B2i32(n != a1)
	o = w
	T = n
	p = N
	goto G
H:
	if S == 0 {
		goto M
	}
	W = *(*int32)(unsafe.Add(a, _consts[38]))
	if W != 0 {
		x = W
		goto f
	}
	m.StepsLeft = b - 1
	X = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if Z == Y {
		x = Y
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	x = a4
f:
	y = x
	goto I
M:
	U = p + 48
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	goto c
J:
	z = 0
	m.StepsLeft = b - 1
	Fn11449(m, y, p, z, z, l)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto L
	}
	goto c
K:
	m.G0 = o + 16
	goto d
s:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	r = -1
	A = base.B2i32(e == ac)
	goto t
u:
	if A != 0 {
		C = r
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[40]))
	if ad == 0 {
		C = r
		goto a
	}
	s = c + 12
	B = ad
	goto v
w:
	m.StepsLeft = b - 1
	bl = Fn9395(m, B, e, s)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		ak = s
		al = B
		am = ae
		goto b
	}
	af = bl
	goto x
y:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto N
	}
	ag = -1
O:
	ah = ag
	goto z
N:
	ag = bo
	goto O
A:
	bq = *(*int32)(unsafe.Add(a, _consts[38]))
	if bq == 0 {
		goto P
	}
Q:
	m.G0 = c + 16
	m.StepsLeft = b
	return C
P:
	d = *(*int32)(unsafe.Add(a, _consts[39]))
	br = *(*int32)(unsafe.Add(a, uint32(d+184)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if br != ai {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+188)))
	bt = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bs != bt {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10064(m, d, ai)
	a = m.M
	b = m.StepsLeft
g:
	D = d + 48
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	aj = bu - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aj
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aj
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if bv == 0 {
		goto R
	}
S:
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10046(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto S
}
func Fn4682(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a6, a7, a8, a9, ba, P, bb, bc, bd, i, at, Q, be, bf, bg int32
	var bh, bi, bj, bk, j, bl, bm, au, R, av, bn, bo, t, bp, bq, S int32
	var aw, br, ax, bs, bt, u, ay, az, bu, aA, v, T, bv, aB, w, bw int32
	var bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, x, U, V, W, X int32
	var aC, bH, bI, bJ, bK, bL, bM, bN, aD, bO, bP, Y, bQ, aE, bR, bS int32
	var aF, bT, bU, bV, bW, bX, bY, bZ, g, b0, b1, b2, aG, b3, Z, b4 int32
	var k, aa, y, b5, h, b6, b7, b8, b9, ca, l, cb, cc, cd, ce, cf int32
	var aH, aI, aJ, ab, z, cg, ch, ci, cj, ck, cl, cm, A, cn, co, aK int32
	var cp, cq, n, B, C, cr, aL, cs, aM, ct, cu, ac, cv, D, cw, aN int32
	var E, cx, cy, aO, cz, o, cA, aP, aQ, ad, ae, cB, cC, cD, aR, cE int32
	var aS, cF, af, ag, ah, ai, cG, cH, cI, cJ, cK, cL, p, cM, cN, cO int32
	var aT, aU, cP, q, cQ, cR, cS, aj, aV, cT, ak, cU, F, cV, cW, cX int32
	var cY, cZ, c, c0, c1, c2, c3, c4, c5, c6, al, G, H, am, an, I int32
	var aW, c7, c8, c9, da, db, dc, dd, ao, de, df, d, aX, ap, r, dg int32
	var aY, aZ, dh, di, s, dj, dk, a0, aq, ar, dl, dm, a1, dn, do, a2 int32
	var a3, a4, a5, dp, dq, dr, ds, dt, du, e, dv, dw, dx, dy, dz, J int32
	var K, L, N, dA, dB, dC, dD, dE, dF, as, dG, dH, dI int32
	_ = dm
	O = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	i = l0
	at = O
	Q = O
h:
	be = m.G1
	if be == 2 {
		goto i
	}
	j = O
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	t = at
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	v = t
	T = Q
n:
	bv = m.G1
	aB = 0
	if base.B2i32(bv == aB)|base.B2i32(j == aB) != 0 {
		goto o
	}
	Z = i
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	k = Z
	aa = v
	y = T
r:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = aa
t:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	aj = y
v:
	if aj != 0 {
		goto w
	}
	aV = 0
x:
	cT = m.G1
	if cT != 0 {
		goto y
	}
	ak = aV
z:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = bb
	at = bd
	Q = bc
	goto h
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = N
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(as))) = J
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = L
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	m.StepsLeft = b
	return 0
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto j
k:
	bm = m.G0
	au = 16
	R = bm - au
	m.G0 = R
	m.StepsLeft = b - 1
	av = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	bn = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bo = Fn10793(m, bn)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + au
	t = base.B2i32(bo != 0)
	goto l
m:
	if t != 0 {
		k = i
		aa = t
		y = Q
		goto r
	}
	bq = m.G0
	S = bq - 16
	m.G0 = S
	m.StepsLeft = b - 1
	aw = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aw
	br = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn10817(m, br)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto D
	}
	u = 0
E:
	m.G0 = S + 16
	ay = 0
	az = base.B2i32(u&1 == ay)
	if az == ay {
		goto F
	}
	m.StepsLeft = b - 1
	bu = Fn9966(m, u)
	a = m.M
	b = m.StepsLeft
	aA = bu
G:
	v = aA
	T = az
	goto n
D:
	bs = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+32)))
	u = bt
	goto E
F:
	aA = u<<8 | 14
	goto G
o:
	w = 0
	bw = m.G1
	if bw == 2 {
		goto H
	}
	x = i
	U = v
	V = w
	W = w
	X = 2258
	aC = w
I:
	bH = m.G1
	if bH == 2 {
		goto J
	}
	aD = w
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	Y = aC
M:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(aD == aE) != 0 {
		goto N
	}
	aF = x
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = m.G1
	if b3 == 1 {
		J = i
		K = v
		L = T
		N = 0
		goto a
	}
	Z = aG
	goto p
H:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 24
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = bB
	U = bC
	V = bD
	W = bE
	X = bF
	aC = bG
	goto I
Q:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	aG = 0
	goto c
J:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aD = bN
	goto K
L:
	m.StepsLeft = b - 1
	bP = Fn5259(m)
	a = m.M
	b = m.StepsLeft
	Y = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn4882(m, x, U, V, W, X, Y)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto Q
	}
	aF = bR
	goto O
P:
	aG = aF
	goto c
q:
	m.StepsLeft = b
	return Z
s:
	h = 0
	b6 = m.G1
	if b6 == 2 {
		goto R
	}
	aH = h
	aI = h
	aJ = h
	ab = h
	z = h
S:
	cg = m.G1
	if cg == 2 {
		goto T
	}
	A = h
U:
	cn = m.G1
	if cn == 0 {
		goto V
	}
	n = aH
	B = aI
	C = aJ
W:
	cr = m.G1
	if B != 0 {
		goto X
	}
	aL = 1
Y:
	if aL != 0 {
		goto Z
	}
	D = n
aa:
	cw = m.G1
	if cw == 0 {
		goto ab
	}
	E = B
ac:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(A == 1) != 0 {
		goto ad
	}
	o = D
ae:
	cA = m.G1
	if cA == 0 {
		goto af
	}
	ad = E
	ae = z
ag:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(A == 2) != 0 {
		goto ah
	}
	aR = ab
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
ak:
	aS = o
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cP = m.G1
	if cP == aU {
		J = k
		K = aa
		L = y
		N = aU
		goto a
	}
	q = aT
	goto t
R:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = cb
	aI = cf
	aJ = cc
	ab = ce
	z = cd
	goto S
b:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = ai
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	aT = 0
	goto d
T:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	A = cm
	goto U
V:
	co = m.G0
	aK = co - 16
	m.G0 = aK
	cp = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	cq = Fn5767(m, 24)
	a = m.M
	b = m.StepsLeft
	n = cp
	B = base.B2i32(cq == 0)
	C = aK
	goto W
X:
	aL = cr
	goto Y
Z:
	cs = m.G1
	aM = 0
	if base.B2i32(cs == aM)|base.B2i32(A == aM) != 0 {
		goto an
	}
	ac = n
ao:
	cv = m.G1
	if cv == 0 {
		aS = ac
		goto al
	}
	D = ac
	goto aa
an:
	m.StepsLeft = b - 1
	ct = Fn5614(m, n, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		af = n
		ag = B
		ah = z
		ai = 0
		goto b
	}
	ac = ct
	goto ao
ab:
	m.StepsLeft = b - 1
	aN = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	E = aN
	goto ac
ad:
	m.StepsLeft = b - 1
	cy = Fn5613(m, E, D, 7, 24)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cz = m.G1
	if cz == aO {
		af = D
		ag = E
		ah = z
		ai = aO
		goto b
	}
	o = cy
	goto ae
af:
	aP = o + 20
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = o + 12
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 0
	ad = aP
	ae = aQ
	goto ag
ah:
	m.StepsLeft = b - 1
	cC = Fn5711(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		af = o
		ag = ad
		ah = ae
		ai = 2
		goto b
	}
	aR = cC
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR
	goto ak
am:
	m.G0 = C + 16
	aT = aS
	goto d
u:
	m.StepsLeft = b - 1
	cR = Fn8076(m)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		J = k
		K = q
		L = y
		N = 2
		goto a
	}
	aj = cR
	goto v
w:
	aV = 2
	goto x
y:
	ak = aj
	goto z
A:
	F = 0
	cV = m.G1
	if cV == 2 {
		goto ap
	}
	al = k
	G = 3169
	H = F
	am = 2270
	an = q
	I = ak
	aW = F
aq:
	c7 = m.G1
	if c7 == 2 {
		goto ar
	}
	ao = F
as:
	de = m.G1
	if de == 0 {
		goto at
	}
	ap = al
	r = aW
au:
	dg = m.G1
	aY = 0
	if base.B2i32(dg == aY)|base.B2i32(ao == aY) != 0 {
		goto av
	}
	s = H
aw:
	dj = m.G1
	if dj == 0 {
		goto ax
	}
	aq = ap
	ar = G
ay:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ao == 1) != 0 {
		goto az
	}
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dy = m.G1
	if dy == 1 {
		J = k
		K = q
		L = ak
		N = 3
		goto a
	}
	goto B
ap:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = c0
	G = c1
	H = c2
	am = c3
	an = c4
	I = c5
	aW = c6
	goto aq
f:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a5
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 28
	goto e
ar:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ao = dd
	goto as
at:
	df = m.G0
	d = df - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	aX = I & 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX
	ap = aX
	r = d
	goto au
av:
	aZ = 0
	m.StepsLeft = b - 1
	dh = Fn8062(m, am, an, aZ, -1)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		a2 = ap
		a3 = G
		a4 = H
		a5 = aZ
		goto f
	}
	s = dh
	goto aw
ax:
	if I&2 != 0 {
		goto aC
	}
aD:
	a0 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a0
	aq = r + 8
	ar = a0
	goto ay
aC:
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dk | 262144
	goto aD
az:
	m.StepsLeft = b - 1
	dm = Fn11053(m, 5030, aq, s, ar)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dn = m.G1
	if dn == a1 {
		a2 = aq
		a3 = ar
		a4 = s
		a5 = a1
		goto f
	}
	goto aA
aB:
	m.G0 = r + 32
	goto e
C:
	m.StepsLeft = b
	return q
}
func Fn4685(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a6, a7, a8, a9, ba, P, bb, bc, bd, i, at, Q, be, bf, bg int32
	var bh, bi, bj, bk, j, bl, bm, au, R, av, bn, bo, t, bp, bq, S int32
	var aw, br, ax, bs, bt, u, ay, az, bu, aA, v, T, bv, aB, w, bw int32
	var bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, x, U, V, W, X int32
	var aC, bH, bI, bJ, bK, bL, bM, bN, aD, bO, bP, Y, bQ, aE, bR, bS int32
	var aF, bT, bU, bV, bW, bX, bY, bZ, g, b0, b1, b2, aG, b3, Z, b4 int32
	var k, aa, y, b5, h, b6, b7, b8, b9, ca, l, cb, cc, cd, ce, cf int32
	var aH, aI, aJ, ab, z, cg, ch, ci, cj, ck, cl, cm, A, cn, co, aK int32
	var cp, cq, n, B, C, cr, aL, cs, aM, ct, cu, ac, cv, D, cw, aN int32
	var E, cx, cy, aO, cz, o, cA, aP, aQ, ad, ae, cB, cC, cD, aR, cE int32
	var aS, cF, af, ag, ah, ai, cG, cH, cI, cJ, cK, cL, p, cM, cN, cO int32
	var aT, aU, cP, q, cQ, cR, cS, aj, aV, cT, ak, cU, F, cV, cW, cX int32
	var cY, cZ, c, c0, c1, c2, c3, c4, c5, c6, al, G, H, am, an, I int32
	var aW, c7, c8, c9, da, db, dc, dd, ao, de, df, d, aX, ap, r, dg int32
	var aY, aZ, dh, di, s, dj, dk, a0, aq, ar, dl, dm, a1, dn, do, a2 int32
	var a3, a4, a5, dp, dq, dr, ds, dt, du, e, dv, dw, dx, dy, dz, J int32
	var K, L, N, dA, dB, dC, dD, dE, dF, as, dG, dH, dI int32
	_ = dm
	O = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	i = l0
	at = O
	Q = O
h:
	be = m.G1
	if be == 2 {
		goto i
	}
	j = O
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	t = at
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	v = t
	T = Q
n:
	bv = m.G1
	aB = 0
	if base.B2i32(bv == aB)|base.B2i32(j == aB) != 0 {
		goto o
	}
	Z = i
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	k = Z
	aa = v
	y = T
r:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = aa
t:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	aj = y
v:
	if aj != 0 {
		goto w
	}
	aV = 0
x:
	cT = m.G1
	if cT != 0 {
		goto y
	}
	ak = aV
z:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = bb
	at = bd
	Q = bc
	goto h
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = N
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(as))) = J
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = L
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	m.StepsLeft = b
	return 0
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto j
k:
	bm = m.G0
	au = 16
	R = bm - au
	m.G0 = R
	m.StepsLeft = b - 1
	av = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	bn = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bo = Fn10793(m, bn)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + au
	t = base.B2i32(bo != 0)
	goto l
m:
	if t != 0 {
		k = i
		aa = t
		y = Q
		goto r
	}
	bq = m.G0
	S = bq - 16
	m.G0 = S
	m.StepsLeft = b - 1
	aw = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aw
	br = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn10817(m, br)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto D
	}
	u = 0
E:
	m.G0 = S + 16
	ay = 0
	az = base.B2i32(u&1 == ay)
	if az == ay {
		goto F
	}
	m.StepsLeft = b - 1
	bu = Fn9966(m, u)
	a = m.M
	b = m.StepsLeft
	aA = bu
G:
	v = aA
	T = az
	goto n
D:
	bs = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+32)))
	u = bt
	goto E
F:
	aA = u<<8 | 14
	goto G
o:
	w = 0
	bw = m.G1
	if bw == 2 {
		goto H
	}
	x = i
	U = v
	V = w
	W = w
	X = 2258
	aC = w
I:
	bH = m.G1
	if bH == 2 {
		goto J
	}
	aD = w
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	Y = aC
M:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(aD == aE) != 0 {
		goto N
	}
	aF = x
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = m.G1
	if b3 == 1 {
		J = i
		K = v
		L = T
		N = 0
		goto a
	}
	Z = aG
	goto p
H:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 24
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = bB
	U = bC
	V = bD
	W = bE
	X = bF
	aC = bG
	goto I
Q:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	aG = 0
	goto c
J:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aD = bN
	goto K
L:
	m.StepsLeft = b - 1
	bP = Fn5259(m)
	a = m.M
	b = m.StepsLeft
	Y = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn4882(m, x, U, V, W, X, Y)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto Q
	}
	aF = bR
	goto O
P:
	aG = aF
	goto c
q:
	m.StepsLeft = b
	return Z
s:
	h = 0
	b6 = m.G1
	if b6 == 2 {
		goto R
	}
	aH = h
	aI = h
	aJ = h
	ab = h
	z = h
S:
	cg = m.G1
	if cg == 2 {
		goto T
	}
	A = h
U:
	cn = m.G1
	if cn == 0 {
		goto V
	}
	n = aH
	B = aI
	C = aJ
W:
	cr = m.G1
	if B != 0 {
		goto X
	}
	aL = 1
Y:
	if aL != 0 {
		goto Z
	}
	D = n
aa:
	cw = m.G1
	if cw == 0 {
		goto ab
	}
	E = B
ac:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(A == 1) != 0 {
		goto ad
	}
	o = D
ae:
	cA = m.G1
	if cA == 0 {
		goto af
	}
	ad = E
	ae = z
ag:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(A == 2) != 0 {
		goto ah
	}
	aR = ab
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
ak:
	aS = o
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cP = m.G1
	if cP == aU {
		J = k
		K = aa
		L = y
		N = aU
		goto a
	}
	q = aT
	goto t
R:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = cb
	aI = cf
	aJ = cc
	ab = ce
	z = cd
	goto S
b:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = ai
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	aT = 0
	goto d
T:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	A = cm
	goto U
V:
	co = m.G0
	aK = co - 16
	m.G0 = aK
	cp = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	cq = Fn5767(m, 24)
	a = m.M
	b = m.StepsLeft
	n = cp
	B = base.B2i32(cq == 0)
	C = aK
	goto W
X:
	aL = cr
	goto Y
Z:
	cs = m.G1
	aM = 0
	if base.B2i32(cs == aM)|base.B2i32(A == aM) != 0 {
		goto an
	}
	ac = n
ao:
	cv = m.G1
	if cv == 0 {
		aS = ac
		goto al
	}
	D = ac
	goto aa
an:
	m.StepsLeft = b - 1
	ct = Fn5614(m, n, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		af = n
		ag = B
		ah = z
		ai = 0
		goto b
	}
	ac = ct
	goto ao
ab:
	m.StepsLeft = b - 1
	aN = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	E = aN
	goto ac
ad:
	m.StepsLeft = b - 1
	cy = Fn5613(m, E, D, 7, 24)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cz = m.G1
	if cz == aO {
		af = D
		ag = E
		ah = z
		ai = aO
		goto b
	}
	o = cy
	goto ae
af:
	aP = o + 20
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = o + 12
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 0
	ad = aP
	ae = aQ
	goto ag
ah:
	m.StepsLeft = b - 1
	cC = Fn5711(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		af = o
		ag = ad
		ah = ae
		ai = 2
		goto b
	}
	aR = cC
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR
	goto ak
am:
	m.G0 = C + 16
	aT = aS
	goto d
u:
	m.StepsLeft = b - 1
	cR = Fn8076(m)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		J = k
		K = q
		L = y
		N = 2
		goto a
	}
	aj = cR
	goto v
w:
	aV = 2
	goto x
y:
	ak = aj
	goto z
A:
	F = 0
	cV = m.G1
	if cV == 2 {
		goto ap
	}
	al = k
	G = 3169
	H = F
	am = 2273
	an = q
	I = ak
	aW = F
aq:
	c7 = m.G1
	if c7 == 2 {
		goto ar
	}
	ao = F
as:
	de = m.G1
	if de == 0 {
		goto at
	}
	ap = al
	r = aW
au:
	dg = m.G1
	aY = 0
	if base.B2i32(dg == aY)|base.B2i32(ao == aY) != 0 {
		goto av
	}
	s = H
aw:
	dj = m.G1
	if dj == 0 {
		goto ax
	}
	aq = ap
	ar = G
ay:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ao == 1) != 0 {
		goto az
	}
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dy = m.G1
	if dy == 1 {
		J = k
		K = q
		L = ak
		N = 3
		goto a
	}
	goto B
ap:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = c0
	G = c1
	H = c2
	am = c3
	an = c4
	I = c5
	aW = c6
	goto aq
f:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a5
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 28
	goto e
ar:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ao = dd
	goto as
at:
	df = m.G0
	d = df - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	aX = I & 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX
	ap = aX
	r = d
	goto au
av:
	aZ = 0
	m.StepsLeft = b - 1
	dh = Fn8062(m, am, an, aZ, -1)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		a2 = ap
		a3 = G
		a4 = H
		a5 = aZ
		goto f
	}
	s = dh
	goto aw
ax:
	if I&2 != 0 {
		goto aC
	}
aD:
	a0 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a0
	aq = r + 8
	ar = a0
	goto ay
aC:
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dk | 262144
	goto aD
az:
	m.StepsLeft = b - 1
	dm = Fn11053(m, 5030, aq, s, ar)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dn = m.G1
	if dn == a1 {
		a2 = aq
		a3 = ar
		a4 = s
		a5 = a1
		goto f
	}
	goto aA
aB:
	m.G0 = r + 32
	goto e
C:
	m.StepsLeft = b
	return q
}
func Fn4910(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, h, ai, aj, ak, al, d, H, I, J, am int32
	var an, ao, ap, aq, ar, as, i, at, au, av, K, p, L, aw, ax, ay int32
	var j, q, r, az, N, s, aA, aB, aC, aD, aE, e, aF, aG, aH, aI int32
	var aJ, t, u, k, O, P, aK, aL, aM, aN, aO, aP, aQ, Q, aR, aS int32
	var v, R, aT, aU, aV, w, x, aW, S, aX, aY, T, aZ, a0, a1, a2 int32
	var a3, a4, a5, f, a6, a7, a8, U, a9, c, ba, V, bb, bc, W, bd int32
	var X, be, Y, bf, l, bg, bh, y, bi, Z, bj, bk, bl, bm, bn, z int32
	var bo, bp, bq, n, A, B, br, bs, bt, bu, bv, bw, bx, C, by, aa int32
	var bz, bA, bB, ab, bC, bD, ac, bE, bF, bG, bH, bI, bJ, D, bK, bL int32
	var bM, bN, bO, E, F, G, bP, bQ, bR, bS, bT, bU, o, bV, bW, bX int32
	_ = bB
	g = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	d = l0
	H = g
	I = g
	J = g
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	i = g
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	j = H
	q = I
	r = J
j:
	az = m.G1
	N = 0
	if base.B2i32(az == N)|base.B2i32(i == N) != 0 {
		goto k
	}
	c = j
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
n:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	l = c
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	y = d
r:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	bO = m.G1
	if bO == 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = ai
	H = al
	I = aj
	J = ak
	goto f
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = G
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = r
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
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
	i = as
	goto h
i:
	au = *(*int32)(unsafe.Add(a, _consts[41]))
	av = m.G0
	K = 16
	p = av - K
	m.G0 = p
	m.StepsLeft = b - 1
	L = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	aw = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	ax = Fn10792(m, aw)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + K
	ay = *(*int32)(unsafe.Add(a, _consts[42]))
	j = ay
	q = au
	r = ax
	goto j
k:
	s = 0
	aA = m.G1
	if aA == 2 {
		goto v
	}
	t = j
	u = 48
	k = 27747312
	O = s
	P = s
w:
	aK = m.G1
	if aK == 2 {
		goto x
	}
	Q = s
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
	w = O
	x = P
A:
	aW = m.G1
	S = 0
	if base.B2i32(aW == S)|base.B2i32(Q == S) != 0 {
		goto B
	}
	T = k
C:
	aZ = m.G1
	if aZ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a9 = m.G1
	if a9 == 1 {
		E = d
		F = j
		G = 0
		goto a
	}
	c = U
	goto l
v:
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
	t = aF
	u = aG
	k = aH
	O = aJ
	P = aI
	goto w
E:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	U = 0
	goto b
x:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = aQ
	goto y
z:
	aS = m.G0
	v = aS - 16
	m.G0 = v
	m.StepsLeft = b - 1
	R = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = R
	aT = *(*int32)(unsafe.Add(a, uint32(R+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+328)))
	w = aV
	x = v
	goto A
B:
	m.StepsLeft = b - 1
	aX = Fn5625(m, w, t, u, k)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto E
	}
	T = aX
	goto C
D:
	m.G0 = x + 16
	U = T
	goto b
m:
	V = c + 20
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bb&1 != 0 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bc
G:
	*(*int32)(unsafe.Add(a, uint32(W))) = 10
	goto n
F:
	W = V
	goto G
o:
	X = 0
	m.StepsLeft = b - 1
	be = Fn4884(m, c, d, q, X, X, 2453, 2, r)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bf = m.G1
	if bf == Y {
		E = d
		F = c
		G = Y
		goto a
	}
	l = be
	goto p
q:
	bh = *(*int32)(unsafe.Add(a, _consts[43]))
	y = bh
	goto r
s:
	Z = 0
	bj = m.G1
	if bj == 2 {
		goto H
	}
	n = l
	A = y
	B = Z
I:
	br = m.G1
	if br == 2 {
		goto J
	}
	C = Z
K:
	by = m.G1
	aa = 0
	if base.B2i32(by == aa)|base.B2i32(C == aa) != 0 {
		goto L
	}
M:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		E = y
		F = l
		G = 2
		goto a
	}
	goto t
H:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	n = bo
	A = bp
	B = bq
	goto I
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ac
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	goto c
J:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	C = bx
	goto K
L:
	m.StepsLeft = b - 1
	Fn10670(m, n)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		ac = 0
		goto d
	}
	goto M
N:
	m.StepsLeft = b - 1
	bB = Fn10674(m, n, A, B)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bC = m.G1
	if bC == ab {
		ac = ab
		goto d
	}
	goto O
u:
	m.StepsLeft = b
	return l
}
func Fn5001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, ao, ap, aq, j, ar, as, at, au, c, u, d, v, av, aw int32
	var ax, ay, az, aA, aB, e, aC, aD, f, aE, w, aF, aG, P, k, aH int32
	var x, Q, aI, aJ, y, R, aK, aL, z, S, aM, aN, T, l, aO, A int32
	var B, n, aP, C, g, aQ, D, U, aR, aS, E, V, aT, aU, F, W int32
	var aV, aW, X, o, aX, G, Y, Z, h, aY, aa, ab, aZ, a0, a1, a2 int32
	var ac, a3, ad, H, a4, a5, a6, I, a7, p, a8, ae, a9, ba, bb, bc int32
	var bd, J, be, bf, bg, i, K, af, bh, bi, bj, bk, bl, bm, bn, L int32
	var bo, bp, q, ag, bq, ah, ai, br, bs, bt, bu, N, bv, aj, bw, bx int32
	var ak, al, by, bz, bA, bB, bC, bD, O, bE, bF, bG, bH, bI, r, s int32
	var bJ, bK, bL, bM, bN, bO, t, bP, bQ, bR int32
	_ = aZ
	am = m.G1
	if am == 2 {
		goto j
	}
	c = l0
	u = l1
	d = l2
	v = l4
k:
	av = m.G1
	if av == 2 {
		goto l
	}
	e = 0
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
	h = c
o:
	aY = m.G1
	aa = 0
	if base.B2i32(aY == aa)|base.B2i32(e == aa) != 0 {
		goto p
	}
q:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	ad = h
s:
	H = ad
t:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	I = H
v:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	p = I
c:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
y:
	bI = m.G1
	if bI == 0 {
		goto z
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
	j = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = ar
	u = as
	d = at
	v = au
	goto k
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = s
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = v
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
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
	e = aB
	goto m
n:
	switch c {
	case 0:
		H = c
		goto t
	default:
	case 2:
		goto A
	}
	if c&255 != 14 {
		goto B
	}
C:
	f = 0
	aE = m.G0
	w = aE - 16
	if c == f {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 20 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = aG
d:
	Z = B
D:
	h = Z
	goto o
A:
	n = 0
	aP = m.G0
	C = aP - 16
	if 174 < uint32(l3) {
		goto E
	}
	g = l3
F:
	if g == 0 {
		G = n
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aQ) <= uint32(g) {
		G = n
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	U = D + 20
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if aR&1 == 0 {
		goto G
	}
	E = U
H:
	V = int32(uint32(g) >> 9)
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(aT) <= uint32(V) {
		o = n
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = *(*int32)(unsafe.Add(a, uint32(aU+V<<2)))
	if F == 0 {
		o = n
		goto f
	}
	W = F + 20
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if aV&1 == 0 {
		goto I
	}
	X = W
J:
	o = X + g&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	if o == 0 {
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o+4)))
	G = aX
e:
	Y = G
L:
	Z = Y
	goto D
B:
	if c&3 != 0 {
		p = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 != 20 {
		p = c
		goto c
	}
	goto C
b:
	if 44799 < uint32(c) {
		goto M
	}
	P = 8
N:
	k = int32(uint32(c) >> (uint(P) % 32))
	if k == 0 {
		A = f
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aH) <= uint32(k) {
		A = f
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	Q = x + 20
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if aI&1 == 0 {
		goto O
	}
	y = Q
P:
	R = int32(uint32(k) >> 9)
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aK) <= uint32(R) {
		l = f
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = *(*int32)(unsafe.Add(a, uint32(aL+R<<2)))
	if z == 0 {
		l = f
		goto h
	}
	S = z + 20
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if aM&1 == 0 {
		goto Q
	}
	T = S
R:
	l = T + k&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = w + 12
	if l == 0 {
		goto S
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l+4)))
	A = aO
g:
	B = A
	goto d
M:
	P = 12
	goto N
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = aJ
	goto P
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aN
	goto R
S:
	B = 0
	goto d
E:
	g = int32(uint32(l3) >> 4)
	goto F
G:
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	E = aS
	goto H
I:
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aW
	goto J
K:
	Y = 0
	goto L
p:
	ab = 1
	m.StepsLeft = b - 1
	aZ = Fn9530(m, d, 25336043, ab)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == ab {
		r = h
		s = 0
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	a2 = Fn9619(m, d, h)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a3 = m.G1
	if a3 == ac {
		r = h
		s = ac
		goto a
	}
	ad = a2
	goto s
u:
	m.StepsLeft = b - 1
	a5 = Fn4995(m, u, d, v)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		r = H
		s = 2
		goto a
	}
	I = a5
	goto v
w:
	m.StepsLeft = b
	return I
x:
	ae = 0
	a9 = m.G1
	if a9 == 2 {
		goto T
	}
	i = p
	K = 20
	af = ae
U:
	bh = m.G1
	if bh == 2 {
		goto V
	}
	L = ae
W:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto X
	}
	q = base.B2i32(i != 10)
Y:
	if q != 0 {
		goto Z
	}
	ag = 1
aa:
	if ag != 0 {
		goto ab
	}
ac:
	bt = m.G1
	if bt == 0 {
		goto ad
	}
	N = q
ae:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(L == 1) != 0 {
		goto af
	}
ag:
	bx = m.G1
	if bx == 0 {
		goto ah
	}
ai:
	bH = m.G1
	if bH == 1 {
		r = p
		s = 3
		goto a
	}
	goto y
T:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	i = be
	K = bf
	af = bg
	goto U
i:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = al
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ak
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	goto ai
V:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	L = bn
	goto W
X:
	q = af
	goto Y
Z:
	ag = bo
	goto aa
ab:
	bq = m.G1
	ah = 0
	if base.B2i32(bq == ah)|base.B2i32(L == ah) != 0 {
		goto aj
	}
ak:
	bs = m.G1
	if bs == 0 {
		goto al
	}
	goto ac
aj:
	ai = 0
	m.StepsLeft = b - 1
	Fn5078(m, 25280699, ai)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		ak = q
		al = ai
		goto i
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	bu = Fn5092(m, i)
	a = m.M
	b = m.StepsLeft
	N = bu
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5091(m, i, N, K)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bw = m.G1
	if bw == aj {
		ak = N
		al = aj
		goto i
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5083(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, P, Q, R, S, T, f, U, V, W, X, Y, c, s, n, o int32
	var p, Z, aa, ab, ac, ad, ae, af, q, ag, ah, i, ai, t, u, d int32
	var v, w, j, aj, ak, al, g, k, am, x, an, ao, y, l, z, A int32
	var B, C, D, E, F, G, H, ap, aq, r, ar, as, at, au, I, av int32
	var J, K, L, N, O, aw, ax, ay, az, aA, aB, h, aC, aD, aE int32
	_ = au
	e = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	s = e
	n = e
	o = e
	p = e
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	q = e
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	i = s
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	t = i
	u = p
j:
	d = t
	v = n
	w = o
	j = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	if aj == 0 {
		goto l
	}
	g = v
	k = w
m:
	am = m.G1
	x = 0
	if base.B2i32(am == x)|base.B2i32(q == x) != 0 {
		goto n
	}
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	B = d
	C = k
	D = j
q:
	E = B
	F = g
	G = C
	H = D
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	r = E
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
v:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
a:
	m.StepsLeft = b
	return
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = U
	s = V
	n = Y
	o = W
	p = X
	goto d
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = O
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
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
	q = af
	goto f
g:
	ah = *(*int32)(unsafe.Add(a, _consts[44]))
	i = base.B2i32(ah <= 0)
	goto h
i:
	if i != 0 {
		E = i
		F = n
		G = o
		H = p
		goto r
	}
	t = 28499344
	u = 0
	goto j
l:
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	g = al
	k = ak
	goto m
n:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, c, k)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		J = d
		K = g
		L = k
		N = j
		O = 0
		goto b
	}
	goto o
p:
	y = d + 8
	l = j + 1
	z = *(*int32)(unsafe.Add(a, _consts[44]))
	A = base.B2i32(l < z)
	if l < z {
		d = y
		v = g
		w = A
		j = l
		goto k
	}
	B = y
	C = A
	D = l
	goto q
s:
	aq = *(*int32)(unsafe.Add(a, _consts[45]))
	r = base.B2i32(aq == c)
	goto t
u:
	if r != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[46]))
	if as == c {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	au = Fn12638(m, c)
	a = m.M
	b = m.StepsLeft
	I = 1
	av = m.G1
	if av == I {
		J = r
		K = F
		L = G
		N = H
		O = I
		goto b
	}
	goto a
	goto a
}
func Fn5121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aT, aU, aV, aW, aX, G, aY, aZ, a0, c, g, ac, a1, a2, a3 int32
	var a4, a5, a6, a7, i, a8, a9, ad, ae, ba, H, j, bb, af, I, bc int32
	var bd, be, bf, bg, y, bh, bi, bj, bk, e, l, z, ag, bl, bm, bn int32
	var bo, bp, bq, br, J, bs, bt, ah, h, ai, bu, bv, bw, bx, by, bz int32
	var aj, ak, bA, bB, bC, K, bD, L, bE, bF, al, am, bG, bH, bI, bJ int32
	var bK, bL, A, bM, bN, bO, bP, bQ, N, bR, bS, bT, bU, bV, O, bW int32
	var bX, bY, an, ao, ap, bZ, b0, b1, b2, b3, b4, b5, k, b6, aq, d int32
	var n, B, b7, ar, b8, as, b9, ca, P, cb, cc, at, f, cd, ce, au int32
	var cf, o, cg, av, ch, ci, cj, aw, ck, cl, C, cm, cn, co, p, cp int32
	var ax, ay, cq, az, aA, cr, cs, Q, ct, cu, cv, q, r, s, t, cw int32
	var cx, cy, cz, cA, cB, R, cC, cD, cE, aB, cF, cG, cH, cI, cJ, cK int32
	var cL, aC, cM, cN, D, S, cO, cP, cQ, cR, cS, cT, cU, cV, aD, cW int32
	var cX, aE, cY, cZ, c0, c1, c2, c3, c4, aF, c5, c6, c7, aG, c8, u int32
	var c9, da, db, dc, dd, de, aH, df, dg, E, T, dh, di, dj, dk, dl int32
	var dm, dn, do, aI, dp, dq, aJ, dr, ds, dt, du, dv, dw, dx, aK, dy int32
	var dz, dA, aL, dB, U, dC, dD, aM, aN, dE, aO, dF, dG, dH, dI, dJ int32
	var V, dK, dL, dM, F, W, X, dN, dO, dP, dQ, dR, dS, dT, Y, dU int32
	var aP, dV, dW, dX, aQ, dY, dZ, aR, d0, d1, d2, d3, d4, d5, Z, d6 int32
	var d7, d8, d9, ea, v, w, x, eb, ec, ed, ee, ef, eg, aa, eh, ei int32
	var ej int32
	var aS int64
	_ = dX
	ab = 0
	aT = m.G1
	if aT == 2 {
		goto n
	}
	c = l0
	g = l1
	ac = ab
o:
	a1 = m.G1
	if a1 == 2 {
		goto p
	}
	i = ab
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	j = ac
s:
	bb = m.G1
	af = 0
	if base.B2i32(bb == af)|base.B2i32(i == af) != 0 {
		goto t
	}
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	u = g
y:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	U = j
A:
	dC = m.G1
	dD = m.G1
	if dD != 0 {
		goto B
	}
	aM = base.B2i32(u != U)
C:
	if aM != 0 {
		goto D
	}
	aN = 1
E:
	if aN != 0 {
		goto F
	}
G:
	ea = m.G1
	if ea == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = aY
	g = a0
	ac = aZ
	goto o
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = x
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = w
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	m.StepsLeft = b
	return 0
p:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto q
r:
	a9 = base.B2i32(c == 0)
	if c == 0 {
		H = a9
		goto d
	}
	ad = c & 3
	if ad != 0 {
		H = ad
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = base.B2i32(ae&31 != 2)
	if ae&31 != 2 {
		H = ba
		goto d
	}
	m.StepsLeft = b
	return g
d:
	j = H
	goto s
t:
	I = 0
	bc = m.G1
	if bc == 2 {
		goto I
	}
	e = g
	l = 2560
	z = c
	ag = I
J:
	bl = m.G1
	if bl == 2 {
		goto K
	}
	J = I
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	h = ag
	ai = I
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
P:
	bz = m.G1
	aj = 0
	if base.B2i32(bz == aj)|base.B2i32(J == aj) != 0 {
		goto Q
	}
R:
	bB = m.G1
	if bB == 0 {
		goto e
	}
f:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	K = l
T:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(J == 1) != 0 {
		goto U
	}
e:
	bF = m.G1
	if bF == 0 {
		goto V
	}
g:
	bP = m.G1
	if bP == 1 {
		v = g
		w = j
		x = 0
		goto a
	}
	goto u
I:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 16
	bg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	bi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e = bh
	l = bi
	z = bj
	ag = bk
	goto J
h:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = am
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	goto g
K:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	J = br
	goto L
M:
	bt = m.G0
	ah = bt - 16
	m.G0 = ah
	h = ah
	ai = base.B2i32(e == 0)
	goto N
O:
	if ai != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv&30 != 2 {
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(e+80)))
	if aS == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	by = Fn4373(m, aS)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto f
	}
b:
	goto P
W:
	bw = *(*int32)(unsafe.Add(a, _consts[38]))
	if bw != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bx = Fn8341(m)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto b
	}
	goto f
Q:
	ak = 1
	m.StepsLeft = b - 1
	Fn10665(m, e, l, z, ak)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == ak {
		al = l
		am = 0
		goto h
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	K = h + 4
	goto T
U:
	L = 1
	m.StepsLeft = b - 1
	Fn10665(m, e, 4959, K, L)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == L {
		al = K
		am = L
		goto h
	}
	goto e
V:
	m.G0 = h + 16
	goto g
v:
	N = 0
	bR = m.G1
	if bR == 2 {
		goto X
	}
	an = c
	ao = N
	ap = N
Y:
	bZ = m.G1
	if bZ == 2 {
		goto Z
	}
	k = N
aa:
	b6 = m.G1
	if b6 != 0 {
		goto ab
	}
	aq = 0
ac:
	d = an
	n = aq
	B = ap
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = m.G1
	if n != 0 {
		goto ae
	}
	ar = 1
af:
	if ar != 0 {
		goto ag
	}
	f = n
ah:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 1) != 0 {
		goto ai
	}
	o = B
aj:
	cg = m.G1
	if o != 0 {
		goto ak
	}
	av = 1
al:
	if av == 0 {
		az = d
		aA = o
		goto am
	}
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(k == 2) != 0 {
		goto an
	}
	aw = o
ao:
	ck = m.G1
	if ck == 0 {
		goto ap
	}
	C = aw
aq:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 3) != 0 {
		goto ar
	}
	p = d
as:
	cp = m.G1
	if cp == 0 {
		goto at
	}
	ay = C
au:
	cq = m.G1
	if cq == 0 {
		goto i
	}
	az = p
	aA = ay
am:
	cr = m.G1
	if cr == 0 {
		goto av
	}
	Q = az
aw:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 4) != 0 {
		goto ax
	}
ay:
	cv = m.G1
	if cv == 0 {
		goto az
	}
i:
	aB = 1
	cF = m.G1
	if cF == aB {
		v = g
		w = j
		x = aB
		goto a
	}
	goto w
X:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	an = bW
	ao = bY
	ap = bX
	goto Y
c:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = t
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = s
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	goto i
Z:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	k = b5
	goto aa
ab:
	aq = ao
	goto ac
ae:
	ar = b7
	goto af
ag:
	b8 = m.G1
	as = 0
	if base.B2i32(b8 == as)|base.B2i32(k == as) != 0 {
		goto aA
	}
	P = n
aB:
	cb = m.G1
	if cb != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	cc = Fn7582(m, P)
	a = m.M
	b = m.StepsLeft
	at = cc
aD:
	f = at
	goto ah
aA:
	m.StepsLeft = b - 1
	b9 = Fn6024(m)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		q = d
		r = n
		s = B
		t = 0
		goto c
	}
	P = b9
	goto aB
aC:
	at = P
	goto aD
ai:
	m.StepsLeft = b - 1
	ce = Fn6015(m, f, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	cf = m.G1
	if cf == au {
		q = d
		r = f
		s = B
		t = au
		goto c
	}
	o = ce
	goto aj
ak:
	av = cg
	goto al
an:
	m.StepsLeft = b - 1
	ci = Fn6002(m, f, d, 6)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		q = d
		r = f
		s = o
		t = 2
		goto c
	}
	aw = ci
	goto ao
ap:
	cl = *(*int32)(unsafe.Add(a, _consts[47]))
	C = cl
	goto aq
ar:
	m.StepsLeft = b - 1
	cn = Fn10658(m, d, C)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		q = d
		r = f
		s = C
		t = 3
		goto c
	}
	p = cn
	goto as
at:
	ax = base.B2i32(p != 2)
	if p != 2 {
		d = p
		n = f
		B = ax
		goto ad
	}
	ay = ax
	goto au
av:
	cs = *(*int32)(unsafe.Add(a, _consts[32]))
	Q = cs
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5048(m, Q, 25197621, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		q = Q
		r = f
		s = aA
		t = 4
		goto c
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cH = m.G1
	if cH == 2 {
		goto aE
	}
	D = c
	S = 3537
aF:
	cO = m.G1
	cP = m.G1
	if cP == 2 {
		goto aG
	}
	aD = 0
aH:
	if base.B2i32(cO == 0)|base.B2i32(aD == 0) != 0 {
		goto aI
	}
	aE = D
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c8 = m.G1
	if c8 == 1 {
		v = g
		w = j
		x = 2
		goto a
	}
	u = aG
	goto y
aE:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aC)))
	cN = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	D = cM
	S = cN
	goto aF
aL:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = D
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = S
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	aG = 0
	goto j
aG:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aD = cV
	goto aH
aI:
	m.StepsLeft = b - 1
	cW = Fn10654(m, D, S, 2)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aL
	}
	aE = cW
	goto aJ
aK:
	aG = aE
	goto j
z:
	da = m.G1
	if da == 2 {
		goto aM
	}
	E = c
	T = 3553
aN:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aO
	}
	aI = 0
aP:
	if base.B2i32(dh == 0)|base.B2i32(aI == 0) != 0 {
		goto aQ
	}
	aJ = E
aR:
	dr = m.G1
	if dr == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dB = m.G1
	if dB == 1 {
		v = u
		w = j
		x = 3
		goto a
	}
	U = aL
	goto A
aM:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aH)))
	dg = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	E = df
	T = dg
	goto aN
aT:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = E
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = T
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	aL = 0
	goto k
aO:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aI = do
	goto aP
aQ:
	m.StepsLeft = b - 1
	dp = Fn10654(m, E, T, 2)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aT
	}
	aJ = dp
	goto aR
aS:
	aL = aJ
	goto k
B:
	aM = u
	goto C
D:
	aN = dC
	goto E
F:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(i == 4) != 0 {
		goto aU
	}
aV:
	goto G
aU:
	aO = 2
	dF = m.G1
	if dF == aO {
		goto aW
	}
	F = c
	W = 3553
	X = aO
aX:
	dN = m.G1
	if dN == 2 {
		goto aY
	}
	Y = 0
aZ:
	dU = m.G1
	aP = 0
	if base.B2i32(dU == aP)|base.B2i32(Y == aP) != 0 {
		goto a0
	}
a1:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(Y == 1) != 0 {
		goto a2
	}
a3:
	dZ = m.G1
	if dZ == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d9 = m.G1
	if d9 == 1 {
		v = u
		w = U
		x = 4
		goto a
	}
	goto aV
aW:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(V)))
	dL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	F = dK
	W = dL
	X = dM
	goto aX
m:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = aR
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = F
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	goto l
aY:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	Y = dT
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn10670(m, F)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		aR = 0
		goto m
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	dX = Fn10674(m, F, W, X)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	dY = m.G1
	if dY == aQ {
		aR = aQ
		goto m
	}
	goto a3
H:
	m.StepsLeft = b
	return c
}
func Fn5173(m *base.Module, l0 int32, l1 int32) {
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
	T = *(*int32)(unsafe.Add(a, _consts[48]))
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
	aK = *(*int32)(unsafe.Add(a, _consts[46]))
	h = aK
	goto n
o:
	W = 1
	m.StepsLeft = b - 1
	aM = Fn12649(m, 25398661, 34, W, h)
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
	aP = Fn12398(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12496(m)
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
	a9 = Fn9523(m, 120)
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
	Fn9374(m, c, G, B, C)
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
	bs = *(*int32)(unsafe.Add(a, _consts[49]))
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
	m.StepsLeft = b - 1
	bL = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bL
	o = f + 8
	p = f
	goto V
W:
	m.StepsLeft = b - 1
	bN = Fn9580(m, o)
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
	bR = Fn7625(m, L, q, I)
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
	Fn5246(m, P, 8, 2)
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
func Fn5368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, d, Z, aa, ab, ac, ad, p, i, e, q, r int32
	var ae, af, ag, ah, ai, aj, ak, j, al, F, s, am, an, ao, ap, aq int32
	var f, ar, as, at, au, av, t, u, k, G, H, aw, ax, ay, az, aA int32
	var aB, aC, I, aD, aE, v, J, aF, aG, aH, w, x, aI, K, aJ, aK int32
	var L, aL, aM, aN, aO, aP, aQ, aR, g, aS, aT, aU, N, aV, c, aW int32
	var O, aX, aY, P, l, aZ, a0, Q, a1, n, a2, y, a3, R, a4, S int32
	var z, T, a5, o, A, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, h, bf, bg, bh int32
	U = m.G1
	if U == 2 {
		goto d
	}
	p = l0
	i = l1
	e = l2
	q = l3
	r = l4
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	j = 0
g:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(j == F) != 0 {
		goto h
	}
	c = i
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	l = p
k:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
	n = c
m:
	a2 = m.G1
	if a2 != 0 {
		goto n
	}
	y = base.B2i32(r&-3 == 0)
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	A = l
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 2) != 0 {
		goto r
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto s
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
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = Z
	i = aa
	e = ab
	q = ac
	r = ad
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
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
	j = ak
	goto g
h:
	s = 0
	am = m.G1
	if am == 2 {
		goto t
	}
	t = i
	u = 20
	k = 27749136
	G = s
	H = s
u:
	aw = m.G1
	if aw == 2 {
		goto v
	}
	I = s
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	w = G
	x = H
y:
	aI = m.G1
	K = 0
	if base.B2i32(aI == K)|base.B2i32(I == K) != 0 {
		goto z
	}
	L = k
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = m.G1
	if aV == 1 {
		B = p
		C = i
		D = e
		E = 0
		goto b
	}
	c = N
	goto i
t:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = ar
	u = as
	k = at
	G = av
	H = au
	goto u
C:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	N = 0
	goto c
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = aC
	goto w
x:
	aE = m.G0
	v = aE - 16
	m.G0 = v
	m.StepsLeft = b - 1
	J = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	aF = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+328)))
	w = aH
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn5625(m, w, t, u, k)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto C
	}
	L = aJ
	goto A
B:
	m.G0 = x + 16
	N = L
	goto c
j:
	O = c + 20
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aX&1 != 0 {
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aY
E:
	l = P
	goto k
D:
	P = O
	goto E
l:
	m.StepsLeft = b - 1
	a0 = Fn5369(m, c, c, e, q)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a1 = m.G1
	if a1 == Q {
		B = l
		C = c
		D = e
		E = Q
		goto b
	}
	n = a0
	goto m
n:
	y = e
	goto o
p:
	if y != 0 {
		goto a
	}
	R = 8
	a4 = m.G0
	S = 16
	z = a4 - S
	m.G0 = z
	m.StepsLeft = b - 1
	T = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	a5 = *(*int32)(unsafe.Add(a, uint32(T+28)))
	o = *(*int32)(unsafe.Add(a, uint32(a5+R)))
	m.G0 = z + S
	*(*int32)(unsafe.Add(a, uint32(l+R))) = o
	if o == 0 {
		goto a
	}
	if o&3 != 0 {
		goto a
	}
	A = o
	goto q
r:
	m.StepsLeft = b - 1
	Fn5618(m, n, A)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = A
		C = n
		D = y
		E = 2
		goto b
	}
	goto a
s:
	m.StepsLeft = b
	return n
}
func Fn5391(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, r, W, X, c, i, Y, Z, aa, ab, ac, ad int32
	var ae, j, af, d, ag, ah, e, ai, s, aj, ak, al, am, an, ao, ap int32
	var k, aq, ar, as, at, au, av, aw, t, ax, ay, f, az, u, aA, aB int32
	var v, aC, aD, aE, aF, aG, aH, w, aI, aJ, aK, aL, aM, x, aN, g int32
	var aO, y, aP, z, A, l, B, aQ, aR, C, aS, D, E, aT, aU, n int32
	var aV, aW, aX, aY, aZ, a0, F, a1, a2, h, o, a3, a4, a5, a6, a7 int32
	var a8, a9, p, ba, G, bb, bc, q, bd, H, be, bf, I, J, bg, bh int32
	var bi, bj, bk, bl, K, bm, bn, bo, L, bp, bq, N, O, P, br, bs int32
	var bt, bu, bv, bw, Q, bx, by, bz int32
	R = m.G1
	if R == 2 {
		goto d
	}
	c = l0
	i = l1
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	j = 0
g:
	af = m.G1
	if af != 0 {
		goto h
	}
	d = base.B2i32(i&64 == 0)
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	e = d
k:
	ai = m.G1
	s = 0
	if base.B2i32(ai == s)|base.B2i32(j == s) != 0 {
		goto l
	}
	g = e
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	y = g
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	E = y
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	n = c
s:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	m.StepsLeft = b
	return
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = W
	i = X
	goto e
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = P
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	m.StepsLeft = b
	return
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	j = ae
	goto g
h:
	d = i
	goto i
j:
	if d != 0 {
		y = d
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	e = ah
	goto k
l:
	aj = m.G1
	if aj == 2 {
		goto w
	}
	k = e
x:
	aq = m.G1
	if aq == 2 {
		goto y
	}
	t = 0
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	f = k
B:
	az = m.G1
	u = 0
	if base.B2i32(az == u)|base.B2i32(t == u) != 0 {
		goto C
	}
	v = f
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G1
	if aN == 1 {
		N = c
		O = e
		P = 0
		goto a
	}
	g = x
	goto m
w:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto x
F:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + w
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + w
	x = 0
	goto b
y:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	t = aw
	goto z
A:
	m.StepsLeft = b - 1
	ay = Fn12424(m, k)
	a = m.M
	b = m.StepsLeft
	f = ay
	goto B
C:
	m.StepsLeft = b - 1
	aA = Fn12459(m, f)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto F
	}
	v = aA
	goto D
E:
	x = v
	goto b
n:
	if g < 0 {
		E = g
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return
p:
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if z != 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
G:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != 0 {
		goto I
	}
	D = z
J:
	m.StepsLeft = b - 1
	Fn12705(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto H
I:
	l = 0
	B = A
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+l)))
	m.StepsLeft = b - 1
	Fn12705(m, aR)
	a = m.M
	b = m.StepsLeft
	C = B - 1
	if C != 0 {
		l = l + 4
		B = C
		goto K
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = aS
	goto J
r:
	aU = *(*int32)(unsafe.Add(a, _consts[50]))
	n = aU
	goto s
t:
	aW = m.G1
	if aW == 2 {
		goto L
	}
	h = n
	o = 25214682
M:
	a3 = m.G1
	if a3 == 2 {
		goto N
	}
	p = 0
O:
	ba = m.G1
	G = 0
	if base.B2i32(ba == G)|base.B2i32(p == G) != 0 {
		goto P
	}
	q = h
Q:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(p == 1) != 0 {
		goto R
	}
S:
	bf = m.G1
	if bf == 0 {
		goto T
	}
U:
	L = 1
	bp = m.G1
	if bp == L {
		N = n
		O = E
		P = L
		goto a
	}
	goto u
L:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h = a1
	o = a2
	goto M
c:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = J
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = I
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = o
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 8
	goto U
N:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	p = a9
	goto O
P:
	m.StepsLeft = b - 1
	bb = Fn5174(m, h, o)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		I = h
		J = 0
		goto c
	}
	q = bb
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5222(m, q)
	a = m.M
	b = m.StepsLeft
	H = 1
	be = m.G1
	if be == H {
		I = q
		J = H
		goto c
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
}
func Fn5598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, z, A, B, C, D, f, E, F, G, H, l, g, h, u, I int32
	var J, K, L, N, O, P, i, Q, R, c, S, d, j, T, v, U int32
	var w, V, W, x, X, n, Y, Z, e, aa, o, ab, ac, y, ad, ae int32
	var p, af, ag, ah, ai, q, r, s, aj, ak, al, am, an, ao, k, ap int32
	var aq, ar int32
	_ = ag
	t = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	l = l0
	g = l1
	h = l2
	u = t
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	i = t
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	d = l
	j = u
g:
	T = m.G1
	if d != 0 {
		goto h
	}
	v = 1
i:
	if v != 0 {
		goto j
	}
	n = d
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	e = h
m:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	y = n
o:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	p = y
q:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(i == 2) != 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	m.StepsLeft = b
	return
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 16
	D = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = E
	g = H
	h = F
	u = G
	goto c
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = s
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = b
	return
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	i = P
	goto e
f:
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	S = *(*int32)(unsafe.Add(a, _consts[48]))
	d = base.B2i32(base.B2i32(S != 0) == 0)
	j = c
	goto g
h:
	v = T
	goto i
j:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(i == w) != 0 {
		goto u
	}
	x = d
v:
	X = m.G1
	if X == 0 {
		goto w
	}
	n = x
	goto k
u:
	m.StepsLeft = b - 1
	V = Fn10177(m, 2803, j)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		q = d
		r = h
		s = 0
		goto a
	}
	x = V
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[46]))
	e = Z
	goto m
n:
	o = 1
	m.StepsLeft = b - 1
	ab = Fn12649(m, 25378502, 8, o, e)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == o {
		q = n
		r = e
		s = o
		goto a
	}
	y = ab
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = ae
	goto q
r:
	m.StepsLeft = b - 1
	ag = Fn12409(m, e, g, p)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		q = p
		r = e
		s = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5745(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, al, am, an, ao, ap, A, aq, ar, B, C, as, at, au, av, aw int32
	var ax, ay, r, az, aA, D, aB, h, f, aC, i, aD, E, g, aE, aF int32
	var aG, aH, aI, j, aJ, aK, aL, aM, k, F, G, H, aN, aO, aP, aQ int32
	var aR, aS, aT, I, aU, aV, s, J, K, L, N, O, aW, l, aX, P int32
	var n, Q, o, aY, R, aZ, S, T, U, V, W, a0, t, u, a1, X int32
	var v, a2, a3, a4, a5, a6, a7, a8, a9, p, ba, bb, bc, bd, be, Y int32
	var w, x, Z, bf, aa, d, bg, bh, bi, e, bj, bk, bl, ab, bm, bn int32
	var bo, bp, ac, bq, ad, ae, y, br, af, bs, bt, bu, c, bv, ag, bw int32
	var bx, z, by, ah, bz, ai, aj, bA, bB, bC, bD, bE, bF, ak, bG, bH int32
	var bI int32
	q = 0
	al = m.G1
	if al == 2 {
		goto i
	}
	B = q
	C = q
j:
	as = m.G1
	if as == 2 {
		goto k
	}
	r = q
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	h = B
	f = C
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	i = h
p:
	aD = m.G1
	E = 0
	if base.B2i32(aD == E)|base.B2i32(r == E) != 0 {
		goto q
	}
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	aa = i
t:
	d = aa
b:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	e = d
a:
	bj = m.G1
	if bj != 0 {
		goto v
	}
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if bk == 1 {
		goto w
	}
x:
	if e == 0 {
		goto y
	}
	ac = e + 328
z:
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bq
A:
	ae = ad
B:
	y = ae
C:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 1) != 0 {
		goto D
	}
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
i:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	ar = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = aq
	C = ar
	goto j
c:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aj
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	m.StepsLeft = b
	return
k:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	r = ay
	goto l
m:
	aA = m.G0
	D = aA - 16
	m.G0 = D
	aB = *(*int32)(unsafe.Add(a, _consts[38]))
	h = aB
	f = D
	goto n
o:
	if h != 0 {
		d = h
		goto b
	}
	i = f + 8
	goto p
q:
	g = 0
	aE = m.G1
	if aE == 2 {
		goto H
	}
	k = i
	F = g
	G = g
	H = g
I:
	aN = m.G1
	if aN == 2 {
		goto J
	}
	I = g
K:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	P = g
	n = F
	Q = G
	o = H
M:
	aY = m.G1
	if aY == 0 {
		goto N
	}
	u = Q
O:
	a1 = m.G1
	X = 0
	if base.B2i32(a1 == X)|base.B2i32(I == X) != 0 {
		goto P
	}
d:
	a3 = m.G1
	if a3 == 0 {
		goto Q
	}
e:
	bd = m.G1
	if bd == 1 {
		ai = i
		aj = 0
		goto c
	}
	goto r
H:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = aJ
	F = aM
	G = aK
	H = aL
	goto I
R:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = v
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	goto e
J:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	I = aT
	goto K
L:
	aV = m.G0
	s = aV - 16
	m.G0 = s
	J = *(*int32)(unsafe.Add(a, _consts[39]))
	K = *(*int32)(unsafe.Add(a, _consts[38]))
	if K != 0 {
		l = K
		goto f
	}
	m.StepsLeft = b - 1
	L = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if O == N {
		l = N
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(O+12)))
	l = aW
f:
	aX = *(*int32)(unsafe.Add(a, uint32(J+44)))
	P = base.B2i32(l != aX)
	n = s
	Q = l
	o = J
	goto M
N:
	if P == 0 {
		goto S
	}
	T = *(*int32)(unsafe.Add(a, _consts[38]))
	if T != 0 {
		t = T
		goto g
	}
	m.StepsLeft = b - 1
	U = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = U
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if W == V {
		t = V
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W+12)))
	t = a0
g:
	u = t
	goto O
S:
	R = o + 48
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	goto d
P:
	v = 0
	m.StepsLeft = b - 1
	Fn11449(m, u, o, v, v, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto R
	}
	goto d
Q:
	m.G0 = n + 16
	goto e
s:
	Y = *(*int32)(unsafe.Add(a, _consts[38]))
	if Y != 0 {
		d = Y
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	x = 0
	if w == x {
		e = x
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if Z == 0 {
		e = x
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	aa = bf
	goto t
u:
	if d == 0 {
		e = d
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[52]))
	if bh != 0 {
		e = d
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d+328)))
	y = bi
	goto C
v:
	ae = e
	goto B
w:
	bl = *(*int32)(unsafe.Add(a, _consts[39]))
	ab = bl + 616
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bm != 0 {
		ac = ab
		goto z
	}
	goto x
y:
	bn = *(*int32)(unsafe.Add(a, _consts[39]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+328)))
	ad = bp
	goto A
D:
	m.StepsLeft = b - 1
	Fn5660(m, y)
	a = m.M
	b = m.StepsLeft
	af = 1
	bs = m.G1
	if bs == af {
		ai = y
		aj = af
		goto c
	}
	goto E
F:
	bu = *(*int32)(unsafe.Add(a, _consts[38]))
	if bu == 0 {
		goto T
	}
U:
	m.G0 = f + 16
	goto G
T:
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	bv = *(*int32)(unsafe.Add(a, uint32(c+184)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if bv != ag {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+188)))
	bx = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if bw != bx {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10064(m, c, ag)
	a = m.M
	b = m.StepsLeft
h:
	z = c + 48
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = by - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	*(*int32)(unsafe.Add(a, uint32(f+8))) = ah
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if bz == 0 {
		goto V
	}
W:
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10046(m, c+40)
	a = m.M
	b = m.StepsLeft
	goto W
}
func Fn5991(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, x, y, z, A, B, l, C, D, E, b, d, r, F, G, H int32
	var I, J, K, L, f, N, e, O, P, g, h, s, t, Q, u, R int32
	var S, T, v, n, U, i, V, W, w, X, Y, j, Z, aa, ab, o int32
	var p, ac, ad, ae, af, ag, ah, q, ai, aj, ak int32
	k = 0
	x = m.G1
	if x == 2 {
		goto d
	}
	b = l0
	d = l1
	r = k
e:
	F = m.G1
	if F == 2 {
		goto f
	}
	f = k
g:
	N = m.G1
	if N != 0 {
		goto h
	}
	e = base.B2i32(b == 0)
i:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto j
	}
	if e != 0 {
		j = e
		goto a
	}
	if b&3 != 0 {
		j = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&2048 != 0 {
		j = g
		goto a
	}
	h = g
	s = base.B2i32(g&16415 != 16389)
k:
	if s != 0 {
		goto l
	}
	t = 1
m:
	if t != 0 {
		goto n
	}
	n = h
o:
	U = m.G1
	if U == 0 {
		goto p
	}
	i = n
q:
	V = m.G1
	if V == 0 {
		goto r
	}
s:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
b:
	Y = m.G1
	if Y == 0 {
		goto u
	}
	j = i
a:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	ab = m.G1
	if ab == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b = C
	d = D
	r = E
	goto e
c:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = c
	return 0
f:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	f = L
	goto g
h:
	e = r
	goto i
j:
	h = e
	s = k
	goto k
l:
	t = O
	goto m
n:
	Q = m.G1
	u = 0
	if base.B2i32(Q == u)|base.B2i32(f == u) != 0 {
		goto y
	}
z:
	S = m.G1
	if S != 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	v = T
B:
	n = v
	goto o
y:
	m.StepsLeft = c - 1
	Fn9529(m, b)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		o = h
		p = 0
		goto c
	}
	goto z
A:
	v = h
	goto B
p:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = n & -16385
	i = base.B2i32(d == 0)
	goto q
r:
	if i != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto s
t:
	m.StepsLeft = c - 1
	Fn5618(m, b, d)
	a = m.M
	c = m.StepsLeft
	w = 1
	X = m.G1
	if X == w {
		o = i
		p = w
		goto c
	}
	goto b
u:
	m.StepsLeft = c
	return d
v:
	m.StepsLeft = c - 1
	Fn5192(m, b)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		o = j
		p = 2
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, C, D, E, F, G, g, H, I, J, K, h, c, d, y, L int32
	var N, O, P, Q, R, S, i, T, U, j, k, V, z, W, X, q int32
	var Y, e, Z, f, A, r, s, aa, B, ab, t, l, ac, n, o, ad int32
	var ae, af, u, v, w, ag, ah, ai, aj, ak, al, p, am, an, ao int32
	x = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	h = l0
	c = l1
	d = l2
	y = x
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	i = x
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	k = y
i:
	V = m.G1
	z = 0
	if base.B2i32(V == z)|base.B2i32(i == z) != 0 {
		goto j
	}
	q = h
k:
	Y = m.G1
	if Y != 0 {
		goto l
	}
	e = q & -3
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	r = e
	s = c
o:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	t = r
	l = s
c:
	ac = m.G1
	if ac == 0 {
		goto r
	}
	n = t
	o = l
a:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	af = m.G1
	if af == 0 {
		goto u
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
	h = H
	c = K
	d = I
	y = J
	goto e
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = w
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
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
	i = S
	goto g
h:
	U = m.G0
	j = U - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	k = j
	goto i
j:
	m.StepsLeft = b - 1
	W = Fn11047(m, 2, k)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		u = h
		v = c
		w = 0
		goto b
	}
	q = W
	goto k
l:
	e = q
	goto m
n:
	if e == 0 {
		goto v
	}
	if d == 0 {
		n = e
		o = c
		goto a
	}
	if d&3 != 0 {
		n = e
		o = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&2048 != 0 {
		n = f
		o = c
		goto a
	}
	A = 2
	if f&16415 != 16389 {
		t = f
		l = A
		goto c
	}
	r = f
	s = A
	goto o
v:
	t = e
	l = 0
	goto c
p:
	m.StepsLeft = b - 1
	Fn9529(m, d)
	a = m.M
	b = m.StepsLeft
	B = 1
	ab = m.G1
	if ab == B {
		u = r
		v = s
		w = B
		goto b
	}
	goto q
r:
	m.G0 = k + 16
	m.StepsLeft = b
	return l
s:
	m.StepsLeft = b - 1
	Fn5192(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		u = n
		v = o
		w = 2
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, D, E, F, G, H, g, I, J, K, L, h, q, c, z, N int32
	var O, P, Q, R, S, T, i, U, V, j, d, k, W, A, X, Y int32
	var r, Z, e, aa, f, B, s, t, ab, C, ac, u, l, ad, n, o int32
	var ae, af, ag, v, w, x, ah, ai, aj, ak, al, am, p, an, ao, ap int32
	y = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	h = l0
	q = l1
	c = l2
	z = y
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	i = y
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	d = q
	k = z
i:
	W = m.G1
	A = 0
	if base.B2i32(W == A)|base.B2i32(i == A) != 0 {
		goto j
	}
	r = h
k:
	Z = m.G1
	if Z != 0 {
		goto l
	}
	e = r & -3
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	s = e
	t = d
o:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	u = s
	l = t
c:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	n = u
	o = l
a:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	ag = m.G1
	if ag == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	h = I
	q = L
	c = J
	z = K
	goto e
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = x
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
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
	V = m.G0
	j = V - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	d = 0
	k = j
	goto i
j:
	m.StepsLeft = b - 1
	X = Fn11047(m, 2, k)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		v = h
		w = d
		x = 0
		goto b
	}
	r = X
	goto k
l:
	e = r
	goto m
n:
	if e != 0 {
		u = e
		l = d
		goto c
	}
	if c == 0 {
		n = e
		o = d
		goto a
	}
	if c&3 != 0 {
		n = e
		o = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&2048 != 0 {
		n = f
		o = d
		goto a
	}
	B = 2
	if f&16415 != 16389 {
		u = f
		l = B
		goto c
	}
	s = f
	t = B
	goto o
p:
	m.StepsLeft = b - 1
	Fn9529(m, c)
	a = m.M
	b = m.StepsLeft
	C = 1
	ac = m.G1
	if ac == C {
		v = s
		w = t
		x = C
		goto b
	}
	goto q
r:
	m.G0 = k + 16
	m.StepsLeft = b
	return l
s:
	m.StepsLeft = b - 1
	Fn5192(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		v = n
		w = o
		x = 2
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, G, H, I, J, K, c, L, N, O, P, Q, R, f, g, h int32
	var u, v, w, S, T, U, V, W, X, Y, n, Z, aa, o, ab, i int32
	var j, p, ac, x, ad, ae, q, af, k, ag, r, ah, l, s, ai, aj int32
	var y, ak, z, al, A, t, am, B, C, an, D, E, F, ao, ap, aq int32
	var ar, as, at, d, au, av, aw int32
	e = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	f = l0
	g = l1
	h = l2
	u = e
	v = e
	w = e
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	n = e
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	i = u
	j = v
	p = w
h:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(n == x) != 0 {
		goto i
	}
	q = f
j:
	af = m.G1
	if af != 0 {
		goto k
	}
	k = base.B2i32(q == 0)
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	l = k
	s = i
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	z = g
p:
	al = m.G1
	if z != 0 {
		goto q
	}
	A = 1
r:
	if A == 0 {
		C = l
		goto s
	}
	t = l
a:
	am = m.G1
	if am == 0 {
		goto t
	}
	B = t
u:
	C = B
s:
	an = m.G1
	if an == 0 {
		goto v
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
	f = L
	g = R
	h = N
	u = O
	v = P
	w = Q
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 24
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
	n = Y
	goto f
g:
	aa = m.G0
	o = aa - 16
	m.G0 = o
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	i = ab
	j = o
	p = o + 12
	goto h
i:
	m.StepsLeft = b - 1
	ad = Fn5985(m, i, f, p)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		D = f
		E = i
		F = 0
		goto b
	}
	q = ad
	goto j
k:
	k = q
	goto l
m:
	if k != 0 {
		t = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = base.B2i32(r == 10)
	if r == 10 {
		t = ah
		goto a
	}
	l = 0
	s = r
	goto n
o:
	m.StepsLeft = b - 1
	aj = Fn6177(m, g, s)
	a = m.M
	b = m.StepsLeft
	y = 1
	ak = m.G1
	if ak == y {
		D = l
		E = s
		F = y
		goto b
	}
	z = aj
	goto p
q:
	A = al
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	B = 1
	goto u
v:
	m.G0 = j + 16
	m.StepsLeft = b
	return C
}
func Fn6359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, x, y, z, A, e, B, C, D, E, f, c, d, o, F int32
	var G, H, I, J, K, L, p, N, q, r, O, P, Q, R, s, i int32
	var j, g, t, k, l, S, u, T, U, v, V, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae int32
	n = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	f = l0
	c = l1
	d = l2
	o = n
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	p = n
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	k = c
	l = o
h:
	S = m.G1
	u = 0
	if base.B2i32(S == u)|base.B2i32(p == u) != 0 {
		goto i
	}
	v = f
j:
	V = m.G1
	if V == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = B
	c = E
	d = C
	o = D
	goto d
l:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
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
	p = L
	goto f
g:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	if d == q {
		i = r
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O != 45 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, _consts[54]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if R != 0 {
		goto n
	}
	s = r
o:
	i = s
b:
	j = c & 503316480
	if j != 335544320 {
		goto p
	}
	g = 3
a:
	t = int32(uint32(c) >> 4)
	k = g | (int32(uint32(c)>>5)&128 | (t&2048 | c<<6&64) | t&1024)
	l = i
	goto h
m:
	P = *(*int32)(unsafe.Add(a, _consts[54]))
	i = P
	goto b
n:
	s = Q
	goto o
p:
	if j == 268435456 {
		g = 2
		goto a
	}
	if j != 67108864 {
		g = q
		goto a
	}
	g = 1
	goto a
i:
	m.StepsLeft = b - 1
	T = Fn6283(m, f, k, l, d)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto l
	}
	v = T
	goto j
k:
	m.StepsLeft = b
	return v
}
func Fn6388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, c, d, e, w, aK int32
	var aL, aM, aN, aO, aP, aQ, i, aR, aS, aT, T, f, U, V, aU, W int32
	var aV, X, j, aW, aX, aY, aZ, a0, x, a1, a2, a3, Y, Z, aa, a4 int32
	var a5, a6, a7, a8, a9, ba, ab, bb, bc, ac, bd, k, y, g, be, ad int32
	var ae, bf, bg, bh, af, ag, bi, bj, ah, z, ai, l, A, bk, aj, bl int32
	var bm, ak, bn, n, bo, bp, bq, br, bs, bt, bu, bv, B, bw, bx, by int32
	var al, bz, C, bA, am, bB, bC, an, o, bD, bE, p, q, bF, bG, bH int32
	var bI, bJ, bK, r, bL, bM, bN, bO, s, D, E, F, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, ao, ap, bX, bY, aq, bZ, b0, b1, b2, b3, b4, b5 int32
	var t, b6, b7, b8, ar, as, b9, at, ca, G, au, av, cb, aw, cc, cd int32
	var ce, cf, cg, H, ch, ci, cj, u, I, J, ck, cl, cm, cn, co, cp int32
	var cq, K, cr, ax, cs, ct, L, cu, ay, cv, cw, az, aA, cx, cy, cz int32
	var cA, cB, cC, N, cD, cE, cF, cG, cH, O, P, Q, R, cI, cJ, cK int32
	var cL, cM, cN, v, cO, cP, cQ int32
	S = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	d = l1
	e = l2
	w = S
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	i = S
i:
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto j
	}
	aT = m.G0
	T = aT - 16
	m.G0 = T
	f = T
	U = base.B2i32(2 <= uint32(c))
k:
	if U != 0 {
		goto l
	}
	V = 1
m:
	if V != 0 {
		goto n
	}
	G = c
	au = d
	av = e
o:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 2) != 0 {
		goto p
	}
q:
	cH = m.G1
	if cH == 0 {
		goto r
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
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aG
	d = aJ
	e = aH
	w = aI
	goto g
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = R
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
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
	i = aQ
	goto i
j:
	f = w
	U = w
	goto k
l:
	V = aR
	goto m
n:
	aU = m.G1
	if c != 0 {
		goto s
	}
	W = 1
t:
	if W != 0 {
		goto u
	}
	am = c
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	an = am
x:
	o = an
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	p = d
	q = e
A:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	at = o
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	G = at
	au = p
	av = q
	goto o
s:
	W = aU
	goto t
u:
	aV = m.G1
	X = 0
	if base.B2i32(aV == X)|base.B2i32(i == X) != 0 {
		goto E
	}
	C = c
F:
	bA = m.G1
	if bA == 0 {
		o = C
		goto y
	}
	am = C
	goto v
E:
	j = 0
	aW = m.G1
	if aW == 2 {
		goto G
	}
	Y = j
	Z = j
	aa = j
H:
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	ab = j
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	k = Y
	y = Z
	g = aa
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	l = k
	A = y
N:
	bk = m.G1
	aj = 0
	if base.B2i32(bk == aj)|base.B2i32(ab == aj) != 0 {
		goto O
	}
	ak = A
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
R:
	n = l
b:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		O = c
		P = d
		Q = e
		R = 0
		goto a
	}
	C = al
	goto F
G:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 12
	a0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Y = a1
	Z = a3
	aa = a2
	goto H
T:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	al = 0
	goto c
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ab = ba
	goto J
K:
	bc = m.G0
	ac = bc - 16
	m.G0 = ac
	bd = *(*int32)(unsafe.Add(a, _consts[38]))
	k = 28503040
	y = bd
	g = ac
	goto L
M:
	if y != 0 {
		n = k
		goto b
	}
	m.StepsLeft = b - 1
	ad = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+32)))
	if bf == bh {
		n = k
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[38]))
	if af != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	ag = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	bi = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	ah = bj
V:
	z = ah + 304
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if ai != 0 {
		n = z
		goto b
	}
	l = z
	A = ai
	goto N
U:
	ah = af
	goto V
O:
	m.StepsLeft = b - 1
	bl = Fn6362(m)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto T
	}
	ak = bl
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	goto R
S:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	m.G0 = g + 16
	al = bp
	goto c
w:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	an = bC
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	bE = *(*int32)(unsafe.Add(a, _consts[55]))
	p = bE
	q = f + 12
	goto A
B:
	bG = m.G1
	if bG == 2 {
		goto W
	}
	s = o
	D = p
	E = 1
	F = q
X:
	bP = m.G1
	bQ = m.G1
	if bQ == 2 {
		goto Y
	}
	ao = 0
Z:
	if base.B2i32(bP == 0)|base.B2i32(ao == 0) != 0 {
		goto aa
	}
	aq = s
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = 1
	b9 = m.G1
	if b9 == as {
		O = o
		P = p
		Q = q
		R = as
		goto a
	}
	at = ar
	goto C
W:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = bL
	D = bM
	E = bN
	F = bO
	goto X
ad:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	ar = 0
	goto d
Y:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ao = bW
	goto Z
aa:
	ap = 1
	m.StepsLeft = b - 1
	bX = Fn10879(m, s, D, E, F, ap)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == ap {
		goto ad
	}
	aq = bX
	goto ab
ac:
	ar = aq
	goto d
D:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
p:
	aw = 0
	cc = m.G1
	if cc == 2 {
		goto ae
	}
	u = G
	I = aw
	J = 1
af:
	ck = m.G1
	if ck == 2 {
		goto ag
	}
	K = aw
ah:
	cr = m.G1
	ax = 0
	if base.B2i32(cr == ax)|base.B2i32(K == ax) != 0 {
		goto ai
	}
	L = u
aj:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(K == 1) != 0 {
		goto ak
	}
al:
	cw = m.G1
	if cw == 0 {
		goto am
	}
an:
	cG = m.G1
	if cG == 1 {
		O = G
		P = au
		Q = av
		R = 2
		goto a
	}
	goto q
ae:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(H)))
	ci = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	u = ch
	I = ci
	J = cj
	goto af
e:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aA
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(N))) = az
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	goto an
ag:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	K = cq
	goto ah
ai:
	m.StepsLeft = b - 1
	cs = Fn10812(m, u, I, J)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		az = u
		aA = 0
		goto e
	}
	L = cs
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5222(m, L)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cv = m.G1
	if cv == ay {
		az = L
		aA = ay
		goto e
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aA, aB, aC, aD, aE, e, aF, aG, aH, aI, aJ, L, f, p, q int32
	var N, aK, aL, aM, aN, aO, aP, aQ, r, aR, aS, O, P, aT, Q, R int32
	var aU, S, aV, s, l, t, aW, T, c, aX, aY, aZ, a0, a1, g, a2 int32
	var a3, a4, a5, a6, u, v, U, V, W, a7, a8, a9, ba, bb, bc, bd int32
	var w, be, bf, X, x, y, bg, Y, Z, aa, ab, d, z, A, B, ac int32
	var bh, ad, bi, C, ae, n, D, E, h, F, bj, af, ag, bk, bl, o int32
	var bm, i, bn, ah, bo, ai, bp, aj, ak, bq, br, bs, bt, bu, bv, j int32
	var bw, bx, by, al, bz, G, bA, am, bB, H, an, bC, bD, bE, ao, bF int32
	var bG, bH, bI, bJ, ap, bK, bL, I, aq, bM, bN, bO, bP, bQ, bR, bS int32
	var ar, bT, bU, as, at, J, bV, au, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var av, b4, b5, b6, aw, b7, b8, b9, ax, ay, az, ca, cb, cc, cd, ce int32
	var cf, k, cg, ch, ci int32
	K = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	L = l0
	f = l1
	p = l2
	q = l3
	N = K
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	r = K
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	s = L
	l = f
	t = N
j:
	aW = m.G1
	T = 0
	if base.B2i32(aW == T)|base.B2i32(r == T) != 0 {
		goto k
	}
	G = s
l:
	bA = m.G1
	if bA != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(am+40))))
	H = am
	an = base.B2i32(bB == 255)
n:
	bC = m.G1
	if an|bC == 0 {
		goto o
	}
p:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = aF
	f = aJ
	p = aG
	q = aH
	N = aI
	goto f
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = az
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 20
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
	r = aQ
	goto h
i:
	aS = *(*int32)(unsafe.Add(a, _consts[56]))
	if aS != f {
		goto v
	}
w:
	R = f + 20
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aU + 4
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	s = S
	l = R
	t = aV
	goto j
v:
	O = *(*int32)(unsafe.Add(a, uint32(f+20)))
	P = O + 12
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aT + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	*(*int32)(unsafe.Add(a, uint32(O+8))) = Q
	goto w
k:
	c = 0
	aX = m.G1
	if aX == 2 {
		goto x
	}
	u = p
	v = q
	U = c
	V = c
	W = c
y:
	a7 = m.G1
	if a7 == 2 {
		goto z
	}
	w = c
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	ab = c
	d = U
	z = V
	A = c
	B = W
	ac = c
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	F = d
E:
	bj = m.G1
	af = 0
	if base.B2i32(bj == af)|base.B2i32(w == af) != 0 {
		goto F
	}
G:
	bl = m.G1
	if bl == 0 {
		goto H
	}
	o = F
I:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(w == 1) != 0 {
		goto J
	}
	ai = o
K:
	bp = m.G1
	if bp == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		ax = s
		ay = l
		az = 0
		goto b
	}
	G = al
	goto l
x:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 20
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	u = a2
	v = a3
	U = a4
	V = a6
	W = a5
	goto y
d:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = z
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	al = 0
	goto c
z:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	w = bd
	goto A
B:
	bf = m.G0
	X = 16
	x = bf - X
	m.G0 = x
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	bg = *(*int32)(unsafe.Add(a, uint32(y+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(bg+X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = Z & 2147418113
	ab = base.B2i32(aa == 858980353)
	d = Y
	z = y
	A = aa
	B = x
	ac = Z
	goto C
D:
	if ab != 0 {
		h = d
		goto a
	}
	if A == 1145307137 {
		h = d
		goto a
	}
	if ac&2 == 0 {
		goto M
	}
	n = d
	D = A
N:
	if D == 858980353 {
		h = n
		goto a
	}
	if D == 1145307137 {
		h = n
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if E != 0 {
		o = E
		goto I
	}
	h = E
a:
	F = h
	goto E
M:
	ad = d
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	C = bi & -4
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if ae&2 == 0 {
		ad = C
		goto O
	}
	n = C
	D = ae & 2147418113
	goto N
F:
	ag = 0
	m.StepsLeft = b - 1
	Fn10833(m, 25235191, 2, ag)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aj = F
		ak = ag
		goto d
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	i = 0
	m.StepsLeft = b - 1
	bn = Fn11044(m, z, o, u, v, i, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bo = m.G1
	if bo == ah {
		aj = o
		ak = ah
		goto d
	}
	ai = bn
	goto K
L:
	m.G0 = B + 16
	al = ai
	goto c
m:
	H = l
	an = G
	goto n
o:
	bD = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if t == bD {
		goto t
	}
	goto p
q:
	ao = 0
	bF = m.G1
	if bF == 2 {
		goto P
	}
	I = 10
	aq = ao
Q:
	bM = m.G1
	if bM == 2 {
		goto R
	}
	ar = ao
S:
	bT = m.G1
	if bT == 0 {
		goto T
	}
	J = aq
U:
	bV = m.G1
	au = 0
	if base.B2i32(bV == au)|base.B2i32(ar == au) != 0 {
		goto V
	}
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
Y:
	aw = 1
	b7 = m.G1
	if b7 == aw {
		ax = G
		ay = H
		az = aw
		goto b
	}
	goto r
P:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	I = bK
	aq = bL
	goto Q
Z:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = J
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto Y
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ar = bS
	goto S
T:
	bU = m.G0
	as = bU - 16
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	J = at
	goto U
V:
	m.StepsLeft = b - 1
	Fn11147(m, J, I)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto Z
	}
	goto W
X:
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
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var bk, z, bl, A, bm, B, Y float64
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
	G = t + 8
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
	at = *(*int32)(unsafe.Add(a, _consts[32]))
	k = at
	goto l
m:
	m.StepsLeft = b - 1
	Fn5048(m, k, 25358387, e)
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
	bl = *(*float64)(unsafe.Add(a, uint32(u+h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	A = bl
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
	bm = *(*float64)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = bm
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
	N = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = N
	aQ = *(*int32)(unsafe.Add(a, _consts[37]))
	o = N
	p = aQ
	x = w
	goto A
B:
	m.StepsLeft = b - 1
	aS = Fn5613(m, o, p, 4, 20)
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
	Fn10572(m, c)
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
func Fn6957(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, d, w, x, y int32
	var z, ai, aj, ak, al, am, an, ao, o, ap, aq, A, ar, B, C, D int32
	var p, g, h, e, as, at, q, au, E, r, av, aw, ax, ay, az, F int32
	var aA, aB, G, H, aC, aD, aE, aF, aG, aH, aI, I, aJ, aK, J, aL int32
	var k, i, aM, aN, K, aO, aP, aQ, aR, aS, aT, aU, aV, aW, L, aX int32
	var aY, aZ, N, a0, l, a1, a2, a3, a4, a5, a6, a7, O, a8, a9, s int32
	var n, ba, bb, bc, bd, be, bf, bg, P, bh, bi, Q, bj, R, bk, bl int32
	var bm, bn, bo, bp, bq, br, S, bs, bt, bu, T, bv, bw, t, U, bx int32
	var V, u, v, by, bz, W, X, bA, bB, bC, bD, bE, bF, j, bG, bH int32
	var bI int32
	c = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	d = l0
	w = c
	x = c
	y = c
	z = c
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	o = c
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	D = c
	p = w
	g = x
	h = y
	e = z
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	q = p
k:
	au = m.G1
	E = 0
	if base.B2i32(au == E)|base.B2i32(o == E) != 0 {
		goto l
	}
	l = d
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
o:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	t = l
	U = q
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	V = g
u:
	u = t
	v = V
a:
	by = m.G1
	if by == 0 {
		goto v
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
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = ad
	w = ah
	x = ae
	y = af
	z = ag
	goto e
b:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = X
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 20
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
	o = ao
	goto g
h:
	aq = m.G0
	A = aq - 16
	m.G0 = A
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(uint32(ar)>>8) & 127
	C = B - 36
	D = base.B2i32(uint32(C) <= 4)
	p = C
	g = 28
	h = A
	e = B
	goto i
j:
	if D != 0 {
		t = d
		U = p
		goto s
	}
	at = base.B2i32(e == 103)
	if e == 103 {
		u = d
		v = g
		goto a
	}
	q = at
	goto k
l:
	r = 0
	av = m.G1
	if av == 2 {
		goto w
	}
	G = r
	H = r
x:
	aC = m.G1
	if aC == 2 {
		goto y
	}
	I = r
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	k = G
	i = H
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
D:
	aN = m.G1
	K = 0
	if base.B2i32(aN == K)|base.B2i32(I == K) != 0 {
		goto E
	}
F:
	aP = m.G1
	if aP == 0 {
		goto G
	}
H:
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
		W = d
		X = 0
		goto b
	}
	l = N
	goto m
w:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	aB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = aB
	H = aA
	goto x
J:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = k
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 8
	N = 0
	goto c
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	I = aI
	goto z
A:
	aK = m.G0
	J = aK - 16
	m.G0 = J
	m.StepsLeft = b - 1
	aL = Fn7376(m, e)
	a = m.M
	b = m.StepsLeft
	k = aL
	i = J
	goto B
C:
	if k != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	goto D
E:
	m.StepsLeft = b - 1
	Fn5078(m, 25297126, i)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto J
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = i + 16
	N = k
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	goto o
p:
	a3 = m.G1
	if a3 == 2 {
		goto K
	}
	s = 25207183
	n = h
L:
	ba = m.G1
	if ba == 2 {
		goto M
	}
	P = 0
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
P:
	bj = m.G1
	R = 0
	if base.B2i32(bj == R)|base.B2i32(P == R) != 0 {
		goto Q
	}
R:
	bl = m.G1
	if bl == 0 {
		goto S
	}
T:
	T = 1
	bv = m.G1
	if bv == T {
		W = l
		X = T
		goto b
	}
	goto q
K:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 8
	a7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s = a8
	n = a9
	goto L
U:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(S))) = s
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	goto T
M:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	P = bg
	goto N
O:
	bi = m.G0
	Q = bi - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = n
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5076(m, s, n)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5079(m)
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
	if int32(1)<<(uint(U)%32)&19 != 0 {
		u = t
		v = g
		goto a
	}
	V = 24
	goto u
v:
	bz = *(*int32)(unsafe.Add(a, uint32(u+v)))
	m.G0 = h + 16
	m.StepsLeft = b
	return bz
}
func Fn7013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ab, ac, ad, ae, af, f, ag, ah, ai, s, H, t, aj, ak, al int32
	var am, an, ao, ap, g, aq, ar, I, J, K, as, u, e, d, L, at int32
	var au, h, av, N, aw, ax, i, ay, az, aA, j, aB, aC, aD, aE, aF int32
	var k, aG, aH, aI, O, P, Q, aJ, aK, aL, aM, aN, aO, aP, v, aQ int32
	var aR, w, R, aS, l, n, x, aT, S, aU, aV, c, aW, y, aX, aY int32
	var aZ, T, a0, a1, U, V, W, a2, a3, a4, a5, a6, a7, o, a8, a9 int32
	var ba, X, Y, bb, p, bc, bd, be, bf, bg, bh, bi, bj, z, bk, bl int32
	var bm, bn, bo, bp, bq, br, Z, bs, bt, bu, bv, bw, bx, by, aa, bz int32
	var bA, bB, bC, bD, bE, bF, A, B, C, bG, bH, bI, bJ, bK, bL, q int32
	var bM, bN, bO int32
	var bP, D, bQ, r, bR, E, F float64
	G = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	s = l0
	H = l1
	t = l2
	D = float64(0)
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	g = G
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	u = s
	e = H
	d = t
	L = G
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	h = u
m:
	av = m.G1
	N = 0
	if base.B2i32(av == N)|base.B2i32(g == N) != 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	i = h
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	r = D
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	p = d
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = ag
	H = ai
	t = ah
	D = bP
	goto g
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = C
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(q)+12)) = F
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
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
	g = ap
	goto i
j:
	ar = m.G0
	I = ar - 16
	m.G0 = I
	J = (t-1)&-8 + 8
	K = *(*int32)(unsafe.Add(a, uint32(s - -64)))
	as = *(*int32)(unsafe.Add(a, uint32(K+4)))
	u = K
	e = I
	d = J
	L = base.B2i32(uint32(J) < uint32(as))
	goto k
l:
	if L != 0 {
		i = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	au = *(*int32)(unsafe.Add(a, _consts[57]))
	h = au
	goto m
n:
	m.StepsLeft = b - 1
	Fn5048(m, h, 25281075, e)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		A = h
		B = d
		F = D
		C = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	bQ = *(*float64)(unsafe.Add(a, uint32(d+az)))
	r = bQ
	goto s
t:
	j = 0
	aB = m.G1
	if aB == 2 {
		goto y
	}
	E = r
	O = j
	P = j
	Q = j
z:
	aJ = m.G1
	if aJ == 2 {
		goto A
	}
	v = j
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	l = O
	n = P
	x = Q
D:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(v == S) != 0 {
		goto E
	}
	c = l
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	y = n
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
J:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(v == 1) != 0 {
		goto K
	}
a:
	a1 = m.G1
	if a1 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = 1
	bb = m.G1
	if bb == Y {
		A = i
		B = d
		F = r
		C = Y
		goto b
	}
	p = X
	goto u
y:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aF)))
	bR = *(*float64)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = bR
	O = aI
	P = aG
	Q = aH
	goto z
d:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = W
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*float64)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = x
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	X = 0
	goto c
A:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	v = aP
	goto B
C:
	aR = m.G0
	w = aR - 16
	m.G0 = w
	m.StepsLeft = b - 1
	R = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = R
	aS = *(*int32)(unsafe.Add(a, _consts[37]))
	l = R
	n = aS
	x = w
	goto D
E:
	m.StepsLeft = b - 1
	aU = Fn5613(m, l, n, 4, 20)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		U = l
		V = n
		W = 0
		goto d
	}
	c = aU
	goto F
G:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = E
	y = base.B2i32(c == 0)
	goto H
I:
	if y != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aY&8 != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn10572(m, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	a0 = m.G1
	if a0 == T {
		U = c
		V = y
		W = T
		goto d
	}
	goto a
L:
	m.G0 = x + 16
	X = c
	goto c
v:
	bd = m.G1
	if bd == 2 {
		goto M
	}
	z = p
N:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto O
	}
	Z = 0
P:
	if base.B2i32(bk == 0)|base.B2i32(Z == 0) != 0 {
		goto Q
	}
R:
	bt = m.G1
	if bt == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bE = m.G1
	if bE == 1 {
		A = i
		B = p
		F = r
		C = 2
		goto b
	}
	goto w
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	z = bj
	goto N
S:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + aa
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = z
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + aa
	goto e
O:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	Z = br
	goto P
Q:
	m.StepsLeft = b - 1
	Fn8328(m, z)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto S
	}
	goto R
x:
	m.G0 = e + 16
	m.StepsLeft = b
	return p
}
func Fn7071(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, x, y, z, A, B, f, C, D, E, d, g, o, F, G, H int32
	var I, J, K, L, p, N, O, b, h, q, i, r, e, P, Q, R int32
	var S, s, t, u, v, j, k, T, w, U, V, W, X, Y, Z, aa int32
	var ab, l, ac, ad, ae int32
	n = 0
	x = m.G1
	if x == 2 {
		goto a
	}
	d = l0
	g = l1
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
	j = g
	k = o
f:
	T = m.G1
	w = 0
	if base.B2i32(T == w)|base.B2i32(p == w) != 0 {
		goto g
	}
h:
	V = m.G1
	if V == 0 {
		goto i
	}
j:
	m.StepsLeft = c
	return
a:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = C
	g = D
	o = E
	goto b
k:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 12
	m.StepsLeft = c
	return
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
	b = O - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(d+4)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h+86))))
	if q&128 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+80)))
	P = *(*int32)(unsafe.Add(a, uint32(e+40)))
	Q = *(*int32)(unsafe.Add(a, uint32(e+36)))
	R = *(*int32)(unsafe.Add(a, uint32(e+32)))
	S = *(*int32)(unsafe.Add(a, uint32(e+28)))
	s = R
	t = P
	u = Q
	v = S
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	j = b + 12
	k = b
	goto f
l:
	i = *(*int32)(unsafe.Add(a, uint32(h+88)))
	r = 127
	s = int32(uint32(i)>>13) & r
	t = int32(uint32(i) >> 23)
	u = int32(uint32(i)>>20) & 7
	v = int32(uint32(q)>>8) & r
	goto m
g:
	m.StepsLeft = c - 1
	Fn7072(m, d, j)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto k
	}
	goto h
i:
	m.G0 = k + 32
	goto j
}
func Fn7250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, P, Q, R, S, T, g, U, V, W, X, c, o, A, B, Y int32
	var Z, aa, ab, ac, ad, ae, h, af, ag, C, d, i, ah, D, ai, E int32
	var aj, j, e, ak, F, al, am, f, an, ao, ap, G, aq, H, p, ar int32
	var q, I, as, J, at, au, av, aw, ax, r, ay, az, aA, k, s, t int32
	var aB, aC, aD, aE, aF, aG, aH, u, aI, K, aJ, aK, v, aL, L, aM int32
	var aN, N, O, aO, aP, aQ, aR, aS, aT, w, aU, aV, aW, aX, aY, x int32
	var y, z, aZ, a0, a1, a2, a3, a4, l, a5, a6, a7 int32
	n = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	o = l2
	A = n
	B = n
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	h = n
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	d = A
	i = B
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	j = c
	e = i
j:
	ak = m.G1
	F = 0
	if base.B2i32(ak == F)|base.B2i32(h == F) != 0 {
		goto k
	}
	f = j
l:
	an = m.G1
	if an|f != 0 {
		goto m
	}
	p = 2
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	q = p
	I = e
p:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = U
	o = V
	A = X
	B = W
	goto d
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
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
	ag = m.G0
	C = ag - 16
	m.G0 = C
	d = C
	i = base.B2i32(uint32(c-3) <= 4294967293)
	goto h
i:
	if i != 0 {
		q = c
		I = i
		goto p
	}
	D = 1
	if c != D {
		goto t
	}
	E = D
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	j = d + 12
	e = E
	goto j
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = base.B2i32(ai&-3 != 0)
	goto u
k:
	m.StepsLeft = b - 1
	al = Fn9981(m, j)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		x = j
		y = e
		z = 0
		goto a
	}
	f = al
	goto l
m:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	H = f
w:
	p = H
	goto n
v:
	m.StepsLeft = b - 1
	ap = Fn10719(m, o, f, e)
	a = m.M
	b = m.StepsLeft
	G = 1
	aq = m.G1
	if aq == G {
		x = f
		y = e
		z = G
		goto a
	}
	H = ap
	goto w
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return p
q:
	J = 2
	at = m.G1
	if at == J {
		goto x
	}
	k = q
	s = 1
	t = J
y:
	aB = m.G1
	if aB == 2 {
		goto z
	}
	u = 0
A:
	aI = m.G1
	K = 0
	if base.B2i32(aI == K)|base.B2i32(u == K) != 0 {
		goto B
	}
	v = k
C:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(u == 1) != 0 {
		goto D
	}
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
G:
	aX = m.G1
	if aX == 1 {
		x = q
		y = I
		z = 2
		goto a
	}
	goto r
x:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	k = ay
	s = az
	t = aA
	goto y
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = O
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(w))) = N
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	goto G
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
	m.StepsLeft = b - 1
	aJ = Fn10812(m, k, s, t)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		N = k
		O = 0
		goto b
	}
	v = aJ
	goto C
D:
	m.StepsLeft = b - 1
	Fn5222(m, v)
	a = m.M
	b = m.StepsLeft
	L = 1
	aM = m.G1
	if aM == L {
		N = v
		O = L
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7320(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, L, N, O, P, d, Q, R, S, T, U, g, h, y, z int32
	var A, V, W, X, Y, Z, aa, ab, o, ac, ad, p, B, c, q, r int32
	var ae, af, i, s, ag, C, ah, ai, aj, ak, al, j, am, an, ao, ap int32
	var k, t, u, v, aq, ar, as, at, au, av, aw, ax, D, E, ay, az int32
	var F, aA, aB, aC, aD, aE, aF, aG, l, aH, aI, aJ, G, aK, w, aL int32
	var aM, aN, n, aO, H, aP, aQ, x, aR, I, J, aS, aT, aU, aV, aW int32
	var aX, e, aY, aZ, a0 int32
	f = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	g = l0
	h = l1
	y = f
	z = f
	A = f
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	o = f
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	c = y
	q = z
	r = A
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	i = g
	s = q
k:
	ag = m.G1
	C = 0
	if base.B2i32(ag == C)|base.B2i32(o == C) != 0 {
		goto l
	}
	w = i
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	n = w
o:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	x = n
a:
	aR = m.G1
	if aR == 0 {
		goto s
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
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = Q
	h = U
	y = R
	z = S
	A = T
	goto e
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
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
	o = ab
	goto g
h:
	ad = m.G0
	p = ad - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	B = *(*int32)(unsafe.Add(a, uint32(h+96)))
	c = p
	q = base.B2i32(B == 0)
	r = B
	goto i
j:
	if q != 0 {
		x = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[58]))
	i = af
	s = c + 12
	goto k
l:
	ah = m.G1
	if ah == 2 {
		goto t
	}
	k = r
	t = i
	u = 1
	v = s
u:
	aq = m.G1
	ar = m.G1
	if ar == 2 {
		goto v
	}
	D = 0
w:
	if base.B2i32(aq == 0)|base.B2i32(D == 0) != 0 {
		goto x
	}
	F = k
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aK = m.G1
	if aK == 1 {
		I = i
		J = 0
		goto b
	}
	w = G
	goto m
t:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = am
	t = an
	u = ao
	v = ap
	goto u
A:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	G = 0
	goto c
v:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	D = ax
	goto w
x:
	E = 1
	m.StepsLeft = b - 1
	ay = Fn10879(m, k, t, u, v, E)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == E {
		goto A
	}
	F = ay
	goto y
z:
	G = F
	goto c
n:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h+124))))
	if aM != 0 {
		x = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25239476
	aN = *(*int32)(unsafe.Add(a, _consts[59]))
	n = aN
	goto o
p:
	m.StepsLeft = b - 1
	Fn5048(m, n, 25201820, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aP = m.G1
	if aP == H {
		I = n
		J = H
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
}
func Fn7387(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, a8, a9, ba, bb, bc, Q, bd, be, bf, d, ar, as, bg, bh, bi int32
	var bj, bk, bl, bm, w, bn, bo, at, x, o, bp, au, bq, y, av, R int32
	var br, aw, z, bs, bt, bu, bv, bw, A, bx, by, bz, bA, B, ax, ay int32
	var az, bB, bC, bD, bE, bF, bG, bH, S, bI, bJ, T, C, D, U, bK int32
	var aA, bL, bM, E, bN, bO, aB, aC, bP, bQ, aD, bR, aE, aF, bS, aG int32
	var aH, bT, bU, bV, bW, bX, bY, F, bZ, b0, b1, aI, b2, p, b3, aJ int32
	var b4, V, b5, G, b6, b7, b8, b9, ca, q, cb, cc, cd, ce, cf, W int32
	var H, aK, X, aL, cg, ch, ci, cj, ck, cl, cm, Y, cn, aM, Z, aa int32
	var ab, co, aN, cp, cq, j, cr, aO, cs, ct, aP, ac, cu, aQ, cv, cw int32
	var aR, aS, aT, cx, cy, cz, cA, cB, cC, r, cD, cE, cF, aU, aV, cG int32
	var ad, cH, k, l, cI, ae, cJ, cK, cL, cM, cN, af, cO, cP, cQ, I int32
	var J, s, cR, cS, cT, cU, cV, cW, cX, e, cY, aW, ag, cZ, c0, K int32
	var c1, c2, aX, c3, c, c4, c5, t, c6, aY, c7, c8, c9, aZ, n, da int32
	var db, ah, dc, a0, a1, L, dd, de, df, N, dg, u, ai, dh, di, dj int32
	var v, dk, dl, aj, dm, dn, do, ak, dp, a2, a3, a4, dq, dr, ds, a5 int32
	var O, dt, f, g, h, i, du, dv, dw, dx, dy, dz, al, dA, dB, dC int32
	var a6, dD, a7, am, dE, an, ao, ap, dF, dG, dH, dI, dJ, dK, aq, dL int32
	var dM, dN int32
	P = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	d = l0
	ar = P
	as = P
l:
	bg = m.G1
	if bg == 2 {
		goto m
	}
	w = P
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	x = ar
	o = as
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	R = x
r:
	br = m.G1
	aw = 0
	if base.B2i32(br == aw)|base.B2i32(w == aw) != 0 {
		goto s
	}
	p = R
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	V = d
v:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(w == 1) != 0 {
		goto w
	}
	ad = p
x:
	cH = m.G1
	if cH == 0 {
		am = ad
		goto e
	}
	k = V
	l = ad
b:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(w == 2) != 0 {
		goto y
	}
	a7 = l
z:
	am = a7
e:
	dE = m.G1
	if dE == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	be = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	d = bd
	ar = bf
	as = be
	goto l
c:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = ap
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = o
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	m.StepsLeft = b
	return 0
m:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	w = bm
	goto n
o:
	bo = m.G0
	at = bo - 16
	m.G0 = at
	x = base.B2i32(d == 0)
	o = at
	goto p
q:
	if x != 0 {
		k = d
		l = x
		goto b
	}
	au = d & 3
	if au != 0 {
		k = d
		l = au
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	y = bq & 31
	if 28 < uint32(y) {
		k = d
		l = y
		goto b
	}
	av = base.B2i32(int32(1)<<(uint(y)%32)&268435468 == 0)
	if int32(1)<<(uint(y)%32)&268435468 == 0 {
		k = d
		l = av
		goto b
	}
	R = av
	goto r
s:
	z = 0
	bs = m.G1
	if bs == 2 {
		goto B
	}
	B = d
	ax = z
	ay = z
	az = z
C:
	bB = m.G1
	if bB == 2 {
		goto D
	}
	S = z
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	C = ax
	D = ay
	U = az
G:
	bK = m.G1
	aA = 0
	if base.B2i32(bK == aA)|base.B2i32(S == aA) != 0 {
		goto H
	}
	E = B
I:
	bN = m.G1
	bO = m.G1
	if bO != 0 {
		goto J
	}
	aB = base.B2i32(E == 2)
K:
	if aB != 0 {
		goto L
	}
	aC = 1
M:
	if aC != 0 {
		goto N
	}
	aF = C
O:
	bS = m.G1
	if bS == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b2 = m.G1
	if b2 == 1 {
		an = d
		ao = R
		ap = 0
		goto c
	}
	p = aI
	goto t
B:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	by = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = bx
	ax = bz
	ay = bA
	az = by
	goto C
g:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aH
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = C
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	aI = 0
	goto f
D:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	S = bH
	goto E
F:
	bJ = m.G0
	T = bJ - 16
	m.G0 = T
	C = 2
	D = T + 15
	U = T
	goto G
H:
	m.StepsLeft = b - 1
	bL = Fn10571(m, B, D, 4931)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aG = B
		aH = 0
		goto g
	}
	E = bL
	goto I
J:
	aB = D
	goto K
L:
	aC = bN
	goto M
N:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(S == 1) != 0 {
		goto Q
	}
	aE = C
R:
	aF = aE
	goto O
Q:
	m.StepsLeft = b - 1
	bQ = Fn9525(m, E)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bR = m.G1
	if bR == aD {
		aG = E
		aH = aD
		goto g
	}
	aE = bQ
	goto R
P:
	m.G0 = U + 16
	aI = aF
	goto f
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = base.B2i32(aJ&8223 != 8194)
	if aJ&8223 != 8194 {
		am = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	V = b4
	goto v
w:
	G = 0
	b6 = m.G1
	if b6 == 2 {
		goto S
	}
	W = 25332066
	H = o
	aK = G
	X = G
	aL = G
T:
	cg = m.G1
	if cg == 2 {
		goto U
	}
	Y = G
V:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	aa = aK
	ab = aL
X:
	co = m.G1
	aN = 0
	if base.B2i32(co == aN)|base.B2i32(Y == aN) != 0 {
		goto Y
	}
	j = aa
Z:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
	ac = X
ab:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(Y == 1) != 0 {
		goto ac
	}
ad:
	cw = m.G1
	if cw == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = 1
	cG = m.G1
	if cG == aV {
		an = V
		ao = p
		ap = aV
		goto c
	}
	ad = aU
	goto x
S:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = cb
	H = cf
	aK = cc
	X = cd
	aL = ce
	goto T
i:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aT
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ab
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
	aU = 0
	goto h
U:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	Y = cm
	goto V
W:
	aM = m.G0
	Z = aM - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = H
	aa = aM
	ab = Z
	goto X
Y:
	m.StepsLeft = b - 1
	cp = Fn9523(m, 120)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		aR = aa
		aS = X
		aT = 0
		goto i
	}
	j = cp
	goto Z
aa:
	aO = j + 16
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cs&32 != 0 {
		goto af
	}
	aP = aO
ag:
	ac = aP
	goto ab
af:
	ct = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = ct
	goto ag
ac:
	m.StepsLeft = b - 1
	Fn9374(m, j, ac, W, H)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cv = m.G1
	if cv == aQ {
		aR = j
		aS = ac
		aT = aQ
		goto i
	}
	goto ad
ae:
	m.G0 = ab + 16
	aU = j
	goto h
y:
	ae = 0
	cJ = m.G1
	if cJ == 2 {
		goto ah
	}
	I = k
	J = ae
	s = ae
ai:
	cR = m.G1
	if cR == 2 {
		goto aj
	}
	e = ae
ak:
	cY = m.G1
	aW = 0
	if base.B2i32(cY == aW)|base.B2i32(e == aW) != 0 {
		goto al
	}
	K = I
am:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 1) != 0 {
		goto an
	}
	c = K
ao:
	c4 = m.G1
	if c4 == 0 {
		goto ap
	}
	t = J
aq:
	c6 = m.G1
	if t != 0 {
		goto ar
	}
	aY = 1
as:
	if aY != 0 {
		goto at
	}
	n = t
au:
	da = m.G1
	if da == 0 {
		goto av
	}
	ah = s
aw:
	dc = m.G1
	if dc|ah == 0 {
		goto ax
	}
	L = ah
ay:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 3) != 0 {
		goto az
	}
	N = n
aA:
	dg = m.G1
	if dg == 0 {
		goto aB
	}
	u = N
	ai = L
aC:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 4) != 0 {
		goto aD
	}
	v = ai
aE:
	dk = m.G1
	if dk == 0 {
		goto aF
	}
	aj = u
aG:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 5) != 0 {
		goto aH
	}
	ak = aj
aI:
	dp = m.G1
	if ak != 0 {
		goto aJ
	}
	a2 = 1
aK:
	if a2 == 0 {
		O = c
		goto d
	}
	a3 = ak
	a4 = v
aL:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 6) != 0 {
		goto aM
	}
	a5 = c
aN:
	O = a5
d:
	dt = m.G1
	if dt == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dD = m.G1
	if dD == 1 {
		an = k
		ao = l
		ap = 2
		goto c
	}
	a7 = a6
	goto z
ah:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	cP = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	I = cO
	J = cQ
	s = cP
	goto ai
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = i
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(al))) = f
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = h
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	a6 = 0
	goto j
aj:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	e = cX
	goto ak
al:
	ag = 0
	m.StepsLeft = b - 1
	cZ = Fn10965(m, I, 2865, ag, ag)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		f = I
		g = J
		h = s
		i = ag
		goto a
	}
	K = cZ
	goto am
an:
	m.StepsLeft = b - 1
	c2 = Fn9558(m, K)
	a = m.M
	b = m.StepsLeft
	aX = 1
	c3 = m.G1
	if c3 == aX {
		f = K
		g = J
		h = s
		i = aX
		goto a
	}
	c = c2
	goto ao
ap:
	m.StepsLeft = b - 1
	c5 = Fn4635(m)
	a = m.M
	b = m.StepsLeft
	t = c5
	goto aq
ar:
	aY = c6
	goto as
at:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 2) != 0 {
		goto aP
	}
	aZ = t
aQ:
	n = aZ
	goto au
aP:
	m.StepsLeft = b - 1
	c8 = Fn4631(m)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		f = c
		g = t
		h = s
		i = 2
		goto a
	}
	aZ = c8
	goto aQ
av:
	db = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ah = base.B2i32(db != 1)
	goto aw
ax:
	m.StepsLeft = b - 1
	a0 = Fn4570(m, n)
	a = m.M
	b = m.StepsLeft
	a1 = base.B2i32(a0 == 0)
	if a0 == 0 {
		u = n
		ai = a1
		goto aC
	}
	L = a1
	goto ay
az:
	m.StepsLeft = b - 1
	de = Fn9506(m, c)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		f = c
		g = n
		h = L
		i = 3
		goto a
	}
	N = de
	goto aA
aB:
	if N == 0 {
		a3 = N
		a4 = L
		goto aL
	}
	O = c
	goto d
aD:
	m.StepsLeft = b - 1
	di = Fn4575(m, c)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		f = c
		g = u
		h = ai
		i = 4
		goto a
	}
	v = di
	goto aE
aF:
	dl = base.B2i32(u == v)
	if u == v {
		O = c
		goto d
	}
	aj = dl
	goto aG
aH:
	m.StepsLeft = b - 1
	dn = Fn9506(m, c)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		f = c
		g = aj
		h = v
		i = 5
		goto a
	}
	ak = dn
	goto aI
aJ:
	a2 = dp
	goto aK
aM:
	m.StepsLeft = b - 1
	dr = Fn9652(m, c)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		f = c
		g = a3
		h = a4
		i = 6
		goto a
	}
	a5 = dr
	goto aN
aO:
	a6 = O
	goto j
A:
	m.G0 = o + 16
	m.StepsLeft = b
	return am
}
func Fn7399(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aD, aE, aF, aG, aH, u, aI, aJ, aK, aL, f, d, Y, Z, aM int32
	var aN, aO, aP, aQ, aR, aS, I, aT, aU, aa, v, n, aV, aW, ab, aX int32
	var J, w, x, aY, ac, K, aZ, a0, a1, a2, a3, L, a4, a5, a6, y int32
	var z, o, a7, a8, a9, ba, bb, bc, bd, e, be, ad, N, bf, bg, A int32
	var bh, bi, ae, bj, c, bk, bl, p, bm, af, bn, bo, bp, ag, l, bq int32
	var br, O, bs, ah, ai, B, bt, bu, bv, C, bw, q, P, bx, by, bz int32
	var r, bA, bB, Q, bC, bD, bE, R, bF, aj, ak, al, bG, bH, bI, am int32
	var D, bJ, g, h, i, j, bK, bL, bM, bN, bO, bP, S, bQ, bR, bS int32
	var an, bT, T, bU, k, ao, bV, ap, s, E, bW, aq, U, bX, ar, as int32
	var at, V, au, bY, bZ, av, t, F, b0, aw, W, b1, ax, ay, X, b2 int32
	var az, b3, b4, aA, aB, aC, b5, b6, b7, b8, b9, ca, G, cb, cc, cd int32
	H = 0
	aD = m.G1
	if aD == 2 {
		goto j
	}
	f = l0
	d = l1
	Y = H
	Z = H
k:
	aM = m.G1
	if aM == 2 {
		goto l
	}
	I = H
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	v = Y
	n = Z
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	x = v
q:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(I == ac) != 0 {
		goto r
	}
	T = d
s:
	bU = m.G1
	if bU == 0 {
		V = T
		au = x
		goto t
	}
	k = T
	ao = x
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	at = k
w:
	V = at
	au = ao
t:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	X = au
y:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(I == 1) != 0 {
		goto z
	}
A:
	b4 = m.G1
	if b4 == 0 {
		goto B
	}
	m.StepsLeft = b
	return
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = aI
	d = aL
	Y = aJ
	Z = aK
	goto k
f:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aC
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = n
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	m.StepsLeft = b
	return
l:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	I = aS
	goto m
n:
	aU = m.G0
	aa = aU - 16
	m.G0 = aa
	v = base.B2i32(d&255 == 14)
	n = aa
	goto o
p:
	if v != 0 {
		w = v
		goto d
	}
	aW = base.B2i32(d == 0)
	if d == 0 {
		w = aW
		goto d
	}
	ab = d & 3
	if ab != 0 {
		w = ab
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aX&31 - 4
	switch J {
	case 0, 16:
		w = J
	default:
		k = d
		ao = J
		goto u
	}
d:
	x = w
	goto q
r:
	K = 0
	aZ = m.G1
	if aZ == 2 {
		goto C
	}
	y = d
	z = K
	o = K
D:
	a7 = m.G1
	if a7 == 2 {
		goto E
	}
	e = K
F:
	be = m.G1
	ad = 0
	if base.B2i32(be == ad)|base.B2i32(e == ad) != 0 {
		goto G
	}
	A = y
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 1) != 0 {
		goto I
	}
	c = A
J:
	bk = m.G1
	if bk == 0 {
		goto K
	}
	p = z
L:
	bm = m.G1
	if p != 0 {
		goto M
	}
	af = 1
N:
	if af != 0 {
		goto O
	}
	l = p
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	O = o
R:
	bs = m.G1
	if bs|O == 0 {
		goto S
	}
	B = O
T:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 3) != 0 {
		goto U
	}
	C = l
V:
	bw = m.G1
	if bw == 0 {
		goto W
	}
	q = C
	P = B
X:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	r = P
Z:
	bA = m.G1
	if bA == 0 {
		goto aa
	}
	Q = q
ab:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
	R = Q
ad:
	bF = m.G1
	if R != 0 {
		goto ae
	}
	aj = 1
af:
	if aj == 0 {
		D = c
		goto e
	}
	ak = R
	al = r
ag:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
	am = c
ai:
	D = am
e:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bT = m.G1
	if bT == 1 {
		aA = d
		aB = x
		aC = 0
		goto f
	}
	T = an
	goto s
C:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	y = a4
	z = a6
	o = a5
	goto D
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = j
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(S))) = g
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = i
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	an = 0
	goto g
E:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	e = bd
	goto F
G:
	N = 0
	m.StepsLeft = b - 1
	bf = Fn10965(m, y, 2865, N, N)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = y
		h = z
		i = o
		j = N
		goto a
	}
	A = bf
	goto H
I:
	m.StepsLeft = b - 1
	bi = Fn9558(m, A)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bj = m.G1
	if bj == ae {
		g = A
		h = z
		i = o
		j = ae
		goto a
	}
	c = bi
	goto J
K:
	m.StepsLeft = b - 1
	bl = Fn4635(m)
	a = m.M
	b = m.StepsLeft
	p = bl
	goto L
M:
	af = bm
	goto N
O:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 2) != 0 {
		goto ak
	}
	ag = p
al:
	l = ag
	goto P
ak:
	m.StepsLeft = b - 1
	bo = Fn4631(m)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		g = c
		h = p
		i = o
		j = 2
		goto a
	}
	ag = bo
	goto al
Q:
	br = *(*int32)(unsafe.Add(a, uint32(l+12)))
	O = base.B2i32(br != 1)
	goto R
S:
	m.StepsLeft = b - 1
	ah = Fn4570(m, l)
	a = m.M
	b = m.StepsLeft
	ai = base.B2i32(ah == 0)
	if ah == 0 {
		q = l
		P = ai
		goto X
	}
	B = ai
	goto T
U:
	m.StepsLeft = b - 1
	bu = Fn9506(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = c
		h = l
		i = B
		j = 3
		goto a
	}
	C = bu
	goto V
W:
	if C == 0 {
		ak = C
		al = B
		goto ag
	}
	D = c
	goto e
Y:
	m.StepsLeft = b - 1
	by = Fn4575(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		g = c
		h = q
		i = P
		j = 4
		goto a
	}
	r = by
	goto Z
aa:
	bB = base.B2i32(q == r)
	if q == r {
		D = c
		goto e
	}
	Q = bB
	goto ab
ac:
	m.StepsLeft = b - 1
	bD = Fn9506(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		g = c
		h = Q
		i = r
		j = 5
		goto a
	}
	R = bD
	goto ad
ae:
	aj = bF
	goto af
ah:
	m.StepsLeft = b - 1
	bH = Fn9652(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = c
		h = ak
		i = al
		j = 6
		goto a
	}
	am = bH
	goto ai
aj:
	an = D
	goto g
v:
	if k == 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	s = k + 4
b:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if E == 0 {
		goto am
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if bW&8220 != 0 {
		goto an
	}
	ar = E
ao:
	as = ar
ap:
	at = as
	goto w
h:
	switch k {
	case 0:
		s = 28506500
		goto b
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if k&1 != 0 {
		goto as
	}
	ap = 28507996
at:
	s = ap
	goto b
ar:
	s = 28506496
	goto b
aq:
	s = 28506492
	goto b
as:
	ap = 28506428
	goto at
am:
	as = 0
	goto ap
an:
	aq = E
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bX&8220 != 0 {
		aq = U
		goto au
	}
	ar = U
	goto ao
x:
	bZ = *(*int32)(unsafe.Add(a, _consts[60]))
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	t = f + 4
c:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F == 0 {
		goto av
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if b0&8220 != 0 {
		goto aw
	}
	ax = F
ax:
	ay = ax
ay:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	X = bZ
	goto y
i:
	switch f {
	case 0:
		t = 28506500
		goto c
	default:
	case 2:
		goto az
	case 6:
		goto aA
	}
	if f&1 != 0 {
		goto aB
	}
	av = 28507996
aC:
	t = av
	goto c
aA:
	t = 28506496
	goto c
az:
	t = 28506492
	goto c
aB:
	av = 28506428
	goto aC
av:
	ay = 0
	goto ay
aw:
	aw = F
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(aw+20)))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if b1&8220 != 0 {
		aw = W
		goto aD
	}
	ax = W
	goto ax
z:
	m.StepsLeft = b - 1
	Fn5048(m, X, 25385976, n)
	a = m.M
	b = m.StepsLeft
	az = 1
	b3 = m.G1
	if b3 == az {
		aA = V
		aB = X
		aC = az
		goto f
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aB, aC, aD, aE, aF, g, aG, aH, aI, aJ, aK, l, c, n, ad int32
	var ae, aL, aM, aN, aO, aP, aQ, aR, I, aS, aT, af, o, aU, J, h int32
	var aV, K, ag, aW, aX, L, ah, aY, aZ, N, ai, a0, a1, aj, p, O int32
	var P, ak, a2, a3, e, al, a4, am, q, d, an, ao, a5, r, a6, ap int32
	var aq, a7, a8, a9, ba, bb, s, bc, bd, be, bf, t, u, v, ar, bg int32
	var bh, bi, bj, bk, bl, bm, w, bn, bo, Q, i, bp, as, bq, br, R int32
	var bs, bt, bu, x, y, bv, bw, at, bx, S, by, bz, bA, T, U, V int32
	var bB, bC, bD, bE, bF, bG, z, bH, bI, bJ, bK, bL, W, bM, bN, au int32
	var bO, bP, bQ, bR, bS, A, bT, bU, bV, bW, B, C, D, av, bX, bY int32
	var bZ, b0, b1, b2, b3, E, b4, b5, X, j, b6, aw, b7, b8, Y, b9 int32
	var ca, cb, F, G, cc, cd, ax, ce, Z, cf, cg, ch, aa, ab, ac, ci int32
	var cj, ck, cl, cm, cn, H, co, cp, cq, ay, cr, cs, az, aA, ct, cu int32
	var cv, cw, cx, cy, k, cz, cA, cB int32
	f = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	l = l0
	c = l1
	n = l2
	ad = f
	ae = f
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	I = f
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	q = ad
	d = ae
	an = f
	ao = f
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	r = l
m:
	a6 = m.G1
	ap = 0
	if base.B2i32(a6 == ap)|base.B2i32(I == ap) != 0 {
		goto n
	}
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	W = r
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
s:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(I == 1) != 0 {
		goto t
	}
u:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	m.StepsLeft = b
	return
f:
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
	l = aG
	c = aH
	n = aI
	ad = aK
	ae = aJ
	goto g
d:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aA
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
	m.StepsLeft = b
	return
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	I = aR
	goto i
j:
	aT = m.G0
	af = aT - 32
	m.G0 = af
	o = 0
	aU = m.G0
	J = aU - 16
	if 174 < uint32(c) {
		goto w
	}
	h = c
x:
	if h == 0 {
		e = o
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aV) <= uint32(h) {
		e = o
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	ag = K + 20
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if aW&1 == 0 {
		goto y
	}
	L = ag
z:
	ah = int32(uint32(h) >> 9)
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(aY) <= uint32(ah) {
		p = o
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aZ+ah<<2)))
	if N == 0 {
		p = o
		goto e
	}
	ai = N + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if a0&1 == 0 {
		goto A
	}
	aj = ai
B:
	p = aj + h&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = J + 12
	O = 0
	if p == O {
		e = O
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if P == 0 {
		e = O
		goto a
	}
	ak = P + 16
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if a2&32 == 0 {
		e = ak
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = a3
a:
	al = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if c&1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	a4 = Fn9966(m, c)
	a = m.M
	b = m.StepsLeft
	am = a4
D:
	q = am
	d = af
	an = al
	ao = base.B2i32(4294967269 < uint32(al&-33-91))
	goto k
w:
	h = int32(uint32(c) >> 4)
	goto x
y:
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	L = aX
	goto z
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = a1
	goto B
C:
	am = c<<8 | 14
	goto D
l:
	if base.B2i32(ao == 0)&base.B2i32(uint32(an-58) < 4294967286) != 0 {
		W = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	r = d + 16
	goto m
n:
	aq = 0
	a7 = m.G1
	if a7 == 2 {
		goto E
	}
	t = c
	u = 25366512
	v = r
	ar = aq
F:
	bg = m.G1
	if bg == 2 {
		goto G
	}
	w = aq
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	i = ar
J:
	bp = m.G1
	as = 0
	if base.B2i32(bp == as)|base.B2i32(w == as) != 0 {
		goto K
	}
	R = u
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	x = t
	y = R
N:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
	S = x
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(w == 2) != 0 {
		goto Q
	}
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
T:
	bK = m.G1
	if bK == 1 {
		az = r
		aA = 0
		goto d
	}
	goto o
E:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	be = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bc
	u = bf
	v = bd
	ar = be
	goto F
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = V
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = T
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	goto T
G:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	w = bm
	goto H
I:
	bo = m.G0
	Q = bo - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = v
	i = Q
	goto J
K:
	m.StepsLeft = b - 1
	bq = Fn9377(m, u, v)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		T = t
		U = u
		V = 0
		goto b
	}
	R = bq
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	m.StepsLeft = b - 1
	bt = Fn5071(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bt
	bu = *(*int32)(unsafe.Add(a, _consts[61]))
	x = i + 8
	y = bu
	goto N
O:
	m.StepsLeft = b - 1
	bw = Fn7625(m, 2, x, y)
	a = m.M
	b = m.StepsLeft
	at = 1
	bx = m.G1
	if bx == at {
		T = x
		U = y
		V = at
		goto b
	}
	S = bw
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5222(m, S)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		T = S
		U = y
		V = 2
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	goto s
t:
	au = 0
	bO = m.G1
	if bO == 2 {
		goto U
	}
	B = c
	C = 25388026
	D = d
	av = au
V:
	bX = m.G1
	if bX == 2 {
		goto W
	}
	E = au
X:
	b4 = m.G1
	if b4 == 0 {
		goto Y
	}
	j = av
Z:
	b6 = m.G1
	aw = 0
	if base.B2i32(b6 == aw)|base.B2i32(E == aw) != 0 {
		goto aa
	}
	Y = C
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
	F = B
	G = Y
ad:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(E == 1) != 0 {
		goto ae
	}
	Z = F
af:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(E == 2) != 0 {
		goto ag
	}
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
aj:
	ay = 1
	cr = m.G1
	if cr == ay {
		az = W
		aA = ay
		goto d
	}
	goto u
U:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = bT
	C = bW
	D = bU
	av = bV
	goto V
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ac
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aa
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	goto aj
W:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	E = b3
	goto X
Y:
	b5 = m.G0
	X = b5 - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = D
	j = X
	goto Z
aa:
	m.StepsLeft = b - 1
	b7 = Fn9377(m, C, D)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aa = B
		ab = C
		ac = 0
		goto c
	}
	Y = b7
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	m.StepsLeft = b - 1
	ca = Fn5071(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ca
	cb = *(*int32)(unsafe.Add(a, _consts[61]))
	F = j + 8
	G = cb
	goto ad
ae:
	m.StepsLeft = b - 1
	cd = Fn7625(m, 2, F, G)
	a = m.M
	b = m.StepsLeft
	ax = 1
	ce = m.G1
	if ce == ax {
		aa = F
		ab = G
		ac = ax
		goto c
	}
	Z = cd
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5222(m, Z)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aa = Z
		ab = G
		ac = 2
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7603(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ad, ae, af, ag, ah, E, ai, aj, c, F, ak, al, am, an, ao int32
	var ap, aq, e, ar, f, as, i, G, H, j, k, at, I, au, av, r int32
	var aw, d, g, ax, J, K, ay, az, aA, aB, aC, s, aD, aE, aF, h int32
	var t, L, aG, aH, aI, aJ, aK, aL, aM, u, aN, aO, l, N, aP, O int32
	var P, aQ, aR, aS, aT, v, aU, Q, aV, aW, R, S, aX, aY, aZ, a0 int32
	var a1, a2, w, a3, a4, a5, T, a6, a7, U, x, a8, a9, n, ba, bb int32
	var bc, y, V, bd, W, be, bf, bg, bh, bi, X, bj, bk, z, Y, bl int32
	var bm, bn, bo, bp, bq, br, Z, bs, bt, A, bu, B, C, bv, aa, bw int32
	var bx, by, bz, bA, bB, bC, bD, ab, bE, bF, bG, bH, bI, o, p, q int32
	var bJ, bK, bL, bM, bN, bO, ac, bP, bQ, bR int32
	D = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	c = l0
	F = D
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	e = D
g:
	ar = m.G1
	if ar != 0 {
		goto h
	}
	f = base.B2i32(c == 0)
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	k = f
k:
	at = m.G1
	I = 0
	if base.B2i32(at == I)|base.B2i32(e == I) != 0 {
		goto l
	}
	r = c
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	d = r
	g = k
b:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	U = d
	x = g
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	n = U
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	y = n
	V = x
x:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 3) != 0 {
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
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = ai
	F = aj
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = q
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = o
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = p
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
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
	e = aq
	goto g
h:
	f = F
	goto i
j:
	if f != 0 {
		d = c
		g = f
		goto b
	}
	if c&3 != 0 {
		d = c
		g = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i&31 != 2 {
		d = c
		g = i
		goto b
	}
	G = 8194
	if i&G == G {
		U = c
		x = i
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if H != -1 {
		goto B
	}
	j = 0
C:
	if j == 0 {
		y = c
		V = j
		goto x
	}
	k = j
	goto k
B:
	j = H
	goto C
l:
	m.StepsLeft = b - 1
	au = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		o = c
		p = k
		q = 0
		goto a
	}
	r = au
	goto m
n:
	m.StepsLeft = b
	return r
o:
	J = 2
	K = 0
	ay = m.G1
	if ay == J {
		goto D
	}
	h = d
	t = J
	L = K
E:
	aG = m.G1
	if aG == 2 {
		goto F
	}
	u = K
G:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto H
	}
	l = base.B2i32(h != 10)
I:
	if l != 0 {
		goto J
	}
	N = 1
K:
	if N != 0 {
		goto L
	}
M:
	aS = m.G1
	if aS == 0 {
		goto N
	}
	v = l
O:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(u == 1) != 0 {
		goto P
	}
Q:
	aW = m.G1
	if aW == 0 {
		goto R
	}
S:
	T = 1
	a6 = m.G1
	if a6 == T {
		o = d
		p = g
		q = T
		goto a
	}
	goto p
D:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = aD
	t = aE
	L = aF
	goto E
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = S
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = R
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
	goto S
F:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	u = aM
	goto G
H:
	l = L
	goto I
J:
	N = aN
	goto K
L:
	aP = m.G1
	O = 0
	if base.B2i32(aP == O)|base.B2i32(u == O) != 0 {
		goto T
	}
U:
	aR = m.G1
	if aR == 0 {
		goto V
	}
	goto M
T:
	P = 0
	m.StepsLeft = b - 1
	Fn5078(m, 25280699, P)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		R = l
		S = P
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	aT = Fn5092(m, h)
	a = m.M
	b = m.StepsLeft
	v = aT
	goto O
P:
	m.StepsLeft = b - 1
	Fn5091(m, h, v, t)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aV = m.G1
	if aV == Q {
		R = v
		S = Q
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a9 = *(*int32)(unsafe.Add(a, _consts[60]))
	n = a9
	goto t
u:
	m.StepsLeft = b - 1
	Fn5048(m, n, 25192562, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		o = n
		p = x
		q = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	W = 0
	be = m.G1
	if be == 2 {
		goto W
	}
	z = y
	Y = W
X:
	bl = m.G1
	if bl == 2 {
		goto Y
	}
	Z = W
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
	B = z
	C = Y
ab:
	bv = m.G1
	aa = 0
	if base.B2i32(bv == aa)|base.B2i32(Z == aa) != 0 {
		goto ac
	}
ad:
	bx = m.G1
	if bx == 0 {
		goto ae
	}
af:
	bH = m.G1
	if bH == 1 {
		o = y
		p = V
		q = 3
		goto a
	}
	goto z
W:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(X)))
	bk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	z = bj
	Y = bk
	goto X
ag:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = C
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	goto af
Y:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	Z = br
	goto Z
aa:
	bt = m.G0
	A = bt - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	bu = *(*int32)(unsafe.Add(a, _consts[60]))
	B = bu
	C = A
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5048(m, B, 25385885, C)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ag
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, at, au, av, aw, ax, h, ay, az, aA, aB, aC, aD, aE, k, n int32
	var j, A, o, B, C, aF, aG, aH, aI, aJ, aK, aL, p, aM, Y, D int32
	var aN, aO, aP, aQ, aR, q, aS, aT, aU, aV, r, E, F, G, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, Z, aa, a4, a5, ab, a6, a7, a8, a9, ba int32
	var bb, bc, s, bd, be, bf, ac, bg, t, bh, u, bi, H, v, bj, I int32
	var l, bk, J, ad, bl, bm, K, ae, bn, bo, L, af, bp, bq, ag, w int32
	var N, O, ah, br, bs, e, g, ai, aj, bt, P, c, x, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, f, d, ak, Q, bG, bH, bI int32
	var bJ, bK, bL, al, bM, bN, R, S, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var am, bW, bX, bY, bZ, b0, b1, b2, b3, an, b4, b5, b6, ao, b7, b8 int32
	var y, b9, ap, ca, cb, cc, cd, ce, cf, aq, cg, ch, T, U, ci, cj int32
	var ck, cl, cm, cn, co, cp, ar, cq, cr, cs, ct, cu, cv, cw, cx, as int32
	var cy, cz, cA, cB, cC, V, W, X, cD, cE, cF, cG, cH, cI, i, cJ int32
	var cK, cL int32
	z = 0
	at = m.G1
	if at == 2 {
		goto l
	}
	k = l0
	n = l1
	j = l2
	A = l3
	o = l4
	B = z
	C = z
m:
	aF = m.G1
	if aF == 2 {
		goto n
	}
	p = z
o:
	aM = m.G1
	Y = 0
	if base.B2i32(aM == Y)|base.B2i32(p == Y) != 0 {
		goto p
	}
	t = B
q:
	bh = m.G1
	if bh != 0 {
		goto r
	}
	u = base.B2i32(t != 10)
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	Q = t
u:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	y = Q
f:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	ap = y
z:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
B:
	cC = m.G1
	if cC == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 28
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = ay
	n = aE
	j = az
	A = aA
	o = aB
	B = aC
	C = aD
	goto m
d:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = X
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = W
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 28
	m.StepsLeft = b
	return 0
n:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	p = aL
	goto o
p:
	D = 0
	aN = m.G1
	if aN == 2 {
		goto D
	}
	r = k
	E = j
	F = D
	G = D
E:
	aW = m.G1
	aX = m.G1
	if aX == 2 {
		goto F
	}
	Z = D
G:
	if base.B2i32(aW == 0)|base.B2i32(Z == 0) != 0 {
		goto H
	}
	ab = r
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = m.G1
	if bg == 1 {
		V = B
		W = C
		X = 0
		goto d
	}
	t = ac
	goto q
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = aS
	E = aT
	F = aU
	G = aV
	goto E
K:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = aa
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	ac = 0
	goto g
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	Z = a3
	goto G
H:
	aa = 0
	m.StepsLeft = b - 1
	a4 = Fn10861(m, r, E, F, G, 10, aa)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto K
	}
	ab = a4
	goto I
J:
	ac = ab
	goto g
r:
	u = C
	goto s
t:
	if u != 0 {
		y = t
		goto f
	}
	H = 2
	if A == 0 {
		y = H
		goto f
	}
	if o < 0 {
		goto L
	}
	ak = o
M:
	if uint32(ak) <= 6 {
		ap = H
		goto z
	}
	Q = H
	goto u
L:
	v = 0
	bj = m.G0
	I = bj - 16
	if 174 < uint32(j) {
		goto N
	}
	l = j
O:
	if l == 0 {
		e = v
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bk) <= uint32(l) {
		e = v
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	ad = J + 20
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if bl&1 == 0 {
		goto P
	}
	K = ad
Q:
	ae = int32(uint32(l) >> 9)
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(bn) <= uint32(ae) {
		w = v
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = *(*int32)(unsafe.Add(a, uint32(bo+ae<<2)))
	if L == 0 {
		w = v
		goto h
	}
	af = L + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if bp&1 == 0 {
		goto R
	}
	ag = af
S:
	w = ag + l&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = I + 12
	N = 0
	if w == N {
		e = N
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if O == 0 {
		e = N
		goto c
	}
	ah = O + 16
	br = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if br&32 == 0 {
		e = ah
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = bs
c:
	g = 12
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ai != 116 {
		goto T
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aj != 111 {
		goto U
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	P = 95 - bt
i:
	if P != 0 {
		f = g
		goto b
	}
	c = e + 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x == 105 {
		goto V
	}
	switch x - 97 {
	case 0:
		goto W
	default:
		f = g
	case 5:
		goto j
	case 7:
		goto X
	case 15:
		goto Y
	case 17:
		goto k
	case 18:
		goto Z
	}
b:
	d = f
a:
	ak = d
	goto M
N:
	l = int32(uint32(j) >> 4)
	goto O
P:
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	K = bm
	goto Q
R:
	bq = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bq
	goto S
T:
	P = 116 - ai
	goto i
U:
	P = 111 - aj
	goto i
k:
	m.StepsLeft = b - 1
	bF = Fn12681(m, 27759112, c)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		f = g
		goto b
	}
	f = 11
	goto b
j:
	m.StepsLeft = b - 1
	bE = Fn12681(m, 27759104, c)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		f = g
		goto b
	}
	d = 10
	goto a
e:
	if x == 105 {
		goto aa
	}
	switch x - 102 {
	case 0:
		goto j
	default:
		f = g
		goto b
	case 12:
		goto k
	}
ab:
	m.StepsLeft = b - 1
	bC = Fn12681(m, 27759088, c)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto e
	}
	d = 8
	goto a
ac:
	m.StepsLeft = b - 1
	bB = Fn12681(m, 27759080, c)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto e
	}
	d = 7
	goto a
ad:
	m.StepsLeft = b - 1
	bA = Fn12681(m, 27759072, c)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto e
	}
	d = 6
	goto a
V:
	m.StepsLeft = b - 1
	bu = Fn12681(m, 27759024, c)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		goto ad
	}
	d = 0
	goto a
Y:
	m.StepsLeft = b - 1
	bz = Fn12681(m, 27759064, c)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		f = g
		goto b
	}
	d = 5
	goto a
X:
	m.StepsLeft = b - 1
	by = Fn12681(m, 27759056, c)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		f = g
		goto b
	}
	d = 4
	goto a
Z:
	m.StepsLeft = b - 1
	bw = Fn12681(m, 27759040, c)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	bx = Fn12681(m, 27759048, c)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto ab
	}
	d = 3
	goto a
W:
	m.StepsLeft = b - 1
	bv = Fn12681(m, 27759032, c)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto ac
	}
	d = 1
	goto a
ae:
	d = 2
	goto a
aa:
	m.StepsLeft = b - 1
	bD = Fn12681(m, 27759096, c)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		f = g
		goto b
	}
	d = 9
	goto a
v:
	bH = m.G1
	if bH == 2 {
		goto af
	}
	R = k
	S = n
ag:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto ah
	}
	am = 0
ai:
	if base.B2i32(bO == 0)|base.B2i32(am == 0) != 0 {
		goto aj
	}
ak:
	bX = m.G1
	if bX == 0 {
		goto al
	}
am:
	ao = 1
	b7 = m.G1
	if b7 == ao {
		V = Q
		W = u
		X = ao
		goto d
	}
	goto w
af:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(al)))
	bN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	R = bM
	S = bN
	goto ag
an:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(an))) = R
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = S
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto am
ah:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	am = bV
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5111(m, R, S, 25176511)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b
	return y
A:
	cb = m.G1
	if cb == 2 {
		goto ao
	}
	T = k
	U = n
ap:
	ci = m.G1
	cj = m.G1
	if cj == 2 {
		goto aq
	}
	ar = 0
ar:
	if base.B2i32(ci == 0)|base.B2i32(ar == 0) != 0 {
		goto as
	}
at:
	cr = m.G1
	if cr == 0 {
		goto au
	}
av:
	cB = m.G1
	if cB == 1 {
		V = ap
		W = u
		X = 2
		goto d
	}
	goto B
ao:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aq)))
	ch = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	T = cg
	U = ch
	goto ap
aw:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(as))) = T
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = U
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	goto av
aq:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ar = cp
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5111(m, T, U, 25253072)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7647(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, E, F, G, d, H, I, J, K, e, f, s, t, L int32
	var N, O, P, Q, R, S, k, T, U, l, c, n, V, u, v, w int32
	var W, X, o, Y, p, Z, aa, g, h, ab, ac, q, ad, x, ae, af int32
	var ag, y, r, ah, z, A, B, ai, aj, ak, al, am, an, i, ao, ap int32
	var aq int32
	j = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	e = l0
	f = l1
	s = j
	t = j
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	k = j
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	c = s
	n = t
h:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(k == u) != 0 {
		goto i
	}
	o = e
j:
	Y = m.G1
	if Y != 0 {
		goto k
	}
	p = base.B2i32(o == 0)
l:
	Z = m.G1
	if Z == 0 {
		goto m
	}
	g = p
	h = f
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	q = g
p:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	af = m.G1
	if af == 0 {
		goto s
	}
t:
	ag = m.G1
	if ag != 0 {
		goto u
	}
	y = 0
v:
	r = y
a:
	ah = m.G1
	if ah == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	e = H
	f = K
	s = I
	t = J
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
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 16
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
	k = S
	goto f
g:
	U = m.G0
	l = U - 16
	m.G0 = l
	c = l
	n = l + 12
	goto h
i:
	v = 0
	w = 1
	m.StepsLeft = b - 1
	W = Fn4464(m, e, 27758756, v, w, n)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == w {
		z = e
		A = f
		B = v
		goto b
	}
	o = W
	goto j
k:
	p = o
	goto l
m:
	if p != 0 {
		r = f
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = aa
	h = 1
	goto n
o:
	switch g {
	case 0:
		goto t
	default:
	case 6:
		r = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25228261
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	ac = *(*int32)(unsafe.Add(a, _consts[32]))
	q = ac
	goto p
q:
	m.StepsLeft = b - 1
	Fn5048(m, q, 27758720, c)
	a = m.M
	b = m.StepsLeft
	x = 1
	ae = m.G1
	if ae == x {
		z = q
		A = h
		B = x
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	y = h
	goto v
w:
	m.G0 = c + 16
	m.StepsLeft = b
	return r
}
func Fn7658(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aa, ab, ac, ad, ae, F, af, ag, c, G, ah, ai, aj, ak, al int32
	var am, an, i, ao, j, ap, H, aq, ar, k, as, I, at, au, l, av int32
	var s, aw, ax, n, ay, az, J, aA, o, aB, K, aC, aD, L, aE, t int32
	var aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, p, q, u, r int32
	var v, N, aQ, g, aR, aS, aT, aU, aV, aW, aX, w, aY, O, x, aZ int32
	var a0, d, a1, a2, P, h, a3, y, z, Q, a4, A, R, a5, S, a6 int32
	var a7, T, U, V, W, a8, a9, ba, bb, bc, bd, f, be, bf, bg, X int32
	var bh, Y, B, bi, C, D, bj, bk, bl, bm, bn, bo, Z, bp, bq, br int32
	E = 0
	aa = m.G1
	if aa == 2 {
		goto h
	}
	c = l0
	G = E
i:
	ah = m.G1
	if ah == 2 {
		goto j
	}
	i = E
k:
	ao = m.G1
	if ao != 0 {
		goto l
	}
	j = base.B2i32(c == 0)
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	k = j
o:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(i == I) != 0 {
		goto p
	}
	l = k
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	s = l
b:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	n = s
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	o = n
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	K = o
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
z:
	L = K
A:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	Y = c
C:
	B = Y
c:
	bi = m.G1
	if bi == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = af
	G = ag
	goto i
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = D
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = C
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	m.StepsLeft = b
	return 0
j:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	i = an
	goto k
l:
	j = G
	goto m
n:
	if j != 0 {
		s = j
		goto b
	}
	H = c & 3
	if H != 0 {
		s = H
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 == 4 {
		B = c
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[62]))
	k = ar
	goto o
p:
	m.StepsLeft = b - 1
	at = Fn7610(m, c, k)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		C = k
		D = 0
		goto a
	}
	l = at
	goto q
r:
	if l != 0 {
		K = l
		goto x
	}
	m.StepsLeft = b
	return 2
s:
	ax = *(*int32)(unsafe.Add(a, _consts[62]))
	n = ax
	goto t
u:
	m.StepsLeft = b - 1
	az = Fn7610(m, c, n)
	a = m.M
	b = m.StepsLeft
	J = 1
	aA = m.G1
	if aA == J {
		C = n
		D = J
		goto a
	}
	o = az
	goto v
w:
	if o != 0 {
		L = o
		goto A
	}
	m.StepsLeft = b
	return 2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 == 4 {
		B = c
		goto c
	}
	goto z
B:
	t = 0
	aF = m.G1
	if aF == 2 {
		goto E
	}
	p = c
	q = 4
	u = 25187715
	r = 3505
	v = t
	N = t
F:
	aQ = m.G1
	if aQ != 0 {
		goto G
	}
	g = 2
H:
	aR = m.G1
	if aR == 2 {
		goto I
	}
	w = t
J:
	aY = m.G1
	O = 0
	if base.B2i32(aY == O)|base.B2i32(w == O) != 0 {
		goto K
	}
	d = v
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	A = q
	R = g
N:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
P:
	a7 = m.G1
	if a7 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G1
	if bh == 1 {
		C = L
		D = 2
		goto a
	}
	Y = X
	goto C
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = W
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 24
	X = 0
	goto d
E:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = aK
	q = aL
	u = aM
	r = aN
	v = aO
	N = aP
	goto F
G:
	g = N
	goto H
I:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	w = aX
	goto J
K:
	x = 0
	m.StepsLeft = b - 1
	aZ = Fn11026(m, p, r, x, x)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		T = q
		U = g
		V = v
		W = x
		goto e
	}
	d = aZ
	goto L
M:
	switch d - 2 {
	case 0, 8:
		Q = g
		goto R
	default:
	}
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	y = g
	z = a2 & 31
g:
	if z != q {
		goto S
	}
	Q = d
R:
	X = Q
	goto d
S:
	m.StepsLeft = b - 1
	a4 = Fn9968(m, r)
	a = m.M
	b = m.StepsLeft
	A = a4
	R = y
	goto N
f:
	P = 1
	h = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(h) <= 5)&(int32(base.Ui32(int32(43))>>(uint(h)%32))&P) == 0 {
		y = h
		z = d&P | 20
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[63])))
	y = h
	z = a3
	goto g
O:
	m.StepsLeft = b - 1
	Fn5114(m, p, u, A, d)
	a = m.M
	b = m.StepsLeft
	S = 1
	a6 = m.G1
	if a6 == S {
		T = A
		U = R
		V = d
		W = S
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b
	return B
}
func Fn7798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, u, v, w, x, y, d, z, A, B, C, D, E, g, i, j int32
	var k, f, n, F, G, H, I, J, K, L, o, N, O, h, P, p int32
	var q, Q, R, b, S, r, s, T, U, V, W, X, Y, Z, aa, e int32
	var ab, ac, ad int32
	var t, ae, af int64
	l = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	k = l3
	f = l4
	n = l
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	o = l
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	h = n
f:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = h
h:
	S = m.G1
	if S == 0 {
		goto i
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
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = z
	i = A
	j = B
	k = C
	f = D
	n = E
	goto b
j:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 24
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
	o = L
	goto d
e:
	O = *(*int32)(unsafe.Add(a, uint32(g+204)))
	h = O
	goto f
g:
	q = 0
	m.StepsLeft = c - 1
	Q = Fn7378(m, h, q, 40, 4)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	b = Q
	goto h
i:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ae = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = af
	*(*int32)(unsafe.Add(a, uint32(b+36))) = j
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	r = g + 208
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	m.StepsLeft = c
	return b
}
func Fn7903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, x, y, z, A, f, B, C, D, E, e, g, h, d, F, G int32
	var H, I, J, K, L, l, N, n, o, O, P, i, Q, R, j, S int32
	var T, p, U, b, V, q, r, W, X, s, t, u, Y, Z, aa, ab int32
	var ac, ad, k, ae, af, ag int32
	var v, ah, ai int64
	w = m.G1
	if w == 2 {
		goto b
	}
	e = l0
	g = l1
	h = l2
	d = l3
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	l = 0
e:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(l == n) != 0 {
		goto f
	}
	i = g
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	j = h
i:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(l == 1) != 0 {
		goto j
	}
	b = j
k:
	V = m.G1
	if V == 0 {
		goto l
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
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = B
	g = C
	h = D
	d = E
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
	k = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 16
	m.StepsLeft = c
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
	o = 0
	m.StepsLeft = c - 1
	O = Fn7782(m, e, g, h, o, d)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		s = g
		t = h
		u = o
		goto a
	}
	i = O
	goto g
h:
	R = *(*int32)(unsafe.Add(a, uint32(e+204)))
	j = R
	goto i
j:
	m.StepsLeft = c - 1
	T = Fn7378(m, j, 11, 32, 4)
	a = m.M
	c = m.StepsLeft
	p = 1
	U = m.G1
	if U == p {
		s = i
		t = j
		u = p
		goto a
	}
	b = T
	goto k
l:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = v
	*(*int64)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2816
	ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	*(*int32)(unsafe.Add(a, uint32(i+32))) = b
	q = e + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W&32767 | X<<15
	m.StepsLeft = c
	return b
}
func Fn7910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, u, v, w, x, d, y, z, A, B, C, D, g, j, k int32
	var f, h, n, E, F, G, H, I, J, K, o, L, N, i, O, p int32
	var P, Q, b, R, q, r, S, T, U, V, W, X, Y, Z, e, aa int32
	var ab, ac int32
	var s, ad, ae, af, ag int64
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	j = l1
	k = l2
	f = l3
	h = l4
	n = l
b:
	E = m.G1
	if E == 2 {
		goto c
	}
	o = l
d:
	L = m.G1
	if L == 0 {
		goto e
	}
	i = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = i
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 24
	x = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = y
	j = z
	k = A
	f = B
	h = C
	n = D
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
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 24
	m.StepsLeft = c
	return 0
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	o = K
	goto d
e:
	N = *(*int32)(unsafe.Add(a, uint32(g+204)))
	i = N
	goto f
g:
	m.StepsLeft = c - 1
	P = Fn7378(m, i, 23, 48, 4)
	a = m.M
	c = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto j
	}
	b = P
	goto h
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = s
	*(*int64)(unsafe.Add(a, uint32(b+12))) = s
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 5888
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	q = g + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S&32767 | T<<15
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ag
	m.StepsLeft = c
	return b
}
func Fn7931(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, w, x, y, z, n, A, B, C, d, q, r, D, E, F int32
	var G, H, I, J, e, K, s, L, N, c, f, O, t, P, Q, R int32
	var S, g, T, u, U, V, W, X, h, Y, Z, aa, ab, ac, o, ad int32
	var ae, i, j, k, af, ag, ah, ai, aj, ak, p, al, am, an int32
	l = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	d = l0
	q = l
	r = l
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	e = l
f:
	K = m.G1
	if K == 0 {
		goto g
	}
	c = q
	f = r
h:
	O = m.G1
	t = 0
	if base.B2i32(O == t)|base.B2i32(e == t) != 0 {
		goto i
	}
j:
	Q = m.G1
	if Q == 0 {
		goto k
	}
	g = f
l:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
n:
	V = m.G1
	if V == 0 {
		goto o
	}
	h = g
p:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(e == 2) != 0 {
		goto q
	}
r:
	aa = m.G1
	if aa == 0 {
		goto s
	}
	o = c
t:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
b:
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 12
	z = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = A
	q = C
	r = B
	goto d
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = k
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
	m.StepsLeft = b
	return
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	e = J
	goto f
g:
	s = d + 128
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	c = s
	f = N
	goto h
i:
	m.StepsLeft = b - 1
	Fn7935(m, d, 15520, 25196971, f, 42)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		i = c
		j = f
		k = 0
		goto a
	}
	goto j
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	g = S
	goto l
m:
	m.StepsLeft = b - 1
	Fn7935(m, d, 15520, 25196971, g, 134)
	a = m.M
	b = m.StepsLeft
	u = 1
	U = m.G1
	if U == u {
		i = c
		j = g
		k = u
		goto a
	}
	goto n
o:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	h = X
	goto p
q:
	m.StepsLeft = b - 1
	Fn7935(m, d, 15520, 25196971, h, 38)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		i = c
		j = h
		k = 2
		goto a
	}
	goto r
s:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = ac
	goto t
u:
	m.StepsLeft = b - 1
	Fn7935(m, d, 15520, 25196971, o, 129)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		i = o
		j = h
		k = 3
		goto a
	}
	goto b
	goto b
}
func Fn7965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, u, v, w, x, y, c, z, A, B, C, D, E, F, g, i int32
	var j, k, f, l, o, G, H, I, J, K, L, N, p, O, P, n int32
	var Q, q, R, S, b, T, r, s, U, V, W, X, Y, Z, aa, ab int32
	var d, ac, ad, ae int32
	var t, af, ag int64
	h = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	k = l3
	f = l4
	l = h
	o = h
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	p = h
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	n = o
f:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = l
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
	f = D
	l = E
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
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
	n = P
	goto f
g:
	m.StepsLeft = e - 1
	R = Fn7378(m, n, 43, 36, 4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ag
	r = g + 208
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b+32))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	m.StepsLeft = e
	return b
}
func Fn7971(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, T, U, V, W, X, e, Y, Z, aa, ab, ac, c, d, f, C int32
	var D, ad, ae, af, ag, ah, ai, aj, p, ak, al, q, r, j, E, g int32
	var am, an, k, ao, F, G, ap, aq, H, s, t, ar, u, as, at, au int32
	var v, av, w, aw, ax, ay, az, aA, l, aB, aC, aD, aE, x, y, I int32
	var J, aF, aG, aH, aI, aJ, aK, aL, K, aM, aN, n, aO, z, A, B int32
	var aP, L, N, aQ, aR, aS, aT, aU, aV, aW, aX, aY, o, aZ, a0, a1 int32
	var O, a2, a3, P, Q, R, S, a4, a5, a6, a7, a8, a9, h, ba, bb int32
	var bc int32
	_ = aQ
	i = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	c = l0
	d = l1
	f = l2
	C = i
	D = i
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	p = i
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	j = C
	E = i
	g = D
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	k = g
l:
	ao = m.G1
	F = 0
	if base.B2i32(ao == F)|base.B2i32(p == F) != 0 {
		goto m
	}
	H = d
n:
	s = H
	t = k
b:
	ar = m.G1
	if ar != 0 {
		goto o
	}
	u = base.B2i32(f == 2)
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	v = c
r:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
a:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = Y
	d = Z
	f = aa
	C = ac
	D = ab
	goto f
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	m.StepsLeft = b
	return
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	p = aj
	goto h
i:
	al = m.G0
	q = al - 16
	m.G0 = q
	r = *(*int32)(unsafe.Add(a, uint32(c+176)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	j = q
	E = base.B2i32(r == 2)
	g = r
	goto j
k:
	if E != 0 {
		s = d
		t = g
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if an == 0 {
		s = d
		t = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+176))) = 2
	k = j + 12
	goto l
m:
	G = 1
	m.StepsLeft = b - 1
	ap = Fn6346(m, G, k, d)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == G {
		P = c
		Q = d
		R = k
		S = 0
		goto c
	}
	H = ap
	goto n
o:
	u = s
	goto p
q:
	if u != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if at == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+180)))
	v = au
	goto r
s:
	w = 0
	aw = m.G1
	if aw == 2 {
		goto v
	}
	x = v
	y = f
	I = w
	J = w
w:
	aF = m.G1
	if aF == 2 {
		goto x
	}
	K = w
y:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	z = y
	A = I
	B = J
A:
	aP = m.G1
	L = 0
	if base.B2i32(aP == L)|base.B2i32(K == L) != 0 {
		goto B
	}
C:
	aS = m.G1
	if aS == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = 1
	a2 = m.G1
	if a2 == O {
		P = v
		Q = u
		R = t
		S = O
		goto c
	}
	goto a
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	x = aB
	y = aC
	I = aE
	J = aD
	goto w
E:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	goto d
x:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	K = aL
	goto y
z:
	aN = m.G0
	n = aN - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	aO = *(*int32)(unsafe.Add(a, _consts[55]))
	z = aO
	A = n + 12
	B = n
	goto A
B:
	N = 1
	m.StepsLeft = b - 1
	aQ = Fn10965(m, x, z, N, A)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == N {
		goto E
	}
	goto C
D:
	m.G0 = B + 16
	goto d
t:
	m.G0 = j + 16
	goto u
}
func Fn7997(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, z, A, B, C, D, d, E, F, G, H, b, e, o, p, I int32
	var J, K, L, N, O, P, q, Q, r, R, f, l, S, T, s, U int32
	var g, V, t, W, X, u, Y, Z, v, h, w, aa, n, x, ab, ac int32
	var y, i, ad, ae, af, ag, ah, ai, aj, j, ak, al, am int32
	k = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	b = l0
	e = l1
	o = k
	p = k
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	q = k
f:
	Q = m.G1
	if Q == 0 {
		goto g
	}
	f = o
	l = p
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	g = l
j:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(q == t) != 0 {
		goto k
	}
	u = e
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	v = f
n:
	h = v
	w = g
o:
	aa = m.G1
	if aa == 0 {
		goto p
	}
	y = w
q:
	i = y
a:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 16
	D = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = E
	e = F
	o = H
	p = G
	goto d
s:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
	m.StepsLeft = c
	return 0
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(b+40)))
	R = *(*int32)(unsafe.Add(a, uint32(b+44)))
	f = r
	l = base.B2i32(uint32(R) <= uint32(r))
	goto h
i:
	if l != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+240))))
	if T&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+32)))
	U = base.B2i32(uint32(s) < 2)
	if uint32(s) < 2 {
		h = f
		w = U
		goto o
	}
b:
	g = -1
	goto j
k:
	m.StepsLeft = c - 1
	W = Fn7996(m, b, e)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto s
	}
	u = W
	goto l
m:
	if u != 0 {
		i = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+40)))
	v = Z
	goto n
p:
	n = h + 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x != 13 {
		i = x
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if uint32(ab) <= uint32(n) {
		goto t
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ac != 10 {
		i = 13
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = h + 2
	y = 10
	goto q
t:
	m.StepsLeft = c
	return 13
r:
	m.StepsLeft = c
	return i
}
func Fn8083(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var k, d, x, e, l, f, y, n, h, z, o, A, B, p, C, D int32
	var q, E, F, r, G, i, j, g, H, s, t, I, u, v, w, b int32
	if l0 == l1 {
		b = 1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = k & 8192
	if d != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = x
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = l & 8192
	if f != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	n = y
e:
	h = 0
	if n != e {
		b = h
		goto a
	}
	if d != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if f != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	p = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if A != C {
		b = h
		goto a
	}
	if d != 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = D
k:
	E = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if f != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	r = F
m:
	G = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if E != G {
		b = h
		goto a
	}
	if e < 4 {
		b = 1
		goto a
	}
	i = 12
	j = e - 4
	g = i
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d == 0 {
		goto o
	}
	s = l0 + i
p:
	t = *(*int32)(unsafe.Add(a, uint32(s+g)))
	if f == 0 {
		goto q
	}
	u = l1 + i
r:
	v = *(*int32)(unsafe.Add(a, uint32(u+g)))
	w = base.B2i32(t == v)
	if t != v {
		b = w
		goto a
	}
	if j != 0 {
		j = j - 1
		g = g + 4
		goto n
	}
	b = w
a:
	m.StepsLeft = c
	return b
b:
	e = int32(uint32(k)>>15) & 127
	goto c
d:
	n = int32(uint32(l)>>15) & 127
	goto e
f:
	o = l0 + 12
	goto g
h:
	p = l1 + 12
	goto i
j:
	q = l0 + 12
	goto k
l:
	r = l1 + 12
	goto m
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = H
	goto p
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	u = I
	goto r
}
func Fn8084(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, as, at, au, av, aw, w, ax, ay, az, k, O, x, aA, aB, aC int32
	var aD, aE, aF, aG, l, aH, aI, P, f, aJ, Q, R, aK, aL, h, aM int32
	var aN, g, S, aO, T, aP, U, aQ, V, i, n, W, aR, aS, y, aT int32
	var aU, aV, aW, aX, z, aY, aZ, a0, j, X, Y, a1, a2, a3, a4, a5 int32
	var a6, a7, Z, a8, aa, a9, o, p, ba, ab, A, bb, bc, d, bd, B int32
	var ac, be, ad, ae, bf, bg, bh, bi, bj, bk, C, bl, bm, bn, af, ag int32
	var bo, ah, D, bp, q, bq, ai, E, br, bs, bt, bu, bv, r, bw, bx int32
	var by, bz, e, s, aj, F, bA, bB, bC, bD, bE, bF, bG, G, bH, bI int32
	var t, bJ, ak, bK, bL, c, bM, H, bN, bO, al, bP, bQ, am, bR, an int32
	var ao, ap, bS, bT, bU, bV, bW, bX, u, bY, bZ, b0, I, b1, aq, ar int32
	var b2, J, K, L, b3, b4, b5, b6, b7, b8, N, b9, ca, cb int32
	v = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	k = l0
	O = v
	x = v
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	l = v
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	f = O
l:
	aJ = m.G1
	Q = 0
	if base.B2i32(aJ == Q)|base.B2i32(l == Q) != 0 {
		goto m
	}
	h = k
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	i = h
	n = x
p:
	W = 1
	aR = m.G1
	if aR|n == 0 {
		D = i<<(uint(W)%32) | W
		goto q
	}
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	ah = i
s:
	D = ah
q:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	q = D
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	aq = q
w:
	ar = aq
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+8))
	az = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = ax
	O = az
	x = ay
	goto h
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = L
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(N))) = J
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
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
	l = aG
	goto j
k:
	aI = m.G0
	P = aI - 16
	m.G0 = P
	f = P
	goto l
m:
	R = 0
	m.StepsLeft = b - 1
	aK = Fn8079(m, k, R)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		J = k
		K = x
		L = R
		goto a
	}
	h = aK
	goto n
o:
	if h == 0 {
		ar = 2
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	g = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if g == 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	if S&31 == 5 {
		U = g
		goto z
	}
d:
	if S&8192 != 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+20)))
	T = aO
B:
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aP
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aQ+36)))
	i = V
	n = base.B2i32(V+1073741824 < 0)
	goto p
A:
	T = g + 12
	goto B
r:
	y = 0
	aT = m.G1
	if aT == 2 {
		goto C
	}
	j = i
	X = y
	Y = y
D:
	a1 = m.G1
	if a1 == 2 {
		goto E
	}
	Z = y
F:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
	o = X
	p = Y
H:
	ba = m.G1
	ab = 0
	if base.B2i32(ba == ab)|base.B2i32(Z == ab) != 0 {
		goto I
	}
	d = o
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = 1
	bo = m.G1
	if bo == ag {
		J = i
		K = n
		L = ag
		goto a
	}
	ah = af
	goto s
C:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	j = aY
	X = aZ
	Y = a0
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
	C = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	af = 0
	goto e
E:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Z = a7
	goto F
G:
	aa = j >> 31
	a9 = *(*int32)(unsafe.Add(a, _consts[8]))
	o = a9
	p = aa ^ j - aa
	goto H
I:
	A = 1
	m.StepsLeft = b - 1
	bb = Fn4186(m, o, A, A)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == A {
		goto L
	}
	d = bb
	goto J
K:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&16384 != 0 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(be))) = p
	ad = B
	ae = 1
N:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ae
	if j < 0 {
		goto O
	}
P:
	af = d
	goto e
M:
	ac = B&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	ad = ac
	ae = p
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = ad & -8193
	goto P
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	q = f + 8
	goto u
v:
	ai = 2
	E = 0
	br = m.G1
	if br == ai {
		goto Q
	}
	e = ai
	s = q
	aj = E
	F = E
R:
	bA = m.G1
	if bA == 2 {
		goto S
	}
	G = E
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	t = aj
V:
	bJ = m.G1
	ak = 0
	if base.B2i32(bJ == ak)|base.B2i32(G == ak) != 0 {
		goto W
	}
	c = t
X:
	bM = m.G1
	if bM != 0 {
		goto Y
	}
	H = base.B2i32(e <= 0)
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
ab:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(G == 1) != 0 {
		goto ac
	}
ad:
	bQ = m.G1
	if bQ == 0 {
		goto ae
	}
b:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		J = q
		K = n
		L = 2
		goto a
	}
	aq = I
	goto w
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	by = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = bw
	s = bz
	aj = bx
	F = by
	goto R
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ao
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	I = 0
	goto c
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	G = bG
	goto T
U:
	bI = *(*int32)(unsafe.Add(a, _consts[31]))
	t = bI
	goto V
W:
	m.StepsLeft = b - 1
	bK = Fn3976(m, t, e)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		an = t
		ao = F
		ap = 0
		goto f
	}
	c = bK
	goto X
Y:
	H = F
	goto Z
aa:
	if H != 0 {
		goto b
	}
	if s == 0 {
		goto b
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3980(m, c, 0, e, s, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	bP = m.G1
	if bP == al {
		an = c
		ao = H
		ap = al
		goto f
	}
	goto ad
ae:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am&-4161537 | e<<15
	I = c
	goto c
af:
	I = c
	goto c
y:
	m.G0 = f + 16
	m.StepsLeft = b
	return ar
}
func Fn8153(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, q, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, r, s, t, g, h, V, n int32
	var u, W, v, X, Y, Z, w, aa, x, ab, o, ac, i, j, ad, y int32
	var ae, af, z, A, B, ag, ah, ai, aj, ak, al, p, am, an, ao int32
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
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	af = m.G1
	if af == 0 {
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
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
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
	if n == 27855904 {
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
	Fn5088(m, h, 27855904)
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
	o = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if o&1 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	ac = Fn9966(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ac
v:
	x = w
	goto w
x:
	m.StepsLeft = b
	return o<<8 | 14
r:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25282144)
	a = m.M
	b = m.StepsLeft
	y = 1
	ae = m.G1
	if ae == y {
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
func Fn8191(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, au, av, aw, ax, ay, i, az, aA, aB, aC, j, e, E, F, aD int32
	var aE, aF, aG, aH, aI, aJ, f, aK, ac, aL, aM, c, aN, aO, G, g int32
	var aP, aQ, ad, k, aR, aS, aT, aU, aV, aW, H, aX, aY, aZ, l, I int32
	var J, a0, a1, a2, a3, a4, a5, a6, K, a7, ae, a8, a9, L, ba, af int32
	var bb, bc, ag, ah, bd, be, bf, bg, bh, bi, N, bj, bk, bl, ai, bm int32
	var bn, h, bo, n, bp, bq, br, bs, bt, o, bu, bv, bw, bx, O, aj int32
	var P, Q, by, bz, bA, bB, bC, bD, bE, p, bF, bG, q, r, d, bH int32
	var ak, bI, bJ, s, bK, al, bL, t, u, bM, bN, am, bO, v, bP, bQ int32
	var bR, an, bS, R, S, T, U, bT, bU, bV, bW, bX, bY, w, bZ, b0 int32
	var b1, ao, b2, V, b3, ap, b4, b5, b6, b7, b8, b9, W, ca, cb, cc int32
	var x, X, Y, cd, ce, cf, cg, ch, ci, cj, Z, ck, aq, cl, cm, aa int32
	var cn, ar, co, cp, as, at, cq, cr, cs, ct, cu, cv, ab, cw, cx, cy int32
	var cz, cA, cB, y, z, A, B, cC, cD, cE, cF, cG, cH, C, cI, cJ int32
	var cK int32
	D = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	j = l0
	e = l1
	E = D
	F = D
h:
	aD = m.G1
	if aD == 2 {
		goto i
	}
	f = D
j:
	aK = m.G1
	ac = 0
	if base.B2i32(aK == ac)|base.B2i32(f == ac) != 0 {
		goto k
	}
	c = E
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	G = e
	g = F
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	k = G
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	h = k
t:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	V = g
v:
	b3 = m.G1
	if V != 0 {
		goto w
	}
	ap = 1
x:
	if ap == 0 {
		goto c
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
c:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	j = az
	e = aC
	E = aA
	F = aB
	goto h
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = B
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	m.StepsLeft = b
	return 0
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	f = aJ
	goto j
k:
	m.StepsLeft = b - 1
	aL = Fn9981(m, e)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		y = e
		z = E
		A = F
		B = 0
		goto a
	}
	c = aL
	goto l
m:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	G = aO
	g = base.B2i32(c == 0)
	goto n
o:
	if g != 0 {
		h = G
		goto t
	}
	if base.B2i32(c&14 == 0)&base.B2i32(174 < uint32(c)) != 0 {
		goto c
	}
	if c&1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aQ = Fn9966(m, c)
	a = m.M
	b = m.StepsLeft
	ad = aQ
D:
	k = ad
	goto p
C:
	ad = c<<8 | 14
	goto D
q:
	aS = m.G1
	if aS == 2 {
		goto E
	}
	l = 25209002
	I = j
	J = k
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	K = 0
H:
	a7 = m.G1
	ae = 0
	if base.B2i32(a7 == ae)|base.B2i32(K == ae) != 0 {
		goto I
	}
	L = l
J:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(K == 1) != 0 {
		goto K
	}
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
N:
	ai = 1
	bm = m.G1
	if bm == ai {
		y = k
		z = c
		A = g
		B = ai
		goto a
	}
	goto r
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	aY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	l = aX
	I = aY
	J = aZ
	goto F
d:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ah
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	goto N
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	K = a6
	goto H
I:
	m.StepsLeft = b - 1
	a8 = Fn9501(m, l)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		ag = l
		ah = 0
		goto d
	}
	L = a8
	goto J
K:
	m.StepsLeft = b - 1
	Fn8091(m, L, I, J)
	a = m.M
	b = m.StepsLeft
	af = 1
	bb = m.G1
	if bb == af {
		ag = L
		ah = af
		goto d
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	n = 0
	bp = m.G1
	if bp == 2 {
		goto O
	}
	O = h
	aj = n
	P = n
	Q = n
P:
	by = m.G1
	if by == 2 {
		goto Q
	}
	p = n
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	r = O
	d = aj
T:
	bH = m.G1
	ak = 0
	if base.B2i32(bH == ak)|base.B2i32(p == ak) != 0 {
		goto U
	}
	s = Q
V:
	bK = m.G1
	if bK == 0 {
		goto W
	}
	t = r
	u = P
X:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(p == 1) != 0 {
		goto Y
	}
	v = t
Z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(p == 2) != 0 {
		goto aa
	}
	an = v
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = m.G1
	if b2 == 1 {
		y = h
		z = c
		A = g
		B = 2
		goto a
	}
	V = ao
	goto v
O:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = bu
	aj = bx
	P = bv
	Q = bw
	goto P
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = U
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = T
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	ao = 0
	goto e
Q:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	p = bE
	goto R
S:
	bG = m.G0
	q = bG - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	r = q + 12
	d = q
	goto T
U:
	m.StepsLeft = b - 1
	bI = Fn9586(m, r)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		R = r
		S = P
		T = Q
		U = 0
		goto b
	}
	s = bI
	goto V
W:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(al+12)))
	t = al
	u = bL
	goto X
Y:
	m.StepsLeft = b - 1
	bN = Fn4575(m, t)
	a = m.M
	b = m.StepsLeft
	am = 1
	bO = m.G1
	if bO == am {
		R = t
		S = u
		T = s
		U = am
		goto b
	}
	v = bN
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn9951(m, s, u, v, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		R = v
		S = u
		T = s
		U = 2
		goto b
	}
	an = bQ
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	ao = base.B2i32(an == 0)
	goto e
w:
	ap = b3
	goto x
y:
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	x = 25209002
	X = j
	Y = h
ae:
	cd = m.G1
	if cd == 2 {
		goto af
	}
	Z = 0
ag:
	ck = m.G1
	aq = 0
	if base.B2i32(ck == aq)|base.B2i32(Z == aq) != 0 {
		goto ah
	}
	aa = x
ai:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(Z == 1) != 0 {
		goto aj
	}
ak:
	cp = m.G1
	if cp == 0 {
		goto al
	}
am:
	cz = m.G1
	if cz == 1 {
		y = h
		z = c
		A = V
		B = 3
		goto a
	}
	goto z
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(W)+8))
	x = ca
	X = cb
	Y = cc
	goto ae
f:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = at
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = as
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	goto am
af:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	Z = cj
	goto ag
ah:
	m.StepsLeft = b - 1
	cl = Fn9501(m, x)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		as = x
		at = 0
		goto f
	}
	aa = cl
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn8091(m, aa, X, Y)
	a = m.M
	b = m.StepsLeft
	ar = 1
	co = m.G1
	if co == ar {
		as = aa
		at = ar
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b
	return c
}
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aj, ak, al, am, an, g, ao, ap, aq, ar, h, i, c, J, as int32
	var at, au, av, aw, ax, ay, d, az, K, L, aA, aB, N, r, s, aC int32
	var O, P, aD, aE, aF, aG, aH, t, aI, aJ, aK, u, e, v, aL, aM int32
	var aN, aO, aP, aQ, aR, w, aS, aT, j, aU, Q, R, aV, aW, k, aX int32
	var aY, x, aZ, a0, S, a1, T, a2, U, V, W, a3, a4, a5, a6, a7 int32
	var a8, y, a9, ba, bb, X, bc, z, bd, A, be, bf, Y, bg, Z, bh int32
	var bi, aa, l, bj, ab, bk, bl, bm, bn, bo, B, bp, bq, br, C, f int32
	var D, bs, bt, bu, bv, bw, bx, by, E, bz, bA, n, bB, ac, ad, bC int32
	var bD, F, bE, bF, G, bG, bH, ae, bI, bJ, af, ag, ah, bK, bL, bM int32
	var bN, bO, bP, H, bQ, bR, bS, bT, bU, ai, bV, bW, bX, o, p, bY int32
	var bZ, b0, b1, b2, b3, q, b4, b5, b6 int32
	_, _ = bH, bV
	I = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	h = l0
	i = l1
	c = l2
	J = I
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	d = I
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = h
	s = J
k:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(d == O) != 0 {
		goto l
	}
	z = r
m:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
	Y = z
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	l = Y
q:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
s:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	h = ao
	i = ar
	c = ap
	J = aq
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	m.StepsLeft = b
	return 0
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	d = ay
	goto i
j:
	K = h + 16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aA = base.B2i32(L&32 == 0)
	if L&32 == 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	N = aB
x:
	r = aA
	s = N
	goto k
w:
	N = K
	goto x
l:
	P = 0
	aD = m.G1
	if aD == 2 {
		goto y
	}
	u = c
	e = s
	v = P
z:
	aL = m.G1
	if aL == 2 {
		goto A
	}
	w = P
B:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	j = u
D:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(w == Q) != 0 {
		goto E
	}
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	k = j
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	x = v
J:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(w == 1) != 0 {
		goto K
	}
	T = k
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		o = r
		p = 0
		goto a
	}
	z = X
	goto m
y:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = aI
	e = aJ
	v = aK
	goto z
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = W
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = V
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	X = 0
	goto b
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	w = aR
	goto B
C:
	if e != 0 {
		k = u
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
	j = aT
	goto D
E:
	R = 0
	m.StepsLeft = b - 1
	Fn5048(m, j, 25235114, R)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		U = j
		V = v
		W = R
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	aY = Fn12688(m, e)
	a = m.M
	b = m.StepsLeft
	x = aY
	goto J
K:
	m.StepsLeft = b - 1
	a0 = Fn9530(m, k, e, x)
	a = m.M
	b = m.StepsLeft
	S = 1
	a1 = m.G1
	if a1 == S {
		U = k
		V = x
		W = S
		goto c
	}
	T = a0
	goto L
M:
	X = T
	goto b
n:
	A = 1
	m.StepsLeft = b - 1
	be = Fn9530(m, c, 25333088, A)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == A {
		o = z
		p = A
		goto a
	}
	Y = be
	goto o
p:
	Z = i + 16
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bh&32 != 0 {
		goto N
	}
	aa = Z
O:
	l = aa
	goto q
N:
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bi
	goto O
r:
	ab = 0
	bk = m.G1
	if bk == 2 {
		goto P
	}
	C = c
	f = l
	D = ab
Q:
	bs = m.G1
	if bs == 2 {
		goto R
	}
	E = ab
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	n = C
U:
	bB = m.G1
	ac = 0
	if base.B2i32(bB == ac)|base.B2i32(E == ac) != 0 {
		goto V
	}
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
	F = n
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
	G = D
aa:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(E == 1) != 0 {
		goto ab
	}
ac:
	bJ = m.G1
	if bJ == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		o = l
		p = 2
		goto a
	}
	goto s
P:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	br = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = bp
	f = bq
	D = br
	goto Q
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ag
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	goto d
R:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	E = by
	goto S
T:
	if f != 0 {
		F = C
		goto Y
	}
	bA = *(*int32)(unsafe.Add(a, _consts[32]))
	n = bA
	goto U
V:
	ad = 0
	m.StepsLeft = b - 1
	Fn5048(m, n, 25235114, ad)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		af = n
		ag = D
		ah = ad
		goto e
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	bF = Fn12688(m, f)
	a = m.M
	b = m.StepsLeft
	G = bF
	goto aa
ab:
	m.StepsLeft = b - 1
	bH = Fn9530(m, F, f, G)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bI = m.G1
	if bI == ae {
		af = F
		ag = G
		ah = ae
		goto e
	}
	goto ac
t:
	ai = 1
	m.StepsLeft = b - 1
	bV = Fn9530(m, c, 25404212, ai)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == ai {
		o = l
		p = 3
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return 0
}
func Fn8271(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, E, F, G, H, k, I, J, K, c, e, p, L, N, O int32
	var P, Q, R, S, l, T, d, U, V, q, r, s, g, h, W, n int32
	var t, X, u, Y, Z, aa, v, ab, w, x, y, i, j, ac, z, ad int32
	var ae, A, B, C, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	l = f
f:
	T = m.G1
	if T != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	W = m.G1
	if W == 0 {
		goto k
	}
l:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
	i = g
	j = h
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = I
	e = K
	p = J
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = S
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
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	if n == 27856108 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5088(m, h, 27856108)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		A = g
		B = h
		C = 0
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
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ab
w:
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x&255 != 127 {
		goto x
	}
	y = int32(uint32(x)>>7)&510 | 1
y:
	m.StepsLeft = b
	return y
v:
	w = v
	goto w
x:
	y = 2
	goto y
r:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25188835)
	a = m.M
	b = m.StepsLeft
	z = 1
	ad = m.G1
	if ad == z {
		A = i
		B = j
		C = z
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, G, H, I, J, k, K, L, N, c, e, p, O, P, Q int32
	var R, S, T, U, l, V, d, W, X, q, r, s, g, h, Y, n int32
	var t, Z, u, aa, ab, ac, v, ad, w, ae, x, y, z, A, i, j int32
	var af, B, ag, ah, C, D, E, ai, aj, ak, al, am, an, o, ao, ap int32
	var aq int32
	f = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	l = f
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
	s = f
	g = e
	h = d
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
l:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(l == u) != 0 {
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
	i = g
	j = h
a:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = K
	e = N
	p = L
	goto d
b:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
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
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	if n == 27856108 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5088(m, h, 27856108)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		C = g
		D = h
		E = 0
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
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad
w:
	ae = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = 127
	y = ae & x
	if y != x {
		goto x
	}
	z = 0
y:
	if y != 0 {
		goto z
	}
	A = 0
A:
	m.StepsLeft = b
	return A
v:
	w = v
	goto w
x:
	z = 6
	goto y
z:
	A = z
	goto A
r:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25188835)
	a = m.M
	b = m.StepsLeft
	B = 1
	ag = m.G1
	if ag == B {
		C = i
		D = j
		E = B
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8273(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, E, F, G, H, I, k, J, K, L, c, e, q, N, O, P int32
	var Q, R, S, T, l, U, d, V, W, r, s, t, g, h, X, n int32
	var u, Y, v, Z, aa, ab, w, ac, x, ad, y, o, z, i, j, ae int32
	var A, af, ag, B, C, D, ah, ai, aj, ak, al, am, p, an, ao, ap int32
	f = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	c = l0
	e = f
	q = f
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	l = f
f:
	U = m.G1
	if U != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	t = f
	g = e
	h = d
j:
	X = m.G1
	if X == 0 {
		goto k
	}
l:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(l == v) != 0 {
		goto m
	}
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
p:
	ab = m.G1
	if ab == 0 {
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
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = J
	e = L
	q = K
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = D
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&31 != 12 {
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
	if n == 27856108 {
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
	Fn5088(m, h, 27856108)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		B = g
		C = h
		D = 0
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
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = ad & 127
	o = 1
	if 126 <= uint32(y-o) {
		goto x
	}
	z = y<<(uint(o)%32) | o
y:
	m.StepsLeft = b
	return z
v:
	x = w
	goto w
x:
	z = 2
	goto y
r:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25188835)
	a = m.M
	b = m.StepsLeft
	A = 1
	af = m.G1
	if af == A {
		B = i
		C = j
		D = A
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8275(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, E, F, G, H, k, I, J, K, c, e, p, L, N, O int32
	var P, Q, R, S, l, T, d, U, V, q, r, s, g, h, W, n int32
	var t, X, u, Y, Z, aa, v, ab, w, x, y, i, j, ac, z, ad int32
	var ae, A, B, C, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	l = f
f:
	T = m.G1
	if T != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	W = m.G1
	if W == 0 {
		goto k
	}
l:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
	i = g
	j = h
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = I
	e = K
	p = J
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = S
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
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	if n == 27856108 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5088(m, h, 27856108)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		A = g
		B = h
		C = 0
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
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ab
w:
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x&255 != 0 {
		goto x
	}
	y = int32(uint32(x)>>7)&510 | 1
y:
	m.StepsLeft = b
	return y
v:
	w = v
	goto w
x:
	y = 2
	goto y
r:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25188835)
	a = m.M
	b = m.StepsLeft
	z = 1
	ad = m.G1
	if ad == z {
		A = i
		B = j
		C = z
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8276(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, E, F, G, H, I, k, J, K, L, c, e, p, N, O, P int32
	var Q, R, S, T, l, U, d, V, W, q, r, s, g, h, X, n int32
	var t, Y, u, Z, aa, ab, v, ac, w, x, y, z, i, j, ad, A int32
	var ae, af, B, C, D, ag, ah, ai, aj, ak, al, o, am, an, ao int32
	f = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	l = f
f:
	U = m.G1
	if U != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	X = m.G1
	if X == 0 {
		goto k
	}
l:
	Y = m.G1
	u = 0
	if base.B2i32(Y == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
p:
	ab = m.G1
	if ab == 0 {
		goto q
	}
	i = g
	j = h
a:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	af = m.G1
	if af == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = J
	e = L
	p = K
	goto d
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
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	if n == 27856108 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5088(m, h, 27856108)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		B = g
		C = h
		D = 0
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
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ac
w:
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x&65280 != 0 {
		goto x
	}
	y = 6
y:
	if x&255 != 0 {
		goto z
	}
	z = y
A:
	m.StepsLeft = b
	return z
v:
	w = v
	goto w
x:
	y = 0
	goto y
z:
	z = 2
	goto A
r:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25188835)
	a = m.M
	b = m.StepsLeft
	A = 1
	ae = m.G1
	if ae == A {
		B = i
		C = j
		D = A
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aj, ak, al, am, an, f, ao, ap, aq, ar, as, k, l, g, K int32
	var L, at, au, av, aw, ax, ay, az, n, aA, aB, u, N, aC, v, O int32
	var aD, aE, c, w, aF, P, aG, aH, d, aI, aJ, o, aK, aL, aM, aN int32
	var aO, aP, Q, aQ, aR, p, x, aS, aT, aU, aV, aW, aX, aY, aZ, R int32
	var a0, a1, S, a2, a3, a4, a5, a6, a7, a8, T, a9, ba, bb, U, V int32
	var bc, q, bd, y, be, bf, r, bg, bh, bi, bj, bk, h, bl, bm, bn int32
	var bo, bp, z, s, W, A, X, bq, br, bs, bt, bu, bv, bw, B, bx int32
	var Y, C, D, E, by, Z, bz, bA, e, bB, aa, bC, bD, ab, F, bE int32
	var ac, bF, bG, ad, ae, af, bH, bI, bJ, bK, bL, bM, i, bN, bO, bP int32
	var ag, bQ, ah, ai, bR, G, H, I, J, bS, bT, bU, bV, bW, bX, j int32
	var bY, bZ, b0 int32
	t = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	k = l0
	l = l1
	g = l2
	K = t
	L = t
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	n = t
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	c = K
	w = L
j:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(n == P) != 0 {
		goto k
	}
	d = l
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	o = k
n:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	q = o
p:
	bd = m.G1
	if bd != 0 {
		goto q
	}
	y = base.B2i32(q == 2)
r:
	be = m.G1
	if be == 0 {
		goto s
	}
t:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	ah = d
v:
	ai = ah
w:
	bR = m.G1
	if bR == 0 {
		goto x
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
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = ao
	l = as
	g = ap
	K = aq
	L = ar
	goto f
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = J
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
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
	n = az
	goto h
i:
	aB = m.G0
	u = 16
	N = aB - u
	m.G0 = N
	aC = m.G0
	v = aC - u
	m.G0 = v
	m.StepsLeft = b - 1
	O = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = O
	aD = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	aE = Fn10792(m, aD)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + u
	c = N
	w = base.B2i32(aE != 0)
	goto j
k:
	m.StepsLeft = b - 1
	aG = Fn10948(m, k, l, w)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		G = k
		H = l
		I = g
		J = 0
		goto a
	}
	d = aG
	goto l
m:
	aJ = *(*int32)(unsafe.Add(a, _consts[64]))
	o = aJ
	goto n
o:
	aL = m.G1
	if aL == 2 {
		goto y
	}
	p = g
	x = o
z:
	aS = m.G1
	aT = m.G1
	if aT == 2 {
		goto A
	}
	R = 0
B:
	if base.B2i32(aS == 0)|base.B2i32(R == 0) != 0 {
		goto C
	}
	S = p
D:
	a2 = m.G1
	if a2 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = 1
	bc = m.G1
	if bc == V {
		G = o
		H = d
		I = g
		J = V
		goto a
	}
	q = U
	goto p
y:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	p = aQ
	x = aR
	goto z
F:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(T))) = p
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = x
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	U = 0
	goto b
A:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	R = aZ
	goto B
C:
	m.StepsLeft = b - 1
	a0 = Fn10654(m, p, x, 2)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto F
	}
	S = a0
	goto D
E:
	U = S
	goto b
q:
	y = g
	goto r
s:
	if y != 0 {
		ai = d
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto t
u:
	r = 0
	bg = m.G1
	if bg == 2 {
		goto G
	}
	z = 25388030
	s = c
	W = r
	A = r
	X = r
H:
	bq = m.G1
	if bq == 2 {
		goto I
	}
	B = r
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	D = W
	E = X
L:
	by = m.G1
	Z = 0
	if base.B2i32(by == Z)|base.B2i32(B == Z) != 0 {
		goto M
	}
	e = D
N:
	bB = m.G1
	if bB == 0 {
		goto O
	}
	F = A
P:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(B == 1) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G1
	if bQ == 1 {
		G = q
		H = d
		I = y
		J = 2
		goto a
	}
	ah = ag
	goto v
G:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = bl
	s = bp
	W = bm
	A = bn
	X = bo
	goto H
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = af
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	ag = 0
	goto c
I:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	B = bw
	goto J
K:
	Y = m.G0
	C = Y - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = s
	D = Y
	E = C
	goto L
M:
	m.StepsLeft = b - 1
	bz = Fn9523(m, 120)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ad = D
		ae = A
		af = 0
		goto d
	}
	e = bz
	goto N
O:
	aa = e + 16
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bC&32 != 0 {
		goto T
	}
	ab = aa
U:
	F = ab
	goto P
T:
	bD = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bD
	goto U
Q:
	m.StepsLeft = b - 1
	Fn9374(m, e, F, z, s)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bF = m.G1
	if bF == ac {
		ad = e
		ae = F
		af = ac
		goto d
	}
	goto R
S:
	m.G0 = E + 16
	ag = e
	goto c
x:
	m.G0 = c + 16
	m.StepsLeft = b
	return ai
}
func Fn8382(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, E, F, G, H, I, e, J, K, L, N, c, f, j, d, O int32
	var P, Q, R, S, T, U, g, V, v, W, X, k, Y, l, Z, aa int32
	var n, ab, w, x, y, z, ac, o, ad, p, ae, af, A, ag, q, ah int32
	var r, B, ai, aj, ak, C, al, am, D, an, ao, s, t, u, ap, aq int32
	var ar, as, at, au, h, av, aw, ax int32
	i = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	c = l0
	f = l1
	j = i
	d = i
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	g = i
g:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(g == v) != 0 {
		goto h
	}
	k = j
i:
	Y = m.G1
	if Y != 0 {
		goto j
	}
	l = base.B2i32(k == 0)
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
	p = l
m:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	q = d
o:
	ah = m.G1
	if ah|q == 0 {
		goto a
	}
	r = p
	B = q
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	D = c
t:
	an = m.G1
	if an == 0 {
		goto u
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
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = J
	f = N
	j = K
	d = L
	goto e
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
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
	m.StepsLeft = b - 1
	W = Fn5655(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		s = j
		t = d
		u = 0
		goto b
	}
	k = W
	goto i
j:
	l = k
	goto k
l:
	if l == 0 {
		goto v
	}
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aa = m.G0
	n = aa - 16
	m.G0 = n
	ab = *(*int32)(unsafe.Add(a, _consts[39]))
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	if w != 0 {
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if z == y {
		o = y
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(z+12)))
	o = ac
c:
	ad = *(*int32)(unsafe.Add(a, uint32(ab+44)))
	m.G0 = n + 16
	if base.B2i32(ad == o) == 0 {
		goto a
	}
	p = 0
	goto m
v:
	r = base.B2i32(c&3 != 0)
	B = d
	goto p
n:
	m.StepsLeft = b - 1
	af = Fn5734(m, c)
	a = m.M
	b = m.StepsLeft
	A = 1
	ag = m.G1
	if ag == A {
		s = p
		t = d
		u = A
		goto b
	}
	q = af
	goto o
q:
	if c == 0 {
		goto a
	}
	if r != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aj&1 != 0 {
		goto a
	}
	goto r
s:
	C = 0
	m.StepsLeft = b - 1
	al = Fn8373(m, c, 3999, C, C)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		s = r
		t = B
		u = 2
		goto b
	}
	D = al
	goto t
u:
	if D == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	goto a
}
func Fn8486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, J, K, L, N, O, e, P, Q, R, S, T, v, d, w, x int32
	var y, U, V, W, X, Y, Z, aa, z, ab, A, n, B, ac, C, D int32
	var c, E, F, ad, o, G, H, p, ae, h, f, q, i, af, r, s int32
	var j, k, ag, I, ah, ai, t, u, aj, ak, al, am, an, ao, ap, aq int32
	var ar, g, as, at, au int32
	l = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	v = l0
	d = l1
	w = l2
	x = l
	y = l
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	z = l
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	n = v
	B = w
g:
	ac = m.G1
	if n != 0 {
		goto h
	}
	C = 1
i:
	if C != 0 {
		goto j
	}
k:
	al = m.G1
	if al == 0 {
		goto l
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
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = P
	d = Q
	w = R
	x = T
	y = S
	goto c
m:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
	m.StepsLeft = b
	return 0
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	z = aa
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = base.B2i32(A == d)
	B = A
	goto g
h:
	C = ac
	goto i
j:
	D = n
	c = B
	E = x
	F = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = m.G1
	if ad == 0 {
		goto o
	}
	h = D
	f = c
	q = E
	i = F
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	j = q
	k = i
r:
	ag = m.G1
	I = 0
	if base.B2i32(ag == I)|base.B2i32(z == I) != 0 {
		goto s
	}
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
v:
	t = j
	u = k
a:
	aj = m.G1
	if aj == 0 {
		goto w
	}
x:
	goto k
o:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	G = 4
	H = c + G
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(o+G))) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	h = c
	f = o
	q = p
	i = base.B2i32(ae != 1)
	goto p
q:
	if i != 0 {
		t = q
		u = i
		goto a
	}
	r = h - 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		t = s
		u = r
		goto a
	}
	j = s
	k = r
	goto r
s:
	m.StepsLeft = b - 1
	Fn8325(m, j)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto m
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto v
w:
	m.StepsLeft = b - 1
	Fn5812(m, h-12, 24)
	a = m.M
	b = m.StepsLeft
	ak = base.B2i32(d != f)
	if d != f {
		D = ak
		c = f
		E = t
		F = u
		goto n
	}
	goto x
l:
	m.StepsLeft = b - 1
	Fn5812(m, d, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn8487(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Z, aa, ab, ac, ad, g, ae, af, ag, ah, c, y, z, A, ai int32
	var aj, ak, al, am, an, ao, B, ap, aq, h, C, l, ar, D, E, F int32
	var n, as, G, o, p, d, at, H, I, au, av, aw, ax, ay, i, az int32
	var aA, aB, aC, q, r, s, J, aD, aE, aF, aG, aH, aI, aJ, K, aK int32
	var aL, e, t, u, aM, L, v, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var j, aW, aX, aY, aZ, a0, N, O, P, Q, R, S, a1, w, T, x int32
	var a2, U, V, W, X, a3, a4, Y, a5, a6, a7, a8, a9, ba, bb, bc int32
	var k, bd, be, bf int32
	_ = aN
	f = 0
	Z = m.G1
	if Z == 2 {
		goto b
	}
	c = l0
	y = f
	z = f
	A = f
c:
	ai = m.G1
	if ai == 2 {
		goto d
	}
	B = f
e:
	ap = m.G1
	if ap == 0 {
		goto f
	}
	o = y
	p = z
	d = A
g:
	at = m.G1
	H = 0
	if base.B2i32(at == H)|base.B2i32(B == H) != 0 {
		goto h
	}
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	c = ae
	y = ah
	z = af
	A = ag
	goto c
k:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	m.StepsLeft = b
	return 0
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	B = ao
	goto e
f:
	aq = m.G0
	h = aq - 16
	m.G0 = h
	C = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if C != 0 {
		goto l
	}
	E = 312
m:
	F = c + 36
	n = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 5 <= uint32(n) {
		goto n
	}
	G = 0
o:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E + (int32(int64(int32(12)<<(uint(n)%32))+int64(G)) + 24)
	o = F
	p = h + 12
	d = h
	goto g
l:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if 5 <= uint32(l) {
		goto p
	}
	D = 0
q:
	E = int32(int64(int32(12)<<(uint(l)%32))+int64(D)) + 336
	goto m
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[65])))
	D = ar << 2
	goto q
n:
	as = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[65])))
	G = as << 2
	goto o
h:
	I = 0
	au = m.G1
	if au == 2 {
		goto r
	}
	q = o
	r = 4035
	s = p
	J = I
s:
	aD = m.G1
	if aD == 2 {
		goto t
	}
	K = I
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	t = r
	u = J
w:
	aM = m.G1
	L = 0
	if base.B2i32(aM == L)|base.B2i32(K == L) != 0 {
		goto x
	}
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aZ = m.G1
	if aZ == 1 {
		goto k
	}
	goto i
r:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = az
	r = aA
	s = aB
	J = aC
	goto s
A:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = v
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	goto a
t:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	K = aJ
	goto u
v:
	aL = m.G0
	e = aL - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	t = e + 8
	u = e
	goto w
x:
	v = 0
	m.StepsLeft = b - 1
	aN = Fn9415(m, q, 4441, v, t, v)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto A
	}
	goto y
z:
	m.G0 = u + 16
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if N == 0 {
		goto B
	}
	O = 0
	P = N
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = O + 28
	R = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if R != 0 {
		O = Q
		P = R
		goto C
	}
	S = Q
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = S + a1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	T = *(*int32)(unsafe.Add(a, uint32(c+288)))
	if T != 0 {
		goto E
	}
	W = w
F:
	X = *(*int32)(unsafe.Add(a, uint32(c+292)))
	if X != 0 {
		goto G
	}
	Y = W
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+136)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c+148)))
	m.G0 = d + 16
	m.StepsLeft = b
	return Y + (a6+a5)<<2
B:
	S = 0
	goto D
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 5 <= uint32(x) {
		goto I
	}
	U = 0
J:
	V = int32(int64(int32(12)<<(uint(x)%32))+int64(U)) + 24 + w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	W = V
	goto F
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(x<<3)+uint32(_consts[65])))
	U = a2 << 2
	goto J
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = a3<<3 + 16 + a4
	goto H
}
func Fn8613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, Z, aa, ab, ac, k, ad, ae, af, ag, e, d, J, K, ah int32
	var ai, aj, ak, al, am, an, l, ao, ap, L, N, O, f, g, aq, ar int32
	var P, Q, as, at, R, n, au, o, av, aw, ax, t, ay, az, aA, aB int32
	var aC, u, aD, aE, aF, v, S, w, aG, aH, aI, aJ, aK, aL, aM, p int32
	var aN, aO, h, q, x, aP, T, U, aQ, aR, i, aS, r, aT, y, z int32
	var aU, V, aV, aW, c, aX, aY, aZ, a0, a1, A, a2, B, C, D, a3 int32
	var a4, a5, a6, a7, a8, E, a9, ba, bb, W, X, bc, F, bd, be, bf int32
	var bg, G, H, I, bh, bi, bj, bk, bl, bm, s, bn, bo, bp int32
	_ = be
	j = 0
	Y = m.G1
	if Y == 2 {
		goto g
	}
	e = l0
	d = l1
	J = j
	K = j
h:
	ah = m.G1
	if ah == 2 {
		goto i
	}
	l = j
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	O = j
	f = J
	g = K
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
n:
	ar = m.G1
	P = 0
	if base.B2i32(ar == P)|base.B2i32(l == P) != 0 {
		goto o
	}
	R = f
p:
	n = R
q:
	au = m.G1
	if au == 0 {
		goto r
	}
	o = n
s:
	av = m.G1
	if av == 0 {
		goto t
	}
u:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	F = e
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
c:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = ad
	d = ae
	J = af
	K = ag
	goto h
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = I
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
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
	l = an
	goto j
k:
	ap = m.G0
	L = ap - 16
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = base.B2i32(N&1 == 0)
	f = N
	g = L
	goto l
m:
	if O == 0 {
		n = f - 2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	goto n
o:
	Q = 1
	m.StepsLeft = b - 1
	as = Fn10846(m, f, 45, Q, g)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == Q {
		G = e
		H = f
		I = 0
		goto a
	}
	R = as
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	o = base.B2i32(n != 1)
	goto s
t:
	if o != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	goto u
v:
	t = 0
	ay = m.G1
	if ay == 2 {
		goto z
	}
	v = e
	S = t
	w = t
A:
	aG = m.G1
	if aG == 2 {
		goto B
	}
	p = t
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	q = v
	x = S
E:
	aP = m.G1
	T = 0
	if base.B2i32(aP == T)|base.B2i32(p == T) != 0 {
		goto F
	}
	i = q
G:
	aS = m.G1
	if aS != 0 {
		goto H
	}
	r = base.B2i32(i&1 == 0)
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	z = i
K:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
M:
	aW = m.G1
	if aW == 0 {
		goto N
	}
	c = z
O:
	aX = m.G1
	if aX == 0 {
		goto P
	}
Q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(p == 2) != 0 {
		goto R
	}
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	A = c
d:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = 1
	bc = m.G1
	if bc == X {
		G = e
		H = o
		I = X
		goto a
	}
	F = W
	goto w
z:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = aD
	S = aF
	w = aE
	goto A
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = D
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	W = 0
	goto e
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	p = aM
	goto C
D:
	aO = m.G0
	h = aO - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	q = h + 8 | 1
	x = h
	goto E
F:
	U = 1
	m.StepsLeft = b - 1
	aQ = Fn9463(m, 28472984, q, U)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == U {
		B = q
		C = w
		D = 0
		goto b
	}
	i = aQ
	goto G
H:
	r = w
	goto I
J:
	if r != 0 {
		c = i
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(i&-2)))
	if y&255 == 14 {
		A = y
		goto d
	}
	z = y
	goto K
L:
	m.StepsLeft = b - 1
	Fn5078(m, 25236807, 0)
	a = m.M
	b = m.StepsLeft
	V = 1
	aV = m.G1
	if aV == V {
		B = z
		C = r
		D = V
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if c == 0 {
		goto f
	}
	if c&2 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 == 20 {
		A = c
		goto d
	}
f:
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5078(m, 25236807, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		B = c
		C = r
		D = 2
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = x + 16
	W = A
	goto e
x:
	m.StepsLeft = b - 1
	be = Fn11045(m, F)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		G = F
		H = o
		I = 2
		goto a
	}
	goto c
y:
	m.G0 = g + 16
	m.StepsLeft = b
	return 0
}
func Fn8700(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, be, bf, bg, bh, bi, am, bj, bk, f, an, bl, bm, bn, bo, bp int32
	var bq, br, k, bs, ao, ap, e, bt, bu, bv, aq, ar, bw, bx, by, bz int32
	var bA, as, bB, bC, l, at, bD, bE, bF, bG, bH, bI, bJ, R, bK, r int32
	var bL, au, av, aw, ax, ay, S, s, bM, az, bN, bO, T, bP, t, aA int32
	var bQ, bR, aB, bS, aC, bT, aD, aE, aF, bU, bV, bW, bX, bY, bZ, aG int32
	var b0, b1, b2, u, b3, n, b4, b5, v, b6, aH, b7, b8, b9, ca, cb int32
	var U, cc, cd, ce, g, o, aI, cf, cg, ch, ci, cj, ck, cl, w, cm int32
	var aJ, cn, x, aK, co, aL, cp, cq, V, cr, c, cs, y, ct, cu, cv int32
	var cw, aM, cx, W, cy, h, cz, cA, cB, aN, cC, X, Y, Z, cD, cE int32
	var cF, cG, cH, cI, aa, cJ, cK, cL, z, aO, cM, A, cN, aP, cO, cP int32
	var cQ, cR, cS, aQ, cT, cU, p, aR, cV, cW, cX, cY, cZ, c0, c1, ab int32
	var c2, B, c3, aS, aT, aU, aV, aW, ac, C, c4, aX, c5, c6, ad, c7 int32
	var D, aY, c8, c9, aZ, da, a0, db, a1, a2, a3, dc, dd, de, df, dg int32
	var dh, a4, di, dj, dk, E, dl, ae, dm, F, G, dn, do, H, dp, a5 int32
	var dq, dr, ds, dt, du, af, dv, dw, dx, i, q, a6, dy, dz, dA, dB int32
	var dC, dD, dE, I, dF, a7, dG, J, a8, dH, a9, dI, dJ, ag, dK, d int32
	var dL, K, dM, dN, dO, dP, ba, dQ, ah, dR, j, dS, dT, dU, bb, dV int32
	var ai, aj, ak, dW, dX, dY, dZ, d0, d1, al, d2, d3, d4, L, d5, bc int32
	var d6, N, O, P, d7, d8, d9, ea, eb, ec, bd, ed, ee, ef int32
	Q = 0
	be = m.G1
	if be == 2 {
		goto m
	}
	f = l0
	an = Q
n:
	bl = m.G1
	if bl == 2 {
		goto o
	}
	k = Q
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	ap = Q
	e = an
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
t:
	bv = m.G1
	aq = 0
	if base.B2i32(bv == aq)|base.B2i32(k == aq) != 0 {
		goto u
	}
	n = e
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	v = f
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	A = v
z:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	ae = A
B:
	dm = m.G1
	if dm == 0 {
		goto C
	}
	F = ae
	G = n
j:
	dn = m.G1
	if dn == 0 {
		goto D
	}
	H = F
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	bc = H
G:
	d6 = m.G1
	if d6 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	bk = *(*int32)(unsafe.Add(a, uint32(am)+4))
	f = bj
	an = bk
	goto n
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = P
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = N
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = O
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 8
	m.StepsLeft = b
	return 0
o:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	k = br
	goto p
q:
	ao = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ap = base.B2i32(ao&1 == 0)
	e = ao
	goto r
s:
	if ap == 0 {
		goto I
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bu&32 != 0 {
		F = f
		G = e
		goto j
	}
J:
	goto t
I:
	if e < 0 {
		goto J
	}
	F = f
	G = e
	goto j
u:
	ar = 0
	bw = m.G1
	if bw == 2 {
		goto K
	}
	l = e
	at = ar
L:
	bD = m.G1
	if bD == 2 {
		goto M
	}
	R = ar
N:
	bK = m.G1
	if bK != 0 {
		goto O
	}
	r = base.B2i32(l&1 == 0)
P:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
	S = l
	s = r
R:
	bM = m.G1
	az = 0
	if base.B2i32(bM == az)|base.B2i32(R == az) != 0 {
		goto S
	}
	T = S
T:
	bP = m.G1
	if bP == 0 {
		goto U
	}
	t = T
	aA = s
V:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(R == 1) != 0 {
		goto W
	}
	aC = t
X:
	bT = m.G1
	if bT == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b3 = m.G1
	if b3 == 1 {
		N = f
		O = e
		P = 0
		goto a
	}
	n = u
	goto v
K:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	bC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	l = bB
	at = bC
	goto L
k:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aF
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	u = 0
	goto b
M:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	R = bJ
	goto N
O:
	r = at
	goto P
Q:
	if r != 0 {
		t = l
		aA = r
		goto V
	}
	au = 0
	av = l >> 1
	aw = au - av
	ax = base.B2i32(av == -1073741824)
	if ax != au {
		S = ax
		s = aw
		goto R
	}
	ay = 1
	u = aw<<(uint(ay)%32) | ay
	goto b
S:
	m.StepsLeft = b - 1
	bN = Fn4207(m, s)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aD = S
		aE = s
		aF = 0
		goto k
	}
	T = bN
	goto T
U:
	u = T
	goto b
W:
	m.StepsLeft = b - 1
	bR = Fn4258(m, t)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bS = m.G1
	if bS == aB {
		aD = t
		aE = aA
		aF = aB
		goto k
	}
	aC = bR
	goto X
Y:
	u = aC
	goto b
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	v = b5
	goto x
y:
	aH = 0
	b7 = m.G1
	if b7 == 2 {
		goto Z
	}
	g = n
	o = v
	aI = aH
aa:
	cf = m.G1
	if cf == 2 {
		goto ab
	}
	w = aH
ac:
	cm = m.G1
	aJ = 1
	cn = m.G1
	if cn != 0 {
		goto ad
	}
	x = base.B2i32(g&aJ == 0)
ae:
	if x != 0 {
		goto af
	}
	aK = aJ
ag:
	if aK != 0 {
		goto ah
	}
	c = g
ai:
	cs = m.G1
	if cs != 0 {
		goto aj
	}
	y = base.B2i32(c == 0)
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
am:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(w == 1) != 0 {
		goto an
	}
	W = c
ao:
	cy = m.G1
	if cy == 0 {
		goto ap
	}
	h = W
f:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(w == 2) != 0 {
		goto aq
	}
	aN = h
ar:
	cC = m.G1
	if cC == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	cM = m.G1
	if cM == aO {
		N = v
		O = n
		P = aO
		goto a
	}
	A = z
	goto z
Z:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = cc
	o = ce
	aI = cd
	goto aa
g:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Z
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Y
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	z = 0
	goto c
ab:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	w = cl
	goto ac
ad:
	x = aI
	goto ae
af:
	aK = cm
	goto ag
ah:
	co = m.G1
	aL = 0
	if base.B2i32(co == aL)|base.B2i32(w == aL) != 0 {
		goto at
	}
	V = g
au:
	cr = m.G1
	if cr == 0 {
		goto av
	}
	c = V
	goto ai
at:
	m.StepsLeft = b - 1
	cp = Fn7430(m, g, o, 3697)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		X = g
		Y = x
		Z = 0
		goto g
	}
	V = cp
	goto au
av:
	z = V
	goto c
aj:
	y = x
	goto ak
al:
	if y != 0 {
		h = c
		goto f
	}
	if c&2 != 0 {
		h = c
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if cu&31 != 10 {
		h = c
		goto f
	}
	goto am
an:
	m.StepsLeft = b - 1
	cw = Fn4272(m, c, o)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cx = m.G1
	if cx == aM {
		X = c
		Y = y
		Z = aM
		goto g
	}
	W = cw
	goto ao
ap:
	z = W
	goto c
aq:
	m.StepsLeft = b - 1
	cA = Fn7463(m, h, o)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		X = h
		Y = y
		Z = 2
		goto g
	}
	aN = cA
	goto ar
as:
	z = aN
	goto c
A:
	aP = 0
	cO = m.G1
	if cO == 2 {
		goto aw
	}
	p = A
	aR = aP
ax:
	cV = m.G1
	if cV == 2 {
		goto ay
	}
	ab = aP
az:
	c2 = m.G1
	if c2 != 0 {
		goto aA
	}
	B = base.B2i32(p&1 == 0)
aB:
	c3 = m.G1
	if c3 == 0 {
		goto aC
	}
	ac = p
	C = B
aD:
	c4 = m.G1
	aX = 0
	if base.B2i32(c4 == aX)|base.B2i32(ab == aX) != 0 {
		goto aE
	}
	ad = ac
aF:
	c7 = m.G1
	if c7 == 0 {
		goto aG
	}
	D = ad
	aY = C
aH:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
	a0 = D
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dl = m.G1
	if dl == 1 {
		N = A
		O = n
		P = 2
		goto a
	}
	ae = E
	goto B
aw:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	p = cT
	aR = cU
	goto ax
l:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = a3
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	E = 0
	goto d
ay:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	ab = c1
	goto az
aA:
	B = aR
	goto aB
aC:
	if B != 0 {
		D = p
		aY = B
		goto aH
	}
	aS = 0
	aT = p >> 1
	aU = aS - aT
	aV = base.B2i32(aT == -1073741824)
	if aV != aS {
		ac = aV
		C = aU
		goto aD
	}
	aW = 1
	E = aU<<(uint(aW)%32) | aW
	goto d
aE:
	m.StepsLeft = b - 1
	c5 = Fn4207(m, C)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		a1 = ac
		a2 = C
		a3 = 0
		goto l
	}
	ad = c5
	goto aF
aG:
	E = ad
	goto d
aI:
	m.StepsLeft = b - 1
	c9 = Fn4258(m, D)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	da = m.G1
	if da == aZ {
		a1 = D
		a2 = aY
		a3 = aZ
		goto l
	}
	a0 = c9
	goto aJ
aK:
	E = a0
	goto d
C:
	m.StepsLeft = b
	return ae
D:
	do = *(*int32)(unsafe.Add(a, uint32(F+16)))
	H = do
	goto E
F:
	a5 = 0
	dq = m.G1
	if dq == 2 {
		goto aL
	}
	i = G
	q = H
	a6 = a5
aM:
	dy = m.G1
	if dy == 2 {
		goto aN
	}
	I = a5
aO:
	dF = m.G1
	a7 = 1
	dG = m.G1
	if dG != 0 {
		goto aP
	}
	J = base.B2i32(i&a7 == 0)
aQ:
	if J != 0 {
		goto aR
	}
	a8 = a7
aS:
	if a8 != 0 {
		goto aT
	}
	d = i
aU:
	dL = m.G1
	if dL != 0 {
		goto aV
	}
	K = base.B2i32(d == 0)
aW:
	dM = m.G1
	if dM == 0 {
		goto aX
	}
aY:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(I == 1) != 0 {
		goto aZ
	}
	ah = d
a0:
	dR = m.G1
	if dR == 0 {
		goto a1
	}
	j = ah
h:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(I == 2) != 0 {
		goto a2
	}
	bb = j
a3:
	dV = m.G1
	if dV == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d5 = m.G1
	if d5 == 1 {
		N = H
		O = G
		P = 3
		goto a
	}
	bc = L
	goto G
aL:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	dw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	i = dv
	q = dx
	a6 = dw
	goto aM
i:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = ak
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aj
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	L = 0
	goto e
aN:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	I = dE
	goto aO
aP:
	J = a6
	goto aQ
aR:
	a8 = dF
	goto aS
aT:
	dH = m.G1
	a9 = 0
	if base.B2i32(dH == a9)|base.B2i32(I == a9) != 0 {
		goto a5
	}
	ag = i
a6:
	dK = m.G1
	if dK == 0 {
		goto a7
	}
	d = ag
	goto aU
a5:
	m.StepsLeft = b - 1
	dI = Fn7430(m, i, q, 3697)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		ai = i
		aj = J
		ak = 0
		goto i
	}
	ag = dI
	goto a6
a7:
	L = ag
	goto e
aV:
	K = J
	goto aW
aX:
	if K != 0 {
		j = d
		goto h
	}
	if d&2 != 0 {
		j = d
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	if dN&31 != 10 {
		j = d
		goto h
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	dP = Fn4272(m, d, q)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dQ = m.G1
	if dQ == ba {
		ai = d
		aj = K
		ak = ba
		goto i
	}
	ah = dP
	goto a0
a1:
	L = ah
	goto e
a2:
	m.StepsLeft = b - 1
	dT = Fn7463(m, j, q)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		ai = j
		aj = K
		ak = 2
		goto i
	}
	bb = dT
	goto a3
a4:
	L = bb
	goto e
H:
	m.StepsLeft = b
	return bc
}
func Fn8728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ao, ap, aq, ar, as, d, at, au, av, aw, ax, ay, az, j, k int32
	var G, H, I, J, K, aA, aB, aC, aD, aE, aF, aG, L, aH, aI, v int32
	var N, O, i, aJ, P, Q, R, w, l, x, y, z, aK, S, A, aL int32
	var aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, aV, B, n, o, p, T int32
	var U, aW, aX, aY, aZ, a0, a1, a2, C, a3, a4, D, V, a5, a6, a7 int32
	var q, r, E, a8, W, X, a9, ba, c, bb, bc, Y, s, t, F, bd int32
	var Z, aa, ab, be, ac, ad, ae, af, bf, ag, bg, bh, ah, ai, aj, ak int32
	var bi, bj, bk, bl, bm, bn, h, bo, bp, bq, al, br, u, bs, am, an int32
	var bt, bu, bv, bw, bx, by, e, bz, bA, bB int32
	f = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	j = l0
	k = l1
	G = f
	H = f
	I = f
	J = f
	K = f
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	L = f
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	w = G
	l = H
	x = I
	y = J
	z = K
i:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(L == S) != 0 {
		goto j
	}
	u = j
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 28
	as = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	j = at
	k = au
	G = az
	H = av
	I = aw
	J = ax
	K = ay
	goto e
m:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 28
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
	L = aG
	goto g
h:
	aI = m.G0
	v = aI - 16
	m.G0 = v
	N = k<<3 + 36
	O = 52
	if uint32(O) < uint32(N) {
		goto n
	}
	i = O
o:
	aJ = base.B2i32(uint32(i) < 513)
	P = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = P
	if uint32(i) < 513 {
		goto p
	}
	Q = 52
q:
	if uint32(i) < 513 {
		goto r
	}
	R = 8205
s:
	w = R
	l = Q
	x = aJ
	y = v
	z = P
	goto i
n:
	i = N
	goto o
p:
	Q = i
	goto q
r:
	R = 13
	goto s
j:
	A = 0
	aL = m.G1
	if aL == 2 {
		goto t
	}
	B = z
	n = j
	o = w
	p = l
	T = A
	U = A
u:
	aW = m.G1
	if aW == 2 {
		goto v
	}
	C = A
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	q = B
	r = T
	E = U
y:
	a8 = m.G1
	W = 0
	if base.B2i32(a8 == W)|base.B2i32(C == W) != 0 {
		goto z
	}
	c = q
A:
	bb = m.G1
	bc = m.G1
	if bc != 0 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if c&3 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&31 != 26 {
		goto a
	}
	if s&127002 == 53274 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s & -131078
	aa = s
	ab = Y
C:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	ac = aa
	ad = ab
	ae = base.B2i32(be&64 == 0)
D:
	if ae != 0 {
		goto E
	}
	af = 1
F:
	if af != 0 {
		goto G
	}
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
		goto m
	}
	u = al
	goto k
t:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = aQ
	n = aV
	o = aR
	p = aS
	T = aT
	U = aU
	goto u
c:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ak
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 24
	al = 0
	goto b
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
	D = a4 - 16
	m.G0 = D
	V = 12
	a5 = *(*int32)(unsafe.Add(a, uint32(B+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+V)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+328)))
	q = a7
	r = D
	E = D + V
	goto y
z:
	X = 1
	m.StepsLeft = b - 1
	a9 = Fn5611(m, q, n, o, X, p, E)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == X {
		ah = q
		ai = o
		aj = p
		ak = 0
		goto c
	}
	c = a9
	goto A
B:
	ac = o
	ad = p
	ae = n
	goto D
a:
	t = int32(uint32(Y-12) >> 2)
	F = 127
	bd = base.B2i32(uint32(t) < uint32(F))
	if uint32(t) < uint32(F) {
		goto J
	}
	Z = F
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Z<<19 | 1610612736
	aa = bd
	ab = t
	goto C
J:
	Z = t
	goto K
E:
	af = bb
	goto F
G:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(C == 1) != 0 {
		goto L
	}
M:
	goto H
L:
	m.StepsLeft = b - 1
	Fn5612(m, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bg = m.G1
	if bg == ag {
		ah = c
		ai = ac
		aj = ad
		ak = ag
		goto c
	}
	goto M
I:
	m.G0 = r + 16
	al = c
	goto b
l:
	am = l - 12
	if am != 0 {
		goto N
	}
O:
	if x != 0 {
		goto P
	}
	an = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(u+32))) = an
	m.G0 = y + 16
	m.StepsLeft = b
	return u
N:
	base.MemoryFill(m, u+12, int32(0), am)
	goto O
P:
	an = k << 1
	goto Q
}
func Fn8784(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bc, bd, be, bf, bg, au, bh, bi, k, av, bj, bk, bl, bm, bn int32
	var bo, bp, l, bq, br, i, bs, e, bt, bu, bv, bw, aw, bx, by, L int32
	var bz, ax, bA, N, bB, bC, ay, j, bD, bE, az, bF, bG, aA, aB, O int32
	var bH, bI, t, c, aC, bJ, bK, bL, aD, aE, u, bM, bN, bO, bP, bQ int32
	var v, bR, bS, bT, bU, P, aF, aG, aH, bV, bW, bX, bY, bZ, b0, b1 int32
	var aI, b2, b3, Q, n, b4, f, b5, b6, b7, b8, b9, ca, aJ, cb, cc int32
	var R, cd, aK, ce, S, cf, w, T, U, V, cg, aL, aM, ch, ci, cj int32
	var ck, cl, cm, cn, co, x, cp, cq, cr, cs, ct, cu, W, X, cv, cw int32
	var o, cx, aN, cy, y, cz, cA, cB, cC, cD, p, cE, cF, cG, cH, cI int32
	var d, g, Y, Z, aa, cJ, cK, cL, cM, cN, cO, cP, z, cQ, aO, cR int32
	var cS, ab, cT, A, cU, cV, aP, ac, cW, ad, aQ, aR, B, C, ae, D int32
	var aS, aT, cX, cY, aU, cZ, aV, af, c0, c1, c2, ag, E, c3, c4, c5 int32
	var aW, ah, c6, ai, aj, ak, al, am, an, c7, c8, c9, da, db, dc, q int32
	var dd, de, df, aX, dg, r, dh, aY, aZ, a0, ao, di, ap, dj, dk, dl int32
	var dm, dn, aq, do, dp, dq, s, a1, a2, dr, ds, dt, du, dv, dw, dx int32
	var a3, dy, a4, dz, F, G, dA, a5, ar, dB, dC, h, dD, as, a6, dE int32
	var a7, a8, dF, dG, dH, dI, dJ, dK, at, dL, dM, dN, a9, dO, ba, dP int32
	var H, I, J, dQ, dR, dS, dT, dU, dV, bb, dW, dX, dY int32
	K = 0
	bc = m.G1
	if bc == 2 {
		goto m
	}
	k = l0
	av = K
n:
	bj = m.G1
	if bj == 2 {
		goto o
	}
	l = K
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	c = av
	aC = K
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
t:
	bL = m.G1
	aD = 0
	if base.B2i32(bL == aD)|base.B2i32(l == aD) != 0 {
		goto u
	}
v:
	ct = m.G1
	if ct == 0 {
		goto w
	}
x:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	o = k
z:
	cx = m.G1
	aN = 0
	if base.B2i32(cx == aN)&base.B2i32(o < aN) != 0 {
		goto A
	}
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	r = c
C:
	dh = m.G1
	if dh == 0 {
		goto D
	}
	ao = o
E:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
	ba = ao
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+4))
	k = bh
	av = bi
	goto n
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = J
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = H
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = I
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	m.StepsLeft = b
	return 0
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	l = bp
	goto p
q:
	br = m.G0
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(br-16)+12)) = i
	bs = *(*int32)(unsafe.Add(a, uint32(i+8)))
	e = bs
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if bt != 0 {
		goto J
	}
K:
	bv = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw&2147418113 == 1717960705 {
		goto L
	}
	aw = e + 28
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	by = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(aw) < uint32(bx+by<<2) {
		e = aw
		goto I
	}
b:
	aA = i + 68
M:
	aB = 2
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	if O == 0 {
		t = aB
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if bH&126976 != 8192 {
		t = aB
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O+8)))
	t = bI
f:
	c = t
	aC = base.B2i32(t == 0)
	goto r
g:
	aA = j - 8
	goto M
c:
	bD = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	if bD == j {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	az = 5
	if bE&az != az {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	if bG&1 == 0 {
		goto g
	}
	goto b
L:
	bC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	if ay == 0 {
		goto b
	}
	j = ay
	goto c
N:
	L = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bz&2 != 0 {
		j = L
		goto c
	}
	ax = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	N = bA & -4
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bB&2 == 0 {
		ax = N
		goto O
	}
	j = N
	goto c
J:
	bu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bu != 0 {
		goto N
	}
	goto K
s:
	if aC != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK&31 == 5 {
		goto x
	}
h:
	goto t
u:
	aE = 2
	u = 0
	bM = m.G1
	if bM == aE {
		goto P
	}
	P = aE
	aF = u
	aG = u
	aH = u
Q:
	bV = m.G1
	if bV == 2 {
		goto R
	}
	aI = u
S:
	b2 = m.G1
	if b2 == 0 {
		goto T
	}
	T = aF
	U = aG
	V = aH
U:
	cg = m.G1
	aL = 0
	if base.B2i32(cg == aL)|base.B2i32(aI == aL) != 0 {
		goto V
	}
W:
	ci = m.G1
	if ci == 0 {
		goto X
	}
i:
	cs = m.G1
	if cs == 1 {
		H = k
		I = c
		J = 0
		goto a
	}
	goto v
P:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	P = bR
	aF = bS
	aG = bU
	aH = bT
	goto Q
Y:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = U
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	goto i
R:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aI = b1
	goto S
T:
	b3 = m.G0
	Q = b3 - 16
	m.G0 = Q
	n = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = n
	b4 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	f = b4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b5 != 0 {
		goto aa
	}
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8&2147418113 == 1717960705 {
		goto ac
	}
	aJ = f + 28
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	cc = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if uint32(aJ) < uint32(cb+cc<<2) {
		f = aJ
		goto Z
	}
	w = 0
d:
	T = w
	U = n
	V = Q
	goto U
ad:
	R = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cd&2 != 0 {
		w = R
		goto d
	}
	aK = R
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aK-4)))
	S = ce & -4
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cf&2 == 0 {
		aK = S
		goto ae
	}
	w = S
	goto d
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if b6 != 0 {
		goto ad
	}
	goto ab
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	w = ca
	goto d
V:
	aM = 1
	m.StepsLeft = b - 1
	Fn10887(m, U, T, aM, P)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aM {
		goto Y
	}
	goto W
X:
	m.G0 = V + 16
	goto i
w:
	m.StepsLeft = b
	return 2
y:
	W = 0
	X = 1
	m.StepsLeft = b - 1
	cv = Fn8753(m, k, c, W, W, X, W)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == X {
		H = k
		I = c
		J = X
		goto a
	}
	o = cv
	goto z
A:
	m.StepsLeft = b
	return 2
B:
	y = 0
	cz = m.G1
	if cz == 2 {
		goto af
	}
	d = c
	g = o
	Y = y
	Z = y
	aa = y
ag:
	cJ = m.G1
	if cJ == 2 {
		goto ah
	}
	z = y
ai:
	cQ = m.G1
	aO = 0
	if base.B2i32(cQ == aO)|base.B2i32(z == aO) != 0 {
		goto aj
	}
	ab = Y
ak:
	cT = m.G1
	if cT != 0 {
		goto al
	}
	A = base.B2i32(g < 0)
am:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto an
	}
	if A != 0 {
		ah = g
		goto j
	}
	if ab != 0 {
		ah = g
		goto j
	}
	aP = d + 16
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac&8192 != 0 {
		goto ao
	}
	ad = aP
ap:
	aQ = 127
	aR = int32(uint32(ac)>>22) & aQ
	B = aR
	C = ad
	ae = ac
	D = g + ad
	aS = base.B2i32(aR != aQ)
aq:
	if aS != 0 {
		goto ar
	}
	aT = 1
as:
	if aT != 0 {
		goto at
	}
	af = B
au:
	c0 = m.G1
	if c0 == 0 {
		goto av
	}
	ag = d
	E = af
aw:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(z == 2) != 0 {
		goto ax
	}
	aW = E
ay:
	ah = aW
j:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dg = m.G1
	if dg == 1 {
		H = o
		I = c
		J = 2
		goto a
	}
	r = aX
	goto C
af:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 20
	cD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = cE
	g = cI
	Y = cF
	Z = cG
	aa = cH
	goto ag
e:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = an
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = am
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	aX = 0
	goto k
ah:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	z = cP
	goto ai
aj:
	m.StepsLeft = b - 1
	cR = Fn9576(m, d)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ai = d
		aj = g
		ak = Y
		al = Z
		am = aa
		an = 0
		goto e
	}
	ab = cR
	goto ak
al:
	A = Z
	goto am
an:
	B = g
	C = ab
	ae = A
	D = aa
	aS = A
	goto aq
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(aP)))
	ad = cW
	goto ap
ar:
	aT = cU
	goto as
at:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(z == 1) != 0 {
		goto aA
	}
	aV = B
aB:
	af = aV
	goto au
aA:
	m.StepsLeft = b - 1
	cY = Fn4573(m, d)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cZ = m.G1
	if cZ == aU {
		ai = d
		aj = B
		ak = C
		al = ae
		am = D
		an = aU
		goto e
	}
	aV = cY
	goto aB
av:
	m.StepsLeft = b - 1
	c1 = Fn4580(m, af)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = c2 & 3145728
	E = c1
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn9573(m, C, D, E, ag)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		ai = ag
		aj = E
		ak = C
		al = ae
		am = D
		an = 2
		goto e
	}
	aW = c4
	goto ay
az:
	aX = ah
	goto k
D:
	aY = 0
	aZ = base.B2i32(r+1073741824 < aY)
	if aZ != aY {
		ao = aZ
		goto E
	}
	a0 = 1
	m.StepsLeft = b
	return r<<(uint(a0)%32) | a0
F:
	ap = 0
	dj = m.G1
	if dj == 2 {
		goto aC
	}
	s = r
	a1 = ap
	a2 = ap
aD:
	dr = m.G1
	if dr == 2 {
		goto aE
	}
	a3 = ap
aF:
	dy = m.G1
	if dy == 0 {
		goto aG
	}
	F = a1
	G = a2
aH:
	dA = m.G1
	a5 = 0
	if base.B2i32(dA == a5)|base.B2i32(a3 == a5) != 0 {
		goto aI
	}
	h = F
aJ:
	dD = m.G1
	if dD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dO = m.G1
	if dO == 1 {
		H = ao
		I = r
		J = 3
		goto a
	}
	ba = a9
	goto G
aC:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	s = do
	a1 = dp
	a2 = dq
	goto aD
aL:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(at))) = s
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = G
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	a9 = 0
	goto l
aE:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a3 = dx
	goto aF
aG:
	a4 = s >> 31
	dz = *(*int32)(unsafe.Add(a, _consts[8]))
	F = dz
	G = a4 ^ s - a4
	goto aH
aI:
	ar = 1
	m.StepsLeft = b - 1
	dB = Fn4186(m, F, ar, ar)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == ar {
		goto aL
	}
	h = dB
	goto aJ
aK:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if as&16384 != 0 {
		goto aM
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = G
	a7 = as
	a8 = 1
aN:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a8
	if s < 0 {
		goto aO
	}
aP:
	a9 = h
	goto l
aM:
	a6 = as&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	a7 = a6
	a8 = G
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(h))) = a7 & -8193
	goto aP
H:
	m.StepsLeft = b
	return ba
}
func Fn8809(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, az, aA, aB, aC, aD, u, aE, aF, aG, j, c, R, aH, aI, aJ int32
	var aK, aL, aM, aN, k, aO, l, aP, aQ, S, aR, n, T, g, aS, v int32
	var aT, aU, U, o, aV, w, V, aW, aX, x, W, aY, aZ, y, X, a0 int32
	var a1, Y, p, a2, z, A, B, C, a3, Z, aa, a4, a5, a6, a7, a8 int32
	var a9, ba, d, bb, bc, bd, be, bf, bg, bh, ab, bi, ac, bj, bk, bl int32
	var ad, bm, bn, ae, af, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx int32
	var by, ah, bz, ai, f, h, bA, bB, aj, ak, bC, al, q, bD, bE, bF int32
	var bG, bH, r, bI, bJ, bK, bL, D, am, an, ao, bM, bN, bO, bP, bQ int32
	var bR, bS, ap, bT, bU, E, i, bV, e, bW, bX, bY, bZ, b0, b1, aq int32
	var b2, b3, F, b4, ar, b5, G, b6, s, H, I, J, b7, as, at, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, t, cg, ch, ci, au, cj, ck, cl, K int32
	var av, cm, cn, aw, co, ax, ay, L, N, O, cp, cq, cr, cs, ct, cu int32
	var P, cv, cw, cx int32
	Q = 0
	az = m.G1
	if az == 2 {
		goto m
	}
	j = l0
	c = l1
	R = Q
n:
	aH = m.G1
	if aH == 2 {
		goto o
	}
	k = Q
p:
	aO = m.G1
	if aO != 0 {
		goto q
	}
	l = base.B2i32(c&255 == 14)
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
	C = l
t:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(k == Z) != 0 {
		goto u
	}
	ai = c
v:
	f = ai
	h = C
d:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto w
	}
	aj = base.B2i32(f != 2)
x:
	if aj != 0 {
		goto y
	}
	ak = 1
z:
	if ak != 0 {
		goto A
	}
B:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	aw = j
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = aE
	c = aG
	R = aF
	goto n
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = O
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	m.StepsLeft = b
	return 0
o:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = aN
	goto p
q:
	l = R
	goto r
s:
	if l != 0 {
		T = l
		goto e
	}
	aQ = base.B2i32(c == 0)
	if c == 0 {
		B = aQ
		goto f
	}
	S = c & 3
	if S != 0 {
		B = S
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aR&31 - 5
	switch n {
	case 0:
		f = c
		h = n
		goto d
	default:
		B = n
	case 15:
		T = n
		goto e
	}
f:
	C = B
	goto t
e:
	g = 0
	aS = m.G0
	v = aS - 16
	if c == g {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT&31 != 20 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = aU
g:
	f = A
	h = T
	goto d
b:
	if 44799 < uint32(c) {
		goto F
	}
	U = 8
G:
	o = int32(uint32(c) >> (uint(U) % 32))
	if o == 0 {
		z = g
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aV) <= uint32(o) {
		z = g
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	V = w + 20
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if aW&1 == 0 {
		goto H
	}
	x = V
I:
	W = int32(uint32(o) >> 9)
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aY) <= uint32(W) {
		p = g
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = *(*int32)(unsafe.Add(a, uint32(aZ+W<<2)))
	if y == 0 {
		p = g
		goto i
	}
	X = y + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if a0&1 == 0 {
		goto J
	}
	Y = X
K:
	p = Y + o&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 12
	if p == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	z = a2
h:
	A = z
	goto g
F:
	U = 12
	goto G
H:
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	x = aX
	goto I
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a1
	goto K
L:
	A = 0
	goto g
u:
	aa = 0
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	d = c
N:
	bb = m.G1
	if bb == 2 {
		goto O
	}
	ab = aa
P:
	bi = m.G1
	if bi != 0 {
		goto Q
	}
	ac = base.B2i32(d == 0)
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
T:
	bl = m.G1
	ad = 0
	if base.B2i32(bl == ad)|base.B2i32(ab == ad) != 0 {
		goto U
	}
	ae = d
V:
	af = ae
W:
	bo = m.G1
	if bo == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bz = m.G1
	if bz == 1 {
		L = c
		N = C
		O = 0
		goto a
	}
	ai = ah
	goto v
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	d = ba
	goto N
Y:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ag
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = d
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ag
	ah = 0
	goto j
O:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ab = bh
	goto P
Q:
	ac = aa
	goto R
S:
	if ac != 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk&31 == 5 {
		af = d
		goto W
	}
k:
	goto T
U:
	m.StepsLeft = b - 1
	bm = Fn7637(m, d, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto Y
	}
	ae = bm
	goto V
X:
	ah = af
	goto j
w:
	aj = h
	goto x
y:
	ak = bA
	goto z
A:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 1) != 0 {
		goto Z
	}
aa:
	ck = m.G1
	if ck == 0 {
		goto ab
	}
	goto B
Z:
	al = 2
	q = 0
	bD = m.G1
	if bD == al {
		goto ac
	}
	D = al
	am = q
	an = q
	ao = q
ad:
	bM = m.G1
	if bM == 2 {
		goto ae
	}
	ap = q
af:
	bT = m.G1
	if bT == 0 {
		goto ag
	}
	H = am
	I = an
	J = ao
ah:
	b7 = m.G1
	as = 0
	if base.B2i32(b7 == as)|base.B2i32(ap == as) != 0 {
		goto ai
	}
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
l:
	au = 1
	cj = m.G1
	if cj == au {
		L = f
		N = h
		O = au
		goto a
	}
	goto aa
ac:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = bI
	am = bJ
	an = bL
	ao = bK
	goto ad
al:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	goto l
ae:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ap = bS
	goto af
ag:
	bU = m.G0
	E = bU - 16
	m.G0 = E
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	bV = *(*int32)(unsafe.Add(a, uint32(i+8)))
	e = bV
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if bW != 0 {
		goto an
	}
ao:
	bY = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ&2147418113 == 1717960705 {
		goto ap
	}
	aq = e + 28
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(aq) < uint32(b2+b3<<2) {
		e = aq
		goto am
	}
	s = 0
c:
	H = s
	I = i
	J = E
	goto ah
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b4&2 != 0 {
		s = F
		goto c
	}
	ar = F
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	G = b5 & -4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b6&2 == 0 {
		ar = G
		goto ar
	}
	s = G
	goto c
an:
	bX = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bX != 0 {
		goto aq
	}
	goto ao
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	s = b1
	goto c
ai:
	at = 1
	m.StepsLeft = b - 1
	Fn10887(m, I, H, at, D)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == at {
		goto al
	}
	goto aj
ak:
	m.G0 = J + 16
	goto l
ab:
	m.StepsLeft = b
	return 0
C:
	K = 0
	av = 1
	m.StepsLeft = b - 1
	cm = Fn8753(m, j, f, K, K, av, K)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == av {
		L = f
		N = h
		O = 2
		goto a
	}
	aw = cm
	goto D
E:
	ax = 0
	if ax <= aw {
		goto as
	}
	ay = ax
at:
	m.StepsLeft = b
	return ay
as:
	ay = 6
	goto at
}
func Fn8948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var k, z, A, B, C, D, h, E, F, G, H, d, g, b, p, I int32
	var J, K, L, N, O, P, q, Q, R, l, r, S, c, n, s, T int32
	var t, U, o, V, u, W, X, f, Y, v, w, i, Z, x, y, aa int32
	var ab, ac, ad, ae, af, j, ag, ah, ai int32
	k = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	d = l0
	g = l1
	b = l2
	p = k
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = k
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	c = g
	n = p
	s = k
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	o = n
i:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(q == u) != 0 {
		goto j
	}
	f = d
k:
	Y = m.G1
	if Y != 0 {
		goto l
	}
	if uint32(c) < uint32(f+b) {
		goto m
	}
	v = f
n:
	if 0 < f {
		i = v
		goto a
	}
	if f <= -2 {
		i = c - b
		goto a
	}
	w = base.B2i32(uint32(b) < uint32(c))
o:
	i = w
a:
	Z = m.G1
	if Z == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 16
	D = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = E
	g = F
	b = G
	p = H
	goto c
q:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 16
	m.StepsLeft = e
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
	if g&65280 != 0 {
		goto r
	}
	l = b
s:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(g)
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c = l + 1
	n = r
	s = base.B2i32(r != S)
	goto g
r:
	R = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	l = b + 1
	goto s
h:
	if uint32(b) < uint32(c) {
		goto t
	}
	t = 0
u:
	if s == 0 {
		i = t
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	o = U
	goto i
t:
	t = n
	goto u
j:
	m.StepsLeft = e - 1
	W = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, b, c, d)
	a = m.M
	e = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto q
	}
	f = W
	goto k
l:
	w = f
	goto o
m:
	v = c - b
	goto n
p:
	x = c - b
	if x == i {
		goto v
	}
	y = -400
w:
	m.StepsLeft = e
	return y
v:
	y = x
	goto w
}
func Fn8989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, D, E, F, G, H, b, I, J, K, L, N, O, P, Q, q int32
	var e, g, r, s, t, u, v, R, S, T, U, V, W, X, w, Y int32
	var x, y, Z, aa, z, ab, ac, A, ad, B, i, h, j, k, l, n int32
	var o, ae, C, af, ag, p, ah, ai, aj, ak, al, am, an, c, ao, ap int32
	var aq int32
	f = 0
	D = m.G1
	if D == 2 {
		goto a
	}
	q = l0
	e = l1
	g = l2
	r = f
	s = f
	t = f
	u = f
	v = f
b:
	R = m.G1
	if R == 2 {
		goto c
	}
	w = f
d:
	Y = m.G1
	if Y == 0 {
		goto e
	}
	i = q
	h = e
	j = r
	k = s
	l = t
	n = u
	o = v
f:
	ae = m.G1
	C = 0
	if base.B2i32(ae == C)|base.B2i32(w == C) != 0 {
		goto g
	}
	p = h
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 32
	H = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = I
	e = J
	g = K
	r = Q
	s = L
	t = N
	u = O
	v = P
	goto b
j:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 32
	m.StepsLeft = d
	return 0
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	w = X
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+y)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	z = 8
	ab = *(*int32)(unsafe.Add(a, uint32(g+z)))
	ac = *(*int32)(unsafe.Add(a, uint32(g+y)))
	A = *(*int32)(unsafe.Add(a, uint32(e+z)))
	if 2 <= A {
		goto k
	}
	B = e + 16
l:
	i = x
	h = B
	j = ab
	k = ac
	l = x + Z
	n = aa
	o = A
	goto f
k:
	ad = *(*int32)(unsafe.Add(a, uint32(e+20)))
	B = ad
	goto l
g:
	m.StepsLeft = d - 1
	af = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, i, l, o, h, k, j)
	a = m.M
	d = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto j
	}
	p = af
	goto h
i:
	if p != 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = p
		m.StepsLeft = d
		return 1
	}
	m.StepsLeft = d
	return 0
}
func Fn9018(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ai, aj, ak, al, am, e, an, ao, ap, aq, ar, as, at, d, q int32
	var n, R, S, T, U, au, av, aw, ax, ay, az, aA, v, aB, aC, w int32
	var aD, aE, aF, x, o, y, z, aG, V, aH, aI, aJ, aK, aL, A, B int32
	var C, aM, D, aN, aO, aP, aQ, aR, h, aS, aT, aU, aV, aW, aX, i int32
	var j, p, f, W, r, aY, aZ, a0, a1, a2, a3, a4, s, a5, a6, t int32
	var c, a7, X, a8, a9, Y, ba, bb, bc, u, bd, Z, be, bf, aa, bg int32
	var bh, bi, E, ab, bj, F, G, H, I, J, bk, bl, bm, bn, bo, ac int32
	var bp, bq, br, K, L, N, O, P, Q, bs, bt, bu, bv, bw, bx, k int32
	var by, bz, bA, ad, bB, bC, ae, af, ag, ah, bD, bE, bF, bG, bH, bI int32
	var g, bJ, bK, bL int32
	_ = bl
	l = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	d = l0
	q = l1
	n = l2
	R = l
	S = l
	T = l
	U = l
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	v = l
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	x = R
	o = S
	y = T
	z = U
j:
	aG = m.G1
	V = 0
	if base.B2i32(aG == V)|base.B2i32(v == V) != 0 {
		goto k
	}
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	A = d
	B = q
	C = n
n:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(v == 1) != 0 {
		goto o
	}
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+20))
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = an
	q = ao
	n = ap
	R = at
	S = aq
	T = ar
	U = as
	goto f
c:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ah
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 28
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
	v = aA
	goto h
i:
	aC = m.G0
	w = aC - 272
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+268)) = n
	aD = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+36)))
	x = aF
	o = w
	y = aE
	z = aD
	goto j
k:
	m.StepsLeft = b - 1
	Fn8959(m, o, 256, y, z, x, q, n)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		ae = d
		af = q
		ag = n
		ah = 0
		goto c
	}
	goto l
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(d+128)))
	aK = *(*int32)(unsafe.Add(a, uint32(d+120)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+124)))
	A = aL
	B = aJ
	C = aK
	goto n
o:
	D = 0
	aN = m.G1
	if aN == 2 {
		goto s
	}
	i = B
	j = C
	p = A
	f = o
	W = D
	r = D
t:
	aY = m.G1
	if aY == 2 {
		goto u
	}
	s = D
v:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	c = W
x:
	a7 = m.G1
	if i != 0 {
		goto y
	}
	X = 1
z:
	if X != 0 {
		goto A
	}
	aa = i
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	F = aa
	G = j
	H = p
	I = f
	J = r
D:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(s == 2) != 0 {
		goto E
	}
F:
	bn = m.G1
	if bn == 0 {
		goto G
	}
a:
	br = m.G1
	if br == 0 {
		goto H
	}
d:
	ad = 1
	bB = m.G1
	if bB == ad {
		ae = A
		af = B
		ag = C
		ah = ad
		goto c
	}
	goto p
s:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = aS
	j = aT
	p = aU
	f = aV
	W = aW
	r = aX
	goto t
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = Q
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = P
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	goto d
u:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	s = a4
	goto v
w:
	a6 = m.G0
	t = a6 - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	c = t
	goto x
y:
	X = a7
	goto z
A:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
J:
	a9 = m.G1
	Y = 0
	if base.B2i32(a9 == Y)|base.B2i32(s == Y) != 0 {
		goto K
	}
L:
	bb = m.G1
	if bb == 0 {
		goto a
	}
M:
	bc = m.G1
	if bc == 0 {
		goto N
	}
	u = i
O:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(s == 1) != 0 {
		goto P
	}
Q:
	bf = m.G1
	if bf == 0 {
		goto a
	}
	aa = u
	goto B
I:
	if j != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto J
K:
	m.StepsLeft = b - 1
	Fn5063(m, 25208608, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		K = i
		L = j
		N = p
		O = f
		P = r
		Q = 0
		goto b
	}
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	u = c + 16
	goto O
P:
	m.StepsLeft = b - 1
	Fn5055(m, j, p, 25208608, u)
	a = m.M
	b = m.StepsLeft
	Z = 1
	be = m.G1
	if be == Z {
		K = u
		L = j
		N = p
		O = f
		P = r
		Q = Z
		goto b
	}
	goto Q
C:
	m.StepsLeft = b - 1
	bh = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi == 2 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	ab = E + 76
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	F = E
	G = bj
	H = c + 20
	I = ab
	J = c + 28
	goto D
E:
	m.StepsLeft = b - 1
	bl = Fn5264(m, 4204, H, J)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		K = F
		L = G
		N = H
		O = I
		P = J
		Q = 2
		goto b
	}
	goto F
G:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bo == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	ac = F + 84
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bq = bp & 251
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bq)
	goto a
H:
	m.G0 = c + 32
	goto d
q:
	m.G0 = o + 272
	goto r
}
func Fn9067(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, al, am, an, ao, H, ap, aq, v, I, ar, as, at, au, av, aw int32
	var ax, j, ay, az, J, aA, c, K, aB, aC, k, aD, L, N, aE, aF int32
	var w, aG, l, aH, n, aI, aJ, aK, aL, aM, x, aN, aO, aP, f, O int32
	var P, aQ, aR, aS, aT, aU, aV, aW, g, aX, aY, Q, R, d, S, h int32
	var aZ, a0, a1, T, a2, a3, y, a4, o, a5, i, a6, a7, U, a8, p int32
	var a9, V, ba, q, bb, bc, bd, z, be, A, bf, bg, bh, r, s, t int32
	var bi, bj, bk, bl, bm, bn, B, bo, bp, bq, W, X, br, C, bs, bt int32
	var bu, bv, u, bw, Y, bx, by, bz, bA, bB, Z, bC, bD, e, aa, bE int32
	var bF, bG, bH, bI, bJ, bK, ab, bL, bM, D, bN, bO, E, bP, ac, ad int32
	var bQ, bR, ae, af, bS, bT, bU, bV, bW, bX, bY, ag, bZ, b0, b1, ah int32
	var b2, ai, b3, b4, F, G, b5, b6, b7, b8, b9, ca, aj, cb, cc, cd int32
	ak = m.G1
	if ak == 2 {
		goto f
	}
	v = l0
	I = l1
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	j = 0
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	c = I
	K = l2
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	k = v
m:
	aD = m.G1
	L = 0
	if base.B2i32(aD == L)|base.B2i32(j == L) != 0 {
		goto n
	}
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	w = k
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	l = w
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	C = l
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	u = C
w:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	ai = u
y:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 8
	ao = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	aq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	v = ap
	I = aq
	goto g
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = G
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = F
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = c
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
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
	j = ax
	goto i
j:
	az = m.G0
	J = az - 16
	m.G0 = J
	aA = *(*int32)(unsafe.Add(a, _consts[67]))
	c = J
	K = aA
	goto k
l:
	if K != 0 {
		w = v
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, _consts[59]))
	k = aC
	goto m
n:
	N = 0
	m.StepsLeft = b - 1
	Fn5048(m, k, 25285897, N)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		F = k
		G = N
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	l = c + 12
	goto s
t:
	n = 0
	aI = m.G1
	if aI == 2 {
		goto B
	}
	f = l
	O = n
	P = n
C:
	aQ = m.G1
	if aQ == 2 {
		goto D
	}
	g = n
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	d = O
	S = n
	h = P
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
I:
	a1 = m.G1
	T = 0
	if base.B2i32(a1 == T)|base.B2i32(g == T) != 0 {
		goto J
	}
	y = d
K:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
M:
	o = y
N:
	a5 = m.G1
	if a5 != 0 {
		goto O
	}
	i = h + 12
P:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 1) != 0 {
		goto Q
	}
	p = o
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	q = p
T:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 2) != 0 {
		goto U
	}
V:
	bd = m.G1
	if bd == 0 {
		goto W
	}
	z = q
X:
	be = m.G1
	if be == 0 {
		goto Y
	}
	A = z
Z:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 3) != 0 {
		goto aa
	}
ab:
	bh = m.G1
	if bh == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = 1
	br = m.G1
	if br == X {
		F = l
		G = X
		goto b
	}
	C = W
	goto u
B:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	f = aN
	O = aO
	P = aP
	goto C
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = t
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	W = 0
	goto c
D:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	g = aW
	goto E
F:
	aY = m.G0
	Q = aY - 16
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	d = R
	S = base.B2i32(R == 0)
	h = Q
	goto G
H:
	if S != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0&31 == 5 {
		o = d
		goto N
	}
d:
	goto I
J:
	m.StepsLeft = b - 1
	a2 = Fn7634(m, d, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		r = f
		s = d
		t = 0
		goto a
	}
	y = a2
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	goto M
O:
	i = f
	goto P
Q:
	m.StepsLeft = b - 1
	a7 = Fn9590(m, o, i)
	a = m.M
	b = m.StepsLeft
	U = 1
	a8 = m.G1
	if a8 == U {
		r = i
		s = o
		t = U
		goto a
	}
	p = a7
	goto R
S:
	if p != 0 {
		z = p
		goto X
	}
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ba != 0 {
		A = V
		goto Z
	}
	q = V
	goto T
U:
	m.StepsLeft = b - 1
	Fn5048(m, q, 25257855, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		r = i
		s = q
		t = 2
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = h + 16
	W = z
	goto c
aa:
	m.StepsLeft = b - 1
	Fn5048(m, A, 25220891, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		r = i
		s = A
		t = 3
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = bv
	goto w
x:
	Y = 0
	bx = m.G1
	if bx == 2 {
		goto ad
	}
	e = u
	aa = Y
ae:
	bE = m.G1
	if bE == 2 {
		goto af
	}
	ab = Y
ag:
	bL = m.G1
	if bL == 0 {
		goto ah
	}
	D = aa
ai:
	bN = m.G1
	if bN == 0 {
		goto aj
	}
	E = D
ak:
	bP = m.G1
	ac = 0
	if base.B2i32(bP == ac)|base.B2i32(ab == ac) != 0 {
		goto al
	}
	ae = e
am:
	af = ae
an:
	bS = m.G1
	if bS == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = m.G1
	if b2 == 1 {
		F = u
		G = 2
		goto b
	}
	ai = ah
	goto y
ad:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(Z)))
	bD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e = bC
	aa = bD
	goto ae
ap:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = e
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = E
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	ah = 0
	goto e
af:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ab = bK
	goto ag
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	D = base.B2i32(bM&18432 == 2048)
	goto ai
aj:
	if D != 0 {
		af = e
		goto an
	}
	m.StepsLeft = b - 1
	bO = Fn7591(m, e)
	a = m.M
	b = m.StepsLeft
	E = bO
	goto ak
al:
	ad = 1
	m.StepsLeft = b - 1
	bQ = Fn9492(m, E, e, ad)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == ad {
		goto ap
	}
	ae = bQ
	goto am
ao:
	ah = af
	goto e
z:
	b4 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b4+556))) = ai
	m.G0 = c + 16
	goto A
}
func Fn9104(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, q, ac, ad, ae, c, f, E, af, ag, ah int32
	var ai, aj, ak, al, k, am, d, an, ao, F, G, g, h, H, ap, r int32
	var I, aq, J, ar, as, at, K, au, L, av, l, aw, s, ax, ay, az int32
	var aA, aB, t, aC, aD, aE, n, N, O, aF, aG, aH, aI, aJ, aK, aL int32
	var u, aM, v, aN, P, w, x, aO, Q, R, aP, aQ, e, aR, aS, aT int32
	var S, aU, T, aV, U, V, aW, aX, aY, aZ, a0, a1, y, a2, a3, a4 int32
	var W, a5, a6, i, o, p, a7, a8, a9, z, A, B, C, ba, bb, bc int32
	var bd, be, bf, D, bg, bh, bi int32
	j = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	c = l0
	f = j
	E = j
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	k = j
h:
	am = m.G1
	if am != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	g = f
	h = d
	H = j
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
n:
	aq = m.G1
	J = 0
	if base.B2i32(aq == J)|base.B2i32(k == J) != 0 {
		goto o
	}
p:
	as = m.G1
	if as == 0 {
		goto q
	}
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	l = c
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	a6 = m.G1
	if a6 == 0 {
		goto w
	}
	i = l
	o = g
	p = h
a:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	a9 = m.G1
	if a9 == 0 {
		goto z
	}
	m.StepsLeft = b
	return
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
	c = ac
	f = ae
	E = ad
	goto f
b:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = C
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	m.StepsLeft = b
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	k = al
	goto h
i:
	d = E
	goto j
k:
	if d != 0 {
		i = c
		o = f
		p = d
		goto a
	}
	if c&3 != 0 {
		i = c
		o = f
		p = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 != 12 {
		i = c
		o = f
		p = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	g = F
	h = G
	H = G
	goto l
m:
	r = H
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 27862204 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if I != 0 {
		r = I
		goto A
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5088(m, h, 27862204)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		z = c
		A = g
		B = h
		C = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	K = c + 20
	if g&1 != 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	L = au
C:
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	l = av
	goto t
B:
	L = K
	goto C
u:
	s = 0
	ax = m.G1
	if ax == 2 {
		goto D
	}
	n = l
	N = s
	O = s
E:
	aF = m.G1
	if aF == 2 {
		goto F
	}
	u = s
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
	w = N
	x = O
I:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(u == Q) != 0 {
		goto J
	}
	e = w
K:
	aR = m.G1
	if aR == 0 {
		goto L
	}
M:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(u == 1) != 0 {
		goto N
	}
	T = x
O:
	aV = m.G1
	if aV == 0 {
		goto P
	}
c:
	W = 1
	a5 = m.G1
	if a5 == W {
		z = l
		A = g
		B = h
		C = W
		goto b
	}
	goto v
D:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 12
	aB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n = aC
	N = aE
	O = aD
	goto E
d:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = V
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	goto c
F:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	u = aL
	goto G
H:
	v = n + 256
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	P = aN | 32
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(P)
	w = v
	x = P
	goto I
J:
	R = 1
	m.StepsLeft = b - 1
	aP = Fn5626(m, R, 16)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == R {
		U = w
		V = 0
		goto d
	}
	e = aP
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672960
	goto M
N:
	m.StepsLeft = b - 1
	aT = Fn5626(m, 10, 4)
	a = m.M
	b = m.StepsLeft
	S = 1
	aU = m.G1
	if aU == S {
		U = e
		V = S
		goto d
	}
	T = aT
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(n+276))) = e
	goto c
w:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn5089(m, i, 25217193)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		z = i
		A = o
		B = p
		C = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9116(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, E, F, G, H, g, I, J, K, L, c, h, e, q, N int32
	var O, P, Q, R, S, T, o, U, d, V, W, r, s, t, i, j int32
	var X, p, u, Y, v, Z, aa, ab, w, ac, x, ad, y, ae, af, k int32
	var l, ag, z, ah, ai, A, B, C, aj, ak, al, am, an, ao, n, ap int32
	var aq, ar int32
	f = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	h = l1
	e = f
	q = f
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	o = f
f:
	U = m.G1
	if U != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	t = f
	i = e
	j = d
j:
	X = m.G1
	if X == 0 {
		goto k
	}
l:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(o == v) != 0 {
		goto m
	}
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
p:
	ab = m.G1
	if ab == 0 {
		goto q
	}
	k = i
	l = j
a:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(o == 1) != 0 {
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
	h = J
	e = L
	q = K
	goto d
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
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
	o = T
	goto f
g:
	d = q
	goto h
i:
	if d != 0 {
		k = e
		l = d
		goto a
	}
	if c&3 != 0 {
		k = e
		l = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&31 != 12 {
		k = e
		l = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = r & -2
	t = s
	i = r
	j = s
	goto j
k:
	p = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 27862204 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if u != 0 {
		p = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5088(m, j, 27862204)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		A = i
		B = j
		C = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = c + 20
	if i&1 != 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ad + 240
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	af = ae&65279 | base.B2i32(h&-3 != 0)<<8&256
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(af)
	m.StepsLeft = b
	return h
v:
	x = w
	goto w
r:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25217193)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		A = k
		B = l
		C = z
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9145(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, q, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, r, s, t, g, h, V, n int32
	var u, W, v, X, Y, Z, w, aa, o, ab, ac, x, i, j, ad, y int32
	var ae, af, z, A, B, ag, ah, ai, aj, ak, al, p, am, an, ao int32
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
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	af = m.G1
	if af == 0 {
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
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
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
	if n == 27862332 {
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
	Fn5088(m, h, 27862332)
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
	if g&1 == 0 {
		goto v
	}
	o = w
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if ab == 1 {
		goto x
	}
	x = 2
y:
	m.StepsLeft = b
	return x
v:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	o = aa
	goto w
x:
	ac = *(*int32)(unsafe.Add(a, uint32(o+4)))
	x = ac
	goto y
r:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25185461)
	a = m.M
	b = m.StepsLeft
	y = 1
	ae = m.G1
	if ae == y {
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
func Fn9262(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aw, ax, ay, az, aA, v, aB, aC, aD, c, l, O, aE, aF, aG int32
	var aH, aI, aJ, aK, d, aL, aM, n, aN, P, aO, Q, o, aP, aQ, aR int32
	var aS, aT, p, aU, aV, aW, aX, g, R, S, T, aY, aZ, a0, a1, a2 int32
	var a3, a4, w, a5, a6, e, a7, x, y, z, a8, U, V, a9, ba, q int32
	var bb, A, bc, bd, W, be, X, Y, bf, bg, bh, bi, bj, bk, r, bl int32
	var bm, bn, Z, bo, aa, bp, bq, h, br, bs, bt, bu, bv, bw, ab, bx int32
	var by, s, B, bz, bA, bB, bC, bD, bE, bF, bG, ac, C, ad, bH, bI int32
	var ae, bJ, bK, bL, bM, bN, bO, bP, af, bQ, bR, bS, ag, ah, bT, f int32
	var bU, bV, bW, bX, bY, bZ, ai, b0, b1, D, E, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, aj, ak, ca, cb, cc, cd, ce, cf, cg, al, ch, ci, cj int32
	var ck, cl, cm, t, cn, co, cp, cq, cr, cs, am, ct, cu, u, F, cv int32
	var cw, cx, cy, cz, cA, cB, cC, an, G, ao, cD, cE, ap, cF, cG, cH int32
	var cI, cJ, cK, cL, aq, cM, cN, cO, ar, cP, H, cQ, cR, cS, cT, cU int32
	var cV, as, cW, cX, I, J, cY, cZ, c0, c1, c2, c3, c4, c5, at, au int32
	var c6, c7, c8, c9, da, db, dc, dd, av, de, df, dg, dh, di, i, j int32
	var k, dj, dk, dl, dm, dn, do, K, dp, dq, dr int32
	var L int64
	_ = c6
	N = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	c = l0
	l = l1
	O = N
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	d = N
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	n = O
m:
	aN = m.G1
	if n != 0 {
		goto n
	}
	P = 1
o:
	if P != 0 {
		goto p
	}
q:
	di = m.G1
	if di == 0 {
		goto r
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
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aB
	l = aD
	O = aC
	goto i
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = k
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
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
	d = aK
	goto k
l:
	aM = *(*int32)(unsafe.Add(a, _consts[68]))
	n = base.B2i32(aM != c)
	goto m
n:
	P = aN
	goto o
p:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(d == Q) != 0 {
		goto s
	}
	aa = n
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	h = aa
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	f = c
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	t = h
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	H = f
D:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	goto q
s:
	o = 0
	aP = m.G1
	if aP == 2 {
		goto G
	}
	g = 25299724
	R = o
	S = o
	T = o
H:
	aY = m.G1
	if aY == 2 {
		goto I
	}
	w = o
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	x = R
	y = S
	z = T
L:
	a8 = m.G1
	U = 0
	if base.B2i32(a8 == U)|base.B2i32(w == U) != 0 {
		goto M
	}
	q = g
N:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
	W = q
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bo = m.G1
	if bo == 1 {
		i = c
		j = n
		k = 0
		goto a
	}
	aa = Z
	goto t
G:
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
	g = aU
	R = aX
	S = aV
	T = aW
	goto H
c:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	Z = 0
	goto b
I:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	w = a4
	goto J
K:
	a6 = m.G0
	e = a6 - 32
	m.G0 = e
	L = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = L
	m.StepsLeft = b - 1
	a7 = Fn12688(m, g)
	a = m.M
	b = m.StepsLeft
	x = e
	y = e + 8
	z = a7
	goto L
M:
	V = 0
	m.StepsLeft = b - 1
	a9 = Fn9498(m, y, g, z, V)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		X = g
		Y = V
		goto c
	}
	q = a9
	goto N
O:
	A = 1
	m.StepsLeft = b - 1
	bc = Fn7225(m, q, A)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == A {
		X = q
		Y = A
		goto c
	}
	W = bc
	goto P
Q:
	m.G0 = x + 32
	Z = W
	goto b
u:
	bq = *(*int32)(unsafe.Add(a, _consts[69]))
	h = bq
	goto v
w:
	bs = m.G1
	if bs == 2 {
		goto R
	}
	s = c
	B = h
S:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto T
	}
	ac = 0
U:
	if base.B2i32(bz == 0)|base.B2i32(ac == 0) != 0 {
		goto V
	}
	ae = s
W:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = 1
	bT = m.G1
	if bT == ah {
		i = c
		j = h
		k = ah
		goto a
	}
	f = ag
	goto x
R:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	by = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s = bx
	B = by
	goto S
Y:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = C
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(af))) = s
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = B
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	ag = 0
	goto d
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ac = bG
	goto U
V:
	C = 0
	ad = 1
	m.StepsLeft = b - 1
	bH = Fn10723(m, s, B, C, ad, C)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == ad {
		goto Y
	}
	ae = bH
	goto W
X:
	ag = ae
	goto d
y:
	bV = m.G1
	if bV == 2 {
		goto Z
	}
	D = l
	E = f
aa:
	b2 = m.G1
	b3 = m.G1
	if b3 == 2 {
		goto ab
	}
	aj = 0
ac:
	if base.B2i32(b2 == 0)|base.B2i32(aj == 0) != 0 {
		goto ad
	}
e:
	ck = m.G1
	if ck == 1 {
		i = f
		j = h
		k = 2
		goto a
	}
	goto z
Z:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	D = b0
	E = b1
	goto aa
ae:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ak
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(al))) = D
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = E
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	goto e
ab:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aj = b9
	goto ac
ad:
	ak = 0
	m.StepsLeft = b - 1
	Fn4411(m, D, E, ak)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ae
	}
	goto e
A:
	cm = *(*int32)(unsafe.Add(a, _consts[70]))
	t = cm
	goto B
C:
	co = m.G1
	if co == 2 {
		goto af
	}
	u = f
	F = t
ag:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto ah
	}
	an = 0
ai:
	if base.B2i32(cv == 0)|base.B2i32(an == 0) != 0 {
		goto aj
	}
	ap = u
ak:
	cF = m.G1
	if cF == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cP = m.G1
	if cP == 1 {
		i = f
		j = t
		k = 3
		goto a
	}
	H = ar
	goto D
af:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	cu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	u = ct
	F = cu
	goto ag
am:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = G
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = F
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	ar = 0
	goto f
ah:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	an = cC
	goto ai
aj:
	G = 0
	ao = 1
	m.StepsLeft = b - 1
	cD = Fn10723(m, u, F, G, ao, G)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == ao {
		goto am
	}
	ap = cD
	goto ak
al:
	ar = ap
	goto f
E:
	cR = m.G1
	if cR == 2 {
		goto an
	}
	I = l
	J = H
ao:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto ap
	}
	at = 0
aq:
	if base.B2i32(cY == 0)|base.B2i32(at == 0) != 0 {
		goto ar
	}
g:
	dh = m.G1
	if dh == 1 {
		i = H
		j = t
		k = 4
		goto a
	}
	goto F
an:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	cX = *(*int32)(unsafe.Add(a, uint32(as)+4))
	I = cW
	J = cX
	goto ao
as:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = J
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	goto g
ap:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	at = c5
	goto aq
ar:
	au = 1
	m.StepsLeft = b - 1
	c6 = Fn4414(m, I, au, J)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == au {
		goto as
	}
	goto g
r:
	m.StepsLeft = b
	return 2
}
func Fn9370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, z, A, B, C, D, e, E, F, G, H, I, J, c, g, j int32
	var k, r, s, K, L, N, O, P, Q, R, t, S, T, u, h, b int32
	var U, v, w, V, x, l, n, o, W, y, X, Y, p, Z, aa, ab int32
	var q, ac, ad, ae, af, ag, ah, ai, f, aj, ak, al int32
	i = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	g = l1
	j = l2
	k = l3
	r = i
	s = i
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	t = i
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	h = r
	b = s
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	n = g
	o = h
i:
	W = m.G1
	y = 0
	if base.B2i32(W == y)|base.B2i32(t == y) != 0 {
		goto j
	}
	p = o
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
m:
	q = p
a:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 24
	D = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = E
	g = F
	j = G
	k = H
	r = J
	s = I
	goto c
o:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 24
	m.StepsLeft = d
	return 0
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
	T = m.G0
	u = T - 32
	m.G0 = u
	h = base.B2i32(c == 0)
	b = u
	goto g
h:
	if h == 0 {
		goto p
	}
	w = h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	V = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4438
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if c != 0 {
		goto r
	}
	l = x
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = b + 4
	o = w
	goto i
p:
	v = -1
	if g <= 0 {
		q = v
		goto a
	}
	w = v
	goto q
r:
	l = g - 1
	goto s
j:
	m.StepsLeft = d - 1
	X = Fn9372(m, n, j, k)
	a = m.M
	d = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto o
	}
	p = X
	goto k
l:
	if c == 0 {
		q = p
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	goto m
n:
	m.G0 = b + 32
	m.StepsLeft = d
	return q
}
func Fn9373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, z, A, B, C, D, e, E, F, G, H, I, J, c, g, k int32
	var h, r, s, K, L, N, O, P, Q, R, t, S, T, u, i, b int32
	var U, v, w, V, x, l, n, o, W, y, X, Y, p, Z, aa, ab int32
	var q, ac, ad, ae, af, ag, ah, ai, f, aj, ak, al int32
	j = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	g = l1
	k = l2
	h = l3
	r = j
	s = j
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	t = j
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	i = r
	b = s
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	n = g
	o = i
i:
	W = m.G1
	y = 0
	if base.B2i32(W == y)|base.B2i32(t == y) != 0 {
		goto j
	}
	p = o
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
m:
	q = p
a:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 24
	D = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = E
	g = F
	k = G
	h = H
	r = J
	s = I
	goto c
o:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 24
	m.StepsLeft = d
	return 0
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
	T = m.G0
	u = T - 32
	m.G0 = u
	i = base.B2i32(c == 0)
	b = u
	goto g
h:
	if i == 0 {
		goto p
	}
	w = i
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	V = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4438
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if c != 0 {
		goto r
	}
	l = x
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = b + 4
	o = w
	goto i
p:
	v = -1
	if g <= 0 {
		q = v
		goto a
	}
	w = v
	goto q
r:
	l = g - 1
	goto s
j:
	m.StepsLeft = d - 1
	X = Fn9372(m, n, k, h)
	a = m.M
	d = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto o
	}
	p = X
	goto k
l:
	if c == 0 {
		q = p
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	goto m
n:
	m.G0 = b + 32
	m.StepsLeft = d
	return q
}
func Fn9513(m *base.Module, l0 int32, l1 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, _consts[32]))
	i = al
	goto k
l:
	z = 0
	m.StepsLeft = b - 1
	Fn5048(m, i, 25235307, z)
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
	aq = *(*int32)(unsafe.Add(a, _consts[35]))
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
	ax = Fn9485(m, w, c, v, g)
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
func Fn9551(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, G, H, I, J, e, K, L, N, O, P, c, r, s, t int32
	var u, Q, R, S, T, U, V, W, v, X, g, Y, Z, w, i, j int32
	var k, l, aa, x, y, n, h, ab, z, o, ac, A, ad, ae, p, af int32
	var B, C, ag, ah, q, ai, D, E, aj, ak, al, am, an, ao, ap, f int32
	var aq, ar, as int32
	d = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	c = l0
	r = d
	s = d
	t = d
	u = d
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	v = d
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	w = d
	i = r
	j = s
	k = t
	l = u
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	n = j
	h = k
k:
	ab = m.G1
	if h != 0 {
		goto l
	}
	z = 1
m:
	o = 0
	ac = m.G1
	if base.B2i32(ac == o)|base.B2i32(v == o) != 0 {
		goto n
	}
	A = o
o:
	if A != 0 {
		goto p
	}
	p = n
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	D = h
s:
	E = D
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
a:
	m.StepsLeft = b
	return
d:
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
	r = P
	s = L
	t = N
	u = O
	goto e
v:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
	m.StepsLeft = b
	return
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	v = W
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g&8192 == 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if g&1073745920 != 0 {
		goto a
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = base.B2i32(uint32(g&532676608) < 12582912)
	i = Z
	j = g
	k = 1
	l = Y
	goto i
j:
	if w != 0 {
		E = k
		goto t
	}
	x = 127
	y = int32(uint32(j)>>22) & x
	n = y
	h = base.B2i32(y != x)
	goto k
l:
	z = ab
	goto m
n:
	A = z
	goto o
p:
	m.StepsLeft = b - 1
	ad = Fn4573(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto v
	}
	p = ad
	goto q
r:
	B = 0
	if p < B {
		q = B
		goto c
	}
	C = p & 16777215
	ag = *(*int32)(unsafe.Add(a, _consts[71]))
	if ag <= C {
		q = 0
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[72])))
	q = ah
c:
	ai = *(*int32)(unsafe.Add(a, uint32(q+12)))
	D = ai
	goto s
u:
	m.StepsLeft = b - 1
	Fn5812(m, i, E+l)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn9585(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, z, A, B, C, D, l, E, F, G, f, t, n, H, I, J int32
	var K, L, N, O, g, P, Q, u, e, R, v, S, T, c, U, h int32
	var V, w, x, W, X, d, Y, Z, aa, i, ab, y, ac, ad, j, ae int32
	var af, ag, o, ah, ai, aj, p, q, r, ak, al, am, an, ao, ap, s int32
	var aq, ar, as int32
	k = 0
	z = m.G1
	if z == 2 {
		goto d
	}
	f = l0
	t = k
	n = k
e:
	H = m.G1
	if H == 2 {
		goto f
	}
	g = k
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	e = t
i:
	R = m.G1
	v = 0
	if base.B2i32(R == v)|base.B2i32(g == v) != 0 {
		goto j
	}
	c = f
k:
	U = m.G1
	if U != 0 {
		goto l
	}
	h = base.B2i32(c == -1)
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	i = c
o:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	j = i
b:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	o = j
t:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	aj = m.G1
	if aj == 0 {
		goto w
	}
	m.StepsLeft = b
	return
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = E
	t = G
	n = F
	goto e
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = r
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 12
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
	g = O
	goto g
h:
	Q = m.G0
	u = Q - 16
	m.G0 = u
	e = u
	goto i
j:
	m.StepsLeft = b - 1
	S = Fn4573(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		p = f
		q = n
		r = 0
		goto a
	}
	c = S
	goto k
l:
	h = n
	goto m
n:
	if h != 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[60]))
		i = aa
		goto o
	}
	if 3 <= uint32(c) {
		goto x
	}
y:
	m.G0 = e + 16
	m.StepsLeft = b
	return
x:
	w = 0
	if c < w {
		d = w
		goto c
	}
	x = c & 16777215
	W = *(*int32)(unsafe.Add(a, _consts[71]))
	if W <= x {
		d = 0
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[72])))
	d = X
c:
	Y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if Y != 1 {
		j = d
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if Z&1 != 0 {
		j = d
		goto b
	}
	goto y
p:
	m.StepsLeft = b - 1
	Fn5048(m, i, 25186925, 0)
	a = m.M
	b = m.StepsLeft
	y = 1
	ac = m.G1
	if ac == y {
		p = i
		q = h
		r = y
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ag = *(*int32)(unsafe.Add(a, _consts[73]))
	o = ag
	goto t
u:
	m.StepsLeft = b - 1
	Fn5048(m, o, 25205882, e)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = o
		q = h
		r = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, e, u, o, v, w, x, y, T, z, A, B, p, f, C, U int32
	var h, V, W, X, D, E, q, r, F, G, H, I, J, K, i, L int32
	var s, j, c, g, k, N, l, n, O, Y, t, P, Q, R, S int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if l1-l0 < 9 {
		goto c
	}
	if d < 9 {
		goto d
	}
	e = (l0 + 3) & -4
	if uint32(e) <= uint32(l0) {
		q = d
		goto b
	}
	u = (e - l0) & 3
	if u == 0 {
		goto e
	}
	o = l0
	v = d
	w = u
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = o + x
	T = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	z = v - base.B2i32(-65 < T)
	A = w - x
	if A != 0 {
		o = y
		v = z
		w = A
		goto f
	}
	B = y
	p = z
g:
	if 4294967292 < uint32(l0-e) {
		q = p
		goto b
	}
	f = B
	C = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	h = -65
	V = int32(*(*int8)(unsafe.Add(b, uint32(f+1))))
	W = int32(*(*int8)(unsafe.Add(b, uint32(f+2))))
	X = int32(*(*int8)(unsafe.Add(b, uint32(f+3))))
	D = C - base.B2i32(h < U) - base.B2i32(h < V) - base.B2i32(h < W) - base.B2i32(h < X)
	E = f + 4
	if E != e {
		f = E
		C = D
		goto h
	}
	q = D
b:
	r = e
	F = q
	G = e
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int32)(unsafe.Add(b, uint32(r)))
	I = 7
	J = (int32(uint32(H)>>6) | int32(uint32(H^-1)>>(uint(I)%32))) & 16843009
	K = int32(uint32(J)>>8) + J
	i = F - (int32(uint32(K)>>16)+K)&I
	L = 4
	s = G + L
	j = r + L
	if uint32(l1&-4) <= uint32(j) {
		c = j
		g = i
		k = s
		goto a
	}
	if 3 < i {
		r = j
		F = i
		G = s
		goto i
	}
	c = j
	g = i
	k = s
a:
	if uint32(c) < uint32(l1) {
		goto j
	}
	R = c
	S = g
k:
	*(*int32)(unsafe.Add(b, uint32(l2))) = S
	m.StepsLeft = a
	return R
c:
	c = l0
	g = d
	k = l0
	goto a
d:
	c = l0
	g = d
	k = l0
	goto a
e:
	B = l0
	p = d
	goto g
j:
	N = l1 - k
	l = c
	n = g
	O = N
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	if -64 <= Y {
		goto m
	}
	t = n
n:
	P = 1
	Q = O - P
	if Q != 0 {
		l = l + P
		n = t
		O = Q
		goto l
	}
	R = c + N
	S = t
	goto k
m:
	if n != 0 {
		t = n - 1
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	m.StepsLeft = a
	return l
}
func Fn9607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, E, F, G, H, d, I, J, K, L, N, c, f, q, y int32
	var r, O, P, Q, R, S, T, U, g, V, W, h, i, j, X, z int32
	var Y, Z, k, aa, A, ab, ac, ad, s, l, t, n, ae, af, B, ag int32
	var o, ah, ai, C, aj, u, v, w, x, ak, al, am, an, ao, ap, e int32
	var aq, ar, as int32
	p = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	f = l1
	q = l2
	y = p
	r = p
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	g = p
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	i = q
	j = y
g:
	X = m.G1
	z = 0
	if base.B2i32(X == z)|base.B2i32(g == z) != 0 {
		goto h
	}
	k = f
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	l = k
	t = i
	n = r
k:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	o = t
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 2) != 0 {
		goto n
	}
o:
	C = o
p:
	aj = m.G1
	if aj == 0 {
		goto q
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
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = I
	f = N
	q = J
	y = K
	r = L
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = x
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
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
	g = U
	goto e
f:
	W = m.G0
	h = W - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	i = h + 12
	j = h
	goto g
h:
	m.StepsLeft = b - 1
	Y = Fn9604(m, c, f, i)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		u = f
		v = i
		w = r
		x = 0
		goto a
	}
	k = Y
	goto i
j:
	if k == 0 {
		goto r
	}
	A = c + 16
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac&32 != 0 {
		goto s
	}
	s = A
t:
	l = k - s
	t = s
	n = ab
	goto k
r:
	C = 2
	goto p
s:
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	s = ad
	goto t
l:
	m.StepsLeft = b - 1
	af = Fn9603(m, c, l, n)
	a = m.M
	b = m.StepsLeft
	B = 1
	ag = m.G1
	if ag == B {
		u = l
		v = t
		w = n
		x = B
		goto a
	}
	o = af
	goto m
n:
	m.StepsLeft = b - 1
	Fn9583(m, o, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = l
		v = o
		w = n
		x = 2
		goto a
	}
	goto o
q:
	m.G0 = j + 16
	m.StepsLeft = b
	return C
}
func Fn9620(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, L, N, O, P, Q, e, R, S, T, U, b, u, v, k, V int32
	var W, X, Y, Z, aa, ab, l, ac, w, f, n, ad, x, y, g, o int32
	var ae, z, p, af, A, ag, ah, h, ai, B, C, D, aj, ak, q, al int32
	var am, an, E, i, r, s, ao, ap, F, aq, t, ar, as, G, at, H int32
	var I, J, K, au, av, aw, ax, ay, az, j, aA, aB, aC int32
	d = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	b = l0
	u = d
	v = d
	k = d
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	l = d
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	f = u
	n = v
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	g = f
	o = n
j:
	ae = m.G1
	if g != 0 {
		goto k
	}
	z = 1
l:
	p = 0
	af = m.G1
	if base.B2i32(af == p)|base.B2i32(l == p) != 0 {
		goto m
	}
	A = p
n:
	if A != 0 {
		goto o
	}
	h = o
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	i = g
	r = h
	s = k
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	t = i
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
v:
	G = t
w:
	at = m.G1
	if at == 0 {
		goto x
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
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = R
	u = U
	v = S
	k = T
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = K
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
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
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	f = w & 3145728
	n = w
	goto h
i:
	if f != 0 {
		G = f
		goto w
	}
	x = 127
	y = int32(uint32(n)>>22) & x
	g = base.B2i32(y != x)
	o = y
	goto j
k:
	z = ae
	goto l
m:
	A = z
	goto n
o:
	m.StepsLeft = c - 1
	ag = Fn4573(m, b)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		H = g
		I = o
		J = k
		K = 0
		goto a
	}
	h = ag
	goto p
q:
	B = b + 16
	C = 0
	if h < C {
		q = C
		goto b
	}
	D = h & 16777215
	aj = *(*int32)(unsafe.Add(a, _consts[71]))
	if aj <= D {
		q = 0
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[72])))
	q = ak
b:
	al = *(*int32)(unsafe.Add(a, uint32(b+12)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if am&32 != 0 {
		goto y
	}
	E = B
z:
	i = E
	r = q
	s = al
	goto r
y:
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	E = an
	goto z
s:
	m.StepsLeft = c - 1
	ap = Fn9504(m, i, s, r)
	a = m.M
	c = m.StepsLeft
	F = 1
	aq = m.G1
	if aq == F {
		H = i
		I = r
		J = s
		K = F
		goto a
	}
	t = ap
	goto t
u:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t | as&-3145729
	goto v
x:
	m.StepsLeft = c
	return G
}
func Fn9650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aq, ar, as, at, au, l, av, aw, ax, ay, z, e, A, P, az int32
	var aA, aB, aC, aD, aE, aF, B, aG, aH, n, Q, o, p, q, d, aI int32
	var R, C, aJ, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT, f, r int32
	var D, s, S, T, aU, aV, aW, aX, aY, aZ, a0, U, a1, a2, V, t int32
	var c, a3, W, X, a4, Y, E, F, G, a5, Z, a6, a7, H, a8, a9 int32
	var ba, I, bb, bc, bd, be, bf, bg, bh, h, bi, bj, bk, aa, bl, ab int32
	var bm, j, bn, u, bo, v, bp, w, bq, J, i, ac, ad, ae, af, K int32
	var ag, ah, ai, L, aj, ak, br, k, al, x, N, bs, bt, am, bu, bv int32
	var an, ao, ap, bw, bx, by, bz, bA, bB, y, bC, bD, bE int32
	_ = bt
	O = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	z = l0
	e = l1
	A = l2
	P = O
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	B = O
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	p = e
	q = A
	d = P
l:
	aI = m.G1
	R = 0
	if base.B2i32(aI == R)|base.B2i32(B == R) != 0 {
		goto m
	}
	ab = p
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	x = ab
	N = q
p:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(B == 1) != 0 {
		goto q
	}
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = av
	e = ay
	A = aw
	P = ax
	goto h
d:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ap
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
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
	B = aF
	goto j
k:
	aH = m.G0
	n = aH - 32
	m.G0 = n
	if A != 0 {
		goto t
	}
	if uint32(e) < 256 {
		goto u
	}
	Q = 25165924
v:
	o = Q
c:
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	p = n + 18
	q = o
	d = n
	goto l
t:
	if uint32(e) <= 126 {
		goto w
	}
	if !(uint32(e) <= 65535) {
		o = 25165931
		goto c
	}
x:
	o = 25305724
	goto c
w:
	if uint32(e) < 32 {
		goto x
	}
	o = 25299471
	goto c
u:
	Q = 25305738
	goto v
m:
	C = 0
	aJ = m.G1
	if aJ == 2 {
		goto y
	}
	f = p
	r = 13
	D = q
	s = d
	S = C
	T = C
z:
	aU = m.G1
	if aU == 2 {
		goto A
	}
	U = C
B:
	a1 = m.G1
	if a1 == 0 {
		goto C
	}
	t = S
	c = T
D:
	a3 = m.G1
	if a3 == 0 {
		goto E
	}
	F = r
	G = t
F:
	a5 = m.G1
	Z = 0
	if base.B2i32(a5 == Z)|base.B2i32(U == Z) != 0 {
		goto G
	}
	H = G
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
J:
	I = H
e:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bl = m.G1
	if bl == 1 {
		an = p
		ao = q
		ap = 0
		goto d
	}
	ab = aa
	goto n
y:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	f = aO
	r = aP
	D = aQ
	s = aR
	S = aT
	T = aS
	goto z
L:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = G
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	aa = 0
	goto f
A:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	U = a0
	goto B
C:
	a2 = m.G0
	V = a2 - 32
	m.G0 = V
	t = base.B2i32(f == 0)
	c = V
	goto D
E:
	if t == 0 {
		goto M
	}
	X = t
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	a4 = 520
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4438
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	if f != 0 {
		goto O
	}
	E = Y
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	F = c + 4
	G = X
	goto F
M:
	W = -1
	if r <= 0 {
		I = W
		goto e
	}
	X = W
	goto N
O:
	E = r - 1
	goto P
G:
	m.StepsLeft = b - 1
	a6 = Fn9372(m, F, D, s)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto L
	}
	H = a6
	goto H
I:
	if f == 0 {
		I = H
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ba)
	goto J
K:
	m.G0 = c + 32
	aa = I
	goto f
o:
	j = d + 18
	if j&3 == 0 {
		i = j
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bn == 0 {
		goto Q
	}
	u = d + 19
	if u&3 == 0 {
		i = u
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bo == 0 {
		k = u
		goto b
	}
	v = d + 20
	if v&3 == 0 {
		i = v
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bp == 0 {
		k = v
		goto b
	}
	w = d + 21
	if w&3 == 0 {
		i = w
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bq == 0 {
		k = w
		goto b
	}
	J = d + 22
	if J&3 != 0 {
		k = J
		goto b
	}
	i = J
a:
	ac = i - 5
	ad = i - 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 4
	af = ac + ae
	K = ad + ae
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = K
		goto R
	}
	ai = af
	L = K
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	br = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if br != 0 {
		ai = ak
		L = L + aj
		goto S
	}
	k = ak
b:
	al = k - j
T:
	x = al
	N = j
	goto p
Q:
	al = 0
	goto T
q:
	m.StepsLeft = b - 1
	bt = Fn9530(m, z, N, x)
	a = m.M
	b = m.StepsLeft
	am = 1
	bu = m.G1
	if bu == am {
		an = x
		ao = N
		ap = am
		goto d
	}
	goto r
s:
	m.G0 = d + 32
	m.StepsLeft = b
	return x
}
func Fn9684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aG, aH, aI, aJ, aK, o, aL, aM, aN, aO, e, d, Y, p, aP int32
	var aQ, aR, aS, aT, aU, aV, q, aW, r, aX, Z, aa, ab, D, E, F int32
	var G, aY, ac, H, aZ, a0, a1, a2, a3, f, a4, a5, a6, a7, a8, a9 int32
	var s, t, I, u, J, ad, ba, h, bb, bc, bd, be, bf, bg, bh, K int32
	var bi, ae, L, bj, bk, c, bl, bm, af, i, bn, N, O, ag, bo, P int32
	var ah, bp, ai, bq, br, aj, ak, al, am, bs, bt, bu, bv, bw, bx, g int32
	var by, bz, bA, an, bB, ao, v, j, bC, bD, ap, aq, bE, w, bF, bG int32
	var bH, bI, bJ, k, bK, bL, bM, bN, bO, l, x, ar, Q, R, bP, y int32
	var bQ, bR, bS, bT, bU, bV, bW, S, bX, as, bY, bZ, z, b0, b1, at int32
	var au, av, b2, b3, aw, b4, ax, b5, ay, az, b6, aA, aB, b7, b8, b9 int32
	var ca, cb, cc, n, cd, ce, cf, aC, aD, cg, T, ch, A, ci, cj, ck int32
	var aE, cl, aF, U, V, W, X, cm, cn, co, cp, cq, cr, B, cs, ct int32
	var cu int32
	C = 0
	aG = m.G1
	if aG == 2 {
		goto i
	}
	e = l0
	d = l1
	Y = C
	p = C
j:
	aP = m.G1
	if aP == 2 {
		goto k
	}
	q = C
l:
	aW = m.G1
	if aW != 0 {
		goto m
	}
	r = base.B2i32(d == 0)
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	F = r
	G = p
p:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(q == ac) != 0 {
		goto q
	}
	ao = F
r:
	v = G
	j = ao
s:
	bC = m.G1
	bD = m.G1
	if bD != 0 {
		goto t
	}
	ap = base.B2i32(j != 2)
u:
	if ap != 0 {
		goto v
	}
	aq = 1
w:
	if aq != 0 {
		goto x
	}
	A = e
y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	aE = A
A:
	cl = m.G1
	if cl == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aL
	d = aO
	Y = aM
	p = aN
	goto j
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = X
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = W
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	m.StepsLeft = b
	return 0
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	q = aV
	goto l
m:
	r = Y
	goto n
o:
	if r != 0 {
		D = r
		E = p
		goto b
	}
	Z = d & 3
	if Z != 0 {
		D = Z
		E = p
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = base.B2i32(aa&31 == 5)
	if aa&31 == 5 {
		v = ab
		j = d
		goto s
	}
	D = d
	E = ab
b:
	F = D
	G = E
	goto p
q:
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto C
	}
	s = d
	t = 5
	I = 25250488
	u = 3377
	J = H
	ad = H
D:
	ba = m.G1
	if ba != 0 {
		goto E
	}
	h = 2
F:
	bb = m.G1
	if bb == 2 {
		goto G
	}
	K = H
H:
	bi = m.G1
	ae = 0
	if base.B2i32(bi == ae)|base.B2i32(K == ae) != 0 {
		goto I
	}
	c = J
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	P = t
	ah = h
L:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(K == 1) != 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		U = e
		V = F
		W = G
		X = 0
		goto a
	}
	ao = an
	goto r
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = am
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ak
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	an = 0
	goto c
C:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	s = a4
	t = a5
	I = a6
	u = a7
	J = a8
	ad = a9
	goto D
E:
	h = ad
	goto F
G:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	K = bh
	goto H
I:
	L = 0
	m.StepsLeft = b - 1
	bj = Fn11026(m, s, u, L, L)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aj = t
		ak = h
		al = J
		am = L
		goto d
	}
	c = bj
	goto J
K:
	switch c - 2 {
	case 0, 8:
		ag = h
		goto P
	default:
	}
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	N = h
	O = bm & 31
f:
	if O != t {
		goto Q
	}
	ag = c
P:
	an = ag
	goto c
Q:
	m.StepsLeft = b - 1
	bo = Fn9968(m, u)
	a = m.M
	b = m.StepsLeft
	P = bo
	ah = N
	goto L
e:
	af = 1
	i = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(i) <= 5)&(int32(base.Ui32(int32(43))>>(uint(i)%32))&af) == 0 {
		N = i
		O = c&af | 20
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[63])))
	N = i
	O = bn
	goto f
M:
	m.StepsLeft = b - 1
	Fn5114(m, s, I, P, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bq = m.G1
	if bq == ai {
		aj = P
		ak = ah
		al = c
		am = ai
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ap = v
	goto u
v:
	aq = bC
	goto w
x:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(q == 1) != 0 {
		goto R
	}
	T = e
S:
	ch = m.G1
	if ch == 0 {
		goto T
	}
	A = T
	goto y
R:
	w = 0
	bF = m.G1
	if bF == 2 {
		goto U
	}
	l = e
	x = d
	ar = w
	Q = w
	R = w
V:
	bP = m.G1
	if bP != 0 {
		goto W
	}
	y = 2
X:
	bQ = m.G1
	if bQ == 2 {
		goto Y
	}
	S = w
Z:
	bX = m.G1
	as = 0
	if base.B2i32(bX == as)|base.B2i32(S == as) != 0 {
		goto aa
	}
	z = Q
ab:
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto ac
	}
	at = base.B2i32(z&-9 == 2)
ad:
	if at != 0 {
		goto ae
	}
	au = 1
af:
	if au != 0 {
		goto ag
	}
	az = y
ah:
	b6 = m.G1
	if b6 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = 1
	cg = m.G1
	if cg == aD {
		U = e
		V = j
		W = v
		X = aD
		goto a
	}
	T = aC
	goto S
U:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	bL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = bK
	x = bO
	ar = bL
	Q = bM
	R = bN
	goto V
h:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aB
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	aC = 0
	goto g
W:
	y = ar
	goto X
Y:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	S = bW
	goto Z
aa:
	m.StepsLeft = b - 1
	bY = Fn10217(m, 2117, l, x)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aA = Q
		aB = 0
		goto h
	}
	z = bY
	goto ab
ac:
	at = R
	goto ad
ae:
	au = b0
	goto af
ag:
	av = 1
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(S == av) != 0 {
		goto aj
	}
	ax = l
ak:
	b5 = m.G1
	if b5 != 0 {
		goto al
	}
	ay = av - ax<<1
am:
	az = ay
	goto ah
aj:
	m.StepsLeft = b - 1
	b3 = Fn4201(m, z, l, x)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b4 = m.G1
	if b4 == aw {
		aA = z
		aB = aw
		goto h
	}
	ax = b3
	goto ak
al:
	ay = y
	goto am
ai:
	aC = az
	goto g
T:
	m.StepsLeft = b
	return T
z:
	m.StepsLeft = b - 1
	cj = Fn9629(m, A, j)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		U = A
		V = j
		W = v
		X = 2
		goto a
	}
	aE = cj
	goto A
B:
	aF = 1
	m.StepsLeft = b
	return aE<<(uint(aF)%32) | aF
}
func Fn9692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ac, ad, ae, af, ag, u, ah, ai, aj, d, c, K, ak, al, am int32
	var an, ao, ap, aq, j, ar, as, L, v, g, at, au, N, av, aw, k int32
	var ax, O, P, ay, az, l, aA, Q, aB, aC, aD, aE, aF, w, aG, aH int32
	var aI, n, x, R, aJ, aK, aL, aM, aN, aO, aP, o, aQ, aR, p, q int32
	var r, aS, S, y, aT, aU, h, aV, z, aW, aX, s, aY, aZ, T, a0 int32
	var e, U, a1, V, a2, a3, a4, W, A, a5, B, C, D, a6, a7, a8 int32
	var a9, ba, bb, E, bc, bd, be, X, Y, bf, F, bg, i, f, bh, bi int32
	var Z, bj, bk, aa, ab, bl, G, H, I, bm, bn, bo, bp, bq, br, J int32
	var bs, bt, bu int32
	t = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	d = l0
	c = l1
	K = t
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	j = t
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	v = t
	g = K
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	N = v
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	k = d
o:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(j == O) != 0 {
		goto p
	}
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	l = k
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	F = c
u:
	bg = m.G1
	if bg == 0 {
		ab = F
		goto v
	}
	i = l
	f = F
a:
	bh = m.G1
	if bh == 0 {
		goto w
	}
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	aa = f
z:
	ab = aa
v:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = ah
	c = ai
	K = aj
	goto g
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = I
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	m.StepsLeft = b
	return 0
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	j = aq
	goto i
j:
	as = m.G0
	L = as - 16
	m.G0 = L
	v = base.B2i32(c == 0)
	g = L
	goto k
l:
	if v != 0 {
		i = d
		f = c
		goto a
	}
	if c&3 != 0 {
		i = d
		f = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	N = au&31 - 5
	goto m
n:
	switch N {
	case 0:
	case 1:
		l = d
		goto s
	default:
		i = d
		f = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[60]))
	k = aw
	goto o
p:
	P = 0
	m.StepsLeft = b - 1
	Fn5048(m, k, 25235279, P)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		G = k
		H = c
		I = P
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto B
	}
	n = c
	x = l
	R = Q
C:
	aJ = m.G1
	if aJ == 2 {
		goto D
	}
	o = Q
E:
	aQ = m.G1
	if aQ == 0 {
		goto F
	}
	q = x
	r = R
G:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(o == S) != 0 {
		goto H
	}
	h = q
I:
	aV = m.G1
	if aV != 0 {
		goto J
	}
	z = base.B2i32(0 <= h)
K:
	aW = m.G1
	if aW == 0 {
		goto L
	}
	s = z
M:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(o == 1) != 0 {
		goto N
	}
	e = h
O:
	U = 1
	a1 = m.G1
	V = 0
	if base.B2i32(a1 == V)&base.B2i32(V <= e+1073741824) != 0 {
		A = e<<(uint(U)%32) | U
		goto d
	}
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(o == 2) != 0 {
		goto P
	}
	W = e
Q:
	A = W
d:
	a5 = m.G1
	if a5 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = 1
	bf = m.G1
	if bf == Y {
		G = l
		H = c
		I = Y
		goto b
	}
	F = X
	goto u
B:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n = aG
	x = aI
	R = aH
	goto C
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = D
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = r
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	X = 0
	goto e
D:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	o = aP
	goto E
F:
	aR = m.G0
	p = aR - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	q = p + 12
	r = p
	goto G
H:
	y = 0
	m.StepsLeft = b - 1
	aT = Fn8783(m, n, q, y, y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		B = n
		C = q
		D = y
		goto c
	}
	h = aT
	goto I
J:
	z = n
	goto K
L:
	if z == 0 {
		A = 2
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aX
	goto M
N:
	m.StepsLeft = b - 1
	aZ = Fn9601(m, s, h)
	a = m.M
	b = m.StepsLeft
	T = 1
	a0 = m.G1
	if a0 == T {
		B = s
		C = h
		D = T
		goto c
	}
	e = aZ
	goto O
P:
	m.StepsLeft = b - 1
	a3 = Fn4207(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		B = s
		C = e
		D = 2
		goto c
	}
	W = a3
	goto Q
R:
	m.G0 = r + 16
	X = A
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto x
y:
	Z = 1
	m.StepsLeft = b - 1
	bj = Fn10846(m, f, 143, Z, g)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == Z {
		G = i
		H = f
		I = 2
		goto b
	}
	aa = bj
	goto z
A:
	m.G0 = g + 16
	m.StepsLeft = b
	return ab
}
func Fn9892(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ac, ad, ae, af, ag, r, ah, ai, aj, c, s, t, ak, al, am int32
	var an, ao, ap, aq, u, ar, D, e, as, at, au, av, aw, f, ax, ay int32
	var az, aA, v, E, F, G, aB, aC, aD, aE, aF, aG, aH, w, aI, aJ int32
	var x, aK, g, h, y, i, aL, H, aM, aN, j, aO, aP, I, J, aQ int32
	var aR, K, aS, L, N, aT, O, P, aU, aV, aW, aX, aY, aZ, k, a0 int32
	var a1, a2, Q, a3, l, a4, a5, z, a6, d, a7, a8, R, A, a9, S int32
	var n, ba, B, bb, T, o, U, bc, bd, p, be, V, W, bf, bg, X int32
	var bh, bi, Y, Z, aa, ab, bj, bk, bl, bm, bn, bo, C, bp, bq, br int32
	_ = bg
	q = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	c = l0
	s = q
	t = q
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	u = q
h:
	ar = m.G1
	D = 0
	if base.B2i32(ar == D)|base.B2i32(u == D) != 0 {
		goto i
	}
	l = s
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	z = t
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	V = c
	W = z
n:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(u == 1) != 0 {
		goto o
	}
a:
	bi = m.G1
	if bi == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = ah
	s = aj
	t = ai
	goto f
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ab
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Z
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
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
	u = aq
	goto h
i:
	e = 0
	as = m.G1
	if as == 2 {
		goto q
	}
	v = c
	E = e
	F = e
	G = e
r:
	aB = m.G1
	if aB == 2 {
		goto s
	}
	w = e
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	g = v
	h = E
	y = F
	i = G
v:
	aL = m.G1
	H = 0
	if base.B2i32(aL == H)|base.B2i32(w == H) != 0 {
		goto w
	}
	j = g
x:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto y
	}
	I = base.B2i32(j == 2)
z:
	if I != 0 {
		goto A
	}
	J = 1
B:
	if J != 0 {
		goto C
	}
	N = h
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a3 = m.G1
	if a3 == 1 {
		Y = c
		Z = s
		aa = t
		ab = 0
		goto b
	}
	l = Q
	goto j
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = ax
	E = az
	F = aA
	G = ay
	goto r
d:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = P
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	Q = 0
	goto c
s:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = aH
	goto t
u:
	aJ = m.G0
	x = aJ - 16
	m.G0 = x
	m.StepsLeft = b - 1
	aK = Fn7590(m, v)
	a = m.M
	b = m.StepsLeft
	g = aK
	h = 2
	y = x
	i = x + 15
	goto v
w:
	m.StepsLeft = b - 1
	aM = Fn10571(m, g, i, 4931)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		O = g
		P = 0
		goto d
	}
	j = aM
	goto x
y:
	I = i
	goto z
A:
	J = aO
	goto B
C:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto F
	}
	L = h
G:
	N = L
	goto D
F:
	m.StepsLeft = b - 1
	aR = Fn9525(m, j)
	a = m.M
	b = m.StepsLeft
	K = 1
	aS = m.G1
	if aS == K {
		O = j
		P = K
		goto d
	}
	L = aR
	goto G
E:
	m.G0 = y + 16
	Q = N
	goto c
k:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	z = a5 & 32
	goto l
m:
	if z == 0 {
		goto H
	}
	B = c
I:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if bb&1 != 0 {
		goto J
	}
	T = 96
K:
	o = *(*int32)(unsafe.Add(a, uint32(T+B)))
	if o == 2 {
		goto a
	}
	U = o + 20
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if bc&1 == 0 {
		goto L
	}
	p = U
M:
	if p == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if be&-3 == 0 {
		goto a
	}
	V = p
	W = o
	goto n
H:
	d = c
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&8223 != 8194 {
		goto a
	}
	if d == 0 {
		goto O
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if a8&8220 != 0 {
		goto P
	}
	S = d
Q:
	n = S
R:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(n+94))))
	if ba&32 == 0 {
		d = n
		goto N
	}
	B = n
	goto I
O:
	n = 0
	goto R
P:
	R = d
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(R+20)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if a9&8220 != 0 {
		R = A
		goto S
	}
	S = A
	goto Q
J:
	T = 104
	goto K
L:
	bd = *(*int32)(unsafe.Add(a, uint32(U)))
	p = bd
	goto M
o:
	m.StepsLeft = b - 1
	bg = Fn9530(m, l, 25356926, 20)
	a = m.M
	b = m.StepsLeft
	X = 1
	bh = m.G1
	if bh == X {
		Y = V
		Z = l
		aa = W
		ab = X
		goto b
	}
	goto a
p:
	m.StepsLeft = b
	return l
}
func Fn10084(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, H, I, J, K, g, L, N, O, c, e, s, P, Q, R int32
	var S, T, U, V, q, W, d, X, Y, t, u, v, h, i, Z, r int32
	var w, aa, x, ab, ac, ad, y, ae, z, A, j, k, af, B, ag, ah int32
	var C, D, E, ai, aj, ak, al, am, an, l, ao, ap, aq int32
	var ar, f, as, n, at, o, F int64
	p = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l1
	e = p
	s = p
	f = 0
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	q = p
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
	v = l0
	h = e
	i = d
	n = f
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	x = 0
	if base.B2i32(aa == x)|base.B2i32(q == x) != 0 {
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
	j = h
	k = i
	o = n
a:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
		goto t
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
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int64)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = L
	e = O
	s = N
	f = ar
	goto d
b:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = D
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 20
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
	q = V
	goto f
g:
	d = s
	goto h
i:
	if d != 0 {
		j = e
		k = d
		o = f
		goto a
	}
	if c&3 != 0 {
		j = e
		k = d
		o = f
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		j = e
		k = d
		o = f
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	u = t & -2
	v = u
	h = t
	i = u
	n = as
	goto j
k:
	r = v
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 27865792 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if w != 0 {
		r = w
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5088(m, i, 27865792)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = h
		D = i
		F = n
		E = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	y = c + 20
	if h&1 != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ae
w:
	at = *(*int64)(unsafe.Add(a, uint32(z)))
	if at == n {
		goto x
	}
	A = 0
y:
	m.StepsLeft = b
	return A
v:
	z = y
	goto w
x:
	A = 6
	goto y
r:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25171224)
	a = m.M
	b = m.StepsLeft
	B = 1
	ag = m.G1
	if ag == B {
		C = j
		D = k
		F = o
		E = B
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10325(m *base.Module, l0 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var Q, b, v, f, w, x, y, z, A, k, B, R, p, g, C, D int32
	var q, S, T, E, U, c, F, h, G, H, I, J, K, l, L, V int32
	var r, i, N, O, s, W, X, P, Y, d, Z, t, n, e, aa, u int32
	var o int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	Q = m.G0
	b = Q - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f != 0 {
		goto h
	}
	w = -6
i:
	x = 7
	y = v + w + x
	z = base.I32_div_s(y, x)
	A = 0
	if A < z {
		goto j
	}
	k = A
k:
	B = 7
	R = base.I32_rem_s(v, B)
	p = f - R
	if p < 0 {
		goto l
	}
	g = p
m:
	if 6 < uint32(g) {
		e = k
		goto a
	}
	if int32(1)<<(uint(g)%32)&28 == 0 {
		goto n
	}
	e = k + 1
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aa != 11 {
		o = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if base.B2i32(f == 1)&base.B2i32(uint32(u-29) < 3) != 0 {
		goto e
	}
	if base.B2i32(f == 2)&base.B2i32(u&-2 == 30) != 0 {
		goto e
	}
	if f != 3 {
		o = e
		goto c
	}
	if u != 31 {
		o = e
		goto c
	}
e:
	o = 1
c:
	m.G0 = b + 48
	m.StepsLeft = j
	return o
h:
	w = 1 - f
	goto i
j:
	k = z
	goto k
l:
	g = p + B
	goto m
n:
	if int32(1)<<(uint(g)%32)&97 == 0 {
		e = k
		goto a
	}
	if 6 < y {
		e = k
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11
	if g != 0 {
		goto o
	}
	C = 6
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D - 1
	q = D + 1899
	S = base.I32_rem_s(q, int32(100))
	if q&3 == 0 {
		goto q
	}
r:
	T = base.I32_rem_s(q, int32(400))
	E = base.B2i32(T == 0) | 364
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	U = m.G0
	c = U - 48
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if h != 0 {
		goto t
	}
	G = -6
u:
	H = 7
	I = F + G + H
	J = base.I32_div_s(I, H)
	K = 0
	if K < J {
		goto v
	}
	l = K
w:
	L = 7
	V = base.I32_rem_s(F, L)
	r = h - V
	if r < 0 {
		goto x
	}
	i = r
y:
	if 6 < uint32(i) {
		d = l
		goto b
	}
	if int32(1)<<(uint(i)%32)&28 == 0 {
		goto z
	}
	d = l + 1
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if Z != 11 {
		n = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if base.B2i32(h == 1)&base.B2i32(uint32(t-29) < 3) != 0 {
		goto f
	}
	if base.B2i32(h == 2)&base.B2i32(t&-2 == 30) != 0 {
		goto f
	}
	if h != 3 {
		n = d
		goto d
	}
	if t != 31 {
		n = d
		goto d
	}
f:
	n = 1
d:
	m.G0 = c + 48
	e = n
	goto a
o:
	C = g - 1
	goto p
q:
	if S != 0 {
		E = 365
		goto s
	}
	goto r
t:
	G = 1 - h
	goto u
v:
	l = J
	goto w
x:
	i = r + L
	goto y
z:
	if int32(1)<<(uint(i)%32)&97 == 0 {
		d = l
		goto b
	}
	if 6 < I {
		d = l
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 11
	if i != 0 {
		goto A
	}
	N = 6
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 31
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O - 1
	s = O + 1899
	W = base.I32_rem_s(s, int32(100))
	if s&3 == 0 {
		goto C
	}
g:
	X = base.I32_rem_s(s, int32(400))
	P = base.B2i32(X == 0) | 364
D:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	m.StepsLeft = j - 1
	Y = Fn10325(m, c)
	a = m.M
	j = m.StepsLeft
	d = Y
	goto b
A:
	N = i - 1
	goto B
C:
	if W != 0 {
		P = 365
		goto D
	}
	goto g
	goto g
}
func Fn10350(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ai, aj, ak, al, am, y, an, ao, ap, s, c, O, aq, ar, as int32
	var at, au, av, aw, t, ax, ay, P, Q, f, az, aA, aB, z, R, aC int32
	var S, T, aD, aE, aF, g, aG, aH, aI, aJ, aK, h, aL, aM, aN, aO int32
	var aP, d, i, j, U, V, aQ, aR, aS, aT, aU, aV, aW, u, aX, aY int32
	var W, e, k, aZ, a0, X, Y, A, l, n, a1, v, B, C, a2, Z int32
	var a3, a4, aa, a5, ab, a6, w, a7, o, p, q, a8, ac, a9, ba, ad int32
	var ae, af, bb, bc, bd, D, be, bf, bg, E, F, G, H, bh, bi, bj int32
	var bk, bl, bm, r, bn, bo, bp, ag, ah, bq, I, br, J, bs, bt, bu int32
	var K, L, bv, bw, bx, by, bz, bA, N, bB, bC, bD int32
	var bE int64
	x = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	s = l0
	c = l1
	O = x
h:
	aq = m.G1
	if aq == 2 {
		goto i
	}
	t = x
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	Q = x
	f = O
l:
	az = m.G1
	if az == 0 {
		goto m
	}
n:
	aC = m.G1
	S = 0
	if base.B2i32(aC == S)|base.B2i32(t == S) != 0 {
		goto o
	}
p:
	aE = m.G1
	if aE == 0 {
		goto e
	}
q:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
	I = c
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	J = I
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(t == 2) != 0 {
		goto v
	}
e:
	bu = m.G1
	if bu == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+8))
	s = an
	c = ao
	O = ap
	goto h
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = L
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	m.StepsLeft = b
	return
i:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	t = aw
	goto j
k:
	ay = m.G0
	P = ay - 16
	m.G0 = P
	Q = base.B2i32(c == 0)
	f = P
	goto l
m:
	if Q != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = aB & -2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 27867056 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if R != 0 {
		z = R
		goto y
	}
b:
	goto n
o:
	T = 0
	m.StepsLeft = b - 1
	Fn10347(m, s, c, T)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		K = c
		L = T
		goto a
	}
	goto p
r:
	g = 0
	aG = m.G1
	if aG == 2 {
		goto z
	}
	d = c
	i = g
	j = g
	U = g
	V = g
A:
	aQ = m.G1
	if aQ == 2 {
		goto B
	}
	u = g
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	e = U
	k = V
E:
	aZ = m.G1
	if aZ == 0 {
		goto F
	}
	A = i
	l = j
	n = e
G:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
	C = A
I:
	a2 = m.G1
	Z = 0
	if base.B2i32(a2 == Z)|base.B2i32(u == Z) != 0 {
		goto J
	}
K:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
	aa = C
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	o = aa
	p = l
	q = n
c:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(u == 1) != 0 {
		goto O
	}
P:
	ba = m.G1
	if ba == 0 {
		goto Q
	}
	ad = o
	ae = p
	af = q
R:
	bb = m.G1
	if bb == 0 {
		goto S
	}
	D = ad
T:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(u == 2) != 0 {
		goto U
	}
V:
	bg = m.G1
	if bg == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = 1
	bq = m.G1
	if bq == ah {
		K = c
		L = ah
		goto a
	}
	I = ag
	goto s
z:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = aL
	i = aM
	j = aP
	U = aN
	V = aO
	goto A
d:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = H
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	ag = 0
	goto f
B:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	u = aW
	goto C
D:
	aY = m.G0
	W = aY - 16
	m.G0 = W
	e = base.B2i32(d == 0)
	k = W
	goto E
F:
	if e != 0 {
		o = i
		p = j
		q = e
		goto c
	}
	if d&3 != 0 {
		o = i
		p = j
		q = e
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0&31 != 12 {
		o = i
		p = j
		q = e
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Y = X & -2
	A = Y
	l = X
	n = Y
	goto G
H:
	v = A
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27867056 {
		aa = v
		goto M
	}
	B = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if B != 0 {
		v = B
		goto X
	}
	C = B
	goto I
J:
	m.StepsLeft = b - 1
	Fn5088(m, n, 27867056)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		E = C
		F = l
		G = n
		H = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ab = d + 20
	if l&1 == 0 {
		goto Y
	}
	w = ab
Z:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(w+28))))
	if a7&14336 == 6144 {
		ad = w
		ae = l
		af = n
		goto R
	}
	m.G0 = k + 16
	ag = w
	goto f
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	w = a6
	goto Z
O:
	m.StepsLeft = b - 1
	Fn5089(m, d, 25267125)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a9 = m.G1
	if a9 == ac {
		E = o
		F = p
		G = q
		H = ac
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bc = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	bd = Fn7591(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	D = bc
	goto T
U:
	m.StepsLeft = b - 1
	Fn5048(m, D, 25386467, k)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		E = D
		F = ae
		G = af
		H = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bE = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bE
	J = f + 8
	goto u
v:
	m.StepsLeft = b - 1
	Fn10348(m, s, J)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		K = J
		L = 2
		goto a
	}
	goto e
w:
	m.G0 = f + 16
	goto x
}
func Fn10375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aj, ak, al, am, an, z, ao, ap, aq, r, d, A, ar, as, at int32
	var au, av, aw, ax, s, ay, T, f, az, aA, aB, aC, aD, g, aE, aF int32
	var aG, aH, aI, c, h, i, U, V, aJ, aK, aL, aM, aN, aO, aP, t int32
	var aQ, aR, W, e, j, aS, aT, X, Y, B, k, l, aU, u, C, D int32
	var aV, Z, aW, aX, aa, aY, ab, aZ, v, a0, n, o, p, a1, ac, a2 int32
	var a3, ad, ae, af, a4, a5, a6, E, a7, a8, a9, F, G, H, I, ba int32
	var bb, bc, bd, be, bf, q, bg, bh, bi, ag, bj, w, bk, J, bl, bm int32
	var bn, x, ah, bo, y, bp, K, bq, br, L, bs, ai, bt, bu, N, bv int32
	var bw, bx, O, P, Q, by, bz, bA, bB, bC, bD, R, bE, bF, bG int32
	S = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	r = l0
	d = l1
	A = S
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	s = S
i:
	ay = m.G1
	T = 0
	if base.B2i32(ay == T)|base.B2i32(s == T) != 0 {
		goto j
	}
	w = A
k:
	bk = m.G1
	if bk != 0 {
		goto l
	}
	J = base.B2i32(d == 0)
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	y = J
o:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	L = y
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	ai = L
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	N = ai
u:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(s == 2) != 0 {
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
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	r = ao
	d = aq
	A = ap
	goto g
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = Q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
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
	s = ax
	goto i
j:
	f = 0
	az = m.G1
	if az == 2 {
		goto y
	}
	c = r
	h = f
	i = f
	U = f
	V = f
z:
	aJ = m.G1
	if aJ == 2 {
		goto A
	}
	t = f
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	e = U
	j = V
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	B = h
	k = i
	l = e
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	D = B
H:
	aV = m.G1
	Z = 0
	if base.B2i32(aV == Z)|base.B2i32(t == Z) != 0 {
		goto I
	}
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	aa = D
L:
	aY = m.G1
	if aY == 0 {
		goto M
	}
	n = aa
	o = k
	p = l
b:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(t == 1) != 0 {
		goto N
	}
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	ad = n
	ae = o
	af = p
Q:
	a4 = m.G1
	if a4 == 0 {
		goto R
	}
	E = ad
S:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(t == 2) != 0 {
		goto T
	}
U:
	a9 = m.G1
	if a9 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = m.G1
	if bj == 1 {
		O = r
		P = A
		Q = 0
		goto a
	}
	w = ag
	goto k
y:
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
	U = aG
	V = aH
	goto z
c:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = I
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	ag = 0
	goto e
A:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	t = aP
	goto B
C:
	aR = m.G0
	W = aR - 16
	m.G0 = W
	e = base.B2i32(c == 0)
	j = W
	goto D
E:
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
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	B = Y
	k = X
	l = Y
	goto F
G:
	u = B
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27867056 {
		aa = u
		goto L
	}
	C = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if C != 0 {
		u = C
		goto W
	}
	D = C
	goto H
I:
	m.StepsLeft = b - 1
	Fn5088(m, l, 27867056)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		F = D
		G = k
		H = l
		I = 0
		goto c
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ab = c + 20
	if k&1 == 0 {
		goto X
	}
	v = ab
Y:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(v+28))))
	if a0&14336 == 6144 {
		ad = v
		ae = k
		af = l
		goto Q
	}
	m.G0 = j + 16
	ag = v
	goto e
X:
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = aZ
	goto Y
N:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25267125)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a2 = m.G1
	if a2 == ac {
		F = n
		G = o
		H = p
		I = ac
		goto c
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a5 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	a6 = Fn7591(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	E = a5
	goto S
T:
	m.StepsLeft = b - 1
	Fn5048(m, E, 25386467, j)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		F = E
		G = ae
		H = af
		I = 2
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	J = r
	goto m
n:
	if J != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm&31 != 12 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d+16)))
	x = bn & -2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 27867056 {
		ai = x
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if ah != 0 {
		x = ah
		goto Z
	}
d:
	bo = *(*int32)(unsafe.Add(a, _consts[74]))
	y = bo
	goto o
p:
	K = 1
	m.StepsLeft = b - 1
	bq = Fn10419(m, y, w, d, K)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == K {
		O = y
		P = w
		Q = K
		goto a
	}
	L = bq
	goto q
r:
	m.StepsLeft = b
	return L
t:
	bu = *(*int32)(unsafe.Add(a, _consts[60]))
	N = bu
	goto u
v:
	m.StepsLeft = b - 1
	Fn5048(m, N, 25330035, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		O = N
		P = w
		Q = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10408(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, az, aA, aB, aC, aD, D, aE, aF, aG, u, E, F, aH, aI, aJ int32
	var aK, aL, aM, aN, G, aO, Y, f, aP, aQ, aR, aS, aT, g, aU, aV int32
	var aW, aX, aY, c, h, i, Z, aa, aZ, a0, a1, a2, a3, a4, a5, v int32
	var a6, a7, ab, d, j, a8, a9, ac, ad, H, k, l, ba, w, I, J int32
	var bb, ae, bc, bd, af, be, ag, bf, x, bg, n, o, p, bh, ah, bi int32
	var bj, ai, aj, ak, bk, bl, bm, K, bn, bo, bp, L, N, O, P, bq int32
	var br, bs, bt, bu, bv, q, bw, bx, by, al, bz, e, bA, bB, Q, bC int32
	var R, bD, bE, bF, bG, bH, r, bI, bJ, bK, bL, bM, S, T, y, am int32
	var an, bN, bO, bP, bQ, bR, bS, bT, ao, bU, bV, U, ap, bW, bX, bY int32
	var V, W, bZ, aq, b0, b1, ar, b2, b3, b4, b5, b6, b7, b8, s, b9 int32
	var ca, cb, as, at, cc, z, cd, A, au, ce, cf, B, av, cg, ch, ci int32
	var cj, t, aw, ax, ay, ck, cl, cm, cn, co, cp, X, cq, cr, cs int32
	var ct, cu, cv, cw int64
	C = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	u = l0
	E = C
	F = C
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	G = C
i:
	aO = m.G1
	Y = 0
	if base.B2i32(aO == Y)|base.B2i32(G == Y) != 0 {
		goto j
	}
	e = E
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	Q = u
m:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(G == 1) != 0 {
		goto n
	}
	z = F
o:
	cd = m.G1
	if cd == 0 {
		goto p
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
	D = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	u = aE
	E = aG
	F = aF
	goto g
c:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ay
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aw
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = F
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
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
	G = aN
	goto i
j:
	f = 0
	aP = m.G1
	if aP == 2 {
		goto q
	}
	c = u
	h = f
	i = f
	Z = f
	aa = f
r:
	aZ = m.G1
	if aZ == 2 {
		goto s
	}
	v = f
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	d = Z
	j = aa
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	H = h
	k = i
	l = d
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	J = H
z:
	bb = m.G1
	ae = 0
	if base.B2i32(bb == ae)|base.B2i32(v == ae) != 0 {
		goto A
	}
B:
	bd = m.G1
	if bd == 0 {
		goto C
	}
	af = J
D:
	be = m.G1
	if be == 0 {
		goto E
	}
	n = af
	o = k
	p = l
a:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(v == 1) != 0 {
		goto F
	}
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	ai = n
	aj = o
	ak = p
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	K = ai
K:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(v == 2) != 0 {
		goto L
	}
M:
	bp = m.G1
	if bp == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G1
	if bz == 1 {
		aw = u
		ax = E
		ay = 0
		goto c
	}
	e = al
	goto k
q:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = aU
	h = aV
	i = aY
	Z = aW
	aa = aX
	goto r
b:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = P
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = N
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	al = 0
	goto d
s:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	v = a5
	goto t
u:
	a7 = m.G0
	ab = a7 - 16
	m.G0 = ab
	d = base.B2i32(c == 0)
	j = ab
	goto v
w:
	if d != 0 {
		n = h
		o = i
		p = d
		goto a
	}
	if c&3 != 0 {
		n = h
		o = i
		p = d
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 != 12 {
		n = h
		o = i
		p = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	H = ad
	k = ac
	l = ad
	goto x
y:
	w = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27867056 {
		af = w
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if I != 0 {
		w = I
		goto O
	}
	J = I
	goto z
A:
	m.StepsLeft = b - 1
	Fn5088(m, l, 27867056)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		L = J
		N = k
		O = l
		P = 0
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ag = c + 20
	if k&1 == 0 {
		goto P
	}
	x = ag
Q:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(x+28))))
	if bg&14336 == 6144 {
		ai = x
		aj = k
		ak = l
		goto I
	}
	m.G0 = j + 16
	al = x
	goto d
P:
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = bf
	goto Q
F:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25267125)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bi = m.G1
	if bi == ah {
		L = n
		N = o
		O = p
		P = ah
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bl = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	bm = Fn7591(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	K = bl
	goto K
L:
	m.StepsLeft = b - 1
	Fn5048(m, K, 25386467, j)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		L = K
		N = aj
		O = ak
		P = 2
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = *(*int32)(unsafe.Add(a, _consts[74]))
	Q = bB
	goto m
n:
	R = 0
	bD = m.G1
	if bD == 2 {
		goto R
	}
	S = Q
	T = 32
	y = 27867056
	am = R
	an = R
S:
	bN = m.G1
	if bN == 2 {
		goto T
	}
	ao = R
U:
	bU = m.G1
	if bU == 0 {
		goto V
	}
	V = am
	W = an
W:
	bZ = m.G1
	aq = 0
	if base.B2i32(bZ == aq)|base.B2i32(ao == aq) != 0 {
		goto X
	}
	ar = y
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	cc = m.G1
	if cc == at {
		aw = Q
		ax = e
		ay = at
		goto c
	}
	z = as
	goto o
R:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	S = bI
	T = bJ
	y = bK
	am = bM
	an = bL
	goto S
aa:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = V
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	as = 0
	goto e
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ao = bT
	goto U
V:
	bV = m.G0
	U = bV - 16
	m.G0 = U
	m.StepsLeft = b - 1
	ap = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	bW = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+328)))
	V = bY
	W = U
	goto W
X:
	m.StepsLeft = b - 1
	b0 = Fn5625(m, V, S, T, y)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto aa
	}
	ar = b0
	goto Y
Z:
	m.G0 = W + 16
	as = ar
	goto e
p:
	A = z + 20
	au = z + 16
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ce&1 == 0 {
		goto ab
	}
	B = A
ac:
	*(*int64)(unsafe.Add(a, uint32(B))) = 1
	*(*int32)(unsafe.Add(a, uint32(B+20))) = 2
	av = B + 28
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	ch = cg&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ci&1 == 0 {
		goto ad
	}
	t = A
ae:
	ct = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(t))) = cw
	m.StepsLeft = b
	return z
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	B = cf
	goto ac
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	t = cj
	goto ae
}
func Fn10552(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, aF, P, h, z, Q, R, S, e, T, U, V, W, X int32
	var Y, Z, t, aa, ab, aG, ac, aH, A, j, ad, ae, aI, B, u, v int32
	var i, af, ag, ah, f, aJ, k, ai, C, D, aj, ak, al, am, E, F int32
	var l, w, n, G, o, an, H, ao, I, g, c, p, ap, d, q, aq int32
	var ar, r, x, as, at, au int32
	var s, av, aw, aK, ax, aL, y, ay, aM, az, aN, aA, J, aB, aC, aO int64
	var aD, aE, K int64
	_ = aJ
	L = 0
	N = l1 & 3
	if N != 0 {
		goto i
	}
	i = l0
j:
	af = int32(uint32(l1) >> 2)
	if af == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, _consts[75]))
	if ag != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, _consts[75]))
	if ah != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	f = Fn12702(m, 28)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto n
	}
	if i != 0 {
		at = i
		goto d
	}
a:
	au = 0
o:
	m.StepsLeft = b
	return au
i:
	O = 0
	aF = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[76])))
	P = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h <= P {
		goto p
	}
	z = h
q:
	Q = z & 3
	R = l0 + 20
	s = base.I64_extend_i32_s(aF)
	av = base.I64_extend_i32_s(O)
	if 4 <= h {
		goto r
	}
	Z = R
	aB = av
s:
	t = Z
	aC = aB
	aa = Q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	aD = aO*s + aC
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(aD)
	aE = int64(uint64(aD) >> 32)
	ab = aa - 1
	if ab != 0 {
		t = t + 4
		aC = aE
		aa = ab
		goto t
	}
	K = aE
u:
	if K == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < aG {
		goto w
	}
	ac = 4
	aH = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	A = aH + 1
	m.StepsLeft = b - 1
	j = Fn12701(m, int32(int64(ac<<(uint(A)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto x
	}
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(j+ad))) = int32(1) << (uint(A) % 32)
	*(*int32)(unsafe.Add(a, uint32(j+4))) = A
	ae = j + 12
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	B = aI<<2 + ad
	if B == 0 {
		goto e
	}
	if B == 0 {
		goto e
	}
	base.MemoryCopy(m, ae, l0+12, B)
e:
	m.StepsLeft = b - 1
	Fn12704(m, l0)
	a = m.M
	b = m.StepsLeft
	u = j
y:
	*(*uint32)(unsafe.Add(a, uint32(u+h<<2+20))) = uint32(K)
	*(*int32)(unsafe.Add(a, uint32(u+16))) = h + 1
	v = u
f:
	if v == 0 {
		au = O
		goto o
	}
	i = v
	goto j
p:
	z = P
	goto q
r:
	S = z & 2147483644
	e = R
	aw = av
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ax = aK*s + aw
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(ax)
	T = 4
	U = e + T
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	y = 32
	ay = aL*s + int64(uint64(ax)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(ay)
	V = e + 8
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	az = aM*s + int64(uint64(ay)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(V))) = uint32(az)
	W = e + 12
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	aA = aN*s + int64(uint64(az)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(W))) = uint32(aA)
	J = int64(uint64(aA) >> (uint(y) % 64))
	X = e + 16
	Y = S - T
	if Y != 0 {
		S = Y
		e = X
		aw = J
		goto z
	}
	if Q == 0 {
		K = J
		goto u
	}
	Z = X
	aB = J
	goto s
v:
	v = l0
	goto f
w:
	u = l0
	goto y
x:
	m.StepsLeft = b - 1
	Fn12704(m, l0)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto f
k:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	Fn12705(m, at)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	E = i
	l = i
	n = aj
	o = al
	H = ak
	I = af
	am = E
	F = l
	w = n
	G = o
	an = H
	ao = I
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto A
	}
	g = F
	c = w
	p = ao
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p&1 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ap = Fn10553(m, g, c)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto C
	}
D:
	if ap == 0 {
		goto a
	}
	d = ap
E:
	q = int32(uint32(p) >> 1)
	if q == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq != 0 {
		g = d
		c = aq
		p = q
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 0 {
		g = d
		c = ar
		p = q
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn10553(m, c, c)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto G
	}
	if d == 0 {
		goto a
	}
	at = d
	goto d
c:
	aj = C
	ak = D
	al = 1
	goto g
l:
	C = ag
	D = L
	goto c
m:
	C = ah
	D = L
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 2
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 2684354560001
	aJ = 28508480
	k = *(*int32)(unsafe.Add(a, _consts[75]))
	if k != 0 {
		goto H
	}
	ai = f
I:
	*(*int32)(unsafe.Add(a, _consts[75])) = ai
	if k == 0 {
		C = f
		D = k
		goto c
	}
	aj = f
	ak = k
	al = 0
	goto g
H:
	ai = k
	goto I
A:
	m.StepsLeft = b - 1
	Fn12705(m, w)
	a = m.M
	b = m.StepsLeft
	l = am
	n = an
	o = 1
	F = l
	w = n
	G = o
	goto h
J:
	E = d
	l = d
	n = r
	o = 0
	H = x
	I = q
	am = E
	F = l
	w = n
	G = o
	an = H
	ao = I
	goto h
B:
	d = g
	goto E
C:
	m.StepsLeft = b - 1
	Fn12705(m, g)
	a = m.M
	b = m.StepsLeft
	goto D
F:
	m.StepsLeft = b
	return d
G:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto K
	}
	as = r
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if x != 0 {
		goto J
	}
	g = d
	c = r
	p = q
	goto b
K:
	as = x
	goto L
}
func Fn10554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, K, r, h, e, i, s, t, u, v, w, x, f, c, y int32
	var j, k, z, l, A, B, C, D, E, n, o, F, G, H, p, I int32
	var J, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	d = l0 + 20
	K = *(*int32)(unsafe.Add(b, uint32(d)))
	if K != 0 {
		goto b
	}
	if !(2 <= g) {
		m.StepsLeft = a
		return l0
	}
b:
	r = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	h = int32(uint32(l1) >> 5)
	e = g + h
	i = e + 1
	s = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if s < i {
		goto c
	}
	f = r
d:
	m.StepsLeft = a - 1
	c = Fn12702(m, int32(int64(int32(4)<<(uint(f)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c+12))) = 0
	*(*int32)(unsafe.Add(b, uint32(c+8))) = int32(1) << (uint(f) % 32)
	*(*int32)(unsafe.Add(b, uint32(c+4))) = f
	y = c + 20
	if h != 0 {
		goto f
	}
	k = y
g:
	z = g << 2
	l = l1 & 31
	if l == 0 {
		goto h
	}
	E = 0
	n = k
	o = d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(n))) = int32(int64(F<<(uint(l)%32)) | int64(E))
	G = 4
	H = n + G
	p = int32(uint32(F) >> (uint(32-l) % 32))
	I = o + G
	if uint32(I) < uint32(z+d) {
		E = p
		n = H
		o = I
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(H))) = p
	if p != 0 {
		goto j
	}
	J = e
k:
	q = J
a:
	*(*int32)(unsafe.Add(b, uint32(c+16))) = q
	m.StepsLeft = a - 1
	Fn12705(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return c
c:
	t = s
	u = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	x = t << (uint(v) % 32)
	if x < i {
		t = x
		u = w
		goto l
	}
	f = w
	goto d
e:
	m.StepsLeft = a - 1
	Fn12705(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
f:
	j = h << 2
	if j != 0 {
		goto m
	}
n:
	k = j + c + 20
	goto g
m:
	base.MemoryFill(m, y, int32(0), j)
	goto n
h:
	A = l0 + z + 20
	B = l0 + 24
	if uint32(B) < uint32(A) {
		goto o
	}
	C = B
p:
	D = (C-l0-21)&-4 + 4
	if D == 0 {
		q = e
		goto a
	}
	base.MemoryCopy(m, k, d, D)
	q = e
	goto a
o:
	C = A
	goto p
j:
	J = i
	goto k
}
func Fn10584(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, C, D, E, F, f, G, H, I, J, c, r, s, t, K int32
	var L, N, O, P, Q, R, u, S, T, k, v, d, g, U, w, l int32
	var V, x, y, n, h, o, p, W, z, X, Y, i, Z, A, aa, ab int32
	var q, ac, ad, ae, af, ag, ah, j, ai, aj, ak int32
	e = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	c = l0
	r = e
	s = e
	t = e
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	u = e
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	n = c
	h = r
	o = s
	p = t
i:
	W = m.G1
	z = 0
	if base.B2i32(W == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	i = h
k:
	Z = m.G1
	if Z == 0 {
		goto l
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
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = G
	r = H
	s = J
	t = I
	goto e
m:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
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
	u = R
	goto g
h:
	T = m.G0
	k = T - 16
	m.G0 = k
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	d = c + 4
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto n
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if U&8220 != 0 {
		goto o
	}
	x = g
p:
	y = x
q:
	n = 0
	h = y
	o = k + 15
	p = k
	goto i
b:
	switch c {
	case 0:
		d = 28506500
		goto a
	default:
	case 2:
		goto r
	case 6:
		goto s
	}
	if c&1 != 0 {
		goto t
	}
	v = 28507996
u:
	d = v
	goto a
s:
	d = 28506496
	goto a
r:
	d = 28506492
	goto a
t:
	v = 28506428
	goto u
n:
	y = 0
	goto q
o:
	w = g
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(w+20)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if V&8220 != 0 {
		w = l
		goto v
	}
	x = l
	goto p
j:
	m.StepsLeft = b - 1
	X = Fn10571(m, h, o, 4931)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto m
	}
	i = X
	goto k
l:
	if i == 2 {
		q = n
		goto c
	}
	A = i + 16
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aa&32 == 0 {
		q = A
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	q = ab
c:
	m.G0 = p + 16
	m.StepsLeft = b
	return q
}
func Fn10630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, L, N, O, P, Q, h, R, S, T, U, c, d, g, t, V int32
	var W, X, Y, Z, aa, ab, j, ac, ad, u, v, f, w, k, e, ae int32
	var x, af, ag, y, ah, l, ai, aj, ak, n, al, z, A, B, C, am int32
	var o, an, p, D, E, ao, F, q, G, ap, aq, ar, as, at, H, au int32
	var r, av, I, aw, ax, J, K, ay, az, aA, aB, aC, aD, i, aE, aF int32
	var aG int32
	s = 0
	L = m.G1
	if L == 2 {
		goto h
	}
	c = l0
	d = l1
	g = l2
	t = s
i:
	V = m.G1
	if V == 2 {
		goto j
	}
	j = s
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
	k = d
	e = t
m:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(j == x) != 0 {
		goto n
	}
	y = c
o:
	ah = m.G1
	if ah != 0 {
		goto p
	}
	l = base.B2i32(e == 0)
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
s:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
b:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	c = R
	d = S
	g = T
	t = U
	goto i
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = K
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	m.StepsLeft = b
	return 0
j:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = ab
	goto k
l:
	if d == 0 {
		goto v
	}
	if d&3 != 0 {
		goto w
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ad&1 != 0 {
		goto x
	}
	u = 18
	if c == 0 {
		f = u
		goto a
	}
	if base.B2i32(c&14 == 2)&base.B2i32(174 < uint32(c)) != 0 {
		f = u
		goto a
	}
	if base.B2i32(c&14 == 12)&base.B2i32(174 < uint32(c)) != 0 {
		goto y
	}
	v = d
z:
	f = v
a:
	if g != 0 {
		goto A
	}
	w = 0
B:
	k = w
	e = f
	goto m
v:
	f = d
	goto a
w:
	f = d
	goto a
x:
	f = d
	goto a
y:
	v = 18
	goto z
A:
	w = g + 12
	goto B
n:
	m.StepsLeft = b - 1
	af = Fn9398(m, k, c, e)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		J = c
		K = 0
		goto c
	}
	y = af
	goto o
p:
	l = y
	goto q
r:
	if l != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aj&1 != 0 {
		goto d
	}
	ak = m.G0
	n = ak - 16
	m.G0 = n
	al = *(*int32)(unsafe.Add(a, _consts[39]))
	z = *(*int32)(unsafe.Add(a, _consts[38]))
	if z != 0 {
		o = z
		goto e
	}
	m.StepsLeft = b - 1
	A = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if C == B {
		o = B
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(C+12)))
	o = am
e:
	an = *(*int32)(unsafe.Add(a, uint32(al+44)))
	m.G0 = n + 16
	if base.B2i32(an == o) == 0 {
		goto d
	}
	p = 0
	D = *(*int32)(unsafe.Add(a, _consts[39]))
	E = D + 584
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if ao == p {
		r = p
		goto f
	}
	F = 0
	q = F
	G = F
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if ap == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D+580)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+q)))
	as = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	at = *(*int32)(unsafe.Add(a, uint32(as+36)))
	if ar == at {
		goto g
	}
	H = G + 1
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(H) < uint32(au) {
		q = q + 12
		G = H
		goto C
	}
	r = p
f:
	if r != 0 {
		goto b
	}
d:
	goto s
D:
	r = 1
	goto f
g:
	goto D
t:
	m.StepsLeft = b - 1
	Fn5618(m, g, e)
	a = m.M
	b = m.StepsLeft
	I = 1
	aw = m.G1
	if aw == I {
		J = l
		K = I
		goto c
	}
	goto b
u:
	m.StepsLeft = b
	return 0
}
func Fn10691(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, D, E, F, G, H, f, I, J, K, L, c, e, g, q, N int32
	var O, P, Q, R, S, T, j, U, V, r, d, s, W, X, Y, Z int32
	var k, l, t, u, aa, ab, ac, ad, n, v, w, ae, af, x, ag, y int32
	var z, ah, ai, aj, o, ak, p, al, am, A, B, an, ao, ap, aq, ar int32
	var as, h, at, au, av int32
	var C, aw int64
	i = 0
	D = m.G1
	if D == 2 {
		goto e
	}
	c = l0
	e = l1
	g = l2
	q = i
f:
	N = m.G1
	if N == 2 {
		goto g
	}
	j = i
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	d = q
	s = i
j:
	W = m.G1
	if W == 0 {
		goto k
	}
l:
	ag = m.G1
	y = 0
	if base.B2i32(ag == y)|base.B2i32(j == y) != 0 {
		goto m
	}
n:
	ai = m.G1
	if ai == 0 {
		goto b
	}
c:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	o = e
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
b:
	am = m.G1
	if am == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = I
	e = J
	g = K
	q = L
	goto f
d:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	m.StepsLeft = b
	return
g:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	j = T
	goto h
i:
	V = m.G0
	r = V - 16
	m.G0 = r
	d = r
	s = base.B2i32(c == 0)
	goto j
k:
	if s != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&30 != 2 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if C == 0 {
		goto t
	}
	ad = m.G0
	n = ad - 16
	m.G0 = n
	v = *(*int32)(unsafe.Add(a, _consts[38]))
	if v == 0 {
		goto u
	}
	x = v
v:
	aw = *(*int64)(unsafe.Add(a, uint32(x+8)))
	m.G0 = n + 16
	if base.B2i32(C == aw) == 0 {
		goto c
	}
a:
	goto l
t:
	Y = *(*int32)(unsafe.Add(a, _consts[38]))
	if Y != 0 {
		goto a
	}
	Z = m.G0
	k = 16
	l = Z - k
	m.G0 = l
	m.StepsLeft = b - 1
	t = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(t+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(u+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(u+k)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	m.G0 = l + k
	if ac == aa {
		goto a
	}
	goto c
u:
	m.StepsLeft = b - 1
	w = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	ae = *(*int32)(unsafe.Add(a, uint32(w+28)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	x = af
	goto v
m:
	z = 1
	m.StepsLeft = b - 1
	Fn10665(m, c, e, g, z)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == z {
		A = e
		B = 0
		goto d
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	o = d + 4
	goto p
q:
	p = 1
	m.StepsLeft = b - 1
	Fn10665(m, c, 4959, o, p)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == p {
		A = o
		B = p
		goto d
	}
	goto b
r:
	m.G0 = d + 16
	goto s
}
func Fn10797(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, y, z, A, B, C, c, D, E, F, G, H, I, J, d, o int32
	var p, q, r, s, t, K, L, N, O, P, Q, R, u, S, T, v int32
	var U, w, h, i, j, k, l, n, V, x, W, X, g, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, aj int32
	b = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	d = l0
	o = b
	p = b
	q = b
	r = b
	s = b
	t = b
b:
	K = m.G1
	if K == 2 {
		goto c
	}
	u = b
d:
	S = m.G1
	if S == 0 {
		goto e
	}
	h = o
	i = p
	j = q
	k = r
	l = s
	n = t
f:
	V = m.G1
	x = 0
	if base.B2i32(V == x)|base.B2i32(u == x) != 0 {
		goto g
	}
	g = h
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
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 28
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = D
	o = E
	p = J
	q = F
	r = G
	s = H
	t = I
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 28
	m.StepsLeft = f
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
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	U = *(*int32)(unsafe.Add(a, uint32(d+12)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	h = w & 2097152
	i = w & 524288
	j = T
	k = v & 7
	l = int32(uint32(v)>>3) & 1
	n = U
	goto f
g:
	m.StepsLeft = f - 1
	W = Fn10795(m, j, k, l, n, i, h)
	a = m.M
	f = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto j
	}
	g = W
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if Z != 2 {
		goto k
	}
l:
	m.StepsLeft = f
	return g
k:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 2
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa & -1048577
	goto l
}
func Fn10908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aU, aV, aW, aX, aY, f, aZ, a0, a1, a2, a3, r, k, c, W int32
	var X, a4, a5, a6, a7, a8, a9, ba, s, bb, bc, Y, Z, t, e, l int32
	var bd, u, aa, be, bf, v, w, n, ab, ac, ad, ae, af, x, ag, ah int32
	var ai, y, aj, z, ak, al, bg, A, bh, am, bi, an, bj, ao, bk, bl int32
	var d, bm, B, ap, bn, bo, g, C, o, aq, ar, D, as, at, E, F int32
	var G, au, av, aw, H, I, J, ax, ay, az, aA, bp, aB, bq, aC, br int32
	var K, L, bs, aD, bt, bu, p, N, bv, aE, bw, bx, h, O, q, aF int32
	var aG, P, aH, aI, Q, R, S, aJ, aK, aL, T, U, V, aM, aN, aO int32
	var by, aP, bz, aQ, bA, bB, aR, aS, aT, bC, bD, bE, bF, bG, bH, i int32
	var bI, bJ, bK int32
	j = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	r = l0
	k = l1
	c = l2
	W = j
	X = j
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	s = j
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	t = j
	e = W
	l = X
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	am = t
m:
	bi = m.G1
	if am != 0 {
		goto n
	}
	an = 1
o:
	if an != 0 {
		goto p
	}
	p = c
	N = e
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
a:
	bB = m.G1
	if bB == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = aZ
	k = a0
	c = a1
	W = a2
	X = a3
	goto g
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aT
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	s = ba
	goto i
j:
	bc = m.G0
	Y = bc - 16
	m.G0 = Y
	Z = *(*int32)(unsafe.Add(a, uint32(k+24)))
	t = base.B2i32(Z == 0)
	e = Z
	l = Y
	goto k
l:
	if t != 0 {
		goto a
	}
	u = 0
	aa = e + 20
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if be&1 == u {
		goto u
	}
	v = aa
v:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w <= 0 {
		A = u
		goto c
	}
	if 174 < uint32(c) {
		goto w
	}
	n = c
x:
	ab = *(*int32)(unsafe.Add(a, uint32(v+12)))
	ac = 2
	ad = ab + w<<(uint(ac)%32)
	ae = 1
	af = w - ae
	x = n & af
	ag = *(*int32)(unsafe.Add(a, uint32(ad+x<<(uint(ac)%32))))
	if n != int32(uint32(ag)>>(uint(ae)%32)) {
		goto y
	}
	al = x
z:
	bg = *(*int32)(unsafe.Add(a, uint32(ab+al<<2)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bg
	A = 1
c:
	if A == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[38]))
	am = bh
	goto m
u:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = bf
	goto v
w:
	n = int32(uint32(c) >> 4)
	goto x
y:
	ah = x
	ai = ag
	y = 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai&1 == 0 {
		A = u
		goto c
	}
	aj = 1
	z = (ah + y) & af
	ak = *(*int32)(unsafe.Add(a, uint32(ad+z<<2)))
	if n != int32(uint32(ak)>>(uint(aj)%32)) {
		ah = z
		ai = ak
		y = y + aj
		goto A
	}
	al = z
	goto z
n:
	an = bi
	goto o
p:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(s == ao) != 0 {
		goto B
	}
	d = e
C:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	L = c
E:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
G:
	bu = m.G1
	if bu == 0 {
		goto a
	}
	p = L
	N = d
	goto q
B:
	m.StepsLeft = b - 1
	bk = Fn10025(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		aR = c
		aS = e
		aT = 0
		goto b
	}
	d = bk
	goto C
D:
	B = 0
	ap = d + 20
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if bn&1 == B {
		goto H
	}
	g = ap
I:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C <= 0 {
		K = B
		goto d
	}
	if 174 < uint32(c) {
		goto J
	}
	o = c
K:
	aq = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ar = 2
	D = aq + C<<(uint(ar)%32)
	as = 1
	at = C - as
	E = o & at
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<(uint(ar)%32))))
	if o != int32(uint32(F)>>(uint(as)%32)) {
		goto L
	}
	J = E
	ax = F
M:
	ay = D + J<<2
	az = 1
	if ax&az == 0 {
		goto N
	}
O:
	aB = g + 4
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bq - aC
	*(*int32)(unsafe.Add(a, uint32(aq+J<<2))) = 0
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = br & aC
	K = az
d:
	*(*int32)(unsafe.Add(a, uint32(k+24))) = d
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	L = K
	goto E
H:
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	g = bo
	goto I
J:
	o = int32(uint32(c) >> 4)
	goto K
L:
	G = 1
	au = E
	av = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av&1 == 0 {
		K = B
		goto d
	}
	aw = 1
	H = (G + au) & at
	I = *(*int32)(unsafe.Add(a, uint32(D+H<<2)))
	if o != int32(uint32(I)>>(uint(aw)%32)) {
		G = G + aw
		au = H
		av = I
		goto P
	}
	J = H
	ax = I
	goto M
N:
	aA = g + 8
	bp = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bp - 1
	goto O
F:
	m.StepsLeft = b - 1
	Fn5618(m, r, d)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bt = m.G1
	if bt == aD {
		aR = L
		aS = d
		aT = aD
		goto b
	}
	goto G
r:
	aE = N + 20
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bw&1 == 0 {
		goto Q
	}
	h = aE
R:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O <= 0 {
		goto e
	}
	if 174 < uint32(p) {
		goto S
	}
	q = p
T:
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aG = 2
	P = aF + O<<(uint(aG)%32)
	aH = 1
	aI = O - aH
	Q = q & aI
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<(uint(aG)%32))))
	if q != int32(uint32(R)>>(uint(aH)%32)) {
		goto U
	}
	V = Q
	aM = R
V:
	aN = P + V<<2
	if aM&1 == 0 {
		goto W
	}
X:
	aP = h + 4
	bz = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bz - aQ
	*(*int32)(unsafe.Add(a, uint32(aF+V<<2))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA & aQ
e:
	goto a
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = bx
	goto R
S:
	q = int32(uint32(p) >> 4)
	goto T
U:
	S = 1
	aJ = Q
	aK = R
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK&1 == 0 {
		goto e
	}
	aL = 1
	T = (S + aJ) & aI
	U = *(*int32)(unsafe.Add(a, uint32(P+T<<2)))
	if q != int32(uint32(U)>>(uint(aL)%32)) {
		S = S + aL
		aJ = T
		aK = U
		goto Y
	}
	V = T
	aM = U
	goto V
W:
	aO = h + 8
	by = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = by - 1
	goto X
s:
	m.G0 = l + 16
	goto t
}
func Fn10972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, h, I, J, K, L, i, j, k, r, N int32
	var d, O, P, Q, R, S, T, U, n, V, s, t, W, X, c, Y int32
	var o, Z, u, aa, p, e, ab, ac, ad, v, ae, f, af, w, ag, x int32
	var ah, y, g, ai, z, A, B, C, aj, ak, al, am, an, ao, l, ap int32
	var aq, ar int32
	q = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	i = l0
	j = l1
	k = l2
	r = q
e:
	N = m.G1
	if N != 0 {
		goto f
	}
	d = 0
g:
	O = m.G1
	if O == 2 {
		goto h
	}
	n = q
i:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(n == s) != 0 {
		goto j
	}
	c = j
k:
	Y = m.G1
	if Y != 0 {
		goto l
	}
	o = base.B2i32(c == 0)
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	p = o
	e = d
o:
	ab = m.G1
	if ab == 0 {
		goto p
	}
q:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	f = e
s:
	af = m.G1
	if af == 0 {
		goto t
	}
	x = f
u:
	ah = m.G1
	if ah != 0 {
		goto v
	}
	y = c
w:
	g = y
a:
	ai = m.G1
	if ai == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = I
	j = L
	k = J
	r = K
	goto e
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = b
	return 0
f:
	d = r
	goto g
h:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	n = U
	goto i
j:
	t = 0
	m.StepsLeft = b - 1
	W = Fn10909(m, i, j, k, t)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = i
		A = j
		B = d
		C = t
		goto b
	}
	c = W
	goto k
l:
	o = i
	goto m
n:
	if o != 0 {
		g = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if u == 0 {
		g = d
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	p = aa&15 - 7
	e = 0
	goto o
p:
	switch p {
	case 0:
		g = e
		goto a
	default:
		x = e
		goto u
	case 4:
	}
	goto q
r:
	m.StepsLeft = b - 1
	ad = Fn10970(m, 2, c, k)
	a = m.M
	b = m.StepsLeft
	v = 1
	ae = m.G1
	if ae == v {
		z = p
		A = c
		B = e
		C = v
		goto b
	}
	f = ad
	goto s
t:
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if w == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ag&15 != 7 {
		g = f
		goto a
	}
c:
	m.StepsLeft = b
	return 0
v:
	y = x
	goto w
x:
	m.StepsLeft = b
	return g
}
func Fn11051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, G, H, I, J, K, d, L, N, O, P, Q, R, j, h, k int32
	var f, l, v, S, T, U, V, W, X, Y, n, Z, aa, c, o, i int32
	var p, g, ab, w, q, ac, x, y, ad, ae, r, af, z, s, t, ag int32
	var ah, A, ai, B, aj, C, D, E, F, ak, al, am, an, ao, ap, e int32
	var aq, ar, as int32
	u = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	j = l0
	h = l1
	k = l3
	f = l4
	l = l5
	v = u
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	n = u
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	i = j
	p = k
	g = v
g:
	ab = m.G1
	if i != 0 {
		goto h
	}
	w = 1
i:
	q = 0
	ac = m.G1
	if base.B2i32(ac == q)|base.B2i32(n == q) != 0 {
		goto j
	}
	x = q
k:
	if x != 0 {
		goto l
	}
	r = p
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	s = i
	t = h
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	B = f
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = L
	h = N
	k = O
	f = P
	l = Q
	v = R
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 24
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
	n = Y
	goto e
f:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	i = base.B2i32(f == o)
	p = o
	g = c
	goto g
h:
	w = ab
	goto i
j:
	x = w
	goto k
l:
	y = 0
	m.StepsLeft = b - 1
	ad = Fn8062(m, f, l, y, -1)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		C = i
		D = h
		E = p
		F = y
		goto a
	}
	r = ad
	goto m
n:
	z = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	s = g + 8
	t = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn11053(m, 5030, s, r, t)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		C = s
		D = t
		E = r
		F = A
		goto a
	}
	B = ah
	goto q
r:
	m.G0 = g + 32
	m.StepsLeft = b
	return B
}
func Fn11054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, G, H, I, J, K, d, L, N, O, P, Q, R, j, h, f int32
	var k, l, u, S, T, U, V, W, X, Y, n, Z, aa, c, v, i int32
	var o, g, ab, w, p, ac, x, y, ad, ae, q, af, z, r, s, ag int32
	var ah, A, ai, B, aj, C, D, E, F, ak, al, am, an, ao, ap, e int32
	var aq, ar, as int32
	t = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	j = l0
	h = l1
	f = l4
	k = l5
	l = l6
	u = t
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	n = t
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	i = j
	o = l
	g = u
g:
	ab = m.G1
	if i != 0 {
		goto h
	}
	w = 1
i:
	p = 0
	ac = m.G1
	if base.B2i32(ac == p)|base.B2i32(n == p) != 0 {
		goto j
	}
	x = p
k:
	if x != 0 {
		goto l
	}
	q = o
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	r = i
	s = h
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	B = f
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = L
	h = N
	f = O
	k = P
	l = Q
	u = R
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 24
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
	n = Y
	goto e
f:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	v = 0
	i = base.B2i32(f == v)
	o = v
	g = c
	goto g
h:
	w = ab
	goto i
j:
	x = w
	goto k
l:
	y = 0
	m.StepsLeft = b - 1
	ad = Fn8062(m, f, k, y, -1)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		C = i
		D = h
		E = o
		F = y
		goto a
	}
	q = ad
	goto m
n:
	z = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	r = g + 8
	s = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn11053(m, 5030, r, q, s)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		C = r
		D = s
		E = q
		F = A
		goto a
	}
	B = ah
	goto q
r:
	m.G0 = g + 32
	m.StepsLeft = b
	return B
}
func Fn11058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, G, H, I, J, K, d, L, N, O, P, Q, R, j, h, k int32
	var f, l, v, S, T, U, V, W, X, Y, n, Z, aa, c, o, i int32
	var p, g, ab, w, q, ac, x, y, ad, ae, r, af, z, s, t, ag int32
	var ah, A, ai, B, aj, C, D, E, F, ak, al, am, an, ao, ap, e int32
	var aq, ar, as int32
	u = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	j = l0
	h = l1
	k = l3
	f = l4
	l = l5
	v = u
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	n = u
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	i = j
	p = k
	g = v
g:
	ab = m.G1
	if i != 0 {
		goto h
	}
	w = 1
i:
	q = 0
	ac = m.G1
	if base.B2i32(ac == q)|base.B2i32(n == q) != 0 {
		goto j
	}
	x = q
k:
	if x != 0 {
		goto l
	}
	r = p
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	s = i
	t = h
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	B = f
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = L
	h = N
	k = O
	f = P
	l = Q
	v = R
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 24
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
	n = Y
	goto e
f:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	i = base.B2i32(f == o)
	p = o
	g = c
	goto g
h:
	w = ab
	goto i
j:
	x = w
	goto k
l:
	y = 0
	m.StepsLeft = b - 1
	ad = Fn8062(m, f, l, y, -1)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		C = i
		D = h
		E = p
		F = y
		goto a
	}
	r = ad
	goto m
n:
	z = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	s = g + 8
	t = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn11053(m, 5031, s, r, t)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		C = s
		D = t
		E = r
		F = A
		goto a
	}
	B = ah
	goto q
r:
	m.G0 = g + 32
	m.StepsLeft = b
	return B
}
func Fn11252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, L, N, O, P, Q, d, R, S, T, U, V, e, f, c, l int32
	var r, W, X, Y, Z, aa, ab, ac, n, ad, ae, s, t, h, i, u int32
	var v, af, w, ag, ah, o, ai, j, aj, x, y, z, ak, al, A, am int32
	var an, p, q, B, C, ao, ap, D, aq, E, ar, F, G, H, I, J int32
	var K, as, at, au, av, aw, ax, g, ay, az, aA int32
	k = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	e = l0
	f = l1
	c = l2
	l = k
	r = k
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	n = k
e:
	ad = m.G1
	ae = m.G1
	if ae != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+12)))
	h = s
	i = t
	u = base.B2i32(t == 5092)
g:
	if u != 0 {
		goto h
	}
	v = 1
i:
	if v != 0 {
		goto j
	}
	j = e
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	p = f
	q = c
	B = h
	C = i
m:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
	E = j
o:
	ar = m.G1
	if ar == 0 {
		goto p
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
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = R
	f = V
	c = S
	l = T
	r = U
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = K
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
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
	n = ac
	goto e
f:
	h = l
	i = r
	u = l
	goto g
h:
	v = ad
	goto i
j:
	af = m.G1
	w = 0
	if base.B2i32(af == w)|base.B2i32(n == w) != 0 {
		goto q
	}
	o = e
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	j = o
	goto k
q:
	m.StepsLeft = b - 1
	ag = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e, f, c)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		F = e
		G = f
		H = c
		I = h
		J = i
		K = 0
		goto a
	}
	o = ag
	goto r
s:
	m.StepsLeft = b
	return o
l:
	x = 16
	y = *(*int32)(unsafe.Add(a, uint32(h+x)))
	z = f + 4
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	al = *(*int32)(unsafe.Add(a, uint32(c+x)))
	A = ak + (al^-1)<<2
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	p = am
	q = an
	B = y
	C = A
	goto m
n:
	m.StepsLeft = b - 1
	ap = m.T0[q].(func(*base.Module, int32, int32) int32)(m, j, p)
	a = m.M
	b = m.StepsLeft
	D = 1
	aq = m.G1
	if aq == D {
		F = j
		G = p
		H = q
		I = B
		J = C
		K = D
		goto a
	}
	E = ap
	goto o
p:
	m.StepsLeft = b
	return E
}
func Fn11281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, I, J, K, L, N, O, j, P, e, Q, f, k, l, R, n int32
	var o, p, S, T, q, b, r, d, g, U, V, h, s, W, X, t int32
	var u, v, w, Y, x, y, Z, aa, ab, ac, ad, ae, af, z, ag, ah int32
	var ai, aj, ak, al, am, A, an, ao, B, C, i, ap, D, E, aq, ar int32
	var as, at, au, av, aw, F, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI int32
	var G int64
	H = m.G1
	if H == 2 {
		goto a
	}
	j = 0
b:
	P = m.G1
	if P == 0 {
		goto c
	}
d:
	Y = m.G1
	x = 0
	if base.B2i32(Y == x)|base.B2i32(j == x) != 0 {
		goto e
	}
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	m.StepsLeft = c
	return 0
a:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	j = O
	goto b
c:
	e = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(Q+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+f)))
	R = *(*int32)(unsafe.Add(a, uint32(l+f)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	p = l1 + e
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	q = 2
	b = S - T<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = b - e
	r = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 28
	U = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if !(uint32(U<<(uint(q)%32)+b+44) < uint32(g)) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	h = 8
	*(*int64)(unsafe.Add(a, uint32(d-h))) = 0
	s = 12
	W = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	X = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	t = 24
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(u))) = 286326787
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = X
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = k
	G = 8589934594
	*(*int64)(unsafe.Add(a, uint32(b+h))) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*int32)(unsafe.Add(a, uint32(d-s))) = u
	*(*int32)(unsafe.Add(a, uint32(d-v))) = R
	*(*int32)(unsafe.Add(a, uint32(d-t))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-w))) = W
	m.StepsLeft = c
	return 10
e:
	y = 0
	Z = m.G1
	if Z == 2 {
		goto i
	}
	z = y
j:
	ag = m.G1
	if ag == 2 {
		goto k
	}
	A = y
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	i = z
n:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(A == D) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
r:
	aC = m.G1
	if aC == 1 {
		goto h
	}
	goto f
i:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	z = af
	goto j
s:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + F
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = i
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + F
	goto r
k:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	A = am
	goto l
m:
	ao = m.G0
	B = ao - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn10804(m, i, E)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == E {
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
func Fn11282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, I, J, K, L, N, O, j, P, e, Q, f, k, l, R, n int32
	var o, p, S, T, q, b, r, d, g, U, V, h, s, W, X, t int32
	var u, v, w, Y, x, y, Z, aa, ab, ac, ad, ae, af, z, ag, ah int32
	var ai, aj, ak, al, am, A, an, ao, B, C, i, ap, D, E, aq, ar int32
	var as, at, au, av, aw, F, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI int32
	var G int64
	H = m.G1
	if H == 2 {
		goto a
	}
	j = 0
b:
	P = m.G1
	if P == 0 {
		goto c
	}
d:
	Y = m.G1
	x = 0
	if base.B2i32(Y == x)|base.B2i32(j == x) != 0 {
		goto e
	}
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	m.StepsLeft = c
	return 0
a:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	j = O
	goto b
c:
	e = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(Q+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+f)))
	R = *(*int32)(unsafe.Add(a, uint32(l+f)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	p = l1 + e
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	q = 2
	b = S - T<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = b - e
	r = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 28
	U = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if !(uint32(U<<(uint(q)%32)+b+48) < uint32(g)) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	h = 8
	*(*int64)(unsafe.Add(a, uint32(d-h))) = 0
	s = 12
	W = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	X = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	t = b + 28
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 24
	*(*int32)(unsafe.Add(a, uint32(b+u))) = X
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = k
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = 2
	G = 8589934594
	*(*int64)(unsafe.Add(a, uint32(b+h))) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*int32)(unsafe.Add(a, uint32(d-s))) = t
	*(*int32)(unsafe.Add(a, uint32(d-v))) = R
	*(*int32)(unsafe.Add(a, uint32(d-u))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-w))) = W
	m.StepsLeft = c
	return 10
e:
	y = 0
	Z = m.G1
	if Z == 2 {
		goto i
	}
	z = y
j:
	ag = m.G1
	if ag == 2 {
		goto k
	}
	A = y
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	i = z
n:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(A == D) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
r:
	aC = m.G1
	if aC == 1 {
		goto h
	}
	goto f
i:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	z = af
	goto j
s:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + F
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = i
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + F
	goto r
k:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	A = am
	goto l
m:
	ao = m.G0
	B = ao - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn10804(m, i, E)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == E {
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
func Fn11287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, H, I, J, K, L, N, j, O, e, P, f, k, l, Q, n int32
	var o, p, R, S, q, b, r, d, g, T, U, s, h, V, W, t int32
	var u, v, w, X, x, y, Y, Z, aa, ab, ac, ad, ae, z, af, ag int32
	var ah, ai, aj, ak, al, A, am, an, B, C, i, ao, D, E, ap, aq int32
	var ar, as, at, au, av, F, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int32
	G = m.G1
	if G == 2 {
		goto a
	}
	j = 0
b:
	O = m.G1
	if O == 0 {
		goto c
	}
d:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(j == x) != 0 {
		goto e
	}
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	m.StepsLeft = c
	return 0
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
	goto b
c:
	e = 4
	P = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(P+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+f)))
	Q = *(*int32)(unsafe.Add(a, uint32(l+f)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	p = l1 + e
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	q = 2
	b = R - S<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = b - e
	r = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 28
	T = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if !(uint32(T<<(uint(q)%32)+b+44) < uint32(g)) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d-s))) = 0
	h = 12
	V = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	W = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	t = 24
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(u))) = 286326787
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = W
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = k
	*(*int32)(unsafe.Add(a, uint32(b+h))) = 2
	*(*int64)(unsafe.Add(a, uint32(b+4))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(d-h))) = u
	*(*int32)(unsafe.Add(a, uint32(d-v))) = Q
	*(*int32)(unsafe.Add(a, uint32(d-t))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-w))) = V
	m.StepsLeft = c
	return 10
e:
	y = 0
	Y = m.G1
	if Y == 2 {
		goto i
	}
	z = y
j:
	af = m.G1
	if af == 2 {
		goto k
	}
	A = y
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	i = z
n:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(A == D) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	aB = m.G1
	if aB == 1 {
		goto h
	}
	goto f
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = ae
	goto j
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + F
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + F
	goto r
k:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = al
	goto l
m:
	an = m.G0
	B = an - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn10804(m, i, E)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == E {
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
func Fn11288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, H, I, J, K, L, N, j, O, e, P, f, k, l, Q, n int32
	var o, p, R, S, q, b, r, d, g, T, U, s, h, V, W, t int32
	var u, v, X, w, x, Y, Z, aa, ab, ac, ad, ae, y, af, ag, ah int32
	var ai, aj, ak, al, z, am, an, A, B, i, ao, C, D, ap, aq, ar int32
	var as, at, au, av, E, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH int32
	var F int64
	G = m.G1
	if G == 2 {
		goto a
	}
	j = 0
b:
	O = m.G1
	if O == 0 {
		goto c
	}
d:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(j == w) != 0 {
		goto e
	}
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	m.StepsLeft = c
	return 0
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
	goto b
c:
	e = 4
	P = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(P+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+f)))
	Q = *(*int32)(unsafe.Add(a, uint32(l+f)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	p = l1 + e
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	q = 2
	b = R - S<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = b - e
	r = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 28
	T = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if !(uint32(T<<(uint(q)%32)+b+48) < uint32(g)) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d-s))) = 0
	h = 12
	V = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	W = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	t = b + 28
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 24
	*(*int32)(unsafe.Add(a, uint32(b+u))) = W
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = k
	F = 8589934594
	*(*int64)(unsafe.Add(a, uint32(b+h))) = F
	*(*int64)(unsafe.Add(a, uint32(b+4))) = F
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(d-h))) = t
	*(*int32)(unsafe.Add(a, uint32(d-v))) = Q
	*(*int32)(unsafe.Add(a, uint32(d-u))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-16))) = V
	m.StepsLeft = c
	return 10
e:
	x = 0
	Y = m.G1
	if Y == 2 {
		goto i
	}
	y = x
j:
	af = m.G1
	if af == 2 {
		goto k
	}
	z = x
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	i = y
n:
	ao = m.G1
	C = 0
	if base.B2i32(ao == C)|base.B2i32(z == C) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	aB = m.G1
	if aB == 1 {
		goto h
	}
	goto f
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	y = ae
	goto j
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + E
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + E
	goto r
k:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	z = al
	goto l
m:
	an = m.G0
	A = an - 16
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	i = B
	goto n
o:
	D = 1
	m.StepsLeft = c - 1
	Fn10804(m, i, D)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == D {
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
func Fn11294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, H, I, J, K, L, N, j, O, e, P, f, k, l, Q, n int32
	var o, p, R, S, q, b, r, d, g, T, U, h, s, V, W, t int32
	var u, v, w, X, x, y, Y, Z, aa, ab, ac, ad, ae, z, af, ag int32
	var ah, ai, aj, ak, al, A, am, an, B, C, i, ao, D, E, ap, aq int32
	var ar, as, at, au, av, F, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int32
	G = m.G1
	if G == 2 {
		goto a
	}
	j = 0
b:
	O = m.G1
	if O == 0 {
		goto c
	}
d:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(j == x) != 0 {
		goto e
	}
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	m.StepsLeft = c
	return 0
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
	goto b
c:
	e = 4
	P = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(P+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+f)))
	Q = *(*int32)(unsafe.Add(a, uint32(l+f)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	p = l1 + e
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	q = 2
	b = R - S<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = b - e
	r = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 28
	T = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if !(uint32(T<<(uint(q)%32)+b+48) < uint32(g)) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	h = 8
	*(*int64)(unsafe.Add(a, uint32(d-h))) = 0
	s = 12
	V = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	W = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	t = b + 28
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 24
	*(*int32)(unsafe.Add(a, uint32(b+u))) = W
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = k
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = 2
	*(*int64)(unsafe.Add(a, uint32(b+h))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(d-s))) = t
	*(*int32)(unsafe.Add(a, uint32(d-v))) = Q
	*(*int32)(unsafe.Add(a, uint32(d-u))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-w))) = V
	m.StepsLeft = c
	return 10
e:
	y = 0
	Y = m.G1
	if Y == 2 {
		goto i
	}
	z = y
j:
	af = m.G1
	if af == 2 {
		goto k
	}
	A = y
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	i = z
n:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(A == D) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	aB = m.G1
	if aB == 1 {
		goto h
	}
	goto f
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = ae
	goto j
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + F
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + F
	goto r
k:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = al
	goto l
m:
	an = m.G0
	B = an - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn10804(m, i, E)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == E {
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
func Fn11324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, A, B, C, D, E, b, F, G, H, I, J, K, L, N, O int32
	var P, g, h, d, i, r, s, t, u, v, w, Q, R, S, T, U int32
	var V, W, x, X, Y, Z, aa, ab, ac, ad, ae, j, k, l, n, o int32
	var p, q, af, y, ag, ah, z, ai, aj, ak, al, am, an, ao, c, ap int32
	var aq, ar int32
	e = 0
	A = m.G1
	if A == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	r = e
	s = e
	t = e
	u = e
	v = e
	w = e
b:
	Q = m.G1
	if Q == 2 {
		goto c
	}
	x = e
d:
	X = m.G1
	if X == 0 {
		goto e
	}
	j = d
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
f:
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(x == y) != 0 {
		goto g
	}
	z = g
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 40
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
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = F
	h = G
	d = H
	i = I
	r = P
	s = J
	t = K
	u = L
	v = N
	w = O
	goto b
j:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 40
	m.StepsLeft = f
	return 0
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	x = W
	goto d
e:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ae = *(*int32)(unsafe.Add(a, uint32(d+24)))
	j = ae
	k = ad
	l = Y
	n = Z
	o = aa
	p = ab
	q = ac
	goto f
g:
	m.StepsLeft = f - 1
	ag = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, k, j)
	a = m.M
	f = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto j
	}
	z = ag
	goto h
i:
	m.StepsLeft = f
	return z
}
func Fn11575(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, S, T, U, V, W, h, X, Y, Z, aa, d, b, f, z, ab int32
	var ac, ad, ae, af, ag, ah, o, ai, i, aj, e, ak, al, am, j, k int32
	var an, A, ao, ap, g, aq, B, p, ar, C, D, E, q, r, s, t int32
	var as, u, v, w, x, at, F, au, av, aw, ax, ay, az, aA, G, aB int32
	var aC, aD, aE, aF, aG, aH, H, aI, aJ, y, aK, I, J, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, K, aT, aU, aV, aW, aX, L, aY, aZ, N, O int32
	var P, Q, R, a0, a1, a2, a3, a4, a5, l, a6, a7, a8 int32
	_ = aL
	n = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	d = l0
	b = l1
	f = n
	z = n
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	o = n
g:
	ai = m.G1
	if ai != 0 {
		goto h
	}
	i = base.B2i32(uint32(b) < 8193)
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	j = f
	k = i
k:
	an = m.G1
	A = 0
	if base.B2i32(an == A)|base.B2i32(o == A) != 0 {
		goto l
	}
	g = j
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	D = d
	E = b
o:
	q = D
	r = E
	s = g
	t = k
a:
	as = m.G1
	if as == 0 {
		goto p
	}
	u = q
	v = r
	w = s
	x = t
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	m.StepsLeft = c
	return
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = X
	b = aa
	f = Y
	z = Z
	goto e
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = R
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	m.StepsLeft = c
	return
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
	i = z
	goto i
j:
	if i != 0 {
		q = d
		r = b
		s = f
		t = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto t
	}
u:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if am == -1 {
		u = d
		v = b
		w = f
		x = e
		goto b
	}
	if 4294967284 <= uint32(b) {
		u = d
		v = b
		w = f
		x = e
		goto b
	}
	j = b + 12
	k = e
	goto k
t:
	ak = *(*int32)(unsafe.Add(a, uint32(e+4)))
	al = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(b) <= uint32(ak-al) {
		q = d
		r = b
		s = f
		t = e
		goto a
	}
	goto u
l:
	m.StepsLeft = c - 1
	ao = Fn5787(m, j)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		N = d
		O = b
		P = j
		Q = k
		R = 0
		goto c
	}
	g = ao
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	B = 8
	*(*int32)(unsafe.Add(a, uint32(g+B))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+4))) = b
	p = d + B
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	C = ar + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	D = C
	E = p
	goto o
p:
	m.StepsLeft = c
	return
q:
	F = 0
	au = m.G1
	if au == 2 {
		goto v
	}
	G = F
w:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	H = F
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	y = G
A:
	aK = m.G1
	I = 0
	if base.B2i32(aK == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
E:
	L = 1
	aY = m.G1
	if aY == L {
		N = u
		O = v
		P = w
		Q = x
		R = L
		goto c
	}
	goto r
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	G = aA
	goto w
F:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + K
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = y
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + K
	goto E
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	H = aH
	goto y
z:
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	y = aJ
	goto A
B:
	J = 1
	m.StepsLeft = c - 1
	aL = Fn12649(m, 25393356, 33, J, y)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == J {
		goto F
	}
	goto C
D:
	m.StepsLeft = c - 1
	Fn12496(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, z, A, B, C, D, c, E, F, G, H, I, J, K, d, h int32
	var i, q, r, s, t, L, N, O, P, Q, R, S, u, T, U, v int32
	var w, x, j, k, b, l, V, n, W, X, o, p, Y, y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, e, ai, aj, ak int32
	var al int64
	g = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	d = l0
	h = l1
	i = l2
	q = g
	r = g
	s = g
	t = g
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	u = g
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	j = q
	k = r
	b = s
	l = t
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	o = k
	p = l
i:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(u == y) != 0 {
		goto j
	}
a:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	m.StepsLeft = f
	return
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 28
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = E
	h = F
	i = G
	q = K
	r = H
	s = I
	t = J
	goto c
m:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 28
	m.StepsLeft = f
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	u = S
	goto e
f:
	U = m.G0
	v = U - 16
	m.G0 = v
	w = d + 456
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	j = w
	k = base.B2i32(x == 0)
	b = v
	l = x
	goto g
h:
	if k != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+336)))
	if l == n {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	o = d + 4
	p = d + 276
	goto i
j:
	m.StepsLeft = f - 1
	Fn11649(m, o, p, h, i, 187, b)
	a = m.M
	f = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto m
	}
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(d+336)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	m.G0 = b + 16
	goto l
}
func Fn11912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, C, D, E, F, G, c, H, I, J, K, L, N, O, P, f int32
	var g, h, k, u, v, w, x, Q, R, S, T, U, V, W, y, X int32
	var l, z, Y, Z, aa, ab, ac, i, j, n, o, p, q, ad, A, ae int32
	var af, r, ag, s, t, ah, B, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	e = 0
	C = m.G1
	if C == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
	k = l3
	u = e
	v = e
	w = e
	x = e
b:
	Q = m.G1
	if Q == 2 {
		goto c
	}
	y = e
d:
	X = m.G1
	if X == 0 {
		goto e
	}
	i = g
	j = h
	n = u
	o = v
	p = w
	q = x
f:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(y == A) != 0 {
		goto g
	}
h:
	af = m.G1
	if af == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 32
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = H
	g = I
	h = J
	k = K
	u = P
	v = L
	w = N
	x = O
	goto b
k:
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 32
	m.StepsLeft = b
	return
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	y = W
	goto d
e:
	l = 4
	z = f + l
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = *(*int32)(unsafe.Add(a, uint32(g+l)))
	aa = *(*int32)(unsafe.Add(a, uint32(h+l)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	i = ac
	j = ab
	n = aa
	o = z
	p = Y
	q = Z
	goto f
g:
	m.StepsLeft = b - 1
	Fn11913(m, p, q, i, n, j, k)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto k
	}
	goto h
i:
	r = i + j
	if r != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto j
l:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	s = r
	t = ag + r<<2 - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if ah != 0 {
		goto o
	}
	B = s - 1
	if B != 0 {
		s = B
		t = t - 4
		goto n
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	m.StepsLeft = b
	return
}
func Fn11915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, C, D, E, F, G, c, H, I, J, K, L, N, O, P, f int32
	var g, h, k, u, v, w, x, Q, R, S, T, U, V, W, y, X int32
	var l, z, Y, Z, aa, ab, ac, i, j, n, o, p, q, ad, A, ae int32
	var af, r, ag, s, t, ah, B, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	e = 0
	C = m.G1
	if C == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
	k = l3
	u = e
	v = e
	w = e
	x = e
b:
	Q = m.G1
	if Q == 2 {
		goto c
	}
	y = e
d:
	X = m.G1
	if X == 0 {
		goto e
	}
	i = g
	j = h
	n = u
	o = v
	p = w
	q = x
f:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(y == A) != 0 {
		goto g
	}
h:
	af = m.G1
	if af == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 32
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = H
	g = I
	h = J
	k = K
	u = P
	v = L
	w = N
	x = O
	goto b
k:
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 32
	m.StepsLeft = b
	return
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	y = W
	goto d
e:
	l = 4
	z = f + l
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = *(*int32)(unsafe.Add(a, uint32(g+l)))
	aa = *(*int32)(unsafe.Add(a, uint32(h+l)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	i = ac
	j = ab
	n = aa
	o = z
	p = Y
	q = Z
	goto f
g:
	m.StepsLeft = b - 1
	Fn11916(m, p, q, i, n, j, k)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto k
	}
	goto h
i:
	r = i + j
	if r != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto j
l:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	s = r
	t = ag + r<<2 - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if ah != 0 {
		goto o
	}
	B = s - 1
	if B != 0 {
		s = B
		t = t - 4
		goto n
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	m.StepsLeft = b
	return
}
func Fn11961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, K, L, N, O, P, h, Q, R, S, T, f, d, c, q, U int32
	var V, W, X, Y, Z, aa, l, ab, ac, ad, r, e, ae, af, i, ag int32
	var s, ah, ai, n, aj, t, ak, u, v, w, al, am, x, o, an, ao int32
	var ap, aq, ar, as, at, au, y, av, z, A, aw, ax, B, ay, az, C int32
	var aA, aB, D, E, aC, aD, aE, p, aF, F, aG, aH, aI, aJ, aK, aL int32
	var aM, g, G, aN, H, aO, I, J, aP, aQ, aR, aS, aT, aU, j, aV int32
	var aW, aX int32
	k = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	f = l0
	d = l1
	c = l2
	q = k
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	l = k
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	r = k
	e = q
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	i = f
l:
	ag = m.G1
	s = 0
	if base.B2i32(ag == s)|base.B2i32(l == s) != 0 {
		goto m
	}
	n = i
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	t = n
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	v = t
r:
	w = v
s:
	al = m.G1
	if al == 0 {
		goto t
	}
	o = w
u:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	H = o
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = Q
	d = R
	c = S
	q = T
	goto f
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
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
	l = aa
	goto h
i:
	if !(c <= 0) {
		ac = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+486))))
		r = base.B2i32(ad != 1)
		e = ac
		goto j
	}
	m.StepsLeft = b
	return 0
k:
	if r != 0 {
		t = f
		goto p
	}
	if 0 <= e {
		w = f
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+336)))
	i = af
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn11659(m, i, d, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		I = i
		J = 0
		goto c
	}
	n = ah
	goto n
o:
	m.StepsLeft = b
	return n
q:
	u = base.B2i32(e < 0)
	if e < 0 {
		o = u
		goto u
	}
	v = u
	goto r
t:
	if e != 95 {
		am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))))
		x = 1
		m.StepsLeft = b
		return int32(uint32(am)>>(uint(x)%32)) & x
	}
	m.StepsLeft = b
	return 1
v:
	ao = m.G1
	if ao == 2 {
		goto y
	}
	y = 0
z:
	av = m.G1
	z = 0
	if base.B2i32(av == z)&base.B2i32(z <= c) != 0 {
		goto A
	}
	aF = m.G1
	F = 0
	if base.B2i32(aF == F)|base.B2i32(y == F) != 0 {
		goto B
	}
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = 1
	aN = m.G1
	if aN == G {
		I = o
		J = G
		goto c
	}
	H = g
	goto w
E:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	g = 0
	goto a
y:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	y = au
	goto z
A:
	A = 0
	if c == A {
		p = A
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[78]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[79]))))
	if B == 0 {
		goto F
	}
	if c == 1 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[78]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(az+B<<4)+uint32(_consts[79]))))
	if C == 0 {
		goto G
	}
	if c == 2 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[78]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aB+C<<4)+uint32(_consts[79]))))
	if D == 0 {
		goto H
	}
	if c == 3 {
		goto b
	}
	E = 4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[78]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+D<<(uint(E)%32))+uint32(_consts[79]))))
	if aE == 0 {
		p = E
		goto d
	}
b:
	p = 0
d:
	g = p
	goto a
F:
	g = 1
	goto a
G:
	g = 2
	goto a
H:
	g = 3
	goto a
B:
	m.StepsLeft = b - 1
	Fn12553(m, 25342232, 25298967, 365, 25246120)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto E
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return H
}
func Fn12000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, Y, Z, aa, ab, ac, i, ad, ae, af, ag, ah, c, l, t, h int32
	var n, ai, aj, ak, al, am, an, ao, o, ap, p, aq, q, ar, I, as int32
	var at, r, s, au, J, j, av, aw, ax, ay, az, e, aA, aB, aC, aD int32
	var aE, aF, aG, f, u, v, K, L, N, O, aH, aI, aJ, aK, aL, aM int32
	var aN, P, aO, aP, Q, R, S, w, x, d, y, aQ, z, aR, aS, A int32
	var B, aT, T, aU, aV, aW, aX, aY, aZ, a0, a1, a2, g, a3, a4, a5 int32
	var a6, C, D, a7, U, a8, a9, V, W, ba, bb, bc, X, bd, E, F int32
	var G, be, bf, bg, bh, bi, bj, k, bk, bl, bm int32
	var bn int64
	H = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	c = l0
	l = l1
	t = l2
	h = l3
	n = H
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	o = H
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	p = t & 8
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	q = p
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	r = q
	s = n
m:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(o == J) != 0 {
		goto n
	}
o:
	C = r
	D = s
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	V = C
	W = D
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
v:
	bc = m.G1
	X = 0
	if base.B2i32(bc == X)&base.B2i32(base.I32_extend8_s(h) < X) != 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = ad
	l = ae
	t = af
	h = ag
	n = ah
	goto e
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = G
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	o = ao
	goto g
h:
	p = t
	goto i
j:
	if p != 0 {
		V = p
		W = n
		goto t
	}
	q = base.B2i32(0 <= base.I32_extend8_s(h))
	goto k
l:
	if q != 0 {
		C = q
		D = n
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+200)))
	as = *(*int32)(unsafe.Add(a, uint32(c+172)))
	at = *(*int32)(unsafe.Add(a, uint32(c+204)))
	r = at - I
	s = I - as
	goto m
n:
	j = 0
	av = m.G1
	if av == 2 {
		goto y
	}
	f = c
	u = s
	v = r
	K = j
	L = j
	N = j
	O = j
z:
	aH = m.G1
	if aH == 2 {
		goto A
	}
	P = j
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	w = K
	x = L
	d = N
	y = O
D:
	aQ = m.G1
	if aQ == 0 {
		goto E
	}
	A = x
	B = y
F:
	aT = m.G1
	T = 0
	if base.B2i32(aT == T)|base.B2i32(P == T) != 0 {
		goto G
	}
b:
	aV = m.G1
	if aV == 0 {
		goto H
	}
c:
	a6 = m.G1
	if a6 == 1 {
		E = r
		F = s
		G = 0
		goto a
	}
	goto o
y:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	f = aA
	u = aB
	v = aC
	K = aG
	L = aD
	N = aE
	O = aF
	goto z
I:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	goto c
A:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = aN
	goto B
C:
	aP = m.G0
	Q = aP - 16
	m.G0 = Q
	R = f + 456
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	w = R
	x = base.B2i32(S == 0)
	d = Q
	y = S
	goto D
E:
	if x != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+336)))
	if y == z {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	bn = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bn
	A = f + 4
	B = f + 276
	goto F
G:
	m.StepsLeft = b - 1
	Fn11649(m, A, B, u, v, 187, d)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto I
	}
	goto b
H:
	aW = *(*int32)(unsafe.Add(a, uint32(f+336)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	m.G0 = d + 16
	goto c
q:
	m.StepsLeft = b - 1
	Fn11597(m, l, h)
	a = m.M
	b = m.StepsLeft
	U = 1
	a8 = m.G1
	if a8 == U {
		E = C
		F = D
		G = U
		goto a
	}
	goto r
s:
	m.StepsLeft = b
	return
u:
	m.StepsLeft = b - 1
	Fn11592(m, l, h)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		E = V
		F = W
		G = 2
		goto a
	}
	goto v
w:
	bd = *(*int32)(unsafe.Add(a, uint32(c+336)))
	*(*int32)(unsafe.Add(a, uint32(c+456))) = bd
	goto x
}
func Fn12032(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ad, ae, af, ag, ah, k, ai, aj, ak, al, h, e, A, B, am int32
	var an, ao, ap, aq, ar, as, s, at, au, C, av, l, c, aw, D, ax int32
	var E, F, ay, az, aA, aB, aC, aD, aE, G, aF, aG, aH, aI, aJ, aK int32
	var aL, H, aM, aN, f, t, aO, I, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var J, aX, aY, aZ, a0, a1, a2, a3, a4, K, a5, L, a6, N, a7, a8 int32
	var n, u, a9, O, v, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj int32
	var o, w, x, y, P, bk, bl, bm, bn, bo, bp, bq, Q, br, R, d int32
	var S, bs, bt, z, T, U, p, bu, V, bv, bw, W, g, bx, by, bz int32
	var bA, bB, bC, bD, bE, j, bF, bG, bH, X, Y, bI, Z, bJ, aa, ab int32
	var ac, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS int32
	var bT, bU int64
	_ = aP
	r = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	h = l0
	e = l1
	A = r
	B = r
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	s = r
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	l = A
	c = B
i:
	aw = m.G1
	if l != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	n = e
	u = l
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Z = n
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = ai
	e = aj
	A = al
	B = ak
	goto e
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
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
	au = m.G0
	C = au - 16
	m.G0 = C
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(av == 113)
	c = C
	goto i
j:
	D = aw
	goto k
l:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(s == E) != 0 {
		goto s
	}
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	goto m
s:
	F = 0
	ay = m.G1
	if ay == 2 {
		goto v
	}
	G = F
w:
	aF = m.G1
	if aF == 2 {
		goto x
	}
	H = F
y:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	t = G
A:
	aO = m.G1
	I = 0
	if base.B2i32(aO == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
E:
	a2 = m.G1
	if a2 == 1 {
		aa = e
		ab = l
		ac = 0
		goto a
	}
	goto t
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto w
F:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + J
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + J
	goto E
x:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	H = aL
	goto y
z:
	aN = m.G0
	f = aN - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 6412
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25259727
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25298886
	*(*int32)(unsafe.Add(a, uint32(f))) = 25302788
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn12643(m, 28475344, 25402235, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = h + 28
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 - N
	a7 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N - a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bT
	n = a8
	u = L
	goto o
p:
	O = 2
	v = 0
	ba = m.G1
	if ba == O {
		goto G
	}
	o = n
	w = u
	x = O
	y = c
	P = v
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	Q = v
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	d = P
	S = v
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
N:
	bu = m.G1
	V = 0
	if base.B2i32(bu == V)|base.B2i32(Q == V) != 0 {
		goto O
	}
	W = d
P:
	g = W
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	bI = m.G1
	if bI == Y {
		aa = n
		ab = u
		ac = Y
		goto a
	}
	Z = X
	goto q
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = bf
	w = bj
	x = bg
	y = bh
	P = bi
	goto H
S:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	X = 0
	goto b
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	Q = bq
	goto J
K:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	d = R
	S = base.B2i32(R == 0)
	goto L
M:
	if S != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = bt - z
	U = d + z
	p = (-12 - U) & 3
	if uint32(T) < uint32(p) {
		goto c
	}
	if !(uint32(T-p) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = p + z + 16
		g = p + (U + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn11577(m, o, 16, 4)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto S
	}
	W = bv
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(x)
	by = 137
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(by)
	bU = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bU
	X = g
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Z
}
func Fn12034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ad, ae, af, ag, ah, k, ai, aj, ak, al, h, e, A, B, am int32
	var an, ao, ap, aq, ar, as, s, at, au, C, av, l, c, aw, D, ax int32
	var E, F, ay, az, aA, aB, aC, aD, aE, G, aF, aG, aH, aI, aJ, aK int32
	var aL, H, aM, aN, f, t, aO, I, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var J, aX, aY, aZ, a0, a1, a2, a3, a4, K, a5, L, a6, N, a7, a8 int32
	var n, u, a9, O, v, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj int32
	var o, w, x, y, P, bk, bl, bm, bn, bo, bp, bq, Q, br, R, d int32
	var S, bs, bt, z, T, U, p, bu, V, bv, bw, W, g, bx, by, bz int32
	var bA, bB, bC, bD, bE, j, bF, bG, bH, X, Y, bI, Z, bJ, aa, ab int32
	var ac, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS int32
	var bT, bU int64
	_ = aP
	r = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	h = l0
	e = l1
	A = r
	B = r
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	s = r
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	l = A
	c = B
i:
	aw = m.G1
	if l != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	n = e
	u = l
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Z = n
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = ai
	e = aj
	A = al
	B = ak
	goto e
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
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
	au = m.G0
	C = au - 16
	m.G0 = C
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(av == 115)
	c = C
	goto i
j:
	D = aw
	goto k
l:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(s == E) != 0 {
		goto s
	}
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	goto m
s:
	F = 0
	ay = m.G1
	if ay == 2 {
		goto v
	}
	G = F
w:
	aF = m.G1
	if aF == 2 {
		goto x
	}
	H = F
y:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	t = G
A:
	aO = m.G1
	I = 0
	if base.B2i32(aO == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
E:
	a2 = m.G1
	if a2 == 1 {
		aa = e
		ab = l
		ac = 0
		goto a
	}
	goto t
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto w
F:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + J
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + J
	goto E
x:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	H = aL
	goto y
z:
	aN = m.G0
	f = aN - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 6457
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25260499
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25298886
	*(*int32)(unsafe.Add(a, uint32(f))) = 25302878
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn12643(m, 28475344, 25402235, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = h + 28
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 - N
	a7 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N - a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bT
	n = a8
	u = L
	goto o
p:
	O = 2
	v = 0
	ba = m.G1
	if ba == O {
		goto G
	}
	o = n
	w = u
	x = O
	y = c
	P = v
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	Q = v
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	d = P
	S = v
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
N:
	bu = m.G1
	V = 0
	if base.B2i32(bu == V)|base.B2i32(Q == V) != 0 {
		goto O
	}
	W = d
P:
	g = W
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	bI = m.G1
	if bI == Y {
		aa = n
		ab = u
		ac = Y
		goto a
	}
	Z = X
	goto q
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = bf
	w = bj
	x = bg
	y = bh
	P = bi
	goto H
S:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	X = 0
	goto b
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	Q = bq
	goto J
K:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	d = R
	S = base.B2i32(R == 0)
	goto L
M:
	if S != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = bt - z
	U = d + z
	p = (-12 - U) & 3
	if uint32(T) < uint32(p) {
		goto c
	}
	if !(uint32(T-p) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = p + z + 16
		g = p + (U + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn11577(m, o, 16, 4)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto S
	}
	W = bv
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(x)
	by = 139
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(by)
	bU = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bU
	X = g
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Z
}
func Fn12047(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ad, ae, af, ag, ah, k, ai, aj, ak, al, h, e, A, B, am int32
	var an, ao, ap, aq, ar, as, s, at, au, C, av, l, c, aw, D, ax int32
	var E, F, ay, az, aA, aB, aC, aD, aE, G, aF, aG, aH, aI, aJ, aK int32
	var aL, H, aM, aN, f, t, aO, I, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var J, aX, aY, aZ, a0, a1, a2, a3, a4, K, a5, L, a6, N, a7, a8 int32
	var n, u, a9, O, v, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj int32
	var o, w, x, y, P, bk, bl, bm, bn, bo, bp, bq, Q, br, R, d int32
	var S, bs, bt, z, T, U, p, bu, V, bv, bw, W, g, bx, by, bz int32
	var bA, bB, bC, bD, bE, j, bF, bG, bH, X, Y, bI, Z, bJ, aa, ab int32
	var ac, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS int32
	var bT, bU int64
	_ = aP
	r = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	h = l0
	e = l1
	A = r
	B = r
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	s = r
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	l = A
	c = B
i:
	aw = m.G1
	if l != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	n = e
	u = l
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Z = n
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = ai
	e = aj
	A = al
	B = ak
	goto e
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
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
	au = m.G0
	C = au - 16
	m.G0 = C
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(av == 89)
	c = C
	goto i
j:
	D = aw
	goto k
l:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(s == E) != 0 {
		goto s
	}
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	goto m
s:
	F = 0
	ay = m.G1
	if ay == 2 {
		goto v
	}
	G = F
w:
	aF = m.G1
	if aF == 2 {
		goto x
	}
	H = F
y:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	t = G
A:
	aO = m.G1
	I = 0
	if base.B2i32(aO == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
E:
	a2 = m.G1
	if a2 == 1 {
		aa = e
		ab = l
		ac = 0
		goto a
	}
	goto t
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto w
F:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + J
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + J
	goto E
x:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	H = aL
	goto y
z:
	aN = m.G0
	f = aN - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4144
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25260478
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25298886
	*(*int32)(unsafe.Add(a, uint32(f))) = 25319817
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn12643(m, 28475344, 25402235, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = h + 28
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 - N
	a7 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N - a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bT
	n = a8
	u = L
	goto o
p:
	O = 2
	v = 0
	ba = m.G1
	if ba == O {
		goto G
	}
	o = n
	w = u
	x = O
	y = c
	P = v
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	Q = v
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	d = P
	S = v
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
N:
	bu = m.G1
	V = 0
	if base.B2i32(bu == V)|base.B2i32(Q == V) != 0 {
		goto O
	}
	W = d
P:
	g = W
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	bI = m.G1
	if bI == Y {
		aa = n
		ab = u
		ac = Y
		goto a
	}
	Z = X
	goto q
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = bf
	w = bj
	x = bg
	y = bh
	P = bi
	goto H
S:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	X = 0
	goto b
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	Q = bq
	goto J
K:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	d = R
	S = base.B2i32(R == 0)
	goto L
M:
	if S != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = bt - z
	U = d + z
	p = (-12 - U) & 3
	if uint32(T) < uint32(p) {
		goto c
	}
	if !(uint32(T-p) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = p + z + 16
		g = p + (U + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn11577(m, o, 16, 4)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto S
	}
	W = bv
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(x)
	by = 52
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(by)
	bU = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bU
	X = g
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Z
}
func Fn12055(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ad, ae, af, ag, ah, k, ai, aj, ak, al, h, e, A, B, am int32
	var an, ao, ap, aq, ar, as, s, at, au, C, av, l, c, aw, D, ax int32
	var E, F, ay, az, aA, aB, aC, aD, aE, G, aF, aG, aH, aI, aJ, aK int32
	var aL, H, aM, aN, f, t, aO, I, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var J, aX, aY, aZ, a0, a1, a2, a3, a4, K, a5, L, a6, N, a7, a8 int32
	var n, u, a9, O, v, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj int32
	var o, w, x, y, P, bk, bl, bm, bn, bo, bp, bq, Q, br, R, d int32
	var S, bs, bt, z, T, U, p, bu, V, bv, bw, W, g, bx, by, bz int32
	var bA, bB, bC, bD, bE, j, bF, bG, bH, X, Y, bI, Z, bJ, aa, ab int32
	var ac, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS int32
	var bT, bU int64
	_ = aP
	r = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	h = l0
	e = l1
	A = r
	B = r
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	s = r
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	l = A
	c = B
i:
	aw = m.G1
	if l != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	n = e
	u = l
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Z = n
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = ai
	e = aj
	A = al
	B = ak
	goto e
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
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
	au = m.G0
	C = au - 16
	m.G0 = C
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(av == 95)
	c = C
	goto i
j:
	D = aw
	goto k
l:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(s == E) != 0 {
		goto s
	}
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	goto m
s:
	F = 0
	ay = m.G1
	if ay == 2 {
		goto v
	}
	G = F
w:
	aF = m.G1
	if aF == 2 {
		goto x
	}
	H = F
y:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	t = G
A:
	aO = m.G1
	I = 0
	if base.B2i32(aO == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
E:
	a2 = m.G1
	if a2 == 1 {
		aa = e
		ab = l
		ac = 0
		goto a
	}
	goto t
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto w
F:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + J
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + J
	goto E
x:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	H = aL
	goto y
z:
	aN = m.G0
	f = aN - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 5783
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25259673
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25298886
	*(*int32)(unsafe.Add(a, uint32(f))) = 25316190
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn12643(m, 28475344, 25402235, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = h + 28
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 - N
	a7 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N - a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bT
	n = a8
	u = L
	goto o
p:
	O = 2
	v = 0
	ba = m.G1
	if ba == O {
		goto G
	}
	o = n
	w = u
	x = O
	y = c
	P = v
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	Q = v
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	d = P
	S = v
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
N:
	bu = m.G1
	V = 0
	if base.B2i32(bu == V)|base.B2i32(Q == V) != 0 {
		goto O
	}
	W = d
P:
	g = W
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	bI = m.G1
	if bI == Y {
		aa = n
		ab = u
		ac = Y
		goto a
	}
	Z = X
	goto q
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = bf
	w = bj
	x = bg
	y = bh
	P = bi
	goto H
S:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	X = 0
	goto b
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	Q = bq
	goto J
K:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	d = R
	S = base.B2i32(R == 0)
	goto L
M:
	if S != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = bt - z
	U = d + z
	p = (-12 - U) & 3
	if uint32(T) < uint32(p) {
		goto c
	}
	if !(uint32(T-p) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = p + z + 16
		g = p + (U + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn11577(m, o, 16, 4)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto S
	}
	W = bv
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(x)
	by = 108
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(by)
	bU = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bU
	X = g
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Z
}
func Fn12056(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ac, ad, ae, af, ag, k, ah, ai, aj, ak, h, e, A, B, al int32
	var am, an, ao, ap, aq, ar, t, as, at, C, au, l, c, av, D, aw int32
	var E, F, ax, ay, az, aA, aB, aC, aD, G, aE, aF, aG, aH, aI, aJ int32
	var aK, H, aL, aM, f, u, aN, I, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var J, aW, aX, aY, aZ, a0, a1, a2, a3, K, a4, L, a5, N, a6, a7 int32
	var n, v, a8, o, a9, ba, bb, bc, bd, i, be, bf, bg, bh, bi, p int32
	var w, x, y, O, bj, bk, bl, bm, bn, bo, bp, P, bq, Q, d, R int32
	var br, bs, z, S, T, q, bt, U, bu, bv, V, g, bw, bx, by, bz int32
	var bA, bB, bC, bD, j, bE, bF, bG, W, X, bH, Y, bI, Z, aa, ab int32
	var bJ, bK, bL, bM, bN, bO, r, bP, bQ, bR int32
	var bS, bT int64
	_ = aO
	s = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	h = l0
	e = l1
	A = s
	B = s
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	t = s
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	l = A
	c = B
i:
	av = m.G1
	if l != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	n = e
	v = l
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
	Y = n
q:
	bI = m.G1
	if bI == 0 {
		goto r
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
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = ah
	e = ai
	A = ak
	B = aj
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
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
	t = ar
	goto g
h:
	at = m.G0
	C = at - 16
	m.G0 = C
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(au == 98)
	c = C
	goto i
j:
	D = av
	goto k
l:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(t == E) != 0 {
		goto s
	}
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	goto m
s:
	F = 0
	ax = m.G1
	if ax == 2 {
		goto v
	}
	G = F
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	H = F
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	u = G
A:
	aN = m.G1
	I = 0
	if base.B2i32(aN == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
E:
	a1 = m.G1
	if a1 == 1 {
		Z = e
		aa = l
		ab = 0
		goto a
	}
	goto t
v:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	G = aD
	goto w
F:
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
	*(*int32)(unsafe.Add(a, uint32(aX))) = u
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + J
	goto E
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	H = aK
	goto y
z:
	aM = m.G0
	f = aM - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 6209
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25259605
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25298886
	*(*int32)(unsafe.Add(a, uint32(f))) = 25313676
	u = f
	goto A
B:
	m.StepsLeft = b - 1
	aO = Fn12643(m, 28475344, 25402235, u)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = h + 28
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5 - N
	a6 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N - a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bS
	n = a7
	v = L
	goto o
p:
	o = 0
	a9 = m.G1
	if a9 == 2 {
		goto G
	}
	p = n
	w = v
	x = o
	y = c
	O = o
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	P = o
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	d = O
	R = o
L:
	br = m.G1
	if br == 0 {
		goto M
	}
N:
	bt = m.G1
	U = 0
	if base.B2i32(bt == U)|base.B2i32(P == U) != 0 {
		goto O
	}
	V = d
P:
	g = V
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bH = m.G1
	if bH == X {
		Z = n
		aa = v
		ab = X
		goto a
	}
	Y = W
	goto q
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = be
	w = bi
	x = bf
	y = bg
	O = bh
	goto H
S:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	W = 0
	goto b
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	P = bp
	goto J
K:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = Q
	R = base.B2i32(Q == 0)
	goto L
M:
	if R != 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = bs - z
	T = d + z
	q = (-12 - T) & 3
	if uint32(S) < uint32(q) {
		goto c
	}
	if !(uint32(S-q) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = q + z + 16
		g = q + (T + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bu = Fn11577(m, p, 16, 4)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto S
	}
	V = bu
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(x)
	bx = 125
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bx)
	bT = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bT
	W = g
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Y
}
func Fn12058(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ac, ad, ae, af, ag, k, ah, ai, aj, ak, h, e, A, B, al int32
	var am, an, ao, ap, aq, ar, t, as, at, C, au, l, c, av, D, aw int32
	var E, F, ax, ay, az, aA, aB, aC, aD, G, aE, aF, aG, aH, aI, aJ int32
	var aK, H, aL, aM, f, u, aN, I, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var J, aW, aX, aY, aZ, a0, a1, a2, a3, K, a4, L, a5, N, a6, a7 int32
	var n, v, a8, o, a9, ba, bb, bc, bd, i, be, bf, bg, bh, bi, p int32
	var w, x, y, O, bj, bk, bl, bm, bn, bo, bp, P, bq, Q, d, R int32
	var br, bs, z, S, T, q, bt, U, bu, bv, V, g, bw, bx, by, bz int32
	var bA, bB, bC, bD, j, bE, bF, bG, W, X, bH, Y, bI, Z, aa, ab int32
	var bJ, bK, bL, bM, bN, bO, r, bP, bQ, bR int32
	var bS, bT int64
	_ = aO
	s = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	h = l0
	e = l1
	A = s
	B = s
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	t = s
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	l = A
	c = B
i:
	av = m.G1
	if l != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	n = e
	v = l
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
	Y = n
q:
	bI = m.G1
	if bI == 0 {
		goto r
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
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = ah
	e = ai
	A = ak
	B = aj
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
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
	t = ar
	goto g
h:
	at = m.G0
	C = at - 16
	m.G0 = C
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(au == 100)
	c = C
	goto i
j:
	D = av
	goto k
l:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(t == E) != 0 {
		goto s
	}
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	goto m
s:
	F = 0
	ax = m.G1
	if ax == 2 {
		goto v
	}
	G = F
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	H = F
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	u = G
A:
	aN = m.G1
	I = 0
	if base.B2i32(aN == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
E:
	a1 = m.G1
	if a1 == 1 {
		Z = e
		aa = l
		ab = 0
		goto a
	}
	goto t
v:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	G = aD
	goto w
F:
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
	*(*int32)(unsafe.Add(a, uint32(aX))) = u
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + J
	goto E
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	H = aK
	goto y
z:
	aM = m.G0
	f = aM - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 6334
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25259118
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25298886
	*(*int32)(unsafe.Add(a, uint32(f))) = 25303594
	u = f
	goto A
B:
	m.StepsLeft = b - 1
	aO = Fn12643(m, 28475344, 25402235, u)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = h + 28
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5 - N
	a6 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N - a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bS
	n = a7
	v = L
	goto o
p:
	o = 0
	a9 = m.G1
	if a9 == 2 {
		goto G
	}
	p = n
	w = v
	x = o
	y = c
	O = o
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	P = o
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	d = O
	R = o
L:
	br = m.G1
	if br == 0 {
		goto M
	}
N:
	bt = m.G1
	U = 0
	if base.B2i32(bt == U)|base.B2i32(P == U) != 0 {
		goto O
	}
	V = d
P:
	g = V
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bH = m.G1
	if bH == X {
		Z = n
		aa = v
		ab = X
		goto a
	}
	Y = W
	goto q
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = be
	w = bi
	x = bf
	y = bg
	O = bh
	goto H
S:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	W = 0
	goto b
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	P = bp
	goto J
K:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = Q
	R = base.B2i32(Q == 0)
	goto L
M:
	if R != 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = bs - z
	T = d + z
	q = (-12 - T) & 3
	if uint32(S) < uint32(q) {
		goto c
	}
	if !(uint32(S-q) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = q + z + 16
		g = q + (T + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bu = Fn11577(m, p, 16, 4)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto S
	}
	V = bu
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(x)
	bx = 132
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bx)
	bT = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bT
	W = g
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Y
}
func Fn12060(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ac, ad, ae, af, ag, k, ah, ai, aj, ak, h, e, A, B, al int32
	var am, an, ao, ap, aq, ar, t, as, at, C, au, l, c, av, D, aw int32
	var E, F, ax, ay, az, aA, aB, aC, aD, G, aE, aF, aG, aH, aI, aJ int32
	var aK, H, aL, aM, f, u, aN, I, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var J, aW, aX, aY, aZ, a0, a1, a2, a3, K, a4, L, a5, N, a6, a7 int32
	var n, v, a8, o, a9, ba, bb, bc, bd, i, be, bf, bg, bh, bi, p int32
	var w, x, y, O, bj, bk, bl, bm, bn, bo, bp, P, bq, Q, d, R int32
	var br, bs, z, S, T, q, bt, U, bu, bv, V, g, bw, bx, by, bz int32
	var bA, bB, bC, bD, j, bE, bF, bG, W, X, bH, Y, bI, Z, aa, ab int32
	var bJ, bK, bL, bM, bN, bO, r, bP, bQ, bR int32
	var bS, bT int64
	_ = aO
	s = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	h = l0
	e = l1
	A = s
	B = s
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	t = s
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	l = A
	c = B
i:
	av = m.G1
	if l != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	n = e
	v = l
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
	Y = n
q:
	bI = m.G1
	if bI == 0 {
		goto r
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
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = ah
	e = ai
	A = ak
	B = aj
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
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
	t = ar
	goto g
h:
	at = m.G0
	C = at - 16
	m.G0 = C
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(au == 102)
	c = C
	goto i
j:
	D = av
	goto k
l:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(t == E) != 0 {
		goto s
	}
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	goto m
s:
	F = 0
	ax = m.G1
	if ax == 2 {
		goto v
	}
	G = F
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	H = F
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	u = G
A:
	aN = m.G1
	I = 0
	if base.B2i32(aN == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
E:
	a1 = m.G1
	if a1 == 1 {
		Z = e
		aa = l
		ab = 0
		goto a
	}
	goto t
v:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	G = aD
	goto w
F:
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
	*(*int32)(unsafe.Add(a, uint32(aX))) = u
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + J
	goto E
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	H = aK
	goto y
z:
	aM = m.G0
	f = aM - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 6364
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25259758
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25298886
	*(*int32)(unsafe.Add(a, uint32(f))) = 25318743
	u = f
	goto A
B:
	m.StepsLeft = b - 1
	aO = Fn12643(m, 28475344, 25402235, u)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = h + 28
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5 - N
	a6 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N - a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bS
	n = a7
	v = L
	goto o
p:
	o = 0
	a9 = m.G1
	if a9 == 2 {
		goto G
	}
	p = n
	w = v
	x = o
	y = c
	O = o
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	P = o
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	d = O
	R = o
L:
	br = m.G1
	if br == 0 {
		goto M
	}
N:
	bt = m.G1
	U = 0
	if base.B2i32(bt == U)|base.B2i32(P == U) != 0 {
		goto O
	}
	V = d
P:
	g = V
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bH = m.G1
	if bH == X {
		Z = n
		aa = v
		ab = X
		goto a
	}
	Y = W
	goto q
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = be
	w = bi
	x = bf
	y = bg
	O = bh
	goto H
S:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	W = 0
	goto b
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	P = bp
	goto J
K:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = Q
	R = base.B2i32(Q == 0)
	goto L
M:
	if R != 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = bs - z
	T = d + z
	q = (-12 - T) & 3
	if uint32(S) < uint32(q) {
		goto c
	}
	if !(uint32(S-q) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = q + z + 16
		g = q + (T + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bu = Fn11577(m, p, 16, 4)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto S
	}
	V = bu
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(x)
	bx = 134
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bx)
	bT = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bT
	W = g
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Y
}
func Fn12061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ad, ae, af, ag, ah, k, ai, aj, ak, al, h, e, A, B, am int32
	var an, ao, ap, aq, ar, as, s, at, au, C, av, l, c, aw, D, ax int32
	var E, F, ay, az, aA, aB, aC, aD, aE, G, aF, aG, aH, aI, aJ, aK int32
	var aL, H, aM, aN, f, t, aO, I, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var J, aX, aY, aZ, a0, a1, a2, a3, a4, K, a5, L, a6, N, a7, a8 int32
	var n, u, a9, O, v, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj int32
	var o, w, x, y, P, bk, bl, bm, bn, bo, bp, bq, Q, br, R, d int32
	var S, bs, bt, z, T, U, p, bu, V, bv, bw, W, g, bx, by, bz int32
	var bA, bB, bC, bD, bE, j, bF, bG, bH, X, Y, bI, Z, bJ, aa, ab int32
	var ac, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS int32
	var bT, bU int64
	_ = aP
	r = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	h = l0
	e = l1
	A = r
	B = r
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	s = r
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	l = A
	c = B
i:
	aw = m.G1
	if l != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	n = e
	u = l
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Z = n
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = ai
	e = aj
	A = al
	B = ak
	goto e
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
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
	au = m.G0
	C = au - 16
	m.G0 = C
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(av == 104)
	c = C
	goto i
j:
	D = aw
	goto k
l:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(s == E) != 0 {
		goto s
	}
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	goto m
s:
	F = 0
	ay = m.G1
	if ay == 2 {
		goto v
	}
	G = F
w:
	aF = m.G1
	if aF == 2 {
		goto x
	}
	H = F
y:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	t = G
A:
	aO = m.G1
	I = 0
	if base.B2i32(aO == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
E:
	a2 = m.G1
	if a2 == 1 {
		aa = e
		ab = l
		ac = 0
		goto a
	}
	goto t
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto w
F:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + J
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + J
	goto E
x:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	H = aL
	goto y
z:
	aN = m.G0
	f = aN - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 6992
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25259799
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25298886
	*(*int32)(unsafe.Add(a, uint32(f))) = 25319446
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn12643(m, 28475344, 25402235, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = h + 28
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 - N
	a7 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N - a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bT
	n = a8
	u = L
	goto o
p:
	O = 2
	v = 0
	ba = m.G1
	if ba == O {
		goto G
	}
	o = n
	w = u
	x = O
	y = c
	P = v
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	Q = v
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	d = P
	S = v
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
N:
	bu = m.G1
	V = 0
	if base.B2i32(bu == V)|base.B2i32(Q == V) != 0 {
		goto O
	}
	W = d
P:
	g = W
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	bI = m.G1
	if bI == Y {
		aa = n
		ab = u
		ac = Y
		goto a
	}
	Z = X
	goto q
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = bf
	w = bj
	x = bg
	y = bh
	P = bi
	goto H
S:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	X = 0
	goto b
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	Q = bq
	goto J
K:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	d = R
	S = base.B2i32(R == 0)
	goto L
M:
	if S != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = bt - z
	U = d + z
	p = (-12 - U) & 3
	if uint32(T) < uint32(p) {
		goto c
	}
	if !(uint32(T-p) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = p + z + 16
		g = p + (U + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn11577(m, o, 16, 4)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto S
	}
	W = bv
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(x)
	by = 145
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(by)
	bU = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bU
	X = g
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Z
}
func Fn12172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var s, V, W, X, Y, Z, h, aa, ab, ac, ad, ae, i, l, j, D int32
	var E, af, ag, ah, ai, aj, ak, al, F, am, an, b, G, ao, H, t int32
	var ap, I, aq, u, ar, as, at, n, v, o, w, au, J, p, av, aw int32
	var ax, ay, az, d, aA, aB, aC, aD, aE, aF, aG, q, x, y, z, A int32
	var B, K, aH, aI, aJ, aK, aL, aM, aN, L, aO, N, e, O, aP, aQ int32
	var C, P, Q, r, aR, R, aS, aT, S, c, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, f, a2, a3, a4, T, a5, U, a6, a7, a8, a9, ba, bb, bc int32
	var k, bd, be, bf int32
	var bg, bh, bi, bj int64
	s = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	i = l0
	l = l1
	j = l2
	D = s
	E = s
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	F = s
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	n = i
	v = l
	o = D
	w = E
h:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(F == J) != 0 {
		goto i
	}
	U = n
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aa
	l = ae
	j = ab
	D = ac
	E = ad
	goto d
l:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	m.StepsLeft = g
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	F = al
	goto f
g:
	an = m.G0
	b = an - 32
	m.G0 = b
	G = i + 28
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ao + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	t = 8
	ap = *(*int32)(unsafe.Add(a, uint32(l+t)))
	I = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap - I
	aq = *(*int32)(unsafe.Add(a, uint32(i+172)))
	u = I - aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	ar = *(*int32)(unsafe.Add(a, uint32(j+12)))
	as = *(*int32)(unsafe.Add(a, uint32(j+t)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + as - u
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	n = at
	v = b + t
	o = b
	w = H
	goto h
i:
	p = 0
	av = m.G1
	if av == 2 {
		goto m
	}
	q = n
	x = w
	y = p
	z = v
	A = j
	B = o
	K = p
n:
	aH = m.G1
	if aH == 2 {
		goto o
	}
	L = p
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	e = K
	O = p
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
t:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(L == R) != 0 {
		goto u
	}
	S = e
v:
	c = S
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a5 = m.G1
	if a5 == 1 {
		goto l
	}
	U = T
	goto j
m:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = aA
	x = aG
	y = aB
	z = aC
	A = aD
	B = aE
	K = aF
	goto n
y:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 28
	T = 0
	goto a
o:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	L = aN
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	e = N
	O = base.B2i32(N == 0)
	goto r
s:
	if O != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	C = *(*int32)(unsafe.Add(a, uint32(e+8)))
	P = aQ - C
	Q = e + C
	r = (-12 - Q) & 3
	if uint32(P) < uint32(r) {
		goto b
	}
	if !(uint32(P-r) < 28) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = r + C + 28
		c = r + (Q + 12)
		goto w
	}
b:
	goto t
u:
	m.StepsLeft = g - 1
	aS = Fn11577(m, q, 28, 4)
	a = m.M
	g = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto y
	}
	S = aS
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(y)
	aV = 119
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aV)
	bi = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bj
	T = c
	goto a
k:
	m.G0 = o + 32
	m.StepsLeft = g
	return U
}
func Fn12176(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, an, L, ao, N, ap, n, o, g, O, aq, P, ar, Q, as, p int32
	var q, at, r, R, au, S, av, s, T, t, u, aw, ax, ay, az, aA int32
	var U, c, h, V, aB, W, aC, v, X, w, x, aD, i, Y, aE, Z int32
	var aF, aa, aG, y, z, aH, A, ab, aI, ac, aJ, B, ad, C, D, aK int32
	var aL, aM, aN, aO, ae, d, k, j, af, aP, ag, aQ, ah, aR, E, F int32
	var aS, G, ai, aT, aj, aU, H, ak, I, J, aV, aW, aX, aY, aZ, al int32
	var e, l, am, f int32
	K = 1
	an = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	switch an - 6 {
	case 0:
		goto h
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		f = K
		goto a
	case 60:
		goto i
	}
	f = 0
a:
	m.StepsLeft = a
	return f
i:
	V = 2
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(l0+V))))
	if aB&V != 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	if W == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	v = aC
	X = W
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 0
	x = *(*int32)(unsafe.Add(b, uint32(v)))
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(x))))
	if aD != 8 {
		f = w
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(x+16)))
	Y = 1
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	switch aE - 6 {
	case 0:
		goto m
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		d = Y
		goto b
	case 60:
		goto n
	}
	d = 0
b:
	k = d
e:
	if k == 0 {
		f = w
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(x+20)))
	af = 1
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	switch aP - 6 {
	case 0:
		goto o
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		e = af
		goto c
	case 60:
		goto p
	}
	e = 0
c:
	l = e
f:
	if l == 0 {
		f = w
		goto a
	}
	am = X - 1
	if am != 0 {
		v = v + 4
		X = am
		goto l
	}
	m.StepsLeft = a
	return 1
h:
	L = 2
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l0+L))))
	if ao&L != 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	if N == 0 {
		f = K
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	n = ap
	o = N - 1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(n)))
	O = 1
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	switch aq - 6 {
	case 0:
		goto s
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		c = O
		goto d
	case 60:
		goto t
	}
	c = 0
d:
	h = c
g:
	if h == 0 {
		f = h
		goto a
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto r
	}
	f = h
	goto a
q:
	m.StepsLeft = a
	return 1
t:
	R = 2
	au = int32(*(*uint8)(unsafe.Add(b, uint32(g+R))))
	if au&R != 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(b, uint32(g+24)))
	if S == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(b, uint32(g+28)))
	s = av
	T = S
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 0
	u = *(*int32)(unsafe.Add(b, uint32(s)))
	aw = int32(*(*uint16)(unsafe.Add(b, uint32(u))))
	if aw != 8 {
		c = t
		goto d
	}
	ax = *(*int32)(unsafe.Add(b, uint32(u+16)))
	m.StepsLeft = a - 1
	ay = Fn12176(m, ax)
	b = m.M
	a = m.StepsLeft
	if ay == 0 {
		c = t
		goto d
	}
	az = *(*int32)(unsafe.Add(b, uint32(u+20)))
	m.StepsLeft = a - 1
	aA = Fn12176(m, az)
	b = m.M
	a = m.StepsLeft
	if aA == 0 {
		c = t
		goto d
	}
	U = T - 1
	if U != 0 {
		s = s + 4
		T = U
		goto w
	}
	h = 1
	goto g
s:
	P = 2
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(g+P))))
	if ar&P != 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(b, uint32(g+16)))
	if Q == 0 {
		c = O
		goto d
	}
	as = *(*int32)(unsafe.Add(b, uint32(g+20)))
	p = as
	q = Q - 1
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	r = Fn12176(m, at)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		c = r
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto y
	}
	c = r
	goto d
x:
	h = 1
	goto g
u:
	h = 1
	goto g
v:
	h = 1
	goto g
j:
	m.StepsLeft = a
	return 1
k:
	m.StepsLeft = a
	return 1
n:
	ab = 2
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(i+ab))))
	if aI&ab != 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(b, uint32(i+24)))
	if ac == 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(i+28)))
	B = aJ
	ad = ac
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 0
	D = *(*int32)(unsafe.Add(b, uint32(B)))
	aK = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	if aK != 8 {
		d = C
		goto b
	}
	aL = *(*int32)(unsafe.Add(b, uint32(D+16)))
	m.StepsLeft = a - 1
	aM = Fn12176(m, aL)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		d = C
		goto b
	}
	aN = *(*int32)(unsafe.Add(b, uint32(D+20)))
	m.StepsLeft = a - 1
	aO = Fn12176(m, aN)
	b = m.M
	a = m.StepsLeft
	if aO == 0 {
		d = C
		goto b
	}
	ae = ad - 1
	if ae != 0 {
		B = B + 4
		ad = ae
		goto B
	}
	k = 1
	goto e
m:
	Z = 2
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(i+Z))))
	if aF&Z != 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(b, uint32(i+16)))
	if aa == 0 {
		d = Y
		goto b
	}
	aG = *(*int32)(unsafe.Add(b, uint32(i+20)))
	y = aG
	z = aa - 1
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = *(*int32)(unsafe.Add(b, uint32(y)))
	m.StepsLeft = a - 1
	A = Fn12176(m, aH)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		d = A
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto D
	}
	d = A
	goto b
C:
	k = 1
	goto e
z:
	k = 1
	goto e
A:
	k = 1
	goto e
p:
	ai = 2
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(j+ai))))
	if aT&ai != 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(b, uint32(j+24)))
	if aj == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(b, uint32(j+28)))
	H = aU
	ak = aj
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 0
	J = *(*int32)(unsafe.Add(b, uint32(H)))
	aV = int32(*(*uint16)(unsafe.Add(b, uint32(J))))
	if aV != 8 {
		e = I
		goto c
	}
	aW = *(*int32)(unsafe.Add(b, uint32(J+16)))
	m.StepsLeft = a - 1
	aX = Fn12176(m, aW)
	b = m.M
	a = m.StepsLeft
	if aX == 0 {
		e = I
		goto c
	}
	aY = *(*int32)(unsafe.Add(b, uint32(J+20)))
	m.StepsLeft = a - 1
	aZ = Fn12176(m, aY)
	b = m.M
	a = m.StepsLeft
	if aZ == 0 {
		e = I
		goto c
	}
	al = ak - 1
	if al != 0 {
		H = H + 4
		ak = al
		goto G
	}
	l = 1
	goto f
o:
	ag = 2
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(j+ag))))
	if aQ&ag != 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(b, uint32(j+16)))
	if ah == 0 {
		e = af
		goto c
	}
	aR = *(*int32)(unsafe.Add(b, uint32(j+20)))
	E = aR
	F = ah - 1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = *(*int32)(unsafe.Add(b, uint32(E)))
	m.StepsLeft = a - 1
	G = Fn12176(m, aS)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		e = G
		goto c
	}
	if F != 0 {
		E = E + 4
		F = F - 1
		goto I
	}
	e = G
	goto c
H:
	l = 1
	goto f
E:
	l = 1
	goto f
F:
	l = 1
	goto f
}
func Fn12412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, j, K, L, N, c, e, s, O, P, Q int32
	var R, S, T, U, k, V, W, t, d, u, X, f, l, Y, n, v int32
	var o, Z, w, x, g, aa, ab, ac, y, z, p, ad, A, ae, af, ag int32
	var h, ah, B, q, ai, aj, ak, al, C, am, an, D, E, ao, ap, aq int32
	var ar, as, at, r, au, av, aw int32
	_, _ = ae, al
	i = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = l3
	s = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	k = i
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	d = s
	u = i
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	v = l2
	o = e
j:
	Z = m.G1
	if v != 0 {
		goto k
	}
	w = 1
l:
	if w != 0 {
		goto m
	}
	q = o
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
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
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = K
	e = L
	s = N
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
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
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
	k = U
	goto f
g:
	W = m.G0
	t = W - 256
	m.G0 = t
	d = t
	u = base.B2i32(l2 <= e)
	goto h
i:
	if u != 0 {
		goto a
	}
	if l4&73728 != 0 {
		goto a
	}
	f = l2 - e
	l = 256
	Y = base.B2i32(uint32(f) < uint32(l))
	if uint32(f) < uint32(l) {
		goto t
	}
	n = l
u:
	if n != 0 {
		goto v
	}
w:
	v = Y
	o = f
	goto j
t:
	n = f
	goto u
v:
	base.MemoryFill(m, d, l1, n)
	goto w
k:
	w = Z
	goto l
m:
	x = l1
	g = o
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = m.G1
	ab = m.G1
	if ab != 0 {
		goto y
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = ac & 32
z:
	if y != 0 {
		goto A
	}
	z = 1
B:
	p = 0
	ad = m.G1
	if base.B2i32(ad == p)|base.B2i32(k == p) != 0 {
		goto C
	}
	A = p
D:
	if A != 0 {
		goto E
	}
F:
	ag = m.G1
	if ag == 0 {
		goto G
	}
	B = g
H:
	q = B
	goto n
y:
	y = x
	goto z
A:
	z = aa
	goto B
C:
	A = z
	goto D
E:
	m.StepsLeft = b - 1
	ae = Fn12648(m, d, 256, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		D = g
		E = 0
		goto b
	}
	goto F
G:
	h = g - 256
	ah = base.B2i32(255 < uint32(h))
	if 255 < uint32(h) {
		x = ah
		g = h
		goto x
	}
	B = h
	goto H
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj&32 != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	al = Fn12648(m, d, q, c)
	a = m.M
	b = m.StepsLeft
	C = 1
	am = m.G1
	if am == C {
		D = q
		E = C
		goto b
	}
	goto a
r:
	m.G0 = d + 256
	goto s
}
func Fn12413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, I, J, K, L, N, e, O, P, Q, R, S, c, o, d, r int32
	var g, T, U, V, W, X, Y, Z, p, aa, h, ab, i, ac, s, j int32
	var k, ad, t, ae, af, l, ag, u, q, v, w, ah, x, y, z, A int32
	var ai, B, aj, ak, al, am, an, ao, ap, aq, C, ar, as, at, au, av int32
	var aw, ax, D, ay, az, E, F, G, H, aA, aB, aC, aD, aE, aF, f int32
	var aG, aH, aI int32
	n = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	c = l0
	o = l1
	d = l2
	r = n
	g = n
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	p = n
e:
	aa = m.G1
	if aa != 0 {
		goto f
	}
	h = base.B2i32(2147483639 <= uint32(d))
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	i = h
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	j = i
	k = g
k:
	ad = m.G1
	t = 0
	if base.B2i32(ad == t)|base.B2i32(p == t) != 0 {
		goto l
	}
	l = j
m:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	u = c
o:
	q = u
	v = l
	w = k
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	y = q
	z = v
	A = w
r:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	m.StepsLeft = b
	return
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = O
	o = S
	d = P
	r = Q
	g = R
	goto c
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = H
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
	m.StepsLeft = b
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = Z
	goto e
f:
	h = r
	goto g
h:
	if h != 0 {
		y = c
		z = h
		A = g
		goto r
	}
	i = base.B2i32(10 < uint32(d))
	goto i
j:
	if i != 0 {
		s = d & 2147483640
		j = s + 8
		k = s
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(d)
	q = c
	v = i
	w = g
	goto p
l:
	m.StepsLeft = b - 1
	ae = Fn12419(m, j)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		E = c
		F = j
		G = k
		H = 0
		goto a
	}
	l = ae
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k - 2147483640
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	u = l
	goto o
q:
	x = d + 1
	if x != 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
v:
	base.MemoryCopy(m, q, o, x)
	goto w
s:
	B = 0
	aj = m.G1
	ak = m.G1
	if ak == 2 {
		goto x
	}
	C = B
y:
	if base.B2i32(aj == B)|base.B2i32(C == 0) != 0 {
		goto z
	}
A:
	as = m.G1
	if as == 0 {
		goto B
	}
C:
	D = 1
	ay = m.G1
	if ay == D {
		E = y
		F = z
		G = A
		H = D
		goto a
	}
	goto t
D:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	goto C
x:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	C = aq
	goto y
z:
	m.StepsLeft = b - 1
	Fn50(m, 25249270)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12434(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, b, p, q, R, r, S, s, o, t, T, f, u, v, U, w int32
	var g, x int32
	var y, z, i, j, A, d, B, k, l, C, h, D, E, F, V, W int64
	var X, G, Y, Z, aa, H, e, I, J, n, K, L, N, O, P, ab int64
	var ac int64
	_, _ = R, S
	Q = m.G0
	b = Q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	if l1|(l2^int64(-9223372036854775807-1)) == 0 {
		goto c
	}
	if l3|(l4^int64(-9223372036854775807-1)) == 0 {
		goto d
	}
	i = 0
	R = base.B2i32(l2 < i)
	if l2 < i {
		goto e
	}
	j = l1
f:
	A = 0
	if l2 < i {
		goto g
	}
	d = l2
h:
	B = 0
	if d == B {
		goto i
	}
	r = base.B2i32(d < B)
j:
	if r != 0 {
		goto a
	}
	k = 0
	S = base.B2i32(l4 < k)
	if l4 < k {
		goto k
	}
	l = l3
l:
	C = 0
	if l4 < k {
		goto m
	}
	h = l4
n:
	D = 0
	if h == D {
		goto o
	}
	s = base.B2i32(h < D)
p:
	if s != 0 {
		goto a
	}
	E = 63
	F = l2>>(uint(E)%64) ^ l4>>(uint(E)%64)
	if F|F == 0 {
		goto q
	}
	v = b + 32
	U = m.G0
	w = 16
	g = U - w
	m.G0 = g
	m.StepsLeft = c - 1
	Fn12727(m, g, 0, int64(-9223372036854775807-1), l, h, 0)
	a = m.M
	c = m.StepsLeft
	Y = *(*int64)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(v))) = Z
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = Y
	m.G0 = g + w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if H == d {
		goto r
	}
	x = base.B2i32(uint64(d) <= uint64(H))
s:
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
a:
	e = 32
	I = int64(uint64(l1) >> (uint(e) % 64))
	J = int64(uint64(l3) >> (uint(e) % 64))
	n = 4294967295
	K = l1 & n
	L = l3 & n
	N = K * L
	O = int64(uint64(N)>>(uint(e)%64)) + K*J
	P = L*I + O&n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l3*l2 + l4*l1 + I*J + int64(uint64(O)>>(uint(e)%64)) + int64(uint64(P)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = N&n | P<<(uint(e)%64)
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 48
	m.StepsLeft = c
	return
c:
	y = 0
	if l4 == y {
		goto t
	}
	p = base.B2i32(l4 != y)
u:
	if p != 0 {
		goto b
	}
	goto a
t:
	p = base.B2i32(1 < uint64(l3))
	goto u
d:
	z = 0
	if l2 == z {
		goto v
	}
	q = base.B2i32(l2 != z)
w:
	if q != 0 {
		goto b
	}
	goto a
v:
	q = base.B2i32(1 < uint64(l1))
	goto w
e:
	j = i - l1
	goto f
g:
	d = A - (l2 + base.I64_extend_i32_u(base.B2i32(l1 != A)))
	goto h
i:
	r = base.B2i32(uint64(j) < 2)
	goto j
k:
	l = k - l3
	goto l
m:
	h = C - (l4 + base.I64_extend_i32_u(base.B2i32(l3 != C)))
	goto n
o:
	s = base.B2i32(uint64(l) < 2)
	goto p
q:
	o = 16
	t = b + o
	T = m.G0
	f = T - o
	m.G0 = f
	m.StepsLeft = c - 1
	Fn12727(m, f, -1, 9223372036854775807, l, h, 0)
	a = m.M
	c = m.StepsLeft
	V = *(*int64)(unsafe.Add(a, uint32(f)+8))
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(t))) = W
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = V
	m.G0 = f + o
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if G == d {
		goto x
	}
	u = base.B2i32(uint64(G) < uint64(d))
y:
	if u != 0 {
		goto b
	}
	goto a
x:
	u = base.B2i32(uint64(X) < uint64(j))
	goto y
r:
	x = base.B2i32(uint64(j) <= uint64(aa))
	goto s
}
func Fn12581(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var A, B, r, C int64
	var s, D, h, k, E, F, p, l, q, i, n, G int32
	var e, a, t, b, H, I, Q, R, J, K, u, v, S, f, g, c float64
	var w, d, L, N, T, U, O, P, x, y, o, V, z float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		goto h
	}
	A = base.I64_reinterpret_f64(l1)
	s = base.I32_wrap_i64(int64(uint64(A) >> 32))
	D = base.I32_wrap_i64(A)
	if s-1072693248|D == 0 {
		goto i
	}
	F = int32(uint32(s)>>30) & 2
	r = base.I64_reinterpret_f64(l0)
	p = F | base.I32_wrap_i64(int64(uint64(r)>>63))
	l = base.I32_wrap_i64(int64(uint64(r)>>32)) & 2147483647
	if l|base.I32_wrap_i64(r) == 0 {
		goto j
	}
	q = s & 2147483647
	if q|D == 0 {
		goto k
	}
	if q == 2146435072 {
		goto l
	}
	if base.B2i32(l != 2146435072)&base.B2i32(uint32(l) <= uint32(q+67108864)) == 0 {
		goto m
	}
	if F != 0 {
		goto n
	}
o:
	f = base.F64_abs(base.F64_div(l0, l1))
	C = base.I64_reinterpret_f64(f)
	i = base.I32_wrap_i64(int64(uint64(C)>>32)) & 2147483647
	if 1141899264 <= uint32(i) {
		goto p
	}
	if uint32(i) <= 1071382527 {
		goto q
	}
	g = base.F64_abs(f)
	if uint32(i) <= 1072889855 {
		goto r
	}
	if uint32(i) <= 1073971199 {
		goto s
	}
	c = base.F64_div(float64(-1), g)
	n = 3
a:
	w = base.F64_mul(c, c)
	d = base.F64_mul(w, w)
	L = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	N = base.F64_mul(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(i) <= 1071382527 {
		goto t
	}
	G = n << 3
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[81])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[82])))
	O = base.F64_sub(T, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(L, N)), U), c))
	if C < 0 {
		goto u
	}
	P = O
v:
	x = P
c:
	y = x
d:
	o = y
w:
	switch p - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
		z = o
	}
e:
	return z
h:
	return base.F64_add(l0, l1)
i:
	B = base.I64_reinterpret_f64(l0)
	h = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1141899264 <= uint32(h) {
		goto A
	}
	if uint32(h) <= 1071382527 {
		goto B
	}
	e = base.F64_abs(l0)
	if uint32(h) <= 1072889855 {
		goto C
	}
	if uint32(h) <= 1073971199 {
		goto D
	}
	a = base.F64_div(float64(-1), e)
	k = 3
b:
	t = base.F64_mul(a, a)
	b = base.F64_mul(t, t)
	H = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	I = base.F64_mul(t, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(h) <= 1071382527 {
		goto E
	}
	E = k << 3
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[81])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[82])))
	J = base.F64_sub(Q, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(H, I)), R), a))
	if B < 0 {
		goto F
	}
	K = J
G:
	u = K
f:
	v = u
g:
	return v
A:
	if base.F64_ne(l0, l0) != 0 {
		u = l0
		goto f
	}
	v = base.F64_copysign(float64(1.5707963267948966), l0)
	goto g
B:
	if 1044381696 <= uint32(h) {
		a = l0
		k = -1
		goto b
	}
	u = l0
	goto f
C:
	if !(uint32(h) <= 1072037887) {
		a = base.F64_div(base.F64_add(e, float64(-1)), base.F64_add(e, float64(1)))
		k = 1
		goto b
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), float64(-1)), base.F64_add(e, float64(2)))
	k = 0
	goto b
D:
	a = base.F64_div(base.F64_add(e, float64(-1.5)), base.F64_add(base.F64_mul(e, float64(1.5)), float64(1)))
	k = 2
	goto b
E:
	v = base.F64_sub(a, base.F64_mul(a, base.F64_add(H, I)))
	goto g
F:
	K = base.F64_neg(J)
	goto G
j:
	switch p - 2 {
	case 0:
		goto H
	case 1:
	default:
		z = l0
		goto e
	}
	return float64(-3.141592653589793)
H:
	return float64(3.141592653589793)
k:
	return base.F64_copysign(float64(1.5707963267948966), l0)
I:
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[83])))
	z = V
	goto e
l:
	if l != 2146435072 {
		goto I
	}
	S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[84])))
	return S
m:
	return base.F64_copysign(float64(1.5707963267948966), l0)
n:
	if uint32(l+67108864) < uint32(q) {
		o = float64(0)
		goto w
	}
	goto o
p:
	if base.F64_ne(f, f) != 0 {
		x = f
		goto c
	}
	y = base.F64_copysign(float64(1.5707963267948966), f)
	goto d
q:
	if 1044381696 <= uint32(i) {
		c = f
		n = -1
		goto a
	}
	x = f
	goto c
r:
	if !(uint32(i) <= 1072037887) {
		c = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
		n = 1
		goto a
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	n = 0
	goto a
s:
	c = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	n = 2
	goto a
t:
	y = base.F64_sub(c, base.F64_mul(c, base.F64_add(L, N)))
	goto d
u:
	P = base.F64_neg(O)
	goto v
z:
	return base.F64_add(base.F64_add(o, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
y:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(o, float64(-1.2246467991473532e-16)))
x:
	return base.F64_neg(o)
}
