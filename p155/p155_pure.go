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
	w = Fn12756(m, 128)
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
func Fn109(m *base.Module, l0 int32) int32 {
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
	if o == 25589520 {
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
	Fn5123(m, h, 25589520)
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
	Fn5124(m, c, 25217590)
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
func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, d, v, w, x, e, f, g, y, z, A, B int32
	var C, D, E, F, n, G, H, I, J, K, h, L, N, O, i, c int32
	var j, P, Q, R, S, T, U, V, o, W, X, p, Y, Z, aa, ab int32
	var ac, ad, ae, af, k, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var l, ar, as, at int32
	q = m.G1
	if q == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
b:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto c
	}
	n = 0
d:
	if base.B2i32(y == 0)|base.B2i32(n == 0) != 0 {
		goto e
	}
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = v
	f = w
	g = x
	goto b
h:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	n = F
	goto d
e:
	G = m.G1
	if G == 2 {
		goto i
	}
	i = e
	c = f
	j = 1
j:
	P = m.G1
	if P == 2 {
		goto k
	}
	o = 0
l:
	W = m.G1
	if W == 0 {
		goto m
	}
n:
	X = m.G1
	p = 0
	if base.B2i32(X == p)|base.B2i32(o == p) != 0 {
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
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = L
	c = N
	j = O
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
	k = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 12
	goto r
k:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	o = V
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	goto n
o:
	m.StepsLeft = b - 1
	Fn126(m, i, c, j)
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
func Fn340(m *base.Module, l0 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[0]))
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
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if h != 0 {
		g = h
		goto a
	}
	i = h
	goto j
k:
	m.StepsLeft = b - 1
	Q = Fn10011(m, 25270477, 4)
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
	*(*int32)(unsafe.Add(a, _consts[3])) = e
	m.StepsLeft = b - 1
	T = Fn10019(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
o:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		g = j
		goto a
	}
	k = j
	goto p
q:
	m.StepsLeft = b - 1
	W = Fn10011(m, 25293429, 9)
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
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.StepsLeft = b - 1
	Z = Fn10019(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return Z
u:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l != 0 {
		g = l
		goto a
	}
	n = l
	goto v
w:
	m.StepsLeft = b - 1
	ac = Fn10011(m, 25251330, 7)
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
	*(*int32)(unsafe.Add(a, _consts[2])) = o
	goto z
A:
	m.StepsLeft = b - 1
	ag = Fn10019(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ag
}
func Fn391(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, o, K, L, N, c, e, w, O, P, Q int32
	var R, S, T, U, j, V, d, W, X, x, y, z, f, g, Y, p int32
	var A, Z, B, aa, ab, ac, C, ad, D, k, ae, af, E, ag, q, ah int32
	var h, l, n, ai, aj, ak, r, s, t, u, al, am, an, ao, ap, aq int32
	var v, ar, as, at int32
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
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	ak = m.G1
	if ak == 0 {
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
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	if p == 25603524 {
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
	Fn5123(m, g, 25603524)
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
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	af = Fn500(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ag = m.G1
	if ag == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = af
	goto t
u:
	m.StepsLeft = b
	return q
v:
	m.StepsLeft = b - 1
	Fn5124(m, h, 25261833)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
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
func Fn396(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, o, K, L, N, c, e, w, O, P, Q int32
	var R, S, T, U, j, V, d, W, X, x, y, z, f, g, Y, p int32
	var A, Z, B, aa, ab, ac, C, ad, D, k, ae, af, E, ag, q, ah int32
	var h, l, n, ai, aj, ak, r, s, t, u, al, am, an, ao, ap, aq int32
	var v, ar, as, at int32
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
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	ak = m.G1
	if ak == 0 {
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
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	if p == 25603524 {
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
	Fn5123(m, g, 25603524)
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
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	af = Fn505(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ag = m.G1
	if ag == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = af
	goto t
u:
	m.StepsLeft = b
	return q
v:
	m.StepsLeft = b - 1
	Fn5124(m, h, 25261833)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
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
func Fn401(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, o, K, L, N, c, e, w, O, P, Q int32
	var R, S, T, U, j, V, d, W, X, x, y, z, f, g, Y, p int32
	var A, Z, B, aa, ab, ac, C, ad, D, k, ae, af, E, ag, q, ah int32
	var h, l, n, ai, aj, ak, r, s, t, u, al, am, an, ao, ap, aq int32
	var v, ar, as, at int32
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
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	ak = m.G1
	if ak == 0 {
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
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	if p == 25603524 {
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
	Fn5123(m, g, 25603524)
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
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	af = Fn509(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ag = m.G1
	if ag == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = af
	goto t
u:
	m.StepsLeft = b
	return q
v:
	m.StepsLeft = b - 1
	Fn5124(m, h, 25261833)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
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
func Fn534(m *base.Module, l0 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, _consts[4]))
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
	V = Fn10899(m, b, f, x, d)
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
func Fn547(m *base.Module, l0 int32) int32 {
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
	bY = Fn507(m, c)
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
	b0 = Fn510(m, b)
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
	Fn508(m, z, aB, f+12, f+8, f+ao)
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
func Fn548(m *base.Module, l0 int32) int32 {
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
	bY = Fn507(m, c)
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
	b0 = Fn510(m, b)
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
	Fn508(m, z, aB, f+12, f+8, f+ao)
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
func Fn646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, n, U, V, W, c, o, C, X, Y, Z, aa int32
	var ab, ac, ad, i, ae, f, af, d, ag, ah, p, ai, aj, j, k, ak int32
	var D, al, am, E, an, e, g, ao, F, ap, aq, ar, as, at, q, au int32
	var av, aw, h, r, G, ax, ay, az, aA, aB, aC, aD, s, aE, aF, l int32
	var H, aG, I, J, aH, aI, aJ, aK, t, aL, K, aM, aN, L, N, aO int32
	var aP, aQ, aR, aS, aT, u, aU, aV, aW, O, aX, aY, v, w, aZ, a0 int32
	var x, a1, a2, a3, y, z, A, a4, a5, a6, a7, a8, a9, B, ba, bb int32
	var bc int32
	P = m.G1
	if P == 2 {
		goto e
	}
	c = l0
	o = l1
	C = l2
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	i = 0
h:
	ae = m.G1
	if ae != 0 {
		goto i
	}
	f = base.B2i32(c == 0)
j:
	af = m.G1
	if af == 0 {
		goto k
	}
	j = c
	k = f
l:
	ak = m.G1
	D = 0
	if base.B2i32(ak == D)|base.B2i32(i == D) != 0 {
		goto m
	}
	E = j
n:
	an = m.G1
	if an == 0 {
		goto o
	}
	e = E
	g = k
a:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	v = e
	w = g
c:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	x = v
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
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
	n = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = U
	o = V
	C = W
	goto f
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = A
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	m.StepsLeft = b
	return 0
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	i = ad
	goto h
i:
	f = C
	goto j
k:
	if f != 0 {
		e = c
		g = f
		goto a
	}
	if c&3 != 0 {
		e = c
		g = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&31 != 7 {
		e = c
		g = d
		goto a
	}
	if d&8192 == 0 {
		goto x
	}
	if d&4128768 == 0 {
		v = c
		w = d
		goto c
	}
	p = c + 12
y:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = aj
	k = ai
	goto l
x:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag < 2 {
		v = c
		w = d
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = ah
	goto y
m:
	m.StepsLeft = b - 1
	al = Fn620(m, o, k, j)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		y = j
		z = k
		A = 0
		goto b
	}
	E = al
	goto n
o:
	m.StepsLeft = b
	return 2
p:
	F = 0
	ap = m.G1
	if ap == 2 {
		goto z
	}
	h = e
	r = 7
	G = F
A:
	ax = m.G1
	if ax == 2 {
		goto B
	}
	s = F
C:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto D
	}
	l = base.B2i32(h != 10)
E:
	if l != 0 {
		goto F
	}
	H = 1
G:
	if H != 0 {
		goto H
	}
I:
	aJ = m.G1
	if aJ == 0 {
		goto J
	}
	t = l
K:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(s == 1) != 0 {
		goto L
	}
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
O:
	O = 1
	aX = m.G1
	if aX == O {
		y = e
		z = g
		A = O
		goto b
	}
	goto q
z:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h = au
	r = av
	G = aw
	goto A
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = N
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = L
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	goto O
B:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	s = aD
	goto C
D:
	l = G
	goto E
F:
	H = aE
	goto G
H:
	aG = m.G1
	I = 0
	if base.B2i32(aG == I)|base.B2i32(s == I) != 0 {
		goto P
	}
Q:
	aI = m.G1
	if aI == 0 {
		goto R
	}
	goto I
P:
	J = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281253, J)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		L = l
		N = J
		goto d
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	aK = Fn5127(m, h)
	a = m.M
	b = m.StepsLeft
	t = aK
	goto K
L:
	m.StepsLeft = b - 1
	Fn5126(m, h, t, r)
	a = m.M
	b = m.StepsLeft
	K = 1
	aM = m.G1
	if aM == K {
		L = t
		N = K
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	x = a0
	goto t
u:
	m.StepsLeft = b - 1
	Fn5083(m, x, 25303825, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		y = x
		z = w
		A = 2
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn704(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, j, e, G, H int32
	var I, ai, aj, ak, al, am, an, ao, k, ap, aq, l, c, n, u, ar int32
	var J, K, as, at, v, au, o, av, aw, ax, L, ay, w, az, p, aA int32
	var N, aB, aC, aD, aE, aF, q, aG, aH, aI, aJ, x, y, z, O, aK int32
	var aL, aM, aN, aO, aP, aQ, A, aR, aS, f, r, s, d, aT, P, Q int32
	var aU, aV, aW, aX, B, aY, C, aZ, a0, R, a1, S, T, a2, a3, a4 int32
	var a5, a6, a7, t, a8, a9, ba, U, bb, V, W, bc, D, E, F, bd int32
	var be, bf, bg, bh, bi, h, bj, bk, bl int32
	var X int64
	i = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	j = l0
	e = l1
	G = i
	H = i
	I = i
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	k = i
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	c = G
	n = H
	u = I
i:
	ar = m.G1
	J = 0
	if base.B2i32(ar == J)|base.B2i32(k == J) != 0 {
		goto j
	}
	v = n
k:
	au = m.G1
	if au != 0 {
		goto l
	}
	o = base.B2i32(v == 0)
m:
	av = m.G1
	if av == 0 {
		goto n
	}
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	w = e
q:
	az = m.G1
	if az == 0 {
		W = w
		goto r
	}
	p = w
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
	V = p
u:
	W = V
r:
	bc = m.G1
	if bc == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = ad
	e = ah
	G = ae
	H = af
	I = ag
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = F
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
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
	k = ao
	goto g
h:
	aq = m.G0
	l = aq - 32
	m.G0 = l
	c = l
	n = l + 24
	u = l + 16
	goto i
j:
	K = 0
	m.StepsLeft = b - 1
	as = Fn750(m, j, e, n, u, K)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		D = e
		E = n
		F = K
		goto a
	}
	v = as
	goto k
l:
	o = v
	goto m
n:
	if o != 0 {
		p = e
		goto s
	}
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	goto o
p:
	m.StepsLeft = b - 1
	ax = Fn741(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	ay = m.G1
	if ay == L {
		D = e
		E = o
		F = L
		goto a
	}
	w = ax
	goto q
t:
	N = 0
	aB = m.G1
	if aB == 2 {
		goto w
	}
	x = j
	y = p
	z = 37
	O = N
x:
	aK = m.G1
	if aK == 2 {
		goto y
	}
	A = N
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	r = x
	s = y
	d = O
B:
	aT = m.G1
	P = 0
	if base.B2i32(aT == P)|base.B2i32(A == P) != 0 {
		goto C
	}
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	B = r
F:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(A == 1) != 0 {
		goto G
	}
	R = s
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		D = p
		E = o
		F = 2
		goto a
	}
	V = U
	goto u
w:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	x = aG
	y = aH
	z = aI
	O = aJ
	goto x
c:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = T
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	U = 0
	goto b
y:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	A = aQ
	goto z
A:
	aS = m.G0
	f = aS - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	r = f + 12
	s = f + 8
	d = f
	goto B
C:
	Q = 1
	m.StepsLeft = b - 1
	Fn7447(m, r, s, Q)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == Q {
		S = r
		T = 0
		goto c
	}
	goto D
E:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = aX
	goto F
G:
	C = 1
	m.StepsLeft = b - 1
	aZ = Fn10899(m, B, z, C, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == C {
		S = B
		T = C
		goto c
	}
	R = aZ
	goto H
I:
	m.G0 = d + 16
	U = R
	goto b
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return W
}
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, d, j, q, r, c, s, t, u, v, w, x, y, g, z int32
	var A, O, P, k, e, Q, B, C, h int32
	var f, D, E, R, F, S, i, G, T, H, U, I, l, J, K, V int64
	var L, N, n int64
	o = l0 + 20
	p = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d <= p {
		goto a
	}
	j = d
b:
	q = j & 3
	f = base.I64_extend_i32_s(l1)
	D = base.I64_extend_i32_s(l2)
	if 4 <= d {
		goto c
	}
	y = o
	J = D
d:
	g = y
	K = J
	z = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	L = V*f + K
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(L)
	N = int64(uint64(L) >> 32)
	A = z - 1
	if A != 0 {
		g = g + 4
		K = N
		z = A
		goto e
	}
	n = N
f:
	if n == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < O {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = P + 1
	m.StepsLeft = b - 1
	e = Fn12756(m, int32(int64(int32(4)<<(uint(k)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(1) << (uint(k) % 32)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = Q<<2 + 8
	if B != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn12759(m, l0)
	a = m.M
	b = m.StepsLeft
	h = e
l:
	*(*uint32)(unsafe.Add(a, uint32(h+d<<2+20))) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d + 1
	m.StepsLeft = b
	return h
a:
	j = p
	goto b
c:
	r = j & 2147483644
	c = o
	E = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	F = R*f + E
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(F)
	s = 4
	t = c + s
	S = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	i = 32
	G = S*f + int64(uint64(F)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(G)
	u = c + 8
	T = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	H = T*f + int64(uint64(G)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(H)
	v = c + 12
	U = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	I = U*f + int64(uint64(H)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(I)
	l = int64(uint64(I) >> (uint(i) % 64))
	w = c + 16
	x = r - s
	if x != 0 {
		r = x
		c = w
		E = l
		goto m
	}
	if q == 0 {
		n = l
		goto f
	}
	y = w
	J = l
	goto d
g:
	m.StepsLeft = b
	return l0
h:
	h = l0
	goto l
i:
	m.StepsLeft = b - 1
	Fn12759(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
j:
	C = 12
	base.MemoryCopy(m, e+C, l0+C, B)
	goto k
}
func Fn1219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, z, A, B, C, d, D, E, F, G, H, e, k, l, h, f int32
	var I, J, K, L, N, O, P, n, Q, R, i, q, o, S, r, T int32
	var U, p, V, W, j, X, Y, s, Z, b, aa, t, ab, ac, u, v int32
	var w, ad, ae, af, ag, ah, ai, g, aj, ak, al int32
	var x, am, an int64
	y = m.G1
	if y == 2 {
		goto b
	}
	e = l0
	k = l1
	l = l2
	h = l3
	f = l4
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	n = 0
e:
	Q = m.G1
	R = m.G1
	if R != 0 {
		goto f
	}
	i = base.B2i32(l == 150)
g:
	if i != 0 {
		goto h
	}
	q = 1
i:
	o = 0
	S = m.G1
	if base.B2i32(S == o)|base.B2i32(n == o) != 0 {
		goto j
	}
	r = o
k:
	if r != 0 {
		goto l
	}
	p = h
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	j = i
o:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	b = j
q:
	aa = m.G1
	if aa == 0 {
		goto r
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
	e = D
	k = E
	l = F
	h = G
	f = H
	goto c
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = w
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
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
	n = P
	goto e
f:
	i = l
	goto g
h:
	q = Q
	goto i
j:
	r = q
	goto k
l:
	m.StepsLeft = c - 1
	T = Fn9997(m, h)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == 1 {
		u = i
		v = h
		w = 0
		goto a
	}
	p = T
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(e)+204))
	j = W
	goto o
p:
	m.StepsLeft = c - 1
	Y = Fn7427(m, j, 103, 36, 4)
	a = m.M
	c = m.StepsLeft
	s = 1
	Z = m.G1
	if Z == s {
		u = j
		v = p
		w = s
		goto a
	}
	b = Y
	goto q
r:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = x
	*(*int64)(unsafe.Add(a, uint32(b+12))) = x
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26368
	am = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	t = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = t + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab&32767 | ac<<15
	m.StepsLeft = c
	return b
}
func Fn1286(m *base.Module, l0 int32) int32 {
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
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(cq) <= uint32(u) {
		an = E
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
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
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(cg) <= uint32(t) {
		ah = B
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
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
	cR = Fn1286(m, cQ)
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
	cN = Fn1286(m, cM)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		c = br
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	cP = Fn1286(m, cO)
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
	cJ = Fn1286(m, cI)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		c = bq
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	cL = Fn1286(m, cK)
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
	cH = Fn1286(m, cG)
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
	au = Fn9998(m, I)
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
	as = Fn9998(m, H)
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
	c8 = Fn1286(m, c7)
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
	c4 = Fn1286(m, c3)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		d = bB
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	c6 = Fn1286(m, c5)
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
	c0 = Fn1286(m, cZ)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		d = bA
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	c2 = Fn1286(m, c1)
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
	cY = Fn1286(m, cX)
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
	aC = Fn9998(m, L)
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
	aA = Fn9998(m, K)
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
	dp = Fn1286(m, do)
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
	dl = Fn1286(m, dk)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		e = bK
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	dn = Fn1286(m, dm)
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
	dh = Fn1286(m, dg)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		e = bJ
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	dj = Fn1286(m, di)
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
	df = Fn1286(m, de)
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
	aJ = Fn9998(m, P)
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
	aH = Fn9998(m, O)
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
	dG = Fn1286(m, dF)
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
	dC = Fn1286(m, dB)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		f = bT
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	dE = Fn1286(m, dD)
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
	dy = Fn1286(m, dx)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		f = bS
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	dA = Fn1286(m, dz)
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
	dw = Fn1286(m, dv)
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
	aR = Fn9998(m, S)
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
	aP = Fn9998(m, R)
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
	dX = Fn1286(m, dW)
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
	dT = Fn1286(m, dS)
	a = m.M
	b = m.StepsLeft
	if dT != 0 {
		g = b2
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	dV = Fn1286(m, dU)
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
	dP = Fn1286(m, dO)
	a = m.M
	b = m.StepsLeft
	if dP != 0 {
		g = b1
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	dR = Fn1286(m, dQ)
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
	dN = Fn1286(m, dM)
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
	aY = Fn9998(m, V)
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
	aW = Fn9998(m, U)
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
	ee = Fn1286(m, ed)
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
	ea = Fn1286(m, d9)
	a = m.M
	b = m.StepsLeft
	if ea != 0 {
		h = cb
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)+32))
	m.StepsLeft = b - 1
	ec = Fn1286(m, eb)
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
	d6 = Fn1286(m, d5)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		h = ca
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	m.StepsLeft = b - 1
	d8 = Fn1286(m, d7)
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
	d4 = Fn1286(m, d3)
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
	a5 = Fn9998(m, Y)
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
	a3 = Fn9998(m, X)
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
func Fn1309(m *base.Module, l0 int32, l1 int32) int32 {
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
	bn = Fn6817(m, l1, bm)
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
	br = Fn8025(m, c, l1, bq)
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
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bx) <= uint32(h) {
		Y = u
		goto l
	}
	V = *(*int32)(unsafe.Add(a, _consts[7]))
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
	x = 25185912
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
	b0 = Fn9430(m, x, j)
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
	b3 = Fn1368(m, w)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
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
	b7 = Fn10011(m, 25213431, 13)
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
	*(*int32)(unsafe.Add(a, _consts[8])) = ad
	goto aA
as:
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	goto at
au:
	aU = 1
	m.StepsLeft = b - 1
	cc = Fn10899(m, A, ae, aU, k)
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
	Fn1319(m, w)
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
func Fn1420(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aF = Fn9576(m, 120)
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
	Fn9427(m, c, z, u, v)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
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
	a2 = Fn10011(m, 25213431, 13)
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
	*(*int32)(unsafe.Add(a, _consts[8])) = A
	goto N
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto s
t:
	T = 1
	m.StepsLeft = b - 1
	a7 = Fn10899(m, p, B, T, g)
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
func Fn1444(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, E, F, G, H, I, o, J, K, L, c, e, v, N, O, P int32
	var Q, R, S, T, k, U, d, V, W, w, x, f, g, y, X, p int32
	var z, Y, A, Z, aa, ab, B, ac, C, ad, h, ae, D, af, ag, ah int32
	var i, l, n, ai, aj, ak, q, r, s, t, al, am, an, ao, ap, aq int32
	var u, ar, as, at int32
	j = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	k = j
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
	f = e
	g = d
	y = j
j:
	X = m.G1
	if X == 0 {
		goto k
	}
l:
	Y = m.G1
	A = 0
	if base.B2i32(Y == A)|base.B2i32(k == A) != 0 {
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
	h = c
r:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	ag = m.G1
	if ag == 0 {
		goto u
	}
	i = h
	l = f
	n = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	ak = m.G1
	if ak == 0 {
		goto x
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
	o = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	K = *(*int32)(unsafe.Add(a, uint32(o)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = J
	e = L
	v = K
	goto d
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = t
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	k = T
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		i = c
		l = e
		n = d
		goto a
	}
	if c&3 != 0 {
		i = c
		l = e
		n = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&31 != 12 {
		i = c
		l = e
		n = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	p = y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 25742152 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if z != 0 {
		p = z
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5123(m, g, 25742152)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 != 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ac
A:
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	h = ad
	goto r
z:
	C = B
	goto A
s:
	m.StepsLeft = b - 1
	Fn1358(m, h)
	a = m.M
	b = m.StepsLeft
	D = 1
	af = m.G1
	if af == D {
		q = h
		r = f
		s = g
		t = D
		goto b
	}
	goto t
u:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+260))
	m.StepsLeft = b
	return ah
v:
	m.StepsLeft = b - 1
	Fn5124(m, i, 25217656)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		q = i
		r = l
		s = n
		t = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1515(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aa, ab, ac, ad, ae, E, af, ag, c, F, ah, ai, aj, ak, al int32
	var am, an, g, ao, h, ap, x, i, aq, G, y, ar, H, as, at, l int32
	var au, av, aw, ax, ay, n, az, aA, aB, aC, d, e, j, I, aD, aE int32
	var aF, aG, aH, aI, aJ, z, aK, f, aL, aM, J, K, L, o, p, aN int32
	var A, N, aO, O, aP, aQ, aR, P, aS, Q, q, r, aT, aU, B, aV int32
	var R, aW, aX, S, T, U, V, aY, aZ, a0, a1, a2, a3, s, a4, a5 int32
	var a6, W, X, a7, t, a8, a9, k, ba, bb, bc, Y, bd, be, C, bf int32
	var bg, bh, u, v, w, bi, bj, bk, bl, bm, bn, Z, bo, bp, bq int32
	D = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	c = l0
	F = D
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	g = D
i:
	ao = m.G1
	if ao != 0 {
		goto j
	}
	h = base.B2i32(c == 0)
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	i = h
m:
	aq = m.G1
	if i != 0 {
		goto n
	}
	G = 1
o:
	y = 0
	ar = m.G1
	if base.B2i32(ar == y)|base.B2i32(g == y) != 0 {
		goto p
	}
	H = y
q:
	if H != 0 {
		goto r
	}
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	t = i
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
	k = t
b:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	Y = k
z:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	C = c
B:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bh = m.G1
	if bh == 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = af
	F = ag
	goto g
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = w
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = u
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = v
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	m.StepsLeft = b
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	g = an
	goto i
j:
	h = F
	goto k
l:
	if h != 0 {
		k = h
		goto b
	}
	if c&3 != 0 {
		k = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&2048 != 0 {
		k = x
		goto b
	}
	i = base.B2i32(x&16415 != 16389)
	goto m
n:
	G = aq
	goto o
p:
	H = G
	goto q
r:
	m.StepsLeft = b - 1
	Fn9582(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = c
		v = i
		w = 0
		goto a
	}
	goto s
t:
	l = 0
	au = m.G1
	if au == 2 {
		goto F
	}
	d = c
	e = 25746428
	j = l
	I = l
G:
	aD = m.G1
	if aD == 2 {
		goto H
	}
	z = l
I:
	aK = m.G1
	if aK != 0 {
		goto J
	}
	f = base.B2i32(d == 0)
K:
	aL = m.G1
	if aL == 0 {
		goto L
	}
	L = l
	o = j
	p = f
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
O:
	aO = m.G1
	O = 0
	if base.B2i32(aO == O)|base.B2i32(z == O) != 0 {
		goto P
	}
Q:
	aQ = m.G1
	if aQ == 0 {
		goto R
	}
S:
	aR = m.G1
	if aR == 0 {
		goto T
	}
	q = o
	r = p
c:
	aT = m.G1
	if aT == 0 {
		goto U
	}
	B = e
V:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(z == 1) != 0 {
		goto W
	}
X:
	aX = m.G1
	if aX == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	a7 = m.G1
	if a7 == X {
		u = c
		v = i
		w = X
		goto a
	}
	t = W
	goto u
F:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d = az
	e = aA
	j = aC
	I = aB
	goto G
e:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = V
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = T
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	W = 0
	goto d
H:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = aJ
	goto I
J:
	f = I
	goto K
L:
	if f != 0 {
		q = j
		r = f
		goto c
	}
	if d&3 != 0 {
		q = j
		r = f
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM&31 != 12 {
		q = j
		r = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+16)))
	K = J & -2
	L = K
	o = J
	p = K
	goto M
N:
	A = L
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == A {
		goto S
	}
	N = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if N != 0 {
		A = N
		goto Z
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn5123(m, p, e)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		S = e
		T = o
		U = p
		V = 0
		goto e
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	P = d + 20
	if o&1 != 0 {
		goto aa
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aS
ab:
	W = Q
	goto d
aa:
	Q = P
	goto ab
U:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	B = aU
	goto V
W:
	m.StepsLeft = b - 1
	Fn5124(m, d, B)
	a = m.M
	b = m.StepsLeft
	R = 1
	aW = m.G1
	if aW == R {
		S = B
		T = q
		U = r
		V = R
		goto e
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if t == 0 {
		Y = t
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 & -196609
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn5227(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		u = c
		v = k
		w = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	C = be
	goto B
C:
	m.StepsLeft = b - 1
	Fn5083(m, C, 25238680, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		u = C
		v = Y
		w = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1521(m *base.Module, l0 int32) int32 {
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
	e = 25746428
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
	Fn5123(m, n, e)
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
	Fn5124(m, c, z)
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
		bc = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn5083(m, s, 25238680, 0)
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
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	B = bh
	goto t
u:
	m.StepsLeft = b - 1
	Fn5083(m, B, 25252623, 0)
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
func Fn1543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aL = Fn1569(m, u, l)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[10]))
	q = a7
	r = ac ^ f - ac
	goto C
D:
	F = 1
	m.StepsLeft = b - 1
	a9 = Fn4221(m, q, F, F)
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
func Fn1832(m *base.Module, l0 int32) int32 {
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
	if s == 27710008 {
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
	Fn5123(m, i, 27710008)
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
		aJ = *(*int32)(unsafe.Add(a, _consts[10]))
		o = aJ
		goto H
	}
	O = 1
	u = e<<(uint(O)%32) | O
	goto c
I:
	t = 1
	m.StepsLeft = b - 1
	aL = Fn4221(m, o, t, t)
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
	Fn5124(m, j, 25238563)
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
func Fn2108(m *base.Module, l0 int32) {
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
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	B = s - ax
	if uint32(B) <= 131071 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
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
	aD = 28484724
	t = *(*int32)(unsafe.Add(a, _consts[12]))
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
	ay = 28484724
	az = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = int32(int64(az) | int64(int32(1)<<(uint(int32(uint32(B)>>12))%32)))
	goto a
v:
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = aF - 8
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5750(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn1983(m, g)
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
	Fn5750(m, g)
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
	Fn1983(m, w)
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
	Fn5750(m, x)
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
	y = 25330215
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
	Fn5111(m, y, p)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto ad
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5114(m)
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
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, d, I, J, K, L, N, r, e, g, h int32
	var l, O, P, Q, R, S, T, U, n, V, W, s, c, X, Y, i int32
	var j, Z, t, aa, ab, o, ac, ad, u, k, v, w, ae, af, p, ag int32
	var ah, x, ai, y, aj, ak, z, A, B, C, al, am, an, ao, ap, aq int32
	var f, ar, as, at int32
	var au int64
	q = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	r = l0
	e = l1
	g = l2
	h = l3
	l = q
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	n = q
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	c = r
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	i = g
	j = l
j:
	Z = m.G1
	t = 0
	if base.B2i32(Z == t)|base.B2i32(n == t) != 0 {
		goto k
	}
	o = e
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
	k = o
	v = i
	w = j
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	p = v
p:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	y = k
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
a:
	ak = m.G1
	if ak == 0 {
		goto t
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
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = I
	e = N
	g = J
	h = K
	l = L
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
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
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
	n = U
	goto f
g:
	W = m.G0
	s = W - 144
	m.G0 = s
	c = s
	goto h
i:
	if g != 0 {
		k = e
		v = g
		w = l
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	i = 0
	j = Y
	goto j
k:
	m.StepsLeft = b - 1
	aa = m.T0[j].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		z = e
		A = i
		B = j
		C = 0
		goto b
	}
	o = aa
	goto l
m:
	if o != 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int64)(unsafe.Add(a, uint32(c)+48))
	u = base.B2i32(ad&61440 != 32768) | base.B2i32(0 < au)
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	goto a
u:
	u = i
	goto v
o:
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	p = af
	goto p
q:
	m.StepsLeft = b - 1
	ah = m.T0[p].(func(*base.Module, int32, int32) int32)(m, k, 6)
	a = m.M
	b = m.StepsLeft
	x = 1
	ai = m.G1
	if ai == x {
		z = k
		A = p
		B = w
		C = x
		goto b
	}
	y = ah
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = base.B2i32(y == 0)
	goto a
t:
	m.G0 = c + 144
	m.StepsLeft = b
	return 0
}
func Fn2389(m *base.Module, l0 int32) int32 {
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
	ag = Fn2378(m, c)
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
	ap = Fn2379(m, f)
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
	at = Fn2380(m, s)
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
func Fn2657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, B, C, D, E, F, f, G, H, I, J, n, e, r, s, K int32
	var L, N, O, P, Q, R, t, S, T, u, U, c, d, g, V, o int32
	var W, h, X, v, Y, Z, p, aa, i, w, ab, x, ac, y, z, ad int32
	var ae, af, ag, ah, ai, aj, j, ak, al, am int32
	var an, A, q, ao, k int64
	l = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	n = l0
	e = l2
	r = l
	s = l
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	t = l
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	c = n
	d = r
	g = s
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	h = g
i:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(t == v) != 0 {
		goto j
	}
	p = c
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	i = p
	w = h
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
o:
	x = w
p:
	ac = m.G1
	if ac != 0 {
		goto q
	}
	y = 0
r:
	z = y
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = G
	e = H
	r = J
	s = I
	goto c
u:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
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
	t = R
	goto e
f:
	T = m.G0
	u = T - 16
	m.G0 = u
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = U
	d = u
	g = base.B2i32(l1 == 36)
	goto g
h:
	if g != 0 {
		i = c
		w = g
		goto m
	}
	o = 12
	if l1 != o {
		z = o
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	h = o
	goto i
j:
	m.StepsLeft = b - 1
	Y = Fn2308(m, 25359314, d)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto u
	}
	p = Y
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	x = h
	goto p
n:
	A = *(*int64)(unsafe.Add(a, uint32(i)))
	q = *(*int64)(unsafe.Add(a, uint32(e)))
	if A <= q {
		goto v
	}
	if 0 <= q {
		k = A
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(i)+16))
	k = ao
a:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	goto o
v:
	k = q
	goto a
q:
	y = x
	goto r
t:
	m.G0 = d + 16
	m.StepsLeft = b
	return z
}
func Fn2711(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2748(m *base.Module, l0 int32) {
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
	X = *(*int32)(unsafe.Add(a, _consts[17]))
	g = base.B2i32(X == 0)
	goto q
r:
	if g != 0 {
		y = g
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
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
	ae = 28484984
	af = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = af - j
	ag = 28485020
	ah = *(*int32)(unsafe.Add(a, _consts[21]))
	w = ah - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = w
	x = w
	goto w
y:
	aj = *(*int32)(unsafe.Add(a, _consts[18]))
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
func Fn2956(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = Fn2303(m, q, j)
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
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a2 = Fn2303(m, t, 72)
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
	Fn2276(m, t, k)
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
	bN = Fn2304(m, f, c, U)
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
	Fn2524(m, f, c)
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
	Fn2276(m, f, n)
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
func Fn3043(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1485
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	j = b + 4
	goto l
m:
	m.StepsLeft = c - 1
	Z = Fn2502(m, j, f)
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
	Fn2276(m, o, f)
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
func Fn3119(m *base.Module, l0 int32) {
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
	T = int32(*(*uint16)(unsafe.Add(b, uint32(base.I32_wrap_i64(q)&7<<1)+uint32(_consts[22]))))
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
func Fn3267(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, D, E, F, G, H, e, I, J, K, L, b, d, l, s, N int32
	var O, P, Q, R, S, T, n, U, V, t, W, f, u, v, X, w int32
	var o, Y, Z, p, aa, g, ab, ac, h, x, i, ad, ae, af, q, ag int32
	var ah, ai, y, r, aj, z, ak, A, B, C, al, am, an, ao, ap, aq int32
	var j, ar, as, at int32
	k = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	b = l0
	d = l1
	l = l2
	s = k
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	n = k
f:
	U = m.G1
	V = m.G1
	if V != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = t
	u = base.B2i32(t < W)
h:
	if u != 0 {
		goto i
	}
	v = 1
j:
	if v != 0 {
		goto k
	}
	g = f
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
n:
	i = g
o:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	q = d
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	r = q
s:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
a:
	m.StepsLeft = c
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = I
	d = L
	l = J
	s = K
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
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = c
	return
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	n = T
	goto f
g:
	f = s
	u = k
	goto h
i:
	v = U
	goto j
k:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(n == w) != 0 {
		goto u
	}
	p = f
v:
	aa = m.G1
	if aa == 0 {
		i = p
		goto o
	}
	g = p
	goto l
u:
	o = 0
	m.StepsLeft = c - 1
	Y = Fn2518(m, b, 118, o, d, o)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		A = d
		B = f
		C = o
		goto b
	}
	p = Y
	goto v
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = ac + g*20
	x = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(h))) = 118
	goto n
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+83)))
	q = af
	goto q
r:
	if q != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i < 0 {
		goto w
	}
	y = i
x:
	r = ah + y*20
	goto s
w:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = ai - 1
	goto x
t:
	m.StepsLeft = c - 1
	Fn2506(m, b, r, l, 0)
	a = m.M
	c = m.StepsLeft
	z = 1
	ak = m.G1
	if ak == z {
		A = r
		B = i
		C = z
		goto b
	}
	goto a
	goto a
}
func Fn3287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, w, x, y, z, d, A, B, C, D, E, F, G, g, h int32
	var i, j, k, p, q, H, I, J, K, L, N, O, n, P, Q, c int32
	var R, r, S, e, o, T, s, U, V, W, t, X, Y, u, Z, aa int32
	var ab, ac, ad, ae, f, af, ag, ah int32
	l = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	g = l0
	h = l1
	i = l2
	j = l3
	k = l4
	p = l
	q = l
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	n = l
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	e = p
	o = q
h:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(n == s) != 0 {
		goto i
	}
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
a:
	Y = m.G1
	if Y == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 28
	z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g = A
	h = B
	i = C
	j = D
	k = E
	p = F
	q = G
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
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 28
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
	n = O
	goto f
g:
	Q = m.G0
	c = Q - 48
	m.G0 = c
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g)+27)))
	r = 32
	S = R | r
	*(*uint16)(unsafe.Add(a, uint32(g)+27)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c+r))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	e = c
	o = c + 16
	goto h
i:
	m.StepsLeft = b - 1
	Fn3103(m, g, 25379180, o)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		u = 0
		goto b
	}
	goto j
k:
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	goto l
m:
	m.StepsLeft = b - 1
	Fn3103(m, g, 25379355, e)
	a = m.M
	b = m.StepsLeft
	t = 1
	X = m.G1
	if X == t {
		u = t
		goto b
	}
	goto a
n:
	m.G0 = e + 48
	goto o
}
func Fn3586(m *base.Module, l0 int32) {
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
	Fn2352(m, b)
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
	bi = Fn2348(m, b, d, 0)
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
	Fn2352(m, g)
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
func Fn3593(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, ai, aj, ak, al, am, j, an, ao, ap, e, E, F, aq, ar, as int32
	var at, au, av, aw, w, ax, G, ay, k, l, az, H, aA, I, n, aB int32
	var aC, aD, aE, aF, o, aG, aH, aI, aJ, p, d, J, K, aK, aL, aM int32
	var aN, aO, aP, aQ, x, aR, aS, q, b, aT, aU, r, aV, L, aW, N int32
	var aX, aY, aZ, a0, a1, O, y, a2, a3, h, a4, P, a5, a6, Q, a7 int32
	var R, a8, a9, S, ba, T, U, z, bb, bc, bd, be, V, W, X, bf int32
	var bg, bh, bi, bj, bk, s, bl, bm, bn, t, bo, A, bp, B, bq, br int32
	var Y, f, bs, C, bt, bu, Z, bv, g, aa, ab, bw, ac, bx, by, bz int32
	var bA, bB, bC, ad, ae, af, ag, bD, bE, bF, bG, bH, bI, u, bJ, bK int32
	var bL int32
	var bM, D, i, ah float64
	var bN, bO int64
	v = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	e = l0
	E = v
	F = v
	D = float64(0)
h:
	aq = m.G1
	if aq == 2 {
		goto i
	}
	w = v
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	k = E
	l = F
l:
	az = m.G1
	if l != 0 {
		goto m
	}
	H = 1
n:
	if H != 0 {
		goto o
	}
	B = k
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	Y = B
r:
	f = Y
s:
	bs = m.G1
	if bs != 0 {
		goto t
	}
	C = base.B2i32(f == 0)
u:
	bt = m.G1
	bu = m.G1
	if bu != 0 {
		goto v
	}
	if C != 0 {
		goto b
	}
	bN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	g = Z
	i = base.F64_div(base.F64_convert_i64_s(bN), base.F64_convert_i64_s(bO))
	aa = base.B2i32(bv&144 == 0)
w:
	if aa != 0 {
		goto x
	}
	ab = 1
y:
	if ab != 0 {
		goto z
	}
A:
	bz = m.G1
	if bz == 0 {
		goto B
	}
c:
	bB = m.G1
	if bB == 0 {
		goto C
	}
b:
	m.StepsLeft = c
	return
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bM = *(*float64)(unsafe.Add(a, uint32(j)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = an
	E = ap
	F = ao
	D = bM
	goto h
d:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ag
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = af
	*(*float64)(unsafe.Add(a, uint32(u)+12)) = ah
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	m.StepsLeft = c
	return
i:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	w = aw
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(G)+16)))
	k = G
	l = base.B2i32(ay < 0)
	goto l
m:
	H = az
	goto n
o:
	aA = m.G1
	I = 0
	if base.B2i32(aA == I)|base.B2i32(w == I) != 0 {
		goto D
	}
	A = k
E:
	bp = m.G1
	if bp == 0 {
		f = A
		goto s
	}
	B = A
	goto p
D:
	n = 0
	aB = m.G1
	if aB == 2 {
		goto F
	}
	p = e
	d = n
	J = n
	K = n
G:
	aK = m.G1
	if aK == 2 {
		goto H
	}
	x = n
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	q = J
	b = K
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	r = p
M:
	aV = m.G1
	if r != 0 {
		goto N
	}
	L = 1
O:
	if L != 0 {
		goto P
	}
Q:
	aZ = m.G1
	if aZ == 0 {
		goto R
	}
e:
	a1 = m.G1
	if a1 == 0 {
		goto S
	}
	y = r
T:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
	h = q
V:
	a4 = m.G1
	if h != 0 {
		goto W
	}
	P = 1
X:
	if P != 0 {
		goto Y
	}
	S = h
Z:
	ba = m.G1
	if ba == 0 {
		goto aa
	}
	U = S
ab:
	z = U
ac:
	bb = m.G1
	if bb == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bo = m.G1
	if bo == 1 {
		ad = e
		ae = k
		af = l
		ah = D
		ag = 0
		goto d
	}
	A = t
	goto E
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aG
	d = aH
	J = aJ
	K = aI
	goto G
f:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = X
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = W
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	t = 0
	goto a
H:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	x = aQ
	goto I
J:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = base.B2i32(0 < d)
	b = aS
	goto K
L:
	if q != 0 {
		y = p
		goto T
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	r = base.B2i32(aU&144 == 0)
	goto M
N:
	L = aV
	goto O
P:
	aW = m.G1
	N = 0
	if base.B2i32(aW == N)|base.B2i32(x == N) != 0 {
		goto ae
	}
af:
	aY = m.G1
	if aY == 0 {
		goto e
	}
	goto Q
ae:
	m.StepsLeft = c - 1
	Fn2352(m, b)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		V = r
		W = q
		X = 0
		goto f
	}
	goto af
R:
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a0)
	goto e
S:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	t = O
	goto a
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = base.B2i32(d <= a3)
	goto V
W:
	P = a4
	goto X
Y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(x == 1) != 0 {
		goto ag
	}
	R = h
ah:
	a8 = m.G1
	if a8 == 0 {
		goto ai
	}
	S = R
	goto Z
ag:
	m.StepsLeft = c - 1
	a6 = Fn2348(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	Q = 1
	a7 = m.G1
	if a7 == Q {
		V = y
		W = h
		X = Q
		goto f
	}
	R = a6
	goto ah
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = a9
	goto ac
aa:
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = T
	goto ab
ad:
	bc = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	if z == 0 {
		goto aj
	}
	if d != 0 {
		goto ak
	}
al:
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = be
	goto a
aj:
	t = 0
	goto a
ak:
	base.MemoryFill(m, z, int32(0), d)
	goto al
q:
	br = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Y = br
	goto r
t:
	C = l
	goto u
v:
	g = e
	i = D
	aa = f
	goto w
x:
	ab = bt
	goto y
z:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(w == 1) != 0 {
		goto am
	}
an:
	by = m.G1
	if by == 0 {
		goto c
	}
	goto A
am:
	m.StepsLeft = c - 1
	Fn2352(m, g)
	a = m.M
	c = m.StepsLeft
	ac = 1
	bx = m.G1
	if bx == ac {
		ad = g
		ae = f
		af = C
		ah = i
		ag = ac
		goto d
	}
	goto an
B:
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bA)
	goto c
C:
	if base.F64_ne(i, i) != 0 {
		goto b
	}
	bC = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bC)
	*(*float64)(unsafe.Add(a, uint32(g))) = i
	goto b
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3671(m, c)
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
func Fn3764(m *base.Module, l0 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[23]))))
	if h == o {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[24]))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[24]))))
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
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[25]))))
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
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[26]))))
	if j == q {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[24]))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[24]))))
	if x != y {
		goto l
	}
m:
	e = e + 1
	goto j
g:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[24]))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[24]))))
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
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[27]))))
	if k == r {
		goto o
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[24]))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[24]))))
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
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[28]))))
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
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[24]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[24]))))
	if B == C {
		goto t
	}
	m.StepsLeft = a
	return 0
}
func Fn3768(m *base.Module, l0 int32) {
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
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	f = base.B2i32(V == 0)
	goto l
m:
	if f != 0 {
		x = f
		goto s
	}
	X = *(*int32)(unsafe.Add(a, _consts[19]))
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
	ac = 28484984
	ad = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = ad - k
	ae = 28485020
	af = *(*int32)(unsafe.Add(a, _consts[21]))
	v = af - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = v
	w = v
	goto r
t:
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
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
func Fn3929(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = int32(*(*uint16)(unsafe.Add(c, uint32(e<<2)+uint32(_consts[29]))))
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
	E = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[30]))))
	w = int32(*(*uint16)(unsafe.Add(c, uint32(p)+uint32(_consts[29]))))
	if uint32(E+w) <= uint32(l0) {
		b = l0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[31]))))
	if x&(l0^w)&1 != 0 {
		b = l0
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(c, uint32(x&254)+uint32(_consts[32]))))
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
	h = int32(*(*uint16)(unsafe.Add(c, uint32(g<<1)+uint32(_consts[33]))))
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
	A = int32(*(*uint16)(unsafe.Add(c, uint32(d<<1)+uint32(_consts[33]))))
	if uint32(int32(uint32(A)>>3)+A&7) < uint32(b) {
		i = b
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(c, uint32(d)+uint32(_consts[34]))))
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
	H = int32(*(*int8)(unsafe.Add(c, uint32(d)+uint32(_consts[34]))))
	if H < 0 {
		i = b
		goto a
	}
	goto x
e:
	C = l0 + B
	goto f
}
func Fn3935(m *base.Module, l0 int32) {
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
	X = *(*int32)(unsafe.Add(a, _consts[17]))
	h = base.B2i32(X == 0)
	goto o
p:
	if h != 0 {
		A = h
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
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
	ae = 28484984
	af = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = af - n
	ag = 28485020
	ah = *(*int32)(unsafe.Add(a, _consts[21]))
	y = ah - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = y
	z = y
	goto u
w:
	aj = *(*int32)(unsafe.Add(a, _consts[18]))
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
func Fn4105(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 2051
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
	aH = Fn5698(m, j)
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
	aK = Fn5304(m)
	a = m.M
	c = m.StepsLeft
	v = aK
	goto E
F:
	m.StepsLeft = c - 1
	aM = Fn10271(m, i, q, u, r, 0, v)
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
func Fn4203(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, D, E, F, G, H, e, I, J, K, L, t, b, u, v, N int32
	var O, P, Q, R, S, T, w, U, k, V, l, n, f, x, o, W int32
	var X, g, p, Y, y, Z, aa, z, ab, ac, A, q, h, ad, r, B int32
	var ae, s, af, C, ag, i, ah, ai, aj, ak, al, am, j, an, ao, ap int32
	d = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	t = l0
	b = l1
	u = d
	v = d
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	w = d
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	n = t
	f = u
	x = d
	o = v
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	g = n
	p = o
i:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(w == y) != 0 {
		goto j
	}
	z = f
k:
	ab = m.G1
	if ab == 0 {
		goto l
	}
	A = g
m:
	q = A
	h = z
n:
	ad = m.G1
	if ad == 0 {
		goto o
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
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = I
	b = J
	u = L
	v = K
	goto c
p:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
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
	w = T
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&8192 != 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	l = V
r:
	n = k
	f = 0
	x = base.B2i32(l < 2)
	o = l
	goto g
q:
	l = int32(uint32(k)>>15) & 127
	goto r
h:
	if x != 0 {
		q = n
		h = f
		goto n
	}
	X = *(*int32)(unsafe.Add(a, _consts[35]))
	g = X
	p = o - 1
	goto i
j:
	m.StepsLeft = c - 1
	Z = Fn8574(m, g, p)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto p
	}
	z = Z
	goto k
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ac
	goto m
o:
	r = 2
	B = q & 8192
	if B != 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = ae
t:
	if s == 0 {
		i = r
		goto a
	}
	if h < 0 {
		i = r
		goto a
	}
	if s <= h {
		i = r
		goto a
	}
	if B != 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+20)))
	C = af
v:
	ag = *(*int32)(unsafe.Add(a, uint32(C+h<<2)))
	i = ag
a:
	m.StepsLeft = c
	return i
s:
	s = int32(uint32(q)>>15) & 127
	goto t
u:
	C = b + 12
	goto v
}
func Fn4259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn4332(m, d, h, e, c, k, g)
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
	Fn4332(m, d, h, k, g, e, c)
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
	Fn4223(m, d, h, e, c, k, g, W, W)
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
func Fn4265(m *base.Module, l0 int64) int32 {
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
		J = *(*int32)(unsafe.Add(a, _consts[10]))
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
	L = Fn4221(m, f, 2, o)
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
func Fn4266(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, z, A, B, C, D, f, E, F, k, n, G, H, I, J, K int32
	var L, N, o, O, P, l, Q, p, q, R, S, b, T, r, s, U int32
	var d, t, u, v, w, e, V, W, X, Y, Z, aa, g, ab, ac, ad int32
	var ae, af, h, i, x, y int64
	j = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	h = l0
	i = l1
	k = j
	n = j
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	o = j
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	l = n
g:
	Q = m.G1
	p = 0
	if base.B2i32(Q == p)|base.B2i32(o == p) != 0 {
		goto h
	}
	b = k
i:
	T = m.G1
	if T == 0 {
		goto j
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
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = ae
	i = af
	k = F
	n = E
	goto c
k:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 24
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
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	l = P
	goto g
h:
	q = 1
	m.StepsLeft = c - 1
	R = Fn4221(m, l, 4, q)
	a = m.M
	c = m.StepsLeft
	S = m.G1
	if S == q {
		goto k
	}
	b = R
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = r & 16384
	if s != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d = U
m:
	t = base.I32_wrap_i64(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	x = 32
	y = int64(uint64(i) >> (uint(x) % 64))
	*(*uint32)(unsafe.Add(a, uint32(d+12))) = uint32(y)
	u = base.I32_wrap_i64(i)
	*(*int32)(unsafe.Add(a, uint32(d+8))) = u
	v = 4
	w = base.I32_wrap_i64(int64(uint64(h) >> (uint(x) % 64)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = w
	if y != 0 {
		e = v
		goto a
	}
	if u != 0 {
		e = 3
		goto a
	}
	if w != 0 {
		e = 2
		goto a
	}
	e = base.B2i32(t != 0)
a:
	if s != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	m.StepsLeft = c
	return b
l:
	d = b + 12
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = r&-16744449 | e<<15
	m.StepsLeft = c
	return b
}
func Fn4500(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, c, p, g, F int32
	var G, ai, aj, ak, al, am, an, ao, h, ap, aq, H, i, j, ar, I int32
	var e, k, J, as, q, at, K, l, au, L, N, av, aw, r, ax, O int32
	var s, P, Q, t, u, v, ay, az, R, aA, w, aB, aC, aD, aE, aF int32
	var aG, S, aH, aI, n, x, aJ, aK, aL, aM, aN, aO, aP, y, aQ, T int32
	var aR, aS, z, aT, U, aU, aV, V, W, aW, aX, aY, aZ, a0, a1, X int32
	var a2, a3, a4, a5, a6, A, B, C, D, E, a7, a8, a9, ba, bb, bc int32
	var f, bd, be, bf int32
	o = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	c = l0
	p = l1
	g = l2
	F = o
	G = o
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	h = o
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	i = F
	j = G
h:
	ar = m.G1
	if i != 0 {
		goto i
	}
	I = 1
j:
	if I != 0 {
		goto k
	}
	t = p
	u = g
	v = i
l:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	w = c
n:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(h == 2) != 0 {
		goto o
	}
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	m.StepsLeft = b
	return
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ad
	p = ah
	g = ae
	F = af
	G = ag
	goto d
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = E
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	m.StepsLeft = b
	return
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	h = ao
	goto f
g:
	aq = m.G0
	H = aq - 16
	m.G0 = H
	i = base.B2i32(g <= 0)
	j = H
	goto h
i:
	I = ar
	goto j
k:
	e = p
	k = g
	J = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = m.G1
	if as == 0 {
		goto s
	}
	l = J
t:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(h == L) != 0 {
		goto u
	}
	r = l
v:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	P = e
	Q = k
x:
	t = P
	u = Q
	v = r
	goto l
s:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q&1 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	at = Fn10019(m, q)
	a = m.M
	b = m.StepsLeft
	K = at
z:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	l = j + 12
	goto t
y:
	K = q<<8 | 14
	goto z
u:
	N = 0
	m.StepsLeft = b - 1
	av = Fn6042(m, c, l, N)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		A = c
		B = e
		C = k
		D = l
		E = N
		goto a
	}
	r = av
	goto v
w:
	O = e + 4
	s = k - 1
	if s != 0 {
		e = O
		k = s
		J = r
		goto r
	}
	P = O
	Q = s
	goto x
m:
	m.StepsLeft = b - 1
	az = Fn6062(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	aA = m.G1
	if aA == R {
		A = c
		B = t
		C = u
		D = v
		E = R
		goto a
	}
	w = az
	goto n
o:
	aC = m.G1
	if aC == 2 {
		goto A
	}
	n = 25227311
	x = w
B:
	aJ = m.G1
	if aJ == 2 {
		goto C
	}
	y = 0
D:
	aQ = m.G1
	T = 0
	if base.B2i32(aQ == T)|base.B2i32(y == T) != 0 {
		goto E
	}
	z = n
F:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(y == 1) != 0 {
		goto G
	}
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
J:
	a5 = m.G1
	if a5 == 1 {
		A = w
		B = t
		C = u
		D = v
		E = 2
		goto a
	}
	goto p
A:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	aI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n = aH
	x = aI
	goto B
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = W
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = x
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	goto J
C:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	y = aP
	goto D
E:
	m.StepsLeft = b - 1
	aR = Fn4498(m, n, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		V = n
		W = 0
		goto b
	}
	z = aR
	goto F
G:
	m.StepsLeft = b - 1
	Fn5257(m, z)
	a = m.M
	b = m.StepsLeft
	U = 1
	aU = m.G1
	if aU == U {
		V = z
		W = U
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4541(m *base.Module, l0 int32) int32 {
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
	as = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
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
	au = *(*int32)(unsafe.Add(a, _consts[38]))
	if G == au {
		t = e
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[39]))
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
	L = *(*int32)(unsafe.Add(a, _consts[37]))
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
	aR = Fn10898(m, o, f, 140, p)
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
	if aW != 3725 {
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
	aY = Fn10899(m, f, 140, y, h)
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
func Fn4544(m *base.Module, l0 int32) int32 {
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
	aj = Fn7445(m, c)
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
	E = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	aF = *(*int32)(unsafe.Add(a, _consts[40]))
	i = E
	j = aF
	t = s
	goto H
I:
	m.StepsLeft = b - 1
	aH = Fn5648(m, i, j, 4, 20)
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
	Fn10625(m, d)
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
func Fn4620(m *base.Module, l0 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, _consts[41]))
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
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	O = *(*int32)(unsafe.Add(a, _consts[41]))
	if O != 0 {
		n = O
		goto e
	}
	m.StepsLeft = b - 1
	P = Fn11158(m)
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
	W = *(*int32)(unsafe.Add(a, _consts[41]))
	if W != 0 {
		x = W
		goto f
	}
	m.StepsLeft = b - 1
	X = Fn11158(m)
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
	Fn11502(m, y, p, z, z, l)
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
	ad = *(*int32)(unsafe.Add(a, _consts[43]))
	if ad == 0 {
		C = r
		goto a
	}
	s = c + 12
	B = ad
	goto v
w:
	m.StepsLeft = b - 1
	bl = Fn9448(m, B, e, s)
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
	bq = *(*int32)(unsafe.Add(a, _consts[41]))
	if bq == 0 {
		goto P
	}
Q:
	m.G0 = c + 16
	m.StepsLeft = b
	return C
P:
	d = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn10117(m, d, ai)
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
	Fn10099(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto S
}
func Fn4717(m *base.Module, l0 int32) int32 {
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
	av = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	bn = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bo = Fn10846(m, bn)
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
	aw = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aw
	br = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn10870(m, br)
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
	bu = Fn10019(m, u)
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
	X = 2283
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
	bP = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	Y = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn4917(m, x, U, V, W, X, Y)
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
	cp = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	cq = Fn5802(m, 24)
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
	ct = Fn5649(m, n, 8199, 24)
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
	aN = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	E = aN
	goto ac
ad:
	m.StepsLeft = b - 1
	cy = Fn5648(m, E, D, 7, 24)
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
	cC = Fn5746(m, 0, 4)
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
	cR = Fn8125(m)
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
	am = 2295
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
	dh = Fn8111(m, am, an, aZ, -1)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[37]))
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
	dm = Fn11106(m, 5067, aq, s, ar)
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
func Fn4720(m *base.Module, l0 int32) int32 {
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
	av = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	bn = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bo = Fn10846(m, bn)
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
	aw = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aw
	br = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn10870(m, br)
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
	bu = Fn10019(m, u)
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
	X = 2283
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
	bP = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	Y = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn4917(m, x, U, V, W, X, Y)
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
	cp = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	cq = Fn5802(m, 24)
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
	ct = Fn5649(m, n, 8199, 24)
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
	aN = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	E = aN
	goto ac
ad:
	m.StepsLeft = b - 1
	cy = Fn5648(m, E, D, 7, 24)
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
	cC = Fn5746(m, 0, 4)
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
	cR = Fn8125(m)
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
	am = 2298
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
	dh = Fn8111(m, am, an, aZ, -1)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[37]))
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
	dm = Fn11106(m, 5067, aq, s, ar)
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
func Fn4819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, e, Z, aa, ab, ac, ad, D, g, h, i, E int32
	var ae, af, ag, ah, ai, aj, ak, j, al, F, am, u, k, an, ao, l int32
	var n, ap, aq, o, ar, G, as, at, H, au, v, av, w, aw, ax, ay int32
	var az, aA, p, aB, aC, aD, aE, d, q, I, x, aF, aG, aH, aI, aJ int32
	var aK, aL, y, aM, aN, r, aO, J, aP, aQ, c, aR, z, aS, aT, K int32
	var aU, aV, L, aW, N, O, P, aX, aY, aZ, a0, a1, a2, s, a3, a4 int32
	var a5, A, Q, a6, R, t, a7, a8, a9, S, ba, T, bb, B, C, bc int32
	var bd, be, bf, bg, bh, f, bi, bj, bk int32
	U = m.G1
	if U == 2 {
		goto e
	}
	D = l0
	g = l1
	h = l2
	i = l3
	E = l4
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	j = 0
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	u = D
	k = E
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	l = u
	n = g
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	o = l
n:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(j == G) != 0 {
		goto o
	}
	H = o
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	v = H
r:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	R = v
t:
	t = R
u:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	S = t
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	T = S
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = Z
	g = aa
	h = ab
	i = ac
	E = ad
	goto f
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = C
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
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
	j = ak
	goto h
i:
	F = g + 12
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	u = F
	k = am
	goto j
k:
	if k != 0 {
		T = u
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+4)))
	l = 2
	n = ao
	goto l
m:
	switch h {
	case 0:
		t = l
		goto u
	case 1:
	default:
		v = l
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	o = aq
	goto n
o:
	m.StepsLeft = b - 1
	as = Fn4031(m, n, o)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		B = o
		C = 0
		goto a
	}
	H = as
	goto p
q:
	m.StepsLeft = b
	return 2
s:
	w = 0
	aw = m.G1
	if aw == 2 {
		goto A
	}
	d = h
	q = i
	I = w
	x = w
B:
	aF = m.G1
	if aF == 2 {
		goto C
	}
	y = w
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	r = I
F:
	aO = m.G1
	J = 0
	if base.B2i32(aO == J)|base.B2i32(y == J) != 0 {
		goto G
	}
	c = r
H:
	aR = m.G1
	if aR != 0 {
		goto I
	}
	z = base.B2i32(d <= 0)
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
L:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(y == 1) != 0 {
		goto M
	}
N:
	aV = m.G1
	if aV == 0 {
		goto O
	}
b:
	aW = m.G1
	if aW == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = 1
	a6 = m.G1
	if a6 == Q {
		B = v
		C = Q
		goto a
	}
	R = A
	goto t
A:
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
	d = aB
	q = aE
	I = aC
	x = aD
	goto B
d:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	A = 0
	goto c
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	y = aL
	goto D
E:
	aN = *(*int32)(unsafe.Add(a, _consts[44]))
	r = aN
	goto F
G:
	m.StepsLeft = b - 1
	aP = Fn4011(m, r, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		N = r
		O = x
		P = 0
		goto d
	}
	c = aP
	goto H
I:
	z = x
	goto J
K:
	if z != 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn4015(m, c, 0, d, q, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	aU = m.G1
	if aU == K {
		N = c
		O = z
		P = K
		goto d
	}
	goto N
O:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L&-4161537 | d<<15
	A = c
	goto c
P:
	A = c
	goto c
v:
	m.StepsLeft = b - 1
	a8 = Fn4031(m, n, t)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		B = t
		C = 2
		goto a
	}
	S = a8
	goto w
x:
	m.StepsLeft = b
	return 2
z:
	*(*int32)(unsafe.Add(a, uint32(T))) = k - 1
	m.StepsLeft = b
	return 2
}
func Fn4945(m *base.Module, l0 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[45]))
	av = m.G0
	K = 16
	p = av - K
	m.G0 = p
	m.StepsLeft = b - 1
	L = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	aw = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	ax = Fn10845(m, aw)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + K
	ay = *(*int32)(unsafe.Add(a, _consts[46]))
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
	k = 27751536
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
	R = Fn11158(m)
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
	aX = Fn5660(m, w, t, u, k)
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
	be = Fn4919(m, c, d, q, X, X, 2478, 2, r)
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
	bh = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn10723(m, n)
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
	bB = Fn10727(m, n, A, B)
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
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(aQ) <= uint32(g) {
		G = n
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[7]))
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
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(aH) <= uint32(k) {
		A = f
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[7]))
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
	aZ = Fn9583(m, d, 25336673, ab)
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
	a2 = Fn9672(m, d, h)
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
	a5 = Fn5030(m, u, d, v)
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
	Fn5113(m, 25281253, ai)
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
	bu = Fn5127(m, i)
	a = m.M
	b = m.StepsLeft
	N = bu
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5126(m, i, N, K)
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
func Fn5108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ah = *(*int32)(unsafe.Add(a, _consts[41]))
	if ah != 0 {
		P = ah
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[37]))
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
	D = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bD = Fn11441(m, F)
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
	V = Fn7170(m, bH)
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
	bY = Fn5091(m, 0, H, I, s, A)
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
	Fn9579(m, c, x)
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
	cp = Fn9583(m, c, 25289085, 14)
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
	cu = Fn9418(m, c, 25201623, K)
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
	cz = Fn9418(m, c, 25293918, g)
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
	cC = Fn9583(m, c, 25404826, aM)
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
	Fn5096(m, c, Y)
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
func Fn5118(m *base.Module, l0 int32) {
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
	ah = *(*int32)(unsafe.Add(a, _consts[48]))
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
	t = 28503680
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
	z = *(*int32)(unsafe.Add(a, _consts[48]))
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
	aq = *(*int32)(unsafe.Add(a, _consts[49]))
	r = base.B2i32(aq == c)
	goto t
u:
	if r != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[50]))
	if as == c {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	au = Fn12689(m, c)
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
func Fn5161(m *base.Module, l0 int32) int32 {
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
	a1 = Fn10707(m, g, x, 2)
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
		d = 28510868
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
	Y = 28512348
K:
	d = Y
	goto a
I:
	d = 28510864
	goto a
H:
	d = 28510860
	goto a
J:
	Y = 28510796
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
	bA = Fn7639(m, z)
	a = m.M
	b = m.StepsLeft
	n = bA
	o = 2
	C = B
	p = B + 15
	goto Q
R:
	m.StepsLeft = b - 1
	bC = Fn10624(m, n, p, 4968)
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
	bH = Fn9578(m, q)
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
	cc = Fn9650(m, s)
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
	ch = Fn7683(m, s, 5, 25251004, 3473)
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
func Fn5522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aI = Fn7494(m, j, L)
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
	aY = Fn5604(m, 2812, k, l, n, 0)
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
	bi = Fn10865(m, o, v, w)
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
	Fn5257(m, y)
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
func Fn5721(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, y, z, A, B, C, h, D, E, F, G, b, q, r, s, H int32
	var I, J, K, L, N, O, t, P, l, f, Q, R, S, T, U, i int32
	var n, d, V, u, W, X, o, Y, j, v, p, Z, w, c, aa, ab int32
	var ac, ad, ae, af, ag, k, ah, ai, aj int32
	var x int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	b = l0
	q = g
	r = g
	s = g
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	t = g
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	l = q
	f = s
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	i = l
	n = r
	d = f
i:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(t == u) != 0 {
		goto j
	}
	o = i
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	w = d
m:
	c = w
a:
	aa = m.G1
	if aa == 0 {
		goto n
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
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b = D
	q = E
	r = G
	s = F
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
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
	m.StepsLeft = e
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = O
	goto e
f:
	l = b & 3
	f = 0
	goto g
h:
	if l != 0 {
		c = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(b) < uint32(R) {
		c = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(S) < uint32(b) {
		c = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[53]))
	U = *(*int32)(unsafe.Add(a, _consts[54]))
	i = U
	n = T
	d = 0
	goto i
j:
	m.StepsLeft = e - 1
	W = Fn12714(m, b, i, n, 4, 2835)
	a = m.M
	e = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto o
	}
	o = W
	goto k
l:
	if o == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j+18))))
	if v == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if uint32(b) < uint32(p) {
		c = d
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if uint32(Z*v+p) <= uint32(b) {
		c = d
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(j+8)))
	w = base.B2i32(uint64(x*base.I64_extend_i32_u(b-p)&281474976710655) < uint64(x))
	goto m
n:
	m.StepsLeft = e
	return c
}
func Fn5780(m *base.Module) {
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
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	aB = *(*int32)(unsafe.Add(a, _consts[41]))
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
	J = *(*int32)(unsafe.Add(a, _consts[42]))
	K = *(*int32)(unsafe.Add(a, _consts[41]))
	if K != 0 {
		l = K
		goto f
	}
	m.StepsLeft = b - 1
	L = Fn11158(m)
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
	T = *(*int32)(unsafe.Add(a, _consts[41]))
	if T != 0 {
		t = T
		goto g
	}
	m.StepsLeft = b - 1
	U = Fn11158(m)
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
	Fn11502(m, u, o, v, v, k)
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
	Y = *(*int32)(unsafe.Add(a, _consts[41]))
	if Y != 0 {
		d = Y
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bh = *(*int32)(unsafe.Add(a, _consts[56]))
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
	bl = *(*int32)(unsafe.Add(a, _consts[42]))
	ab = bl + 616
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bm != 0 {
		ac = ab
		goto z
	}
	goto x
y:
	bn = *(*int32)(unsafe.Add(a, _consts[42]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+328)))
	ad = bp
	goto A
D:
	m.StepsLeft = b - 1
	Fn5695(m, y)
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
	bu = *(*int32)(unsafe.Add(a, _consts[41]))
	if bu == 0 {
		goto T
	}
U:
	m.G0 = f + 16
	goto G
T:
	c = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn10117(m, c, ag)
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
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
	goto W
}
func Fn5827(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, h, d, e, i, f int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = g & 31
c:
	switch c {
	case 0:
		f = 25320800
		goto b
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	default:
	case 17:
		goto s
	case 18:
		goto t
	case 19:
		goto u
	case 20:
		goto v
	case 21:
		goto w
	case 22:
		goto x
	case 26:
		goto y
	case 28:
		goto z
	case 29:
		goto A
	case 30:
		goto B
	}
	return 25227311
b:
	return f
C:
	i = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[57])))
	f = i
	goto b
a:
	b = base.I32_rotl(l0, int32(31))
	if base.B2i32(uint32(b) <= 5)&(int32(base.Ui32(int32(43))>>(uint(b)%32))&1) != 0 {
		goto C
	}
	c = l0&1 | 20
	goto c
o:
	if l0 == 0 {
		goto D
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(a, uint32(h&-2)))
	if d != 0 {
		goto E
	}
	e = 25328769
F:
	return e
A:
	return 25321646
B:
	return 25327300
z:
	return 25309168
y:
	return 25313656
x:
	return 25319514
w:
	return 25316170
v:
	return 25316400
u:
	return 25320404
t:
	return 25320035
s:
	return 25316777
r:
	return 25317503
q:
	return 25305155
p:
	return 25318269
n:
	return 25321354
m:
	return 25316179
l:
	return 25308131
k:
	return 25318237
j:
	return 25304865
i:
	return 25313339
h:
	return 25318649
g:
	return 25308271
f:
	return 25321277
e:
	return 25309112
d:
	return 25308255
D:
	return 25328769
E:
	e = d
	goto F
}
func Fn5986(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, y, z, A, B, C, h, D, E, F, G, b, q, r, s, H int32
	var I, J, K, L, N, O, t, P, l, f, Q, R, S, T, U, i int32
	var n, d, V, u, W, X, o, Y, j, v, p, Z, w, c, aa, ab int32
	var ac, ad, ae, af, ag, k, ah, ai, aj int32
	var x int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	b = l0
	q = g
	r = g
	s = g
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	t = g
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	l = q
	f = s
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	i = l
	n = r
	d = f
i:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(t == u) != 0 {
		goto j
	}
	o = i
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	w = d
m:
	c = w
a:
	aa = m.G1
	if aa == 0 {
		goto n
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
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b = D
	q = E
	r = G
	s = F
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
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
	m.StepsLeft = e
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = O
	goto e
f:
	l = b & 3
	f = 0
	goto g
h:
	if l != 0 {
		c = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(b) < uint32(R) {
		c = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(S) < uint32(b) {
		c = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[53]))
	U = *(*int32)(unsafe.Add(a, _consts[54]))
	i = U
	n = T
	d = 0
	goto i
j:
	m.StepsLeft = e - 1
	W = Fn12714(m, b, i, n, 4, 2835)
	a = m.M
	e = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto o
	}
	o = W
	goto k
l:
	if o == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j+18))))
	if v == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if uint32(b) < uint32(p) {
		c = d
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if uint32(Z*v+p) <= uint32(b) {
		c = d
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(j+8)))
	w = base.B2i32(uint64(x*base.I64_extend_i32_u(b-p)&281474976710655) < uint64(x))
	goto m
n:
	m.StepsLeft = e
	return c
}
func Fn6211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ad = Fn6034(m, i, f, p)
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
	aj = Fn6226(m, g, s)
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
func Fn6247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = Fn9432(m, j, 27868240, r)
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
	E = *(*int32)(unsafe.Add(a, _consts[37]))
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
	aK = Fn5645(m, k, n, t, s, u, 36)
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
func Fn6308(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Q, R, S, T, U, h, V, W, X, Y, c, u, o, v, Z int32
	var aa, ab, ac, ad, ae, af, p, ag, ah, w, i, e, ai, j, x, q int32
	var f, aj, y, z, ak, al, k, am, an, A, ao, d, B, C, D, r int32
	var s, ap, E, F, aq, ar, as, at, au, av, aw, G, ax, ay, t, l int32
	var az, aA, aB, aC, aD, aE, aF, H, aG, aH, I, aI, J, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, K, aR, aS, aT, L, aU, aV, N, O, P, aW int32
	var aX, aY, aZ, a0, a1, n, a2, a3, a4 int32
	_ = ao
	g = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	c = l0
	u = g
	o = g
	v = g
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	p = g
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	i = u
	e = v
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	q = i
	f = o
j:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(p == y) != 0 {
		goto k
	}
	k = q
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	C = k
	D = f
n:
	r = C
	s = D
a:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	E = r
	F = s
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
	m.StepsLeft = b
	return
c:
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
	c = V
	u = Y
	o = W
	v = X
	goto d
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	p = af
	goto f
g:
	ah = m.G0
	w = ah - 16
	m.G0 = w
	i = base.B2i32(c < 0)
	e = w
	goto h
i:
	if i != 0 {
		r = i
		s = o
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[58]))
	x = base.B2i32(uint32(c) <= uint32(j))
	if uint32(c) <= uint32(j) {
		r = x
		s = j
		goto a
	}
	q = x
	f = j
	goto j
k:
	z = 0
	m.StepsLeft = b - 1
	ak = Fn12481(m, c, 3, z)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		N = q
		O = f
		P = z
		goto b
	}
	k = ak
	goto l
m:
	if k == -1 {
		goto v
	}
w:
	A = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 28476808
	d = *(*int32)(unsafe.Add(a, _consts[58]))
	if A == d {
		goto y
	}
	B = d
z:
	*(*int32)(unsafe.Add(a, _consts[58])) = B
	if uint32(d) < uint32(c) {
		A = d
		goto x
	}
	C = d
	D = d
	goto n
v:
	an = *(*int32)(unsafe.Add(a, _consts[59]))
	if an == 8 {
		E = k
		F = f
		goto p
	}
	goto w
y:
	B = c
	goto z
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	goto r
s:
	as = m.G1
	if as == 2 {
		goto A
	}
	t = 25345890
	l = e
B:
	az = m.G1
	if az == 2 {
		goto C
	}
	H = 0
D:
	aG = m.G1
	if aG == 0 {
		goto E
	}
F:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(H == J) != 0 {
		goto G
	}
H:
	aK = m.G1
	if aK == 0 {
		goto I
	}
J:
	L = 1
	aU = m.G1
	if aU == L {
		N = E
		O = F
		P = L
		goto b
	}
	goto t
A:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(G)+4))
	t = ax
	l = ay
	goto B
K:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = l
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	goto J
C:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	H = aF
	goto D
E:
	aH = m.G0
	I = aH - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	goto F
G:
	m.StepsLeft = b - 1
	Fn5111(m, t, l)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto K
	}
	goto H
I:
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
func Fn6382(m *base.Module, l0 int32, l1 int32) int32 {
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
	aP = *(*int32)(unsafe.Add(a, _consts[60]))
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
	aS = Fn10011(m, 25246870, 7)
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
	*(*int32)(unsafe.Add(a, _consts[60])) = C
	goto W
H:
	S = 0
	m.StepsLeft = b - 1
	aW = Fn11080(m, c, i, S, S, c)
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
	a0 = Fn9633(m, o)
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
	a5 = Fn5444(m, p)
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
	bj = *(*int32)(unsafe.Add(a, _consts[61]))
	aa = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	t = bj
	u = aa
	goto n
o:
	m.StepsLeft = b - 1
	bl = Fn5645(m, u, t, 11, 1610612736, 0, 16)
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
	bq = Fn6383(m, j, G, x)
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
func Fn6408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	if d == q {
		i = r
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O != 45 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, _consts[61]))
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
	P = *(*int32)(unsafe.Add(a, _consts[61]))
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
	T = Fn6332(m, f, k, l, d)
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
func Fn6770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	k = at
	goto l
m:
	m.StepsLeft = b - 1
	Fn5083(m, k, 25359004, e)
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
	N = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = N
	aQ = *(*int32)(unsafe.Add(a, _consts[40]))
	o = N
	p = aQ
	x = w
	goto A
B:
	m.StepsLeft = b - 1
	aS = Fn5648(m, o, p, 4, 20)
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
	Fn10625(m, c)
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
func Fn7006(m *base.Module, l0 int32) int32 {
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
	aL = Fn7425(m, e)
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
	Fn5113(m, 25297709, i)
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
	s = 25207573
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
	Fn5111(m, s, n)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5114(m)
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
func Fn7094(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, h, e, z, c, i, p, d, A, N, q, r, O, B, s, t int32
	var f, C, D, E, F, G, u, v, w, P, H, j, Q, I, k, x int32
	var l, n, R, o, y, J, S, K, g int32
	_ = R
	L = m.G0
	h = L - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	z = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	p = *(*int32)(unsafe.Add(a, uint32(i+z)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	A = p + d<<2
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(N) <= uint32(c) {
		goto c
	}
	F = d - 8
	if uint32(F) <= uint32(d) {
		goto d
	}
	G = 0
e:
	u = A - 4
	v = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(G) {
		goto b
	}
	w = v - 1
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(c) < uint32(P) {
		u = u - 4
		v = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = w
	g = w + e
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
b:
	H = 8
	j = h + H
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(i+H)))
	k = 0
	x = Q - 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(uint32(x-k)>>1) + k
	n = *(*int32)(unsafe.Add(a, uint32(I+l<<2)))
	if c == n {
		goto h
	}
	R = base.B2i32(uint32(n) < uint32(c))
	if uint32(n) < uint32(c) {
		goto i
	}
	o = k
j:
	if uint32(n) < uint32(c) {
		goto k
	}
	y = l - 1
l:
	if uint32(o) <= uint32(y) {
		k = o
		x = y
		goto g
	}
	J = o - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J + e
	S = *(*int32)(unsafe.Add(a, uint32(I+J<<2)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c - S
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = K - e
	g = K
	goto a
c:
	q = d + 1
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(q) < uint32(r) {
		goto n
	}
o:
	g = d + e
	goto a
p:
	B = d + 9
	if uint32(B) < uint32(r) {
		goto q
	}
	s = r
r:
	if uint32(s) <= uint32(q) {
		goto b
	}
	t = d<<2 + p + 4
	f = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) < uint32(C) {
		goto t
	}
	if C == c {
		goto u
	}
	E = f + 1
	if s-1 != E {
		t = t + 4
		f = E
		goto s
	}
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	if uint32(O) <= uint32(c) {
		goto p
	}
	goto o
q:
	s = B
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = f
	g = f + e
	goto a
u:
	D = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = D
	g = D + e
	goto a
d:
	G = F
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = e + l
	goto m
i:
	o = l + 1
	goto j
k:
	y = x
	goto l
}
func Fn7213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, G, H, I, d, J, K, L, N, O, P, l, f, n int32
	var o, u, v, Q, R, S, T, U, V, W, w, X, p, Y, x, y int32
	var q, c, z, i, Z, r, aa, A, j, g, ab, B, ac, C, ad, ae int32
	var af, s, D, h, ag, t, ah, ai, aj, ak, al, am, an, ao, e, ap int32
	var aq, ar int32
	k = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	l = l0
	f = l1
	n = l2
	o = l3
	u = k
	v = k
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	w = k
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	p = base.B2i32(l == f)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	y = o
	q = p
j:
	c = l
	z = y
	i = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = m.G1
	if Z != 0 {
		goto l
	}
	r = base.B2i32(c == 0)
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	j = r
	g = i
o:
	ab = m.G1
	B = 0
	if g&base.B2i32(ab == B) == B {
		goto p
	}
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	D = g
s:
	h = D
a:
	ag = m.G1
	if ag == 0 {
		goto t
	}
b:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 24
	I = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = J
	f = K
	n = L
	o = N
	u = P
	v = O
	goto d
v:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 24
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
	w = W
	goto f
g:
	p = v
	goto h
i:
	if p != 0 {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	y = x
	q = x
	goto j
l:
	r = z
	goto m
n:
	if r != 0 {
		h = i
		goto a
	}
	if c&3 != 0 {
		h = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	j = A
	g = base.B2i32(A&127007 != 28698)
	goto o
p:
	ac = m.G1
	C = 0
	if base.B2i32(ac == C)|base.B2i32(w == C) != 0 {
		goto w
	}
x:
	ae = m.G1
	if ae == 0 {
		h = g
		goto a
	}
	goto q
w:
	m.StepsLeft = b - 1
	Fn7146(m, c, q)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto v
	}
	goto x
r:
	s = base.B2i32(j&389151 == 307226)
	if base.B2i32(s == 0)&base.B2i32(j&651295 != 569370) != 0 {
		h = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 5019
	D = s
	goto s
t:
	t = c + n
	ah = base.B2i32(f != t)
	if f != t {
		c = t
		z = ah
		i = h
		goto k
	}
	goto b
u:
	m.StepsLeft = b
	return 0
}
func Fn7299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	al = Fn10034(m, j)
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
	ap = Fn10772(m, o, f, e)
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
	aJ = Fn10865(m, k, s, t)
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
	Fn5257(m, v)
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
func Fn7436(m *base.Module, l0 int32) int32 {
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
	bL = Fn10624(m, B, D, 4968)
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
	bQ = Fn9578(m, E)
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
	W = 25332696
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
	cp = Fn9576(m, 120)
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
	Fn9427(m, j, ac, W, H)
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
	cZ = Fn11018(m, I, 2865, ag, ag)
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
	c2 = Fn9611(m, K)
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
	c5 = Fn4670(m)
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
	c8 = Fn4666(m)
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
	a0 = Fn4605(m, n)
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
	de = Fn9559(m, c)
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
	di = Fn4610(m, c)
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
	dn = Fn9559(m, c)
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
	dr = Fn9705(m, c)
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
func Fn7672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Q = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	aF = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	aG = Fn10845(m, aF)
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
	B = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	V = B + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	a2 = Fn10846(m, a1)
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
	a6 = Fn11087(m, w, 3281, x, y, z)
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
	bl = *(*int32)(unsafe.Add(a, _consts[63]))
	o = bl
	goto t
u:
	m.StepsLeft = b - 1
	Fn5083(m, o, 25192882, 0)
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
	bG = *(*int32)(unsafe.Add(a, _consts[63]))
	I = bG
	J = H
	goto S
T:
	m.StepsLeft = b - 1
	Fn5083(m, I, 25386502, J)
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
func Fn7684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a4 = Fn10914(m, r, E, F, G, 10, aa)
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
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bk) <= uint32(l) {
		e = v
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bF = Fn12735(m, 27763336, c)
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
	bE = Fn12735(m, 27763328, c)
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
	bC = Fn12735(m, 27763312, c)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto e
	}
	d = 8
	goto a
ac:
	m.StepsLeft = b - 1
	bB = Fn12735(m, 27763304, c)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto e
	}
	d = 7
	goto a
ad:
	m.StepsLeft = b - 1
	bA = Fn12735(m, 27763296, c)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto e
	}
	d = 6
	goto a
V:
	m.StepsLeft = b - 1
	bu = Fn12735(m, 27763248, c)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		goto ad
	}
	d = 0
	goto a
Y:
	m.StepsLeft = b - 1
	bz = Fn12735(m, 27763288, c)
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
	by = Fn12735(m, 27763280, c)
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
	bw = Fn12735(m, 27763264, c)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	bx = Fn12735(m, 27763272, c)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto ab
	}
	d = 3
	goto a
W:
	m.StepsLeft = b - 1
	bv = Fn12735(m, 27763256, c)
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
	bD = Fn12735(m, 27763320, c)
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
	Fn5146(m, R, S, 25176609)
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
	Fn5146(m, T, U, 25253588)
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
func Fn7837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	P = Fn7427(m, i, 82, 48, 4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 20992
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
func Fn7838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	P = Fn7427(m, i, 83, 48, 4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 21248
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
func Fn7888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, j, v, n, k int32
	var w, an, ao, ap, aq, ar, as, at, x, au, G, o, av, aw, ax, ay int32
	var az, y, aA, aB, aC, p, e, H, aD, aE, aF, aG, aH, aI, aJ, z int32
	var aK, I, J, A, K, aL, L, q, aM, r, B, g, N, aN, s, O int32
	var P, aO, Q, R, f, aP, aQ, t, C, aR, S, aS, h, d, aT, D int32
	var aU, T, aV, U, V, W, aW, aX, aY, aZ, a0, a1, E, a2, a3, a4 int32
	var a5, a6, a7, u, a8, a9, X, ba, b, bb, Y, Z, bc, bd, aa, ab int32
	var be, bf, bg, bh, bi, bj, l, bk, bl, bm int32
	var ac, bn, bo int64
	F = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	j = l0
	v = l1
	n = l2
	k = l3
	w = F
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	x = F
h:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(x == G) != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	u = w
l:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(x == 1) != 0 {
		goto m
	}
	b = u
n:
	bb = m.G1
	if bb == 0 {
		goto o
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
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = ai
	v = aj
	n = ak
	k = al
	w = am
	goto f
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ab
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aa
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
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
	x = at
	goto h
i:
	o = 0
	av = m.G1
	if av == 2 {
		goto p
	}
	p = j
	e = n
	H = o
q:
	aD = m.G1
	if aD == 2 {
		goto r
	}
	z = o
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	J = o
	A = H
	K = o
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	t = e
	C = A
w:
	aR = m.G1
	S = 0
	if base.B2i32(aR == S)|base.B2i32(z == S) != 0 {
		goto x
	}
y:
	h = t
	d = C
a:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	D = h
A:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(z == 1) != 0 {
		goto B
	}
b:
	a5 = m.G1
	if a5 == 1 {
		aa = w
		ab = 0
		goto c
	}
	goto j
p:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	p = aA
	e = aB
	H = aC
	goto q
d:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = W
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = V
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	goto b
r:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = aJ
	goto s
t:
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = I
	A = 0
	K = base.B2i32(I&32512 == 20224)
	goto u
v:
	if K != 0 {
		goto C
	}
	r = e
	B = J
	g = A
D:
	switch int32(uint32(B)>>8)&127 - 76 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		s = r
		O = B
	}
G:
	if O&32512 != 11008 {
		h = s
		d = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+32)))
	if P != 0 {
		goto H
	}
	Q = s
I:
	R = Q + 24
J:
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	if f == 0 {
		h = f
		d = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP&32512 != 11520 {
		h = f
		d = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if aQ != 0 {
		h = f
		d = g
		goto a
	}
	t = f + 4
	C = g
	goto w
C:
	L = *(*int32)(unsafe.Add(a, uint32(e+28)))
	q = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if q == 0 {
		h = q
		d = L
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	r = q
	B = aM
	g = L
	goto D
E:
	N = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	s = N
	O = aN
	goto G
F:
	R = r + 28
	goto J
H:
	aO = *(*int32)(unsafe.Add(a, uint32(P+28)))
	Q = aO
	goto I
x:
	m.StepsLeft = c - 1
	Fn7835(m, p, t, 25180120)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		U = t
		V = C
		W = 0
		goto d
	}
	goto y
z:
	if d == 0 {
		goto b
	}
	D = d + 4
	goto A
B:
	m.StepsLeft = c - 1
	Fn7835(m, p, D, 25180084)
	a = m.M
	c = m.StepsLeft
	T = 1
	aV = m.G1
	if aV == T {
		U = D
		V = d
		W = T
		goto d
	}
	goto b
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(j+204)))
	u = a7
	goto l
m:
	m.StepsLeft = c - 1
	a9 = Fn7427(m, u, 103, 36, 4)
	a = m.M
	c = m.StepsLeft
	X = 1
	ba = m.G1
	if ba == X {
		aa = u
		ab = X
		goto c
	}
	b = a9
	goto n
o:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26368
	bn = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bo
	*(*int32)(unsafe.Add(a, uint32(b+32))) = n
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 146
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	Y = j + 208
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Z
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc&32767 | bd<<15
	m.StepsLeft = c
	return b
}
func Fn7894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	P = Fn7427(m, i, 90, 48, 4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23040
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
func Fn7895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	P = Fn7427(m, i, 91, 48, 4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23296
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
func Fn7952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = Fn7831(m, e, g, h, o, d)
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
	T = Fn7427(m, j, 11, 32, 4)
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
func Fn7959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	P = Fn7427(m, i, 23, 48, 4)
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
func Fn7962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	R = Fn7427(m, j, 107, 40, 4)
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
func Fn7965(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aC = Fn5822(m, 48)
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
	aF = Fn5822(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 27868240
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
	aU = Fn9448(m, k, j, 0)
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
	aZ = Fn9451(m, o, j, 0)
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
	Fn7835(m, A, t, 25268085)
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
func Fn8014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	R = Fn7427(m, n, 43, 36, 4)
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
func Fn8020(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ap = Fn6395(m, G, k, d)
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
	aO = *(*int32)(unsafe.Add(a, _consts[64]))
	z = aO
	A = n + 12
	B = n
	goto A
B:
	N = 1
	m.StepsLeft = b - 1
	aQ = Fn11018(m, x, z, N, A)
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
func Fn8046(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = Fn8045(m, b, e)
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
func Fn8069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8133(m *base.Module, l0 int32) int32 {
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
	aK = Fn8128(m, k, R)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[10]))
	o = a9
	p = aa ^ j - aa
	goto H
I:
	A = 1
	m.StepsLeft = b - 1
	bb = Fn4221(m, o, A, A)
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
	bI = *(*int32)(unsafe.Add(a, _consts[44]))
	t = bI
	goto V
W:
	m.StepsLeft = b - 1
	bK = Fn4011(m, t, e)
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
	Fn4015(m, c, 0, e, s, c)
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
func Fn8202(m *base.Module, l0 int32) int32 {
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
	if n == 27860128 {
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
	Fn5123(m, h, 27860128)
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
	ac = Fn10019(m, o)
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
	Fn5124(m, c, 25282705)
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
func Fn8203(m *base.Module, l0 int32) int32 {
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
	if n == 27860128 {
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
	Fn5123(m, h, 27860128)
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
	ad = Fn10019(m, o)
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
	Fn5124(m, c, 25282705)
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
func Fn8229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, I, J, K, L, N, i, O, P, Q, c, j, t, R, S, T int32
	var U, V, W, X, k, Y, Z, u, d, v, w, aa, ab, ac, e, x int32
	var ad, y, ae, z, af, ag, ah, ai, aj, l, ak, al, am, g, n, o int32
	var an, ao, ap, aq, ar, as, at, p, au, A, av, aw, q, ax, B, ay int32
	var az, C, D, aA, aB, aC, aD, aE, aF, r, aG, aH, aI, aJ, aK, aL int32
	var h, aM, aN, E, aO, F, aP, G, H, aQ, aR, aS, aT, aU, aV, s int32
	var aW, aX, aY int32
	f = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	j = l2
	t = f
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	k = f
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	d = t
	v = f
	w = f
h:
	aa = m.G1
	if aa|w == 0 {
		goto i
	}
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
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	h = c
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	F = h
r:
	aP = m.G1
	if aP == 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = O
	j = P
	t = Q
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = H
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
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
	Z = m.G0
	u = Z - 16
	m.G0 = u
	d = u
	v = 1
	w = base.B2i32(c <= 0)
	goto h
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if c != 1 {
		goto t
	}
	e = v
	x = 2
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	if uint32(c) <= uint32(e) {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e<<2+l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	y = e + 1
w:
	if c == y {
		goto n
	}
	goto j
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = 2
	x = ac
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
	y = e
	goto w
k:
	af = m.G1
	if af == 2 {
		goto x
	}
	g = c
	n = 1
	o = 3
y:
	an = m.G1
	if an == 2 {
		goto z
	}
	p = 0
A:
	au = m.G1
	A = 0
	if base.B2i32(au == A)|base.B2i32(p == A) != 0 {
		goto B
	}
	q = g
C:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(p == 1) != 0 {
		goto D
	}
E:
	az = m.G1
	if az == 0 {
		goto F
	}
G:
	aJ = m.G1
	if aJ == 1 {
		G = c
		H = 0
		goto a
	}
	goto l
x:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g = ak
	n = al
	o = am
	goto y
b:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = D
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
	goto G
z:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	p = at
	goto A
B:
	m.StepsLeft = b - 1
	av = Fn10865(m, g, n, o)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		C = g
		D = 0
		goto b
	}
	q = av
	goto C
D:
	m.StepsLeft = b - 1
	Fn5257(m, q)
	a = m.M
	b = m.StepsLeft
	B = 1
	ay = m.G1
	if ay == B {
		C = q
		D = B
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	h = c + 1
	goto p
q:
	m.StepsLeft = b - 1
	aN = Fn11113(m, h, d, 2)
	a = m.M
	b = m.StepsLeft
	E = 1
	aO = m.G1
	if aO == E {
		G = h
		H = E
		goto a
	}
	F = aN
	goto r
s:
	m.G0 = d + 16
	m.StepsLeft = b
	return F
}
func Fn8267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, P, Q, R, S, T, d, U, V, W, X, Y, Z, f, o, p int32
	var q, r, s, aa, ab, ac, ad, ae, af, ag, i, ah, D, j, ai, aj int32
	var ak, al, am, g, an, ao, ap, aq, ar, t, u, k, E, F, as, at int32
	var au, av, aw, ax, ay, G, az, aA, v, H, aB, aC, aD, w, x, aE int32
	var I, aF, aG, J, aH, aI, aJ, aK, aL, aM, aN, h, aO, aP, aQ, K int32
	var aR, c, aS, L, aT, aU, N, l, aV, O, aW, aX, aY, aZ, y, a0 int32
	var a1, a2, a3, z, A, B, C, a4, a5, a6, a7, a8, a9, e, ba, bb int32
	var bc int32
	n = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	f = l0
	o = l1
	p = l2
	q = l3
	r = n
	s = n
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	i = n
g:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(i == D) != 0 {
		goto h
	}
	c = s
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	l = r
k:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	y = f
o:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 2) != 0 {
		goto p
	}
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto s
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
	o = Z
	p = V
	q = W
	r = X
	s = Y
	goto e
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = C
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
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
	i = ag
	goto g
h:
	j = 0
	ai = m.G1
	if ai == 2 {
		goto t
	}
	t = j
	u = 96
	k = 27860396
	E = j
	F = j
u:
	as = m.G1
	if as == 2 {
		goto v
	}
	G = j
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	w = E
	x = F
y:
	aE = m.G1
	I = 0
	if base.B2i32(aE == I)|base.B2i32(G == I) != 0 {
		goto z
	}
	J = k
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		z = f
		A = r
		B = s
		C = 0
		goto a
	}
	c = K
	goto i
t:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	t = an
	u = ao
	k = ap
	E = ar
	F = aq
	goto u
C:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	K = 0
	goto c
v:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	G = ay
	goto w
x:
	aA = m.G0
	v = aA - 16
	m.G0 = v
	m.StepsLeft = b - 1
	H = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	aB = *(*int32)(unsafe.Add(a, uint32(H+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+328)))
	w = aD
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aF = Fn5660(m, w, t, u, k)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto C
	}
	J = aF
	goto A
B:
	m.G0 = x + 16
	K = J
	goto c
j:
	L = c + 20
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aT&1 != 0 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aU
E:
	l = N
	goto k
D:
	N = L
	goto E
l:
	m.StepsLeft = b - 1
	Fn8268(m, f, o, p, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aW = m.G1
	if aW == O {
		z = f
		A = l
		B = c
		C = O
		goto a
	}
	goto m
n:
	if q != 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l+33))))
	if aY&32 == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	y = aZ
	goto o
p:
	m.StepsLeft = b - 1
	Fn5083(m, y, 25286891, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		z = y
		A = l
		B = c
		C = 2
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return c
}
func Fn8322(m *base.Module, l0 int32) int32 {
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
	if n == 27860332 {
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
	Fn5123(m, h, 27860332)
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
	Fn5124(m, c, 25189113)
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
func Fn8435(m *base.Module, l0 int32, l1 int32) {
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
	W = Fn5690(m, c)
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
	ab = *(*int32)(unsafe.Add(a, _consts[42]))
	w = *(*int32)(unsafe.Add(a, _consts[41]))
	if w != 0 {
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn11158(m)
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
	af = Fn5769(m, c)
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
	al = Fn8426(m, c, 4036, C, C)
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
func Fn8539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8376(m, j)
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
	Fn5847(m, h-12, 24)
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
	Fn5847(m, d, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn8540(m *base.Module, l0 int32) int32 {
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
	r = 4072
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
	aN = Fn9468(m, q, 4478, v, t, v)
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
func Fn8666(m *base.Module, l0 int32, l1 int32) int32 {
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
	as = Fn10899(m, f, 45, Q, g)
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
	aQ = Fn9516(m, 28477208, q, U)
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
	Fn5113(m, 25237291, 0)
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
	Fn5113(m, 25237291, 0)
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
	be = Fn11098(m, F)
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
func Fn8781(m *base.Module, l0 int32, l1 int32) int32 {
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
	P = *(*int32)(unsafe.Add(a, _consts[37]))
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
	a9 = Fn5646(m, q, n, o, X, p, E)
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
	Fn5647(m, c)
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
func Fn8837(m *base.Module, l0 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[37]))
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
	n = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn10940(m, U, T, aM, P)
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
	cv = Fn8806(m, k, c, W, W, X, W)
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
	cR = Fn9629(m, d)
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
	cY = Fn4608(m, d)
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
	c1 = Fn4615(m, af)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = c2 & 3145728
	E = c1
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn9626(m, C, D, E, ag)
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
	dz = *(*int32)(unsafe.Add(a, _consts[10]))
	F = dz
	G = a4 ^ s - a4
	goto aH
aI:
	ar = 1
	m.StepsLeft = b - 1
	dB = Fn4221(m, F, ar, ar)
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
func Fn8844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, d, L, N, O, P, Q, R, f, i, c int32
	var u, v, w, S, T, U, V, W, X, Y, p, Z, aa, ab, ac, j int32
	var g, k, ad, ae, af, l, n, ag, x, ah, ai, q, aj, o, r, y int32
	var ak, z, s, t, al, am, A, an, B, ao, C, D, E, F, ap, aq int32
	var ar, as, at, au, e, av, aw, ax int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	f = l0
	i = l1
	c = l2
	u = h
	v = h
	w = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	p = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	j = u
	g = v
	k = w
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	l = c
	n = j
i:
	ag = m.G1
	x = 0
	if base.B2i32(ag == x)|base.B2i32(p == x) != 0 {
		goto j
	}
	q = f
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	o = q
	r = l
	y = n
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	s = r
	t = y
o:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	B = o
q:
	ao = m.G1
	if ao == 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = L
	i = R
	c = N
	u = O
	v = P
	w = Q
	goto c
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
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
	p = Y
	goto e
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	j = base.B2i32(ac&32 == 0)
	g = aa
	k = ab
	goto g
h:
	if j != 0 {
		o = f
		r = c
		y = j
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+44)))
	af = *(*int32)(unsafe.Add(a, uint32(c+48)))
	l = af
	n = ae
	goto i
j:
	m.StepsLeft = b - 1
	ah = Fn8843(m, f, i, k, g, n, l)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		C = f
		D = l
		E = n
		F = 0
		goto a
	}
	q = ah
	goto k
l:
	m.StepsLeft = b
	return q
n:
	z = r + 36
	s = z
	t = z + g<<2
	goto o
p:
	m.StepsLeft = b - 1
	am = Fn8843(m, o, i, k, g, s, t)
	a = m.M
	b = m.StepsLeft
	A = 1
	an = m.G1
	if an == A {
		C = o
		D = s
		E = t
		F = A
		goto a
	}
	B = am
	goto q
r:
	m.StepsLeft = b
	return B
}
func Fn8862(m *base.Module, l0 int32, l1 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(aV) <= uint32(o) {
		z = g
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bm = Fn7686(m, d, 5, 25251004, 3377)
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
	i = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn10940(m, I, H, at, D)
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
	cm = Fn8806(m, j, f, K, K, av, K)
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
func Fn9001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9071(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9012(m, o, 256, y, z, x, q, n)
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
	Fn5098(m, 25208998, c)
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
	Fn5090(m, j, p, 25208998, u)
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
	bh = Fn11041(m)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi == 2 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn11158(m)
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
	bl = Fn5299(m, 4241, H, J)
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
func Fn9154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if q == 27866428 {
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
	Fn5123(m, j, 27866428)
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
	Fn5124(m, c, 25217583)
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
func Fn9155(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, T, U, V, W, X, p, Y, Z, aa, c, f, D, ab, ac, ad int32
	var ae, af, ag, ah, k, ai, d, aj, ak, E, F, g, h, G, al, q int32
	var H, am, I, an, ao, ap, J, aq, K, ar, l, as, r, at, au, av int32
	var aw, ax, s, ay, az, aA, t, u, v, aB, aC, aD, aE, aF, aG, aH int32
	var w, aI, L, N, aJ, aK, e, aL, aM, aN, O, aO, P, aP, Q, R int32
	var aQ, aR, aS, aT, aU, aV, x, aW, aX, aY, S, aZ, a0, i, n, o int32
	var a1, a2, a3, y, z, A, B, a4, a5, a6, a7, a8, a9, C, ba, bb int32
	var bc int32
	j = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	c = l0
	f = j
	D = j
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	k = j
h:
	ai = m.G1
	if ai != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	g = f
	h = d
	G = j
l:
	al = m.G1
	if al == 0 {
		goto m
	}
n:
	am = m.G1
	I = 0
	if base.B2i32(am == I)|base.B2i32(k == I) != 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	l = c
t:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	i = l
	n = g
	o = h
a:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	a3 = m.G1
	if a3 == 0 {
		goto z
	}
	m.StepsLeft = b
	return
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = Y
	f = aa
	D = Z
	goto f
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = B
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	m.StepsLeft = b
	return
g:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	k = ah
	goto h
i:
	d = D
	goto j
k:
	if d != 0 {
		i = c
		n = f
		o = d
		goto a
	}
	if c&3 != 0 {
		i = c
		n = f
		o = d
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&31 != 12 {
		i = c
		n = f
		o = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	g = E
	h = F
	G = F
	goto l
m:
	q = G
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27866428 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if H != 0 {
		q = H
		goto A
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5123(m, h, 27866428)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		y = c
		z = g
		A = h
		B = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = c + 20
	if g&1 != 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aq
C:
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	l = ar
	goto t
B:
	K = J
	goto C
u:
	r = 0
	at = m.G1
	if at == 2 {
		goto D
	}
	t = l
	u = r
	v = r
E:
	aB = m.G1
	if aB == 2 {
		goto F
	}
	w = r
G:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(w == L) != 0 {
		goto H
	}
	e = u
I:
	aL = m.G1
	if aL == 0 {
		goto J
	}
K:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(w == 1) != 0 {
		goto L
	}
	P = v
M:
	aP = m.G1
	if aP == 0 {
		goto N
	}
c:
	S = 1
	aZ = m.G1
	if aZ == S {
		y = l
		z = g
		A = h
		B = S
		goto b
	}
	goto v
D:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ay
	u = aA
	v = az
	goto E
d:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = R
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	goto c
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = aH
	goto G
H:
	N = 1
	m.StepsLeft = b - 1
	aJ = Fn5661(m, N, 16)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == N {
		Q = u
		R = 0
		goto d
	}
	e = aJ
	goto I
J:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672960
	goto K
L:
	m.StepsLeft = b - 1
	aN = Fn5661(m, 10, 4)
	a = m.M
	b = m.StepsLeft
	O = 1
	aO = m.G1
	if aO == O {
		Q = e
		R = O
		goto d
	}
	P = aN
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(t+264))) = e
	goto c
w:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn5124(m, i, 25217583)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		y = i
		z = n
		A = o
		B = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9157(m *base.Module, l0 int32) {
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
	if r == 27866428 {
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
	Fn5123(m, h, 27866428)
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
	aP = Fn5661(m, R, 16)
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
	aT = Fn5661(m, 10, 4)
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
	Fn5124(m, i, 25217583)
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
func Fn9169(m *base.Module, l0 int32, l1 int32) int32 {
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
	if p == 27866428 {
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
	Fn5123(m, j, 27866428)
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
	Fn5124(m, c, 25217583)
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
func Fn9192(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, Q, R, S, T, U, k, V, W, X, Y, b, A, e, B, Z int32
	var aa, ab, ac, ad, ae, af, s, ag, f, d, ah, ai, C, D, t, g int32
	var h, aj, l, u, v, ak, E, al, am, F, an, G, w, ao, H, I int32
	var x, n, y, z, ap, i, o, p, q, aq, J, ar, as, K, L, N int32
	var O, P, at, au, av, aw, ax, ay, r, az, aA, aB int32
	j = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	b = l0
	A = j
	e = j
	B = j
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	s = j
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	f = A
	d = B
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	t = f
	g = e
	h = d
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	v = t
m:
	ak = m.G1
	E = 0
	if base.B2i32(ak == E)|base.B2i32(s == E) != 0 {
		goto n
	}
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	F = v
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	H = b
	I = F
s:
	x = H
	n = I
	y = g
	z = h
b:
	ap = m.G1
	if ap == 0 {
		goto t
	}
	i = x
	o = n
	p = y
	q = z
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	as = m.G1
	if as == 0 {
		goto w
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
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = V
	A = W
	e = Y
	B = X
	goto e
c:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = P
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = N
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	m.StepsLeft = c
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = af
	goto g
h:
	f = 0
	d = base.B2i32(b == 2)
	goto i
j:
	if d != 0 {
		x = b
		n = f
		y = e
		z = d
		goto b
	}
	if b == 0 {
		i = b
		o = f
		p = e
		q = d
		goto a
	}
	if b&3 != 0 {
		i = b
		o = f
		p = e
		q = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai&31 != 12 {
		i = b
		o = f
		p = e
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+16)))
	D = C & -2
	t = D
	g = C
	h = D
	goto k
l:
	l = t
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l == 27866492 {
		F = l
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l+52)))
	if u != 0 {
		l = u
		goto x
	}
	v = u
	goto m
n:
	m.StepsLeft = c - 1
	Fn5123(m, h, 27866492)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == 1 {
		K = b
		L = v
		N = g
		O = h
		P = 0
		goto c
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	G = b + 20
	w = g & 1
	if w != 0 {
		x = w
		n = G
		y = g
		z = h
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	H = w
	I = ao
	goto s
t:
	m.StepsLeft = c
	return n
u:
	m.StepsLeft = c - 1
	Fn5124(m, i, 25306937)
	a = m.M
	c = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		K = i
		L = o
		N = p
		O = q
		P = J
		goto c
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4475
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
	X = Fn9425(m, n, k, h)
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
func Fn9499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, C, D, E, F, G, f, H, I, J, K, L, i, c, j, k int32
	var l, N, O, P, Q, R, S, T, n, U, u, o, V, v, W, X int32
	var d, Y, p, Z, q, e, r, s, aa, ab, w, ac, t, ad, ae, x int32
	var y, z, A, B, af, ag, ah, ai, aj, ak, g, al, am, an int32
	var ao, ap, aq int64
	h = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	i = l0
	c = l1
	j = h
	k = h
	l = h
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	n = h
f:
	U = m.G1
	if i != 0 {
		goto g
	}
	u = 1
h:
	o = 0
	V = m.G1
	if base.B2i32(V == o)|base.B2i32(n == o) != 0 {
		goto i
	}
	v = o
j:
	if v != 0 {
		goto k
	}
	d = i
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	e = j
	r = k
	s = l
n:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	t = r
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = H
	c = L
	j = I
	k = J
	l = K
	goto d
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = B
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 20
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
	n = T
	goto f
g:
	u = U
	goto h
i:
	v = u
	goto j
k:
	m.StepsLeft = b - 1
	W = Fn5822(m, 24)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		x = i
		y = j
		z = k
		A = l
		B = 0
		goto a
	}
	d = W
	goto l
m:
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aq
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(p) {
		goto r
	}
	q = 0
s:
	e = int32(int64(int32(8)<<(uint(p)%32)) + int64(q))
	r = q
	s = d + 20
	goto n
r:
	Z = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[65])))
	q = Z << 2
	goto s
o:
	m.StepsLeft = b - 1
	ab = Fn5822(m, e)
	a = m.M
	b = m.StepsLeft
	w = 1
	ac = m.G1
	if ac == w {
		x = d
		y = e
		z = r
		A = s
		B = w
		goto a
	}
	t = ab
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if e == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+20)))
	base.MemoryCopy(m, t, ae, e)
b:
	m.StepsLeft = b
	return d
}
func Fn9638(m *base.Module, l0 int32) {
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
	S = Fn4608(m, f)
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
		aa = *(*int32)(unsafe.Add(a, _consts[63]))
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
	W = *(*int32)(unsafe.Add(a, _consts[67]))
	if W <= x {
		d = 0
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[68])))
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
	Fn5083(m, i, 25187113, 0)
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
	ag = *(*int32)(unsafe.Add(a, _consts[69]))
	o = ag
	goto t
u:
	m.StepsLeft = b - 1
	Fn5083(m, o, 25206272, e)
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
func Fn9660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Y = Fn9657(m, c, f, i)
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
	af = Fn9656(m, c, l, n)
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
	Fn9636(m, o, c)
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
func Fn9685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, g, R, S, T, U, V, e, c, v, w int32
	var x, W, X, Y, Z, aa, ab, ac, y, ad, l, n, ae, f, af, z int32
	var o, A, ag, p, j, k, ah, B, ai, aj, C, ak, D, al, am, q int32
	var E, an, ao, r, s, t, F, ap, aq, G, u, H, I, J, K, d int32
	var ar, as, at, au, av, aw, ax, h, ay, az, aA int32
	i = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	e = l0
	c = l1
	v = i
	w = i
	x = i
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	y = i
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	l = v
	n = x
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	p = l
	j = w
	k = n
i:
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(y == B) != 0 {
		goto j
	}
	C = p
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	K = k
m:
	d = K
a:
	ar = m.G1
	if ar == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = R
	c = S
	v = T
	w = V
	x = U
	goto c
o:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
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
	y = ac
	goto e
f:
	l = base.B2i32(e == c)
	n = 6
	goto g
h:
	if l != 0 {
		d = n
		goto a
	}
	f = 0
	if c == f {
		d = f
		goto a
	}
	if c&3 != 0 {
		d = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 5 {
		d = f
		goto a
	}
	z = 12
	o = *(*int32)(unsafe.Add(a, uint32(e+z)))
	A = *(*int32)(unsafe.Add(a, uint32(c+z)))
	ag = base.B2i32(o != A)
	if o != A {
		d = f
		goto a
	}
	p = ag
	j = o
	k = f
	goto i
j:
	m.StepsLeft = b - 1
	ai = Fn9681(m, e, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto o
	}
	C = ai
	goto k
l:
	if C == 0 {
		d = k
		goto a
	}
	D = e + 16
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if al&32 != 0 {
		goto p
	}
	q = D
q:
	E = c + 16
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if an&32 != 0 {
		goto r
	}
	r = E
s:
	if r == q {
		d = 6
		goto a
	}
	if j != 0 {
		goto t
	}
u:
	I = 0
v:
	if I != 0 {
		goto w
	}
	J = 6
x:
	K = J
	goto m
p:
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	q = am
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	r = ao
	goto s
t:
	s = q
	t = r
	F = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = ap - aq
	if G != 0 {
		I = G
		goto v
	}
	u = 1
	H = F - u
	if H != 0 {
		s = s + u
		t = t + u
		F = H
		goto y
	}
	goto u
w:
	J = 0
	goto x
n:
	m.StepsLeft = b
	return d
}
func Fn9745(m *base.Module, l0 int32, l1 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, _consts[63]))
	k = aw
	goto o
p:
	P = 0
	m.StepsLeft = b - 1
	Fn5083(m, k, 25235763, P)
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
	aT = Fn8836(m, n, q, y, y)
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
	aZ = Fn9654(m, s, h)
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
	a3 = Fn4242(m, e)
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
	bj = Fn10899(m, f, 143, Z, g)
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
func Fn9755(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, D, E, F, G, H, e, I, J, K, L, N, c, v, w, p int32
	var q, O, P, Q, R, S, T, U, h, V, W, i, j, k, X, x int32
	var y, Y, Z, f, aa, z, ab, ac, ad, A, l, n, ae, af, B, ag int32
	var o, ah, ai, C, aj, r, s, t, u, ak, al, am, an, ao, ap, g int32
	var aq, ar, as int32
	d = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	v = d
	w = d
	p = d
	q = d
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	h = d
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	j = v
	k = w
g:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(h == x) != 0 {
		goto h
	}
	f = p
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	l = j
	n = q
k:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	o = l
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(h == 2) != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = I
	v = N
	w = J
	p = K
	q = L
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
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
	h = U
	goto e
f:
	W = m.G0
	i = W - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	j = i + 12
	k = i
	goto g
h:
	y = 0
	m.StepsLeft = b - 1
	Y = Fn9657(m, c, y, j)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		r = j
		s = p
		t = q
		u = y
		goto a
	}
	f = Y
	goto i
j:
	if f == 0 {
		goto r
	}
	z = c + 16
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac&32 != 0 {
		goto s
	}
	A = z
t:
	l = f - A
	n = ab
	goto k
r:
	C = 2
	goto p
s:
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ad
	goto t
l:
	m.StepsLeft = b - 1
	af = Fn9656(m, c, l, n)
	a = m.M
	b = m.StepsLeft
	B = 1
	ag = m.G1
	if ag == B {
		r = l
		s = f
		t = n
		u = B
		goto a
	}
	o = af
	goto m
n:
	m.StepsLeft = b - 1
	Fn9636(m, o, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		r = o
		s = f
		t = n
		u = 2
		goto a
	}
	goto o
q:
	m.G0 = k + 16
	m.StepsLeft = b
	return C
}
func Fn9802(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, V, W, X, Y, Z, h, aa, ab, ac, ad, c, y, z, A, ae int32
	var af, ag, ah, ai, aj, ak, i, al, B, C, am, p, an, D, E, q int32
	var r, s, F, ao, j, ap, aq, ar, g, as, G, H, at, au, t, k int32
	var av, aw, I, ax, d, ay, J, az, K, aA, aB, aC, aD, aE, L, aF int32
	var aG, l, N, aH, aI, aJ, aK, aL, aM, aN, O, aO, aP, n, aQ, P int32
	var u, aR, aS, e, aT, Q, aU, R, aV, aW, aX, aY, aZ, a0, S, a1 int32
	var a2, a3, T, a4, U, a5, v, w, x, a6, a7, a8, a9, ba, bb, o int32
	var bc, bd, be int32
	f = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	y = f
	z = f
	A = f
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	i = f
g:
	al = m.G1
	if al != 0 {
		goto h
	}
	B = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&8192 != 0 {
		goto i
	}
	p = B
j:
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	D = 127
	E = int32(uint32(C)>>22) & D
	q = p + an
	r = E
	s = p
	F = base.B2i32(E != D)
k:
	ao = m.G1
	j = 0
	ap = m.G1
	if base.B2i32(F&base.B2i32(ao == j) == j)&(base.B2i32(ap == j)|base.B2i32(i == j)) != 0 {
		goto l
	}
	g = r
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	k = c
o:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	d = k
q:
	ay = m.G1
	if base.B2i32(ay == 0)&base.B2i32(uint32(d) <= 1073741823) != 0 {
		goto r
	}
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	U = d
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = aa
	y = ad
	z = ac
	A = ab
	goto e
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = x
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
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
	i = ak
	goto g
h:
	q = y
	r = z
	s = A
	F = f
	goto k
i:
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	p = am
	goto j
l:
	m.StepsLeft = b - 1
	aq = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		v = c
		w = r
		x = 0
		goto a
	}
	g = aq
	goto m
n:
	G = 0
	if g < G {
		t = G
		goto b
	}
	H = g & 16777215
	at = *(*int32)(unsafe.Add(a, _consts[67]))
	if at <= H {
		t = 0
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(H<<4)+uint32(_consts[68])))
	t = au
b:
	k = t
	goto o
p:
	m.StepsLeft = b - 1
	aw = Fn4654(m, s, q, 0, k)
	a = m.M
	b = m.StepsLeft
	I = 1
	ax = m.G1
	if ax == I {
		v = k
		w = g
		x = I
		goto a
	}
	d = aw
	goto q
r:
	J = 1
	m.StepsLeft = b
	return d<<(uint(J)%32) | J
s:
	K = 0
	aA = m.G1
	if aA == 2 {
		goto v
	}
	l = d
	N = K
w:
	aH = m.G1
	if aH == 2 {
		goto x
	}
	O = K
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	n = N
A:
	aQ = m.G1
	P = 0
	if base.B2i32(aQ == P)|base.B2i32(O == P) != 0 {
		goto B
	}
	e = n
C:
	aT = m.G1
	if aT == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		v = d
		w = g
		x = 2
		goto a
	}
	U = T
	goto t
v:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l = aF
	N = aG
	goto w
E:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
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
	O = aN
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	n = aP
	goto A
B:
	u = 1
	m.StepsLeft = b - 1
	aR = Fn4221(m, n, u, u)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == u {
		goto E
	}
	e = aR
	goto C
D:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = l
	R = 1
G:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = R
	T = e
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q&-16744449 | 32768
	R = l
	goto G
u:
	m.StepsLeft = b
	return U
}
func Fn9857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, as, at, au, av, aw, y, ax, ay, az, d, c, V, aA, aB, aC int32
	var aD, aE, aF, aG, l, aH, aI, W, X, e, aJ, z, aK, aL, Y, n int32
	var aM, A, Z, aN, aO, B, aa, aP, aQ, C, ab, aR, aS, ac, o, aT int32
	var D, E, f, F, i, aU, aV, ad, aW, aX, p, aY, ae, af, aZ, a0 int32
	var q, a1, ag, a2, a3, a4, a5, a6, G, a7, a8, a9, r, H, ah, ba int32
	var bb, bc, bd, be, bf, bg, s, bh, bi, t, u, v, bj, ai, I, bk int32
	var bl, j, bm, J, bn, bo, w, bp, bq, aj, br, g, ak, bs, al, bt int32
	var bu, bv, am, K, bw, L, N, O, bx, by, bz, bA, bB, bC, P, bD int32
	var bE, bF, an, ao, bG, Q, bH, k, h, bI, bJ, ap, bK, bL, aq, ar int32
	var bM, R, S, T, bN, bO, bP, bQ, bR, bS, U, bT, bU, bV int32
	x = 0
	as = m.G1
	if as == 2 {
		goto j
	}
	d = l0
	c = l1
	V = x
k:
	aA = m.G1
	if aA == 2 {
		goto l
	}
	l = x
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	f = d
	F = x
	i = V
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	ad = F
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	p = f
s:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(l == ae) != 0 {
		goto t
	}
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	q = p
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = c
y:
	bH = m.G1
	if bH == 0 {
		ar = Q
		goto z
	}
	k = q
	h = Q
a:
	bI = m.G1
	if bI == 0 {
		goto A
	}
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	aq = h
D:
	ar = aq
z:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	ay = *(*int32)(unsafe.Add(a, uint32(y)+4))
	az = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d = ax
	c = ay
	V = az
	goto k
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = T
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = i
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	m.StepsLeft = b
	return 0
l:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	l = aG
	goto m
n:
	aI = m.G0
	W = 16
	X = aI - W
	m.G0 = X
	e = 0
	aJ = m.G0
	z = aJ - W
	if d == e {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK&31 != 20 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	E = aL
e:
	f = E
	F = base.B2i32(c == e)
	i = X
	goto o
c:
	if 44799 < uint32(d) {
		goto F
	}
	Y = 8
G:
	n = int32(uint32(d) >> (uint(Y) % 32))
	if n == 0 {
		D = e
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(aM) <= uint32(n) {
		D = e
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	Z = A + 20
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if aN&1 == 0 {
		goto H
	}
	B = Z
I:
	aa = int32(uint32(n) >> 9)
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(aP) <= uint32(aa) {
		o = e
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = *(*int32)(unsafe.Add(a, uint32(aQ+aa<<2)))
	if C == 0 {
		o = e
		goto g
	}
	ab = C + 20
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if aR&1 == 0 {
		goto J
	}
	ac = ab
K:
	o = ac + n&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = z + 12
	if o == 0 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o+4)))
	D = aT
f:
	E = D
	goto e
F:
	Y = 12
	goto G
H:
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = aO
	goto I
J:
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aS
	goto K
L:
	E = 0
	goto e
p:
	if F != 0 {
		k = f
		h = c
		goto a
	}
	if c&3 != 0 {
		k = f
		h = c
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = aV&31 - 5
	goto q
r:
	switch ad {
	case 0:
	case 1:
		q = f
		goto w
	default:
		k = f
		h = c
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[63]))
	p = aX
	goto s
t:
	af = 0
	m.StepsLeft = b - 1
	Fn5083(m, p, 25235763, af)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		R = p
		S = c
		T = af
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ag = 0
	a2 = m.G1
	if a2 == 2 {
		goto M
	}
	r = c
	H = q
	ah = ag
N:
	ba = m.G1
	if ba == 2 {
		goto O
	}
	s = ag
P:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	u = H
	v = ah
R:
	bj = m.G1
	ai = 0
	if base.B2i32(bj == ai)|base.B2i32(s == ai) != 0 {
		goto S
	}
	j = u
T:
	bm = m.G1
	if bm != 0 {
		goto U
	}
	J = base.B2i32(0 <= j)
V:
	bn = m.G1
	if bn == 0 {
		goto W
	}
	w = J
X:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto Y
	}
	g = j
Z:
	ak = 1
	bs = m.G1
	al = 0
	if base.B2i32(bs == al)&base.B2i32(al <= g+1073741824) != 0 {
		K = g<<(uint(ak)%32) | ak
		goto h
	}
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(s == 2) != 0 {
		goto aa
	}
	am = g
ab:
	K = am
h:
	bw = m.G1
	if bw == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ao = 1
	bG = m.G1
	if bG == ao {
		R = q
		S = c
		T = ao
		goto b
	}
	Q = an
	goto y
M:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	r = a7
	H = a9
	ah = a8
	goto N
d:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = O
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = v
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	an = 0
	goto i
O:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	s = bg
	goto P
Q:
	bi = m.G0
	t = bi - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	u = t + 12
	v = t
	goto R
S:
	I = 0
	m.StepsLeft = b - 1
	bk = Fn8836(m, r, u, I, I)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		L = r
		N = u
		O = I
		goto d
	}
	j = bk
	goto T
U:
	J = r
	goto V
W:
	if J == 0 {
		K = 2
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bo
	goto X
Y:
	m.StepsLeft = b - 1
	bq = Fn9654(m, w, j)
	a = m.M
	b = m.StepsLeft
	aj = 1
	br = m.G1
	if br == aj {
		L = w
		N = j
		O = aj
		goto d
	}
	g = bq
	goto Z
aa:
	m.StepsLeft = b - 1
	bu = Fn4242(m, g)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		L = w
		N = g
		O = 2
		goto d
	}
	am = bu
	goto ab
ac:
	m.G0 = v + 16
	an = K
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto B
C:
	ap = 1
	m.StepsLeft = b - 1
	bK = Fn10899(m, h, 143, ap, i)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == ap {
		R = k
		S = h
		T = 2
		goto b
	}
	aq = bK
	goto D
E:
	m.G0 = i + 16
	m.StepsLeft = b
	return ar
}
func Fn9909(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, N, O, P, Q, R, d, S, T, U, V, u, b, v, k, W int32
	var X, Y, Z, aa, ab, ac, l, ad, w, n, e, ae, x, y, o, f int32
	var af, z, p, ag, A, ah, ai, g, aj, B, C, D, ak, al, q, am int32
	var an, ao, E, r, h, s, ap, aq, F, ar, t, as, at, G, au, H int32
	var I, J, K, L, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	j = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	u = l0
	b = l1
	v = j
	k = j
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	l = j
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	n = u
	e = v
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	o = n
	f = e
j:
	af = m.G1
	if f != 0 {
		goto k
	}
	z = 1
l:
	p = 0
	ag = m.G1
	if base.B2i32(ag == p)|base.B2i32(l == p) != 0 {
		goto m
	}
	A = p
n:
	if A != 0 {
		goto o
	}
	g = o
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	r = g
	h = f
	s = k
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	t = h
t:
	as = m.G1
	if as == 0 {
		goto u
	}
v:
	G = t
w:
	au = m.G1
	if au == 0 {
		goto x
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
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = S
	b = V
	v = T
	k = U
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = L
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
	m.StepsLeft = c
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ac
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	n = w
	e = w & 3145728
	goto h
i:
	if e != 0 {
		G = e
		goto w
	}
	x = 127
	y = int32(uint32(n)>>22) & x
	o = y
	f = base.B2i32(y != x)
	goto j
k:
	z = af
	goto l
m:
	A = z
	goto n
o:
	m.StepsLeft = c - 1
	ah = Fn4608(m, b)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		I = o
		J = f
		K = k
		L = 0
		goto a
	}
	g = ah
	goto p
q:
	B = b + 16
	C = 0
	if g < C {
		q = C
		goto b
	}
	D = g & 16777215
	ak = *(*int32)(unsafe.Add(a, _consts[67]))
	if ak <= D {
		q = 0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[68])))
	q = al
b:
	am = *(*int32)(unsafe.Add(a, uint32(b+12)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if an&32 != 0 {
		goto y
	}
	E = B
z:
	r = q
	h = E
	s = am
	goto r
y:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	E = ao
	goto z
s:
	m.StepsLeft = c - 1
	aq = Fn9557(m, h, s, r)
	a = m.M
	c = m.StepsLeft
	F = 1
	ar = m.G1
	if ar == F {
		I = r
		J = h
		K = s
		L = F
		goto a
	}
	t = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t | at&-3145729
	goto v
x:
	if G != 3145728 {
		goto A
	}
	H = 0
B:
	m.StepsLeft = c
	return H
A:
	H = 6
	goto B
}
func Fn9910(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, N, O, P, Q, R, d, S, T, U, V, u, b, v, k, W int32
	var X, Y, Z, aa, ab, ac, l, ad, w, n, e, ae, x, y, o, f int32
	var af, z, p, ag, A, ah, ai, g, aj, B, C, D, ak, al, q, am int32
	var an, ao, E, r, h, s, ap, aq, F, ar, t, as, at, G, au, H int32
	var I, J, K, L, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	j = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	u = l0
	b = l1
	v = j
	k = j
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	l = j
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	n = u
	e = v
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	o = n
	f = e
j:
	af = m.G1
	if f != 0 {
		goto k
	}
	z = 1
l:
	p = 0
	ag = m.G1
	if base.B2i32(ag == p)|base.B2i32(l == p) != 0 {
		goto m
	}
	A = p
n:
	if A != 0 {
		goto o
	}
	g = o
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	r = g
	h = f
	s = k
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	t = h
t:
	as = m.G1
	if as == 0 {
		goto u
	}
v:
	G = t
w:
	au = m.G1
	if au == 0 {
		goto x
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
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = S
	b = V
	v = T
	k = U
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = L
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
	m.StepsLeft = c
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ac
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	n = w
	e = w & 3145728
	goto h
i:
	if e != 0 {
		G = e
		goto w
	}
	x = 127
	y = int32(uint32(n)>>22) & x
	o = y
	f = base.B2i32(y != x)
	goto j
k:
	z = af
	goto l
m:
	A = z
	goto n
o:
	m.StepsLeft = c - 1
	ah = Fn4608(m, b)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		I = o
		J = f
		K = k
		L = 0
		goto a
	}
	g = ah
	goto p
q:
	B = b + 16
	C = 0
	if g < C {
		q = C
		goto b
	}
	D = g & 16777215
	ak = *(*int32)(unsafe.Add(a, _consts[67]))
	if ak <= D {
		q = 0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[68])))
	q = al
b:
	am = *(*int32)(unsafe.Add(a, uint32(b+12)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if an&32 != 0 {
		goto y
	}
	E = B
z:
	r = q
	h = E
	s = am
	goto r
y:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	E = ao
	goto z
s:
	m.StepsLeft = c - 1
	aq = Fn9557(m, h, s, r)
	a = m.M
	c = m.StepsLeft
	F = 1
	ar = m.G1
	if ar == F {
		I = r
		J = h
		K = s
		L = F
		goto a
	}
	t = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t | at&-3145729
	goto v
x:
	if G == 1048576 {
		goto A
	}
	H = 0
B:
	m.StepsLeft = c
	return H
A:
	H = 6
	goto B
}
func Fn9987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, R, S, T, U, V, n, W, X, Y, c, e, o, Z, aa, ab int32
	var ac, ad, ae, af, h, ag, ah, A, f, B, ai, aj, C, p, ak, al int32
	var am, an, ao, q, ap, aq, ar, g, D, E, as, at, au, av, aw, ax int32
	var ay, F, az, G, aA, i, j, aB, H, r, aC, aD, d, aE, s, I int32
	var aF, J, K, aG, aH, aI, aJ, aK, aL, t, aM, aN, aO, L, aP, N int32
	var O, u, aQ, k, aR, aS, P, aT, l, aU, aV, aW, Q, aX, aY, v int32
	var aZ, a0, a1, w, x, a2, a3, a4, a5, a6, a7, y, a8, a9, ba int32
	z = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	e = l1
	o = z
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	h = z
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	ah = m.G0
	A = ah - 16
	m.G0 = A
	f = A
	B = base.B2i32(e+1073741824 < 0)
h:
	ai = m.G1
	if B|ai != 0 {
		goto i
	}
	O = 1
	u = e<<(uint(O)%32) | O
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	k = u
l:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	l = k
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	v = l
p:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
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
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = W
	e = Y
	o = X
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = x
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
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
	h = af
	goto f
g:
	f = o
	B = o
	goto h
i:
	aj = m.G1
	C = 0
	if base.B2i32(aj == C)|base.B2i32(h == C) != 0 {
		goto t
	}
	N = e
u:
	u = N
	goto j
t:
	p = 0
	ak = m.G1
	if ak == 2 {
		goto v
	}
	g = e
	D = p
	E = p
w:
	as = m.G1
	if as == 2 {
		goto x
	}
	F = p
y:
	az = m.G1
	if az == 0 {
		goto z
	}
	i = D
	j = E
A:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(F == H) != 0 {
		goto B
	}
	d = i
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		w = e
		x = 0
		goto a
	}
	N = L
	goto u
v:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g = ap
	D = aq
	E = ar
	goto w
E:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 12
	L = 0
	goto b
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	F = ay
	goto y
z:
	G = g >> 31
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	i = aA
	j = G ^ g - G
	goto A
B:
	r = 1
	m.StepsLeft = b - 1
	aC = Fn4221(m, i, r, r)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == r {
		goto E
	}
	d = aC
	goto C
D:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&16384 != 0 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = j
	J = s
	K = 1
G:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = K
	if g < 0 {
		goto H
	}
I:
	L = d
	goto b
F:
	I = s&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	J = I
	K = j
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = J & -8193
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	k = f + 12
	goto l
m:
	m.StepsLeft = b - 1
	aS = Fn9954(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	aT = m.G1
	if aT == P {
		w = k
		x = P
		goto a
	}
	l = aS
	goto n
o:
	if !(0 <= l) {
		aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
		v = aY
		goto p
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if aV&4064 != 0 {
		goto J
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Q = aW
K:
	aX = *(*int32)(unsafe.Add(a, uint32(Q+l<<2)))
	m.G0 = f + 16
	m.StepsLeft = b
	return aX
J:
	Q = c + 16
	goto K
q:
	m.StepsLeft = b - 1
	Fn9955(m, c, v)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		w = v
		x = 2
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10137(m *base.Module, l0 int32, l1 int32) int32 {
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
	if r == 27870016 {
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
	Fn5123(m, i, 27870016)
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
	Fn5124(m, c, 25171299)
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
func Fn10347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, i, j, f, x, y, k, z, c, l, A, B, n, e, C int32
	var D, o, E, F, g, G, H, p, I, h, J, K, q, d, L, r int32
	var N, s, O, t, u, v int32
	w = m.G0
	b = w - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = 8
	f = *(*int32)(unsafe.Add(a, uint32(i+j)))
	x = *(*int32)(unsafe.Add(a, uint32(f+j)))
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	k = *(*int32)(unsafe.Add(a, uint32(y+80)))
	if k == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	c = z
c:
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&31 != 7 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if A != 0 {
		goto a
	}
	if l&8192 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+20)))
	n = B
e:
	e = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f+8)))
	o = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(o+80)))
	g = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if G&32 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+20)))
	p = H
g:
	I = *(*int32)(unsafe.Add(a, uint32(C-E+p-4)))
	h = I >> 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if J&32 != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+20)))
	q = K
i:
	d = *(*int32)(unsafe.Add(a, uint32(q+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if L&32 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+h<<2+12)))
	if 2147483645 < t {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	u = t
	v = d + 12
k:
	*(*int32)(unsafe.Add(a, uint32(h<<2+v))) = u | 1 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 12
a:
	m.G0 = b + 16
	return
b:
	c = 0
	goto c
d:
	n = c + 12
	goto e
f:
	p = g + 12
	goto g
h:
	q = e + 12
	goto i
j:
	r = d + 20
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(N+h<<2)))
	if 2147483646 <= s {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	u = s
	v = O
	goto k
}
func Fn10378(m *base.Module, l0 int32) int32 {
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
	Y = Fn10378(m, c)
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
func Fn10438(m *base.Module, l0 int32) int32 {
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
	if y == 27871280 {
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
	Fn5123(m, o, 27871280)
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
	Fn5124(m, c, 25267657)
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
	ba = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	bb = Fn7640(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn5083(m, O, 25387084, l)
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
	bt = Fn10387(m, d)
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
	bx = Fn10405(m, A)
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
	bB = Fn10406(m, U)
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
	bE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b
	return bE
}
func Fn10461(m *base.Module, l0 int32) int32 {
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
	if w == 27871280 {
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
	Fn5123(m, l, 27871280)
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
	Fn5124(m, c, 25267657)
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
	bl = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	bm = Fn7640(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	K = bl
	goto K
L:
	m.StepsLeft = b - 1
	Fn5083(m, K, 25387084, j)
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
	bB = *(*int32)(unsafe.Add(a, _consts[70]))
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
	y = 27871280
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
	ap = Fn11158(m)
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
	b0 = Fn5660(m, V, S, T, y)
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
func Fn10605(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[71]))
	if ag != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, _consts[71]))
	if ah != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	f = Fn12756(m, 28)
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
	aF = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[72])))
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
	j = Fn12755(m, int32(int64(ac<<(uint(A)%32))+int64(int32(20))))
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
	Fn12758(m, l0)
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
	Fn12758(m, l0)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto f
k:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	Fn12759(m, at)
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
	ap = Fn10606(m, g, c)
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
	r = Fn10606(m, c, c)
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
	aJ = 28512832
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	if k != 0 {
		goto H
	}
	ai = f
I:
	*(*int32)(unsafe.Add(a, _consts[71])) = ai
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
	Fn12759(m, w)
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
	Fn12759(m, g)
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
func Fn10607(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn12756(m, int32(int64(int32(4)<<(uint(f)%32))+int64(int32(20))))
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
	Fn12759(m, l0)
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
	Fn12759(m, l0)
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
func Fn10683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn9451(m, k, c, e)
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
	al = *(*int32)(unsafe.Add(a, _consts[42]))
	z = *(*int32)(unsafe.Add(a, _consts[41]))
	if z != 0 {
		o = z
		goto e
	}
	m.StepsLeft = b - 1
	A = Fn11158(m)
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
	D = *(*int32)(unsafe.Add(a, _consts[42]))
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
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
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
	Fn5653(m, g, e)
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
func Fn10813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, C, D, E, F, G, d, H, I, J, K, L, b, o, p, v int32
	var w, N, O, P, Q, R, S, T, i, U, V, x, e, f, W, q int32
	var j, X, y, r, Y, z, Z, aa, k, ab, ac, A, ad, B, ae, af int32
	var g, l, ag, ah, ai, s, t, u, aj, ak, al, am, an, ao, h, ap int32
	var aq, ar int32
	n = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	b = l0
	o = l1
	p = l2
	v = n
	w = n
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	i = n
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	e = v
	f = w
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	j = e
j:
	X = m.G1
	if j != 0 {
		goto k
	}
	y = 1
l:
	r = 0
	Y = m.G1
	if base.B2i32(Y == r)|base.B2i32(i == r) != 0 {
		goto m
	}
	z = r
n:
	if z != 0 {
		goto o
	}
p:
	aa = m.G1
	if aa != 0 {
		goto q
	}
	k = f + 15
r:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	B = b
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	g = B
	l = k
a:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	ai = m.G1
	if ai == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = H
	o = L
	p = I
	v = J
	w = K
	goto d
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = u
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 20
	m.StepsLeft = c
	return 0
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	i = T
	goto f
g:
	V = m.G0
	x = V - 16
	m.G0 = x
	e = base.B2i32(b == 0)
	f = x
	goto h
i:
	if e != 0 {
		g = b
		l = e
		goto a
	}
	if b&3 != 0 {
		g = b
		l = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q&2048 != 0 {
		g = b
		l = q
		goto a
	}
	j = base.B2i32(q&16415 != 16389)
	goto j
k:
	y = X
	goto l
m:
	z = y
	goto n
o:
	m.StepsLeft = c - 1
	Fn9582(m, b)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		s = b
		t = j
		u = 0
		goto b
	}
	goto p
q:
	k = j
	goto r
s:
	m.StepsLeft = c - 1
	ac = Fn10728(m, b, o, p, k)
	a = m.M
	c = m.StepsLeft
	A = 1
	ad = m.G1
	if ad == A {
		s = b
		t = k
		u = A
		goto b
	}
	B = ac
	goto t
u:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	m.G0 = f + 16
	m.StepsLeft = c
	return af
v:
	m.StepsLeft = c - 1
	Fn5227(m, g)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		s = g
		t = l
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10959(m *base.Module) {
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
	aB = *(*int32)(unsafe.Add(a, _consts[41]))
	aC = *(*int32)(unsafe.Add(a, _consts[42]))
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
	L = *(*int32)(unsafe.Add(a, _consts[42]))
	N = *(*int32)(unsafe.Add(a, _consts[41]))
	if N != 0 {
		i = N
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn11158(m)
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
	V = *(*int32)(unsafe.Add(a, _consts[41]))
	if V != 0 {
		s = V
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn11158(m)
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
	Fn11502(m, t, k, u, u, h)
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
	bm = *(*int32)(unsafe.Add(a, _consts[41]))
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
	c = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn10117(m, c, ai)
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
	Fn10099(m, c+40)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn10961(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bh = *(*int32)(unsafe.Add(a, _consts[41]))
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
	bk = Fn10078(m, e)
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
	Fn5653(m, r, d)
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
func Fn11025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn10962(m, i, j, k, t)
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
	ad = Fn11023(m, 2, c, k)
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
func Fn11104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ad = Fn8111(m, f, l, y, -1)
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
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	s = g + 8
	t = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn11106(m, 5067, s, r, t)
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
func Fn11107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	ad = Fn8111(m, f, k, y, -1)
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
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	r = g + 8
	s = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn11106(m, 5067, r, q, s)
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
func Fn11111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ad = Fn8111(m, f, l, y, -1)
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
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	s = g + 8
	t = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn11106(m, 5068, s, r, t)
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
func Fn11335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn10857(m, i, E)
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
func Fn11377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11628(m *base.Module, l0 int32, l1 int32) {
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
	ao = Fn5822(m, j)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[50]))
	y = aJ
	goto A
B:
	J = 1
	m.StepsLeft = c - 1
	aL = Fn12700(m, 25393973, 33, J, y)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == J {
		goto F
	}
	goto C
D:
	m.StepsLeft = c - 1
	Fn12547(m)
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
func Fn11753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11630(m, g, 20, 4)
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
func Fn11756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11630(m, g, 20, 4)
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
func Fn11773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11630(m, g, 20, 4)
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
func Fn11783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11630(m, g, 20, 4)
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
func Fn11791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11630(m, g, 20, 4)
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
func Fn11794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) int32 {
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
	T = Fn11630(m, g, 24, 8)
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
func Fn11802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11630(m, g, 20, 4)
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
func Fn11808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11630(m, g, 20, 4)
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
func Fn11818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11630(m, g, 20, 4)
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
func Fn11847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11630(m, g, 20, 4)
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
func Fn11863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11630(m, g, 20, 4)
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
	X = 128
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11630(m, g, 20, 4)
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
func Fn11965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11966(m, p, q, i, n, j, k)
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
func Fn11968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11969(m, p, q, i, n, j, k)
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
func Fn12053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11702(m, A, B, u, v, 187, d)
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
	Fn11650(m, l, h)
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
	Fn11645(m, l, h)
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
func Fn12085(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25260243
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(f))) = 25303377
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn12694(m, 28479568, 25402852, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	bv = Fn11630(m, o, 16, 4)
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
func Fn12087(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25261015
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(f))) = 25303467
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn12694(m, 28479568, 25402852, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	bv = Fn11630(m, o, 16, 4)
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
func Fn12100(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25260994
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(f))) = 25320423
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn12694(m, 28479568, 25402852, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	bv = Fn11630(m, o, 16, 4)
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
func Fn12108(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25260189
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(f))) = 25316792
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn12694(m, 28479568, 25402852, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	bv = Fn11630(m, o, 16, 4)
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
func Fn12109(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25260121
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(f))) = 25314265
	u = f
	goto A
B:
	m.StepsLeft = b - 1
	aO = Fn12694(m, 28479568, 25402852, u)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	bu = Fn11630(m, p, 16, 4)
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
func Fn12111(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25259634
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(f))) = 25304183
	u = f
	goto A
B:
	m.StepsLeft = b - 1
	aO = Fn12694(m, 28479568, 25402852, u)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	bu = Fn11630(m, p, 16, 4)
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
func Fn12113(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25260274
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(f))) = 25319349
	u = f
	goto A
B:
	m.StepsLeft = b - 1
	aO = Fn12694(m, 28479568, 25402852, u)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	bu = Fn11630(m, p, 16, 4)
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
func Fn12114(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25260315
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(f))) = 25320052
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn12694(m, 28479568, 25402852, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn12547(m)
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
	bv = Fn11630(m, o, 16, 4)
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
func Fn12225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aS = Fn11630(m, q, 28, 4)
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
func Fn12366(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, L, N, O, P, q, Q, R, S, z, r, c, T, U, V int32
	var W, X, Y, Z, d, aa, ab, e, ac, A, ad, ae, n, af, ag, B int32
	var ah, f, ai, aj, g, ak, C, al, am, an, s, ao, o, ap, D, aq int32
	var ar, as, at, au, t, av, aw, ax, p, u, E, ay, az, aA, aB, aC int32
	var aD, aE, F, aF, aG, v, aH, G, H, aI, aJ, I, aK, aL, aM, aN int32
	var aO, aP, aQ, w, aR, aS, aT, J, aU, x, aV, aW, h, i, j, k int32
	var aX, aY, aZ, a0, a1, a2, y, a3, a4, a5 int32
	l = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	z = l
	r = l
	c = l
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	d = l
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	e = z
i:
	ac = m.G1
	A = 0
	if base.B2i32(ac == A)|base.B2i32(d == A) != 0 {
		goto j
	}
	n = r
k:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 1) != 0 {
		goto l
	}
	f = n
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	g = e
o:
	ak = m.G1
	if g != 0 {
		goto p
	}
	C = 1
q:
	if C != 0 {
		goto r
	}
	o = g
s:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
	x = c
u:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(d == 4) != 0 {
		goto v
	}
b:
	m.StepsLeft = b
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	z = Q
	r = S
	c = R
	goto e
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = k
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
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
	d = Z
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, _consts[74]))
	e = ab
	goto i
j:
	m.StepsLeft = b - 1
	ad = Fn10011(m, 25169801, 4)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		h = e
		i = r
		j = c
		k = 0
		goto a
	}
	n = ad
	goto k
l:
	m.StepsLeft = b - 1
	ag = Fn4443(m, e, n)
	a = m.M
	b = m.StepsLeft
	B = 1
	ah = m.G1
	if ah == B {
		h = e
		i = n
		j = c
		k = B
		goto a
	}
	f = ag
	goto m
n:
	aj = *(*int32)(unsafe.Add(a, _consts[75]))
	g = aj
	goto o
p:
	C = ak
	goto q
r:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	s = g
x:
	ao = m.G1
	if ao == 0 {
		goto y
	}
z:
	o = s
	goto s
w:
	m.StepsLeft = b - 1
	am = Fn10011(m, 25237530, 5)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		h = g
		i = f
		j = c
		k = 2
		goto a
	}
	s = am
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[75])) = s
	goto z
t:
	D = 0
	aq = m.G1
	if aq == 2 {
		goto A
	}
	p = 25237477
	u = 10
	E = D
B:
	ay = m.G1
	if ay == 2 {
		goto C
	}
	F = D
D:
	aF = m.G1
	if aF == 0 {
		goto E
	}
	v = E
F:
	aH = m.G1
	G = 0
	if base.B2i32(aH == G)|base.B2i32(F == G) != 0 {
		goto G
	}
	I = p
H:
	aK = m.G1
	if aK == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aU = m.G1
	if aU == 1 {
		h = o
		i = f
		j = c
		k = 3
		goto a
	}
	x = J
	goto u
A:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 12
	au = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+8))
	p = av
	u = aw
	E = ax
	goto B
J:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = H
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
	J = 0
	goto c
C:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	F = aE
	goto D
E:
	aG = *(*int32)(unsafe.Add(a, _consts[38]))
	v = aG
	goto F
G:
	H = 0
	m.StepsLeft = b - 1
	aI = Fn9569(m, v, p, u, H)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto J
	}
	I = aI
	goto H
I:
	J = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn10757(m, f, o, x)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		h = o
		i = f
		j = x
		k = 4
		goto a
	}
	goto b
	goto b
}
func Fn12632(m *base.Module, l0 float64, l1 float64) float64 {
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
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[76])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[77])))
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
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[76])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[77])))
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
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[78])))
	z = V
	goto e
l:
	if l != 2146435072 {
		goto I
	}
	S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[79])))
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
