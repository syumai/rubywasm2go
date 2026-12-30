package p142

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p132"
	"math"
	"unsafe"
)

func Fn44(m *base.Module, l0 int32, l1 int32) int64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var A, B, C, D, E, F, G, H, I, J, K, bi, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var t, v, ag, ah, ai, aj, ak int64
	var bj, b, g, k, c, o, p, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, h, s, aE, i, l, d int32
	var q, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, bk, bl, bm, j, n, e, r, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bn, bo, bp, bq int32
	var br, u, x, y, bs, bf, bg, w, bt, z, bu, bh int32
	A = 0
	bj = m.G0
	b = bj - 32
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
	bi = int64(uint64(K) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(bi)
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
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = br
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	x = u
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(y) < uint32(x) {
		goto u
	}
	if uint32(x) < uint32(y) {
		goto g
	}
e:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if bs != 0 {
		goto v
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(bf)
	m.StepsLeft = f - 1
	bg = Fn9659(m, bf, 5, 18683968)
	a = m.M
	f = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = bg
	t = base.I64_extend_i32_s(bg)
w:
	if t != 0 {
		goto x
	}
	ak = A
y:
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
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = bq + 4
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
	bn = int32(*(*int8)(unsafe.Add(a, uint32(e)+9)))
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(bn)<<63 | af
a:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = bo + bp
	goto f
q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = bm + 8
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
	bk = int32(*(*int8)(unsafe.Add(a, uint32(d)+9)))
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bk)<<63 | V
b:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = bl
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	goto e
v:
	t = 0
	goto w
x:
	m.StepsLeft = f - 1
	w = Fn9848(m, 128)
	a = m.M
	f = m.StepsLeft
	bt = 8
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bt)
	if 128 <= uint64(t) {
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(t)
	aj = 2
A:
	ak = aj | base.I64_extend_i32_u(w)<<32
	goto y
z:
	z = w + 1
	v = t
	ag = 2
B:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bu = base.I32_wrap_i64(v) | 128
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bu)
	bh = z + 1
	ah = ag + 1
	ai = int64(uint64(v) >> 7)
	if 16383 < uint64(v) {
		z = bh
		v = ai
		ag = ah
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(ai)
	aj = ah
	goto A
}
func Fn56(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, Z, aa, ab, ac, ad, G, ae, af, d, H, ag, ah, ai, aj, ak int32
	var al, am, f, an, ao, k, ap, I, aq, ar, p, as, l, at, q, r int32
	var au, av, J, aw, n, ax, K, ay, s, t, az, aA, aB, u, aC, g int32
	var aD, L, aE, aF, o, aG, v, aH, aI, aJ, aK, aL, w, aM, aN, aO int32
	var c, N, x, aP, aQ, aR, aS, aT, aU, aV, y, aW, aX, O, P, aY int32
	var z, A, aZ, Q, B, a0, a1, e, a2, C, a3, a4, a5, a6, R, a7 int32
	var S, T, a8, U, V, W, a9, ba, bb, bc, bd, be, D, bf, bg, bh int32
	var E, bi, X, bj, h, i, j, bk, bl, bm, bn, bo, bp, Y, bq, br int32
	var bs int32
	F = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	d = l0
	H = F
h:
	ag = m.G1
	if ag == 2 {
		goto i
	}
	f = F
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	k = H
l:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(f == I) != 0 {
		goto m
	}
	p = k
n:
	as = m.G1
	if as != 0 {
		goto o
	}
	l = base.B2i32(p == 0)
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	r = l
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	n = r
t:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	K = n
v:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	t = K
x:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	u = t
z:
	aC = m.G1
	if aC == 0 {
		goto A
	}
B:
	g = u
b:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	o = d
D:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	X = o
F:
	bj = m.G1
	if bj == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = ae
	H = af
	goto h
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = j
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = h
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = i
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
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
	f = am
	goto j
k:
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	k = ao
	goto l
m:
	m.StepsLeft = b - 1
	aq = Fn6075(m, d, k)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		h = d
		i = k
		j = 0
		goto a
	}
	p = aq
	goto n
o:
	l = p
	goto p
q:
	if l != 0 {
		K = l
		goto v
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if q != 0 {
		g = q
		goto b
	}
	r = q
	goto r
s:
	m.StepsLeft = b - 1
	av = Fn7939(m, 16799992, 6)
	a = m.M
	b = m.StepsLeft
	J = 1
	aw = m.G1
	if aw == J {
		h = d
		i = r
		j = J
		goto a
	}
	n = av
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[4])) = n
	g = n
	goto b
w:
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if s != 0 {
		g = s
		goto b
	}
	t = s
	goto x
y:
	m.StepsLeft = b - 1
	aA = Fn7939(m, 16884674, 12)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		h = d
		i = t
		j = 2
		goto a
	}
	u = aA
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[3])) = u
	goto B
C:
	L = 0
	m.StepsLeft = b - 1
	aE = Fn8625(m, d, g, L, L)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		h = d
		i = g
		j = 3
		goto a
	}
	o = aE
	goto D
E:
	v = 0
	aH = m.G1
	if aH == 2 {
		goto H
	}
	c = o
	N = v
	x = v
I:
	aP = m.G1
	if aP == 2 {
		goto J
	}
	y = v
K:
	aW = m.G1
	if aW == 0 {
		goto L
	}
	A = N
M:
	aZ = m.G1
	Q = 0
	if base.B2i32(aZ == Q)|base.B2i32(y == Q) != 0 {
		goto N
	}
	e = A
O:
	a2 = m.G1
	if a2 != 0 {
		goto P
	}
	C = base.B2i32(e == 0)
Q:
	a3 = m.G1
	if a3 == 0 {
		goto R
	}
S:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(y == 1) != 0 {
		goto T
	}
	S = e
U:
	T = S
V:
	a8 = m.G1
	if a8 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = m.G1
	if bi == 1 {
		h = o
		i = g
		j = 4
		goto a
	}
	X = E
	goto F
H:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = aM
	N = aO
	x = aN
	goto I
e:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = W
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = V
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
	E = 0
	goto c
J:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	y = aV
	goto K
L:
	aX = base.B2i32(c == 0)
	if c == 0 {
		z = aX
		goto d
	}
	O = c & 3
	if O != 0 {
		z = O
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = base.B2i32(P&31 != 5)
	if P&31 != 5 {
		z = aY
		goto d
	}
	E = c
	goto c
d:
	A = z
	goto M
N:
	B = 0
	m.StepsLeft = b - 1
	a0 = Fn8625(m, c, 3473, B, B)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		U = A
		V = x
		W = B
		goto e
	}
	e = a0
	goto O
P:
	C = x
	goto Q
R:
	if C != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4&31 == 5 {
		T = e
		goto V
	}
f:
	goto S
T:
	m.StepsLeft = b - 1
	a6 = Fn6072(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	a7 = m.G1
	if a7 == R {
		U = e
		V = C
		W = R
		goto e
	}
	S = a6
	goto U
W:
	E = T
	goto c
G:
	m.StepsLeft = b
	return X
}
func Fn113(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, d, s, i int32
	var G, H, t, al, am, an, ao, ap, aq, ar, u, as, at, v, I, j int32
	var k, f, au, l, av, J, K, aw, ax, ay, az, aA, n, aB, aC, aD int32
	var aE, o, w, x, y, aF, aG, aH, aI, aJ, aK, aL, aM, L, N, aN int32
	var aO, O, aP, aQ, aR, aS, aT, aU, aV, p, aW, aX, aY, P, aZ, z int32
	var a0, A, a1, B, Q, a2, g, C, D, a3, a4, E, q, a5, a6, R int32
	var a7, F, a8, a9, S, r, T, ba, bb, bc, U, V, W, X, Y, Z int32
	var bd, be, bf, bg, bh, bi, e, bj, bk, bl int32
	h = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	d = l0
	s = l1
	i = l2
	G = h
	H = h
	t = h
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	u = h
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	j = s
	k = G
	f = H
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	l = i
j:
	av = m.G1
	J = 0
	if base.B2i32(av == J)|base.B2i32(u == J) != 0 {
		goto k
	}
	z = l
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
n:
	A = z
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	g = j
	C = k
	D = t
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	E = d
	q = C
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
	F = g
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
	S = q
w:
	r = F
	T = S
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = af
	s = ak
	i = ag
	G = ah
	H = ai
	t = aj
	goto d
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Z
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Y
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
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
	u = ar
	goto f
g:
	at = m.G0
	v = at - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	j = I
	k = base.B2i32(I == 0)
	f = v
	goto h
i:
	if k != 0 {
		A = i
		goto o
	}
	l = f + 12
	goto j
k:
	K = 2
	aw = m.G1
	if aw == K {
		goto A
	}
	o = j
	w = 1
	x = l
	y = K
B:
	aF = m.G1
	aG = m.G1
	if aG == 2 {
		goto C
	}
	L = 0
D:
	if base.B2i32(aF == 0)|base.B2i32(L == 0) != 0 {
		goto E
	}
	O = o
F:
	aP = m.G1
	if aP == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		U = d
		V = j
		W = l
		X = k
		Y = t
		Z = 0
		goto a
	}
	z = P
	goto l
A:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aB
	w = aC
	x = aD
	y = aE
	goto B
H:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = N
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	P = 0
	goto b
C:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	L = aM
	goto D
E:
	N = 0
	m.StepsLeft = b - 1
	aN = Fn6421(m, o, w, x, y, N)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto H
	}
	O = aN
	goto F
G:
	P = O
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	goto n
p:
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g = B
	C = Q
	D = base.B2i32(uint32(Q) < uint32(a2))
	goto q
r:
	if D != 0 {
		r = g
		T = C
		goto x
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	E = d + 20
	q = a4
	goto s
t:
	m.StepsLeft = b - 1
	a6 = Fn110(m, g, q, E)
	a = m.M
	b = m.StepsLeft
	R = 1
	a7 = m.G1
	if a7 == R {
		U = E
		V = g
		W = A
		X = q
		Y = D
		Z = R
		goto a
	}
	F = a6
	goto u
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	S = a9
	goto w
y:
	bb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(bb+T<<2))) = A
	bc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bc + 1
	m.G0 = f + 16
	goto z
}
func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, an, ao, ap, aq, ar, o, as, at, au, av, c, d, Q, G, aw int32
	var ax, ay, az, aA, aB, aC, h, aD, p, aE, aF, aG, R, H, S, aH int32
	var aI, q, T, f, aJ, aK, U, I, aL, aM, aN, aO, aP, V, aQ, aR int32
	var g, W, aS, aT, aU, aV, aW, aX, aY, J, aZ, X, r, Y, a0, s int32
	var a1, Z, a2, a3, K, a4, i, aa, a5, a6, L, a7, a8, ab, a9, ac int32
	var ba, ad, ae, af, bb, bc, bd, be, bf, bg, ag, bh, bi, bj, N, bk int32
	var t, bl, ah, j, e, bm, ai, aj, u, k, l, bn, ak, bo, bp, al int32
	var bq, am, v, br, bs, bt, O, bu, n, w, x, y, bv, P, bw, bx int32
	var z, A, B, C, D, by, bz, bA, bB, bC, bD, E, bE, bF, bG int32
	F = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	d = l1
	Q = l2
	G = F
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	h = F
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	p = base.B2i32(c <= 0)
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	q = p
	T = F
	f = G
m:
	aJ = m.G1
	if T&base.B2i32(aJ == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aK = m.G1
	U = 0
	if base.B2i32(aK == U)|base.B2i32(h == U) != 0 {
		goto n
	}
	t = q
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	j = c
	e = t
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	u = j
	k = d
	l = f
r:
	bn = m.G1
	if l != 0 {
		goto s
	}
	ak = 1
t:
	if ak != 0 {
		goto u
	}
	v = u
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	O = v
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	n = O
	w = k
	x = e
	y = l
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	bx = m.G1
	if bx == 0 {
		goto B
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
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = as
	d = at
	Q = au
	G = av
	goto g
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = D
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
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
	p = Q
	goto k
l:
	if p != 0 {
		n = c
		w = d
		x = p
		y = G
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aG = m.G0
	R = 16
	H = aG - R
	m.G0 = H
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8587(m, aH)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + R
	q = 2
	T = base.B2i32(aI == 0)
	f = aF
	goto m
n:
	I = 0
	aL = m.G1
	if aL == 2 {
		goto C
	}
	g = f
	W = I
D:
	aS = m.G1
	if aS == 2 {
		goto E
	}
	J = I
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
	r = W
	Y = I
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	s = r
J:
	a1 = m.G1
	Z = 0
	if base.B2i32(a1 == Z)|base.B2i32(J == Z) != 0 {
		goto K
	}
	K = g
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	i = K
	aa = s
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
	L = aa
P:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(J == 1) != 0 {
		goto Q
	}
	ac = i
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bk = m.G1
	if bk == 1 {
		z = c
		A = d
		B = q
		C = f
		D = 0
		goto a
	}
	t = N
	goto o
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g = aQ
	W = aR
	goto D
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = af
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	N = 0
	goto c
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	J = aY
	goto F
G:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	r = X
	Y = X & 32768
	goto H
I:
	if Y != 0 {
		i = g
		aa = r
		goto N
	}
	s = int32(uint32(r)>>16) & 15
	goto J
K:
	m.StepsLeft = b - 1
	a2 = Fn4745(m, g, s)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ad = g
		ae = s
		af = 0
		goto e
	}
	K = a2
	goto L
M:
	N = K
	goto c
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	L = a6
	goto P
Q:
	m.StepsLeft = b - 1
	a8 = Fn4745(m, i, L)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a9 = m.G1
	if a9 == ab {
		ad = i
		ae = L
		af = ab
		goto e
	}
	ac = a8
	goto R
S:
	N = ac
	goto c
p:
	ah = c - 1
	if ah != 0 {
		j = ah
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
q:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = 2
	u = aj
	k = ai
	l = base.B2i32(ai == aj)
	goto r
s:
	ak = bn
	goto t
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto T
	}
	am = u
U:
	v = am
	goto v
T:
	m.StepsLeft = b - 1
	bp = Fn358(m, k, e)
	a = m.M
	b = m.StepsLeft
	al = 1
	bq = m.G1
	if bq == al {
		z = u
		A = k
		B = e
		C = l
		D = al
		goto a
	}
	am = bp
	goto U
w:
	m.StepsLeft = b - 1
	bs = Fn436(m, v)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		z = v
		A = k
		B = e
		C = l
		D = 2
		goto a
	}
	O = bs
	goto x
y:
	m.StepsLeft = b
	return O
z:
	P = 1
	m.StepsLeft = b - 1
	Fn8601(m, n, P, P)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == P {
		z = n
		A = w
		B = x
		C = y
		D = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, an, ao, ap, aq, ar, o, as, at, au, av, c, d, Q, G, aw int32
	var ax, ay, az, aA, aB, aC, h, aD, p, aE, aF, aG, R, H, S, aH int32
	var aI, q, T, f, aJ, aK, U, I, aL, aM, aN, aO, aP, V, aQ, aR int32
	var g, W, aS, aT, aU, aV, aW, aX, aY, J, aZ, X, r, Y, a0, s int32
	var a1, Z, a2, a3, K, a4, i, aa, a5, a6, L, a7, a8, ab, a9, ac int32
	var ba, ad, ae, af, bb, bc, bd, be, bf, bg, ag, bh, bi, bj, N, bk int32
	var t, bl, ah, j, e, bm, ai, aj, u, k, l, bn, ak, bo, bp, al int32
	var bq, am, v, br, bs, bt, O, bu, n, w, x, y, bv, P, bw, bx int32
	var z, A, B, C, D, by, bz, bA, bB, bC, bD, E, bE, bF, bG int32
	F = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	d = l1
	Q = l2
	G = F
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	h = F
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	p = base.B2i32(c <= 0)
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	q = p
	T = F
	f = G
m:
	aJ = m.G1
	if T&base.B2i32(aJ == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aK = m.G1
	U = 0
	if base.B2i32(aK == U)|base.B2i32(h == U) != 0 {
		goto n
	}
	t = q
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	j = c
	e = t
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	u = j
	k = d
	l = f
r:
	bn = m.G1
	if l != 0 {
		goto s
	}
	ak = 1
t:
	if ak != 0 {
		goto u
	}
	v = u
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	O = v
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	n = O
	w = k
	x = e
	y = l
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	bx = m.G1
	if bx == 0 {
		goto B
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
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = as
	d = at
	Q = au
	G = av
	goto g
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = D
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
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
	p = Q
	goto k
l:
	if p != 0 {
		n = c
		w = d
		x = p
		y = G
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aG = m.G0
	R = 16
	H = aG - R
	m.G0 = H
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8587(m, aH)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + R
	q = 2
	T = base.B2i32(aI == 0)
	f = aF
	goto m
n:
	I = 0
	aL = m.G1
	if aL == 2 {
		goto C
	}
	g = f
	W = I
D:
	aS = m.G1
	if aS == 2 {
		goto E
	}
	J = I
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
	r = W
	Y = I
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	s = r
J:
	a1 = m.G1
	Z = 0
	if base.B2i32(a1 == Z)|base.B2i32(J == Z) != 0 {
		goto K
	}
	K = g
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	i = K
	aa = s
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
	L = aa
P:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(J == 1) != 0 {
		goto Q
	}
	ac = i
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bk = m.G1
	if bk == 1 {
		z = c
		A = d
		B = q
		C = f
		D = 0
		goto a
	}
	t = N
	goto o
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g = aQ
	W = aR
	goto D
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = af
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	N = 0
	goto c
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	J = aY
	goto F
G:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	r = X
	Y = X & 32768
	goto H
I:
	if Y != 0 {
		i = g
		aa = r
		goto N
	}
	s = int32(uint32(r)>>16) & 15
	goto J
K:
	m.StepsLeft = b - 1
	a2 = Fn4745(m, g, s)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ad = g
		ae = s
		af = 0
		goto e
	}
	K = a2
	goto L
M:
	N = K
	goto c
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	L = a6
	goto P
Q:
	m.StepsLeft = b - 1
	a8 = Fn4745(m, i, L)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a9 = m.G1
	if a9 == ab {
		ad = i
		ae = L
		af = ab
		goto e
	}
	ac = a8
	goto R
S:
	N = ac
	goto c
p:
	ah = c - 1
	if ah != 0 {
		j = ah
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
q:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = 2
	u = aj
	k = ai
	l = base.B2i32(ai == aj)
	goto r
s:
	ak = bn
	goto t
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto T
	}
	am = u
U:
	v = am
	goto v
T:
	m.StepsLeft = b - 1
	bp = Fn358(m, k, e)
	a = m.M
	b = m.StepsLeft
	al = 1
	bq = m.G1
	if bq == al {
		z = u
		A = k
		B = e
		C = l
		D = al
		goto a
	}
	am = bp
	goto U
w:
	m.StepsLeft = b - 1
	bs = Fn439(m, v)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		z = v
		A = k
		B = e
		C = l
		D = 2
		goto a
	}
	O = bs
	goto x
y:
	m.StepsLeft = b
	return O
z:
	P = 1
	m.StepsLeft = b - 1
	Fn8601(m, n, P, P)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == P {
		z = n
		A = w
		B = x
		C = y
		D = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, an, ao, ap, aq, ar, o, as, at, au, av, c, d, Q, G, aw int32
	var ax, ay, az, aA, aB, aC, h, aD, p, aE, aF, aG, R, H, S, aH int32
	var aI, q, T, f, aJ, aK, U, I, aL, aM, aN, aO, aP, V, aQ, aR int32
	var g, W, aS, aT, aU, aV, aW, aX, aY, J, aZ, X, r, Y, a0, s int32
	var a1, Z, a2, a3, K, a4, i, aa, a5, a6, L, a7, a8, ab, a9, ac int32
	var ba, ad, ae, af, bb, bc, bd, be, bf, bg, ag, bh, bi, bj, N, bk int32
	var t, bl, ah, j, e, bm, ai, aj, u, k, l, bn, ak, bo, bp, al int32
	var bq, am, v, br, bs, bt, O, bu, n, w, x, y, bv, P, bw, bx int32
	var z, A, B, C, D, by, bz, bA, bB, bC, bD, E, bE, bF, bG int32
	F = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	d = l1
	Q = l2
	G = F
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	h = F
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	p = base.B2i32(c <= 0)
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	q = p
	T = F
	f = G
m:
	aJ = m.G1
	if T&base.B2i32(aJ == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aK = m.G1
	U = 0
	if base.B2i32(aK == U)|base.B2i32(h == U) != 0 {
		goto n
	}
	t = q
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	j = c
	e = t
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	u = j
	k = d
	l = f
r:
	bn = m.G1
	if l != 0 {
		goto s
	}
	ak = 1
t:
	if ak != 0 {
		goto u
	}
	v = u
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	O = v
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	n = O
	w = k
	x = e
	y = l
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	bx = m.G1
	if bx == 0 {
		goto B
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
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = as
	d = at
	Q = au
	G = av
	goto g
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = D
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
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
	p = Q
	goto k
l:
	if p != 0 {
		n = c
		w = d
		x = p
		y = G
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aG = m.G0
	R = 16
	H = aG - R
	m.G0 = H
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8587(m, aH)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + R
	q = 2
	T = base.B2i32(aI == 0)
	f = aF
	goto m
n:
	I = 0
	aL = m.G1
	if aL == 2 {
		goto C
	}
	g = f
	W = I
D:
	aS = m.G1
	if aS == 2 {
		goto E
	}
	J = I
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
	r = W
	Y = I
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	s = r
J:
	a1 = m.G1
	Z = 0
	if base.B2i32(a1 == Z)|base.B2i32(J == Z) != 0 {
		goto K
	}
	K = g
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	i = K
	aa = s
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
	L = aa
P:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(J == 1) != 0 {
		goto Q
	}
	ac = i
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bk = m.G1
	if bk == 1 {
		z = c
		A = d
		B = q
		C = f
		D = 0
		goto a
	}
	t = N
	goto o
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g = aQ
	W = aR
	goto D
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = af
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	N = 0
	goto c
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	J = aY
	goto F
G:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	r = X
	Y = X & 32768
	goto H
I:
	if Y != 0 {
		i = g
		aa = r
		goto N
	}
	s = int32(uint32(r)>>16) & 15
	goto J
K:
	m.StepsLeft = b - 1
	a2 = Fn4745(m, g, s)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ad = g
		ae = s
		af = 0
		goto e
	}
	K = a2
	goto L
M:
	N = K
	goto c
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	L = a6
	goto P
Q:
	m.StepsLeft = b - 1
	a8 = Fn4745(m, i, L)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a9 = m.G1
	if a9 == ab {
		ad = i
		ae = L
		af = ab
		goto e
	}
	ac = a8
	goto R
S:
	N = ac
	goto c
p:
	ah = c - 1
	if ah != 0 {
		j = ah
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
q:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = 2
	u = aj
	k = ai
	l = base.B2i32(ai == aj)
	goto r
s:
	ak = bn
	goto t
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto T
	}
	am = u
U:
	v = am
	goto v
T:
	m.StepsLeft = b - 1
	bp = Fn358(m, k, e)
	a = m.M
	b = m.StepsLeft
	al = 1
	bq = m.G1
	if bq == al {
		z = u
		A = k
		B = e
		C = l
		D = al
		goto a
	}
	am = bp
	goto U
w:
	m.StepsLeft = b - 1
	bs = Fn440(m, v)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		z = v
		A = k
		B = e
		C = l
		D = 2
		goto a
	}
	O = bs
	goto x
y:
	m.StepsLeft = b
	return O
z:
	P = 1
	m.StepsLeft = b - 1
	Fn8601(m, n, P, P)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == P {
		z = n
		A = w
		B = x
		C = y
		D = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, an, ao, ap, aq, ar, o, as, at, au, av, c, d, Q, G, aw int32
	var ax, ay, az, aA, aB, aC, h, aD, p, aE, aF, aG, R, H, S, aH int32
	var aI, q, T, f, aJ, aK, U, I, aL, aM, aN, aO, aP, V, aQ, aR int32
	var g, W, aS, aT, aU, aV, aW, aX, aY, J, aZ, X, r, Y, a0, s int32
	var a1, Z, a2, a3, K, a4, i, aa, a5, a6, L, a7, a8, ab, a9, ac int32
	var ba, ad, ae, af, bb, bc, bd, be, bf, bg, ag, bh, bi, bj, N, bk int32
	var t, bl, ah, j, e, bm, ai, aj, u, k, l, bn, ak, bo, bp, al int32
	var bq, am, v, br, bs, bt, O, bu, n, w, x, y, bv, P, bw, bx int32
	var z, A, B, C, D, by, bz, bA, bB, bC, bD, E, bE, bF, bG int32
	F = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	d = l1
	Q = l2
	G = F
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	h = F
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	p = base.B2i32(c <= 0)
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	q = p
	T = F
	f = G
m:
	aJ = m.G1
	if T&base.B2i32(aJ == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aK = m.G1
	U = 0
	if base.B2i32(aK == U)|base.B2i32(h == U) != 0 {
		goto n
	}
	t = q
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	j = c
	e = t
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	u = j
	k = d
	l = f
r:
	bn = m.G1
	if l != 0 {
		goto s
	}
	ak = 1
t:
	if ak != 0 {
		goto u
	}
	v = u
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	O = v
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	n = O
	w = k
	x = e
	y = l
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	bx = m.G1
	if bx == 0 {
		goto B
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
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = as
	d = at
	Q = au
	G = av
	goto g
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = D
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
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
	p = Q
	goto k
l:
	if p != 0 {
		n = c
		w = d
		x = p
		y = G
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aG = m.G0
	R = 16
	H = aG - R
	m.G0 = H
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8587(m, aH)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + R
	q = 2
	T = base.B2i32(aI == 0)
	f = aF
	goto m
n:
	I = 0
	aL = m.G1
	if aL == 2 {
		goto C
	}
	g = f
	W = I
D:
	aS = m.G1
	if aS == 2 {
		goto E
	}
	J = I
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
	r = W
	Y = I
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	s = r
J:
	a1 = m.G1
	Z = 0
	if base.B2i32(a1 == Z)|base.B2i32(J == Z) != 0 {
		goto K
	}
	K = g
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	i = K
	aa = s
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
	L = aa
P:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(J == 1) != 0 {
		goto Q
	}
	ac = i
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bk = m.G1
	if bk == 1 {
		z = c
		A = d
		B = q
		C = f
		D = 0
		goto a
	}
	t = N
	goto o
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g = aQ
	W = aR
	goto D
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = af
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	N = 0
	goto c
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	J = aY
	goto F
G:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	r = X
	Y = X & 32768
	goto H
I:
	if Y != 0 {
		i = g
		aa = r
		goto N
	}
	s = int32(uint32(r)>>16) & 15
	goto J
K:
	m.StepsLeft = b - 1
	a2 = Fn4745(m, g, s)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ad = g
		ae = s
		af = 0
		goto e
	}
	K = a2
	goto L
M:
	N = K
	goto c
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	L = a6
	goto P
Q:
	m.StepsLeft = b - 1
	a8 = Fn4745(m, i, L)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a9 = m.G1
	if a9 == ab {
		ad = i
		ae = L
		af = ab
		goto e
	}
	ac = a8
	goto R
S:
	N = ac
	goto c
p:
	ah = c - 1
	if ah != 0 {
		j = ah
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
q:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = 2
	u = aj
	k = ai
	l = base.B2i32(ai == aj)
	goto r
s:
	ak = bn
	goto t
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto T
	}
	am = u
U:
	v = am
	goto v
T:
	m.StepsLeft = b - 1
	bp = Fn358(m, k, e)
	a = m.M
	b = m.StepsLeft
	al = 1
	bq = m.G1
	if bq == al {
		z = u
		A = k
		B = e
		C = l
		D = al
		goto a
	}
	am = bp
	goto U
w:
	m.StepsLeft = b - 1
	bs = Fn441(m, v)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		z = v
		A = k
		B = e
		C = l
		D = 2
		goto a
	}
	O = bs
	goto x
y:
	m.StepsLeft = b
	return O
z:
	P = 1
	m.StepsLeft = b - 1
	Fn8601(m, n, P, P)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == P {
		z = n
		A = w
		B = x
		C = y
		D = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, an, ao, ap, aq, ar, o, as, at, au, av, c, d, Q, G, aw int32
	var ax, ay, az, aA, aB, aC, h, aD, p, aE, aF, aG, R, H, S, aH int32
	var aI, q, T, f, aJ, aK, U, I, aL, aM, aN, aO, aP, V, aQ, aR int32
	var g, W, aS, aT, aU, aV, aW, aX, aY, J, aZ, X, r, Y, a0, s int32
	var a1, Z, a2, a3, K, a4, i, aa, a5, a6, L, a7, a8, ab, a9, ac int32
	var ba, ad, ae, af, bb, bc, bd, be, bf, bg, ag, bh, bi, bj, N, bk int32
	var t, bl, ah, j, e, bm, ai, aj, u, k, l, bn, ak, bo, bp, al int32
	var bq, am, v, br, bs, bt, O, bu, n, w, x, y, bv, P, bw, bx int32
	var z, A, B, C, D, by, bz, bA, bB, bC, bD, E, bE, bF, bG int32
	F = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	d = l1
	Q = l2
	G = F
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	h = F
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	p = base.B2i32(c <= 0)
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	q = p
	T = F
	f = G
m:
	aJ = m.G1
	if T&base.B2i32(aJ == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aK = m.G1
	U = 0
	if base.B2i32(aK == U)|base.B2i32(h == U) != 0 {
		goto n
	}
	t = q
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	j = c
	e = t
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	u = j
	k = d
	l = f
r:
	bn = m.G1
	if l != 0 {
		goto s
	}
	ak = 1
t:
	if ak != 0 {
		goto u
	}
	v = u
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	O = v
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	n = O
	w = k
	x = e
	y = l
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	bx = m.G1
	if bx == 0 {
		goto B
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
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = as
	d = at
	Q = au
	G = av
	goto g
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = D
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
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
	p = Q
	goto k
l:
	if p != 0 {
		n = c
		w = d
		x = p
		y = G
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aG = m.G0
	R = 16
	H = aG - R
	m.G0 = H
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8587(m, aH)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + R
	q = 2
	T = base.B2i32(aI == 0)
	f = aF
	goto m
n:
	I = 0
	aL = m.G1
	if aL == 2 {
		goto C
	}
	g = f
	W = I
D:
	aS = m.G1
	if aS == 2 {
		goto E
	}
	J = I
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
	r = W
	Y = I
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	s = r
J:
	a1 = m.G1
	Z = 0
	if base.B2i32(a1 == Z)|base.B2i32(J == Z) != 0 {
		goto K
	}
	K = g
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	i = K
	aa = s
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
	L = aa
P:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(J == 1) != 0 {
		goto Q
	}
	ac = i
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bk = m.G1
	if bk == 1 {
		z = c
		A = d
		B = q
		C = f
		D = 0
		goto a
	}
	t = N
	goto o
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g = aQ
	W = aR
	goto D
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = af
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	N = 0
	goto c
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	J = aY
	goto F
G:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	r = X
	Y = X & 32768
	goto H
I:
	if Y != 0 {
		i = g
		aa = r
		goto N
	}
	s = int32(uint32(r)>>16) & 15
	goto J
K:
	m.StepsLeft = b - 1
	a2 = Fn4745(m, g, s)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ad = g
		ae = s
		af = 0
		goto e
	}
	K = a2
	goto L
M:
	N = K
	goto c
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	L = a6
	goto P
Q:
	m.StepsLeft = b - 1
	a8 = Fn4745(m, i, L)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a9 = m.G1
	if a9 == ab {
		ad = i
		ae = L
		af = ab
		goto e
	}
	ac = a8
	goto R
S:
	N = ac
	goto c
p:
	ah = c - 1
	if ah != 0 {
		j = ah
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
q:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = 2
	u = aj
	k = ai
	l = base.B2i32(ai == aj)
	goto r
s:
	ak = bn
	goto t
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto T
	}
	am = u
U:
	v = am
	goto v
T:
	m.StepsLeft = b - 1
	bp = Fn358(m, k, e)
	a = m.M
	b = m.StepsLeft
	al = 1
	bq = m.G1
	if bq == al {
		z = u
		A = k
		B = e
		C = l
		D = al
		goto a
	}
	am = bp
	goto U
w:
	m.StepsLeft = b - 1
	bs = Fn444(m, v)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		z = v
		A = k
		B = e
		C = l
		D = 2
		goto a
	}
	O = bs
	goto x
y:
	m.StepsLeft = b
	return O
z:
	P = 1
	m.StepsLeft = b - 1
	Fn8601(m, n, P, P)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == P {
		z = n
		A = w
		B = x
		C = y
		D = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, an, ao, ap, aq, ar, o, as, at, au, av, c, d, Q, G, aw int32
	var ax, ay, az, aA, aB, aC, h, aD, p, aE, aF, aG, R, H, S, aH int32
	var aI, q, T, f, aJ, aK, U, I, aL, aM, aN, aO, aP, V, aQ, aR int32
	var g, W, aS, aT, aU, aV, aW, aX, aY, J, aZ, X, r, Y, a0, s int32
	var a1, Z, a2, a3, K, a4, i, aa, a5, a6, L, a7, a8, ab, a9, ac int32
	var ba, ad, ae, af, bb, bc, bd, be, bf, bg, ag, bh, bi, bj, N, bk int32
	var t, bl, ah, j, e, bm, ai, aj, u, k, l, bn, ak, bo, bp, al int32
	var bq, am, v, br, bs, bt, O, bu, n, w, x, y, bv, P, bw, bx int32
	var z, A, B, C, D, by, bz, bA, bB, bC, bD, E, bE, bF, bG int32
	F = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	d = l1
	Q = l2
	G = F
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	h = F
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	p = base.B2i32(c <= 0)
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	q = p
	T = F
	f = G
m:
	aJ = m.G1
	if T&base.B2i32(aJ == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aK = m.G1
	U = 0
	if base.B2i32(aK == U)|base.B2i32(h == U) != 0 {
		goto n
	}
	t = q
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	j = c
	e = t
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	u = j
	k = d
	l = f
r:
	bn = m.G1
	if l != 0 {
		goto s
	}
	ak = 1
t:
	if ak != 0 {
		goto u
	}
	v = u
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	O = v
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	n = O
	w = k
	x = e
	y = l
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	bx = m.G1
	if bx == 0 {
		goto B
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
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = as
	d = at
	Q = au
	G = av
	goto g
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = D
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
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
	p = Q
	goto k
l:
	if p != 0 {
		n = c
		w = d
		x = p
		y = G
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aG = m.G0
	R = 16
	H = aG - R
	m.G0 = H
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8587(m, aH)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + R
	q = 2
	T = base.B2i32(aI == 0)
	f = aF
	goto m
n:
	I = 0
	aL = m.G1
	if aL == 2 {
		goto C
	}
	g = f
	W = I
D:
	aS = m.G1
	if aS == 2 {
		goto E
	}
	J = I
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
	r = W
	Y = I
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	s = r
J:
	a1 = m.G1
	Z = 0
	if base.B2i32(a1 == Z)|base.B2i32(J == Z) != 0 {
		goto K
	}
	K = g
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	i = K
	aa = s
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
	L = aa
P:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(J == 1) != 0 {
		goto Q
	}
	ac = i
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bk = m.G1
	if bk == 1 {
		z = c
		A = d
		B = q
		C = f
		D = 0
		goto a
	}
	t = N
	goto o
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g = aQ
	W = aR
	goto D
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = af
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	N = 0
	goto c
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	J = aY
	goto F
G:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	r = X
	Y = X & 32768
	goto H
I:
	if Y != 0 {
		i = g
		aa = r
		goto N
	}
	s = int32(uint32(r)>>16) & 15
	goto J
K:
	m.StepsLeft = b - 1
	a2 = Fn4745(m, g, s)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ad = g
		ae = s
		af = 0
		goto e
	}
	K = a2
	goto L
M:
	N = K
	goto c
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	L = a6
	goto P
Q:
	m.StepsLeft = b - 1
	a8 = Fn4745(m, i, L)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a9 = m.G1
	if a9 == ab {
		ad = i
		ae = L
		af = ab
		goto e
	}
	ac = a8
	goto R
S:
	N = ac
	goto c
p:
	ah = c - 1
	if ah != 0 {
		j = ah
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
q:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = 2
	u = aj
	k = ai
	l = base.B2i32(ai == aj)
	goto r
s:
	ak = bn
	goto t
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto T
	}
	am = u
U:
	v = am
	goto v
T:
	m.StepsLeft = b - 1
	bp = Fn358(m, k, e)
	a = m.M
	b = m.StepsLeft
	al = 1
	bq = m.G1
	if bq == al {
		z = u
		A = k
		B = e
		C = l
		D = al
		goto a
	}
	am = bp
	goto U
w:
	m.StepsLeft = b - 1
	bs = Fn445(m, v)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		z = v
		A = k
		B = e
		C = l
		D = 2
		goto a
	}
	O = bs
	goto x
y:
	m.StepsLeft = b
	return O
z:
	P = 1
	m.StepsLeft = b - 1
	Fn8601(m, n, P, P)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == P {
		z = n
		A = w
		B = x
		C = y
		D = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn266(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, J, K, L, N, p, O, P, Q, c, e, x, R, S, T int32
	var U, V, W, X, k, Y, d, Z, aa, y, z, A, f, g, ab, q int32
	var B, ac, C, ad, ae, af, D, ag, E, l, ah, ai, F, aj, h, ak int32
	var al, am, r, G, H, i, n, o, an, ao, ap, s, t, u, v, aq int32
	var ar, as, at, au, av, w, aw, ax, ay int32
	j = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	e = j
	x = j
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	k = j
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
	A = j
	f = e
	g = d
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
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
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	l = c
r:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	h = l
t:
	ak = m.G1
	if ak == 0 {
		goto u
	}
	i = h
	n = f
	o = g
a:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	ap = m.G1
	if ap == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = O
	e = Q
	x = P
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = v
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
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
	d = x
	goto h
i:
	if d != 0 {
		i = c
		n = e
		o = d
		goto a
	}
	if c&3 != 0 {
		i = c
		n = e
		o = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 != 12 {
		i = c
		n = e
		o = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = y & -2
	A = z
	f = y
	g = z
	goto j
k:
	q = A
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17201076 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if B != 0 {
		q = B
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17201076)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		s = c
		t = f
		u = g
		v = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = c + 20
	if f&1 != 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ag
A:
	l = E
	goto r
z:
	E = D
	goto A
s:
	m.StepsLeft = b - 1
	ai = Fn362(m, l)
	a = m.M
	b = m.StepsLeft
	F = 1
	aj = m.G1
	if aj == F {
		s = l
		t = f
		u = g
		v = F
		goto b
	}
	h = ai
	goto t
u:
	if h <= -2 {
		goto B
	}
	am = base.I32_rem_u_s(h+1, int32(7))
	r = am
C:
	G = 1
	if r != 0 {
		goto D
	}
	H = 15
E:
	m.StepsLeft = b
	return H
B:
	al = base.I32_rem_u_s(-2-h, int32(7))
	r = 6 - al
	goto C
D:
	H = r<<(uint(G)%32) | G
	goto E
v:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16871513)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		s = i
		t = n
		u = o
		v = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn291(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, E, F, G, H, I, p, J, K, L, c, d, w, N, O, P int32
	var Q, R, S, T, e, U, V, l, W, x, X, Y, q, Z, n, aa int32
	var ab, f, ac, y, ad, ae, z, af, r, ag, g, ah, A, ai, aj, o int32
	var ak, al, am, s, an, B, C, D, ao, ap, t, aq, ar, as, h, i int32
	var j, k, at, au, av, aw, ax, ay, u, az, aA, aB int32
	v = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	c = l0
	d = l1
	w = v
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	e = v
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	l = w
g:
	W = m.G1
	x = 0
	if base.B2i32(W == x)|base.B2i32(e == x) != 0 {
		goto h
	}
	q = l
i:
	Z = m.G1
	if Z != 0 {
		goto j
	}
	n = base.B2i32(q == 0)
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	f = n
m:
	ac = m.G1
	if f != 0 {
		goto n
	}
	y = 1
o:
	if y != 0 {
		goto p
	}
	g = f
q:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	o = d
s:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(e == 3) != 0 {
		goto t
	}
	s = c
u:
	an = m.G1
	if an == 0 {
		goto v
	}
	B = s
	C = o
	D = g
w:
	ao = m.G1
	if ao == 0 {
		goto x
	}
	t = B
y:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(e == 4) != 0 {
		goto z
	}
A:
	as = m.G1
	if as == 0 {
		goto B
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
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+8))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = J
	d = L
	w = K
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = k
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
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
	e = T
	goto e
f:
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	l = V
	goto g
h:
	m.StepsLeft = b - 1
	X = Fn6075(m, d, l)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		h = c
		i = d
		j = l
		k = 0
		goto a
	}
	q = X
	goto i
j:
	n = q
	goto k
l:
	if n != 0 {
		B = c
		C = d
		D = n
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	f = ab
	goto m
n:
	y = ac
	goto o
p:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	r = f
D:
	ag = m.G1
	if ag == 0 {
		goto E
	}
F:
	g = r
	goto q
C:
	m.StepsLeft = b - 1
	ae = Fn7939(m, 16938126, 2)
	a = m.M
	b = m.StepsLeft
	z = 1
	af = m.G1
	if af == z {
		h = c
		i = d
		j = f
		k = z
		goto a
	}
	r = ae
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[8])) = r
	goto F
r:
	A = 0
	m.StepsLeft = b - 1
	ai = Fn8625(m, d, g, A, A)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		h = c
		i = d
		j = g
		k = 2
		goto a
	}
	o = ai
	goto s
t:
	m.StepsLeft = b - 1
	al = Fn290(m, c, o)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		h = c
		i = o
		j = g
		k = 3
		goto a
	}
	s = al
	goto u
v:
	m.StepsLeft = b
	return s
x:
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	t = ap
	goto y
z:
	m.StepsLeft = b - 1
	Fn3993(m, t, 16908172, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		h = t
		i = C
		j = D
		k = 4
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn415(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ah, ai, aj, ak, al, n, am, an, ao, d, F, G, ap, aq, ar int32
	var as, at, au, av, h, aw, ax, H, ay, e, c, az, I, aA, J, K int32
	var aB, aC, aD, aE, aF, o, aG, aH, aI, i, p, L, aJ, aK, aL, aM int32
	var aN, aO, aP, N, aQ, aR, q, aS, O, aT, aU, P, aV, aW, aX, aY int32
	var aZ, a0, a1, r, a2, a3, a4, Q, a5, s, a6, f, a7, R, a8, a9 int32
	var ba, t, S, T, U, V, W, X, u, v, bb, Y, bc, bd, be, bf int32
	var bg, j, bh, bi, bj, bk, w, x, g, Z, bl, bm, bn, bo, bp, bq int32
	var br, aa, bs, bt, y, z, bu, ab, bv, bw, ac, bx, by, bz, bA, bB int32
	var bC, bD, k, bE, bF, bG, ad, bH, ae, A, bI, af, bJ, bK, ag, B int32
	var C, D, bL, bM, bN, bO, bP, bQ, E, bR, bS, bT int32
	l = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	d = l0
	F = l
	G = l
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	h = l
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	e = F
	c = G
i:
	az = m.G1
	if e != 0 {
		goto j
	}
	I = 1
k:
	if I != 0 {
		goto l
	}
	f = d
m:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	u = f
	v = e
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	ae = u
s:
	A = ae
t:
	bI = m.G1
	if bI == 0 {
		goto u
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
	n = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = am
	F = ao
	G = an
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = D
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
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
	h = av
	goto g
h:
	ax = m.G0
	H = ax - 16
	m.G0 = H
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = ay & 128
	c = H
	goto i
j:
	I = az
	goto k
l:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(h == J) != 0 {
		goto v
	}
	s = d
w:
	a6 = m.G1
	if a6 == 0 {
		A = s
		goto t
	}
	f = s
	goto m
v:
	K = 0
	aB = m.G1
	if aB == 2 {
		goto x
	}
	i = 16951178
	p = 6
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
	q = L
C:
	aS = m.G1
	O = 0
	if base.B2i32(aS == O)|base.B2i32(N == O) != 0 {
		goto D
	}
	P = i
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = m.G1
	if a5 == 1 {
		B = d
		C = e
		D = 0
		goto a
	}
	s = Q
	goto w
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	i = aG
	p = aH
	L = aI
	goto y
G:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	Q = 0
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
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	q = aR
	goto C
D:
	m.StepsLeft = b - 1
	aT = Fn7552(m, q, i, p, 2)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto G
	}
	P = aT
	goto E
F:
	Q = P
	goto b
n:
	m.StepsLeft = b - 1
	Fn371(m, f)
	a = m.M
	b = m.StepsLeft
	R = 1
	a8 = m.G1
	if a8 == R {
		B = f
		C = e
		D = R
		goto a
	}
	goto o
p:
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if t < 0 {
		goto H
	}
	S = 43
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	T = t >> 31
	U = T ^ t - T
	V = 3600
	W = base.I32_div_u_s(U, V)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	X = base.I32_div_u_s((U-W*V)&65535, int32(60))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	u = X
	v = ba
	goto q
H:
	S = 45
	goto I
r:
	Y = 0
	bc = m.G1
	if bc == 2 {
		goto J
	}
	w = v
	x = 16904121
	g = c
	Z = Y
K:
	bl = m.G1
	if bl == 2 {
		goto L
	}
	aa = Y
M:
	bs = m.G1
	if bs == 0 {
		goto N
	}
	z = Z
O:
	bu = m.G1
	ab = 0
	if base.B2i32(bu == ab)|base.B2i32(aa == ab) != 0 {
		goto P
	}
	ac = g
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		B = u
		C = v
		D = 2
		goto a
	}
	ae = ad
	goto s
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 16
	bg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = bh
	x = bi
	g = bj
	Z = bk
	goto K
S:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	ad = 0
	goto c
L:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aa = br
	goto M
N:
	bt = m.G0
	y = bt - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	z = y
	goto O
P:
	m.StepsLeft = b - 1
	bv = Fn7439(m, w, x, g)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto S
	}
	ac = bv
	goto Q
R:
	m.G0 = z + 16
	ad = ac
	goto c
u:
	af = A + 16
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if bJ&32 != 0 {
		goto T
	}
	ag = af
U:
	m.G0 = c + 16
	m.StepsLeft = b
	return ag
T:
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bK
	goto U
}
func Fn519(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bD, bE, bF, bG, bH, K, bI, bJ, bK, bL, j, aY, aZ, a0, bM int32
	var bN, bO, bP, bQ, bR, bS, r, bT, bU, a1, aA, a2, bV, bW, bX, s int32
	var L, N, bY, a3, O, bZ, a4, aB, b0, b1, b2, b3, b4, t, b5, b6 int32
	var b7, b8, b9, c, u, e, a5, k, ca, cb, cc, cd, ce, cf, cg, v int32
	var ch, w, ci, cj, aC, aD, ck, a6, cl, cm, l, cn, a7, co, f, x int32
	var cp, cq, cr, a8, cs, ct, a9, cu, aE, cv, cw, P, cx, cy, cz, ba int32
	var bb, cA, y, Q, R, cB, cC, cD, S, T, U, V, cE, cF, cG, cH int32
	var cI, cJ, z, cK, cL, cM, W, cN, bc, cO, X, Y, cP, bd, cQ, cR int32
	var cS, cT, cU, aF, cV, cW, cX, Z, aa, be, cY, cZ, c0, c1, c2, c3 int32
	var c4, bf, c5, c6, bg, A, c7, bh, c8, c9, aG, da, db, dc, dd, bi int32
	var de, df, bj, aH, dg, dh, di, dj, dk, dl, aI, dm, dn, do, bk, bl int32
	var dp, ab, dq, ac, dr, ds, bm, aJ, bn, dt, du, dv, ad, ae, dw, aK int32
	var dx, dy, dz, dA, dB, B, dC, dD, dE, dF, dG, d, C, g, bo, n int32
	var dH, dI, dJ, dK, dL, dM, dN, D, dO, E, dP, dQ, aL, aM, dR, bp int32
	var dS, dT, o, dU, bq, dV, h, F, dW, dX, dY, br, dZ, d0, bs, d1 int32
	var aN, d2, d3, af, d4, d5, d6, bt, bu, d7, G, ag, ah, d8, d9, ea int32
	var ai, aj, ak, al, eb, ec, ed, ee, ef, eg, H, eh, ei, ej, am, ek int32
	var bv, el, an, bw, em, aO, en, eo, ep, eq, er, aP, es, et, eu, ao int32
	var bx, by, ev, ew, ex, ey, ez, eA, eB, ap, eC, eD, aQ, i, aq, eE int32
	var bz, eF, eG, p, eH, eI, ar, eJ, eK, as, at, eL, bA, eM, eN, I int32
	var q, eO, eP, au, eQ, eR, eS, aR, aS, eT, aT, aU, aV, aW, eU, eV int32
	var eW, eX, eY, eZ, aX, e0, e1, e2, bB, e3, bC, e4, av, aw, ax, ay int32
	var e5, e6, e7, e8, e9, fa, az, fb, fc, fd int32
	_, _ = cq, dX
	J = 0
	bD = m.G1
	if bD == 2 {
		goto m
	}
	j = l0
	aY = J
	aZ = J
	a0 = J
n:
	bM = m.G1
	if bM == 2 {
		goto o
	}
	r = J
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	s = aY
	L = aZ
	N = a0
r:
	bY = m.G1
	if bY == 0 {
		goto s
	}
	O = L
t:
	bZ = m.G1
	a4 = 0
	if base.B2i32(bZ == a4)|base.B2i32(r == a4) != 0 {
		goto u
	}
	bc = s
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	X = bc
	Y = O
x:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
	ab = j
z:
	dq = m.G1
	if dq != 0 {
		goto A
	}
	ac = base.B2i32(ab != 2)
B:
	dr = m.G1
	if dr == 0 {
		goto C
	}
	ad = ab
	ae = ac
D:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
	bv = ad
F:
	el = m.G1
	if el == 0 {
		goto G
	}
	an = bv
	bw = ae
H:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(r == 3) != 0 {
		goto I
	}
	bC = an
J:
	e4 = m.G1
	if e4 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	j = bI
	aY = bL
	aZ = bJ
	a0 = bK
	goto n
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = ay
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(az))) = av
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = N
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 16
	m.StepsLeft = b
	return 0
o:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	r = bS
	goto p
q:
	bU = m.G0
	a1 = 16
	aA = bU - a1
	m.G0 = aA
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = a2
	bV = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	m.G0 = aA + a1
	bX = *(*int32)(unsafe.Add(a, _consts[11]))
	s = bW
	L = base.B2i32(uint32((j-8)&65535) < 65529)
	N = bX
	goto r
s:
	if L != 0 {
		X = s
		Y = L
		goto x
	}
	a3 = 1
	O = (j<<(uint(a3)%32) | a3) & 65535
	goto t
u:
	aB = 0
	b0 = m.G1
	if b0 == 2 {
		goto L
	}
	c = s
	u = N
	e = O
	a5 = aB
	k = aB
M:
	ca = m.G1
	if ca == 2 {
		goto N
	}
	v = aB
O:
	ch = m.G1
	if ch != 0 {
		goto P
	}
	w = base.B2i32(c == 0)
Q:
	ci = m.G1
	if ci == 0 {
		goto R
	}
	aD = w
S:
	ck = m.G1
	a6 = 0
	if base.B2i32(ck == a6)|base.B2i32(v == a6) != 0 {
		goto T
	}
	l = aD
U:
	cn = m.G1
	if cn == 0 {
		goto V
	}
	f = c
	x = k
W:
	cp = m.G1
	if cp|x == 0 {
		goto X
	}
	cr = m.G1
	if f != 0 {
		goto Y
	}
	a8 = 1
Z:
	if a8 != 0 {
		goto aa
	}
	P = f
ab:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(v == 2) != 0 {
		goto ac
	}
	ba = P
ad:
	bb = ba
ae:
	cA = m.G1
	if cA == 0 {
		goto af
	}
	y = bb
	Q = l
	R = x
f:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(v == 3) != 0 {
		goto ag
	}
ah:
	cD = m.G1
	if cD == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cN = m.G1
	if cN == 1 {
		av = j
		aw = s
		ax = O
		ay = 0
		goto a
	}
	bc = W
	goto v
L:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = b5
	u = b9
	e = b6
	a5 = b7
	k = b8
	goto M
c:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = V
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = U
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	W = 0
	goto b
N:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	v = cg
	goto O
P:
	w = a5
	goto Q
R:
	if w != 0 {
		y = c
		Q = w
		R = k
		goto f
	}
	if c&3 != 0 {
		y = c
		Q = w
		R = k
		goto f
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aC = cj & 8
	if aC != 0 {
		y = c
		Q = aC
		R = k
		goto f
	}
	aD = aC
	goto S
T:
	m.StepsLeft = b - 1
	cl = Fn4021(m, c, 18089328)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		S = c
		T = aD
		U = k
		V = 0
		goto c
	}
	l = cl
	goto U
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if u != 3249 {
		co = *(*int32)(unsafe.Add(a, uint32(a7+48)))
		f = co
		x = base.B2i32(e != 2)
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a7+52))) = e
	W = e
	goto b
X:
	if f == 0 {
		bb = f
		goto ae
	}
	m.StepsLeft = b - 1
	cq = Fn7977(m, f, u)
	a = m.M
	b = m.StepsLeft
	W = e
	goto b
Y:
	a8 = cr
	goto Z
aa:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(v == 1) != 0 {
		goto aj
	}
	aE = f
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
am:
	P = aE
	goto ab
aj:
	m.StepsLeft = b - 1
	ct = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cu = m.G1
	if cu == a9 {
		S = f
		T = l
		U = x
		V = a9
		goto c
	}
	aE = ct
	goto ak
al:
	cw = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*int32)(unsafe.Add(a, uint32(cw+48))) = aE
	goto am
ac:
	m.StepsLeft = b - 1
	cy = Fn7975(m, P, u, e)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		S = P
		T = l
		U = x
		V = 2
		goto c
	}
	ba = cy
	goto ad
af:
	W = e
	goto b
ag:
	m.StepsLeft = b - 1
	Fn4102(m, y)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		S = y
		T = Q
		U = R
		V = 3
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return j
y:
	bd = 0
	cQ = m.G1
	if cQ == 2 {
		goto an
	}
	Z = X
	aa = N
	be = bd
ao:
	cY = m.G1
	if cY == 2 {
		goto ap
	}
	bf = bd
aq:
	c5 = m.G1
	if c5 == 0 {
		goto ar
	}
	A = be
as:
	c7 = m.G1
	bh = 0
	if base.B2i32(c7 == bh)|base.B2i32(bf == bh) != 0 {
		goto at
	}
	aG = Z
au:
	da = m.G1
	if da == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = 1
	dp = m.G1
	if dp == bl {
		av = j
		aw = X
		ax = Y
		ay = bl
		goto a
	}
	ab = bk
	goto z
an:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	cW = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	Z = cV
	aa = cW
	be = cX
	goto ao
aw:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = Z
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = A
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	bk = 0
	goto i
ap:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bf = c4
	goto aq
ar:
	c6 = m.G0
	bg = c6 - 16
	m.G0 = bg
	A = bg
	goto as
at:
	m.StepsLeft = b - 1
	c8 = Fn4021(m, Z, 18089328)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aw
	}
	aG = c8
	goto au
av:
	if aa == 3249 {
		goto ax
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	bi = *(*int32)(unsafe.Add(a, uint32(dd+48)))
	if bi == 0 {
		aH = 2
		goto j
	}
	m.StepsLeft = b - 1
	de = Fn7974(m, bi, aa, A+12)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if de != 0 {
		goto ay
	}
	bj = 2
az:
	aH = bj
j:
	m.G0 = A + 16
	bk = aH
	goto i
ax:
	db = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+52)))
	aH = dc
	goto j
ay:
	bj = df
	goto az
A:
	ac = X
	goto B
C:
	if ac != 0 {
		an = ab
		bw = ac
		goto H
	}
	ds = m.G0
	bm = 16
	aJ = ds - bm
	m.G0 = aJ
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bn
	dt = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+8)))
	m.G0 = aJ + bm
	dv = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = du
	ae = dv
	goto D
E:
	aK = 0
	dx = m.G1
	if dx == 2 {
		goto aA
	}
	d = ad
	C = ae
	g = 7
	bo = aK
	n = aK
aB:
	dH = m.G1
	if dH == 2 {
		goto aC
	}
	D = aK
aD:
	dO = m.G1
	if dO != 0 {
		goto aE
	}
	E = base.B2i32(d == 0)
aF:
	dP = m.G1
	if dP == 0 {
		goto aG
	}
	aM = E
aH:
	dR = m.G1
	bp = 0
	if base.B2i32(dR == bp)|base.B2i32(D == bp) != 0 {
		goto aI
	}
	o = aM
aJ:
	dU = m.G1
	if dU == 0 {
		goto aK
	}
	h = d
	F = n
aL:
	dW = m.G1
	if dW|F == 0 {
		goto aM
	}
	dY = m.G1
	if h != 0 {
		goto aN
	}
	br = 1
aO:
	if br != 0 {
		goto aP
	}
	af = h
aQ:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(D == 2) != 0 {
		goto aR
	}
	bt = af
aS:
	bu = bt
aT:
	d7 = m.G1
	if d7 == 0 {
		goto aU
	}
	G = bu
	ag = o
	ah = F
g:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(D == 3) != 0 {
		goto aV
	}
aW:
	ea = m.G1
	if ea == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ek = m.G1
	if ek == 1 {
		av = ad
		aw = ae
		ax = Y
		ay = 2
		goto a
	}
	bv = am
	goto F
aA:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	dD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = dC
	C = dG
	g = dD
	bo = dE
	n = dF
	goto aB
e:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = al
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ak
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 20
	am = 0
	goto d
aC:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	D = dN
	goto aD
aE:
	E = bo
	goto aF
aG:
	if E != 0 {
		G = d
		ag = E
		ah = n
		goto g
	}
	if d&3 != 0 {
		G = d
		ag = E
		ah = n
		goto g
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aL = dQ & 8
	if aL != 0 {
		G = d
		ag = aL
		ah = n
		goto g
	}
	aM = aL
	goto aH
aI:
	m.StepsLeft = b - 1
	dS = Fn4021(m, d, 18089328)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		ai = d
		aj = aM
		ak = n
		al = 0
		goto e
	}
	o = dS
	goto aJ
aK:
	bq = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if C != 3249 {
		dV = *(*int32)(unsafe.Add(a, uint32(bq+48)))
		h = dV
		F = base.B2i32(g != 2)
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bq+52))) = g
	am = g
	goto d
aM:
	if h == 0 {
		bu = h
		goto aT
	}
	m.StepsLeft = b - 1
	dX = Fn7977(m, h, C)
	a = m.M
	b = m.StepsLeft
	am = g
	goto d
aN:
	br = dY
	goto aO
aP:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(D == 1) != 0 {
		goto aY
	}
	aN = h
aZ:
	d2 = m.G1
	if d2 == 0 {
		goto a0
	}
a1:
	af = aN
	goto aQ
aY:
	m.StepsLeft = b - 1
	d0 = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	bs = 1
	d1 = m.G1
	if d1 == bs {
		ai = h
		aj = o
		ak = F
		al = bs
		goto e
	}
	aN = d0
	goto aZ
a0:
	d3 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(d3+48))) = aN
	goto a1
aR:
	m.StepsLeft = b - 1
	d5 = Fn7975(m, af, C, g)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		ai = af
		aj = o
		ak = F
		al = 2
		goto e
	}
	bt = d5
	goto aS
aU:
	am = g
	goto d
aV:
	m.StepsLeft = b - 1
	Fn4102(m, G)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		ai = G
		aj = ag
		ak = ah
		al = 3
		goto e
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b
	return 3
I:
	aO = 0
	en = m.G1
	if en == 2 {
		goto a2
	}
	ao = an
	bx = aO
	by = aO
a3:
	ev = m.G1
	if ev == 2 {
		goto a4
	}
	ap = aO
a5:
	eC = m.G1
	if eC == 0 {
		goto a6
	}
	i = bx
	aq = by
a7:
	eE = m.G1
	bz = 0
	if base.B2i32(eE == bz)|base.B2i32(ap == bz) != 0 {
		goto a8
	}
	p = ao
a9:
	eH = m.G1
	if eH == 0 {
		goto ba
	}
	ar = aq
bb:
	eJ = m.G1
	if eJ == 0 {
		goto bc
	}
	as = p
	at = i
bd:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ap == 1) != 0 {
		goto be
	}
bf:
	eN = m.G1
	if eN == 0 {
		goto bg
	}
	I = as
	q = at
bh:
	eO = m.G1
	if eO == 0 {
		goto bi
	}
	au = I
bj:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(ap == 2) != 0 {
		goto bk
	}
bl:
	eS = m.G1
	if eS == 0 {
		goto bm
	}
	aR = au
	aS = q
k:
	eT = m.G1
	if eT == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e3 = m.G1
	if e3 == 1 {
		av = an
		aw = bw
		ax = Y
		ay = 3
		goto a
	}
	bC = bB
	goto J
a2:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 12
	er = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(aP)))
	et = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ao = es
	bx = eu
	by = et
	goto a3
h:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = aW
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aT
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aV
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 12
	bB = 0
	goto l
a4:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	ap = eB
	goto a5
a6:
	eD = m.G0
	aQ = eD - 32
	m.G0 = aQ
	i = aQ
	aq = aQ + 28
	goto a7
a8:
	m.StepsLeft = b - 1
	eF = Fn5926(m, ao, aq)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		aT = ao
		aU = i
		aV = aq
		aW = 0
		goto h
	}
	p = eF
	goto a9
ba:
	eI = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ar = base.B2i32(eI == 0)
	goto bb
bc:
	if ar != 0 {
		I = p
		q = i
		goto bh
	}
	if 4294934527 < uint32(p) {
		aR = p
		aS = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p
	eK = *(*int32)(unsafe.Add(a, _consts[12]))
	as = eK
	at = i + 16
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3993(m, as, 16977281, at)
	a = m.M
	b = m.StepsLeft
	bA = 1
	eM = m.G1
	if eM == bA {
		aT = as
		aU = at
		aV = ar
		aW = bA
		goto h
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	if uint32(I) < 65536 {
		aR = I
		aS = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	eP = *(*int32)(unsafe.Add(a, _consts[12]))
	au = eP
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16977334, q)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		aT = au
		aU = q
		aV = ar
		aW = 2
		goto h
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.G0 = aS + 32
	bB = aR & 65535
	goto l
K:
	m.StepsLeft = b
	return bC
}
func Fn521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var h, l, c, n, i, J, w, d, x, y, o, z, A, K, B, p int32
	var q, L, r, C, s, t, D, N, e, f, E, F, g, G, j, H int32
	var I, u, v, k int32
	h = 0
	if l1|l2 == h {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+12)))
	if base.B2i32(uint32(l) <= 3)&base.B2i32(l != 2) != 0 {
		goto a
	}
	switch l - 65533 {
	case 0, 2:
		goto a
	default:
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 0 < c {
		goto f
	}
	if c == 0 {
		goto a
	}
	d = c
g:
	x = 0
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if y != 0 {
		goto h
	}
	B = x
i:
	p = d - 1
	q = *(*int32)(unsafe.Add(b, uint32(l0+16+p<<2)))
	L = base.I32_rem_u_s(q, int32(10))
	if q == 0 {
		e = h
		goto c
	}
	if L != 0 {
		e = h
		goto c
	}
	r = q
	C = h
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = C + 1
	t = 10
	D = base.I32_div_u_s(r, t)
	N = base.I32_rem_u_s(D, t)
	if uint32(r) < uint32(t) {
		e = s
		goto c
	}
	if N == 0 {
		r = D
		C = s
		goto j
	}
	e = s
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	E = 9
	if f != 0 {
		goto k
	}
	F = E
l:
	if f < 0 {
		goto m
	}
	g = F
n:
	if l1 != 0 {
		goto o
	}
p:
	if l2 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if v < 0 {
		k = p*9 - e + g
		goto d
	}
	if d <= v {
		k = 0
		goto d
	}
	k = (d-v)*9 - e
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = k
b:
	m.StepsLeft = a
	return
a:
	if l1 != 0 {
		goto q
	}
r:
	if l2 == 0 {
		goto b
	}
	k = 0
	goto d
f:
	n = c<<2 + l0 + 12
	i = c
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(n)))
	if J != 0 {
		d = i
		goto g
	}
	w = 1
	if w < i {
		n = n - 4
		i = i - w
		goto s
	}
	goto a
h:
	o = y
	z = x
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = z + 1
	K = base.I32_div_u_s(o, int32(10))
	if 9 < uint32(o) {
		o = K
		z = A
		goto t
	}
	B = A
	goto i
k:
	F = B
	goto l
m:
	g = f*-9 + E
	goto n
o:
	G = 0
	if G < f {
		goto u
	}
	j = G
v:
	if d < j {
		goto w
	}
	if c <= 0 {
		u = g
		goto e
	}
	if uint32(j) < uint32(d) {
		goto x
	}
	I = 0
y:
	u = g + p*9 - I
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	goto p
u:
	j = f
	goto v
w:
	H = 9
	u = j*H + g - H
	goto e
x:
	I = e
	goto y
q:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto r
}
func Fn604(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, C, D, E, F, G, n, H, I, o, p, J, K, L, N, O int32
	var P, Q, q, R, S, c, T, U, g, e, V, r, W, X, Y, Z int32
	var aa, h, ab, ac, ad, f, s, i, ae, af, ag, ah, ai, aj, ak, t int32
	var al, u, v, w, am, an, j, k, ao, x, ap, aq, y, ar, as, at int32
	var au, av, aw, ax, l, ay, az, aA, z, aB, A, aC, aD, aE, aF, aG int32
	var aH, aI, B, aJ, aK, aL int32
	d = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	o = l0
	p = d
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	q = d
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	g = o
	e = p
h:
	V = m.G1
	r = 0
	if base.B2i32(V == r)|base.B2i32(q == r) != 0 {
		goto i
	}
	A = e
j:
	aC = m.G1
	if aC == 0 {
		goto k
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
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = H
	p = I
	goto d
l:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 8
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
	q = Q
	goto f
g:
	S = m.G0
	c = S - 16
	m.G0 = c
	T = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	g = c
	e = c + 8
	goto h
i:
	W = m.G1
	if W == 2 {
		goto m
	}
	f = e
	s = d
	i = 4
n:
	ae = m.G1
	if ae == 2 {
		goto o
	}
	t = d
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	k = s
r:
	ao = m.G1
	x = 0
	if base.B2i32(ao == x)|base.B2i32(t == x) != 0 {
		goto s
	}
	y = f
t:
	ar = m.G1
	if ar == 0 {
		z = y
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto l
	}
	A = z
	goto j
m:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f = ab
	s = ad
	i = ac
	goto n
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
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	z = 0
	goto a
o:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	t = ak
	goto p
q:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	if v < u {
		j = u
		goto b
	}
	w = v & 16777215
	am = *(*int32)(unsafe.Add(a, _consts[16]))
	if am <= w {
		j = 0
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[17])))
	j = an
b:
	k = j
	goto r
s:
	m.StepsLeft = b - 1
	ap = Fn7567(m, f, i, k)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto u
	}
	y = ap
	goto t
k:
	m.G0 = g + 16
	m.StepsLeft = b
	return A
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, G, H, I, J, d, K, L, N, O, P, Q, R, c, g int32
	var h, q, r, s, t, S, T, U, V, W, X, Y, u, Z, v, n int32
	var w, x, o, y, aa, z, ab, p, j, i, k, A, ac, B, ad, C int32
	var ae, af, D, l, ag, E, ah, ai, aj, ak, al, am, e, an, ao, ap int32
	f = 0
	F = m.G1
	if F == 2 {
		goto a
	}
	c = l1
	g = l2
	h = l3
	q = f
	r = f
	s = f
	t = f
b:
	S = m.G1
	if S == 2 {
		goto c
	}
	u = f
d:
	Z = m.G1
	if Z != 0 {
		goto e
	}
	if uint32(c) <= uint32(l0) {
		goto f
	}
	if uint32(g) <= uint32(c) {
		goto g
	}
	v = -1
	n = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 1
	x = v + w
	o = n - w
	y = c + n
	if uint32(y) <= uint32(l0) {
		goto i
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32((aa+95)&255) < 94 {
		v = x
		n = o
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = x
	j = z
	i = c + o + 1
	k = o
	A = base.B2i32(z != ab)
j:
	ac = m.G1
	if A|ac == 0 {
		goto k
	}
	ad = m.G1
	C = 0
	if base.B2i32(ad == C)|base.B2i32(u == C) != 0 {
		goto l
	}
	D = j
m:
	l = D
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
	c = K
	g = L
	h = N
	q = R
	r = O
	s = P
	t = Q
	goto b
p:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 28
	m.StepsLeft = b
	return 0
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	u = Y
	goto d
e:
	p = q
	j = r
	i = s
	k = t
	A = l0
	goto j
f:
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b
	return c
k:
	if uint32(i) < uint32(g) {
		goto q
	}
	B = 0
r:
	l = B
	goto n
q:
	B = j
	goto r
l:
	m.StepsLeft = b - 1
	ae = Fn7102(m, i, g, h)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto p
	}
	D = ae
	goto m
o:
	if uint32(k+(c+l)+1) <= uint32(c) {
		goto s
	}
	E = i
t:
	m.StepsLeft = b
	return E
s:
	E = k + (c + (l + (p-l)&-2)) + 1
	goto t
}
func Fn636(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aU, aV, aW, aX, aY, H, aZ, a0, a1, l, I, i, a2, a3, a4 int32
	var a5, a6, a7, a8, c, a9, ah, q, ba, bb, bc, bd, be, r, bf, bg int32
	var bh, bi, n, ai, aj, ak, bj, bk, bl, bm, bn, bo, bp, J, bq, br int32
	var j, bs, K, L, N, bt, al, am, bu, bv, s, bw, O, bx, by, an int32
	var bz, ao, ap, bA, bB, bC, bD, bE, bF, t, bG, bH, bI, aq, bJ, P int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, u, bS, bT, bU, bV, bW, bX, bY int32
	var Q, bZ, ar, b0, b1, v, b2, b3, as, b4, at, b5, au, av, b6, b7 int32
	var b8, b9, ca, aw, cb, cc, cd, ce, cf, ax, ay, cg, d, ch, ci, cj int32
	var w, ck, cl, cm, cn, co, cp, az, cq, cr, x, R, cs, ct, cu, cv int32
	var cw, cx, cy, cz, aA, S, aB, cA, cB, aC, cC, cD, cE, cF, cG, cH int32
	var cI, aD, cJ, cK, cL, aE, cM, k, cN, cO, cP, o, cQ, cR, cS, cT int32
	var cU, cV, T, cW, cX, cY, U, V, y, cZ, c0, c1, c2, c3, c4, c5 int32
	var W, c6, aF, c7, c8, z, c9, aG, da, db, aH, aI, dc, dd, de, df int32
	var dg, dh, X, di, dj, dk, aJ, dl, A, dm, dn, do, dp, dq, dr, ds int32
	var dt, B, du, dv, dw, dx, dy, dz, dA, Y, dB, aK, aL, dC, dD, C int32
	var dE, dF, aM, dG, aN, dH, aO, aP, dI, dJ, dK, dL, dM, aQ, dN, dO int32
	var dP, dQ, dR, aR, dS, Z, dT, dU, dV, dW, dX, dY, aa, dZ, d0, d1 int32
	var D, E, ab, d2, d3, d4, d5, d6, d7, d8, F, d9, aS, ea, eb, G int32
	var ec, aT, ed, ee, ef, eg, eh, ac, ad, ei, ej, ek, el, em, en, ae int32
	var eo, ep, eq, er, e, f, g, h, es, et, eu, ev, ew, ex, af, ey int32
	var ez, eA int32
	var ag int64
	_ = ef
	p = 0
	aU = m.G1
	if aU == 2 {
		goto m
	}
	l = p
	I = p
	i = p
n:
	a2 = m.G1
	if a2 == 2 {
		goto o
	}
	c = p
p:
	a9 = m.G1
	ah = 0
	if base.B2i32(a9 == ah)|base.B2i32(c == ah) != 0 {
		goto q
	}
	P = I
r:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(c == 1) != 0 {
		goto s
	}
	d = P
t:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(c == 2) != 0 {
		goto u
	}
	w = l
v:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(c == 3) != 0 {
		goto w
	}
	k = w
x:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(c == 4) != 0 {
		goto y
	}
	o = i
z:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 5) != 0 {
		goto A
	}
	A = d
B:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(c == 6) != 0 {
		goto C
	}
	Z = k
D:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(c == 7) != 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
m:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	l = a1
	I = aZ
	i = a0
	goto n
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = h
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(af))) = f
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = g
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	m.StepsLeft = b
	return
o:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c = a8
	goto p
q:
	q = 0
	ba = m.G1
	if ba == 2 {
		goto G
	}
	n = 16787299
	ai = q
	aj = q
	ak = q
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	J = q
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	K = ai
	L = aj
	N = ak
L:
	bt = m.G1
	al = 0
	if base.B2i32(bt == al)|base.B2i32(J == al) != 0 {
		goto M
	}
	s = n
N:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(J == 1) != 0 {
		goto O
	}
	an = s
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		e = l
		f = I
		g = i
		h = 0
		goto a
	}
	P = aq
	goto r
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = bf
	ai = bi
	aj = bg
	ak = bh
	goto H
e:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ap
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	aq = 0
	goto d
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	J = bp
	goto J
K:
	br = m.G0
	j = br - 32
	m.G0 = j
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ag
	m.StepsLeft = b - 1
	bs = Fn9840(m, n)
	a = m.M
	b = m.StepsLeft
	K = j
	L = j + 8
	N = bs
	goto L
M:
	am = 0
	m.StepsLeft = b - 1
	bu = Fn7535(m, L, n, N, am)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		ao = n
		ap = am
		goto e
	}
	s = bu
	goto N
O:
	O = 1
	m.StepsLeft = b - 1
	bx = Fn5739(m, s, O)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == O {
		ao = s
		ap = O
		goto e
	}
	an = bx
	goto P
Q:
	m.G0 = K + 32
	aq = an
	goto d
s:
	bL = m.G1
	if bL == 2 {
		goto R
	}
	u = 16787306
S:
	bS = m.G1
	if bS == 2 {
		goto T
	}
	Q = 0
U:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(Q == ar) != 0 {
		goto V
	}
	v = u
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(Q == 1) != 0 {
		goto X
	}
	at = v
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = 1
	cg = m.G1
	if cg == ay {
		e = l
		f = P
		g = i
		h = ay
		goto a
	}
	d = ax
	goto t
R:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	u = bR
	goto S
g:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = av
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + aw
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = au
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + aw
	ax = 0
	goto f
T:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	Q = bY
	goto U
V:
	m.StepsLeft = b - 1
	b0 = Fn7547(m, u)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		au = u
		av = 0
		goto g
	}
	v = b0
	goto W
X:
	m.StepsLeft = b - 1
	b3 = Fn8435(m, v)
	a = m.M
	b = m.StepsLeft
	as = 1
	b4 = m.G1
	if b4 == as {
		au = v
		av = as
		goto g
	}
	at = b3
	goto Y
Z:
	ax = at
	goto f
u:
	m.StepsLeft = b - 1
	ci = Fn7939(m, 16873872, 4)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		e = l
		f = d
		g = i
		h = 2
		goto a
	}
	w = ci
	goto v
w:
	cl = m.G1
	if cl == 2 {
		goto aa
	}
	x = d
	R = w
ab:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto ac
	}
	aA = 0
ad:
	if base.B2i32(cs == 0)|base.B2i32(aA == 0) != 0 {
		goto ae
	}
	aC = x
af:
	cC = m.G1
	if cC == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cM = m.G1
	if cM == 1 {
		e = w
		f = d
		g = i
		h = 3
		goto a
	}
	k = aE
	goto x
aa:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(az)))
	cr = *(*int32)(unsafe.Add(a, uint32(az)+4))
	x = cq
	R = cr
	goto ab
ah:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = S
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = x
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = R
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aE = 0
	goto h
ac:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aA = cz
	goto ad
ae:
	S = 0
	aB = 1
	m.StepsLeft = b - 1
	cA = Fn8538(m, x, R, S, aB, S)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aB {
		goto ah
	}
	aC = cA
	goto af
ag:
	aE = aC
	goto h
y:
	m.StepsLeft = b - 1
	cO = Fn7939(m, 16947259, 3)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		e = k
		f = d
		g = i
		h = 4
		goto a
	}
	o = cO
	goto z
A:
	cR = m.G1
	if cR == 2 {
		goto ai
	}
	U = d
	V = o
	y = k
aj:
	cZ = m.G1
	if cZ == 2 {
		goto ak
	}
	W = 0
al:
	c6 = m.G1
	aF = 0
	if base.B2i32(c6 == aF)|base.B2i32(W == aF) != 0 {
		goto am
	}
	z = y
an:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(W == 1) != 0 {
		goto ao
	}
ap:
	db = m.G1
	if db == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dl = m.G1
	if dl == 1 {
		e = k
		f = d
		g = o
		h = 5
		goto a
	}
	A = aJ
	goto B
ai:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	cX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = cW
	V = cX
	y = cY
	goto aj
j:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aI
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(X))) = U
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aH
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	aJ = 0
	goto i
ak:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	W = c5
	goto al
am:
	m.StepsLeft = b - 1
	c7 = Fn3423(m, U, V, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		aH = y
		aI = 0
		goto j
	}
	z = c7
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8806(m, z)
	a = m.M
	b = m.StepsLeft
	aG = 1
	da = m.G1
	if da == aG {
		aH = z
		aI = aG
		goto j
	}
	goto ap
aq:
	aJ = z
	goto i
C:
	dn = m.G1
	if dn == 2 {
		goto ar
	}
	B = 17217984
as:
	du = m.G1
	if du == 2 {
		goto at
	}
	Y = 0
au:
	dB = m.G1
	aK = 0
	if base.B2i32(dB == aK)|base.B2i32(Y == aK) != 0 {
		goto av
	}
	C = B
aw:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(Y == 1) != 0 {
		goto ax
	}
	aN = C
ay:
	dH = m.G1
	if dH == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dS = m.G1
	if dS == 1 {
		e = k
		f = A
		g = o
		h = 6
		goto a
	}
	Z = aR
	goto D
ar:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	B = dt
	goto as
l:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = aP
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + aQ
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aO
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + aQ
	aR = 0
	goto k
at:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	Y = dA
	goto au
av:
	aL = 0
	m.StepsLeft = b - 1
	dC = Fn4470(m, aL, B, 17213192)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aO = B
		aP = aL
		goto l
	}
	C = dC
	goto aw
ax:
	m.StepsLeft = b - 1
	dF = Fn6077(m, C)
	a = m.M
	b = m.StepsLeft
	aM = 1
	dG = m.G1
	if dG == aM {
		aO = C
		aP = aM
		goto l
	}
	aN = dF
	goto ay
az:
	aR = aN
	goto k
E:
	dU = m.G1
	if dU == 2 {
		goto aA
	}
	D = A
	E = 16909913
	ab = Z
aB:
	d2 = m.G1
	if d2 == 2 {
		goto aC
	}
	F = 0
aD:
	d9 = m.G1
	aS = 0
	if base.B2i32(d9 == aS)|base.B2i32(F == aS) != 0 {
		goto aE
	}
	G = E
aF:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(F == 1) != 0 {
		goto aG
	}
aH:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(F == 2) != 0 {
		goto aI
	}
aJ:
	eh = m.G1
	if eh == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	er = m.G1
	if er == 1 {
		e = Z
		f = A
		g = o
		h = 7
		goto a
	}
	goto F
aA:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	D = dZ
	E = d0
	ab = d1
	goto aB
c:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ad
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = D
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 12
	goto b
aC:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	F = d8
	goto aD
aE:
	m.StepsLeft = b - 1
	ea = Fn7940(m, E)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		ac = E
		ad = 0
		goto c
	}
	G = ea
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn8498(m, D)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ed = m.G1
	if ed == aT {
		ac = G
		ad = aT
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	ef = Fn8501(m, D, G, ab)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ac = G
		ad = 2
		goto c
	}
	goto aJ
	goto b
}
func Fn684(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, aR, aS, aT, aU, aV, I, aW, aX, aY, c, d, ai, aZ, a0, a1 int32
	var a2, a3, a4, a5, e, a6, g, a7, J, aj, K, ak, a8, q, a9, L int32
	var ba, bb, al, am, bc, bd, be, r, bf, h, bg, N, an, O, ao, bh int32
	var s, bi, P, bj, bk, t, u, bl, bm, bn, bo, bp, v, bq, br, ap int32
	var bs, f, bt, w, bu, aq, Q, bv, bw, bx, by, bz, x, bA, bB, bC int32
	var bD, R, y, ar, as, bE, bF, bG, bH, bI, bJ, bK, at, bL, bM, S int32
	var T, z, bN, au, bO, bP, av, bQ, bR, aw, bS, bT, bU, bV, bW, bX int32
	var A, bY, bZ, b0, ax, b1, U, b2, b3, B, b4, b5, ay, b6, V, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, C, cf, cg, ch, ci, cj, ck, cl, cm int32
	var az, cn, co, aA, cp, cq, cr, cs, ct, cu, aB, cv, cw, cx, cy, cz int32
	var aC, cA, W, cB, D, cC, cD, E, cE, F, cF, cG, cH, cI, cJ, i int32
	var cK, cL, cM, cN, cO, X, Y, j, aD, aE, cP, cQ, cR, cS, cT, cU int32
	var cV, Z, cW, cX, aa, aF, cY, ab, aG, G, cZ, c0, H, c1, aH, aI int32
	var c2, c3, ac, c4, c5, c6, c7, ad, c8, c9, aJ, da, aK, db, aL, aM int32
	var aN, dc, dd, de, df, dg, dh, k, di, dj, dk, aO, dl, aP, ae, aQ int32
	var dm, dn, af, do, dp, dq, l, n, o, p, dr, ds, dt, du, dv, dw int32
	var ag, dx, dy, dz int32
	var dA int64
	_ = dp
	ah = 0
	aR = m.G1
	if aR == 2 {
		goto l
	}
	c = l0
	d = l1
	ai = ah
m:
	aZ = m.G1
	if aZ == 2 {
		goto n
	}
	e = ah
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	w = ai
q:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(e == aq) != 0 {
		goto r
	}
	U = w
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	B = U
u:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	V = B
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	W = V
y:
	cB = m.G1
	if cB != 0 {
		goto z
	}
	D = base.B2i32(W == 0)
A:
	cC = m.G1
	if cC == 0 {
		goto B
	}
	E = D
C:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	aP = c
E:
	ae = aP
	aQ = E
F:
	dm = m.G1
	if dm == 0 {
		goto G
	}
	af = d
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
a:
	m.StepsLeft = b
	return
l:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = aW
	d = aY
	ai = aX
	goto m
b:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = p
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = o
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	m.StepsLeft = b
	return
n:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	e = a5
	goto o
p:
	g = 0
	a7 = m.G0
	J = a7 - 16
	m.G0 = J
	if c == g {
		r = g
		goto d
	}
	if c&3 != 0 {
		r = g
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[18]))
	if aj == 0 {
		goto J
	}
	q = aj
K:
	if q != 0 {
		goto L
	}
M:
	L = q
e:
	m.StepsLeft = b - 1
	ba = Fn4448(m, L)
	a = m.M
	b = m.StepsLeft
	al = ba
N:
	am = 0
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if bc == am {
		r = am
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+36)))
	r = base.B2i32(al != be)
d:
	m.G0 = J + 16
	if r != 0 {
		goto O
	}
P:
	h = 0
	bg = m.G0
	N = bg - 16
	m.G0 = N
	if c == h {
		f = h
		goto c
	}
	if c&3 != 0 {
		f = h
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[18]))
	if an == 0 {
		goto Q
	}
	s = an
R:
	if s != 0 {
		goto S
	}
T:
	P = s
f:
	m.StepsLeft = b - 1
	bj = Fn4448(m, P)
	a = m.M
	b = m.StepsLeft
	t = bj
U:
	u = 0
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if bl == u {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+36)))
	if bn == t {
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if bo&128 == 0 {
		f = u
		goto c
	}
g:
	bp = *(*int32)(unsafe.Add(a, uint32(t+1340)))
	if bp == 0 {
		f = u
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v+28))))
	if bq&1 == 0 {
		f = u
		goto c
	}
	dA = *(*int64)(unsafe.Add(a, uint32(v+8)))
	br = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ap = base.I32_wrap_i64(int64(uint64(dA*base.I64_extend_i32_u(c-br)) >> 48))
	bs = *(*int32)(unsafe.Add(a, uint32(v+int32(uint32(ap)>>3)&8188+316)))
	f = int32(uint32(bs^-1)>>(uint(ap)%32)) & 1
c:
	m.G0 = N + 16
	if f != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	w = bt
	goto q
V:
	bb = *(*int32)(unsafe.Add(a, uint32(q+328)))
	al = bb
	goto N
J:
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	if K == 0 {
		L = g
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if ak == 0 {
		L = g
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	q = a8
	goto K
L:
	a9 = *(*int32)(unsafe.Add(a, _consts[20]))
	if a9 == 0 {
		goto V
	}
	goto M
O:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bf&1 == 0 {
		goto a
	}
	goto P
W:
	bk = *(*int32)(unsafe.Add(a, uint32(s+328)))
	t = bk
	goto U
Q:
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	if O == 0 {
		P = h
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if ao == 0 {
		P = h
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	s = bh
	goto R
S:
	bi = *(*int32)(unsafe.Add(a, _consts[20]))
	if bi == 0 {
		goto W
	}
	goto T
r:
	Q = 0
	bv = m.G1
	if bv == 2 {
		goto X
	}
	R = w
	y = c
	ar = Q
	as = Q
Y:
	bE = m.G1
	if bE == 2 {
		goto Z
	}
	at = Q
aa:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
	T = ar
	z = as
ac:
	bN = m.G1
	au = 0
	if base.B2i32(bN == au)|base.B2i32(at == au) != 0 {
		goto ad
	}
	av = y
ae:
	bQ = m.G1
	if bQ == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b1 = m.G1
	if b1 == 1 {
		l = c
		n = d
		o = w
		p = 0
		goto b
	}
	U = ax
	goto s
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = bA
	y = bB
	ar = bD
	as = bC
	goto Y
ag:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = R
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = T
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	ax = 0
	goto h
Z:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	at = bK
	goto aa
ab:
	bM = m.G0
	S = bM - 16
	m.G0 = S
	T = S + 12
	z = S
	goto ac
ad:
	m.StepsLeft = b - 1
	bO = Fn4759(m, R, y, T)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ag
	}
	av = bO
	goto ae
af:
	bR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.G0 = z + 16
	if av != 0 {
		goto ah
	}
	aw = 2
ai:
	ax = aw
	goto h
ah:
	aw = bR
	goto ai
t:
	if U != 2 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	B = b3
	goto u
v:
	m.StepsLeft = b - 1
	b5 = Fn4775(m, B, c, 6)
	a = m.M
	b = m.StepsLeft
	ay = 1
	b6 = m.G1
	if b6 == ay {
		l = c
		n = d
		o = B
		p = ay
		goto b
	}
	V = b5
	goto w
x:
	b8 = m.G1
	if b8 == 2 {
		goto aj
	}
	C = c
ak:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto al
	}
	az = 0
am:
	if base.B2i32(cf == 0)|base.B2i32(az == 0) != 0 {
		goto an
	}
	aA = C
ao:
	cp = m.G1
	if cp == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cA = m.G1
	if cA == 1 {
		l = c
		n = d
		o = V
		p = 2
		goto b
	}
	W = aC
	goto y
aj:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	C = ce
	goto ak
aq:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aB
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = C
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + aB
	aC = 0
	goto i
al:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	az = cm
	goto am
an:
	m.StepsLeft = b - 1
	cn = Fn4480(m, C)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aq
	}
	aA = cn
	goto ao
ap:
	aC = aA
	goto i
z:
	D = W
	goto A
B:
	if D != 0 {
		ae = c
		aQ = D
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, _consts[21]))
	E = cD
	goto C
D:
	F = 0
	cF = m.G1
	if cF == 2 {
		goto ar
	}
	X = E
	Y = c
	j = 17218076
	aD = F
	aE = F
as:
	cP = m.G1
	if cP == 2 {
		goto at
	}
	Z = F
au:
	cW = m.G1
	if cW == 0 {
		goto av
	}
	ab = aD
	aG = F
	G = aE
aw:
	cZ = m.G1
	if cZ == 0 {
		goto ax
	}
	H = X
ay:
	c1 = m.G1
	aH = 0
	if base.B2i32(c1 == aH)|base.B2i32(Z == aH) != 0 {
		goto az
	}
aA:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	ac = H
aC:
	c4 = m.G1
	if c4 == 0 {
		goto aD
	}
	ad = G
aE:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(Z == 1) != 0 {
		goto aF
	}
	aK = j
aG:
	db = m.G1
	if db == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dl = m.G1
	if dl == 1 {
		l = c
		n = d
		o = E
		p = 3
		goto b
	}
	aP = aO
	goto E
ar:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 20
	cJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	X = cK
	Y = cL
	j = cM
	aD = cO
	aE = cN
	goto as
k:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aN
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ab
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	aO = 0
	goto j
at:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	Z = cV
	goto au
av:
	cX = m.G0
	aa = cX - 16
	m.G0 = aa
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aF
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(j+60))))
	ab = aa
	aG = base.B2i32(cY&2 == 0)
	G = aF
	goto aw
ax:
	if aG != 0 {
		ac = X
		goto aC
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[7]))
	H = c0
	goto ay
az:
	aI = 0
	m.StepsLeft = b - 1
	Fn3993(m, H, 16910086, aI)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		aL = H
		aM = G
		aN = aI
		goto k
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	c5 = *(*int32)(unsafe.Add(a, uint32(G+28)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+12)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+328)))
	ad = c7
	goto aE
aF:
	m.StepsLeft = b - 1
	c9 = Fn4471(m, ad, ac, 0, Y, j, 24)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	da = m.G1
	if da == aJ {
		aL = ac
		aM = ad
		aN = aJ
		goto k
	}
	aK = c9
	goto aG
aH:
	m.G0 = ab + 16
	aO = aK
	goto j
G:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = dn
	goto H
I:
	m.StepsLeft = b - 1
	dp = Fn3077(m, af, ae)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		l = ae
		n = af
		o = aQ
		p = 4
		goto b
	}
	goto a
	goto a
}
func Fn740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, l, g, c, E int32
	var F, aj, ak, al, am, an, ao, ap, h, aq, ar, G, as, n, i, at int32
	var H, au, av, aw, ax, ay, I, az, aA, o, z, aB, aC, aD, aE, aF int32
	var aG, aH, aI, J, aJ, aK, K, aL, aM, aN, aO, aP, aQ, aR, L, aS int32
	var aT, aU, N, aV, d, aW, aX, j, aY, O, aZ, a0, a1, a2, a3, p int32
	var a4, a5, a6, a7, q, A, B, P, a8, a9, ba, bb, bc, bd, be, Q int32
	var bf, bg, C, bh, R, bi, bj, S, bk, bl, bm, bn, bo, bp, bq, r int32
	var br, bs, bt, T, U, bu, D, bv, bw, s, bx, V, by, bz, e, bA int32
	var bB, W, bC, bD, bE, X, Y, bF, t, u, v, w, x, bG, bH, bI int32
	var bJ, bK, bL, k, bM, bN, bO int32
	y = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	l = l0
	g = l1
	c = l2
	E = y
	F = y
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	h = y
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	n = E
	i = F
i:
	at = m.G1
	H = 0
	if base.B2i32(at == H)|base.B2i32(h == H) != 0 {
		goto j
	}
	d = l
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	j = n
m:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	D = g
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	s = D
q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	e = c
s:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto t
	}
	W = base.B2i32(e&1 == 0)
u:
	if bA|W != 0 {
		goto v
	}
	Y = e >> 1
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = ae
	g = ai
	c = af
	E = ag
	F = ah
	goto e
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = x
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	m.StepsLeft = b
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = ap
	goto g
h:
	ar = m.G0
	G = ar - 16
	m.G0 = G
	as = *(*int32)(unsafe.Add(a, _consts[22]))
	n = as
	i = G
	goto i
j:
	au = m.G1
	if au == 2 {
		goto y
	}
	o = l
	z = n
z:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto A
	}
	J = 0
B:
	if base.B2i32(aB == 0)|base.B2i32(J == 0) != 0 {
		goto C
	}
	K = o
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = m.G1
	if aV == 1 {
		t = l
		u = g
		v = c
		w = n
		x = 0
		goto a
	}
	d = N
	goto k
y:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	aA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	o = az
	z = aA
	goto z
F:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = z
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	N = 0
	goto b
A:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	J = aI
	goto B
C:
	m.StepsLeft = b - 1
	aJ = Fn8485(m, o, z, 2)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto F
	}
	K = aJ
	goto D
E:
	N = K
	goto b
l:
	aX = *(*int32)(unsafe.Add(a, _consts[23]))
	j = aX
	goto m
n:
	O = 0
	aZ = m.G1
	if aZ == 2 {
		goto G
	}
	q = g
	A = c
	B = j
	P = O
H:
	a8 = m.G1
	if a8 == 2 {
		goto I
	}
	Q = O
J:
	bf = m.G1
	if bf == 0 {
		goto K
	}
	C = P
L:
	bh = m.G1
	R = 0
	if base.B2i32(bh == R)|base.B2i32(Q == R) != 0 {
		goto M
	}
	S = q
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	bu = m.G1
	if bu == U {
		t = d
		u = g
		v = c
		w = j
		x = U
		goto a
	}
	D = T
	goto o
G:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = a4
	A = a5
	B = a6
	P = a7
	goto H
P:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	T = 0
	goto c
I:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Q = be
	goto J
K:
	bg = *(*int32)(unsafe.Add(a, _consts[9]))
	C = bg
	goto L
M:
	m.StepsLeft = b - 1
	bi = Fn7527(m, C, q, A, B)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto P
	}
	S = bi
	goto N
O:
	T = S
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	bw = *(*int32)(unsafe.Add(a, _consts[24]))
	s = bw
	goto q
r:
	V = 1
	m.StepsLeft = b - 1
	by = Fn8625(m, d, s, V, i)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == V {
		t = d
		u = s
		v = c
		w = j
		x = 2
		goto a
	}
	e = by
	goto s
t:
	W = d
	goto u
v:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	X = e
R:
	Y = X
	goto w
Q:
	m.StepsLeft = b - 1
	bD = Fn5901(m, e)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		t = d
		u = s
		v = e
		w = j
		x = 3
		goto a
	}
	X = bD
	goto R
x:
	m.G0 = i + 16
	m.StepsLeft = b
	return Y
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, D, E, F, G, H, g, I, J, K, L, N, d, l, e, f int32
	var r, O, P, Q, R, S, T, U, n, V, i, W, s, o, X, t int32
	var u, Y, Z, p, aa, v, ab, w, j, ac, ad, k, ae, af, x, ag int32
	var b, ah, y, ai, aj, z, A, B, ak, al, am, an, ao, ap, h, aq int32
	var ar, as int32
	var C, at, au int64
	q = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	d = l0
	l = l1
	e = l2
	f = l3
	r = q
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	n = q
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	i = base.B2i32(e == 0)
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	o = i
j:
	X = m.G1
	t = 0
	if base.B2i32(X == t)|base.B2i32(n == t) != 0 {
		goto k
	}
	p = o
l:
	aa = m.G1
	if aa == 0 {
		j = p
		goto a
	}
	v = p
m:
	ab = m.G1
	if ab != 0 {
		goto n
	}
	w = 0
o:
	j = w
a:
	ac = m.G1
	if ac == 0 {
		goto p
	}
	k = e
q:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	b = k
s:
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
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = I
	l = N
	e = J
	f = K
	r = L
	goto d
b:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = B
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
	m.StepsLeft = c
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
	i = r
	goto h
i:
	if i != 0 {
		v = i
		goto m
	}
	s = -1
	if e == 3777 {
		j = s
		goto a
	}
	o = s
	goto j
k:
	u = 0
	m.StepsLeft = c - 1
	Y = Fn823(m, d, e, u, f)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		z = e
		A = o
		B = u
		goto b
	}
	p = Y
	goto l
n:
	w = v
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+204))
	k = ad
	goto q
r:
	m.StepsLeft = c - 1
	af = Fn5868(m, k, 106, 36)
	a = m.M
	c = m.StepsLeft
	x = 1
	ag = m.G1
	if ag == x {
		z = k
		A = j
		B = x
		goto b
	}
	b = af
	goto s
t:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = C
	*(*int64)(unsafe.Add(a, uint32(b+12))) = C
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 27136
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = at
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = y + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai&32767 | aj<<15
	m.StepsLeft = c
	return b
}
func Fn876(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, E, F, G, H, f, I, J, K, L, N, O, p, c, u int32
	var k, v, l, P, Q, R, S, T, U, V, n, W, X, w, h, i int32
	var Y, x, Z, y, z, aa, ab, d, ac, o, ad, q, ae, af, j, ag int32
	var A, B, C, ah, ai, aj, ak, r, s, t, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	e = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	p = l0
	c = e
	u = e
	k = e
	v = e
	l = e
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	n = e
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	h = u
	i = v
h:
	Y = m.G1
	if h != 0 {
		goto i
	}
	x = 1
j:
	if x != 0 {
		goto k
	}
	B = h
	C = k
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(n == 2) != 0 {
		goto o
	}
p:
	ak = m.G1
	if ak == 0 {
		goto q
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
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = O
	c = N
	u = J
	k = K
	v = L
	l = I
	goto d
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = t
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 24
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
	n = V
	goto f
g:
	X = m.G0
	w = X - 16
	m.G0 = w
	h = base.B2i32(c < 0)
	i = w
	goto h
i:
	x = Y
	goto j
k:
	Z = m.G1
	y = 0
	if base.B2i32(Z == y)|base.B2i32(n == y) != 0 {
		goto r
	}
	d = h
s:
	ac = m.G1
	if ac != 0 {
		goto t
	}
	o = c + 1
u:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	j = o
w:
	ag = m.G1
	if ag == 0 {
		goto x
	}
	B = d
	C = j
	goto l
r:
	z = 1
	m.StepsLeft = b - 1
	aa = Fn4475(m, z, 16)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == z {
		r = h
		s = k
		t = 0
		goto a
	}
	d = aa
	goto s
t:
	o = k
	goto u
v:
	q = 1
	m.StepsLeft = b - 1
	ae = Fn4475(m, o, q)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == q {
		r = d
		s = o
		t = q
		goto a
	}
	j = ae
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	if l == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, j, l, c)
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(A)
	m.G0 = i + 16
	m.StepsLeft = b
	return d
m:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	goto n
o:
	m.StepsLeft = b - 1
	Fn4013(m, 16894700, i)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		r = B
		s = C
		t = 2
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn948(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, U, V, W, X, Y, i, Z, aa, ab, f, j, k, ac, ad, ae int32
	var af, ag, ah, ai, l, aj, y, n, ak, al, am, an, ao, d, ap, aq int32
	var ar, as, at, o, p, g, z, A, au, av, aw, ax, ay, az, aA, B int32
	var aB, aC, q, C, aD, aE, aF, r, s, aG, D, aH, aI, E, aJ, aK int32
	var aL, aM, aN, aO, aP, e, aQ, aR, aS, F, aT, c, aU, G, aV, H int32
	var aW, I, t, u, aX, aY, aZ, a0, a1, a2, a3, a4, v, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, J, K, bd, be, L, bf, bg, bh, bi, bj, bk int32
	var N, bl, bm, bn, bo, bp, O, P, bq, w, br, Q, R, S, T, bs int32
	var bt, bu, bv, bw, bx, x, by, bz, bA int32
	h = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	f = l0
	j = h
	k = h
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	l = h
g:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(l == y) != 0 {
		goto h
	}
	c = f
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	t = j
	u = k
k:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	w = u
m:
	br = m.G1
	if br == 0 {
		goto n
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
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f = Z
	j = aa
	k = ab
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = T
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = S
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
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
	n = 0
	ak = m.G1
	if ak == 2 {
		goto o
	}
	o = f
	p = 16
	g = 17313032
	z = n
	A = n
p:
	au = m.G1
	if au == 2 {
		goto q
	}
	B = n
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	r = z
	s = A
t:
	aG = m.G1
	D = 0
	if base.B2i32(aG == D)|base.B2i32(B == D) != 0 {
		goto u
	}
	E = g
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
		Q = f
		R = j
		S = k
		T = 0
		goto a
	}
	c = F
	goto i
o:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = ap
	p = aq
	g = ar
	z = at
	A = as
	goto p
x:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	F = 0
	goto b
q:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	B = aA
	goto r
s:
	aC = m.G0
	q = aC - 16
	m.G0 = q
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = C
	aD = *(*int32)(unsafe.Add(a, uint32(C+28)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+328)))
	r = aF
	s = q
	goto t
u:
	m.StepsLeft = b - 1
	aH = Fn4474(m, r, o, p, g)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto x
	}
	E = aH
	goto v
w:
	m.G0 = s + 16
	F = E
	goto b
j:
	G = c + 20
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	H = aV & 1
	if H != 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	I = aW
z:
	t = I
	u = H
	goto k
y:
	I = G
	goto z
l:
	aY = m.G1
	if aY == 2 {
		goto A
	}
	v = 0
B:
	a5 = m.G1
	a6 = m.G1
	if a6 == 2 {
		goto C
	}
	J = 0
D:
	if base.B2i32(a5 == 0)|base.B2i32(J == 0) != 0 {
		goto E
	}
	L = v
F:
	bf = m.G1
	if bf == 0 {
		O = L
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = 1
	bq = m.G1
	if bq == P {
		Q = c
		R = t
		S = u
		T = P
		goto a
	}
	w = O
	goto m
A:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	v = a4
	goto B
G:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + N
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = v
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + N
	O = 0
	goto c
C:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	J = bc
	goto D
E:
	K = 1
	m.StepsLeft = b - 1
	bd = Fn4475(m, K, 280)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == K {
		goto G
	}
	L = bd
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	*(*int32)(unsafe.Add(a, uint32(w)+256)) = c
	m.StepsLeft = b
	return c
}
func Fn989(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aV, aW, aX, aY, aZ, H, a0, a1, a2, l, I, i, a3, a4, a5 int32
	var a6, a7, a8, a9, c, ba, ah, q, bb, bc, bd, be, bf, r, bg, bh int32
	var bi, bj, n, ai, aj, ak, bk, bl, bm, bn, bo, bp, bq, J, br, bs int32
	var j, bt, K, L, N, bu, al, am, bv, bw, s, bx, O, by, bz, an int32
	var bA, ao, ap, bB, bC, bD, bE, bF, bG, t, bH, bI, bJ, aq, bK, P int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, u, bT, bU, bV, bW, bX, bY, bZ int32
	var Q, b0, ar, b1, b2, v, b3, b4, as, b5, at, b6, au, av, b7, b8 int32
	var b9, ca, cb, aw, cc, cd, ce, cf, cg, ax, ay, ch, d, ci, cj, ck int32
	var w, cl, cm, cn, co, cp, cq, az, cr, cs, x, R, ct, cu, cv, cw int32
	var cx, cy, cz, cA, aA, S, aB, cB, cC, aC, cD, cE, cF, cG, cH, cI int32
	var cJ, aD, cK, cL, cM, aE, cN, k, cO, aF, cP, cQ, o, cR, cS, cT int32
	var cU, cV, cW, T, cX, cY, cZ, U, V, y, c0, c1, c2, c3, c4, c5 int32
	var c6, W, c7, aG, c8, c9, z, da, aH, db, dc, aI, aJ, dd, de, df int32
	var dg, dh, di, X, dj, dk, dl, aK, dm, A, dn, do, dp, dq, dr, ds int32
	var dt, du, B, dv, dw, dx, dy, dz, dA, dB, Y, dC, aL, aM, dD, dE int32
	var C, dF, dG, aN, dH, aO, dI, aP, aQ, dJ, dK, dL, dM, dN, aR, dO int32
	var dP, dQ, dR, dS, aS, dT, Z, dU, dV, dW, dX, dY, dZ, aa, d0, d1 int32
	var d2, D, E, ab, d3, d4, d5, d6, d7, d8, d9, F, ea, aT, eb, ec int32
	var G, ed, aU, ee, ef, eg, eh, ei, ac, ad, ej, ek, el, em, en, eo int32
	var ae, ep, eq, er, es, e, f, g, h, et, eu, ev, ew, ex, ey, af int32
	var ez, eA, eB int32
	var ag int64
	_ = eg
	p = 0
	aV = m.G1
	if aV == 2 {
		goto m
	}
	l = p
	I = p
	i = p
n:
	a3 = m.G1
	if a3 == 2 {
		goto o
	}
	c = p
p:
	ba = m.G1
	ah = 0
	if base.B2i32(ba == ah)|base.B2i32(c == ah) != 0 {
		goto q
	}
	P = I
r:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(c == 1) != 0 {
		goto s
	}
	d = P
t:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(c == 2) != 0 {
		goto u
	}
	w = l
v:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(c == 3) != 0 {
		goto w
	}
	k = w
x:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(c == 4) != 0 {
		goto y
	}
	o = i
z:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(c == 5) != 0 {
		goto A
	}
	A = d
B:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(c == 6) != 0 {
		goto C
	}
	Z = k
D:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(c == 7) != 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
m:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	l = a2
	I = a0
	i = a1
	goto n
a:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = h
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(af))) = f
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = g
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	m.StepsLeft = b
	return
o:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	c = a9
	goto p
q:
	q = 0
	bb = m.G1
	if bb == 2 {
		goto G
	}
	n = 16787299
	ai = q
	aj = q
	ak = q
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	J = q
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	K = ai
	L = aj
	N = ak
L:
	bu = m.G1
	al = 0
	if base.B2i32(bu == al)|base.B2i32(J == al) != 0 {
		goto M
	}
	s = n
N:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(J == 1) != 0 {
		goto O
	}
	an = s
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bK = m.G1
	if bK == 1 {
		e = l
		f = I
		g = i
		h = 0
		goto a
	}
	P = aq
	goto r
G:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = bg
	ai = bj
	aj = bh
	ak = bi
	goto H
e:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ap
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	aq = 0
	goto d
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	J = bq
	goto J
K:
	bs = m.G0
	j = bs - 32
	m.G0 = j
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ag
	m.StepsLeft = b - 1
	bt = Fn9840(m, n)
	a = m.M
	b = m.StepsLeft
	K = j
	L = j + 8
	N = bt
	goto L
M:
	am = 0
	m.StepsLeft = b - 1
	bv = Fn7535(m, L, n, N, am)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		ao = n
		ap = am
		goto e
	}
	s = bv
	goto N
O:
	O = 1
	m.StepsLeft = b - 1
	by = Fn5739(m, s, O)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == O {
		ao = s
		ap = O
		goto e
	}
	an = by
	goto P
Q:
	m.G0 = K + 32
	aq = an
	goto d
s:
	bM = m.G1
	if bM == 2 {
		goto R
	}
	u = 16787306
S:
	bT = m.G1
	if bT == 2 {
		goto T
	}
	Q = 0
U:
	b0 = m.G1
	ar = 0
	if base.B2i32(b0 == ar)|base.B2i32(Q == ar) != 0 {
		goto V
	}
	v = u
W:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(Q == 1) != 0 {
		goto X
	}
	at = v
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = 1
	ch = m.G1
	if ch == ay {
		e = l
		f = P
		g = i
		h = ay
		goto a
	}
	d = ax
	goto t
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	u = bS
	goto S
g:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = av
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aw
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = au
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aw
	ax = 0
	goto f
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	Q = bZ
	goto U
V:
	m.StepsLeft = b - 1
	b1 = Fn7547(m, u)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		au = u
		av = 0
		goto g
	}
	v = b1
	goto W
X:
	m.StepsLeft = b - 1
	b4 = Fn8435(m, v)
	a = m.M
	b = m.StepsLeft
	as = 1
	b5 = m.G1
	if b5 == as {
		au = v
		av = as
		goto g
	}
	at = b4
	goto Y
Z:
	ax = at
	goto f
u:
	m.StepsLeft = b - 1
	cj = Fn7939(m, 16873872, 4)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		e = l
		f = d
		g = i
		h = 2
		goto a
	}
	w = cj
	goto v
w:
	cm = m.G1
	if cm == 2 {
		goto aa
	}
	x = d
	R = w
ab:
	ct = m.G1
	cu = m.G1
	if cu == 2 {
		goto ac
	}
	aA = 0
ad:
	if base.B2i32(ct == 0)|base.B2i32(aA == 0) != 0 {
		goto ae
	}
	aC = x
af:
	cD = m.G1
	if cD == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cN = m.G1
	if cN == 1 {
		e = w
		f = d
		g = i
		h = 3
		goto a
	}
	k = aE
	goto x
aa:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(az)))
	cs = *(*int32)(unsafe.Add(a, uint32(az)+4))
	x = cr
	R = cs
	goto ab
ah:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = S
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = x
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = R
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	aE = 0
	goto h
ac:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aA = cA
	goto ad
ae:
	S = 0
	aB = 1
	m.StepsLeft = b - 1
	cB = Fn8538(m, x, R, S, aB, S)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aB {
		goto ah
	}
	aC = cB
	goto af
ag:
	aE = aC
	goto h
y:
	aF = 4
	m.StepsLeft = b - 1
	cP = Fn7939(m, 16949652, aF)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		e = k
		f = d
		g = i
		h = aF
		goto a
	}
	o = cP
	goto z
A:
	cS = m.G1
	if cS == 2 {
		goto ai
	}
	U = d
	V = o
	y = k
aj:
	c0 = m.G1
	if c0 == 2 {
		goto ak
	}
	W = 0
al:
	c7 = m.G1
	aG = 0
	if base.B2i32(c7 == aG)|base.B2i32(W == aG) != 0 {
		goto am
	}
	z = y
an:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(W == 1) != 0 {
		goto ao
	}
ap:
	dc = m.G1
	if dc == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dm = m.G1
	if dm == 1 {
		e = k
		f = d
		g = o
		h = 5
		goto a
	}
	A = aK
	goto B
ai:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(T)))
	cY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = cX
	V = cY
	y = cZ
	goto aj
j:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aJ
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(X))) = U
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aI
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	aK = 0
	goto i
ak:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	W = c6
	goto al
am:
	m.StepsLeft = b - 1
	c8 = Fn3423(m, U, V, y)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aI = y
		aJ = 0
		goto j
	}
	z = c8
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8806(m, z)
	a = m.M
	b = m.StepsLeft
	aH = 1
	db = m.G1
	if db == aH {
		aI = z
		aJ = aH
		goto j
	}
	goto ap
aq:
	aK = z
	goto i
C:
	do = m.G1
	if do == 2 {
		goto ar
	}
	B = 17313100
as:
	dv = m.G1
	if dv == 2 {
		goto at
	}
	Y = 0
au:
	dC = m.G1
	aL = 0
	if base.B2i32(dC == aL)|base.B2i32(Y == aL) != 0 {
		goto av
	}
	C = B
aw:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(Y == 1) != 0 {
		goto ax
	}
	aO = C
ay:
	dI = m.G1
	if dI == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dT = m.G1
	if dT == 1 {
		e = k
		f = A
		g = o
		h = 6
		goto a
	}
	Z = aS
	goto D
ar:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	B = du
	goto as
l:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aQ
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + aR
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = aP
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + aR
	aS = 0
	goto k
at:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	Y = dB
	goto au
av:
	aM = 0
	m.StepsLeft = b - 1
	dD = Fn4470(m, aM, B, 17213192)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		aP = B
		aQ = aM
		goto l
	}
	C = dD
	goto aw
ax:
	m.StepsLeft = b - 1
	dG = Fn6077(m, C)
	a = m.M
	b = m.StepsLeft
	aN = 1
	dH = m.G1
	if dH == aN {
		aP = C
		aQ = aN
		goto l
	}
	aO = dG
	goto ay
az:
	aS = aO
	goto k
E:
	dV = m.G1
	if dV == 2 {
		goto aA
	}
	D = A
	E = 16909913
	ab = Z
aB:
	d3 = m.G1
	if d3 == 2 {
		goto aC
	}
	F = 0
aD:
	ea = m.G1
	aT = 0
	if base.B2i32(ea == aT)|base.B2i32(F == aT) != 0 {
		goto aE
	}
	G = E
aF:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(F == 1) != 0 {
		goto aG
	}
aH:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(F == 2) != 0 {
		goto aI
	}
aJ:
	ei = m.G1
	if ei == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	es = m.G1
	if es == 1 {
		e = Z
		f = A
		g = o
		h = 7
		goto a
	}
	goto F
aA:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	D = d0
	E = d1
	ab = d2
	goto aB
c:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ad
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = D
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	goto b
aC:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	F = d9
	goto aD
aE:
	m.StepsLeft = b - 1
	eb = Fn7940(m, E)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		ac = E
		ad = 0
		goto c
	}
	G = eb
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn8498(m, D)
	a = m.M
	b = m.StepsLeft
	aU = 1
	ee = m.G1
	if ee == aU {
		ac = G
		ad = aU
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	eg = Fn8501(m, D, G, ab)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		ac = G
		ad = 2
		goto c
	}
	goto aJ
	goto b
}
func Fn1271(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, n, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, o int32
	var z, ab, A, ac, ad, ae, B, af, l, ag, ah, C, h, i, ai, D int32
	var aj, ak, E, F, G, al, am, p, an, ao, ap, q, r, s, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = j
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
	f = e
	g = d
	y = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(k == A) != 0 {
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
	h = f
	i = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = c
	F = h
	G = i
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	p = E
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 2) != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = N
	e = P
	v = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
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
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17924504 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17924504)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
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
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag&1 == 0 {
		E = l
		F = f
		G = g
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+64))
	C = 1
	m.StepsLeft = b
	return ah<<(uint(C)%32) | C
B:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = af
	goto C
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16848381)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		q = c
		r = h
		s = i
		t = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		q = p
		r = F
		s = G
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1273(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, l, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, n int32
	var z, ab, A, ac, ad, ae, B, af, C, o, h, i, ag, D, ah, ai int32
	var E, F, G, aj, ak, p, al, am, an, q, r, s, t, ao, ap, aq int32
	var ar, as, at, u, au, av, aw int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = j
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
	f = e
	g = d
	y = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(k == A) != 0 {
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
	h = f
	i = g
a:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	E = c
	F = h
	G = i
u:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	p = E
w:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(k == 2) != 0 {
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
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = N
	e = P
	v = O
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = t
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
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
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	n = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17924504 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if z != 0 {
		n = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17924504)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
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
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	C = af
C:
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	if o&1 == 0 {
		E = o
		F = f
		G = g
		goto u
	}
	m.StepsLeft = b
	return o << 29 >> 31 & 6
B:
	C = B
	goto C
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16848381)
	a = m.M
	b = m.StepsLeft
	D = 1
	ah = m.G1
	if ah == D {
		q = c
		r = h
		s = i
		t = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ak = *(*int32)(unsafe.Add(a, _consts[25]))
	p = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		q = p
		r = F
		s = G
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1290(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aw, ax, ay, az, aA, v, aB, aC, aD, h, w, x, aE, aF, aG int32
	var aH, aI, aJ, aK, e, aL, U, y, aM, aN, aO, aP, aQ, f, aR, aS int32
	var aT, aU, aV, z, A, i, V, W, aW, aX, aY, aZ, a0, a1, a2, X int32
	var a3, a4, B, Y, a5, a6, a7, C, D, a8, Z, a9, ba, aa, bb, bc int32
	var bd, be, bf, bg, bh, g, bi, bj, bk, ab, bl, d, bm, ac, bn, ad int32
	var bo, j, c, E, bp, F, bq, br, bs, bt, bu, ae, bv, bw, af, G int32
	var bx, by, bz, bA, bB, bC, bD, ag, bE, bF, H, bG, ah, bH, bI, k int32
	var bJ, ai, bK, bL, I, J, bM, bN, bO, bP, bQ, bR, aj, bS, bT, bU int32
	var ak, al, bV, l, bW, bX, n, bY, am, bZ, b0, b1, b2, b3, b4, b5 int32
	var an, b6, b7, b8, b9, ca, cb, cc, ao, cd, ce, o, cf, ap, cg, ch int32
	var K, ci, cj, ck, cl, cm, cn, aq, co, cp, cq, cr, cs, ar, ct, L int32
	var cu, cv, cw, cx, cy, cz, N, cA, cB, cC, p, O, P, cD, cE, cF int32
	var cG, cH, cI, cJ, Q, cK, as, cL, cM, cN, at, cO, cP, au, cQ, cR int32
	var cS, cT, cU, cV, R, cW, cX, cY, cZ, c0, q, r, s, t, c1, c2 int32
	var c3, c4, c5, c6, S, c7, c8, c9 int32
	var av, T int64
	_ = cN
	u = 0
	aw = m.G1
	if aw == 2 {
		goto g
	}
	h = l0
	w = u
	x = u
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	e = u
j:
	aL = m.G1
	U = 0
	if base.B2i32(aL == U)|base.B2i32(e == U) != 0 {
		goto k
	}
	d = x
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	c = h
	E = w
n:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	l = E
p:
	bW = m.G1
	if bW == 0 {
		goto q
	}
	n = c
r:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
	L = l
t:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
v:
	c0 = m.G1
	if c0 == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	h = aB
	w = aD
	x = aC
	goto h
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = t
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = r
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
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
	e = aK
	goto j
k:
	y = 0
	aM = m.G1
	if aM == 2 {
		goto x
	}
	z = h
	A = 80
	i = 17924504
	V = y
	W = y
y:
	aW = m.G1
	if aW == 2 {
		goto z
	}
	X = y
A:
	a3 = m.G1
	if a3 == 0 {
		goto B
	}
	C = V
	D = W
C:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(X == Z) != 0 {
		goto D
	}
	aa = i
E:
	bb = m.G1
	if bb == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = m.G1
	if bl == 1 {
		q = h
		r = w
		s = x
		t = 0
		goto a
	}
	d = ab
	goto l
x:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = aR
	A = aS
	i = aT
	V = aV
	W = aU
	goto y
G:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
	ab = 0
	goto b
z:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	X = a2
	goto A
B:
	a4 = m.G0
	B = a4 - 16
	m.G0 = B
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	a5 = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+328)))
	C = a7
	D = B
	goto C
D:
	m.StepsLeft = b - 1
	a9 = Fn4474(m, C, z, A, i)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto G
	}
	aa = a9
	goto E
F:
	m.G0 = D + 16
	ab = aa
	goto b
m:
	ac = d + 20
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ad = bn & 1
	if ad == 0 {
		goto H
	}
	j = ac
I:
	av = 8589934592
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(j))) = av
	c = j
	E = ad
	goto n
H:
	bo = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = bo
	goto I
o:
	F = 0
	bq = m.G1
	if bq == 2 {
		goto J
	}
	af = F
	G = F
K:
	bx = m.G1
	if bx == 2 {
		goto L
	}
	ag = F
M:
	bE = m.G1
	if bE == 0 {
		goto N
	}
	H = af
O:
	bG = m.G1
	ah = 0
	if base.B2i32(bG == ah)|base.B2i32(ag == ah) != 0 {
		goto P
	}
	k = G
Q:
	bJ = m.G1
	if bJ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = 1
	bV = m.G1
	if bV == al {
		q = c
		r = E
		s = d
		t = al
		goto a
	}
	l = ak
	goto p
J:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 8
	bu = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(ae)))
	bw = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = bv
	G = bw
	goto K
S:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = G
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	ak = 0
	goto c
L:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ag = bD
	goto M
N:
	bF = *(*int32)(unsafe.Add(a, _consts[26]))
	H = bF
	goto O
P:
	m.StepsLeft = b - 1
	bH = Fn4473(m, H, 24, 18084512)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto S
	}
	k = bH
	goto Q
R:
	ai = k + 20
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if bK&1 == 0 {
		goto T
	}
	I = ai
U:
	J = I + 16
	*(*int32)(unsafe.Add(a, uint32(I+20))) = J
	*(*int32)(unsafe.Add(a, uint32(J))) = J
	ak = k
	goto c
T:
	bL = *(*int32)(unsafe.Add(a, uint32(ai)))
	I = bL
	goto U
q:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 919
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 920
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 17924580
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	bX = *(*int32)(unsafe.Add(a, _consts[27]))
	n = bX
	goto r
s:
	am = 0
	bZ = m.G1
	if bZ == 2 {
		goto V
	}
	an = am
W:
	b6 = m.G1
	if b6 == 2 {
		goto X
	}
	ao = am
Y:
	cd = m.G1
	if cd == 0 {
		goto Z
	}
	o = an
aa:
	cf = m.G1
	ap = 0
	if base.B2i32(cf == ap)|base.B2i32(ao == ap) != 0 {
		goto ab
	}
	K = o
ac:
	ci = m.G1
	if ci == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ct = m.G1
	if ct == 1 {
		q = n
		r = l
		s = d
		t = 2
		goto a
	}
	L = ar
	goto t
V:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	an = b5
	goto W
ae:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aq
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = o
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aq
	ar = 0
	goto d
X:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ao = cc
	goto Y
Z:
	ce = *(*int32)(unsafe.Add(a, _consts[28]))
	o = ce
	goto aa
ab:
	m.StepsLeft = b - 1
	cg = Fn4463(m, o, 8, 40)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ae
	}
	K = cg
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(K+12))) = 2
	ar = K
	goto d
u:
	cv = m.G1
	if cv == 2 {
		goto af
	}
	p = d
	O = n
	P = L
ag:
	cD = m.G1
	if cD == 2 {
		goto ah
	}
	Q = 0
ai:
	cK = m.G1
	as = 0
	if base.B2i32(cK == as)|base.B2i32(Q == as) != 0 {
		goto aj
	}
ak:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(Q == 1) != 0 {
		goto al
	}
am:
	cP = m.G1
	if cP == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cZ = m.G1
	if cZ == 1 {
		q = n
		r = L
		s = d
		t = 3
		goto a
	}
	goto v
af:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(N)))
	cB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(N)+8))
	p = cA
	O = cB
	P = cC
	goto ag
f:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = au
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(R))) = p
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	goto e
ah:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	Q = cJ
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn8498(m, p)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		au = 0
		goto f
	}
	goto ak
al:
	m.StepsLeft = b - 1
	cN = Fn8501(m, p, O, P)
	a = m.M
	b = m.StepsLeft
	at = 1
	cO = m.G1
	if cO == at {
		au = at
		goto f
	}
	goto am
w:
	m.StepsLeft = b
	return d
}
func Fn1341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aq, ar, as, at, au, s, av, aw, ax, ay, t, c, E, T, az int32
	var aA, aB, aC, aD, aE, aF, u, aG, aH, U, i, aI, V, v, aJ, aK int32
	var aL, aM, aN, F, aO, aP, aQ, d, j, W, aR, aS, aT, aU, aV, aW int32
	var aX, k, aY, e, aZ, a0, X, Y, Z, f, g, a1, G, aa, a2, ab int32
	var a3, a4, a5, ac, a6, l, ad, n, o, a7, ae, a8, a9, af, H, I int32
	var ba, bb, w, bc, bd, be, ag, ah, ai, bf, bg, J, bh, bi, bj, x int32
	var y, z, A, bk, bl, bm, bn, bo, bp, K, bq, br, bs, aj, bt, h int32
	var bu, p, bv, q, bw, ak, bx, al, by, r, am, L, bz, bA, an, bB int32
	var ao, N, B, bC, O, bD, ap, bE, bF, bG, P, Q, R, S, bH, bI int32
	var bJ, bK, bL, bM, C, bN, bO, bP int32
	D = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	t = l0
	c = l1
	E = D
	T = D
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	u = D
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	i = T
l:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(u == V) != 0 {
		goto m
	}
	h = t
n:
	bu = m.G1
	if bu != 0 {
		goto o
	}
	p = base.B2i32(c == 0)
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	L = p
r:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	ao = c
t:
	N = L
	B = ao
e:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	O = B
v:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(u == 2) != 0 {
		goto w
	}
x:
	bF = m.G1
	if bF == 0 {
		goto y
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
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = av
	c = ay
	E = aw
	T = ax
	goto h
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = S
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = P
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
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
	u = aF
	goto j
k:
	aH = m.G0
	U = aH - 16
	m.G0 = U
	i = U
	goto l
m:
	v = 0
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	d = t
	j = v
	W = v
A:
	aR = m.G1
	if aR == 2 {
		goto B
	}
	k = v
C:
	aY = m.G1
	if aY != 0 {
		goto D
	}
	e = base.B2i32(d == 0)
E:
	aZ = m.G1
	if aZ == 0 {
		goto F
	}
	Z = v
	f = j
	g = e
G:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
I:
	a2 = m.G1
	ab = 0
	if base.B2i32(a2 == ab)|base.B2i32(k == ab) != 0 {
		goto J
	}
K:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	n = f
	o = g
d:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto O
	}
P:
	a9 = m.G1
	if a9 == 0 {
		goto Q
	}
	af = d
	H = n
	I = o
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	w = af
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	ag = w
	ah = H
	ai = I
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
	J = ag
Z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 3) != 0 {
		goto aa
	}
ab:
	bj = m.G1
	if bj == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = m.G1
	if bt == 1 {
		P = t
		Q = c
		R = E
		S = 0
		goto c
	}
	h = aj
	goto n
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d = aO
	j = aQ
	W = aP
	goto A
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = A
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(K))) = x
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = y
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	aj = 0
	goto f
B:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	k = aX
	goto C
D:
	e = W
	goto E
F:
	if e != 0 {
		n = j
		o = e
		goto d
	}
	if d&3 != 0 {
		n = j
		o = e
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0&31 != 12 {
		n = j
		o = e
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = X & -2
	Z = Y
	f = X
	g = Y
	goto G
H:
	G = Z
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 17924592 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if aa != 0 {
		G = aa
		goto ad
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17924592)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		x = d
		y = f
		z = g
		A = 0
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ac = d + 20
	if f&1 == 0 {
		goto ae
	}
	l = ac
af:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if ad&1 == 0 {
		af = l
		H = f
		I = g
		goto R
	}
	if ad&64 != 0 {
		ag = l
		ah = f
		ai = g
		goto X
	}
	aj = l
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	l = a6
	goto af
O:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16879315)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a8 = m.G1
	if a8 == ae {
		x = d
		y = n
		z = o
		A = ae
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bb = *(*int32)(unsafe.Add(a, _consts[29]))
	w = bb
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16848438, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		x = w
		y = H
		z = I
		A = 2
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bg = *(*int32)(unsafe.Add(a, _consts[30]))
	J = bg
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		x = J
		y = ah
		z = ai
		A = 3
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	p = E
	goto p
q:
	if p != 0 {
		r = p
		goto b
	}
	if c&3 != 0 {
		r = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&31 != 5 {
		r = q
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw <= 0 {
		r = q
		goto b
	}
	ak = c + 16
	if q&8192 != 0 {
		goto ag
	}
	al = ak
ah:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	N = q
	B = by
	goto e
b:
	am = 1
	if c&am != 0 {
		N = r
		B = c >> (uint(am) % 32)
		goto e
	}
	L = r
	goto r
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bx
	goto ah
s:
	m.StepsLeft = b - 1
	bA = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	bB = m.G1
	if bB == an {
		P = h
		Q = c
		R = L
		S = an
		goto c
	}
	ao = bA
	goto t
u:
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(B)
	O = i + 15
	goto v
w:
	ap = 1
	m.StepsLeft = b - 1
	Fn1382(m, h, O, ap)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == ap {
		P = h
		Q = O
		R = N
		S = 2
		goto c
	}
	goto x
y:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+124))
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = bG + 1
	m.G0 = i + 16
	m.StepsLeft = b
	return 2
}
func Fn1500(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, J, K, L, N, l, O, P, Q, c, e, w, R, S, T int32
	var U, V, W, X, k, Y, d, Z, aa, x, y, f, g, z, ab, n int32
	var A, ac, B, ad, ae, af, C, o, p, ag, ah, ai, D, h, i, aj int32
	var E, ak, al, F, G, H, am, an, q, ao, ap, aq, r, s, t, u int32
	var ar, as, at, au, av, aw, v, ax, ay, az int32
	j = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	e = j
	w = j
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	k = j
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
	f = e
	g = d
	z = j
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
l:
	ac = m.G1
	B = 0
	if base.B2i32(ac == B)|base.B2i32(k == B) != 0 {
		goto m
	}
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	h = f
	i = g
a:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	al = m.G1
	if al == 0 {
		goto t
	}
	F = c
	G = h
	H = i
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	q = F
w:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	aq = m.G1
	if aq == 0 {
		goto z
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
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = O
	e = Q
	w = P
	goto d
b:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = u
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 12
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
	d = w
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 != 12 {
		h = e
		i = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	f = x
	g = y
	z = y
	goto j
k:
	n = z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17924852 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if A != 0 {
		n = A
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17924852)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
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
	if f&1 == 0 {
		goto B
	}
	p = C
C:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ag == ai {
		goto D
	}
	D = 0
E:
	m.StepsLeft = b
	return D
B:
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	if o == 0 {
		F = o
		G = f
		H = g
		goto u
	}
	p = o
	goto C
D:
	D = 6
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828834)
	a = m.M
	b = m.StepsLeft
	E = 1
	ak = m.G1
	if ak == E {
		r = c
		s = h
		t = i
		u = E
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	an = *(*int32)(unsafe.Add(a, _consts[31]))
	q = an
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, q, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		r = q
		s = G
		t = H
		u = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1617(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aU, aV, aW, aX, aY, h, aZ, a0, a1, a2, a3, c, P, Q, s int32
	var t, a4, a5, a6, a7, a8, a9, ba, i, bb, ah, d, bc, bd, be, bf int32
	var bg, j, bh, bi, bj, bk, bl, ai, aj, ak, R, u, bm, bn, bo, bp int32
	var bq, br, bs, v, bt, bu, al, bv, bw, k, w, x, bx, am, by, an int32
	var bz, bA, S, bB, y, bC, ao, z, bD, bE, ap, bF, l, bG, aq, ar int32
	var T, U, bH, bI, bJ, as, bK, at, bL, V, W, X, Y, bM, bN, bO int32
	var bP, bQ, bR, n, bS, bT, bU, au, bV, e, bW, bX, A, bY, av, aw int32
	var ax, ay, f, o, bZ, b0, b1, p, b2, b3, B, b4, b5, b6, b7, b8 int32
	var C, b9, ca, cb, cc, D, Z, aa, ab, cd, ce, cf, cg, ch, ci, cj int32
	var ac, ck, cl, E, cm, az, aA, cn, co, q, cp, cq, cr, cs, ad, ae int32
	var af, ct, cu, aB, cv, aC, cw, aD, aE, aF, aG, aH, cx, cy, cz, cA int32
	var cB, cC, F, cD, cE, cF, aI, aJ, cG, aK, G, cH, cI, cJ, cK, aL int32
	var H, aM, aN, aO, aP, aQ, aR, aS, aT, cL, cM, ag, cN, cO, cP, cQ int32
	var I, J, K, L, N, O, cR, cS, cT, cU, cV, cW, r, cX, cY, cZ int32
	_, _ = cI, cO
	g = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	c = l0
	P = g
	Q = g
	s = g
	t = g
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	i = g
i:
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(i == ah) != 0 {
		goto j
	}
	e = Q
k:
	bW = m.G1
	if bW == 0 {
		goto l
	}
	A = P
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	aw = s
	ax = t
o:
	ay = A
	f = aw
	o = ax
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	p = ay
r:
	b2 = m.G1
	if b2|p != 0 {
		goto s
	}
	G = 2
t:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	cK = m.G1
	if cK == 0 {
		goto w
	}
	aO = G
	aP = f
	aQ = o
x:
	aR = aO
	aS = aP
	aT = aQ
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
	ag = c
A:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = aZ
	P = a2
	Q = a3
	s = a0
	t = a1
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = O
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = N
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	m.StepsLeft = b
	return 0
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = ba
	goto i
j:
	d = 0
	bc = m.G1
	if bc == 2 {
		goto E
	}
	ai = d
	aj = d
	ak = d
	R = d
	u = d
F:
	bm = m.G1
	if bm == 2 {
		goto G
	}
	v = d
H:
	bt = m.G1
	if bt == 0 {
		goto I
	}
	k = ai
	w = aj
	x = ak
J:
	bx = m.G1
	if w != 0 {
		goto K
	}
	am = 1
L:
	if am != 0 {
		goto M
	}
	y = k
N:
	bC = m.G1
	if bC == 0 {
		goto O
	}
	z = w
P:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(v == 1) != 0 {
		goto Q
	}
	l = y
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	T = z
	U = u
T:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(v == 2) != 0 {
		goto U
	}
	as = R
V:
	bK = m.G1
	if bK == 0 {
		goto W
	}
X:
	at = l
Y:
	bL = m.G1
	if bL == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bV = m.G1
	if bV == 1 {
		I = c
		J = P
		K = Q
		L = s
		N = t
		O = 0
		goto a
	}
	e = au
	goto k
E:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ai = bh
	aj = bi
	ak = bj
	R = bl
	u = bk
	goto F
b:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = Y
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	au = 0
	goto c
G:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	v = bs
	goto H
I:
	bu = m.G0
	al = bu - 16
	m.G0 = al
	bv = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	bw = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	k = bv
	w = base.B2i32(bw == 0)
	x = al
	goto J
K:
	am = bx
	goto L
M:
	by = m.G1
	an = 0
	if base.B2i32(by == an)|base.B2i32(v == an) != 0 {
		goto aa
	}
	S = k
ab:
	bB = m.G1
	if bB == 0 {
		at = S
		goto Y
	}
	y = S
	goto N
aa:
	m.StepsLeft = b - 1
	bz = Fn4463(m, k, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		V = k
		W = w
		X = u
		Y = 0
		goto b
	}
	S = bz
	goto ab
O:
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ao
	z = ao
	goto P
Q:
	m.StepsLeft = b - 1
	bE = Fn4462(m, z, y, 7, 24)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bF = m.G1
	if bF == ap {
		V = y
		W = z
		X = u
		Y = ap
		goto b
	}
	l = bE
	goto R
S:
	aq = l + 20
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = l + 12
	*(*int64)(unsafe.Add(a, uint32(ar))) = 0
	T = aq
	U = ar
	goto T
U:
	m.StepsLeft = b - 1
	bI = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		V = l
		W = T
		X = U
		Y = 2
		goto b
	}
	as = bI
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = as
	goto X
Z:
	m.G0 = x + 16
	au = at
	goto c
l:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = base.B2i32(bX <= 0)
	goto m
n:
	if A != 0 {
		aR = A
		aS = s
		aT = t
		goto y
	}
	av = 0
	aw = av
	ax = av
	goto o
q:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(f+b0)))
	p = b1
	goto r
s:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 1) != 0 {
		goto ac
	}
	aK = p
ad:
	G = aK
	goto t
ac:
	B = 0
	b4 = m.G1
	if b4 == 2 {
		goto ae
	}
	D = p
	Z = B
	aa = B
	ab = B
af:
	cd = m.G1
	if cd == 2 {
		goto ag
	}
	ac = B
ah:
	ck = m.G1
	if ck == 0 {
		goto ai
	}
	E = D
aj:
	cm = m.G1
	az = 0
	if base.B2i32(cm == az)|base.B2i32(ac == az) != 0 {
		goto ak
	}
al:
	co = m.G1
	if co == 0 {
		goto am
	}
	q = E
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	ad = Z
	ae = aa
	af = ab
ap:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ac == 1) != 0 {
		goto aq
	}
	aC = q
ar:
	cw = m.G1
	if cw == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = 1
	cG = m.G1
	if cG == aJ {
		I = c
		J = p
		K = e
		L = f
		N = o
		O = aJ
		goto a
	}
	aK = aI
	goto ad
ae:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = b9
	Z = cc
	aa = ca
	ab = cb
	goto af
e:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aH
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aE
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	aI = 0
	goto d
ag:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ac = cj
	goto ah
ai:
	if D != 0 {
		q = D
		goto an
	}
	cl = *(*int32)(unsafe.Add(a, _consts[31]))
	E = cl
	goto aj
ak:
	aA = 0
	m.StepsLeft = b - 1
	Fn3993(m, E, 16845420, aA)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aD = E
		aE = Z
		aF = aa
		aG = ab
		aH = aA
		goto e
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cq = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	cr = Fn9840(m, q)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, _consts[33]))
	ad = cr
	ae = cs
	af = cq
	goto ap
aq:
	m.StepsLeft = b - 1
	cu = Fn7527(m, af, q, ad, ae)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cv = m.G1
	if cv == aB {
		aD = q
		aE = ad
		aF = ae
		aG = af
		aH = aB
		goto e
	}
	aC = cu
	goto ar
as:
	aI = aC
	goto d
u:
	m.StepsLeft = b - 1
	cI = Fn3077(m, e, G)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		I = c
		J = G
		K = e
		L = f
		N = o
		O = 2
		goto a
	}
	goto v
w:
	aL = f + 4
	H = o + 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = base.B2i32(H < aM)
	if H < aM {
		ay = aN
		f = aL
		o = H
		goto p
	}
	aO = aN
	aP = aL
	aQ = H
	goto x
z:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = cM
	goto A
B:
	m.StepsLeft = b - 1
	cO = Fn3077(m, ag, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		I = ag
		J = aR
		K = e
		L = aS
		N = aT
		O = 3
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return 2
}
func Fn1681(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var k, l, d, n, o, p, q, e, r, s, N, t, u, v, w, x int32
	var y int32
	var O, P, z, A, Q, f, B, c, g, b, C, D, h, E, F, G int64
	var H, I, i, J, j, K, L int64
	if l0 < 0 {
		goto b
	}
	if uint32(l0) <= 26 {
		goto c
	}
	p = 27
	q = base.I32_div_u_s(l0, p)
	e = q + 13
	z = *(*int64)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[34])))
	r = l0 - q*p
	if r != 0 {
		u = r
		f = z
		v = e
		goto a
	}
	A = z
	s = e
d:
	N = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	return A
a:
	B = *(*int64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[35])))
	c = 4294967295
	g = B & c
	b = 32
	C = int64(uint64(f) >> (uint(b) % 64))
	D = g * C
	h = int64(uint64(B) >> (uint(b) % 64))
	E = f & c
	F = h * E
	G = E * g
	H = int64(*(*uint32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[36]))))
	I = h * H
	i = D&c + F&c + int64(uint64(G)>>(uint(b)%64)) + int64(uint64(I)>>(uint(b)%64)) + int64(uint64(G&c+I&c+int64(uint64(g*H)>>(uint(b)%64)))>>(uint(b)%64))
	w = base.I32_wrap_i64(i)
	J = h * C
	j = J&c + int64(uint64(D)>>(uint(b)%64)) + int64(uint64(F)>>(uint(b)%64)) + J&-4294967296 + int64(uint64(i)>>(uint(b)%64))
	if 0 <= j {
		goto e
	}
	L = j
	y = w
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	return L
g:
	t = 12 - d
	Q = *(*int64)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[34])))
	u = 27 - n
	f = Q
	v = t
	goto a
b:
	if l0 == -1 {
		goto h
	}
	k = 0 - l0
	l = 27
	d = base.I32_div_u_s(k, l)
	n = k - d*l
	if n != 0 {
		goto g
	}
	o = 13 - d
	O = *(*int64)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[34])))
	A = O
	s = o
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -858993460
	return -3689348814741910324
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	P = *(*int64)(unsafe.Add(a, uint32(l0<<3)+uint32(_consts[35])))
	return P
e:
	K = 1
	x = 1
	L = int64(uint64(i)>>31)&K | j<<(uint(K)%64)
	y = w<<(uint(x)%32) | x
	goto f
}
func Fn1802(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, D, E, F, G, H, n, I, J, d, g, K, L, N, O, P int32
	var Q, R, h, S, T, o, U, e, p, q, V, r, W, X, Y, Z int32
	var aa, i, ab, s, ac, c, j, ad, ae, af, ag, t, ah, u, k, ai int32
	var v, aj, ak, w, x, f, al, y, z, A, B, am, an, ao, ap, aq int32
	var ar, C, as, at, au int32
	l = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	d = l0
	g = l
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	h = l
f:
	S = m.G1
	T = m.G1
	if T != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	e = o
	p = base.B2i32(U&144 == 0)
h:
	if p != 0 {
		goto i
	}
	q = 1
j:
	if q != 0 {
		goto k
	}
l:
	Z = m.G1
	if Z == 0 {
		goto m
	}
n:
	i = e
o:
	ab = m.G1
	if ab == 0 {
		goto p
	}
	c = d
	j = i
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	k = j
s:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
a:
	m.StepsLeft = b
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = I
	g = J
	goto d
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = B
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 8
	m.StepsLeft = b
	return
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	h = R
	goto f
g:
	e = g
	p = g
	goto h
i:
	q = S
	goto j
k:
	V = m.G1
	r = 0
	if base.B2i32(V == r)|base.B2i32(h == r) != 0 {
		goto w
	}
x:
	X = m.G1
	if X == 0 {
		goto y
	}
	goto l
w:
	m.StepsLeft = b - 1
	Fn1730(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		z = d
		A = e
		B = 0
		goto b
	}
	goto x
y:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	i = Y
	goto o
m:
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(aa)
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 7
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+83)))
	c = s
	j = ac
	goto q
r:
	if j != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if ae != 0 {
		goto a
	}
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < ag {
		goto z
	}
A:
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(t)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ah + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if u == t {
		goto a
	}
	k = u
	goto s
z:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto A
t:
	m.StepsLeft = b - 1
	Fn1725(m, k, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	v = 1
	aj = m.G1
	if aj == v {
		z = c
		A = k
		B = v
		goto b
	}
	goto u
v:
	w = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 7
	x = *(*int32)(unsafe.Add(a, uint32(w)+164))
	if x == 0 {
		goto a
	}
	f = x
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 7
	al = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = al + 1
	y = *(*int32)(unsafe.Add(a, uint32(f)+164))
	if y != 0 {
		f = y
		goto B
	}
	goto a
	goto a
}
func Fn1820(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, D, E, F, G, H, f, I, J, K, L, g, d, p, q, N int32
	var O, P, Q, R, S, T, l, U, V, h, b, W, X, i, Y, r int32
	var Z, s, aa, ab, ac, ad, ae, t, n, af, ag, e, ah, u, ai, aj int32
	var v, ak, w, al, am, x, an, y, z, o, ao, ap, aq, ar, A, B int32
	var C, as, at, au, av, aw, ax, j, ay, az, aA int32
	k = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	g = l0
	d = l1
	p = k
	q = k
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	l = k
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	h = p
	b = q
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	i = g
j:
	Y = m.G1
	if i != 0 {
		goto k
	}
	r = 1
l:
	if r != 0 {
		goto m
	}
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
a:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	n = i
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	e = h
s:
	ah = m.G1
	if e != 0 {
		goto t
	}
	u = 1
u:
	if u != 0 {
		goto v
	}
	x = e
w:
	an = m.G1
	if an == 0 {
		goto x
	}
	z = x
y:
	o = z
z:
	ao = m.G1
	if ao == 0 {
		goto A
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
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = I
	d = J
	p = L
	q = K
	goto d
b:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = C
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 16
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
	l = T
	goto f
g:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = base.B2i32(0 < d)
	b = V
	goto h
i:
	if h != 0 {
		n = g
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	i = base.B2i32(X&144 == 0)
	goto j
k:
	r = Y
	goto l
m:
	Z = m.G1
	s = 0
	if base.B2i32(Z == s)|base.B2i32(l == s) != 0 {
		goto B
	}
C:
	ab = m.G1
	if ab == 0 {
		goto a
	}
	goto n
B:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		A = i
		B = h
		C = 0
		goto b
	}
	goto C
o:
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ad)
	goto a
p:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	m.StepsLeft = c
	return t
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = base.B2i32(d <= ag)
	goto s
t:
	u = ah
	goto u
v:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	w = e
E:
	al = m.G1
	if al == 0 {
		goto F
	}
	x = w
	goto w
D:
	m.StepsLeft = c - 1
	aj = Fn1726(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	v = 1
	ak = m.G1
	if ak == v {
		A = n
		B = e
		C = v
		goto b
	}
	w = aj
	goto E
F:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = am
	goto z
x:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = y
	goto y
A:
	ap = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if o == 0 {
		goto G
	}
	if d != 0 {
		goto H
	}
I:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c
	return ar
G:
	m.StepsLeft = c
	return 0
H:
	base.MemoryFill(m, o, int32(0), d)
	goto I
}
func Fn1861(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, B, C, D, E, F, f, G, H, I, J, K, j, d, c, g int32
	var q, L, N, O, P, Q, R, S, n, T, r, U, k, s, V, W int32
	var o, X, t, Y, Z, h, aa, u, ab, ac, v, e, p, ad, ae, af int32
	var w, ag, ah, ai, aj, ak, x, y, z, A, al, am, an, ao, ap, aq int32
	var i, ar, as, at int32
	l = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	j = l0
	d = l1
	c = l2
	g = -1
	q = l
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	n = l
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	k = q
	s = l
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	o = j
j:
	X = m.G1
	t = 0
	if base.B2i32(X == t)|base.B2i32(n == t) != 0 {
		goto k
	}
l:
	Z = m.G1
	if Z == 0 {
		goto m
	}
	h = o
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	e = g
	p = k
p:
	ad = m.G1
	if ad|p == 0 {
		goto q
	}
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
a:
	m.StepsLeft = b
	return
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 20
	F = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	j = G
	d = I
	c = J
	g = H
	q = K
	goto d
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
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
	n = S
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	k = r
	s = base.B2i32(U == 0)
	goto h
i:
	if s != 0 {
		h = j
		goto n
	}
	W = base.B2i32(c == -12)
	if c == -12 {
		goto a
	}
	o = W
	goto j
k:
	m.StepsLeft = b - 1
	Fn1862(m, k, c, d)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		x = o
		y = g
		z = k
		A = 0
		goto b
	}
	goto l
m:
	m.StepsLeft = b
	return
o:
	u = 0
	ab = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if g < u {
		goto x
	}
	v = g
y:
	e = ab + v*20
	p = base.B2i32(u <= c)
	goto p
x:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+108))
	v = ac - 1
	goto y
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ae == 0 {
		goto v
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn1848(m, h, e, d, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	ag = m.G1
	if ag == w {
		x = h
		y = e
		z = p
		A = w
		goto b
	}
	goto t
u:
	m.StepsLeft = b
	return
w:
	if c == -3 {
		goto z
	}
	if d == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	if c != -12 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak + 1
	goto a
z:
	aj = 253
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	m.StepsLeft = b
	return
}
func Fn1881(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, W, X, Y, Z, aa, n, ab, ac, ad, ae, g, c, I, x, af int32
	var ag, ah, ai, aj, ak, al, o, am, an, p, ao, h, ap, q, J, K int32
	var aq, y, L, z, i, r, ar, N, as, at, j, au, k, O, P, av int32
	var l, aw, s, Q, R, ax, A, S, B, t, C, ay, az, T, aA, u int32
	var aB, U, d, f, e, aC, aD, aE, V, D, aF, E, F, G, H, aG int32
	var aH, aI, aJ, aK, aL, v, aM, aN, aO int32
	w = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	g = l0
	c = l1
	I = w
	x = w
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	o = w
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	p = I
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	z = c
	i = p
	r = x
k:
	ar = m.G1
	N = 0
	if base.B2i32(ar == N)|base.B2i32(o == N) != 0 {
		goto l
	}
	j = z
m:
	au = m.G1
	if au == 0 {
		goto n
	}
	k = j
	O = i
	P = r
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	B = k
	t = O
	C = P
q:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	u = B
s:
	aB = m.G1
	if u != 0 {
		goto t
	}
	U = 1
u:
	if U == 0 {
		D = u
		goto c
	}
	d = u
	f = t
	e = C
a:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
	V = d
w:
	D = V
c:
	aF = m.G1
	if aF == 0 {
		goto x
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
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = ab
	c = ae
	I = ac
	x = ad
	goto e
b:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = H
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = G
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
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
	o = al
	goto g
h:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	p = base.B2i32(an&4 == 0)
	goto i
j:
	if p != 0 {
		k = c
		O = p
		P = x
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if ap&2 != 0 {
		goto y
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = 0
	K = base.B2i32(q == J)
	if K == J {
		goto z
	}
	L = K
A:
	z = L
	i = h
	r = q
	goto k
y:
	d = c
	f = h
	e = h
	goto a
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	y = aq & 2
	if y != 0 {
		d = y
		f = h
		e = q
		goto a
	}
	L = y
	goto A
l:
	m.StepsLeft = b - 1
	as = Fn1882(m, g, i)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		E = z
		F = i
		G = r
		H = 0
		goto b
	}
	j = as
	goto m
n:
	if j == 0 {
		d = j
		f = i
		e = r
		goto a
	}
	D = j
	goto c
p:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if aw&2 != 0 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Q = 0
	R = base.B2i32(s == Q)
	if R == Q {
		goto C
	}
	S = R
D:
	B = S
	t = l
	C = s
	goto q
B:
	d = k
	f = l
	e = l
	goto a
C:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	A = ax & 2
	if A != 0 {
		d = A
		f = l
		e = s
		goto a
	}
	S = A
	goto D
r:
	m.StepsLeft = b - 1
	az = Fn1882(m, g, t)
	a = m.M
	b = m.StepsLeft
	T = 1
	aA = m.G1
	if aA == T {
		E = B
		F = t
		G = C
		H = T
		goto b
	}
	u = az
	goto s
t:
	U = aB
	goto u
v:
	m.StepsLeft = b - 1
	aD = Fn1882(m, g, e)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		E = d
		F = f
		G = e
		H = 2
		goto b
	}
	V = aD
	goto w
x:
	m.StepsLeft = b
	return D
}
func Fn1935(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, I, J, K, L, N, e, O, P, Q, R, S, T, c, j, r int32
	var s, t, u, U, V, W, X, Y, Z, aa, v, ab, ac, w, x, y int32
	var ad, b, k, l, n, ae, af, z, ag, ah, ai, h, i, o, aj, A int32
	var ak, al, B, am, an, C, D, E, p, q, ao, F, G, H, ap, aq int32
	var ar, as, at, au, av, f, aw, ax, ay int32
	g = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	c = l0
	j = l1
	r = g
	s = g
	t = g
	u = g
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	v = g
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	b = r
	k = s
	l = t
	n = u
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	h = k
	i = l
	o = n
i:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(v == A) != 0 {
		goto j
	}
	B = h
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	D = c
	E = i
m:
	p = D
	q = E
a:
	ao = m.G1
	if ao != 0 {
		goto n
	}
	F = 0
o:
	G = q
	H = F
p:
	ap = m.G1
	if ap == 0 {
		goto q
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
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = O
	j = T
	r = P
	s = R
	t = Q
	u = S
	goto c
r:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 24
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
	v = aa
	goto e
f:
	ac = m.G0
	w = ac - 48
	m.G0 = w
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	b = w
	k = y
	l = x
	n = base.B2i32(uint32(x) < uint32(ad))
	goto g
h:
	if n != 0 {
		p = c
		q = l
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+29)))
	if af == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
		z = 1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
		ag = *(*int32)(unsafe.Add(a, _consts[37]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(ag + z)
		ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
		ai = *(*int32)(unsafe.Add(a, _consts[38]))
		h = ah
		i = 0
		o = ai
		goto i
	}
	p = c
	q = 0
	goto a
j:
	m.StepsLeft = d - 1
	ak = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, h, 12, b)
	a = m.M
	d = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto r
	}
	B = ak
	goto k
l:
	if B == 0 {
		C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
		D = C
		E = base.B2i32(C != 2)
		goto m
	}
	an = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an
	G = i
	H = 3594
	goto p
n:
	F = p
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	m.G0 = b + 48
	m.StepsLeft = d
	return H
}
func Fn2203(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, Q, R, S, T, U, k, V, W, X, Y, b, c, y, z, Z int32
	var aa, ab, ac, ad, ae, af, A, ag, ah, l, ai, h, B, C, o, D int32
	var aj, p, ak, g, i, E, F, al, G, H, q, am, an, ao, I, J int32
	var d, ap, aq, ar, as, at, au, av, r, s, t, aw, u, ax, v, ay int32
	var j, az, w, x, aA, K, aB, aC, L, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, n, aL, aM, aN int32
	var N, O, P int64
	f = 0
	Q = m.G1
	if Q == 2 {
		goto f
	}
	b = l0
	c = l1
	y = f
	z = f
g:
	Z = m.G1
	if Z == 2 {
		goto h
	}
	A = f
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	w = y
	x = z
k:
	aA = m.G1
	K = 0
	if base.B2i32(aA == K)|base.B2i32(A == K) != 0 {
		goto l
	}
	L = c
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
o:
	m.StepsLeft = e
	return
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = V
	c = Y
	y = W
	z = X
	goto g
p:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
	m.StepsLeft = e
	return
h:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	A = af
	goto i
j:
	ah = m.G0
	l = ah - 16
	m.G0 = l
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if uint32(h) <= uint32(c) {
		j = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+c))))
	o = int32(uint32(C) >> 4)
	if 192 <= uint32(C) {
		goto q
	}
	p = o
	N = 1
r:
	O = N + (base.I64_extend_i32_u(c) + base.I64_extend_i32_u(p)&255)
	if uint64(base.I64_extend_i32_u(h)) < uint64(O) {
		goto s
	}
t:
	j = p & 255
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w = j + az
	x = l
	goto k
u:
	g = l + 12
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch o - 13 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	I = c + 8
	if uint32(i) <= uint32(I) {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	d = J + c
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if ap != 0 {
		goto y
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aq != 0 {
		goto z
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if ar != 0 {
		goto A
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if as != 0 {
		v = 0
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	r = at<<16 | au<<24 | av<<8
	s = I + J
	t = 9
e:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	u = r | aw
	P = base.I64_extend_i32_u(t) + (base.I64_extend_i32_u(u) + base.I64_extend_i32_u(c))
	if uint64(P) <= uint64(base.I64_extend_i32_u(i)) {
		v = u
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(i-ax)) < uint64(P) {
		goto c
	}
	v = u
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = v
a:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+12))
	j = ay
	goto b
q:
	if o != 12 {
		goto u
	}
	D = c + 1
	if uint32(h) <= uint32(D) {
		j = f
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D+B))))
	p = aj
	N = 2
	goto r
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(h-ak)) < uint64(O) {
		j = f
		goto b
	}
	goto t
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto a
w:
	G = c + 4
	if uint32(i) <= uint32(G) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	q = H + c
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	r = am<<16 | an<<24 | ao<<8
	s = G + H
	t = 5
	goto e
v:
	E = c + 2
	if uint32(i) <= uint32(E) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+F+1))))
	r = al << 8
	s = F + E
	t = 3
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto a
l:
	m.StepsLeft = e - 1
	aB = Fn2209(m, b, c, w)
	a = m.M
	e = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto p
	}
	L = aB
	goto m
n:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE + L
	m.G0 = x + 16
	goto o
}
func Fn2225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var A, aO, k, N, O, j, u, l, P, aP, f, aQ, Q, R, aR, S int32
	var aS, n, o, p, v, q, B, T, U, d, w, aT, aU, aV, g, V int32
	var x, W, aW, X, Y, C, aX, Z, aa, D, aY, ab, E, aZ, ac, ad int32
	var F, a0, ae, af, G, a1, ag, H, a2, ah, ai, aj, I, a3, ak, h int32
	var i, a4, a5, r, a6, J, y, al, K, am, e, L, an, ao, ap, aq int32
	var ar, as, at, au, av, a7, aw, ax, a8, ay, az, aA, aB, s, aC int32
	var t, z, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, c, aN int64
	A = 0
	aO = m.G0
	k = aO - 16
	m.G0 = k
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if N == A {
		goto j
	}
	O = 0
	j = l0 + 1
	u = 67
	l = A
	P = N
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[40]))))
	f = aP | O<<8
	if f <= 1668050785 {
		goto l
	}
	if base.B2i32(f != 1668050786)&base.B2i32(f != 1952807028) != 0 {
		goto f
	}
	S = 66
m:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n = S
	o = l
	p = aS
g:
	if p != 0 {
		O = f
		j = j + 1
		u = n
		l = o
		P = p
		goto k
	}
	v = n
	q = o
h:
	if l1 != 0 {
		goto n
	}
o:
	m.G0 = k + 16
	m.StepsLeft = b
	return base.I32_extend8_s(v)
j:
	v = 67
	q = A
	goto h
f:
	if base.B2i32(f != 1919246700)&base.B2i32(f != 1718382433)&base.B2i32(f != 1685026146) != 0 {
		goto i
	}
	if u != 67 {
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n = 69
	o = l
	p = aR
	goto g
p:
	switch u - 67 {
	case 0, 2:
		goto q
	default:
		goto f
	}
l:
	if f == 1651273570 {
		goto p
	}
	if f != 1667785074 {
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n = 66
	o = j
	p = aQ
	goto g
q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Q == 40 {
		goto r
	}
	R = l
s:
	n = 65
	o = R
	p = Q
	goto g
r:
	R = j
	goto s
i:
	if f&16777215 != 6909556 {
		S = u
		goto m
	}
	v = 68
	q = l
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	B = 1
	if 66 < uint32(v) {
		s = B
		goto d
	}
	if q == 0 {
		goto t
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if T == 0 {
		s = B
		goto d
	}
	U = T
	d = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 246 <= uint32((U-58)&255) {
		goto v
	}
	aA = d + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aB != 0 {
		U = aB
		d = aA
		goto u
	}
	s = B
d:
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(s)
	goto o
t:
	s = 5
	goto d
v:
	t = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w == 45 {
		goto w
	}
	switch w - 43 {
	case 0:
		goto x
	default:
		J = d
		y = w
		aD = t
	case 5:
		goto y
	}
z:
	if uint32((y-58)&255) < 246 {
		goto c
	}
	if y&255 == 48 {
		goto A
	}
	e = J
	L = y
B:
	if 10 <= uint32((L-48)&255) {
		c = t
		goto a
	}
	aE = base.I64_extend_i32_u(L) & 15
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32((an-48)&255) {
		c = aE
		goto a
	}
	aF = aE*10 + base.I64_extend_i32_u(an)&15
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((ao-48)&255) {
		c = aF
		goto a
	}
	aG = aF*10 + base.I64_extend_i32_u(ao)&15
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 9 < uint32((ap-48)&255) {
		c = aG
		goto a
	}
	aH = aG*10 + base.I64_extend_i32_u(ap)&15
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 9 < uint32((aq-48)&255) {
		c = aH
		goto a
	}
	aI = aH*10 + base.I64_extend_i32_u(aq)&15
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 9 < uint32((ar-48)&255) {
		c = aI
		goto a
	}
	aJ = aI*10 + base.I64_extend_i32_u(ar)&15
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if 9 < uint32((as-48)&255) {
		c = aJ
		goto a
	}
	aK = aJ*10 + base.I64_extend_i32_u(as)&15
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if 9 < uint32((at-48)&255) {
		c = aK
		goto a
	}
	aL = aK*10 + base.I64_extend_i32_u(at)&15
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 9 < uint32((au-48)&255) {
		c = aL
		goto a
	}
	aM = aL*10 + base.I64_extend_i32_u(au)&15
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 9 < uint32((av-48)&255) {
		c = aM
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if uint32((a7-48)&255) < 10 {
		goto c
	}
	c = aM*10 + base.I64_extend_i32_u(av)&15
a:
	if 2147483647 < c+aD {
		goto c
	}
	if w == 45 {
		goto C
	}
	aN = c
D:
	aw = base.I32_wrap_i64(aN)
E:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aw
c:
	ax = 254
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ay = base.I32_div_s(a8, int32(4))
	if ax <= ay {
		goto F
	}
	az = ay
G:
	s = az + 1
	goto d
e:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	J = r
	y = a6
	aD = z
	goto z
w:
	r = d + 1
	z = -1
	goto e
x:
	r = d + 1
	z = t
	goto e
y:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aT|32 != 120 {
		r = d
		z = t
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[41]))))
	if aV&8 == 0 {
		r = d
		z = t
		goto e
	}
	g = d
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = g + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if x == 48 {
		g = V
		goto H
	}
	W = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[41]))))
	if aW&8 == W {
		h = W
		i = 0
		goto b
	}
	X = 1
	Y = (int32(uint32(base.I32_extend8_s(x<<(uint(X)%32)))>>7)&9 + x) & 15
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[41]))))
	if aX&8 == 0 {
		h = Y
		i = X
		goto b
	}
	Z = 4
	aa = (int32(uint32(base.I32_extend8_s(C<<1))>>7)&9+C)&15 | Y<<(uint(Z)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g+Z))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[41]))))
	if aY&8 == 0 {
		goto I
	}
	ab = (int32(uint32(base.I32_extend8_s(D<<1))>>7)&9+D)&15 | aa<<4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[41]))))
	if aZ&8 == 0 {
		h = ab
		i = 3
		goto b
	}
	ac = 4
	ad = (int32(uint32(base.I32_extend8_s(E<<1))>>7)&9+E)&15 | ab<<(uint(ac)%32)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[41]))))
	if a0&8 == 0 {
		h = ad
		i = ac
		goto b
	}
	ae = 7
	af = (int32(uint32(base.I32_extend8_s(F<<1))>>(uint(ae)%32))&9+F)&15 | ad<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g+ae))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[41]))))
	if a1&8 == 0 {
		goto J
	}
	ag = (int32(uint32(base.I32_extend8_s(G<<1))>>7)&9+G)&15 | af<<4
	aC = 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+aC))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[41]))))
	if a2&aC == 0 {
		h = ag
		i = 6
		goto b
	}
	ah = 7
	ai = 9
	aj = (int32(uint32(base.I32_extend8_s(H<<1))>>(uint(ah)%32))&ai+H)&15 | ag<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+ai))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[41]))))
	if a3&8 == 0 {
		h = aj
		i = ah
		goto b
	}
	ak = aj << 4
	if ak < 0 {
		goto c
	}
	h = ak | (int32(uint32(base.I32_extend8_s(I<<1))>>7)&9+I)&15
	i = 8
b:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(V+i+1))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[41]))))
	if a5&8 == 0 {
		aw = h
		goto E
	}
	goto c
I:
	h = aa
	i = 2
	goto b
J:
	h = af
	i = 5
	goto b
A:
	al = J
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = al + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if am == 48 {
		al = K
		goto K
	}
	e = K
	L = am
	goto B
C:
	aN = 0 - c
	goto D
F:
	az = ax
	goto G
}
func Fn2353(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, q, r, N, s, t, O, u, v, P, d, w, j, k, x, y int32
	var z, Q, R, e, A, f, B, l, n, C, D, E, S, T, g, F int32
	var h, G, o, p, H, I, J, U, V, i, K, L int32
	if l0 != 0 {
		c = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			q = *(*int32)(unsafe.Add(a, uint32(c)+28))
			if q == 0 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(q)+24))
				N = *(*int32)(unsafe.Add(a, uint32(l1)))
				if r <= N {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = r
				}
			}
			s = *(*int32)(unsafe.Add(a, uint32(c)+36))
			if s == 0 {
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(s)+24))
				O = *(*int32)(unsafe.Add(a, uint32(l1)))
				if t <= O {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = t
				}
			}
			u = *(*int32)(unsafe.Add(a, uint32(c)+52))
			if u == 0 {
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(u)+24))
				P = *(*int32)(unsafe.Add(a, uint32(l1)))
				if v <= P {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = v
				}
			}
			d = *(*int32)(unsafe.Add(a, uint32(c)+20))
			if d == 0 {
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(d)))
				if w <= 0 {
				} else {
					j = d + 8
					k = w
					x = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						y = *(*int32)(unsafe.Add(a, uint32(j)))
						if y == 0 {
							e = k
						} else {
							z = *(*int32)(unsafe.Add(a, uint32(y)+24))
							Q = *(*int32)(unsafe.Add(a, uint32(l1)))
							if z <= Q {
								e = k
							} else {
								*(*int32)(unsafe.Add(a, uint32(l1))) = z
								R = *(*int32)(unsafe.Add(a, uint32(d)))
								e = R
							}
						}
						A = x + 1
						if A < e {
							j = j + 16
							k = e
							x = A
							continue
						}
						break
						break
					}
				}
			}
			f = *(*int32)(unsafe.Add(a, uint32(c)+32))
			if f == 0 {
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(f)))
				if B <= 0 {
				} else {
					l = f + 8
					n = B
					C = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						D = *(*int32)(unsafe.Add(a, uint32(l)))
						if D == 0 {
							g = n
						} else {
							E = *(*int32)(unsafe.Add(a, uint32(D)+24))
							S = *(*int32)(unsafe.Add(a, uint32(l1)))
							if E <= S {
								g = n
							} else {
								*(*int32)(unsafe.Add(a, uint32(l1))) = E
								T = *(*int32)(unsafe.Add(a, uint32(f)))
								g = T
							}
						}
						F = C + 1
						if F < g {
							l = l + 16
							n = g
							C = F
							continue
						}
						break
						break
					}
				}
			}
			h = *(*int32)(unsafe.Add(a, uint32(c)+40))
			if h == 0 {
			} else {
				G = *(*int32)(unsafe.Add(a, uint32(h)))
				if G <= 0 {
				} else {
					o = h + 8
					p = G
					H = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						I = *(*int32)(unsafe.Add(a, uint32(o)))
						if I == 0 {
							i = p
						} else {
							J = *(*int32)(unsafe.Add(a, uint32(I)+24))
							U = *(*int32)(unsafe.Add(a, uint32(l1)))
							if J <= U {
								i = p
							} else {
								*(*int32)(unsafe.Add(a, uint32(l1))) = J
								V = *(*int32)(unsafe.Add(a, uint32(h)))
								i = V
							}
						}
						K = H + 1
						if K < i {
							o = o + 16
							p = i
							H = K
							continue
						}
						break
						break
					}
				}
			}
			L = *(*int32)(unsafe.Add(a, uint32(c)+44))
			if L != 0 {
				c = L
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
func Fn2522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aw, ax, ay, az, aA, i, aB, aC, aD, aE, aF, w, x, g, J int32
	var K, aG, aH, aI, aJ, aK, aL, aM, y, aN, aO, z, L, c, j, N int32
	var O, aP, d, P, aQ, aR, Q, R, S, T, k, t, aS, U, aT, V int32
	var W, aU, aV, X, aW, l, aX, aY, A, aZ, B, a0, a1, a2, a3, a4 int32
	var n, a5, a6, a7, a8, a9, C, D, h, Y, Z, ba, bb, bc, bd, be int32
	var bf, bg, E, bh, bi, F, aa, e, o, ab, ac, bj, f, ad, bk, bl int32
	var ae, af, ag, ah, p, u, bm, ai, bn, aj, ak, bo, bp, al, bq, q int32
	var br, bs, G, bt, am, bu, bv, an, H, bw, ao, ap, aq, bx, by, bz int32
	var bA, bB, bC, r, bD, bE, bF, ar, bG, bH, as, I, bI, at, au, av int32
	var bJ, bK, bL, bM, bN, bO, s, bP, bQ, bR int32
	v = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	w = l0
	x = l1
	g = l2
	J = v
	K = v
i:
	aG = m.G1
	if aG == 2 {
		goto j
	}
	y = v
k:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto l
	}
	z = base.B2i32(x == 0)
m:
	if z != 0 {
		goto n
	}
	L = 1
o:
	if L == 0 {
		I = w
		goto b
	}
	c = w
	j = x
	N = z
	O = K
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = m.G1
	if aP == 0 {
		goto q
	}
	k = N
	t = O
r:
	aS = m.G1
	if t != 0 {
		goto s
	}
	U = 1
t:
	if U != 0 {
		goto u
	}
	l = c
v:
	aX = m.G1
	if aX == 0 {
		goto w
	}
	A = j
x:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(y == 1) != 0 {
		goto y
	}
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
B:
	I = l
b:
	bI = m.G1
	if bI == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
h:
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
	w = aB
	x = aF
	g = aC
	J = aD
	K = aE
	goto i
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = av
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = t
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	m.StepsLeft = b
	return
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	y = aM
	goto k
l:
	z = J
	goto m
n:
	L = aN
	goto o
q:
	d = j
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P&532480 == 0 {
		goto F
	}
	if P&524288 != 0 {
		goto G
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Q != 114 {
		T = Q
		goto d
	}
	R = d + 12
H:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		d = S
		goto E
	}
	I = c
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(g)
	k = d
	t = base.B2i32(T&255 == g)
	goto r
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	T = aQ
	goto d
G:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = aR + 8
	goto H
s:
	U = aS
	goto t
u:
	aT = m.G1
	V = 0
	if base.B2i32(aT == V)|base.B2i32(y == V) != 0 {
		goto I
	}
	X = c
J:
	aW = m.G1
	if aW == 0 {
		goto K
	}
	l = X
	goto v
I:
	W = 0
	m.StepsLeft = b - 1
	aU = Fn2523(m, c, j, W)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		at = c
		au = j
		av = W
		goto c
	}
	X = aU
	goto J
K:
	m.StepsLeft = b
	return
w:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = aY
	goto x
y:
	B = 0
	a0 = m.G1
	if a0 == 2 {
		goto L
	}
	C = l
	D = A
	h = g
	Y = B
	Z = B
M:
	ba = m.G1
	if ba == 2 {
		goto N
	}
	E = B
O:
	bh = m.G1
	bi = m.G1
	if bi != 0 {
		goto P
	}
	F = base.B2i32(D == 0)
Q:
	if F != 0 {
		goto R
	}
	aa = 1
S:
	if aa == 0 {
		H = C
		goto e
	}
	e = C
	o = D
	ab = F
	ac = Z
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto U
	}
	p = ab
	u = ac
V:
	bm = m.G1
	if u != 0 {
		goto W
	}
	ai = 1
X:
	if ai != 0 {
		goto Y
	}
	q = e
Z:
	br = m.G1
	if br == 0 {
		goto aa
	}
	G = o
ab:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(E == 1) != 0 {
		goto ac
	}
ad:
	bv = m.G1
	if bv == 0 {
		goto ae
	}
af:
	H = q
e:
	bw = m.G1
	if bw == 0 {
		goto ag
	}
a:
	ar = 1
	bG = m.G1
	if bG == ar {
		at = l
		au = A
		av = ar
		goto c
	}
	goto z
L:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = a5
	D = a9
	h = a6
	Y = a7
	Z = a8
	goto M
f:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aq
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = u
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 20
	goto a
N:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	E = bg
	goto O
P:
	F = Y
	goto Q
R:
	aa = bh
	goto S
U:
	f = o
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&532480 == 0 {
		goto ai
	}
	if ad&524288 != 0 {
		goto aj
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ae != 114 {
		ah = ae
		goto g
	}
	af = f + 12
ak:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag != 0 {
		f = ag
		goto ah
	}
	H = e
	goto e
g:
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(h)
	p = f
	u = base.B2i32(ah&255 == h)
	goto V
ai:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ah = bk
	goto g
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	af = bl + 8
	goto ak
W:
	ai = bm
	goto X
Y:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(E == aj) != 0 {
		goto al
	}
	al = e
am:
	bq = m.G1
	if bq == 0 {
		goto a
	}
	q = al
	goto Z
al:
	ak = 0
	m.StepsLeft = b - 1
	bo = Fn2523(m, e, o, ak)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		ao = e
		ap = o
		aq = ak
		goto f
	}
	al = bo
	goto am
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	G = bs
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2522(m, q, G, h)
	a = m.M
	b = m.StepsLeft
	am = 1
	bu = m.G1
	if bu == am {
		ao = q
		ap = G
		aq = am
		goto f
	}
	goto ad
ae:
	an = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if an != 0 {
		e = q
		o = an
		ab = p
		ac = u
		goto T
	}
	goto af
ag:
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(h)
	goto a
A:
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if as != 0 {
		c = l
		j = as
		N = k
		O = t
		goto p
	}
	goto B
C:
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(g)
	goto D
}
func Fn2655(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, ai, aj, ak, al, am, s, an, ao, f, t, ap, aq, ar, as, at int32
	var au, av, u, aw, ax, E, ay, j, F, G, az, H, k, aA, aB, aC int32
	var aD, aE, l, aF, aG, aH, aI, n, d, I, J, aJ, aK, aL, aM, aN int32
	var aO, aP, v, aQ, aR, o, b, aS, aT, p, aU, K, aV, L, aW, aX int32
	var aY, aZ, a0, N, w, a1, a2, h, a3, O, a4, a5, P, a6, Q, a7 int32
	var a8, R, a9, S, T, x, ba, bb, bc, bd, U, V, W, be, bf, bg int32
	var bh, bi, bj, q, bk, bl, bm, r, bn, y, bo, z, bp, bq, X, e int32
	var br, bs, bt, Y, bu, g, Z, aa, bv, ab, bw, bx, by, bz, bA, bB int32
	var ac, ad, bC, bD, bE, bF, bG, bH, A, bI, bJ, bK int32
	var bL, B, ae, af, ag, C, i, ah float64
	var bM int64
	D = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	f = l0
	t = D
	B = float64(0)
h:
	ap = m.G1
	if ap == 2 {
		goto i
	}
	u = D
j:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(E)+16)))
	j = E
	F = base.B2i32(ay < 0)
l:
	if F != 0 {
		goto m
	}
	G = 1
n:
	if G != 0 {
		goto o
	}
	z = j
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	X = z
r:
	e = X
s:
	br = m.G1
	bs = m.G1
	if bs != 0 {
		goto t
	}
	if e == 0 {
		C = float64(0)
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if bt != 0 {
		goto u
	}
	bM = *(*int64)(unsafe.Add(a, uint32(e)+16))
	C = base.F64_convert_i64_s(bM)
b:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+17)))
	g = Y
	i = C
	Z = base.B2i32(bu&144 == 0)
v:
	if Z != 0 {
		goto w
	}
	aa = 1
x:
	if aa != 0 {
		goto y
	}
z:
	by = m.G1
	if by == 0 {
		goto A
	}
c:
	bA = m.G1
	if base.B2i32(bA == 0)&base.F64_eq(i, i) != 0 {
		goto B
	}
C:
	m.StepsLeft = c
	return
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	bL = *(*float64)(unsafe.Add(a, uint32(s)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = an
	t = ao
	B = bL
	goto h
d:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ad
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ac
	*(*float64)(unsafe.Add(a, uint32(A)+8)) = ah
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	m.StepsLeft = c
	return
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	u = av
	goto j
k:
	j = t
	F = t
	goto l
m:
	G = aw
	goto n
o:
	az = m.G1
	H = 0
	if base.B2i32(az == H)|base.B2i32(u == H) != 0 {
		goto D
	}
	y = j
E:
	bo = m.G1
	if bo == 0 {
		e = y
		goto s
	}
	z = y
	goto p
D:
	k = 0
	aA = m.G1
	if aA == 2 {
		goto F
	}
	n = f
	d = k
	I = k
	J = k
G:
	aJ = m.G1
	if aJ == 2 {
		goto H
	}
	v = k
I:
	aQ = m.G1
	if aQ == 0 {
		goto J
	}
	o = I
	b = J
K:
	aS = m.G1
	if aS == 0 {
		goto L
	}
	p = n
M:
	aU = m.G1
	if p != 0 {
		goto N
	}
	K = 1
O:
	if K != 0 {
		goto P
	}
Q:
	aY = m.G1
	if aY == 0 {
		goto R
	}
e:
	a0 = m.G1
	if a0 == 0 {
		goto S
	}
	w = p
T:
	a1 = m.G1
	if a1 == 0 {
		goto U
	}
	h = o
V:
	a3 = m.G1
	if h != 0 {
		goto W
	}
	O = 1
X:
	if O != 0 {
		goto Y
	}
	R = h
Z:
	a9 = m.G1
	if a9 == 0 {
		goto aa
	}
	T = R
ab:
	x = T
ac:
	ba = m.G1
	if ba == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bn = m.G1
	if bn == 1 {
		ac = j
		ah = B
		ad = 0
		goto d
	}
	y = r
	goto E
F:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aF
	d = aG
	I = aI
	J = aH
	goto G
f:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = W
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = V
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	r = 0
	goto a
H:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	v = aP
	goto I
J:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = base.B2i32(0 < d)
	b = aR
	goto K
L:
	if o != 0 {
		w = n
		goto T
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	p = base.B2i32(aT&144 == 0)
	goto M
N:
	K = aU
	goto O
P:
	aV = m.G1
	L = 0
	if base.B2i32(aV == L)|base.B2i32(v == L) != 0 {
		goto ae
	}
af:
	aX = m.G1
	if aX == 0 {
		goto e
	}
	goto Q
ae:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		U = p
		V = o
		W = 0
		goto f
	}
	goto af
R:
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aZ)
	goto e
S:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	r = N
	goto a
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = base.B2i32(d <= a2)
	goto V
W:
	O = a3
	goto X
Y:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(v == 1) != 0 {
		goto ag
	}
	Q = h
ah:
	a7 = m.G1
	if a7 == 0 {
		goto ai
	}
	R = Q
	goto Z
ag:
	m.StepsLeft = c - 1
	a5 = Fn1726(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	P = 1
	a6 = m.G1
	if a6 == P {
		U = w
		V = h
		W = P
		goto f
	}
	Q = a5
	goto ah
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = a8
	goto ac
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	T = S
	goto ab
ad:
	bb = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	if x == 0 {
		goto aj
	}
	if d != 0 {
		goto ak
	}
al:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = bd
	goto a
aj:
	r = 0
	goto a
ak:
	base.MemoryFill(m, x, int32(0), d)
	goto al
q:
	bq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	X = bq
	goto r
t:
	g = e
	i = B
	Z = f
	goto v
u:
	ae = *(*float64)(unsafe.Add(a, uint32(e)))
	af = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if uint64(base.I64_reinterpret_f64(af)&9223372036854775807) < 9218868437227405312 {
		goto am
	}
	ag = ae
an:
	C = ag
	goto b
am:
	ag = base.F64_add(ae, af)
	goto an
w:
	aa = br
	goto x
y:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(u == 1) != 0 {
		goto ao
	}
ap:
	bx = m.G1
	if bx == 0 {
		goto c
	}
	goto z
ao:
	m.StepsLeft = c - 1
	Fn1730(m, g)
	a = m.M
	c = m.StepsLeft
	ab = 1
	bw = m.G1
	if bw == ab {
		ac = g
		ah = i
		ad = ab
		goto d
	}
	goto ap
A:
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bz)
	goto c
B:
	bB = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bB)
	*(*float64)(unsafe.Add(a, uint32(g))) = i
	goto C
}
func Fn2702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aG, aH, aI, aJ, aK, p, aL, aM, aN, aO, h, T, i, U, aP int32
	var aQ, aR, aS, aT, aU, aV, j, aW, V, aX, q, r, aY, W, aZ, X int32
	var F, a0, a1, a2, a3, a4, s, a5, a6, a7, a8, t, f, Y, Z, a9 int32
	var ba, bb, bc, bd, be, bf, G, bg, bh, u, c, bi, bj, v, bk, aa int32
	var bl, ab, bm, bn, bo, bp, bq, ac, H, br, bs, k, bt, ad, bu, bv int32
	var ae, bw, af, bx, by, ag, bz, ah, ai, I, bA, bB, bC, bD, aj, ak int32
	var al, bE, bF, bG, bH, bI, bJ, w, bK, bL, bM, x, bN, J, bO, K int32
	var bP, bQ, am, e, bR, L, bS, bT, l, bU, an, bV, bW, bX, y, bY int32
	var bZ, b0, z, b1, b2, ao, b3, ap, b4, b5, b6, b7, b8, aq, b9, ca int32
	var g, N, cb, cc, cd, ce, cf, cg, ch, O, ci, cj, ar, ck, n, as int32
	var at, cl, au, cm, cn, co, cp, cq, P, cr, av, cs, d, Q, ct, cu int32
	var cv, cw, aw, cx, ax, R, cy, ay, cz, cA, az, aA, o, cB, aB, aC int32
	var aD, aE, cC, cD, cE, cF, cG, cH, aF, cI, cJ, cK, cL, cM, cN, cO int32
	var A, B, C, D, cP, cQ, cR, cS, cT, cU, E, cV, cW, cX int32
	S = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	h = l0
	T = l1
	i = l2
	U = S
i:
	aP = m.G1
	if aP == 2 {
		goto j
	}
	j = S
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	q = T
	r = U
m:
	aY = m.G1
	if r != 0 {
		goto n
	}
	W = 1
o:
	if W != 0 {
		goto p
	}
	K = q
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	am = K
s:
	e = am
t:
	bR = m.G1
	if bR != 0 {
		goto u
	}
	L = base.B2i32(e == 0)
v:
	bS = m.G1
	if bS == 0 {
		goto w
	}
	l = L
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	y = i
B:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	z = y
D:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
F:
	b2 = m.G1
	if z != 0 {
		goto G
	}
	ao = 1
H:
	if ao != 0 {
		goto I
	}
J:
	cN = m.G1
	if cN == 0 {
		goto K
	}
d:
	m.StepsLeft = b
	return
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = aL
	T = aO
	i = aM
	U = aN
	goto i
b:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = D
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	m.StepsLeft = b
	return
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	j = aV
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(V)+16)))
	q = V
	r = base.B2i32(aX < 0)
	goto m
n:
	W = aY
	goto o
p:
	aZ = m.G1
	X = 0
	if base.B2i32(aZ == X)|base.B2i32(j == X) != 0 {
		goto L
	}
	J = q
M:
	bO = m.G1
	if bO == 0 {
		e = J
		goto t
	}
	K = J
	goto q
L:
	F = 0
	a0 = m.G1
	if a0 == 2 {
		goto N
	}
	t = h
	f = 8
	Y = F
	Z = F
O:
	a9 = m.G1
	if a9 == 2 {
		goto P
	}
	G = F
Q:
	bg = m.G1
	if bg == 0 {
		goto R
	}
	u = Y
	c = Z
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	v = t
U:
	bk = m.G1
	if v != 0 {
		goto V
	}
	aa = 1
W:
	if aa != 0 {
		goto X
	}
Y:
	bo = m.G1
	if bo == 0 {
		goto Z
	}
e:
	bq = m.G1
	if bq == 0 {
		goto aa
	}
	H = v
ab:
	br = m.G1
	if br == 0 {
		goto ac
	}
	k = u
ad:
	bt = m.G1
	if k != 0 {
		goto ae
	}
	ad = 1
af:
	if ad != 0 {
		goto ag
	}
	ag = k
ah:
	bz = m.G1
	if bz == 0 {
		goto ai
	}
	ai = ag
aj:
	I = ai
ak:
	bA = m.G1
	if bA == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		A = q
		B = i
		C = r
		D = 0
		goto b
	}
	J = x
	goto M
N:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = a5
	f = a6
	Y = a8
	Z = a7
	goto O
f:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = al
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ak
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	x = 0
	goto c
P:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	G = bf
	goto Q
R:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(0 < f)
	c = bh
	goto S
T:
	if u != 0 {
		H = t
		goto ab
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	v = base.B2i32(bj&144 == 0)
	goto U
V:
	aa = bk
	goto W
X:
	bl = m.G1
	ab = 0
	if base.B2i32(bl == ab)|base.B2i32(G == ab) != 0 {
		goto am
	}
an:
	bn = m.G1
	if bn == 0 {
		goto e
	}
	goto Y
am:
	m.StepsLeft = b - 1
	Fn1730(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		aj = v
		ak = u
		al = 0
		goto f
	}
	goto an
Z:
	bp = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bp)
	goto e
aa:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	x = ac
	goto c
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = base.B2i32(f <= bs)
	goto ad
ae:
	ad = bt
	goto af
ag:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(G == 1) != 0 {
		goto ao
	}
	af = k
ap:
	bx = m.G1
	if bx == 0 {
		goto aq
	}
	ag = af
	goto ah
ao:
	m.StepsLeft = b - 1
	bv = Fn1726(m, c, f, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bw = m.G1
	if bw == ae {
		aj = H
		ak = k
		al = ae
		goto f
	}
	af = bv
	goto ap
aq:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = by
	goto ak
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	ai = ah
	goto aj
al:
	bB = 32768
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if I == 0 {
		goto ar
	}
	if f != 0 {
		goto as
	}
at:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = bD
	goto c
ar:
	x = 0
	goto c
as:
	base.MemoryFill(m, I, int32(0), f)
	goto at
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	am = bQ
	goto s
u:
	L = r
	goto v
w:
	if L != 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	l = bT
	goto x
y:
	m.StepsLeft = b - 1
	Fn1787(m, l)
	a = m.M
	b = m.StepsLeft
	an = 1
	bV = m.G1
	if bV == an {
		A = e
		B = i
		C = l
		D = an
		goto b
	}
	goto z
A:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	y = bX
	goto B
C:
	m.StepsLeft = b - 1
	bZ = Fn1797(m, y)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		A = e
		B = y
		C = l
		D = 2
		goto b
	}
	z = bZ
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	goto F
G:
	ao = b2
	goto H
I:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 3) != 0 {
		goto au
	}
av:
	cM = m.G1
	if cM == 0 {
		goto aw
	}
	goto J
au:
	ap = 0
	b4 = m.G1
	if b4 == 2 {
		goto ax
	}
	g = h
	N = ap
ay:
	cb = m.G1
	if cb == 2 {
		goto az
	}
	O = ap
aA:
	ci = m.G1
	cj = m.G1
	if cj != 0 {
		goto aB
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+17)))
	n = ar
	as = base.B2i32(ck&144 == 0)
aC:
	if as != 0 {
		goto aD
	}
	at = 1
aE:
	if at != 0 {
		goto aF
	}
aG:
	cp = m.G1
	if cp == 0 {
		goto aH
	}
aI:
	P = n
aJ:
	cr = m.G1
	if cr == 0 {
		goto aK
	}
	d = g
	Q = P
aL:
	ct = m.G1
	if ct == 0 {
		goto aM
	}
	R = Q
aN:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(O == 1) != 0 {
		goto aO
	}
aP:
	cA = m.G1
	if cA == 0 {
		goto aQ
	}
a:
	cL = m.G1
	if cL == 1 {
		A = e
		B = z
		C = l
		D = 3
		goto b
	}
	goto av
ax:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ca = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	g = b9
	N = ca
	goto ay
g:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aE
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aC
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	goto a
az:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	O = ch
	goto aA
aB:
	n = N
	as = N
	goto aC
aD:
	at = ci
	goto aE
aF:
	cl = m.G1
	au = 0
	if base.B2i32(cl == au)|base.B2i32(O == au) != 0 {
		goto aR
	}
aS:
	cn = m.G1
	if cn == 0 {
		goto aT
	}
	goto aG
aR:
	m.StepsLeft = b - 1
	Fn1730(m, n)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aC = g
		aD = n
		aE = 0
		goto g
	}
	goto aS
aT:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	P = co
	goto aJ
aH:
	cq = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(cq)
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 7
	av = *(*int32)(unsafe.Add(a, uint32(P)+20))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(av)+83)))
	d = av
	Q = cs
	goto aL
aM:
	if Q != 0 {
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if cu != 0 {
		goto a
	}
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < cw {
		goto aU
	}
aV:
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aw)
	cx = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = cx + 1
	ax = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if ax == aw {
		goto a
	}
	R = ax
	goto aN
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto aV
aO:
	m.StepsLeft = b - 1
	Fn1725(m, R, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cz = m.G1
	if cz == ay {
		aC = d
		aD = R
		aE = ay
		goto g
	}
	goto aP
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 7
	aA = *(*int32)(unsafe.Add(a, uint32(az)+164))
	if aA == 0 {
		goto a
	}
	o = aA
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 7
	cB = *(*int32)(unsafe.Add(a, uint32(o)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = cB + 1
	aB = *(*int32)(unsafe.Add(a, uint32(o)+164))
	if aB != 0 {
		o = aB
		goto aW
	}
	goto a
aw:
	m.StepsLeft = b
	return
K:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cO + 1
	goto d
}
func Fn2718(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, k, N, l, n, O, o, h, p, q, r, s, t, P int32
	var Q, R, S, e, i, T, U, u, V, W, b, f, g, v, X, Y int32
	var Z, w, x, aa, y, z, ab, A, ac, ad, ae, af, ag, B, C, ah int32
	var ai, aj, ak, j, al, D, E, am int32
	var F, c, G, d, H, I, an, ao int64
	var ap float64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if J != 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if K == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 464269060800000 <= uint64(F) {
		goto e
	}
	G = base.I64_div_u_s(F+43200000, int64(86400000))
	k = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(G), float64(32044.75)), float64(36524.25)))
	N = base.I32_div_s(k+48, int32(-4))
	l = base.I32_wrap_i64(G) + k + N + 1498
	n = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(l), float64(-122.1)), float64(365.25)))
	O = base.I32_div_u_s(n&32767*36525, int32(100))
	o = l - O
	h = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(o), float64(30.6001)))
	if h < 14 {
		goto f
	}
	p = -13
g:
	q = p + h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(h), float64(30.6001)))
	if 2 < q {
		goto h
	}
	r = -4715
i:
	s = r + n
	t = 8
j:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0+t))) = s
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if Q == 0 {
		goto k
	}
l:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294969296
	s = 1
	t = 16
	goto j
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(L)
	goto c
f:
	p = -1
	goto g
h:
	r = -4716
	goto i
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if S == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u-10000) < 4294952583 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = V
	f = u
	g = W
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if v&1 == 0 {
		goto o
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(X)
p:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	ak = aj & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ak)
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	ao = base.I64_rem_s(an+43200000, int64(86400000))
	j = base.I32_wrap_i64(ao)
	al = base.I32_div_s(j, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	D = 60000
	E = base.I32_div_s(j, D)
	am = base.I32_rem_s(base.I32_extend16_s(E), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_div(base.F64_convert_i32_s(j-E*D), float64(1000))
	goto l
a:
	goto p
o:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(Y)
	Z = base.B2i32(b < 3)
	if b < 3 {
		goto q
	}
	w = b
r:
	x = 306001
	aa = base.I32_div_s(w*x+x, int32(10000))
	y = f - Z
	z = 100
	ab = base.I32_div_u_s(y*36525+172251900, z)
	A = (y + 4800) & 65535
	ac = base.I32_div_u_s(A, z)
	ad = base.I32_div_u_s(A, int32(400))
	H = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(g+aa+ab-ac+ad+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	I = base.I64_extend_i32_s(af*60000+ag*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(ap, float64(1000)), float64(0.5))) + H)
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == 0 {
		goto a
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	ah = v&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(l0))) = I - base.I64_extend_i32_s(B*60000)
	goto a
m:
	e = 1
	i = 2000
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if T == 0 {
		b = e
		f = i
		g = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if U != 24 {
		b = e
		f = i
		g = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	b = e
	f = i
	g = 2
	goto b
q:
	w = b + 12
	goto r
}
func Fn2803(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, D, E, F, G, H, k, I, J, K, c, t, u, L, N, O int32
	var P, Q, R, S, d, T, e, U, V, f, W, v, X, Y, Z, l int32
	var w, x, aa, g, h, ab, ac, i, ad, ae, y, af, n, ag, ah, ai int32
	var aj, ak, z, A, B, C, al, am, o, an, ao, ap, p, q, r, aq int32
	var ar, as, at, au, av, s, aw, ax, ay int32
	_, _ = ah, aj
	j = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	t = j
	u = j
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	d = j
f:
	T = m.G1
	if T != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	f = u
j:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(d == v) != 0 {
		goto k
	}
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	g = e
	h = f
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	i = g
p:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
	n = h
r:
	ag = m.G1
	if ag == 0 {
		goto s
	}
	A = i
t:
	B = A
	C = n
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	o = B
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
b:
	ap = m.G1
	if ap == 0 {
		goto y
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
	t = J
	u = K
	goto d
a:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = r
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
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
	e = t
	goto h
i:
	if e != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	f = V
	goto j
k:
	m.StepsLeft = b - 1
	Fn2804(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		p = e
		q = f
		r = 0
		goto a
	}
	goto l
m:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	l = Z + 52
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if c != w {
		l = w + 4
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	aa = *(*int32)(unsafe.Add(a, _consts[42]))
	g = base.B2i32(aa == 0)
	h = x
	goto n
o:
	if g != 0 {
		B = g
		C = h
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, _consts[44]))
	i = ac
	goto p
q:
	m.StepsLeft = b - 1
	ae = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	y = 1
	af = m.G1
	if af == y {
		p = i
		q = h
		r = y
		goto a
	}
	n = ae
	goto r
s:
	ah = 18699368
	ai = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = ai - n
	aj = 18699404
	ak = *(*int32)(unsafe.Add(a, _consts[46]))
	z = ak - 1
	*(*int32)(unsafe.Add(a, _consts[46])) = z
	A = z
	goto t
v:
	am = *(*int32)(unsafe.Add(a, _consts[43]))
	o = am
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = o
		q = C
		r = 2
		goto a
	}
	goto b
y:
	m.StepsLeft = b
	return 0
}
func Fn2992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var d, i, j, e, N, k, c, l, O, n, o, p, q, r, s, t int32
	var P, u, f, v, w, x, Q, y, g, z, A, R, B, S, C, D int32
	var E, h int32
	var T, U, V, F, G, H, I, J, K, L int64
	_ = N
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = base.I64_div_u_s(l3, base.I64_extend_i32_s(l2))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = base.B2i32(e == 4)
	if e == 4 {
		goto c
	}
	k = 3
d:
	if j <= 16 {
		goto e
	}
	c = int32(uint32(j-8) >> (uint(k) % 32))
f:
	U = base.I64_rem_u_s(T, base.I64_extend_i32_u(c))
	if e == 4 {
		goto g
	}
	l = 0
h:
	if l != 0 {
		h = 2
		goto b
	}
	if l3 == 0 {
		goto i
	}
	n = 16711935
	o = base.I32_rotr(i, int32(24))&n | base.I32_rotr(i&n, int32(8))
	if l1 == 0 {
		goto j
	}
k:
	q = base.I32_wrap_i64(U)
	r = o + 1
	s = 16711935
	t = 8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(r&s, t) | base.I32_rotr(r, int32(24))&s
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = P + t
	if e != 4 {
		goto l
	}
	g = q
	z = c + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = u + g<<2
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if R != 0 {
		goto n
	}
	D = base.I32_wrap_i64(l3)
	E = 16711935
	*(*int32)(unsafe.Add(a, uint32(A))) = base.I32_rotr(D&E, int32(8)) | base.I32_rotr(D, int32(24))&E
a:
	h = 0
b:
	m.StepsLeft = b
	return h
c:
	k = 2
	goto d
e:
	c = 1
	goto f
g:
	l = base.B2i32(4294967296 <= uint64(l3))
	goto h
i:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(O)
	goto a
j:
	p = 1
	if int32(uint32(c)>>(uint(p)%32)) <= o {
		h = p
		goto b
	}
	goto k
o:
	F = 56
	G = 65280
	H = 40
	I = 16711680
	J = 24
	K = 4278190080
	L = 8
	*(*int64)(unsafe.Add(a, uint32(w))) = l3<<(uint(F)%64) | l3&G<<(uint(H)%64) | (l3&I<<(uint(J)%64) | l3&K<<(uint(L)%64)) | (int64(uint64(l3)>>(uint(L)%64))&K | int64(uint64(l3)>>(uint(J)%64))&I | (int64(uint64(l3)>>(uint(H)%64))&G | int64(uint64(l3)>>(uint(F)%64))))
	goto a
l:
	f = q
	v = c + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = u + f<<3
	V = *(*int64)(unsafe.Add(a, uint32(w)))
	if V == 0 {
		goto o
	}
	x = 1
	Q = base.I32_rem_u_s(f+x, c)
	y = v - x
	if y != 0 {
		f = Q
		v = y
		goto p
	}
	goto a
n:
	B = 1
	S = base.I32_rem_u_s(g+B, c)
	C = z - B
	if C != 0 {
		g = S
		z = C
		goto m
	}
	goto a
	goto a
}
func Fn3032(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, au, av, aw, ax, ay, E, az, aA, aB, ab, F, h, aC, aD, aE int32
	var aF, aG, aH, aI, c, aJ, aK, aL, ac, G, ad, aM, aN, i, aO, ae int32
	var aP, aQ, j, aR, aS, af, aT, k, aU, aV, aW, l, aX, aY, n, aZ int32
	var a0, a1, a2, a3, a4, H, a5, a6, a7, I, J, s, a8, a9, ba, bb int32
	var bc, bd, be, K, bf, ag, bg, bh, t, bi, ah, bj, bk, ai, aj, bl int32
	var bm, bn, bo, bp, bq, L, br, bs, bt, ak, bu, o, bv, bw, bx, by int32
	var bz, bA, bB, u, bC, bD, bE, bF, v, p, N, O, bG, bH, bI, bJ int32
	var bK, bL, bM, w, bN, al, am, bO, bP, x, bQ, bR, an, bS, P, bT int32
	var ao, bU, Q, R, S, bV, bW, bX, bY, bZ, b0, y, b1, b2, b3, b4 int32
	var b5, b6, T, b7, ap, b8, b9, ca, cb, cc, z, cd, ce, cf, cg, A int32
	var q, U, V, ch, ci, cj, ck, cl, cm, cn, B, co, aq, ar, cp, cq int32
	var C, cr, cs, as, ct, W, cu, at, cv, X, Y, Z, cw, cx, cy, cz int32
	var cA, cB, D, cC, cD, cE, cF, d, e, f, g, cG, cH, cI, cJ, cK int32
	var cL, aa, cM, cN, cO int32
	r = 0
	au = m.G1
	if au == 2 {
		goto h
	}
	ab = r
	F = r
	h = r
i:
	aC = m.G1
	if aC == 2 {
		goto j
	}
	c = r
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	i = ab
m:
	aO = m.G1
	ae = 0
	if base.B2i32(aO == ae)|base.B2i32(c == ae) != 0 {
		goto n
	}
	j = F
o:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(c == 1) != 0 {
		goto p
	}
	k = i
q:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(c == 2) != 0 {
		goto r
	}
	l = j
s:
	aX = m.G1
	if aX == 0 {
		goto t
	}
	n = h
u:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(c == 3) != 0 {
		goto v
	}
	o = k
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(c == 4) != 0 {
		goto z
	}
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	T = o
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(c == 5) != 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 12
	ay = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	aA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ab = az
	F = aB
	h = aA
	goto i
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = g
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = f
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	m.StepsLeft = b
	return
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	c = aI
	goto k
l:
	aK = 1
	aL = m.G0
	ac = 16
	G = aL - ac
	m.G0 = G
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ad
	aM = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	*(*uint8)(unsafe.Add(a, uint32(aM+260))) = uint8(aK)
	m.G0 = G + ac
	aN = *(*int32)(unsafe.Add(a, _consts[47]))
	i = aN
	goto m
n:
	m.StepsLeft = b - 1
	aP = Fn7939(m, 16788211, 6)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		d = i
		e = F
		f = h
		g = 0
		goto a
	}
	j = aP
	goto o
p:
	m.StepsLeft = b - 1
	aS = Fn3427(m, i, j)
	a = m.M
	b = m.StepsLeft
	af = 1
	aT = m.G1
	if aT == af {
		d = i
		e = j
		f = h
		g = af
		goto a
	}
	k = aS
	goto q
r:
	m.StepsLeft = b - 1
	aV = Fn7939(m, 16876910, 6)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		d = k
		e = j
		f = h
		g = 2
		goto a
	}
	l = aV
	goto s
t:
	aY = *(*int32)(unsafe.Add(a, _consts[47]))
	n = aY
	goto u
v:
	a0 = m.G1
	if a0 == 2 {
		goto F
	}
	I = k
	J = l
	s = n
G:
	a8 = m.G1
	if a8 == 2 {
		goto H
	}
	K = 0
I:
	bf = m.G1
	ag = 0
	if base.B2i32(bf == ag)|base.B2i32(K == ag) != 0 {
		goto J
	}
	t = s
K:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(K == 1) != 0 {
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
e:
	bu = m.G1
	if bu == 1 {
		d = k
		e = l
		f = n
		g = 3
		goto a
	}
	o = ak
	goto w
F:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = a5
	J = a6
	s = a7
	goto G
f:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aj
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = I
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ai
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	ak = 0
	goto e
H:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	K = be
	goto I
J:
	m.StepsLeft = b - 1
	bg = Fn3423(m, I, J, s)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		ai = s
		aj = 0
		goto f
	}
	t = bg
	goto K
L:
	m.StepsLeft = b - 1
	Fn8806(m, t)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bj = m.G1
	if bj == ah {
		ai = t
		aj = ah
		goto f
	}
	goto M
N:
	ak = t
	goto e
x:
	*(*int32)(unsafe.Add(a, _consts[48])) = o
	goto y
z:
	bx = m.G1
	if bx == 2 {
		goto O
	}
	v = o
	p = 16794093
	N = 1623
	O = 3
P:
	bG = m.G1
	if bG == 2 {
		goto Q
	}
	w = 0
R:
	bN = m.G1
	al = 0
	if base.B2i32(bN == al)|base.B2i32(w == al) != 0 {
		goto S
	}
	x = v
T:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(w == 1) != 0 {
		goto U
	}
	P = p
V:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(w == 2) != 0 {
		goto W
	}
g:
	b4 = m.G1
	if b4 == 1 {
		d = o
		e = l
		f = n
		g = 4
		goto a
	}
	goto A
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bC
	p = bD
	N = bE
	O = bF
	goto P
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = S
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = O
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	goto g
Q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	w = bM
	goto R
S:
	am = 0
	m.StepsLeft = b - 1
	bO = Fn3433(m, v, am, 10)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		Q = v
		R = p
		S = am
		goto b
	}
	x = bO
	goto T
U:
	m.StepsLeft = b - 1
	bR = Fn7940(m, p)
	a = m.M
	b = m.StepsLeft
	an = 1
	bS = m.G1
	if bS == an {
		Q = x
		R = p
		S = an
		goto b
	}
	P = bR
	goto V
W:
	ao = 1
	m.StepsLeft = b - 1
	Fn8682(m, x, P, N, O, ao)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == ao {
		Q = x
		R = P
		S = 2
		goto b
	}
	goto g
B:
	b6 = *(*int32)(unsafe.Add(a, _consts[48]))
	T = b6
	goto C
D:
	ap = 2
	b8 = m.G1
	if b8 == ap {
		goto X
	}
	A = T
	q = 16788187
	U = 1624
	V = ap
Y:
	ch = m.G1
	if ch == 2 {
		goto Z
	}
	B = 0
aa:
	co = m.G1
	aq = 0
	if base.B2i32(co == aq)|base.B2i32(B == aq) != 0 {
		goto ab
	}
	C = A
ac:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(B == 1) != 0 {
		goto ad
	}
	W = q
ae:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(B == 2) != 0 {
		goto af
	}
c:
	cF = m.G1
	if cF == 1 {
		d = T
		e = l
		f = n
		g = 5
		goto a
	}
	goto E
X:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = cd
	q = ce
	U = cf
	V = cg
	goto Y
d:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = Z
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = V
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	goto c
Z:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	B = cn
	goto aa
ab:
	ar = 0
	m.StepsLeft = b - 1
	cp = Fn3433(m, A, ar, 10)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		X = A
		Y = q
		Z = ar
		goto d
	}
	C = cp
	goto ac
ad:
	m.StepsLeft = b - 1
	cs = Fn7940(m, q)
	a = m.M
	b = m.StepsLeft
	as = 1
	ct = m.G1
	if ct == as {
		X = C
		Y = q
		Z = as
		goto d
	}
	W = cs
	goto ae
af:
	at = 1
	m.StepsLeft = b - 1
	Fn8682(m, C, W, U, V, at)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == at {
		X = C
		Y = W
		Z = 2
		goto d
	}
	goto c
	goto c
}
func Fn3039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	h := m.StepsLeft
	a := m.M
	var i, K, b, c, d, k, l, n, o, L, p, e, N, q, r, s int32
	var t, u, O, v, f, P, w, x, y, z, A, Q, B, g, R, C int32
	var D, E, F, S, G, T, j, H, I, J, U int32
	i = 0
	K = m.G0
	b = K - 16
	c = l0
	d = i
	k = i
	l = i
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
		o = int32(*(*int8)(unsafe.Add(a, uint32(c))))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
		L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		p = n << 8
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
		if L != 0 {
			e = c + 1
		} else {
			e = l0
		}
		N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		q = p | N
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
		r = 8
		s = o << (uint(r) % 32)
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		t = int32(*(*int8)(unsafe.Add(a, uint32(e))))
		u = s | t
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
		O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		v = q << (uint(r) % 32)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
		if O != 0 {
			f = e + 1
		} else {
			f = l0
		}
		P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		w = v | P
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
		x = 8
		y = u << (uint(x) % 32)
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
		z = int32(*(*int8)(unsafe.Add(a, uint32(f))))
		A = y | z
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		B = w << (uint(x) % 32)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
		if Q != 0 {
			g = f + 1
		} else {
			g = l0
		}
		R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		C = B | R
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
		D = A << 8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
		E = int32(*(*int8)(unsafe.Add(a, uint32(g))))
		F = D | E
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
		S = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		G = *(*int32)(unsafe.Add(a, uint32(b+8+l3&1<<2)))
		*(*int32)(unsafe.Add(a, uint32(l1+d))) = G
		T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
		*(*int32)(unsafe.Add(a, uint32(l2+d))) = G ^ T
		j = C ^ F | k
		if S != 0 {
			H = g + 1
		} else {
			H = l0
		}
		I = (E|(t|z))&128 | l
		J = d + 4
		if J != 72 {
			c = H
			d = J
			k = j
			l = I
			continue
		}
		break
		break
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U ^ (65536-(j&65535|int32(uint32(j)>>16)))&(l3<<15&(I<<9))
	m.StepsLeft = h
	return
}
func Fn3045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, o, p, q int32
	var r, E, F, ae, af, ag, ah, ai, aj, ak, k, al, am, G, an, l int32
	var d, ao, H, s, ap, aq, ar, as, at, h, au, av, aw, ax, ay, t int32
	var u, n, I, J, az, aA, aB, aC, aD, aE, aF, K, aG, aH, v, L int32
	var aI, aJ, aK, w, x, aL, N, aM, aN, O, aO, aP, aQ, aR, aS, aT int32
	var aU, i, aV, aW, aX, P, aY, e, aZ, Q, a0, a1, y, f, a2, R int32
	var a3, S, a4, z, a5, a6, A, a7, a8, a9, B, C, D, ba, bb, bc int32
	var bd, be, bf, g, bg, bh, bi int32
	j = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	o = l0
	p = l1
	q = l2
	r = j
	E = j
	F = j
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	k = j
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	l = E
	d = F
h:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(k == H) != 0 {
		goto i
	}
	e = r
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	f = l
l:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	z = e
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
p:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 2) != 0 {
		goto q
	}
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 24
	X = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = Y
	p = Z
	q = aa
	r = ad
	E = ab
	F = ac
	goto d
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = D
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 24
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
	k = ak
	goto f
g:
	am = m.G0
	G = am - 16
	m.G0 = G
	an = *(*int32)(unsafe.Add(a, _consts[50]))
	l = an
	d = G
	goto h
i:
	s = 0
	ap = m.G1
	if ap == 2 {
		goto t
	}
	t = l
	u = 128
	n = 17964340
	I = s
	J = s
u:
	az = m.G1
	if az == 2 {
		goto v
	}
	K = s
w:
	aG = m.G1
	if aG == 0 {
		goto x
	}
	w = I
	x = J
y:
	aL = m.G1
	N = 0
	if base.B2i32(aL == N)|base.B2i32(K == N) != 0 {
		goto z
	}
	O = n
A:
	aO = m.G1
	if aO == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = m.G1
	if aY == 1 {
		B = r
		C = l
		D = 0
		goto a
	}
	e = P
	goto j
t:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = au
	u = av
	n = aw
	I = ay
	J = ax
	goto u
C:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
	P = 0
	goto b
v:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	K = aF
	goto w
x:
	aH = m.G0
	v = aH - 16
	m.G0 = v
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	aI = *(*int32)(unsafe.Add(a, uint32(L+28)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+328)))
	w = aK
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aM = Fn4474(m, w, t, u, n)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto C
	}
	O = aM
	goto A
B:
	m.G0 = x + 16
	P = O
	goto b
k:
	Q = e + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a0&1 == 0 {
		goto D
	}
	y = Q
E:
	*(*int32)(unsafe.Add(a, uint32(y)+120)) = base.B2i32(q&-3 != 0)
	f = y
	goto l
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = a1
	goto E
m:
	R = 2
	m.StepsLeft = b - 1
	a3 = Fn3047(m, e, o, p, R, R)
	a = m.M
	b = m.StepsLeft
	S = 1
	a4 = m.G1
	if a4 == S {
		B = e
		C = f
		D = S
		goto a
	}
	z = a3
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	goto p
q:
	A = 2
	m.StepsLeft = b - 1
	Fn3048(m, f, A, A, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = z
		C = f
		D = A
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	m.G0 = d + 16
	m.StepsLeft = b
	return a9
}
func Fn3064(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a6, a7, a8, a9, ba, l, bb, bc, bd, be, bf, ad, ae, af, K int32
	var r, bg, bh, bi, bj, bk, bl, bm, s, bn, bo, ag, bp, n, t, u int32
	var bq, ah, br, ai, v, bs, bt, bu, bv, bw, f, bx, by, bz, bA, bB int32
	var bC, g, w, x, aj, ak, al, bD, bE, bF, bG, bH, bI, bJ, L, bK int32
	var bL, y, am, an, bM, bN, bO, z, o, N, bP, ao, ap, bQ, bR, c int32
	var bS, bT, aq, h, O, A, P, bU, ar, as, at, au, bV, av, aw, ax int32
	var ay, az, bW, aA, bX, bY, aB, aC, aD, aE, aF, bZ, b0, b1, b2, b3 int32
	var b4, i, b5, b6, b7, aG, b8, Q, b9, B, ca, aH, C, cb, R, cc int32
	var cd, ce, cf, cg, j, ch, ci, cj, ck, cl, cm, S, D, E, F, aI int32
	var aJ, cn, co, cp, cq, cr, cs, ct, T, cu, cv, U, aK, cw, cx, cy int32
	var G, H, V, cz, aL, aM, cA, cB, d, cC, cD, aN, I, J, W, cE int32
	var aO, aP, aQ, cF, aR, aS, aT, aU, cG, aV, cH, cI, aW, aX, aY, aZ int32
	var cJ, cK, cL, cM, cN, cO, k, cP, cQ, cR, a0, a1, cS, p, cT, a2 int32
	var a3, X, Y, cU, cV, cW, a4, cX, a5, cY, Z, aa, ab, ac, cZ, c0 int32
	var c1, c2, c3, c4, q, c5, c6, c7 int32
	e = 0
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	ad = e
	ae = e
	af = e
	K = e
	r = e
i:
	bg = m.G1
	if bg == 2 {
		goto j
	}
	s = e
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	n = ad
	t = ae
	u = af
m:
	bq = m.G1
	if t != 0 {
		goto n
	}
	ah = 1
o:
	if ah != 0 {
		goto p
	}
	B = n
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	C = t
s:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
	p = B
u:
	cT = m.G1
	if cT == 0 {
		goto v
	}
	X = C
	Y = r
w:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(s == 2) != 0 {
		goto x
	}
	a4 = K
y:
	cX = m.G1
	if cX == 0 {
		goto z
	}
A:
	a5 = p
B:
	cY = m.G1
	if cY == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 20
	ba = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ad = bb
	ae = bc
	af = bd
	K = bf
	r = be
	goto i
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ac
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = K
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	m.StepsLeft = b
	return 0
j:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	s = bm
	goto k
l:
	bo = m.G0
	ag = bo - 16
	m.G0 = ag
	bp = *(*int32)(unsafe.Add(a, _consts[32]))
	n = bp
	t = 0
	u = ag
	goto m
n:
	ah = bq
	goto o
p:
	br = m.G1
	ai = 0
	if base.B2i32(br == ai)|base.B2i32(s == ai) != 0 {
		goto D
	}
	Q = n
E:
	b9 = m.G1
	if b9 == 0 {
		a5 = Q
		goto B
	}
	B = Q
	goto q
D:
	v = 0
	bs = m.G1
	if bs == 2 {
		goto F
	}
	g = n
	w = 8199
	x = 24
	aj = v
	ak = v
	al = v
G:
	bD = m.G1
	if bD == 2 {
		goto H
	}
	L = v
I:
	bK = m.G1
	if bK == 0 {
		goto J
	}
	z = aj
	o = ak
	N = al
K:
	bP = m.G1
	ao = 0
	if base.B2i32(bP == ao)|base.B2i32(L == ao) != 0 {
		goto L
	}
	c = x
M:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if c&3 != 0 {
		O = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h&31 != 26 {
		O = h
		goto b
	}
	if h&127002 == 53274 {
		O = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h & -131078
	as = h
	at = aq
	au = o
O:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	av = as
	aw = at
	ax = au
	ay = base.B2i32(bV&64 == 0)
P:
	if ay != 0 {
		goto Q
	}
	az = 1
R:
	if az != 0 {
		goto S
	}
T:
	bY = m.G1
	if bY == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		Z = n
		aa = t
		ab = r
		ac = 0
		goto a
	}
	Q = aG
	goto E
F:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = bx
	w = bC
	x = by
	aj = bz
	ak = bA
	al = bB
	goto G
e:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aF
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = N
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
	aG = 0
	goto d
H:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	L = bJ
	goto I
J:
	bL = m.G0
	y = bL - 16
	m.G0 = y
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = am
	an = 12
	bM = *(*int32)(unsafe.Add(a, uint32(am+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+an)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+328)))
	z = y
	o = bO
	N = y + an
	goto K
L:
	ap = 1
	m.StepsLeft = b - 1
	bQ = Fn4460(m, o, g, w, ap, x, N)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == ap {
		aB = g
		aC = w
		aD = x
		aE = o
		aF = 0
		goto e
	}
	c = bQ
	goto M
N:
	av = g
	aw = w
	ax = o
	ay = g
	goto P
b:
	A = int32(uint32(aq-12) >> 2)
	P = 127
	bU = base.B2i32(uint32(A) < uint32(P))
	if uint32(A) < uint32(P) {
		goto V
	}
	ar = P
W:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ar<<19 | 1610612736
	as = O
	at = A
	au = bU
	goto O
V:
	ar = A
	goto W
Q:
	az = bS
	goto R
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(L == 1) != 0 {
		goto X
	}
Y:
	goto T
X:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bX = m.G1
	if bX == aA {
		aB = av
		aC = aw
		aD = c
		aE = ax
		aF = aA
		goto e
	}
	goto Y
U:
	m.G0 = z + 16
	aG = c
	goto d
r:
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aH
	C = aH
	goto s
t:
	R = 0
	cc = m.G1
	if cc == 2 {
		goto Z
	}
	S = C
	D = B
	E = 7
	F = 24
	aI = R
	aJ = R
aa:
	cn = m.G1
	if cn == 2 {
		goto ab
	}
	T = R
ac:
	cu = m.G1
	if cu == 0 {
		goto ad
	}
	G = S
	H = aI
	V = aJ
ae:
	cz = m.G1
	aL = 0
	if base.B2i32(cz == aL)|base.B2i32(T == aL) != 0 {
		goto af
	}
	d = G
ag:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if d&3 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I&31 != 26 {
		goto c
	}
	if I&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I & -131078
	aP = I
	aQ = aN
ai:
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	aR = aP
	aS = aQ
	aT = base.B2i32(cF&64 == 0)
aj:
	if aT != 0 {
		goto ak
	}
	aU = 1
al:
	if aU != 0 {
		goto am
	}
an:
	cI = m.G1
	if cI == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = 1
	cS = m.G1
	if cS == a1 {
		Z = B
		aa = C
		ab = r
		ac = a1
		goto a
	}
	p = a0
	goto u
Z:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 24
	cg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = ch
	D = cm
	E = ci
	F = cj
	aI = ck
	aJ = cl
	goto aa
g:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aZ
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = V
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	a0 = 0
	goto f
ab:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	T = ct
	goto ac
ad:
	cv = m.G0
	U = cv - 16
	m.G0 = U
	aK = 12
	cw = *(*int32)(unsafe.Add(a, uint32(S+28)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+aK)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+328)))
	G = cy
	H = U
	V = U + aK
	goto ae
af:
	aM = 1
	m.StepsLeft = b - 1
	cA = Fn4460(m, G, D, E, aM, F, V)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aM {
		aW = G
		aX = E
		aY = F
		aZ = 0
		goto g
	}
	d = cA
	goto ag
ah:
	aR = E
	aS = F
	aT = D
	goto aj
c:
	J = int32(uint32(aN-12) >> 2)
	W = 127
	cE = base.B2i32(uint32(J) < uint32(W))
	if uint32(J) < uint32(W) {
		goto ap
	}
	aO = W
aq:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aO<<19 | 1610612736
	aP = cE
	aQ = J
	goto ai
ap:
	aO = J
	goto aq
ak:
	aU = cC
	goto al
am:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(T == 1) != 0 {
		goto ar
	}
as:
	goto an
ar:
	m.StepsLeft = b - 1
	Fn4461(m, d)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cH = m.G1
	if cH == aV {
		aW = d
		aX = aR
		aY = aS
		aZ = aV
		goto g
	}
	goto as
ao:
	m.G0 = H + 16
	a0 = d
	goto f
v:
	a2 = p + 20
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = p + 12
	*(*int64)(unsafe.Add(a, uint32(a3))) = 0
	X = a2
	Y = a3
	goto w
x:
	m.StepsLeft = b - 1
	cV = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		Z = p
		aa = X
		ab = Y
		ac = 2
		goto a
	}
	a4 = cV
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = a4
	goto A
C:
	m.G0 = u + 16
	m.StepsLeft = b
	return a5
}
func Fn3241(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, I, J, K, L, N, g, O, P, Q, R, o, d, z, p, S int32
	var T, U, V, W, X, Y, h, Z, aa, A, ab, B, e, i, ac, ad int32
	var C, ae, af, D, c, ag, E, ah, q, r, j, ai, F, aj, k, s int32
	var ak, G, al, am, f, t, an, ao, u, ap, aq, ar, H, as, v, w int32
	var x, y, at, au, av, aw, ax, ay, l, az, aA, aB int32
	n = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	o = l0
	d = l1
	z = n
	p = n
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	h = n
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	e = o
	i = z
h:
	ac = m.G1
	if ac|i == 0 {
		c = e >> 1
		goto i
	}
	ad = m.G1
	C = 0
	if base.B2i32(ad == C)|base.B2i32(h == C) != 0 {
		goto j
	}
	D = i
k:
	c = D
i:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	r = e
	j = p
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	k = r
	s = c
o:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	f = k
	t = s
b:
	an = m.G1
	if an == 0 {
		goto s
	}
	u = t
t:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	H = f
v:
	as = m.G1
	if as == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = O
	d = R
	z = P
	p = Q
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = y
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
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
	h = Y
	goto f
g:
	aa = *(*int32)(unsafe.Add(a, uint32(o+8)))
	A = 16
	ab = *(*int32)(unsafe.Add(a, uint32(aa+A)))
	B = *(*int32)(unsafe.Add(a, uint32(ab-A)))
	e = B
	i = base.B2i32(B&1 == 0)
	goto h
j:
	m.StepsLeft = b - 1
	ae = Fn5901(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		v = e
		w = i
		x = p
		y = 0
		goto a
	}
	D = ae
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E&8192 != 0 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	q = ah
y:
	r = q
	j = base.B2i32(q < c)
	goto m
x:
	q = int32(uint32(E)>>15) & 127
	goto y
n:
	if j != 0 {
		f = r
		t = c
		goto b
	}
	F = base.B2i32(0 <= c)
	if 0 <= c {
		f = c
		t = F
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[31]))
	k = aj
	s = F
	goto o
p:
	m.StepsLeft = b - 1
	Fn3993(m, k, 16864446, 0)
	a = m.M
	b = m.StepsLeft
	G = 1
	al = m.G1
	if al == G {
		v = k
		w = s
		x = j
		y = G
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ao = *(*int32)(unsafe.Add(a, _consts[32]))
	u = ao
	goto t
u:
	m.StepsLeft = b - 1
	aq = Fn3089(m, d, u, 0, f)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		v = f
		w = u
		x = j
		y = 2
		goto a
	}
	H = aq
	goto v
w:
	m.StepsLeft = b
	return H
}
func Fn3379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, aO, aP, aQ, aR, aS, F, aT, aU, aV, c, ad, d, aW, aX, aY int32
	var aZ, a0, a1, a2, h, a3, a4, ae, i, af, a5, a6, a7, ag, G, a8 int32
	var a9, ba, bb, bc, p, bd, be, bf, bg, H, q, ah, ai, bh, bi, bj int32
	var bk, bl, bm, bn, I, bo, bp, j, bq, br, r, s, f, t, bs, aj int32
	var ak, bt, bu, al, bv, am, bw, bx, an, J, K, L, by, bz, ao, bA int32
	var bB, bC, ap, aq, ar, as, bD, bE, bF, bG, bH, bI, u, bJ, bK, bL int32
	var at, bM, k, bN, bO, bP, l, bQ, bR, au, bS, N, O, bT, av, bU int32
	var bV, n, v, bW, P, bX, bY, bZ, b0, b1, w, b2, b3, b4, b5, Q int32
	var x, aw, ax, b6, b7, b8, b9, ca, cb, cc, R, cd, ce, o, cf, cg int32
	var y, z, g, A, ch, ay, az, ci, cj, aA, ck, aB, cl, cm, aC, S int32
	var T, U, cn, co, aD, cp, cq, cr, aE, aF, aG, aH, cs, ct, cu, cv int32
	var cw, cx, B, cy, cz, cA, aI, cB, V, cC, aJ, cD, cE, cF, cG, cH int32
	var W, cI, cJ, cK, aK, e, X, cL, cM, cN, cO, cP, cQ, cR, aL, cS int32
	var cT, cU, Y, cV, aM, Z, cW, aN, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, aa, c7, c8, c9, da, db, C, D, E, dc, dd, de, df, dg int32
	var dh, ab, di, dj, dk int32
	_, _ = bz, co
	ac = 0
	aO = m.G1
	if aO == 2 {
		goto j
	}
	c = l0
	ad = l1
	d = l2
k:
	aW = m.G1
	if aW == 2 {
		goto l
	}
	h = ac
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	i = ad
	af = ac
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
q:
	a7 = m.G1
	ag = 0
	if base.B2i32(a7 == ag)|base.B2i32(h == ag) != 0 {
		goto r
	}
	k = d
s:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	l = k
b:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	O = c
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	n = O
	v = l
z:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	V = v
B:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
c:
	db = m.G1
	if db == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	aU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = aT
	ad = aU
	d = aV
	goto k
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = E
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = C
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = D
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	m.StepsLeft = b
	return 0
l:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	h = a2
	goto m
n:
	a4 = m.G0
	ae = a4 - 16
	m.G0 = ae
	i = ae
	af = base.B2i32(c == 0)
	goto o
p:
	if af != 0 {
		l = d
		goto b
	}
	if c&3 != 0 {
		l = d
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch a6 & 31 {
	case 0:
		goto c
	default:
		l = d
		goto b
	case 2, 3:
		n = c
		v = d
		goto z
	case 28:
	}
	goto q
r:
	G = 0
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	H = c
	q = d
	ah = G
	ai = G
F:
	bh = m.G1
	if bh == 2 {
		goto G
	}
	I = G
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	r = H
	s = q
	f = ah
	t = ai
J:
	bs = m.G1
	aj = 0
	if base.B2i32(bs == aj)|base.B2i32(I == aj) != 0 {
		goto K
	}
	al = s
L:
	bv = m.G1
	if bv == 0 {
		goto M
	}
	J = r
	K = al
	L = t
N:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(I == 1) != 0 {
		goto O
	}
P:
	bB = m.G1
	if bB == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bM = m.G1
	if bM == 1 {
		C = c
		D = d
		E = 0
		goto a
	}
	k = at
	goto s
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	be = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = bd
	q = bg
	ah = be
	ai = bf
	goto F
f:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = as
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ar
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	at = 0
	goto e
G:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	I = bn
	goto H
I:
	bp = m.G0
	j = bp - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(q+68)))
	r = 0
	s = br
	f = j
	t = j + 12
	goto J
K:
	ak = 0
	m.StepsLeft = b - 1
	bt = Fn7475(m, s, t, ak)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		ap = r
		aq = s
		ar = t
		as = ak
		goto f
	}
	al = bt
	goto L
M:
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	if bw&1 != 0 {
		goto R
	}
	an = r
S:
	J = an
	K = f + 4
	L = f + 8
	goto N
R:
	bx = *(*int32)(unsafe.Add(a, uint32(am+96)))
	an = bx
	goto S
O:
	m.StepsLeft = b - 1
	bz = Fn7475(m, J, K, L)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bA = m.G1
	if bA == ao {
		ap = J
		aq = K
		ar = L
		as = ao
		goto f
	}
	goto P
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + 16
	at = bC
	goto e
t:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(k+78))))
	if bO&12 == 4 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn4615(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
T:
	bP = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	Fn7971(m, bP)
	a = m.M
	b = m.StepsLeft
	goto U
u:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bR & 31
	if uint32(au) <= 30 {
		goto V
	}
	N = 0
W:
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	O = N
	goto v
V:
	bS = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[52])))
	N = bS
	goto W
w:
	m.StepsLeft = b - 1
	Fn4013(m, 16815730, i)
	a = m.M
	b = m.StepsLeft
	av = 1
	bU = m.G1
	if bU == av {
		C = O
		D = l
		E = av
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	P = 0
	bX = m.G1
	if bX == 2 {
		goto X
	}
	Q = n
	x = v
	aw = P
	ax = P
Y:
	b6 = m.G1
	if b6 == 2 {
		goto Z
	}
	R = P
aa:
	cd = m.G1
	if cd == 0 {
		goto ab
	}
	y = Q
	z = x
	g = aw
	A = ax
ac:
	ch = m.G1
	ay = 0
	if base.B2i32(ch == ay)|base.B2i32(R == ay) != 0 {
		goto ad
	}
	aA = z
ae:
	ck = m.G1
	if ck == 0 {
		goto af
	}
	S = y
	T = aA
	U = A
ag:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(R == 1) != 0 {
		goto ah
	}
ai:
	cq = m.G1
	if cq == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cB = m.G1
	if cB == 1 {
		C = n
		D = v
		E = 2
		goto a
	}
	V = aI
	goto B
X:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Q = b2
	x = b5
	aw = b3
	ax = b4
	goto Y
h:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aH
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aG
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	aI = 0
	goto g
Z:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	R = cc
	goto aa
ab:
	ce = m.G0
	o = ce - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(x+68)))
	y = 0
	z = cg
	g = o
	A = o + 12
	goto ac
ad:
	az = 0
	m.StepsLeft = b - 1
	ci = Fn7475(m, z, A, az)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aE = y
		aF = z
		aG = A
		aH = az
		goto h
	}
	aA = ci
	goto ae
af:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+2)))
	if cl&1 != 0 {
		goto ak
	}
	aC = y
al:
	S = aC
	T = g + 4
	U = g + 8
	goto ag
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(aB+96)))
	aC = cm
	goto al
ah:
	m.StepsLeft = b - 1
	co = Fn7475(m, S, T, U)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cp = m.G1
	if cp == aD {
		aE = S
		aF = T
		aG = U
		aH = aD
		goto h
	}
	goto ai
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 16
	aI = cr
	goto g
C:
	aJ = 0
	cD = m.G1
	if cD == 2 {
		goto am
	}
	aK = n
	e = V
	X = aJ
an:
	cL = m.G1
	if cL == 2 {
		goto ao
	}
	aL = aJ
ap:
	cS = m.G1
	if cS == 0 {
		goto aq
	}
	Y = aK
ar:
	cV = m.G1
	if cV == 0 {
		goto as
	}
	Z = Y
at:
	cW = m.G1
	aN = 0
	if base.B2i32(cW == aN)|base.B2i32(aL == aN) != 0 {
		goto au
	}
d:
	cY = m.G1
	if cY == 0 {
		goto av
	}
i:
	da = m.G1
	if da == 1 {
		C = n
		D = V
		E = 3
		goto a
	}
	goto c
am:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 12
	cH = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(W)))
	cJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aK = cI
	e = cJ
	X = cK
	goto an
aw:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	goto i
ao:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aL = cR
	goto ap
aq:
	cT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	Fn7971(m, cT)
	a = m.M
	b = m.StepsLeft
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(e+78))))
	Y = cU & 2
	goto ar
as:
	if Y != 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if aM == 0 {
		goto d
	}
	Z = aM
	goto at
au:
	m.StepsLeft = b - 1
	Fn4962(m, Z)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aw
	}
	goto d
av:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+77))))
	if cZ == 1 {
		goto ax
	}
ay:
	if X == 0 {
		goto az
	}
aA:
	goto i
ax:
	c0 = *(*int32)(unsafe.Add(a, uint32(e+36)))
	m.StepsLeft = b - 1
	Fn4615(m, c0)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	goto aA
D:
	m.G0 = i + 16
	m.StepsLeft = b
	return 0
}
func Fn3520(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a2, a3, a4, a5, a6, l, a7, a8, a9, ba, f, E, F, z, bb int32
	var bc, bd, be, bf, bg, bh, i, bi, bj, G, bk, n, c, bl, H, bm int32
	var bn, bo, bp, bq, br, bs, o, bt, bu, bv, bw, bx, by, bz, bA, I int32
	var bB, bC, J, bD, K, bE, bF, bG, bH, bI, L, bJ, bK, bL, bM, bN int32
	var N, bO, g, bP, bQ, O, bR, bS, P, bT, Q, j, bU, bV, p, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, q, b4, b5, b6, b7, b8, b9, ca, cb int32
	var R, cc, cd, S, ce, T, cf, cg, ch, ci, cj, U, ck, cl, cm, cn int32
	var co, V, cp, h, cq, cr, W, cs, ct, cu, X, Y, cv, Z, aa, A int32
	var ab, r, s, t, cw, cx, cy, cz, cA, cB, u, cC, cD, cE int32
	var ac, ad, B, ae, af, ag, ah, ai, aj, ak, al, am, C, an, ao, ap int64
	var aq, ar, as, d, cF, at, cG, au, cH, av, cI, aw, cJ, ax, cK, ay int64
	var cL, D, az, v, aA, aB, w, aC, e, aD, aE, x, aF, aG, aH, aI int64
	var y, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1 int64
	k = 0
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	f = l0
	E = k
	F = k
	z = k
k:
	bb = m.G1
	if bb == 2 {
		goto l
	}
	i = k
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	n = E
	c = F
o:
	bl = m.G1
	H = 0
	if base.B2i32(bl == H)|base.B2i32(i == H) != 0 {
		goto p
	}
	g = n
q:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto r
	}
	O = base.B2i32(g&1 == 0)
s:
	if bP|O != 0 {
		goto t
	}
	j = g >> 1
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	p = f
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	h = p
y:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto z
	}
	W = base.B2i32(h&1 == 0)
A:
	if cq|W != 0 {
		goto B
	}
	Y = h >> 1
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = a7
	E = ba
	F = a8
	z = a9
	goto k
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = t
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = z
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	m.StepsLeft = b
	return 0
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	i = bh
	goto m
n:
	bj = m.G0
	G = bj - 16
	m.G0 = G
	bk = *(*int32)(unsafe.Add(a, uint32(f+12)))
	n = bk
	c = G
	goto o
p:
	bm = m.G1
	if bm == 2 {
		goto E
	}
	o = n
F:
	bt = m.G1
	bu = m.G1
	if bu == 2 {
		goto G
	}
	I = 0
H:
	if base.B2i32(bt == 0)|base.B2i32(I == 0) != 0 {
		goto I
	}
	J = o
J:
	bD = m.G1
	if bD == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bO = m.G1
	if bO == 1 {
		r = f
		s = n
		t = 0
		goto a
	}
	g = N
	goto q
E:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	o = bs
	goto F
L:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + L
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = o
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + L
	N = 0
	goto b
G:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	I = bA
	goto H
I:
	m.StepsLeft = b - 1
	bB = Fn4725(m, o, 2612)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto L
	}
	J = bB
	goto J
K:
	K = 1
	N = J<<(uint(K)%32) | K
	goto b
r:
	O = z
	goto s
t:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 1) != 0 {
		goto M
	}
	Q = g
N:
	j = Q
	goto u
M:
	m.StepsLeft = b - 1
	bS = Fn5901(m, g)
	a = m.M
	b = m.StepsLeft
	P = 1
	bT = m.G1
	if bT == P {
		r = f
		s = g
		t = P
		goto a
	}
	Q = bS
	goto N
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	bV = *(*int32)(unsafe.Add(a, uint32(f+16)))
	p = bV
	goto w
x:
	bX = m.G1
	if bX == 2 {
		goto O
	}
	q = p
P:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto Q
	}
	R = 0
R:
	if base.B2i32(b4 == 0)|base.B2i32(R == 0) != 0 {
		goto S
	}
	S = q
T:
	ce = m.G1
	if ce == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cp = m.G1
	if cp == 1 {
		r = p
		s = j
		t = 2
		goto a
	}
	h = V
	goto y
O:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	q = b3
	goto P
V:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + U
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = q
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + U
	V = 0
	goto c
Q:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	R = cb
	goto R
S:
	m.StepsLeft = b - 1
	cc = Fn4725(m, q, 2612)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto V
	}
	S = cc
	goto T
U:
	T = 1
	V = S<<(uint(T)%32) | T
	goto c
z:
	W = j
	goto A
B:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	X = h
X:
	Y = X
	goto C
W:
	m.StepsLeft = b - 1
	ct = Fn5901(m, h)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		r = h
		s = j
		t = 3
		goto a
	}
	X = ct
	goto X
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	Z = 8
	ac = *(*int64)(unsafe.Add(a, _consts[53]))
	aa = c + 16
	ad = *(*int64)(unsafe.Add(a, _consts[54]))
	A = c + Z
	B = ad ^ 7237128888997146477
	ae = ac ^ 7816392313619706465
	af = ac ^ 8317987319222330741
	ag = ad ^ 8387220255154660723
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int64)(unsafe.Add(a, uint32(A)))
	ai = ah ^ ag
	aj = ai + ae
	ak = B + af
	al = ak ^ base.I64_rotl(B, int64(13))
	am = aj + al
	C = am ^ base.I64_rotl(al, int64(17))
	an = base.I64_rotl(ai, int64(16)) ^ aj
	ao = 32
	ap = an + base.I64_rotl(ak, ao)
	aq = base.I64_rotl(an, int64(21)) ^ ap
	ar = base.I64_rotl(am, ao)
	as = ah ^ ap
	ab = A + 8
	if ab != aa {
		A = ab
		B = C
		ae = ar
		af = as
		ag = aq
		goto Y
	}
	d = base.I64_extend_i32_u(Z) << 56
	switch int32(-1) {
	case 0:
		ay = d
		goto d
	case 1:
		ax = d
		goto e
	case 2:
		aw = d
		goto f
	case 3:
		av = d
		goto g
	case 4:
		au = d
		goto h
	case 5:
		at = d
		goto i
	case 6:
		goto Z
	default:
		D = d
	}
aa:
	az = D ^ aq
	v = 16
	aA = ar + az
	aB = base.I64_rotl(az, v) ^ aA
	w = 21
	aC = C + as
	e = 32
	aD = aB + base.I64_rotl(aC, e)
	aE = base.I64_rotl(aB, w) ^ aD
	x = 13
	aF = aC ^ base.I64_rotl(C, x)
	aG = aA + aF
	aH = base.I64_rotl(aG, e) ^ 255 + aE
	aI = base.I64_rotl(aE, v) ^ aH
	y = 17
	aJ = aG ^ base.I64_rotl(aF, y)
	aK = aJ + (D ^ aD)
	aL = base.I64_rotl(aK, e) + aI
	aM = base.I64_rotl(aI, w) ^ aL
	aN = aK ^ base.I64_rotl(aJ, x)
	aO = aN + aH
	aP = base.I64_rotl(aO, e) + aM
	aQ = base.I64_rotl(aM, v) ^ aP
	aR = base.I64_rotl(aN, y) ^ aO
	aS = aR + aL
	aT = base.I64_rotl(aS, e) + aQ
	aU = base.I64_rotl(aQ, w) ^ aT
	aV = base.I64_rotl(aR, x) ^ aS
	aW = aV + aP
	aX = base.I64_rotl(aW, e) + aU
	aY = base.I64_rotl(aV, y) ^ aW
	aZ = base.I64_rotl(aY, x) ^ (aY + aT)
	a0 = aZ + aX
	a1 = base.I64_rotl(base.I64_rotl(aU, v)^aX, w) ^ base.I64_rotl(aZ, y) ^ base.I64_rotl(a0, e) ^ a0
	m.G0 = c + 16
	m.StepsLeft = b
	return base.I32_wrap_i64(int64(uint64(a1)>>(uint(e)%64)) ^ a1)
d:
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aa))))
	D = ay | cL
	goto aa
e:
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	ay = cK<<8 | ax
	goto d
f:
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	ax = cJ<<16 | aw
	goto e
g:
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(c+19))))
	aw = cI<<24 | av
	goto f
h:
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	av = cH<<32 | au
	goto g
i:
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	au = cG<<40 | at
	goto h
Z:
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	at = cF<<48 | d
	goto i
}
func Fn3616(m *base.Module) int32 {
	b := m.M
	var c, d, e, f, g, a int32
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[15]))
	if d < c {
		a = c
	} else {
		e = d & 16777215
		f = *(*int32)(unsafe.Add(b, _consts[16]))
		if f <= e {
			a = 0
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(e<<4)+uint32(_consts[17])))
			a = g
		}
	}
	return a
}
func Fn3644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ax, ay, az, aA, aB, g, aC, aD, aE, aF, aG, d, e, o, Q int32
	var R, aH, aI, aJ, aK, aL, aM, aN, h, aO, aP, S, T, y, U, z int32
	var A, aQ, V, aR, W, X, B, C, i, j, Y, Z, aa, ab, D, E int32
	var ac, ad, p, aS, ae, F, aT, aU, aV, aW, aX, G, aY, aZ, a0, q int32
	var af, ag, a1, a2, a3, a4, a5, a6, a7, H, a8, a9, c, I, ba, bb int32
	var r, f, J, bc, ah, bd, be, K, bf, s, L, bg, bh, ai, bi, aj int32
	var bj, ak, al, am, bk, bl, bm, bn, bo, bp, N, bq, br, bs, an, bt int32
	var t, bu, ao, bv, u, bw, ap, bx, by, bz, bA, bB, aq, bC, bD, k int32
	var ar, bE, bF, bG, bH, bI, bJ, bK, as, bL, bM, O, bN, at, bO, bP int32
	var au, bQ, bR, bS, bT, bU, bV, bW, av, bX, bY, bZ, aw, b0, P, b1 int32
	var b2, b3, b4, v, w, x, b5, b6, b7, b8, b9, ca, l, cb, cc, cd int32
	_ = b2
	n = 0
	ax = m.G1
	if ax == 2 {
		goto f
	}
	d = l0
	e = l1
	o = l2
	Q = n
	R = n
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	h = n
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	y = o
	U = n
	z = Q
	A = R
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	p = y
m:
	aS = m.G1
	ae = 0
	if base.B2i32(aS == ae)|base.B2i32(h == ae) != 0 {
		goto n
	}
	t = p
o:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	u = t
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
	P = d
t:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 3) != 0 {
		goto u
	}
a:
	b4 = m.G1
	if b4 == 0 {
		goto v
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
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = aC
	e = aD
	o = aE
	Q = aG
	R = aF
	goto g
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = x
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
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
	h = aN
	goto i
j:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	S = *(*int32)(unsafe.Add(a, uint32(o+4)))
	m.StepsLeft = b - 1
	T = Fn3087(m, S, e)
	a = m.M
	b = m.StepsLeft
	y = T
	U = base.B2i32(T != 2)
	z = S
	A = aP
	goto k
l:
	if U != 0 {
		u = y
		goto r
	}
	if e < 0 {
		goto a
	}
	V = e & 16777215
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	if aR <= V {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(V<<4)+uint32(_consts[17])))
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	B = d
	C = X
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if j != 0 {
		goto x
	}
	Y = 0
y:
	if Y == 0 {
		goto z
	}
	ab = 1
	if uint32((i-65)&255) < 26 {
		goto A
	}
	D = i
B:
	if uint32((j-65)&255) < 26 {
		goto C
	}
	E = j
D:
	if D == E&255 {
		B = B + ab
		C = C + ab
		goto w
	}
	if base.I32_extend8_s(E) < base.I32_extend8_s(D) {
		goto E
	}
	ac = -1
F:
	ad = ac
G:
	if ad == 0 {
		goto a
	}
	p = X
	goto m
x:
	Y = i
	goto y
z:
	if j&255 != 0 {
		goto H
	}
	Z = 0
I:
	if i != 0 {
		goto J
	}
	aa = Z
K:
	ad = aa
	goto G
H:
	Z = -1
	goto I
J:
	aa = 1
	goto K
A:
	D = i | 32
	goto B
C:
	E = j | 32
	goto D
E:
	ac = 1
	goto F
n:
	F = 0
	aT = m.G1
	if aT == 2 {
		goto L
	}
	q = p
	af = F
	ag = F
M:
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	H = F
O:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	r = q
	f = af
	J = ag
Q:
	bc = m.G1
	ah = 0
	if base.B2i32(bc == ah)|base.B2i32(H == ah) != 0 {
		goto R
	}
	K = r
S:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	s = K
	L = J
U:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(H == 1) != 0 {
		goto V
	}
	aj = s
W:
	bj = m.G1
	if bj == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = m.G1
	if bt == 1 {
		v = d
		w = p
		x = 0
		goto b
	}
	t = an
	goto o
L:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q = aY
	af = a0
	ag = aZ
	goto M
d:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = am
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ak
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = al
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	an = 0
	goto c
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	H = a7
	goto O
P:
	a9 = m.G0
	c = a9 - 32
	m.G0 = c
	m.StepsLeft = b - 1
	I = Fn9840(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ba
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bb)
	r = c + 4
	f = c
	J = I
	goto Q
R:
	m.StepsLeft = b - 1
	bd = Fn7529(m, r)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		ak = r
		al = J
		am = 0
		goto d
	}
	K = bd
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
	s = f + 4
	L = f + 30
	goto U
V:
	m.StepsLeft = b - 1
	bh = Fn7513(m, 18726576, s, L)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bi = m.G1
	if bi == ai {
		ak = s
		al = L
		am = ai
		goto d
	}
	aj = bh
	goto W
X:
	m.G0 = f + 32
	an = aj
	goto c
p:
	m.StepsLeft = b - 1
	Fn3075(m, z, e, t)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bv = m.G1
	if bv == ao {
		v = d
		w = t
		x = ao
		goto b
	}
	goto q
s:
	ap = 0
	bx = m.G1
	if bx == 2 {
		goto Y
	}
	k = d
	ar = ap
Z:
	bE = m.G1
	if bE == 2 {
		goto aa
	}
	as = ap
ab:
	bL = m.G1
	if bL == 0 {
		goto ac
	}
	O = ar
ad:
	bN = m.G1
	at = 0
	if base.B2i32(bN == at)|base.B2i32(as == at) != 0 {
		goto ae
	}
	au = k
af:
	bQ = m.G1
	if bQ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b0 = m.G1
	if b0 == 1 {
		v = d
		w = u
		x = 2
		goto b
	}
	P = aw
	goto t
Y:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	bD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	k = bC
	ar = bD
	goto Z
ah:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(av))) = k
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = O
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	aw = 0
	goto e
aa:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	as = bK
	goto ab
ac:
	m.StepsLeft = b - 1
	bM = Fn9840(m, k)
	a = m.M
	b = m.StepsLeft
	O = bM
	goto ad
ae:
	m.StepsLeft = b - 1
	bO = Fn7679(m, k, O)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ah
	}
	au = bO
	goto af
ag:
	aw = au
	goto e
u:
	m.StepsLeft = b - 1
	b2 = Fn4775(m, A, P, u)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		v = P
		w = u
		x = 3
		goto b
	}
	goto a
v:
	m.StepsLeft = b
	return 0
}
func Fn3662(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bD, bE, bF, bG, bH, X, bI, bJ, bK, p, aL, Y, bL, bM, bN int32
	var bO, bP, bQ, bR, i, bS, bT, aM, Z, aN, bU, bV, D, bW, bX, aa int32
	var aO, bY, aP, bZ, b0, E, aQ, aR, b1, aS, F, ab, b2, aT, G, b3 int32
	var b4, b5, b6, b7, j, b8, b9, ca, cb, cc, cd, H, ac, ad, ae, af int32
	var aU, ce, cf, cg, ch, ci, cj, ck, aV, cl, cm, ag, cn, aW, co, cp int32
	var aX, cq, cr, cs, ct, cu, cv, cw, k, cx, cy, cz, aY, cA, ah, cB int32
	var d, ai, I, cC, l, cD, cE, cF, cG, cH, q, cI, cJ, cK, cL, cM int32
	var aZ, a0, a1, aj, J, cN, cO, cP, cQ, cR, cS, cT, K, cU, cV, a2 int32
	var cW, cX, r, L, N, cY, a3, cZ, a4, c0, c1, ak, c2, O, c3, a5 int32
	var P, c4, c5, a6, c6, s, c7, a7, a8, al, am, c8, c9, da, a9, db int32
	var ba, dc, an, ao, ap, aq, dd, de, df, dg, dh, di, t, dj, dk, dl int32
	var bb, bc, dm, c, dn, do, dp, u, dq, dr, bd, be, ds, bf, ar, dt int32
	var du, dv, dw, dx, e, dy, dz, dA, dB, dC, dD, dE, as, at, au, v int32
	var bg, Q, R, dF, dG, dH, dI, dJ, dK, dL, av, dM, dN, f, bh, aw int32
	var w, dO, bi, bj, dP, dQ, x, dR, dS, bk, ax, ay, dT, dU, bl, dV int32
	var bm, dW, bn, bo, bp, bq, dX, dY, dZ, d0, d1, d2, g, d3, d4, d5 int32
	var br, d6, bs, d7, az, d8, S, d9, ea, eb, ec, ed, n, ee, ef, eg int32
	var eh, ei, ej, aA, T, aB, U, aC, bt, ek, el, em, en, eo, ep, eq int32
	var aD, er, es, h, aE, V, aF, y, et, bu, aG, eu, bv, bw, ev, ew int32
	var aH, ex, bx, aI, aJ, ey, ez, by, eA, eB, bz, bA, bB, bC, eC, eD int32
	var eE, eF, eG, eH, o, eI, eJ, eK, eL, eM, z, A, B, C, eN, eO int32
	var eP, eQ, eR, eS, aK, eT, eU, eV int32
	_ = ez
	W = 0
	bD = m.G1
	if bD == 2 {
		goto i
	}
	p = l0
	aL = W
	Y = W
j:
	bL = m.G1
	if bL == 2 {
		goto k
	}
	i = W
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	D = aL
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	F = D
	ab = Y
p:
	b2 = m.G1
	aT = 0
	if base.B2i32(b2 == aT)|base.B2i32(i == aT) != 0 {
		goto q
	}
	ah = p
r:
	cB = m.G1
	if cB == 0 {
		goto s
	}
	d = ah
	ai = F
	I = ab
t:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	c = ai
v:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	u = I
x:
	dq = m.G1
	dr = m.G1
	if dr != 0 {
		goto y
	}
	bd = base.B2i32(u == 0)
z:
	if bd != 0 {
		goto A
	}
	be = 1
B:
	if be != 0 {
		goto C
	}
	az = d
D:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(i == 4) != 0 {
		goto E
	}
F:
	eM = m.G1
	if eM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	bJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	p = bI
	aL = bK
	Y = bJ
	goto j
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = C
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = z
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = B
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 12
	m.StepsLeft = b
	return 0
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	i = bR
	goto l
m:
	bT = m.G0
	aM = 16
	Z = bT - aM
	m.G0 = Z
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aN
	bU = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	m.StepsLeft = b - 1
	bV = Fn8588(m, bU)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aM
	D = base.B2i32(bV != 0)
	goto n
o:
	if D != 0 {
		d = p
		ai = D
		I = Y
		goto t
	}
	bX = m.G0
	aa = bX - 16
	m.G0 = aa
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aO
	bY = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	aP = Fn8605(m, bY)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto H
	}
	E = 0
I:
	m.G0 = aa + 16
	aQ = 0
	aR = base.B2i32(E&1 == aQ)
	if aR == aQ {
		goto J
	}
	m.StepsLeft = b - 1
	b1 = Fn7945(m, E)
	a = m.M
	b = m.StepsLeft
	aS = b1
K:
	F = aS
	ab = aR
	goto p
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+32)))
	E = b0
	goto I
J:
	aS = E<<8 | 14
	goto K
q:
	G = 0
	b3 = m.G1
	if b3 == 2 {
		goto L
	}
	H = p
	ac = F
	ad = G
	ae = G
	af = 1976
	aU = G
M:
	ce = m.G1
	if ce == 2 {
		goto N
	}
	aV = G
O:
	cl = m.G1
	if cl == 0 {
		goto P
	}
	ag = aU
Q:
	cn = m.G1
	aW = 0
	if base.B2i32(cn == aW)|base.B2i32(aV == aW) != 0 {
		goto R
	}
	aX = H
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cA = m.G1
	if cA == 1 {
		z = p
		A = F
		B = ab
		C = 0
		goto a
	}
	ah = aY
	goto r
L:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	H = b8
	ac = b9
	ad = ca
	ae = cb
	af = cc
	aU = cd
	goto M
U:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ag
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 24
	aY = 0
	goto c
N:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aV = ck
	goto O
P:
	m.StepsLeft = b - 1
	cm = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ag = cm
	goto Q
R:
	m.StepsLeft = b - 1
	co = Fn3843(m, H, ac, ad, ae, af, ag)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto U
	}
	aX = co
	goto S
T:
	aY = aX
	goto c
s:
	m.StepsLeft = b
	return ah
u:
	l = 0
	cD = m.G1
	if cD == 2 {
		goto V
	}
	aZ = l
	a0 = l
	a1 = l
	aj = l
	J = l
W:
	cN = m.G1
	if cN == 2 {
		goto X
	}
	K = l
Y:
	cU = m.G1
	if cU == 0 {
		goto Z
	}
	r = aZ
	L = a0
	N = a1
aa:
	cY = m.G1
	if L != 0 {
		goto ab
	}
	a3 = 1
ac:
	if a3 != 0 {
		goto ad
	}
	O = r
ae:
	c3 = m.G1
	if c3 == 0 {
		goto af
	}
	P = L
ag:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(K == 1) != 0 {
		goto ah
	}
	s = O
ai:
	c7 = m.G1
	if c7 == 0 {
		goto aj
	}
	al = P
	am = J
ak:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(K == 2) != 0 {
		goto al
	}
	a9 = aj
am:
	db = m.G1
	if db == 0 {
		goto an
	}
ao:
	ba = s
ap:
	dc = m.G1
	if dc == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bc = 1
	dm = m.G1
	if dm == bc {
		z = d
		A = ai
		B = I
		C = bc
		goto a
	}
	c = bb
	goto v
V:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aZ = cI
	a0 = cJ
	a1 = cK
	aj = cM
	J = cL
	goto W
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aq
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aj
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	bb = 0
	goto d
X:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	K = cT
	goto Y
Z:
	cV = m.G0
	a2 = cV - 16
	m.G0 = a2
	cW = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	cX = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	r = cW
	L = base.B2i32(cX == 0)
	N = a2
	goto aa
ab:
	a3 = cY
	goto ac
ad:
	cZ = m.G1
	a4 = 0
	if base.B2i32(cZ == a4)|base.B2i32(K == a4) != 0 {
		goto ar
	}
	ak = r
as:
	c2 = m.G1
	if c2 == 0 {
		ba = ak
		goto ap
	}
	O = ak
	goto ae
ar:
	m.StepsLeft = b - 1
	c0 = Fn4463(m, r, 8199, 24)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		an = r
		ao = L
		ap = J
		aq = 0
		goto b
	}
	ak = c0
	goto as
af:
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a5
	P = a5
	goto ag
ah:
	m.StepsLeft = b - 1
	c5 = Fn4462(m, P, O, 7, 24)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c6 = m.G1
	if c6 == a6 {
		an = O
		ao = P
		ap = J
		aq = a6
		goto b
	}
	s = c5
	goto ai
aj:
	a7 = s + 20
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = s + 12
	*(*int64)(unsafe.Add(a, uint32(a8))) = 0
	al = a7
	am = a8
	goto ak
al:
	m.StepsLeft = b - 1
	c9 = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		an = s
		ao = al
		ap = am
		aq = 2
		goto b
	}
	a9 = c9
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = a9
	goto ao
aq:
	m.G0 = N + 16
	bb = ba
	goto d
w:
	m.StepsLeft = b - 1
	do = Fn6427(m)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = d
		A = c
		B = I
		C = 2
		goto a
	}
	u = do
	goto x
y:
	bd = u
	goto z
A:
	be = dq
	goto B
C:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(i == 3) != 0 {
		goto at
	}
	bs = d
au:
	d7 = m.G1
	if d7 == 0 {
		goto av
	}
	az = bs
	goto D
at:
	bf = 2
	ar = 0
	dt = m.G1
	if dt == bf {
		goto aw
	}
	as = d
	at = 1986
	au = c
	v = bf
	bg = ar
	Q = ar
	R = 3169
ax:
	dF = m.G1
	if dF == 2 {
		goto ay
	}
	av = ar
az:
	dM = m.G1
	if dM == 0 {
		goto aA
	}
	aw = as
	w = bg
aB:
	dO = m.G1
	bi = 0
	if base.B2i32(dO == bi)|base.B2i32(av == bi) != 0 {
		goto aC
	}
	x = Q
aD:
	dR = m.G1
	if dR == 0 {
		goto aE
	}
	ax = aw
	ay = R
aF:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(av == 1) != 0 {
		goto aG
	}
	bm = v
aH:
	dW = m.G1
	if dW == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d6 = m.G1
	if d6 == 1 {
		z = d
		A = c
		B = u
		C = 3
		goto a
	}
	bs = br
	goto au
aw:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 28
	dx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	as = dy
	at = dB
	au = dC
	v = dD
	bg = dE
	Q = dA
	R = dz
	goto ax
f:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bq
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 28
	br = 0
	goto e
ay:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	av = dL
	goto az
aA:
	dN = m.G0
	f = dN - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	bh = v & 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bh
	aw = bh
	w = f
	goto aB
aC:
	bj = 0
	m.StepsLeft = b - 1
	dP = Fn6413(m, at, au, bj, -1)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bn = aw
		bo = Q
		bp = R
		bq = bj
		goto f
	}
	x = dP
	goto aD
aE:
	if v&2 != 0 {
		goto aJ
	}
aK:
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = bk
	ax = w + 8
	ay = bk
	goto aF
aJ:
	dS = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = dS | 262144
	goto aK
aG:
	m.StepsLeft = b - 1
	dU = Fn8784(m, 4743, ax, x, ay)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dV = m.G1
	if dV == bl {
		bn = ax
		bo = x
		bp = ay
		bq = bl
		goto f
	}
	bm = dU
	goto aH
aI:
	m.G0 = w + 32
	br = bm
	goto e
av:
	m.StepsLeft = b
	return c
E:
	S = 0
	d9 = m.G1
	if d9 == 2 {
		goto aL
	}
	aA = az
	T = 3169
	aB = S
	U = 1987
	aC = c
	bt = S
aM:
	ek = m.G1
	if ek == 2 {
		goto aN
	}
	aD = S
aO:
	er = m.G1
	if er == 0 {
		goto aP
	}
	V = aA
	aF = aB
	y = bt
aQ:
	et = m.G1
	if V != 0 {
		goto aR
	}
	bu = 1
aS:
	aG = 0
	eu = m.G1
	if base.B2i32(eu == aG)|base.B2i32(aD == aG) != 0 {
		goto aT
	}
	bv = aG
aU:
	if bv != 0 {
		goto aV
	}
	aH = aF
aW:
	ex = m.G1
	if ex == 0 {
		goto aX
	}
	aI = V
	aJ = T
aY:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aD == 1) != 0 {
		goto aZ
	}
a0:
	eB = m.G1
	if eB == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eL = m.G1
	if eL == 1 {
		z = az
		A = c
		B = u
		C = 4
		goto a
	}
	goto F
aL:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 24
	ed = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	ef = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aA = ee
	T = ef
	aB = eg
	U = eh
	aC = ei
	bt = ej
	goto aM
h:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = bC
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = y
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 24
	goto g
aN:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aD = eq
	goto aO
aP:
	es = m.G0
	h = es - 32
	m.G0 = h
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aA
	V = base.B2i32(U == aE)
	aF = aE
	y = h
	goto aQ
aR:
	bu = et
	goto aS
aT:
	bv = bu
	goto aU
aV:
	bw = 0
	m.StepsLeft = b - 1
	ev = Fn6413(m, U, aC, bw, -1)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		bz = V
		bA = T
		bB = aF
		bC = bw
		goto h
	}
	aH = ev
	goto aW
aX:
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bx
	aI = y + 8
	aJ = bx
	goto aY
aZ:
	m.StepsLeft = b - 1
	ez = Fn8784(m, 4743, aI, aH, aJ)
	a = m.M
	b = m.StepsLeft
	by = 1
	eA = m.G1
	if eA == by {
		bz = aI
		bA = aJ
		bB = aH
		bC = by
		goto h
	}
	goto a0
a1:
	m.G0 = y + 32
	goto g
G:
	m.StepsLeft = b
	return c
}
func Fn3710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, be, bf, bg, bh, bi, j, bj, bk, bl, bm, bn, Y, c, k, x int32
	var Z, bo, bp, bq, br, bs, bt, bu, l, bv, aC, f, bw, bx, by, bz int32
	var bA, n, bB, bC, bD, bE, bF, aD, aE, aF, aa, y, bG, bH, bI, bJ int32
	var bK, bL, bM, z, bN, bO, aG, bP, bQ, o, A, B, bR, aH, bS, aI int32
	var bT, bU, ab, bV, C, bW, aJ, D, bX, bY, aK, bZ, p, b0, aL, aM int32
	var ac, ad, b1, b2, b3, aN, b4, aO, b5, ae, af, ag, ah, b6, b7, b8 int32
	var b9, ca, cb, q, cc, cd, ce, aP, cf, g, cg, aQ, ch, ci, cj, ck int32
	var cl, E, cm, cn, co, cp, ai, aj, ak, al, cq, cr, cs, ct, cu, cv int32
	var cw, cx, aR, aS, cy, cz, d, cA, cB, cC, cD, cE, cF, cG, cH, F int32
	var cI, cJ, cK, aT, aU, cL, G, cM, cN, aV, am, aW, cO, cP, H, cQ int32
	var r, cR, cS, cT, I, cU, aX, cV, cW, cX, cY, cZ, an, c0, c1, c2 int32
	var s, ao, aY, c3, c4, c5, c6, c7, c8, c9, aZ, da, t, db, a0, a1 int32
	var dc, dd, J, de, a2, df, dg, K, dh, di, dj, dk, dl, dm, ap, dn int32
	var do, dp, aq, dq, L, dr, ds, u, dt, a3, ar, N, du, O, dv, dw int32
	var dx, dy, dz, h, dA, dB, dC, dD, dE, dF, as, P, at, Q, au, a4 int32
	var dG, dH, dI, dJ, dK, dL, dM, av, dN, dO, e, aw, R, ax, v, dP int32
	var a5, ay, dQ, a6, a7, dR, dS, az, dT, a8, aA, aB, dU, dV, a9, dW int32
	var dX, ba, bb, bc, bd, dY, dZ, d0, d1, d2, d3, i, d4, d5, d6, d7 int32
	var d8, S, T, U, V, W, d9, ea, eb, ec, ed, ee, w, ef, eg, eh int32
	_ = dV
	X = 0
	be = m.G1
	if be == 2 {
		goto k
	}
	Y = l0
	c = l1
	k = l2
	x = X
	Z = X
l:
	bo = m.G1
	if bo == 2 {
		goto m
	}
	l = X
n:
	bv = m.G1
	aC = 0
	if base.B2i32(bv == aC)|base.B2i32(l == aC) != 0 {
		goto o
	}
	g = Z
p:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	G = k
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	H = x
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	r = H
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	I = c
x:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	L = I
z:
	dr = m.G1
	if dr == 0 {
		goto A
	}
	u = L
a:
	dt = m.G1
	if dt != 0 {
		goto B
	}
	a3 = 2046
C:
	ar = r
	N = a3
f:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	d8 = m.G1
	if d8 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = bj
	c = bn
	k = bk
	x = bl
	Z = bm
	goto l
b:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = W
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = V
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
	m.StepsLeft = b
	return 0
m:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	l = bu
	goto n
o:
	f = 0
	bw = m.G1
	if bw == 2 {
		goto G
	}
	aD = f
	aE = f
	aF = f
	aa = f
	y = f
H:
	bG = m.G1
	if bG == 2 {
		goto I
	}
	z = f
J:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	o = aD
	A = aE
	B = aF
L:
	bR = m.G1
	if A != 0 {
		goto M
	}
	aH = 1
N:
	if aH != 0 {
		goto O
	}
	C = o
P:
	bW = m.G1
	if bW == 0 {
		goto Q
	}
	D = A
R:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(z == 1) != 0 {
		goto S
	}
	p = C
T:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
	ac = D
	ad = y
V:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(z == 2) != 0 {
		goto W
	}
	aN = aa
X:
	b4 = m.G1
	if b4 == 0 {
		goto Y
	}
Z:
	aO = p
aa:
	b5 = m.G1
	if b5 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cf = m.G1
	if cf == 1 {
		S = c
		T = k
		U = x
		V = Z
		W = 0
		goto b
	}
	g = aP
	goto p
G:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aD = bB
	aE = bC
	aF = bD
	aa = bF
	y = bE
	goto H
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ah
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aa
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	aP = 0
	goto g
I:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	z = bM
	goto J
K:
	bO = m.G0
	aG = bO - 16
	m.G0 = aG
	bP = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	bQ = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	o = bP
	A = base.B2i32(bQ == 0)
	B = aG
	goto L
M:
	aH = bR
	goto N
O:
	bS = m.G1
	aI = 0
	if base.B2i32(bS == aI)|base.B2i32(z == aI) != 0 {
		goto ac
	}
	ab = o
ad:
	bV = m.G1
	if bV == 0 {
		aO = ab
		goto aa
	}
	C = ab
	goto P
ac:
	m.StepsLeft = b - 1
	bT = Fn4463(m, o, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		ae = o
		af = A
		ag = y
		ah = 0
		goto c
	}
	ab = bT
	goto ad
Q:
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aJ
	D = aJ
	goto R
S:
	m.StepsLeft = b - 1
	bY = Fn4462(m, D, C, 7, 24)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bZ = m.G1
	if bZ == aK {
		ae = C
		af = D
		ag = y
		ah = aK
		goto c
	}
	p = bY
	goto T
U:
	aL = p + 20
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = p + 12
	*(*int64)(unsafe.Add(a, uint32(aM))) = 0
	ac = aL
	ad = aM
	goto V
W:
	m.StepsLeft = b - 1
	b2 = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ae = p
		af = ac
		ag = ad
		ah = 2
		goto c
	}
	aN = b2
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN
	goto Z
ab:
	m.G0 = B + 16
	aP = aO
	goto g
q:
	aQ = 0
	ch = m.G1
	if ch == 2 {
		goto ae
	}
	ai = c
	aj = g
	ak = k
	al = aQ
af:
	cq = m.G1
	cr = m.G1
	if cr == 2 {
		goto ag
	}
	aR = aQ
ah:
	if base.B2i32(cq == 0)|base.B2i32(aR == 0) != 0 {
		goto ai
	}
	d = al
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = 1
	cL = m.G1
	if cL == aU {
		S = c
		T = k
		U = x
		V = g
		W = aU
		goto b
	}
	G = aT
	goto r
ae:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(E)))
	cn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	co = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ai = cm
	aj = cn
	ak = co
	al = cp
	goto af
al:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aS
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = al
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aT = 0
	goto h
ag:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aR = cx
	goto ah
ai:
	aS = 0
	m.StepsLeft = b - 1
	cy = Fn4463(m, aS, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto al
	}
	d = cy
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ak
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ai
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cB | 262144
	aT = d
	goto h
s:
	cN = m.G0
	aV = 16
	am = cN - aV
	m.G0 = am
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aW
	cO = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	m.StepsLeft = b - 1
	cP = Fn8588(m, cO)
	a = m.M
	b = m.StepsLeft
	m.G0 = am + aV
	H = base.B2i32(base.B2i32(cP != 0) == 0)
	goto t
u:
	if H == 0 {
		ar = H
		N = 2044
		goto f
	}
	r = base.B2i32(c == 0)
	goto v
w:
	if r != 0 {
		u = c
		goto a
	}
	if c&3 != 0 {
		u = c
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if cS&31 != 6 {
		u = c
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+4)))
	I = cT
	goto x
y:
	aX = 0
	cV = m.G1
	if cV == 2 {
		goto am
	}
	s = I
	ao = 141
	aY = aX
an:
	c3 = m.G1
	if c3 == 2 {
		goto ao
	}
	aZ = aX
ap:
	da = m.G1
	if da == 0 {
		goto aq
	}
	t = aY
ar:
	db = m.G1
	a0 = 0
	if base.B2i32(db == a0)|base.B2i32(aZ == a0) != 0 {
		goto as
	}
	J = s
at:
	de = m.G1
	if de == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dq = m.G1
	if dq == 1 {
		S = I
		T = G
		U = r
		V = g
		W = 2
		goto b
	}
	L = aq
	goto z
am:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	c1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	s = c0
	ao = c1
	aY = c2
	goto an
av:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = a1
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = s
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = t
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 12
	aq = 0
	goto d
ao:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aZ = c9
	goto ap
aq:
	if s != 0 {
		t = 0
		goto ar
	}
	aq = 1
	goto d
as:
	a1 = 0
	m.StepsLeft = b - 1
	dc = Fn8618(m, s, ao, a1)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto av
	}
	J = dc
	goto at
au:
	if J == 0 {
		K = t
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if a2 == 0 {
		K = t
		goto e
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if df&15 == 7 {
		K = t
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	K = int32(uint32(dg)>>20) & 1
e:
	aq = K
	goto d
A:
	ds = base.B2i32(L == 0)
	if L == 0 {
		u = ds
		goto a
	}
	ar = r
	N = 2045
	goto f
B:
	a3 = u
	goto C
D:
	O = 0
	dv = m.G1
	if dv == 2 {
		goto aw
	}
	as = Y
	P = 3169
	at = O
	Q = N
	au = G
	a4 = O
ax:
	dG = m.G1
	if dG == 2 {
		goto ay
	}
	av = O
az:
	dN = m.G1
	if dN == 0 {
		goto aA
	}
	R = as
	ax = at
	v = a4
aB:
	dP = m.G1
	if R != 0 {
		goto aC
	}
	a5 = 1
aD:
	ay = 0
	dQ = m.G1
	if base.B2i32(dQ == ay)|base.B2i32(av == ay) != 0 {
		goto aE
	}
	a6 = ay
aF:
	if a6 != 0 {
		goto aG
	}
	az = ax
aH:
	dT = m.G1
	if dT == 0 {
		goto aI
	}
	aA = R
	aB = P
aJ:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(av == 1) != 0 {
		goto aK
	}
aL:
	dX = m.G1
	if dX == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d7 = m.G1
	if d7 == 1 {
		S = N
		T = G
		U = ar
		V = g
		W = 3
		goto b
	}
	goto E
aw:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 24
	dz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	as = dA
	P = dB
	at = dC
	Q = dD
	au = dE
	a4 = dF
	goto ax
j:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bd
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	goto i
ay:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	av = dM
	goto az
aA:
	dO = m.G0
	e = dO - 32
	m.G0 = e
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
	R = base.B2i32(Q == aw)
	ax = aw
	v = e
	goto aB
aC:
	a5 = dP
	goto aD
aE:
	a6 = a5
	goto aF
aG:
	a7 = 0
	m.StepsLeft = b - 1
	dR = Fn6413(m, Q, au, a7, -1)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		ba = R
		bb = P
		bc = ax
		bd = a7
		goto j
	}
	az = dR
	goto aH
aI:
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = a8
	aA = v + 8
	aB = a8
	goto aJ
aK:
	m.StepsLeft = b - 1
	dV = Fn8784(m, 4743, aA, az, aB)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dW = m.G1
	if dW == a9 {
		ba = aA
		bb = aB
		bc = az
		bd = a9
		goto j
	}
	goto aL
aM:
	m.G0 = v + 32
	goto i
F:
	m.StepsLeft = b
	return g
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, bA, bB, bC, bD, z, bE, bF, bG, bH, aE, V, c, A, bI, bJ int32
	var bK, bL, bM, bN, bO, g, bP, n, bQ, bR, aF, W, bS, bT, bU, bV int32
	var bW, B, bX, bY, bZ, b0, f, C, aG, X, b1, b2, b3, b4, b5, b6 int32
	var b7, Y, b8, b9, D, ca, aH, cb, cc, d, cd, Z, ce, cf, aI, cg int32
	var ch, aJ, ci, aK, aL, aM, cj, ck, cl, cm, cn, co, E, cp, cq, cr int32
	var aa, cs, h, ct, aN, ab, cu, i, cv, cw, cx, cy, cz, F, cA, cB int32
	var cC, cD, ac, aO, aP, aQ, cE, cF, cG, cH, cI, cJ, cK, ad, cL, cM int32
	var aR, G, ae, cN, aS, aT, aU, j, k, aV, af, H, aW, cO, aX, cP int32
	var ag, aY, I, o, ah, ai, p, q, aj, ak, cQ, aZ, a0, cR, cS, J int32
	var a1, cT, al, cU, K, am, cV, cW, a2, cX, a3, a4, a5, cY, cZ, c0 int32
	var c1, c2, c3, L, c4, c5, c6, a6, a7, c7, an, c8, a8, ao, c9, da int32
	var r, db, dc, dd, ap, de, N, O, df, e, dg, dh, di, dj, dk, s int32
	var dl, dm, dn, do, dp, aq, ar, a9, ba, bb, dq, dr, ds, dt, du, dv int32
	var dw, as, dx, dy, bc, at, au, dz, bd, be, bf, bg, l, av, aw, ax int32
	var bh, dA, bi, dB, ay, bj, P, az, aA, t, aB, dC, bk, bl, dD, dE int32
	var Q, dF, R, dG, bm, dH, bn, dI, bo, bp, dJ, dK, dL, dM, dN, dO int32
	var u, dP, dQ, dR, bq, dS, br, S, v, dT, dU, bs, bt, dV, dW, dX int32
	var dY, dZ, d0, bu, d1, d2, aC, T, d3, d4, d5, d6, d7, d8, d9, aD int32
	var ea, bv, eb, ec, ed, bw, ee, ef, bx, eg, eh, ei, ej, ek, el, by int32
	var em, en, eo, ep, eq, er, w, x, y, es, et, eu, ev, ew, ex, U int32
	var ey, ez, eA int32
	bz = m.G1
	if bz == 2 {
		goto n
	}
	aE = l0
	V = l1
	c = l2
	A = l3
o:
	bI = m.G1
	if bI == 2 {
		goto p
	}
	g = 0
q:
	bP = m.G1
	if bP != 0 {
		goto r
	}
	n = 2
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
u:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(g == aF) != 0 {
		goto v
	}
	h = n
w:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	ab = c
y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	an = ab
A:
	c8 = m.G1
	if c8 == 0 {
		S = h
		v = an
		goto f
	}
	a8 = h
	ao = an
B:
	c9 = m.G1
	if c9 == 0 {
		goto C
	}
	r = a8
D:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	ap = ao
F:
	de = m.G1
	if de == 0 {
		S = r
		v = ap
		goto f
	}
	N = r
	O = ap
g:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	br = O
H:
	S = N
	v = br
f:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto I
	}
	bs = base.B2i32(v&-3 == 0)
J:
	if bs != 0 {
		goto K
	}
	bt = 1
L:
	if bt != 0 {
		goto M
	}
N:
	er = m.G1
	if er == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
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
	aE = bE
	V = bF
	c = bG
	A = bH
	goto o
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = y
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = A
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	m.StepsLeft = b
	return 0
p:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	g = bO
	goto q
r:
	n = aE
	goto s
t:
	switch c {
	case 0:
		N = n
		O = c
		goto g
	case 1:
		a8 = n
		ao = c
		goto B
	default:
	}
	goto u
v:
	W = 0
	bS = m.G1
	if bS == 2 {
		goto P
	}
	f = c
	C = A
	aG = W
	X = W
Q:
	b1 = m.G1
	if b1 == 2 {
		goto R
	}
	Y = W
S:
	b8 = m.G1
	if b8 == 0 {
		goto T
	}
	D = aG
U:
	ca = m.G1
	aH = 0
	if base.B2i32(ca == aH)|base.B2i32(Y == aH) != 0 {
		goto V
	}
	d = D
W:
	cd = m.G1
	if cd != 0 {
		goto X
	}
	Z = base.B2i32(f <= 0)
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
aa:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(Y == 1) != 0 {
		goto ab
	}
ac:
	ch = m.G1
	if ch == 0 {
		goto ad
	}
d:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cs = m.G1
	if cs == 1 {
		w = n
		x = c
		y = 0
		goto a
	}
	h = aa
	goto w
P:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = bX
	C = b0
	aG = bY
	X = bZ
	goto Q
h:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aM
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aL
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aa = 0
	goto e
R:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	Y = b7
	goto S
T:
	b9 = *(*int32)(unsafe.Add(a, _consts[32]))
	D = b9
	goto U
V:
	m.StepsLeft = b - 1
	cb = Fn3063(m, D, f)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aK = D
		aL = X
		aM = 0
		goto h
	}
	d = cb
	goto W
X:
	Z = X
	goto Y
Z:
	if Z != 0 {
		goto d
	}
	if C == 0 {
		goto d
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3067(m, d, 0, f, C, d)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cg = m.G1
	if cg == aI {
		aK = d
		aL = Z
		aM = aI
		goto h
	}
	goto ac
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ&-4161537 | f<<15
	aa = d
	goto e
ae:
	aa = d
	goto e
x:
	aN = base.B2i32(c < 2)
	if c < 2 {
		N = h
		O = aN
		goto g
	}
	ab = aN
	goto y
z:
	i = 0
	cv = m.G1
	if cv == 2 {
		goto af
	}
	ac = h
	aO = i
	aP = i
	aQ = i
ag:
	cE = m.G1
	if cE == 2 {
		goto ah
	}
	ad = i
ai:
	cL = m.G1
	if cL == 0 {
		goto aj
	}
	j = ac
	k = aO
	aV = i
	af = aP
	H = aQ
	aW = i
ak:
	cO = m.G1
	if cO == 0 {
		goto al
	}
	aj = j
	ak = k
am:
	cQ = m.G1
	aZ = 0
	if base.B2i32(cQ == aZ)|base.B2i32(ad == aZ) != 0 {
		goto an
	}
ao:
	cS = m.G1
	if cS == 0 {
		goto ap
	}
	J = aj
	a1 = ak
aq:
	cT = m.G1
	if cT != 0 {
		goto ar
	}
	al = H + 12
as:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ad == 1) != 0 {
		goto at
	}
	a2 = J
au:
	cX = m.G1
	if cX == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = 1
	c7 = m.G1
	if c7 == a7 {
		w = h
		x = ab
		y = a7
		goto a
	}
	an = a6
	goto A
af:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(F)))
	cB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ac = cA
	aO = cB
	aP = cD
	aQ = cC
	goto ag
j:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a5
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(L))) = a3
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = af
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a6 = 0
	goto i
ah:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ad = cK
	goto ai
aj:
	cM = m.G0
	aR = 16
	G = cM - aR
	m.G0 = G
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ac
	cN = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(cN+aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = aT & 2147418113
	j = aS
	k = aU
	aV = base.B2i32(aU == 858980353)
	af = ae
	H = G
	aW = aT
	goto ak
al:
	if aV != 0 {
		p = j
		q = k
		goto b
	}
	if k == 1145307137 {
		p = j
		q = k
		goto b
	}
	if aW&2 == 0 {
		goto aw
	}
	I = j
	o = k
ax:
	if o == 858980353 {
		p = I
		q = o
		goto b
	}
	ah = base.B2i32(o == 1145307137)
	if o == 1145307137 {
		p = I
		q = ah
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I-4)))
	if ai != 0 {
		J = ai
		a1 = ah
		goto aq
	}
	p = ai
	q = ah
b:
	aj = p
	ak = q
	goto am
aw:
	aX = j
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	ag = cP & -4
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aY&2 == 0 {
		aX = ag
		goto ay
	}
	I = ag
	o = aY & 2147418113
	goto ax
an:
	a0 = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, a0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a3 = aj
		a4 = ak
		a5 = a0
		goto j
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	al = a1
	goto as
at:
	K = 1
	am = 0
	m.StepsLeft = b - 1
	cV = Fn8776(m, af, J, K, al, am, am, am, K)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == K {
		a3 = J
		a4 = al
		a5 = K
		goto j
	}
	a2 = cV
	goto au
av:
	m.G0 = H + 16
	a6 = a2
	goto i
C:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	r = da
	goto D
E:
	m.StepsLeft = b - 1
	dc = Fn8777(m, r)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		w = r
		x = ao
		y = 2
		goto a
	}
	ap = dc
	goto F
G:
	e = 0
	dg = m.G1
	if dg == 2 {
		goto az
	}
	aq = e
	ar = e
	a9 = e
	ba = e
	bb = e
aA:
	dq = m.G1
	if dq == 2 {
		goto aB
	}
	as = e
aC:
	dx = m.G1
	if dx == 0 {
		goto aD
	}
	bg = e
	l = a9
	av = ba
	aw = e
	ax = bb
	bh = e
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
	aB = l
aG:
	dC = m.G1
	bk = 0
	if base.B2i32(dC == bk)|base.B2i32(as == bk) != 0 {
		goto aH
	}
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	Q = aB
aK:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(as == 1) != 0 {
		goto aL
	}
	bn = Q
aM:
	dI = m.G1
	if dI == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dS = m.G1
	if dS == 1 {
		w = N
		x = O
		y = 3
		goto a
	}
	br = bq
	goto H
az:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 20
	dk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	dm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	do = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aq = dl
	ar = dm
	a9 = dn
	ba = dp
	bb = do
	goto aA
l:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bp
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = av
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 20
	bq = 0
	goto k
aB:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	as = dw
	goto aC
aD:
	dy = m.G0
	bc = 16
	at = dy - bc
	m.G0 = at
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = au
	dz = *(*int32)(unsafe.Add(a, uint32(au+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(dz+bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = be & 2147418113
	bg = base.B2i32(bf == 858980353)
	l = bd
	av = au
	aw = bf
	ax = at
	bh = be
	goto aE
aF:
	if bg != 0 {
		t = l
		goto c
	}
	if aw == 1145307137 {
		t = l
		goto c
	}
	if bh&2 == 0 {
		goto aO
	}
	P = l
	az = aw
aP:
	if az == 858980353 {
		t = P
		goto c
	}
	if az == 1145307137 {
		t = P
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(P-4)))
	if aA != 0 {
		Q = aA
		goto aK
	}
	t = aA
c:
	aB = t
	goto aG
aO:
	bi = l
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bi-4)))
	ay = dB & -4
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bj&2 == 0 {
		bi = ay
		goto aQ
	}
	P = ay
	az = bj & 2147418113
	goto aP
aH:
	bl = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, bl)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bo = aB
		bp = bl
		goto l
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	R = 0
	m.StepsLeft = b - 1
	dG = Fn8776(m, av, Q, aq, ar, R, R, R, R)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dH = m.G1
	if dH == bm {
		bo = Q
		bp = bm
		goto l
	}
	bn = dG
	goto aM
aN:
	m.G0 = ax + 16
	bq = bn
	goto k
I:
	bs = v
	goto J
K:
	bt = dT
	goto L
M:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(g == 4) != 0 {
		goto aR
	}
aS:
	eq = m.G1
	if eq == 0 {
		goto aT
	}
	goto N
aR:
	dW = m.G1
	if dW == 2 {
		goto aU
	}
	aC = S
	T = V
aV:
	d3 = m.G1
	if d3 == 2 {
		goto aW
	}
	aD = 0
aX:
	ea = m.G1
	bv = 0
	if base.B2i32(ea == bv)|base.B2i32(aD == bv) != 0 {
		goto aY
	}
aZ:
	ec = m.G1
	if ec == 0 {
		goto a0
	}
a1:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aD == 1) != 0 {
		goto a2
	}
a3:
	ef = m.G1
	if ef == 0 {
		goto a4
	}
a5:
	ep = m.G1
	if ep == 1 {
		w = S
		x = v
		y = 4
		goto a
	}
	goto aS
aU:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	aC = d1
	T = d2
	goto aV
m:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bx
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aC
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = T
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	goto a5
aW:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	aD = d9
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3785(m, T, aC)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bx = 0
		goto m
	}
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = 1
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn8855(m)
	a = m.M
	b = m.StepsLeft
	bw = 1
	ee = m.G1
	if ee == bw {
		bx = bw
		goto m
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b
	return 2
}
func Fn3717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, aT, aU, aV, aW, y, aX, aY, aZ, a0, ab, d, q, z, a1, a2 int32
	var a3, a4, a5, a6, a7, f, a8, A, a9, ba, bb, ac, N, bc, bd, be int32
	var bf, bg, B, bh, bi, bj, bk, g, C, ad, O, bl, bm, bn, bo, bp int32
	var bq, br, P, bs, bt, D, bu, ae, bv, bw, c, bx, Q, by, bz, af int32
	var bA, bB, ag, bC, ah, ai, aj, bD, bE, bF, bG, bH, bI, E, bJ, bK int32
	var bL, R, bM, ak, r, bN, bO, h, bP, bQ, al, bR, S, bS, bT, s int32
	var am, bU, an, bV, bW, bX, bY, bZ, b0, b1, ao, b2, b3, b4, b5, b6 int32
	var b7, b8, ap, b9, ca, cb, aq, i, cc, ar, cd, as, ce, cf, at, au int32
	var cg, ch, ci, cj, ck, cl, av, cm, cn, co, cp, cq, T, cr, t, cs int32
	var aw, ct, cu, cv, cw, cx, ax, cy, cz, F, j, cA, cB, cC, cD, cE int32
	var cF, cG, ay, cH, az, cI, cJ, aA, cK, cL, cM, cN, cO, cP, cQ, aB int32
	var cR, cS, cT, cU, cV, aC, cW, cX, cY, cZ, c0, c1, c2, aD, c3, c4 int32
	var c5, c6, c7, c8, c9, aE, da, db, aF, aG, U, dc, aH, dd, de, df int32
	var dg, dh, di, dj, aI, dk, dl, dm, dn, do, dp, dq, aJ, dr, G, ds int32
	var dt, du, dv, dw, V, dx, dy, dz, e, aK, aL, dA, dB, dC, dD, dE int32
	var dF, dG, u, dH, aM, dI, dJ, v, k, aN, dK, aO, dL, aP, dM, dN int32
	var l, dO, W, dP, X, Y, w, dQ, dR, aQ, dS, H, dT, dU, dV, x int32
	var dW, Z, aR, dX, dY, dZ, d0, I, J, K, d1, d2, d3, d4, d5, d6 int32
	var aa, d7, d8, d9, ea, eb, n, o, p, ec, ed, ee, ef, eg, eh, L int32
	var ei, ej, ek int32
	aS = m.G1
	if aS == 2 {
		goto k
	}
	ab = l0
	d = l1
	q = l2
	z = l3
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	f = 0
n:
	a8 = m.G1
	if a8 != 0 {
		goto o
	}
	A = 2
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
r:
	bb = m.G1
	ac = 0
	if base.B2i32(bb == ac)|base.B2i32(f == ac) != 0 {
		goto s
	}
	ak = A
t:
	r = ak
i:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	h = q
v:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	S = r
x:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto y
	}
	s = base.B2i32(S == 0)
z:
	if s != 0 {
		goto A
	}
	am = 1
B:
	if am != 0 {
		goto C
	}
	aJ = s
D:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 5) != 0 {
		goto E
	}
F:
	eb = m.G1
	if eb == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ab = aX
	d = aY
	q = aZ
	z = a0
	goto l
a:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = p
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = z
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	m.StepsLeft = b
	return 0
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	f = a7
	goto n
o:
	A = ab
	goto p
q:
	switch q {
	case 0:
		r = A
		goto i
	case 1:
		goto H
	default:
	}
	goto r
H:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	r = ba
	goto i
s:
	N = 0
	bc = m.G1
	if bc == 2 {
		goto I
	}
	g = q
	C = z
	ad = N
	O = N
J:
	bl = m.G1
	if bl == 2 {
		goto K
	}
	P = N
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	D = ad
N:
	bu = m.G1
	ae = 0
	if base.B2i32(bu == ae)|base.B2i32(P == ae) != 0 {
		goto O
	}
	c = D
P:
	bx = m.G1
	if bx != 0 {
		goto Q
	}
	Q = base.B2i32(g <= 0)
R:
	by = m.G1
	if by == 0 {
		goto S
	}
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(P == 1) != 0 {
		goto U
	}
V:
	bB = m.G1
	if bB == 0 {
		goto W
	}
e:
	bC = m.G1
	if bC == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = m.G1
	if bM == 1 {
		n = A
		o = q
		p = 0
		goto a
	}
	ak = R
	goto t
I:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 16
	bg = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g = bh
	C = bk
	ad = bi
	O = bj
	goto J
j:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aj
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ai
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	R = 0
	goto f
K:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	P = br
	goto L
M:
	bt = *(*int32)(unsafe.Add(a, _consts[32]))
	D = bt
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn3063(m, D, g)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		ah = D
		ai = O
		aj = 0
		goto j
	}
	c = bv
	goto P
Q:
	Q = O
	goto R
S:
	if Q != 0 {
		goto e
	}
	if C == 0 {
		goto e
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, g, C, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	bA = m.G1
	if bA == af {
		ah = c
		ai = Q
		aj = af
		goto j
	}
	goto V
W:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag&-4161537 | g<<15
	R = c
	goto f
X:
	R = c
	goto f
u:
	bO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	h = bO
	goto v
w:
	m.StepsLeft = b - 1
	bQ = Fn3123(m, r, h)
	a = m.M
	b = m.StepsLeft
	al = 1
	bR = m.G1
	if bR == al {
		n = r
		o = h
		p = al
		goto a
	}
	S = bQ
	goto x
y:
	s = S
	goto z
A:
	am = bS
	goto B
C:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 2) != 0 {
		goto Y
	}
	t = s
Z:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 3) != 0 {
		goto aa
	}
ab:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 4) != 0 {
		goto ac
	}
ad:
	dq = m.G1
	if dq == 0 {
		goto ae
	}
	aJ = t
	goto D
Y:
	an = 0
	bV = m.G1
	if bV == 2 {
		goto af
	}
	ao = an
ag:
	b2 = m.G1
	if b2 == 2 {
		goto ah
	}
	ap = an
ai:
	b9 = m.G1
	if b9 == 0 {
		goto aj
	}
	aq = d
	i = ao
ak:
	cc = m.G1
	if cc == 0 {
		goto al
	}
am:
	cd = m.G1
	as = 0
	if base.B2i32(cd == as)|base.B2i32(ap == as) != 0 {
		goto an
	}
	at = i
ao:
	au = at
ap:
	cg = m.G1
	if cg == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = m.G1
	if cr == 1 {
		n = s
		o = h
		p = 2
		goto a
	}
	t = T
	goto Z
af:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ao = b1
	goto ag
ar:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + av
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = i
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + av
	T = 0
	goto g
ah:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ap = b8
	goto ai
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aq = cb & 4
	i = ca
	goto ak
al:
	if aq != 0 {
		au = i
		goto ap
	}
	if !(uint32(i) <= 1073741823) {
		goto am
	}
	ar = 1
	T = i<<(uint(ar)%32) | ar
	goto g
an:
	m.StepsLeft = b - 1
	ce = Fn3268(m, i)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto ar
	}
	at = ce
	goto ao
aq:
	T = au
	goto g
aa:
	aw = 0
	ct = m.G1
	if ct == 2 {
		goto as
	}
	F = d
	j = t
at:
	cA = m.G1
	if cA == 2 {
		goto au
	}
	ay = aw
av:
	cH = m.G1
	if cH == 0 {
		goto aw
	}
	az = aw
ax:
	cI = m.G1
	if cI == 0 {
		goto ay
	}
az:
	cJ = m.G1
	aA = 0
	if base.B2i32(cJ == aA)|base.B2i32(ay == aA) != 0 {
		goto aA
	}
c:
	cU = m.G1
	if cU == 1 {
		n = t
		o = h
		p = 3
		goto a
	}
	goto ab
as:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(ax)))
	cz = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	F = cy
	j = cz
	goto at
aB:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = F
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = j
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	goto c
au:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ay = cG
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(F+4))) = j
	az = base.B2i32(j == 0)
	goto ax
ay:
	if az != 0 {
		goto c
	}
	if j&3 != 0 {
		goto c
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4467(m, F, j)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aB
	}
	goto c
ac:
	aC = 0
	cW = m.G1
	if cW == 2 {
		goto aC
	}
	aD = aC
aD:
	c3 = m.G1
	if c3 == 2 {
		goto aE
	}
	aE = aC
aF:
	da = m.G1
	if da == 0 {
		goto aG
	}
	U = aD
aH:
	dc = m.G1
	aH = 0
	if base.B2i32(dc == aH)|base.B2i32(aE == aH) != 0 {
		goto aI
	}
aJ:
	de = m.G1
	if de == 0 {
		goto aK
	}
aL:
	dp = m.G1
	if dp == 1 {
		n = t
		o = h
		p = 4
		goto a
	}
	goto ad
aC:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aD = c2
	goto aD
aM:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + aI
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = U
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + aI
	goto aL
aE:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aE = c9
	goto aF
aG:
	db = m.G0
	aF = db - 16
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	U = aG
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn8856(m, U, 2)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aM
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	G = 0
	ds = m.G1
	if ds == 2 {
		goto aN
	}
	e = d
	aK = G
	aL = G
aO:
	dA = m.G1
	if dA == 2 {
		goto aP
	}
	u = G
aQ:
	dH = m.G1
	if dH != 0 {
		goto aR
	}
	aM = e + 12
	dI = *(*int32)(unsafe.Add(a, uint32(aM)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	v = dI
	k = aM
	aN = base.B2i32(dJ&4 == 0)
aS:
	dK = m.G1
	aO = 0
	if aN&base.B2i32(dK == aO) == aO {
		goto aT
	}
	W = v
aU:
	dP = m.G1
	if dP == 0 {
		goto aV
	}
	Y = W
	w = k
aW:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(u == 1) != 0 {
		goto aX
	}
	H = Y
aY:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(u == 2) != 0 {
		goto aZ
	}
	x = H
a0:
	dW = m.G1
	if dW == 0 {
		goto a1
	}
a2:
	Z = x
	aR = w
a3:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(u == 3) != 0 {
		goto a4
	}
b:
	dZ = m.G1
	if dZ == 0 {
		goto a5
	}
h:
	ea = m.G1
	if ea == 1 {
		n = aJ
		o = h
		p = 5
		goto a
	}
	goto F
aN:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	dy = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e = dx
	aK = dy
	aL = dz
	goto aO
d:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = K
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = J
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	goto h
aP:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	u = dG
	goto aQ
aR:
	v = aK
	k = aL
	aN = G
	goto aS
aT:
	dL = m.G1
	aP = 0
	if base.B2i32(dL == aP)|base.B2i32(u == aP) != 0 {
		goto a6
	}
	l = v
a7:
	dO = m.G1
	if dO == 0 {
		goto a8
	}
	W = l
	goto aU
a6:
	m.StepsLeft = b - 1
	dM = Fn5935(m, v)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		I = v
		J = k
		K = 0
		goto d
	}
	l = dM
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l == 0 {
		goto b
	}
	if l&3 == 0 {
		Z = l
		aR = k
		goto a3
	}
	goto b
aV:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto h
	}
	Y = X
	w = e + 12
	goto aW
aX:
	m.StepsLeft = b - 1
	dR = Fn3268(m, -1)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	dS = m.G1
	if dS == aQ {
		I = Y
		J = w
		K = aQ
		goto d
	}
	H = dR
	goto aY
aZ:
	m.StepsLeft = b - 1
	dU = Fn5935(m, H)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		I = H
		J = w
		K = 2
		goto d
	}
	x = dU
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x == 0 {
		goto b
	}
	if x&3 != 0 {
		goto b
	}
	goto a2
a4:
	m.StepsLeft = b - 1
	Fn4467(m, e, Z)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		I = Z
		J = aR
		K = 3
		goto d
	}
	goto b
a5:
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d0 | 262144
	goto h
G:
	m.StepsLeft = b
	return 2
}
func Fn3719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var br, bs, bt, bu, bv, z, bw, bx, by, bz, aB, U, c, A, bA, bB int32
	var bC, bD, bE, bF, bG, g, bH, n, bI, bJ, aC, V, bK, bL, bM, bN int32
	var bO, B, bP, bQ, bR, bS, f, C, aD, W, bT, bU, bV, bW, bX, bY int32
	var bZ, X, b0, b1, D, b2, aE, b3, b4, d, b5, Y, b6, b7, aF, b8 int32
	var b9, aG, ca, aH, aI, aJ, cb, cc, cd, ce, cf, cg, E, ch, ci, cj int32
	var Z, ck, h, cl, aK, aa, cm, i, cn, co, cp, cq, cr, F, cs, ct int32
	var cu, cv, ab, aL, aM, aN, cw, cx, cy, cz, cA, cB, cC, ac, cD, cE int32
	var aO, G, ad, cF, aP, aQ, aR, j, k, aS, ae, H, aT, cG, aU, cH int32
	var af, aV, I, o, ag, ah, p, q, ai, aj, cI, aW, aX, cJ, cK, J int32
	var aY, cL, ak, cM, K, al, cN, cO, aZ, cP, a0, a1, a2, cQ, cR, cS int32
	var cT, cU, cV, L, cW, cX, cY, a3, a4, cZ, am, c0, a5, an, c1, c2 int32
	var r, c3, c4, c5, ao, c6, N, O, c7, e, c8, c9, da, db, dc, s int32
	var dd, de, df, dg, dh, ap, aq, a6, a7, a8, di, dj, dk, dl, dm, dn int32
	var do, ar, dp, dq, a9, as, at, dr, ba, bb, bc, bd, l, au, av, aw int32
	var be, ds, bf, dt, ax, bg, P, ay, az, t, aA, du, bh, bi, dv, dw int32
	var Q, dx, R, dy, bj, dz, bk, dA, bl, bm, dB, dC, dD, dE, dF, dG int32
	var u, dH, dI, dJ, bn, dK, bo, S, v, dL, dM, bp, bq, dN, dO, dP int32
	var dQ, w, x, y, dR, dS, dT, dU, dV, dW, T, dX, dY, dZ int32
	_ = dO
	br = m.G1
	if br == 2 {
		goto m
	}
	aB = l0
	U = l1
	c = l2
	A = l3
n:
	bA = m.G1
	if bA == 2 {
		goto o
	}
	g = 0
p:
	bH = m.G1
	if bH != 0 {
		goto q
	}
	n = 2
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
t:
	bJ = m.G1
	aC = 0
	if base.B2i32(bJ == aC)|base.B2i32(g == aC) != 0 {
		goto u
	}
	h = n
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	aa = c
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	am = aa
z:
	c0 = m.G1
	if c0 == 0 {
		S = h
		v = am
		goto f
	}
	a5 = h
	an = am
A:
	c1 = m.G1
	if c1 == 0 {
		goto B
	}
	r = a5
C:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	ao = an
E:
	c6 = m.G1
	if c6 == 0 {
		S = r
		v = ao
		goto f
	}
	N = r
	O = ao
g:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	bo = O
G:
	S = N
	v = bo
f:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto H
	}
	bp = base.B2i32(v&-3 == 0)
I:
	if bp != 0 {
		goto J
	}
	bq = 1
K:
	if bq != 0 {
		goto L
	}
M:
	dQ = m.G1
	if dQ == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	by = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aB = bw
	U = bx
	c = by
	A = bz
	goto n
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = y
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = A
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	m.StepsLeft = b
	return 0
o:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	g = bG
	goto p
q:
	n = aB
	goto r
s:
	switch c {
	case 0:
		N = n
		O = c
		goto g
	case 1:
		a5 = n
		an = c
		goto A
	default:
	}
	goto t
u:
	V = 0
	bK = m.G1
	if bK == 2 {
		goto O
	}
	f = c
	C = A
	aD = V
	W = V
P:
	bT = m.G1
	if bT == 2 {
		goto Q
	}
	X = V
R:
	b0 = m.G1
	if b0 == 0 {
		goto S
	}
	D = aD
T:
	b2 = m.G1
	aE = 0
	if base.B2i32(b2 == aE)|base.B2i32(X == aE) != 0 {
		goto U
	}
	d = D
V:
	b5 = m.G1
	if b5 != 0 {
		goto W
	}
	Y = base.B2i32(f <= 0)
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
Z:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(X == 1) != 0 {
		goto aa
	}
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
d:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G1
	if ck == 1 {
		w = n
		x = c
		y = 0
		goto a
	}
	h = Z
	goto v
O:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = bP
	C = bS
	aD = bQ
	W = bR
	goto P
h:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aJ
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aI
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	Z = 0
	goto e
Q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	X = bZ
	goto R
S:
	b1 = *(*int32)(unsafe.Add(a, _consts[32]))
	D = b1
	goto T
U:
	m.StepsLeft = b - 1
	b3 = Fn3063(m, D, f)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		aH = D
		aI = W
		aJ = 0
		goto h
	}
	d = b3
	goto V
W:
	Y = W
	goto X
Y:
	if Y != 0 {
		goto d
	}
	if C == 0 {
		goto d
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3067(m, d, 0, f, C, d)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b8 = m.G1
	if b8 == aF {
		aH = d
		aI = Y
		aJ = aF
		goto h
	}
	goto ab
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG&-4161537 | f<<15
	Z = d
	goto e
ad:
	Z = d
	goto e
w:
	aK = base.B2i32(c < 2)
	if c < 2 {
		N = h
		O = aK
		goto g
	}
	aa = aK
	goto x
y:
	i = 0
	cn = m.G1
	if cn == 2 {
		goto ae
	}
	ab = h
	aL = i
	aM = i
	aN = i
af:
	cw = m.G1
	if cw == 2 {
		goto ag
	}
	ac = i
ah:
	cD = m.G1
	if cD == 0 {
		goto ai
	}
	j = ab
	k = aL
	aS = i
	ae = aM
	H = aN
	aT = i
aj:
	cG = m.G1
	if cG == 0 {
		goto ak
	}
	ai = j
	aj = k
al:
	cI = m.G1
	aW = 0
	if base.B2i32(cI == aW)|base.B2i32(ac == aW) != 0 {
		goto am
	}
an:
	cK = m.G1
	if cK == 0 {
		goto ao
	}
	J = ai
	aY = aj
ap:
	cL = m.G1
	if cL != 0 {
		goto aq
	}
	ak = H + 12
ar:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(ac == 1) != 0 {
		goto as
	}
	aZ = J
at:
	cP = m.G1
	if cP == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = 1
	cZ = m.G1
	if cZ == a4 {
		w = h
		x = aa
		y = a4
		goto a
	}
	am = a3
	goto z
ae:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	ct = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ab = cs
	aL = ct
	aM = cv
	aN = cu
	goto af
j:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = a2
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(L))) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ae
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	a3 = 0
	goto i
ag:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ac = cC
	goto ah
ai:
	cE = m.G0
	aO = 16
	G = cE - aO
	m.G0 = G
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ab
	cF = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(cF+aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = aQ & 2147418113
	j = aP
	k = aR
	aS = base.B2i32(aR == 858980353)
	ae = ad
	H = G
	aT = aQ
	goto aj
ak:
	if aS != 0 {
		p = j
		q = k
		goto b
	}
	if k == 1145307137 {
		p = j
		q = k
		goto b
	}
	if aT&2 == 0 {
		goto av
	}
	I = j
	o = k
aw:
	if o == 858980353 {
		p = I
		q = o
		goto b
	}
	ag = base.B2i32(o == 1145307137)
	if o == 1145307137 {
		p = I
		q = ag
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(I-4)))
	if ah != 0 {
		J = ah
		aY = ag
		goto ap
	}
	p = ah
	q = ag
b:
	ai = p
	aj = q
	goto al
av:
	aU = j
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aU-4)))
	af = cH & -4
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if aV&2 == 0 {
		aU = af
		goto ax
	}
	I = af
	o = aV & 2147418113
	goto aw
am:
	aX = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, aX)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		a0 = ai
		a1 = aj
		a2 = aX
		goto j
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ak = aY
	goto ar
as:
	K = 1
	al = 0
	m.StepsLeft = b - 1
	cN = Fn8776(m, ae, J, K, ak, al, al, al, K)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == K {
		a0 = J
		a1 = ak
		a2 = K
		goto j
	}
	aZ = cN
	goto at
au:
	m.G0 = H + 16
	a3 = aZ
	goto i
B:
	c2 = *(*int32)(unsafe.Add(a, uint32(A)))
	r = c2
	goto C
D:
	m.StepsLeft = b - 1
	c4 = Fn8777(m, r)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		w = r
		x = an
		y = 2
		goto a
	}
	ao = c4
	goto E
F:
	e = 0
	c8 = m.G1
	if c8 == 2 {
		goto ay
	}
	ap = e
	aq = e
	a6 = e
	a7 = e
	a8 = e
az:
	di = m.G1
	if di == 2 {
		goto aA
	}
	ar = e
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
	bd = e
	l = a6
	au = a7
	av = e
	aw = a8
	be = e
aD:
	ds = m.G1
	if ds == 0 {
		goto aE
	}
	aA = l
aF:
	du = m.G1
	bh = 0
	if base.B2i32(du == bh)|base.B2i32(ar == bh) != 0 {
		goto aG
	}
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	Q = aA
aJ:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ar == 1) != 0 {
		goto aK
	}
	bk = Q
aL:
	dA = m.G1
	if dA == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dK = m.G1
	if dK == 1 {
		w = N
		x = O
		y = 3
		goto a
	}
	bo = bn
	goto G
ay:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 20
	dc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	df = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ap = dd
	aq = de
	a6 = df
	a7 = dh
	a8 = dg
	goto az
l:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bm
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = au
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 20
	bn = 0
	goto k
aA:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ar = do
	goto aB
aC:
	dq = m.G0
	a9 = 16
	as = dq - a9
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	dr = *(*int32)(unsafe.Add(a, uint32(at+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(dr+a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = bb & 2147418113
	bd = base.B2i32(bc == 858980353)
	l = ba
	au = at
	av = bc
	aw = as
	be = bb
	goto aD
aE:
	if bd != 0 {
		t = l
		goto c
	}
	if av == 1145307137 {
		t = l
		goto c
	}
	if be&2 == 0 {
		goto aN
	}
	P = l
	ay = av
aO:
	if ay == 858980353 {
		t = P
		goto c
	}
	if ay == 1145307137 {
		t = P
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(P-4)))
	if az != 0 {
		Q = az
		goto aJ
	}
	t = az
c:
	aA = t
	goto aF
aN:
	bf = l
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bf-4)))
	ax = dt & -4
	bg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bg&2 == 0 {
		bf = ax
		goto aP
	}
	P = ax
	ay = bg & 2147418113
	goto aO
aG:
	bi = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, bi)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		bl = aA
		bm = bi
		goto l
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	R = 0
	m.StepsLeft = b - 1
	dy = Fn8776(m, au, Q, ap, aq, R, R, R, R)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dz = m.G1
	if dz == bj {
		bl = Q
		bm = bj
		goto l
	}
	bk = dy
	goto aL
aM:
	m.G0 = aw + 16
	bn = bk
	goto k
H:
	bp = v
	goto I
J:
	bq = dL
	goto K
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 4) != 0 {
		goto aQ
	}
aR:
	goto M
aQ:
	m.StepsLeft = b - 1
	dO = Fn3077(m, U, S)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		w = S
		x = v
		y = 4
		goto a
	}
	goto aR
N:
	m.StepsLeft = b
	return 2
}
func Fn3721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var br, bs, bt, bu, bv, z, bw, bx, by, bz, aB, U, c, A, bA, bB int32
	var bC, bD, bE, bF, bG, g, bH, n, bI, bJ, aC, V, bK, bL, bM, bN int32
	var bO, B, bP, bQ, bR, bS, f, C, aD, W, bT, bU, bV, bW, bX, bY int32
	var bZ, X, b0, b1, D, b2, aE, b3, b4, d, b5, Y, b6, b7, aF, b8 int32
	var b9, aG, ca, aH, aI, aJ, cb, cc, cd, ce, cf, cg, E, ch, ci, cj int32
	var Z, ck, h, cl, aK, aa, cm, i, cn, co, cp, cq, cr, F, cs, ct int32
	var cu, cv, ab, aL, aM, aN, cw, cx, cy, cz, cA, cB, cC, ac, cD, cE int32
	var aO, G, ad, cF, aP, aQ, aR, j, k, aS, ae, H, aT, cG, aU, cH int32
	var af, aV, I, o, ag, ah, p, q, ai, aj, cI, aW, aX, cJ, cK, J int32
	var aY, cL, ak, cM, K, al, cN, cO, aZ, cP, a0, a1, a2, cQ, cR, cS int32
	var cT, cU, cV, L, cW, cX, cY, a3, a4, cZ, am, c0, a5, an, c1, c2 int32
	var r, c3, c4, c5, ao, c6, N, O, c7, e, c8, c9, da, db, dc, s int32
	var dd, de, df, dg, dh, ap, aq, a6, a7, a8, di, dj, dk, dl, dm, dn int32
	var do, ar, dp, dq, a9, as, at, dr, ba, bb, bc, bd, l, au, av, aw int32
	var be, ds, bf, dt, ax, bg, P, ay, az, t, aA, du, bh, bi, dv, dw int32
	var Q, dx, R, dy, bj, dz, bk, dA, bl, bm, dB, dC, dD, dE, dF, dG int32
	var u, dH, dI, dJ, bn, dK, bo, S, v, dL, dM, bp, bq, dN, dO, dP int32
	var dQ, w, x, y, dR, dS, dT, dU, dV, dW, T, dX, dY, dZ int32
	_ = dO
	br = m.G1
	if br == 2 {
		goto m
	}
	aB = l0
	U = l1
	c = l2
	A = l3
n:
	bA = m.G1
	if bA == 2 {
		goto o
	}
	g = 0
p:
	bH = m.G1
	if bH != 0 {
		goto q
	}
	n = 2
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
t:
	bJ = m.G1
	aC = 0
	if base.B2i32(bJ == aC)|base.B2i32(g == aC) != 0 {
		goto u
	}
	h = n
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	aa = c
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	am = aa
z:
	c0 = m.G1
	if c0 == 0 {
		S = h
		v = am
		goto f
	}
	a5 = h
	an = am
A:
	c1 = m.G1
	if c1 == 0 {
		goto B
	}
	r = a5
C:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	ao = an
E:
	c6 = m.G1
	if c6 == 0 {
		S = r
		v = ao
		goto f
	}
	N = r
	O = ao
g:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	bo = O
G:
	S = N
	v = bo
f:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto H
	}
	bp = v & -3
I:
	if bp != 0 {
		goto J
	}
	bq = 1
K:
	if bq != 0 {
		goto L
	}
M:
	dQ = m.G1
	if dQ == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	by = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aB = bw
	U = bx
	c = by
	A = bz
	goto n
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = y
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = A
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	m.StepsLeft = b
	return 0
o:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	g = bG
	goto p
q:
	n = aB
	goto r
s:
	switch c {
	case 0:
		N = n
		O = c
		goto g
	case 1:
		a5 = n
		an = c
		goto A
	default:
	}
	goto t
u:
	V = 0
	bK = m.G1
	if bK == 2 {
		goto O
	}
	f = c
	C = A
	aD = V
	W = V
P:
	bT = m.G1
	if bT == 2 {
		goto Q
	}
	X = V
R:
	b0 = m.G1
	if b0 == 0 {
		goto S
	}
	D = aD
T:
	b2 = m.G1
	aE = 0
	if base.B2i32(b2 == aE)|base.B2i32(X == aE) != 0 {
		goto U
	}
	d = D
V:
	b5 = m.G1
	if b5 != 0 {
		goto W
	}
	Y = base.B2i32(f <= 0)
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
Z:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(X == 1) != 0 {
		goto aa
	}
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
d:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G1
	if ck == 1 {
		w = n
		x = c
		y = 0
		goto a
	}
	h = Z
	goto v
O:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = bP
	C = bS
	aD = bQ
	W = bR
	goto P
h:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aJ
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aI
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	Z = 0
	goto e
Q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	X = bZ
	goto R
S:
	b1 = *(*int32)(unsafe.Add(a, _consts[32]))
	D = b1
	goto T
U:
	m.StepsLeft = b - 1
	b3 = Fn3063(m, D, f)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		aH = D
		aI = W
		aJ = 0
		goto h
	}
	d = b3
	goto V
W:
	Y = W
	goto X
Y:
	if Y != 0 {
		goto d
	}
	if C == 0 {
		goto d
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3067(m, d, 0, f, C, d)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b8 = m.G1
	if b8 == aF {
		aH = d
		aI = Y
		aJ = aF
		goto h
	}
	goto ab
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG&-4161537 | f<<15
	Z = d
	goto e
ad:
	Z = d
	goto e
w:
	aK = base.B2i32(c < 2)
	if c < 2 {
		N = h
		O = aK
		goto g
	}
	aa = aK
	goto x
y:
	i = 0
	cn = m.G1
	if cn == 2 {
		goto ae
	}
	ab = h
	aL = i
	aM = i
	aN = i
af:
	cw = m.G1
	if cw == 2 {
		goto ag
	}
	ac = i
ah:
	cD = m.G1
	if cD == 0 {
		goto ai
	}
	j = ab
	k = aL
	aS = i
	ae = aM
	H = aN
	aT = i
aj:
	cG = m.G1
	if cG == 0 {
		goto ak
	}
	ai = j
	aj = k
al:
	cI = m.G1
	aW = 0
	if base.B2i32(cI == aW)|base.B2i32(ac == aW) != 0 {
		goto am
	}
an:
	cK = m.G1
	if cK == 0 {
		goto ao
	}
	J = ai
	aY = aj
ap:
	cL = m.G1
	if cL != 0 {
		goto aq
	}
	ak = H + 12
ar:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(ac == 1) != 0 {
		goto as
	}
	aZ = J
at:
	cP = m.G1
	if cP == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = 1
	cZ = m.G1
	if cZ == a4 {
		w = h
		x = aa
		y = a4
		goto a
	}
	am = a3
	goto z
ae:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	ct = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ab = cs
	aL = ct
	aM = cv
	aN = cu
	goto af
j:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = a2
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(L))) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ae
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	a3 = 0
	goto i
ag:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ac = cC
	goto ah
ai:
	cE = m.G0
	aO = 16
	G = cE - aO
	m.G0 = G
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ab
	cF = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(cF+aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = aQ & 2147418113
	j = aP
	k = aR
	aS = base.B2i32(aR == 858980353)
	ae = ad
	H = G
	aT = aQ
	goto aj
ak:
	if aS != 0 {
		p = j
		q = k
		goto b
	}
	if k == 1145307137 {
		p = j
		q = k
		goto b
	}
	if aT&2 == 0 {
		goto av
	}
	I = j
	o = k
aw:
	if o == 858980353 {
		p = I
		q = o
		goto b
	}
	ag = base.B2i32(o == 1145307137)
	if o == 1145307137 {
		p = I
		q = ag
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(I-4)))
	if ah != 0 {
		J = ah
		aY = ag
		goto ap
	}
	p = ah
	q = ag
b:
	ai = p
	aj = q
	goto al
av:
	aU = j
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aU-4)))
	af = cH & -4
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if aV&2 == 0 {
		aU = af
		goto ax
	}
	I = af
	o = aV & 2147418113
	goto aw
am:
	aX = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, aX)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		a0 = ai
		a1 = aj
		a2 = aX
		goto j
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ak = aY
	goto ar
as:
	K = 1
	al = 0
	m.StepsLeft = b - 1
	cN = Fn8776(m, ae, J, K, ak, al, al, al, K)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == K {
		a0 = J
		a1 = ak
		a2 = K
		goto j
	}
	aZ = cN
	goto at
au:
	m.G0 = H + 16
	a3 = aZ
	goto i
B:
	c2 = *(*int32)(unsafe.Add(a, uint32(A)))
	r = c2
	goto C
D:
	m.StepsLeft = b - 1
	c4 = Fn8777(m, r)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		w = r
		x = an
		y = 2
		goto a
	}
	ao = c4
	goto E
F:
	e = 0
	c8 = m.G1
	if c8 == 2 {
		goto ay
	}
	ap = e
	aq = e
	a6 = e
	a7 = e
	a8 = e
az:
	di = m.G1
	if di == 2 {
		goto aA
	}
	ar = e
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
	bd = e
	l = a6
	au = a7
	av = e
	aw = a8
	be = e
aD:
	ds = m.G1
	if ds == 0 {
		goto aE
	}
	aA = l
aF:
	du = m.G1
	bh = 0
	if base.B2i32(du == bh)|base.B2i32(ar == bh) != 0 {
		goto aG
	}
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	Q = aA
aJ:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ar == 1) != 0 {
		goto aK
	}
	bk = Q
aL:
	dA = m.G1
	if dA == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dK = m.G1
	if dK == 1 {
		w = N
		x = O
		y = 3
		goto a
	}
	bo = bn
	goto G
ay:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 20
	dc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	df = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ap = dd
	aq = de
	a6 = df
	a7 = dh
	a8 = dg
	goto az
l:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bm
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = au
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 20
	bn = 0
	goto k
aA:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ar = do
	goto aB
aC:
	dq = m.G0
	a9 = 16
	as = dq - a9
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	dr = *(*int32)(unsafe.Add(a, uint32(at+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(dr+a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = bb & 2147418113
	bd = base.B2i32(bc == 858980353)
	l = ba
	au = at
	av = bc
	aw = as
	be = bb
	goto aD
aE:
	if bd != 0 {
		t = l
		goto c
	}
	if av == 1145307137 {
		t = l
		goto c
	}
	if be&2 == 0 {
		goto aN
	}
	P = l
	ay = av
aO:
	if ay == 858980353 {
		t = P
		goto c
	}
	if ay == 1145307137 {
		t = P
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(P-4)))
	if az != 0 {
		Q = az
		goto aJ
	}
	t = az
c:
	aA = t
	goto aF
aN:
	bf = l
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bf-4)))
	ax = dt & -4
	bg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bg&2 == 0 {
		bf = ax
		goto aP
	}
	P = ax
	ay = bg & 2147418113
	goto aO
aG:
	bi = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, bi)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		bl = aA
		bm = bi
		goto l
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	R = 0
	m.StepsLeft = b - 1
	dy = Fn8776(m, au, Q, ap, aq, R, R, R, R)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dz = m.G1
	if dz == bj {
		bl = Q
		bm = bj
		goto l
	}
	bk = dy
	goto aL
aM:
	m.G0 = aw + 16
	bn = bk
	goto k
H:
	bp = v
	goto I
J:
	bq = dL
	goto K
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 4) != 0 {
		goto aQ
	}
aR:
	goto M
aQ:
	m.StepsLeft = b - 1
	dO = Fn3077(m, U, S)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		w = S
		x = v
		y = 4
		goto a
	}
	goto aR
N:
	m.StepsLeft = b
	return 2
}
func Fn3726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, bt, bu, bv, bw, A, bx, by, bz, bA, aD, f, c, B, bB, bC int32
	var bD, bE, bF, bG, bH, h, bI, o, bJ, bK, aE, W, bL, bM, bN, bO int32
	var bP, C, bQ, bR, bS, bT, g, D, aF, X, bU, bV, bW, bX, bY, bZ int32
	var b0, Y, b1, b2, E, b3, aG, b4, b5, d, b6, Z, b7, b8, aH, b9 int32
	var ca, aI, cb, aJ, aK, aL, cc, cd, ce, cf, cg, ch, F, ci, cj, ck int32
	var aa, cl, i, cm, aM, ab, cn, j, co, cp, cq, cr, cs, G, ct, cu int32
	var cv, cw, ac, aN, aO, aP, cx, cy, cz, cA, cB, cC, cD, ad, cE, cF int32
	var aQ, H, ae, cG, aR, aS, aT, k, l, aU, af, I, aV, cH, aW, cI int32
	var ag, aX, J, p, ah, ai, q, r, aj, ak, cJ, aY, aZ, cK, cL, K int32
	var a0, cM, al, cN, L, am, cO, cP, a1, cQ, a2, a3, a4, cR, cS, cT int32
	var cU, cV, cW, N, cX, cY, cZ, a5, a6, c0, an, c1, a7, ao, c2, c3 int32
	var s, c4, c5, c6, ap, c7, O, P, c8, e, c9, da, db, dc, dd, t int32
	var de, df, dg, dh, di, aq, ar, a8, a9, ba, dj, dk, dl, dm, dn, do int32
	var dp, as, dq, dr, bb, at, au, ds, bc, bd, be, bf, n, av, aw, ax int32
	var bg, dt, bh, du, ay, bi, Q, az, aA, u, aB, dv, bj, bk, dw, dx int32
	var R, dy, S, dz, bl, dA, bm, dB, bn, bo, dC, dD, dE, dF, dG, dH int32
	var v, dI, dJ, dK, bp, dL, bq, T, U, dM, br, dN, aC, dO, dP, dQ int32
	var dR, w, x, y, z, dS, dT, dU, dV, dW, dX, V, dY, dZ, d0 int32
	_ = dP
	bs = m.G1
	if bs == 2 {
		goto m
	}
	aD = l0
	f = l1
	c = l2
	B = l3
n:
	bB = m.G1
	if bB == 2 {
		goto o
	}
	h = 0
p:
	bI = m.G1
	if bI != 0 {
		goto q
	}
	o = 2
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
t:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(h == aE) != 0 {
		goto u
	}
	i = o
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	ab = c
x:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	an = ab
z:
	c1 = m.G1
	if c1 == 0 {
		T = i
		U = an
		goto f
	}
	a7 = i
	ao = an
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	s = a7
C:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	ap = ao
E:
	c7 = m.G1
	if c7 == 0 {
		T = s
		U = ap
		goto f
	}
	O = s
	P = ap
g:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
	bq = P
G:
	T = O
	U = bq
f:
	dM = m.G1
	if dM == 0 {
		goto H
	}
	aC = f
I:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	dR = m.G1
	if dR == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	by = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aD = bx
	f = by
	c = bz
	B = bA
	goto n
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = z
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(V))) = w
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = B
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	m.StepsLeft = b
	return 0
o:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	h = bH
	goto p
q:
	o = aD
	goto r
s:
	switch c {
	case 0:
		O = o
		P = c
		goto g
	case 1:
		a7 = o
		ao = c
		goto A
	default:
	}
	goto t
u:
	W = 0
	bL = m.G1
	if bL == 2 {
		goto M
	}
	g = c
	D = B
	aF = W
	X = W
N:
	bU = m.G1
	if bU == 2 {
		goto O
	}
	Y = W
P:
	b1 = m.G1
	if b1 == 0 {
		goto Q
	}
	E = aF
R:
	b3 = m.G1
	aG = 0
	if base.B2i32(b3 == aG)|base.B2i32(Y == aG) != 0 {
		goto S
	}
	d = E
T:
	b6 = m.G1
	if b6 != 0 {
		goto U
	}
	Z = base.B2i32(g <= 0)
V:
	b7 = m.G1
	if b7 == 0 {
		goto W
	}
X:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(Y == 1) != 0 {
		goto Y
	}
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
d:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cl = m.G1
	if cl == 1 {
		w = o
		x = f
		y = c
		z = 0
		goto a
	}
	i = aa
	goto v
M:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g = bQ
	D = bT
	aF = bR
	X = bS
	goto N
h:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aL
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aK
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	aa = 0
	goto e
O:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	Y = b0
	goto P
Q:
	b2 = *(*int32)(unsafe.Add(a, _consts[32]))
	E = b2
	goto R
S:
	m.StepsLeft = b - 1
	b4 = Fn3063(m, E, g)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aJ = E
		aK = X
		aL = 0
		goto h
	}
	d = b4
	goto T
U:
	Z = X
	goto V
W:
	if Z != 0 {
		goto d
	}
	if D == 0 {
		goto d
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3067(m, d, 0, g, D, d)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b9 = m.G1
	if b9 == aH {
		aJ = d
		aK = Z
		aL = aH
		goto h
	}
	goto Z
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI&-4161537 | g<<15
	aa = d
	goto e
ab:
	aa = d
	goto e
w:
	aM = base.B2i32(c < 2)
	if c < 2 {
		O = i
		P = aM
		goto g
	}
	ab = aM
	goto x
y:
	j = 0
	co = m.G1
	if co == 2 {
		goto ac
	}
	ac = i
	aN = j
	aO = j
	aP = j
ad:
	cx = m.G1
	if cx == 2 {
		goto ae
	}
	ad = j
af:
	cE = m.G1
	if cE == 0 {
		goto ag
	}
	k = ac
	l = aN
	aU = j
	af = aO
	I = aP
	aV = j
ah:
	cH = m.G1
	if cH == 0 {
		goto ai
	}
	aj = k
	ak = l
aj:
	cJ = m.G1
	aY = 0
	if base.B2i32(cJ == aY)|base.B2i32(ad == aY) != 0 {
		goto ak
	}
al:
	cL = m.G1
	if cL == 0 {
		goto am
	}
	K = aj
	a0 = ak
an:
	cM = m.G1
	if cM != 0 {
		goto ao
	}
	al = I + 12
ap:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ad == 1) != 0 {
		goto aq
	}
	a1 = K
ar:
	cQ = m.G1
	if cQ == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a6 = 1
	c0 = m.G1
	if c0 == a6 {
		w = i
		x = f
		y = ab
		z = a6
		goto a
	}
	an = a5
	goto z
ac:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(G)))
	cu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ac = ct
	aN = cu
	aO = cw
	aP = cv
	goto ad
j:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a4
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	a5 = 0
	goto i
ae:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	ad = cD
	goto af
ag:
	cF = m.G0
	aQ = 16
	H = cF - aQ
	m.G0 = H
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ac
	cG = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(cG+aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = aS & 2147418113
	k = aR
	l = aT
	aU = base.B2i32(aT == 858980353)
	af = ae
	I = H
	aV = aS
	goto ah
ai:
	if aU != 0 {
		q = k
		r = l
		goto b
	}
	if l == 1145307137 {
		q = k
		r = l
		goto b
	}
	if aV&2 == 0 {
		goto at
	}
	J = k
	p = l
au:
	if p == 858980353 {
		q = J
		r = p
		goto b
	}
	ah = base.B2i32(p == 1145307137)
	if p == 1145307137 {
		q = J
		r = ah
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J-4)))
	if ai != 0 {
		K = ai
		a0 = ah
		goto an
	}
	q = ai
	r = ah
b:
	aj = q
	ak = r
	goto aj
at:
	aW = k
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	ag = cI & -4
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aX&2 == 0 {
		aW = ag
		goto av
	}
	J = ag
	p = aX & 2147418113
	goto au
ak:
	aZ = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, aZ)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		a2 = aj
		a3 = ak
		a4 = aZ
		goto j
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	al = a0
	goto ap
aq:
	L = 1
	am = 0
	m.StepsLeft = b - 1
	cO = Fn8776(m, af, K, L, al, am, am, am, L)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == L {
		a2 = K
		a3 = al
		a4 = L
		goto j
	}
	a1 = cO
	goto ar
as:
	m.G0 = I + 16
	a5 = a1
	goto i
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	s = c3
	goto C
D:
	m.StepsLeft = b - 1
	c5 = Fn8777(m, s)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		w = s
		x = f
		y = ao
		z = 2
		goto a
	}
	ap = c5
	goto E
F:
	e = 0
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	aq = e
	ar = e
	a8 = e
	a9 = e
	ba = e
ax:
	dj = m.G1
	if dj == 2 {
		goto ay
	}
	as = e
az:
	dq = m.G1
	if dq == 0 {
		goto aA
	}
	bf = e
	n = a8
	av = a9
	aw = e
	ax = ba
	bg = e
aB:
	dt = m.G1
	if dt == 0 {
		goto aC
	}
	aB = n
aD:
	dv = m.G1
	bj = 0
	if base.B2i32(dv == bj)|base.B2i32(as == bj) != 0 {
		goto aE
	}
aF:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
	R = aB
aH:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(as == 1) != 0 {
		goto aI
	}
	bm = R
aJ:
	dB = m.G1
	if dB == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dL = m.G1
	if dL == 1 {
		w = O
		x = f
		y = P
		z = 3
		goto a
	}
	bq = bp
	goto G
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 20
	dd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(t)))
	df = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	di = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aq = de
	ar = df
	a8 = dg
	a9 = di
	ba = dh
	goto ax
l:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bo
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = av
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	bp = 0
	goto k
ay:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	as = dp
	goto az
aA:
	dr = m.G0
	bb = 16
	at = dr - bb
	m.G0 = at
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = au
	ds = *(*int32)(unsafe.Add(a, uint32(au+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(ds+bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = bd & 2147418113
	bf = base.B2i32(be == 858980353)
	n = bc
	av = au
	aw = be
	ax = at
	bg = bd
	goto aB
aC:
	if bf != 0 {
		u = n
		goto c
	}
	if aw == 1145307137 {
		u = n
		goto c
	}
	if bg&2 == 0 {
		goto aL
	}
	Q = n
	az = aw
aM:
	if az == 858980353 {
		u = Q
		goto c
	}
	if az == 1145307137 {
		u = Q
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Q-4)))
	if aA != 0 {
		R = aA
		goto aH
	}
	u = aA
c:
	aB = u
	goto aD
aL:
	bh = n
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(bh-4)))
	ay = du & -4
	bi = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bi&2 == 0 {
		bh = ay
		goto aN
	}
	Q = ay
	az = bi & 2147418113
	goto aM
aE:
	bk = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, bk)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bn = aB
		bo = bk
		goto l
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	S = 0
	m.StepsLeft = b - 1
	dz = Fn8776(m, av, R, aq, ar, S, S, S, S)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dA = m.G1
	if dA == bl {
		bn = R
		bo = bl
		goto l
	}
	bm = dz
	goto aJ
aK:
	m.G0 = ax + 16
	bp = bm
	goto k
H:
	if U&-3 != 0 {
		goto aO
	}
	br = 8
aP:
	dN = *(*int32)(unsafe.Add(a, uint32(br+f)))
	aC = dN
	goto I
aO:
	br = 4
	goto aP
J:
	m.StepsLeft = b - 1
	dP = Fn3077(m, aC, T)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		w = T
		x = aC
		y = U
		z = 4
		goto a
	}
	goto K
L:
	m.StepsLeft = b
	return 2
}
func Fn3781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, am, g, an, ao, ap, aq, ar, P, d, h, i, Q int32
	var as, at, au, av, aw, ax, ay, l, az, aA, R, f, n, aB, aC, aD int32
	var S, x, aE, aF, aG, aH, aI, o, aJ, aK, aL, aM, e, p, T, y int32
	var aN, aO, aP, aQ, aR, aS, aT, z, aU, aV, q, aW, U, aX, aY, c int32
	var aZ, A, a0, a1, V, a2, a3, W, a4, X, Y, Z, a5, a6, a7, a8 int32
	var a9, ba, r, bb, bc, bd, B, be, aa, j, bf, bg, s, t, bh, bi int32
	var bj, bk, bl, bm, u, bn, bo, bp, bq, v, C, D, E, br, bs, bt int32
	var bu, bv, bw, bx, by, ab, ac, bz, bA, ad, bB, bC, bD, bE, bF, bG int32
	var bH, w, bI, bJ, bK, ae, af, bL, F, bM, ag, ah, bN, G, bO, bP int32
	var bQ, H, I, bR, bS, bT, bU, J, K, L, N, O, bV, bW, bX, bY int32
	var bZ, b0, k, b1, b2, b3 int32
	_ = bS
	ai = m.G1
	if ai == 2 {
		goto h
	}
	P = l0
	d = l1
	h = l2
	i = l3
	Q = l4
i:
	as = m.G1
	if as == 2 {
		goto j
	}
	l = 0
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	f = P
	n = Q
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
o:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(l == S) != 0 {
		goto p
	}
	aa = n
q:
	j = aa
d:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	s = h
	t = i
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	F = s
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	G = F
w:
	bO = m.G1
	if bO == 0 {
		goto x
	}
	H = d
	I = G
y:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
e:
	bU = m.G1
	if bU == 0 {
		goto A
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
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = an
	d = ao
	h = ap
	i = aq
	Q = ar
	goto i
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = O
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = N
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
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
	l = ay
	goto k
l:
	aA = m.G0
	R = aA - 16
	m.G0 = R
	f = R
	n = 2
	goto m
n:
	switch h {
	case 0:
		j = n
		goto d
	case 1:
		goto B
	default:
	}
	goto o
B:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	j = aC
	goto d
p:
	x = 0
	aE = m.G1
	if aE == 2 {
		goto C
	}
	e = h
	p = i
	T = x
	y = x
D:
	aN = m.G1
	if aN == 2 {
		goto E
	}
	z = x
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	q = T
H:
	aW = m.G1
	U = 0
	if base.B2i32(aW == U)|base.B2i32(z == U) != 0 {
		goto I
	}
	c = q
J:
	aZ = m.G1
	if aZ != 0 {
		goto K
	}
	A = base.B2i32(e <= 0)
L:
	a0 = m.G1
	if a0 == 0 {
		goto M
	}
N:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(z == 1) != 0 {
		goto O
	}
P:
	a3 = m.G1
	if a3 == 0 {
		goto Q
	}
b:
	a4 = m.G1
	if a4 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		J = d
		K = h
		L = i
		N = n
		O = 0
		goto a
	}
	aa = B
	goto q
C:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aJ
	p = aM
	T = aK
	y = aL
	goto D
f:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	B = 0
	goto c
E:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	z = aT
	goto F
G:
	aV = *(*int32)(unsafe.Add(a, _consts[32]))
	q = aV
	goto H
I:
	m.StepsLeft = b - 1
	aX = Fn3063(m, q, e)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		X = q
		Y = y
		Z = 0
		goto f
	}
	c = aX
	goto J
K:
	A = y
	goto L
M:
	if A != 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, p, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	a2 = m.G1
	if a2 == V {
		X = c
		Y = A
		Z = V
		goto f
	}
	goto P
Q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W&-4161537 | e<<15
	B = c
	goto c
R:
	B = c
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	bg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = bg
	t = f + 12
	goto s
t:
	bi = m.G1
	if bi == 2 {
		goto S
	}
	v = s
	C = 141
	D = 1
	E = t
T:
	br = m.G1
	bs = m.G1
	if bs == 2 {
		goto U
	}
	ab = 0
V:
	if base.B2i32(br == 0)|base.B2i32(ab == 0) != 0 {
		goto W
	}
	ad = v
X:
	bB = m.G1
	if bB == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	af = 1
	bL = m.G1
	if bL == af {
		J = d
		K = s
		L = t
		N = j
		O = af
		goto a
	}
	F = ae
	goto u
S:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bn
	C = bo
	D = bp
	E = bq
	goto T
Z:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = E
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	ae = 0
	goto g
U:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ab = by
	goto V
W:
	ac = 1
	m.StepsLeft = b - 1
	bz = Fn8649(m, v, C, D, E, ac)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == ac {
		goto Z
	}
	ad = bz
	goto X
Y:
	ae = ad
	goto g
v:
	ag = -3
	ah = 0
	bN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	G = base.B2i32(F&ag != ah) ^ base.B2i32(bN&ag != ah)
	goto w
x:
	if G != 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	H = bQ
	I = bP
	goto y
z:
	m.StepsLeft = b - 1
	bS = Fn3077(m, H, I)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		J = H
		K = I
		L = t
		N = j
		O = 2
		goto a
	}
	goto e
A:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn3809(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, H, I, J, K, n, L, N, O, c, e, v, P, Q, R int32
	var S, T, U, V, k, W, d, X, Y, w, x, f, g, y, Z, o int32
	var z, aa, A, ab, ac, ad, B, ae, l, af, h, i, ag, C, ah, ai int32
	var D, E, F, aj, ak, p, al, am, an, q, r, s, t, ao, ap, aq int32
	var ar, as, at, u, au, av, aw int32
	j = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	k = j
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
	f = e
	g = d
	y = j
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	A = 0
	if base.B2i32(aa == A)|base.B2i32(k == A) != 0 {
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
	h = f
	i = g
a:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	D = c
	E = h
	F = i
u:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	p = D
w:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(k == 2) != 0 {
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
c:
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
	e = O
	v = N
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = t
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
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
	k = V
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17965940 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17965940)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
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
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	if l == 0 {
		D = l
		E = f
		F = g
		goto u
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[55]))))
	m.StepsLeft = b
	return af << 28 >> 31 & 6
B:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	l = ae
	goto C
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16831287)
	a = m.M
	b = m.StepsLeft
	C = 1
	ah = m.G1
	if ah == C {
		q = c
		r = h
		s = i
		t = C
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ak = *(*int32)(unsafe.Add(a, _consts[56]))
	p = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16831196, 0)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		q = p
		r = E
		s = F
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3815(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, J, K, L, N, n, O, P, Q, c, e, v, R, S, T int32
	var U, V, W, X, k, Y, d, Z, aa, w, x, f, g, y, ab, o int32
	var z, ac, A, ad, ae, af, B, ag, l, ah, C, D, h, i, ai, E int32
	var aj, ak, F, G, H, al, am, p, an, ao, ap, q, r, s, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay int32
	j = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	k = j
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
	f = e
	g = d
	y = j
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
l:
	ac = m.G1
	A = 0
	if base.B2i32(ac == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	h = f
	i = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	F = c
	G = h
	H = i
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	p = F
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 2) != 0 {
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
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = O
	e = Q
	v = P
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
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
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17965940 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17965940)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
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
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	if l == 0 {
		F = l
		G = f
		H = g
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[55]))))
	C = 3
	if ah&C != C {
		goto D
	}
	D = 0
E:
	m.StepsLeft = b
	return D
B:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	l = ag
	goto C
D:
	D = 6
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16831287)
	a = m.M
	b = m.StepsLeft
	E = 1
	aj = m.G1
	if aj == E {
		q = c
		r = h
		s = i
		t = E
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[56]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16831196, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		q = p
		r = G
		s = H
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, as, at, au, av, aw, d, ax, ay, az, aA, aB, n, e, A, B int32
	var C, aC, aD, aE, aF, aG, aH, aI, f, aJ, U, aK, aL, aM, aN, aO int32
	var V, aP, aQ, o, D, aR, aS, aT, aU, aV, aW, aX, aY, W, X, aZ int32
	var a0, Y, a1, a2, a3, a4, a5, a6, a7, Z, a8, a9, ba, aa, bb, g int32
	var bc, bd, be, ab, E, ac, bf, bg, bh, p, h, i, bi, F, bj, bk int32
	var bl, bm, bn, j, bo, bp, bq, br, bs, G, H, q, ad, ae, bt, bu int32
	var bv, bw, bx, by, bz, af, bA, bB, I, ag, bC, bD, bE, J, K, bF int32
	var ah, bG, bH, ai, bI, bJ, bK, bL, bM, bN, bO, k, bP, bQ, bR, aj int32
	var ak, bS, c, bT, al, bU, bV, L, N, bW, am, an, bX, bY, r, bZ int32
	var b0, O, b1, ao, b2, b3, b4, b5, b6, P, b7, b8, b9, s, Q, R int32
	var ca, cb, cc, cd, ce, cf, cg, S, ch, ap, ci, cj, ck, aq, cl, cm int32
	var ar, cn, co, cp, cq, cr, cs, T, ct, cu, cv, cw, cx, t, u, v int32
	var w, x, y, cy, cz, cA, cB, cC, cD, l, cE, cF, cG int32
	_ = ck
	z = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	n = l0
	e = l1
	A = l2
	B = z
	C = z
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	f = z
i:
	aJ = m.G1
	U = 0
	if base.B2i32(aJ == U)|base.B2i32(f == U) != 0 {
		goto j
	}
	g = A
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	p = n
	h = B
	i = C
m:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	c = e
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	N = p
q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	r = c
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	O = N
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
w:
	cx = m.G1
	if cx == 0 {
		goto x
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
	d = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = ax
	e = aB
	A = ay
	B = az
	C = aA
	goto g
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = y
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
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
	f = aI
	goto i
j:
	aK = m.G1
	if aK == 2 {
		goto y
	}
	o = n
	D = e
z:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto A
	}
	W = 0
B:
	if base.B2i32(aR == 0)|base.B2i32(W == 0) != 0 {
		goto C
	}
	Y = o
D:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		t = n
		u = e
		v = A
		w = B
		x = C
		y = 0
		goto a
	}
	g = aa
	goto k
y:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = aP
	D = aQ
	goto z
F:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = X
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = o
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = D
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	aa = 0
	goto b
A:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = aY
	goto B
C:
	X = 0
	m.StepsLeft = b - 1
	aZ = Fn8697(m, o, D, X)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto F
	}
	Y = aZ
	goto D
E:
	aa = Y
	goto b
l:
	bd = *(*int32)(unsafe.Add(a, _consts[57]))
	be = m.G0
	ab = 16
	E = be - ab
	m.G0 = E
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ac
	bf = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	m.StepsLeft = b - 1
	bg = Fn8587(m, bf)
	a = m.M
	b = m.StepsLeft
	m.G0 = E + ab
	bh = *(*int32)(unsafe.Add(a, _consts[58]))
	p = bh
	h = bd
	i = bg
	goto m
n:
	F = 0
	bj = m.G1
	if bj == 2 {
		goto G
	}
	G = p
	H = 48
	q = 17966032
	ad = F
	ae = F
H:
	bt = m.G1
	if bt == 2 {
		goto I
	}
	af = F
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	J = ad
	K = ae
L:
	bF = m.G1
	ah = 0
	if base.B2i32(bF == ah)|base.B2i32(af == ah) != 0 {
		goto M
	}
	ai = q
N:
	bI = m.G1
	if bI == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 1
	bS = m.G1
	if bS == ak {
		t = p
		u = e
		v = g
		w = h
		x = i
		y = ak
		goto a
	}
	c = aj
	goto o
G:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	br = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	G = bo
	H = bp
	q = bq
	ad = bs
	ae = br
	goto H
P:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	aj = 0
	goto c
I:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	af = bz
	goto J
K:
	bB = m.G0
	I = bB - 16
	m.G0 = I
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ag
	bC = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+328)))
	J = bE
	K = I
	goto L
M:
	m.StepsLeft = b - 1
	bG = Fn4474(m, J, G, H, q)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto P
	}
	ai = bG
	goto N
O:
	m.G0 = K + 16
	aj = ai
	goto c
p:
	al = c + 20
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bU&1 == 0 {
		goto Q
	}
	L = al
R:
	*(*int32)(unsafe.Add(a, uint32(L))) = 10
	N = L
	goto q
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(al)))
	L = bV
	goto R
r:
	am = 0
	an = 2
	m.StepsLeft = b - 1
	bX = Fn3845(m, c, g, h, am, am, 2171, an, i)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		t = N
		u = c
		v = g
		w = h
		x = i
		y = an
		goto a
	}
	r = bX
	goto s
t:
	b0 = *(*int32)(unsafe.Add(a, _consts[59]))
	O = b0
	goto u
v:
	ao = 0
	b2 = m.G1
	if b2 == 2 {
		goto S
	}
	s = r
	Q = O
	R = ao
T:
	ca = m.G1
	if ca == 2 {
		goto U
	}
	S = ao
V:
	ch = m.G1
	ap = 0
	if base.B2i32(ch == ap)|base.B2i32(S == ap) != 0 {
		goto W
	}
X:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(S == 1) != 0 {
		goto Y
	}
Z:
	cm = m.G1
	if cm == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G1
	if cw == 1 {
		t = O
		u = r
		v = g
		w = h
		x = i
		y = 3
		goto a
	}
	goto w
S:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	s = b7
	Q = b8
	R = b9
	goto T
e:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ar
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	goto d
U:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	S = cg
	goto V
W:
	m.StepsLeft = b - 1
	Fn8498(m, s)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		ar = 0
		goto e
	}
	goto X
Y:
	m.StepsLeft = b - 1
	ck = Fn8501(m, s, Q, R)
	a = m.M
	b = m.StepsLeft
	aq = 1
	cl = m.G1
	if cl == aq {
		ar = aq
		goto e
	}
	goto Z
x:
	m.StepsLeft = b
	return r
}
func Fn3986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah, c, l, J, f int32
	var g, ai, aj, ak, al, am, an, ao, n, ap, d, aq, ar, K, L, x int32
	var h, i, as, o, y, z, at, N, au, av, O, aw, P, ax, Q, ay int32
	var p, q, az, R, aA, aB, aC, aD, aE, r, aF, aG, aH, aI, s, A int32
	var B, C, aJ, aK, aL, aM, aN, aO, aP, aQ, S, T, aR, aS, U, aT int32
	var aU, aV, aW, aX, aY, aZ, t, a0, a1, a2, V, W, a3, X, a4, j int32
	var u, v, w, a5, a6, a7, D, E, F, G, H, a8, a9, ba, bb, bc int32
	var bd, k, be, bf, bg int32
	I = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	c = l0
	l = l1
	J = l2
	f = l3
	g = I
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	n = I
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	x = d
	h = f
	i = g
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	z = x
m:
	at = m.G1
	N = 0
	if base.B2i32(at == N)|base.B2i32(n == N) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	O = z
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	p = c
	q = O
s:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	X = p
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	j = X
	u = q
	v = h
	w = i
a:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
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
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ad
	l = ah
	J = ae
	f = af
	g = ag
	goto e
b:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = H
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = G
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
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
	d = J
	goto i
j:
	if d != 0 {
		j = c
		u = d
		v = f
		w = g
		goto a
	}
	if c&3 != 0 {
		j = c
		u = d
		v = f
		w = g
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		u = d
		v = f
		w = g
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = K & -2
	x = L
	h = L
	i = K
	goto k
l:
	o = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17966328 {
		O = o
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto z
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17966328)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		D = c
		E = z
		F = h
		G = i
		H = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	P = c + 20
	if i&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ax
B:
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	p = ay
	q = l + 8
	goto s
A:
	Q = P
	goto B
t:
	R = 2
	aA = m.G1
	if aA == R {
		goto C
	}
	s = p
	A = 1
	B = q
	C = R
D:
	aJ = m.G1
	aK = m.G1
	if aK == 2 {
		goto E
	}
	S = 0
F:
	if base.B2i32(aJ == 0)|base.B2i32(S == 0) != 0 {
		goto G
	}
	U = s
H:
	aT = m.G1
	if aT == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = 1
	a3 = m.G1
	if a3 == W {
		D = p
		E = q
		F = h
		G = i
		H = W
		goto b
	}
	X = V
	goto u
C:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aF
	A = aG
	B = aH
	C = aI
	goto D
J:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = T
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	V = 0
	goto c
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	S = aQ
	goto F
G:
	T = 0
	m.StepsLeft = b - 1
	aR = Fn6421(m, s, A, B, C, T)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto J
	}
	U = aR
	goto H
I:
	V = U
	goto c
v:
	m.StepsLeft = b
	return l
w:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16778307)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		D = j
		E = u
		F = v
		G = w
		H = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ap, aq, ar, as, at, j, au, av, aw, ax, e, k, P, Q, ay int32
	var az, aA, aB, aC, aD, aE, l, aF, aG, v, aH, g, f, n, aI, R int32
	var aJ, S, w, aK, aL, aM, aN, aO, o, aP, aQ, aR, aS, p, x, y int32
	var z, aT, aU, aV, aW, aX, aY, aZ, a0, T, U, a1, a2, V, a3, a4 int32
	var a5, a6, a7, a8, a9, q, ba, bb, bc, W, bd, A, be, X, bf, r int32
	var bg, Y, bh, bi, bj, bk, bl, h, bm, bn, bo, bp, bq, s, B, C int32
	var D, E, br, bs, bt, bu, bv, bw, bx, by, Z, bz, bA, aa, bB, bC int32
	var bD, bE, bF, bG, bH, i, bI, bJ, bK, ab, ac, bL, ad, c, bM, F int32
	var G, bN, bO, ae, af, bP, H, I, bQ, ag, bR, bS, bT, bU, bV, bW int32
	var bX, d, bY, bZ, b0, b1, b2, b3, b4, ah, b5, ai, b6, b7, b8, aj int32
	var b9, ca, ak, al, cb, cc, cd, ce, cf, cg, am, ch, ci, cj, ck, cl int32
	var an, cm, ao, J, cn, K, L, N, O, co, cp, cq, cr, cs, ct, t int32
	var cu, cv, cw int32
	u = 0
	ap = m.G1
	if ap == 2 {
		goto h
	}
	e = l0
	k = l1
	P = u
	Q = u
i:
	ay = m.G1
	if ay == 2 {
		goto j
	}
	l = u
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	g = k
	f = P
	n = Q
m:
	aI = m.G1
	if g != 0 {
		goto n
	}
	R = 1
o:
	if R != 0 {
		goto p
	}
	X = g
q:
	bf = m.G1
	if bf != 0 {
		goto r
	}
	r = n + 12
s:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	ad = r
u:
	c = ad
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	F = e
	G = f
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	I = F
z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	ao = I
B:
	J = ao
c:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	e = au
	k = ax
	P = av
	Q = aw
	goto i
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = O
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	m.StepsLeft = b
	return 0
j:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	l = aE
	goto k
l:
	aG = m.G0
	v = aG - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	aH = *(*int32)(unsafe.Add(a, _consts[60]))
	g = base.B2i32(k != 2)
	f = aH
	n = v
	goto m
n:
	R = aI
	goto o
p:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(l == S) != 0 {
		goto D
	}
	A = g
E:
	be = m.G1
	if be == 0 {
		c = A
		goto v
	}
	X = A
	goto q
D:
	w = 0
	aK = m.G1
	if aK == 2 {
		goto F
	}
	p = e
	x = f
	y = w
	z = w
G:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto H
	}
	T = w
I:
	if base.B2i32(aT == 0)|base.B2i32(T == 0) != 0 {
		goto J
	}
	V = p
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G1
	if bd == 1 {
		K = e
		L = g
		N = f
		O = 0
		goto a
	}
	A = W
	goto E
F:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aP
	x = aQ
	y = aR
	z = aS
	goto G
M:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = U
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	W = 0
	goto d
H:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	T = a0
	goto I
J:
	U = 0
	m.StepsLeft = b - 1
	a1 = Fn8637(m, p, x, y, z, 10, U)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto M
	}
	V = a1
	goto K
L:
	W = V
	goto d
r:
	r = X
	goto s
t:
	Y = 1
	bh = m.G1
	if bh == 2 {
		goto N
	}
	s = e
	B = f
	C = Y
	D = r
	E = Y
O:
	br = m.G1
	bs = m.G1
	if bs == 2 {
		goto P
	}
	Z = 0
Q:
	if base.B2i32(br == 0)|base.B2i32(Z == 0) != 0 {
		goto R
	}
	aa = s
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = 1
	bL = m.G1
	if bL == ac {
		K = e
		L = r
		N = f
		O = ac
		goto a
	}
	ad = ab
	goto u
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = bm
	B = bn
	C = bo
	D = bp
	E = bq
	goto O
U:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	ab = 0
	goto e
P:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	Z = by
	goto Q
R:
	m.StepsLeft = b - 1
	bz = Fn8637(m, s, B, C, D, 10, E)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto U
	}
	aa = bz
	goto S
T:
	ab = aa
	goto e
w:
	F = 2
	G = base.B2i32(c == 10)
	goto x
y:
	if G != 0 {
		J = F
		goto c
	}
	bO = base.B2i32(c == 0)
	if c == 0 {
		H = bO
		goto b
	}
	ae = c & 3
	if ae != 0 {
		H = ae
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = base.B2i32(af&31 != 5)
	if af&31 != 5 {
		H = bP
		goto b
	}
	J = c
	goto c
b:
	I = H
	goto z
A:
	ag = 0
	bR = m.G1
	if bR == 2 {
		goto V
	}
	d = c
W:
	bY = m.G1
	if bY == 2 {
		goto X
	}
	ah = ag
Y:
	b5 = m.G1
	if b5 != 0 {
		goto Z
	}
	ai = base.B2i32(d == 0)
aa:
	b6 = m.G1
	if b6 == 0 {
		goto ab
	}
ac:
	b8 = m.G1
	aj = 0
	if base.B2i32(b8 == aj)|base.B2i32(ah == aj) != 0 {
		goto ad
	}
	ak = d
ae:
	al = ak
af:
	cb = m.G1
	if cb == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cm = m.G1
	if cm == 1 {
		K = I
		L = c
		N = G
		O = 2
		goto a
	}
	ao = an
	goto B
V:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	d = bX
	goto W
ah:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + am
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = d
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + am
	an = 0
	goto f
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ah = b4
	goto Y
Z:
	ai = ag
	goto aa
ab:
	if ai != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b7&31 == 5 {
		al = d
		goto af
	}
g:
	goto ac
ad:
	m.StepsLeft = b - 1
	b9 = Fn6096(m, d, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ah
	}
	ak = b9
	goto ae
ag:
	an = al
	goto f
C:
	m.G0 = n + 16
	m.StepsLeft = b
	return J
}
func Fn4203(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ac, ad, ae, af, ag, i, ah, ai, aj, ak, j, c, w, x, al int32
	var am, an, ao, ap, aq, ar, f, as, H, y, at, au, av, aw, ax, g int32
	var ay, az, aA, aB, aC, z, A, k, I, J, aD, aE, aF, aG, aH, aI int32
	var aJ, K, aK, aL, B, L, aM, aN, aO, C, D, aP, N, aQ, aR, O int32
	var aS, aT, aU, aV, aW, aX, aY, h, aZ, a0, a1, P, a2, d, a3, Q int32
	var a4, a5, R, e, S, a6, a7, a8, T, a9, U, l, ba, bb, bc, n int32
	var bd, be, bf, o, bg, bh, bi, bj, bk, bl, V, bm, bn, p, E, bo int32
	var bp, bq, br, bs, bt, bu, F, bv, W, bw, bx, G, by, X, bz, bA int32
	var Y, Z, bB, bC, bD, bE, bF, bG, aa, bH, bI, bJ, bK, bL, ab, bM int32
	var q, r, s, t, bN, bO, bP, bQ, bR, bS, u, bT, bU, bV int32
	v = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	j = l0
	c = l1
	w = v
	x = v
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	f = v
g:
	as = m.G1
	H = 0
	if base.B2i32(as == H)|base.B2i32(f == H) != 0 {
		goto h
	}
	d = w
i:
	a3 = m.G1
	if a3 != 0 {
		goto j
	}
	Q = d + 20
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if a4&1 == 0 {
		goto k
	}
	R = Q
l:
	e = R
	S = base.B2i32(c&1 == 0)
m:
	a6 = m.G1
	if S|a6 != 0 {
		goto n
	}
	l = c >> 1
o:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 2) != 0 {
		goto p
	}
	n = l
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	o = e
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	ab = o
y:
	bM = m.G1
	if bM == 0 {
		goto z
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
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = ah
	c = ak
	w = ai
	x = aj
	goto e
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = t
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = x
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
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
	f = ar
	goto g
h:
	y = 0
	at = m.G1
	if at == 2 {
		goto A
	}
	z = j
	A = 20
	k = 17967856
	I = y
	J = y
B:
	aD = m.G1
	if aD == 2 {
		goto C
	}
	K = y
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	C = I
	D = J
F:
	aP = m.G1
	N = 0
	if base.B2i32(aP == N)|base.B2i32(K == N) != 0 {
		goto G
	}
	O = k
H:
	aS = m.G1
	if aS == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a2 = m.G1
	if a2 == 1 {
		q = j
		r = c
		s = w
		t = 0
		goto a
	}
	d = P
	goto i
A:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	z = ay
	A = az
	k = aA
	I = aC
	J = aB
	goto B
J:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	P = 0
	goto b
C:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	K = aJ
	goto D
E:
	aL = m.G0
	B = aL - 16
	m.G0 = B
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = L
	aM = *(*int32)(unsafe.Add(a, uint32(L+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+328)))
	C = aO
	D = B
	goto F
G:
	m.StepsLeft = b - 1
	aQ = Fn4474(m, C, z, A, k)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto J
	}
	O = aQ
	goto H
I:
	m.G0 = D + 16
	P = O
	goto b
j:
	e = j
	S = x
	goto m
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = a5
	goto l
n:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 1) != 0 {
		goto K
	}
	U = c
L:
	l = U
	goto o
K:
	m.StepsLeft = b - 1
	a8 = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	a9 = m.G1
	if a9 == T {
		q = e
		r = c
		s = d
		t = T
		goto a
	}
	U = a8
	goto L
p:
	m.StepsLeft = b - 1
	bb = Fn8092(m, 2357, l, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		q = e
		r = l
		s = d
		t = 2
		goto a
	}
	n = bb
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	goto s
t:
	if n != 0 {
		ab = e
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, _consts[39]))
	o = bf
	goto u
v:
	bh = m.G1
	if bh == 2 {
		goto M
	}
	p = o
	E = 16825692
N:
	bo = m.G1
	if bo == 2 {
		goto O
	}
	F = 0
P:
	bv = m.G1
	W = 0
	if base.B2i32(bv == W)|base.B2i32(F == W) != 0 {
		goto Q
	}
	G = p
R:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(F == 1) != 0 {
		goto S
	}
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
V:
	bK = m.G1
	if bK == 1 {
		q = o
		r = n
		s = d
		t = 3
		goto a
	}
	goto w
M:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(V)))
	bn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	p = bm
	E = bn
	goto N
c:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = Z
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = E
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	goto V
O:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	F = bu
	goto P
Q:
	m.StepsLeft = b - 1
	bw = Fn4092(m, p, E)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		Y = p
		Z = 0
		goto c
	}
	G = bw
	goto R
S:
	m.StepsLeft = b - 1
	Fn4122(m, G)
	a = m.M
	b = m.StepsLeft
	X = 1
	bz = m.G1
	if bz == X {
		Y = G
		Z = X
		goto c
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = 2
	m.StepsLeft = b
	return d
}
func Fn4210(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, l, af, ag, ah, ai, c, f, F, g, aj int32
	var ak, al, am, an, ao, ap, n, aq, d, ar, as, G, H, v, e, h int32
	var at, o, w, x, au, I, av, aw, J, ax, ay, K, az, L, N, p int32
	var q, O, P, aA, Q, aB, aC, aD, aE, aF, R, aG, aH, i, S, aI int32
	var aJ, aK, aL, aM, aN, aO, T, aP, aQ, y, aR, U, aS, aT, V, aU int32
	var aV, aW, aX, aY, aZ, a0, W, a1, a2, a3, X, Y, a4, Z, z, a5 int32
	var j, r, s, t, a6, a7, a8, A, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, u, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	F = k
	g = k
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	n = k
g:
	aq = m.G1
	if aq != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	v = f
	e = d
	h = g
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	x = v
m:
	au = m.G1
	I = 0
	if base.B2i32(au == I)|base.B2i32(n == I) != 0 {
		goto n
	}
o:
	aw = m.G1
	if aw == 0 {
		goto p
	}
	J = x
q:
	ax = m.G1
	ay = m.G1
	if ay != 0 {
		goto r
	}
	K = c + 20
	if h&1 != 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	L = az
t:
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	p = N
	q = 2
	O = base.B2i32(N == 2)
u:
	if O != 0 {
		goto v
	}
	P = 1
w:
	if P != 0 {
		goto x
	}
	z = q
y:
	a5 = m.G1
	if a5 == 0 {
		goto z
	}
	j = p
	r = z
	s = e
	t = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
B:
	a8 = m.G1
	if a8 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = af
	f = ai
	F = ag
	g = ah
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
	u = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(u))) = A
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = D
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	m.StepsLeft = b
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	n = ap
	goto g
h:
	d = F
	goto i
j:
	if d != 0 {
		j = c
		r = f
		s = d
		t = g
		goto a
	}
	if c&3 != 0 {
		j = c
		r = f
		s = d
		t = g
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		j = c
		r = f
		s = d
		t = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = G & -2
	v = H
	e = H
	h = G
	goto k
l:
	o = v
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967856 {
		J = o
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if w != 0 {
		o = w
		goto D
	}
	x = w
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17967856)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		A = c
		B = x
		C = e
		D = h
		E = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p = c
	q = J
	O = e
	goto u
s:
	L = K
	goto t
v:
	P = ax
	goto w
x:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(n == 1) != 0 {
		goto E
	}
	Z = q
F:
	z = Z
	goto y
E:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto G
	}
	i = p
	S = Q
H:
	aI = m.G1
	if aI == 2 {
		goto I
	}
	T = Q
J:
	aP = m.G1
	if aP == 0 {
		goto K
	}
	y = S
L:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(T == U) != 0 {
		goto M
	}
	V = i
N:
	aU = m.G1
	if aU == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = 1
	a4 = m.G1
	if a4 == Y {
		A = p
		B = q
		C = e
		D = h
		E = Y
		goto b
	}
	Z = X
	goto F
G:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = aG
	S = aH
	goto H
P:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = y
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	X = 0
	goto c
I:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	T = aO
	goto J
K:
	m.StepsLeft = b - 1
	aQ = Fn6057(m, i)
	a = m.M
	b = m.StepsLeft
	y = aQ
	goto L
M:
	m.StepsLeft = b - 1
	aS = Fn7557(m, y, i)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto P
	}
	V = aS
	goto N
O:
	X = V
	goto c
z:
	m.StepsLeft = b
	return z
A:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16825788)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		A = j
		B = r
		C = s
		D = t
		E = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4286(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aQ, aR, aS, aT, aU, T, aV, aW, aX, d, ah, ai, aY, aZ, a0 int32
	var a1, a2, a3, a4, n, a5, a6, aj, A, h, a7, a8, a9, o, ba, ak int32
	var bb, al, bc, bd, U, be, p, bf, V, bg, bh, bi, bj, bk, q, bl int32
	var bm, bn, bo, bp, B, W, X, Y, Z, bq, br, bs, bt, bu, bv, bw int32
	var bx, am, an, by, bz, ao, bA, bB, bC, bD, bE, bF, bG, r, bH, bI int32
	var bJ, ap, aq, bK, aa, bL, C, bM, ab, bN, bO, bP, bQ, bR, ar, bS int32
	var bT, D, as, bU, bV, bW, bX, bY, bZ, b0, at, b1, au, f, av, b2 int32
	var b3, b4, aw, b5, b6, ac, b7, ax, b8, b9, ca, cb, cc, cd, ce, ay int32
	var cf, cg, ch, az, ci, aA, cj, ck, aB, E, aC, cl, F, cm, cn, co int32
	var cp, cq, G, cr, cs, ct, cu, c, aD, aE, s, cv, cw, cx, cy, cz int32
	var cA, cB, i, cC, cD, aF, aG, H, ad, cE, aH, ae, cF, aI, cG, cH int32
	var e, cI, I, cJ, J, aJ, aK, t, af, cK, cL, aL, cM, u, cN, cO int32
	var cP, K, L, cQ, cR, cS, aM, g, j, k, l, cT, cU, cV, N, cW int32
	var cX, cY, aN, cZ, v, w, x, y, z, c0, c1, c2, c3, c4, c5, O int32
	var c6, c7, c8, aO, c9, aP, da, P, Q, R, db, dc, dd, de, df, dg int32
	var ag, dh, di, dj int32
	S = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	d = l0
	ah = S
	ai = S
j:
	aY = m.G1
	if aY == 2 {
		goto k
	}
	n = S
l:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
	A = ah
	h = ai
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	o = A
p:
	ba = m.G1
	if o != 0 {
		goto q
	}
	ak = 1
r:
	if ak != 0 {
		goto s
	}
	p = o
t:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	aa = d
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	C = aa
x:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	aA = C
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	aB = aA
B:
	E = aB
	aC = p
C:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
	aP = E
E:
	da = m.G1
	if da == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	aW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d = aV
	ah = aX
	ai = aW
	goto j
b:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = R
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = P
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = h
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	m.StepsLeft = b
	return 0
k:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	n = a4
	goto l
m:
	a6 = m.G0
	aj = a6 - 16
	m.G0 = aj
	A = base.B2i32(d == 0)
	h = aj
	goto n
o:
	if A != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8&31 == 5 {
		E = d
		aC = A
		goto C
	}
d:
	a9 = *(*int32)(unsafe.Add(a, _consts[61]))
	o = a9
	goto p
q:
	ak = ba
	goto r
s:
	bb = m.G1
	al = 0
	if base.B2i32(bb == al)|base.B2i32(n == al) != 0 {
		goto G
	}
	U = o
H:
	be = m.G1
	if be == 0 {
		goto I
	}
J:
	p = U
	goto t
G:
	m.StepsLeft = b - 1
	bc = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		P = d
		Q = o
		R = 0
		goto b
	}
	U = bc
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[61])) = U
	goto J
u:
	V = 0
	bg = m.G1
	if bg == 2 {
		goto K
	}
	B = d
	W = p
	X = V
	Y = V
	Z = d
L:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto M
	}
	am = V
N:
	if base.B2i32(bq == 0)|base.B2i32(am == 0) != 0 {
		goto O
	}
	ao = B
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = 1
	bK = m.G1
	if bK == aq {
		P = d
		Q = p
		R = aq
		goto b
	}
	aa = ap
	goto v
K:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	B = bl
	W = bm
	X = bn
	Y = bo
	Z = bp
	goto L
R:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = an
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Z
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	ap = 0
	goto e
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	am = bx
	goto N
O:
	an = 0
	m.StepsLeft = b - 1
	by = Fn8637(m, B, W, X, Y, Z, an)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto R
	}
	ao = by
	goto P
Q:
	ap = ao
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	C = h + 12
	goto x
y:
	ab = 0
	bN = m.G1
	if bN == 2 {
		goto S
	}
	D = C
	as = ab
T:
	bU = m.G1
	if bU == 2 {
		goto U
	}
	at = ab
V:
	b1 = m.G1
	if b1 == 0 {
		goto W
	}
	f = as
	av = ab
X:
	b2 = m.G1
	if b2 == 0 {
		goto Y
	}
Z:
	b4 = m.G1
	aw = 0
	if base.B2i32(b4 == aw)|base.B2i32(at == aw) != 0 {
		goto aa
	}
	ac = f
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
ad:
	ax = ac
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ci = m.G1
	if ci == 1 {
		P = C
		Q = p
		R = 2
		goto b
	}
	aA = az
	goto z
S:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	bT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	D = bS
	as = bT
	goto T
ag:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = D
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = f
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	az = 0
	goto f
U:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	at = b0
	goto V
W:
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	f = au
	av = base.B2i32(au == 0)
	goto X
Y:
	if av != 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b3&31 == 5 {
		ax = f
		goto ae
	}
g:
	goto Z
aa:
	m.StepsLeft = b - 1
	b5 = Fn6094(m, f, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ag
	}
	ac = b5
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	goto ad
af:
	az = ax
	goto f
A:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = ck
	goto B
D:
	F = 0
	cm = m.G1
	if cm == 2 {
		goto ah
	}
	c = E
	aD = F
	aE = F
	s = F
ai:
	cv = m.G1
	if cv == 2 {
		goto aj
	}
	i = F
ak:
	cC = m.G1
	if cC == 0 {
		goto al
	}
	H = aD
	ad = aE
am:
	cE = m.G1
	if H != 0 {
		goto an
	}
	aH = 1
ao:
	ae = 0
	cF = m.G1
	if base.B2i32(cF == ae)|base.B2i32(i == ae) != 0 {
		goto ap
	}
	aI = ae
aq:
	if aI != 0 {
		goto ar
	}
	e = ad
as:
	cI = m.G1
	if cI != 0 {
		goto at
	}
	I = base.B2i32(e&-3 == 0)
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	t = I
	af = s
aw:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 1) != 0 {
		goto ax
	}
	u = af
ay:
	cN = m.G1
	if cN == 0 {
		goto az
	}
	K = t
	L = e
aA:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 2) != 0 {
		goto aB
	}
	aM = c
aC:
	g = aM
	j = K
	k = L
	l = u
c:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 3) != 0 {
		goto aD
	}
	N = g
aE:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 4) != 0 {
		goto aF
	}
	aN = N
aG:
	cZ = m.G1
	if cZ == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c9 = m.G1
	if c9 == 1 {
		P = E
		Q = aC
		R = 3
		goto b
	}
	aP = aO
	goto E
ah:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	cs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c = cr
	aD = cs
	aE = cu
	s = ct
	goto ai
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = z
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = y
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	aO = 0
	goto h
aj:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	i = cB
	goto ak
al:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = 127
	aG = int32(uint32(cD)>>22) & aF
	H = base.B2i32(aG != aF)
	ad = aG
	goto am
an:
	aH = cE
	goto ao
ap:
	aI = aH
	goto aq
ar:
	m.StepsLeft = b - 1
	cG = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		v = c
		w = H
		x = ad
		y = s
		z = 0
		goto a
	}
	e = cG
	goto as
at:
	I = H
	goto au
av:
	if I != 0 {
		g = c
		j = I
		k = e
		l = s
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	if J == e {
		g = c
		j = J
		k = e
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aJ = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	aK = base.B2i32(aJ == 0)
	if aJ == 0 {
		g = c
		j = J
		k = e
		l = aK
		goto c
	}
	t = J
	af = aK
	goto aw
ax:
	m.StepsLeft = b - 1
	cL = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cM = m.G1
	if cM == aL {
		v = c
		w = t
		x = e
		y = af
		z = aL
		goto a
	}
	u = cL
	goto ay
az:
	if u != 0 {
		g = c
		j = t
		k = e
		l = u
		goto c
	}
	m.StepsLeft = b - 1
	cO = Fn3575(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn3575(m, t)
	a = m.M
	b = m.StepsLeft
	K = cP
	L = cO
	goto aA
aB:
	m.StepsLeft = b - 1
	cR = Fn7566(m, c, L, K)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		v = c
		w = K
		x = L
		y = u
		z = 2
		goto a
	}
	aM = cR
	goto aC
aD:
	m.StepsLeft = b - 1
	cU = Fn4284(m, g)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		v = g
		w = j
		x = k
		y = l
		z = 3
		goto a
	}
	N = cU
	goto aE
aF:
	m.StepsLeft = b - 1
	cX = Fn7572(m, N)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		v = N
		w = j
		x = k
		y = l
		z = 4
		goto a
	}
	aN = cX
	goto aG
aH:
	aO = aN
	goto h
F:
	m.G0 = h + 16
	m.StepsLeft = b
	return aP
}
func Fn4370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, aQ, aR, aS, aT, aU, S, aV, aW, aX, ah, d, ai, aY, aZ, a0 int32
	var a1, a2, a3, a4, n, a5, a6, aj, h, A, a7, a8, a9, o, ba, ak int32
	var bb, al, bc, bd, T, be, p, bf, U, bg, bh, bi, bj, bk, q, bl int32
	var bm, bn, bo, bp, B, V, W, X, Y, bq, br, bs, bt, bu, bv, bw int32
	var bx, am, an, by, bz, ao, bA, bB, bC, bD, bE, bF, bG, r, bH, bI int32
	var bJ, ap, aq, bK, Z, bL, C, bM, aa, bN, bO, bP, bQ, bR, ar, bS int32
	var bT, D, as, bU, bV, bW, bX, bY, bZ, b0, at, b1, au, f, av, b2 int32
	var b3, b4, aw, b5, b6, ab, b7, ax, b8, b9, ca, cb, cc, cd, ce, ay int32
	var cf, cg, ch, az, ci, aA, cj, ck, aB, E, aC, cl, F, cm, cn, co int32
	var cp, cq, G, cr, cs, ct, cu, c, aD, aE, s, cv, cw, cx, cy, cz int32
	var cA, cB, i, cC, cD, aF, aG, H, ac, cE, aH, ad, cF, aI, cG, cH int32
	var e, cI, I, cJ, J, aJ, aK, t, ae, cK, cL, aL, cM, u, cN, cO int32
	var cP, K, L, cQ, cR, cS, aM, g, j, k, l, cT, cU, cV, N, cW int32
	var cX, cY, aN, cZ, v, w, x, y, z, c0, c1, c2, c3, c4, c5, O int32
	var c6, c7, c8, aO, c9, aP, da, P, Q, R, db, dc, dd, de, df, dg int32
	var af, dh, di, dj int32
	ag = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	ah = l0
	d = l1
	ai = ag
j:
	aY = m.G1
	if aY == 2 {
		goto k
	}
	n = ag
l:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
	h = ah
	A = ai
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	o = A
p:
	ba = m.G1
	if o != 0 {
		goto q
	}
	ak = 1
r:
	if ak != 0 {
		goto s
	}
	p = o
t:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	Z = d
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	C = Z
x:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	aA = C
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	aB = aA
B:
	E = aB
	aC = p
C:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
	aP = E
E:
	da = m.G1
	if da == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	aW = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ah = aV
	d = aX
	ai = aW
	goto j
b:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = R
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(af))) = h
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = Q
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	m.StepsLeft = b
	return 0
k:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	n = a4
	goto l
m:
	a6 = m.G0
	aj = a6 - 16
	m.G0 = aj
	h = aj
	A = base.B2i32(d == 0)
	goto n
o:
	if A != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8&31 == 5 {
		E = d
		aC = A
		goto C
	}
d:
	a9 = *(*int32)(unsafe.Add(a, _consts[61]))
	o = a9
	goto p
q:
	ak = ba
	goto r
s:
	bb = m.G1
	al = 0
	if base.B2i32(bb == al)|base.B2i32(n == al) != 0 {
		goto G
	}
	T = o
H:
	be = m.G1
	if be == 0 {
		goto I
	}
J:
	p = T
	goto t
G:
	m.StepsLeft = b - 1
	bc = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		P = d
		Q = o
		R = 0
		goto b
	}
	T = bc
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[61])) = T
	goto J
u:
	U = 0
	bg = m.G1
	if bg == 2 {
		goto K
	}
	B = d
	V = p
	W = U
	X = U
	Y = d
L:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto M
	}
	am = U
N:
	if base.B2i32(bq == 0)|base.B2i32(am == 0) != 0 {
		goto O
	}
	ao = B
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = 1
	bK = m.G1
	if bK == aq {
		P = d
		Q = p
		R = aq
		goto b
	}
	Z = ap
	goto v
K:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	B = bl
	V = bm
	W = bn
	X = bo
	Y = bp
	goto L
R:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = an
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Y
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	ap = 0
	goto e
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	am = bx
	goto N
O:
	an = 0
	m.StepsLeft = b - 1
	by = Fn8637(m, B, V, W, X, Y, an)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto R
	}
	ao = by
	goto P
Q:
	ap = ao
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	C = h + 12
	goto x
y:
	aa = 0
	bN = m.G1
	if bN == 2 {
		goto S
	}
	D = C
	as = aa
T:
	bU = m.G1
	if bU == 2 {
		goto U
	}
	at = aa
V:
	b1 = m.G1
	if b1 == 0 {
		goto W
	}
	f = as
	av = aa
X:
	b2 = m.G1
	if b2 == 0 {
		goto Y
	}
Z:
	b4 = m.G1
	aw = 0
	if base.B2i32(b4 == aw)|base.B2i32(at == aw) != 0 {
		goto aa
	}
	ab = f
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
ad:
	ax = ab
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ci = m.G1
	if ci == 1 {
		P = C
		Q = p
		R = 2
		goto b
	}
	aA = az
	goto z
S:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	bT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	D = bS
	as = bT
	goto T
ag:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = D
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = f
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	az = 0
	goto f
U:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	at = b0
	goto V
W:
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	f = au
	av = base.B2i32(au == 0)
	goto X
Y:
	if av != 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b3&31 == 5 {
		ax = f
		goto ae
	}
g:
	goto Z
aa:
	m.StepsLeft = b - 1
	b5 = Fn6094(m, f, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ag
	}
	ab = b5
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	goto ad
af:
	az = ax
	goto f
A:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = ck
	goto B
D:
	F = 0
	cm = m.G1
	if cm == 2 {
		goto ah
	}
	c = E
	aD = F
	aE = F
	s = F
ai:
	cv = m.G1
	if cv == 2 {
		goto aj
	}
	i = F
ak:
	cC = m.G1
	if cC == 0 {
		goto al
	}
	H = aD
	ac = aE
am:
	cE = m.G1
	if H != 0 {
		goto an
	}
	aH = 1
ao:
	ad = 0
	cF = m.G1
	if base.B2i32(cF == ad)|base.B2i32(i == ad) != 0 {
		goto ap
	}
	aI = ad
aq:
	if aI != 0 {
		goto ar
	}
	e = ac
as:
	cI = m.G1
	if cI != 0 {
		goto at
	}
	I = base.B2i32(e&-3 == 0)
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	t = I
	ae = s
aw:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 1) != 0 {
		goto ax
	}
	u = ae
ay:
	cN = m.G1
	if cN == 0 {
		goto az
	}
	K = t
	L = e
aA:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 2) != 0 {
		goto aB
	}
	aM = c
aC:
	g = aM
	j = K
	k = L
	l = u
c:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 3) != 0 {
		goto aD
	}
	N = g
aE:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 4) != 0 {
		goto aF
	}
	aN = N
aG:
	cZ = m.G1
	if cZ == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c9 = m.G1
	if c9 == 1 {
		P = E
		Q = aC
		R = 3
		goto b
	}
	aP = aO
	goto E
ah:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	cs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c = cr
	aD = cs
	aE = cu
	s = ct
	goto ai
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = z
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = y
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	aO = 0
	goto h
aj:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	i = cB
	goto ak
al:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = 127
	aG = int32(uint32(cD)>>22) & aF
	H = base.B2i32(aG != aF)
	ac = aG
	goto am
an:
	aH = cE
	goto ao
ap:
	aI = aH
	goto aq
ar:
	m.StepsLeft = b - 1
	cG = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		v = c
		w = H
		x = ac
		y = s
		z = 0
		goto a
	}
	e = cG
	goto as
at:
	I = H
	goto au
av:
	if I != 0 {
		g = c
		j = I
		k = e
		l = s
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	if J == e {
		g = c
		j = J
		k = e
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aJ = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	aK = base.B2i32(aJ == 0)
	if aJ == 0 {
		g = c
		j = J
		k = e
		l = aK
		goto c
	}
	t = J
	ae = aK
	goto aw
ax:
	m.StepsLeft = b - 1
	cL = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cM = m.G1
	if cM == aL {
		v = c
		w = t
		x = e
		y = ae
		z = aL
		goto a
	}
	u = cL
	goto ay
az:
	if u != 0 {
		g = c
		j = t
		k = e
		l = u
		goto c
	}
	m.StepsLeft = b - 1
	cO = Fn3575(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn3575(m, t)
	a = m.M
	b = m.StepsLeft
	K = cP
	L = cO
	goto aA
aB:
	m.StepsLeft = b - 1
	cR = Fn7566(m, c, L, K)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		v = c
		w = K
		x = L
		y = u
		z = 2
		goto a
	}
	aM = cR
	goto aC
aD:
	m.StepsLeft = b - 1
	cU = Fn4284(m, g)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		v = g
		w = j
		x = k
		y = l
		z = 3
		goto a
	}
	N = cU
	goto aE
aF:
	m.StepsLeft = b - 1
	cX = Fn7572(m, N)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		v = N
		w = j
		x = k
		y = l
		z = 4
		goto a
	}
	aN = cX
	goto aG
aH:
	aO = aN
	goto h
F:
	m.G0 = h + 16
	m.StepsLeft = b
	return aP
}
func Fn4410(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, n, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, o int32
	var z, ab, A, ac, ad, ae, B, af, l, ag, C, h, i, ah, D, ai int32
	var aj, E, F, G, ak, al, p, am, an, ao, q, r, s, t, ap, aq int32
	var ar, as, at, au, u, av, aw, ax int32
	var ay int64
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = j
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
	f = e
	g = d
	y = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(k == A) != 0 {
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
	h = f
	i = g
a:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	aj = m.G1
	if aj == 0 {
		goto t
	}
	E = c
	F = h
	G = i
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	p = E
w:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ao = m.G1
	if ao == 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = N
	e = P
	v = O
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = t
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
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
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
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
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if ag == 0 {
		E = l
		F = f
		G = g
		goto u
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l+48)))
	if ay == 0 {
		goto D
	}
	C = 0
E:
	m.StepsLeft = b
	return C
B:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = af
	goto C
D:
	C = 6
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	D = 1
	ai = m.G1
	if ai == D {
		q = c
		r = h
		s = i
		t = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	p = al
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		q = p
		r = F
		s = G
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, n, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, o int32
	var z, ab, A, ac, ad, ae, B, af, l, ag, ah, C, h, i, ai, D int32
	var aj, ak, E, F, G, al, am, p, an, ao, ap, q, r, s, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = j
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
	f = e
	g = d
	y = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(k == A) != 0 {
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
	h = f
	i = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = c
	F = h
	G = i
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	p = E
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 2) != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = N
	e = P
	v = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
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
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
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
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if ag == 0 {
		E = l
		F = f
		G = g
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if ah != 0 {
		goto D
	}
	C = 6
E:
	m.StepsLeft = b
	return C
B:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = af
	goto C
D:
	C = 0
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		q = c
		r = h
		s = i
		t = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		q = p
		r = F
		s = G
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4446(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, L, N, O, P, e, Q, R, S, T, U, V, W, c, u int32
	var v, w, x, y, z, X, Y, Z, aa, ab, ac, ad, A, ae, k, B int32
	var af, l, n, o, ag, C, p, q, r, D, E, ah, ai, F, aj, ak int32
	var i, s, j, al, G, am, an, g, ao, ap, aq, h, H, ar, I, as int32
	var J, t, at, au, av, aw, ax, ay, az, f, aA, aB, aC int32
	d = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	c = l0
	u = d
	v = d
	w = d
	x = d
	y = d
	z = d
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	A = d
e:
	ae = m.G1
	if ae == 0 {
		goto f
	}
	l = u
	n = v
	o = x
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	C = l
	p = n
	q = y
i:
	r = C
	D = w
	E = z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = m.G1
	if ah == 0 {
		goto k
	}
	i = r
	s = D
	j = E
l:
	al = m.G1
	G = 0
	if base.B2i32(al == G)|base.B2i32(A == G) != 0 {
		goto m
	}
	g = i
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	I = g
p:
	as = m.G1
	if as != 0 {
		goto q
	}
	J = 0
r:
	t = J
a:
	at = m.G1
	if at == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	u = W
	v = R
	w = S
	x = T
	y = U
	z = V
	goto c
t:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = j
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 28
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
	A = ad
	goto e
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	B = c + 4
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = k
	n = base.B2i32(af <= k)
	o = B
	goto g
h:
	if n != 0 {
		t = l
		goto a
	}
	C = 0
	p = c + 20
	q = c + 16
	goto i
k:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	F = 12
	aj = *(*int32)(unsafe.Add(a, uint32(c+F)))
	ak = *(*int32)(unsafe.Add(a, uint32(p+r*F)))
	i = ak
	s = ai
	j = aj
	goto l
m:
	m.StepsLeft = b - 1
	am = m.T0[j].(func(*base.Module, int32, int32) int32)(m, i, s)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto t
	}
	g = am
	goto n
o:
	if g < 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	h = aq + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = base.B2i32(h < H)
	if h < H {
		r = h
		D = ar
		E = j
		goto j
	}
	I = h
	goto p
u:
	if g != -1 {
		t = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ap
	m.StepsLeft = b
	return g
q:
	J = I
	goto r
s:
	m.StepsLeft = b
	return t
}
func Fn4532(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, U, V, W, X, Y, k, Z, aa, ab, d, z, A, ac, ad, ae int32
	var af, ag, ah, ai, B, aj, ak, C, l, b, al, am, n, D, o, E int32
	var F, an, e, G, ao, g, p, ap, aq, H, ar, as, at, au, I, av int32
	var J, aw, q, K, L, ax, N, O, ay, r, az, P, Q, aA, aB, aC int32
	var aD, aE, h, aF, aG, aH, aI, s, t, u, R, aJ, aK, aL, aM, aN int32
	var aO, aP, S, aQ, aR, f, v, w, aS, T, x, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, i, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var y, bd, be, bf int32
	_ = aT
	j = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	d = l0
	z = j
	A = j
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	B = j
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	l = z
	b = A
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	r = l
k:
	az = m.G1
	P = 0
	if base.B2i32(az == P)|base.B2i32(B == P) != 0 {
		goto l
	}
a:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = Z
	z = ab
	A = aa
	goto e
o:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = c
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	B = ai
	goto g
h:
	ak = m.G0
	C = ak - 16
	m.G0 = C
	l = base.B2i32(d == 0)
	b = C
	goto i
j:
	if l != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if am == 0 {
		goto a
	}
	n = 0
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	if D == n {
		goto p
	}
	e = D
q:
	G = e + 156
	if e != 0 {
		goto r
	}
s:
	g = e
	p = G
b:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if ap == 1 {
		goto t
	}
u:
	if g == 0 {
		goto v
	}
	I = g + 328
w:
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	J = av
x:
	q = p
	K = J
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if L != 0 {
		goto z
	}
	N = 0
A:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(O)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(O)
	ay = N & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ay)
	r = b + 4
	goto k
B:
	aw = *(*int32)(unsafe.Add(a, uint32(e+328)))
	q = G
	K = aw
	goto y
p:
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	E = 156
	if o == 0 {
		g = n
		p = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if F == 0 {
		g = n
		p = E
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(F+12)))
	e = an
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	if ao == 0 {
		goto B
	}
	goto s
t:
	aq = *(*int32)(unsafe.Add(a, _consts[63]))
	H = aq + 616
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	if ar != 0 {
		I = H
		goto w
	}
	goto u
v:
	as = *(*int32)(unsafe.Add(a, _consts[63]))
	at = *(*int32)(unsafe.Add(a, uint32(as+32)))
	au = *(*int32)(unsafe.Add(a, uint32(at+328)))
	J = au
	goto x
z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	N = ax
	goto A
l:
	Q = 0
	aA = m.G1
	if aA == 2 {
		goto C
	}
	s = d
	t = 2536
	u = r
	R = Q
D:
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	S = Q
F:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
	v = t
	w = R
H:
	aS = m.G1
	T = 0
	if base.B2i32(aS == T)|base.B2i32(S == T) != 0 {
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
		goto o
	}
	goto a
C:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = aF
	t = aG
	u = aH
	R = aI
	goto D
L:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = x
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	goto c
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	S = aP
	goto F
G:
	aR = m.G0
	f = aR - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	v = f + 8
	w = f
	goto H
I:
	x = 0
	m.StepsLeft = c - 1
	aT = Fn7479(m, s, 4158, x, v, x)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto L
	}
	goto J
K:
	m.G0 = w + 16
	goto c
m:
	m.G0 = b + 16
	goto n
}
func Fn4625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var x, J, K, L, N, O, b, P, Q, R, S, T, U, V, y, z int32
	var i, j, k, l, A, W, X, Y, Z, aa, ab, ac, B, ad, ae, n int32
	var o, C, p, D, af, g, ag, h, ah, ai, E, aj, ak, al, am, F int32
	var an, G, ao, H, e, f, q, r, s, t, u, v, w, ap, I, aq int32
	var ar, as, at, au, av, aw, ax, c, ay, az, aA int32
	x = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	y = l0
	z = l1
	i = l2
	j = l3
	k = l4
	l = l5
	A = x
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	B = x
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	q = y
	r = z
	s = i
	t = j
	u = k
	v = l
	w = A
g:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(B == I) != 0 {
		goto h
	}
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 28
	O = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = P
	z = Q
	i = R
	j = S
	k = T
	l = U
	A = V
	goto c
k:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 28
	m.StepsLeft = d
	return 0
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = ac
	goto e
f:
	ae = m.G0
	n = ae - 16
	m.G0 = n
	o = 0
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	if C == o {
		goto l
	}
	g = C
m:
	if g != 0 {
		goto n
	}
o:
	h = g
a:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if ah == 1 {
		goto p
	}
q:
	if h == 0 {
		goto r
	}
	F = h + 328
s:
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an
t:
	H = G
u:
	e = -3
	f = 0
	q = H
	r = base.B2i32(i&e != f)
	s = base.B2i32(j&e != f)
	t = base.B2i32(k&e != f)
	u = base.B2i32(l&e != f)
	v = base.B2i32(l6&e != f)
	w = n
	goto g
v:
	ao = *(*int32)(unsafe.Add(a, uint32(g+328)))
	H = ao
	goto u
l:
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = p
	if p == 0 {
		h = o
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if D == 0 {
		h = o
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(D+12)))
	g = af
	goto m
n:
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
	if ag == 0 {
		goto v
	}
	goto o
p:
	ai = *(*int32)(unsafe.Add(a, _consts[63]))
	E = ai + 616
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if aj != 0 {
		F = E
		goto s
	}
	goto q
r:
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	am = *(*int32)(unsafe.Add(a, uint32(al+328)))
	G = am
	goto t
h:
	m.StepsLeft = d - 1
	Fn4577(m, q, r, s, t, u, v)
	a = m.M
	d = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto k
	}
	goto i
j:
	m.G0 = w + 16
	m.StepsLeft = d
	return 2
}
func Fn4707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, V, W, X, Y, Z, p, aa, ab, ac, q, i, z, ad, ae, af int32
	var ag, ah, ai, aj, A, ak, al, B, c, C, am, r, an, s, ao, ap int32
	var f, D, aq, E, ar, j, F, G, t, H, as, at, I, au, av, J int32
	var aw, ax, ay, K, az, L, u, aA, aB, aC, aD, aE, g, aF, aG, aH int32
	var aI, aJ, aK, d, k, v, l, N, O, aL, aM, aN, aO, aP, aQ, aR int32
	var P, aS, aT, Q, n, b, aU, R, aV, S, w, x, T, aW, U, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, h, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, y, bk, bl, bm int32
	_ = aX
	o = 0
	V = m.G1
	if V == 2 {
		goto f
	}
	q = l0
	i = l1
	z = o
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	A = o
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	c = z
	C = o
k:
	am = m.G1
	if am == 0 {
		goto l
	}
m:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(A == L) != 0 {
		goto n
	}
a:
	bd = m.G1
	if bd == 0 {
		goto o
	}
p:
	m.StepsLeft = e
	return
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = aa
	i = ab
	z = ac
	goto g
q:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	m.StepsLeft = e
	return
h:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	A = aj
	goto i
j:
	al = m.G0
	B = al - 32
	m.G0 = B
	c = B
	C = base.B2i32(i == 0)
	goto k
l:
	if C != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if r == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(r+32)))
	if an == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if s == 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if ao&31 == 30 {
		goto a
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	f = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if f == 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	if D&31 == 5 {
		j = f
		goto r
	}
d:
	if D&8192 != 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+20)))
	E = aq
t:
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	j = ar
r:
	F = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	G = 32
	t = *(*int32)(unsafe.Add(a, uint32(F+G)))
	H = t + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if as&G != 0 {
		goto u
	}
	I = H
v:
	au = *(*int32)(unsafe.Add(a, uint32(F+36)))
	av = *(*int32)(unsafe.Add(a, uint32(t+12)))
	J = j + 16
	aw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ax&32 != 0 {
		goto w
	}
	K = J
x:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = au
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	goto m
s:
	E = f + 12
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at
	goto v
w:
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ay
	goto x
n:
	u = 0
	aA = m.G1
	if aA == 2 {
		goto y
	}
	d = q
	k = i
	v = 16904670
	l = c
	N = u
	O = u
z:
	aL = m.G1
	if aL == 2 {
		goto A
	}
	P = u
B:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	n = N
	b = O
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
	x = k
	T = n
F:
	aW = m.G1
	U = 0
	if base.B2i32(aW == U)|base.B2i32(P == U) != 0 {
		goto G
	}
H:
	aZ = m.G1
	if aZ == 0 {
		goto I
	}
b:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = m.G1
	if bc == 1 {
		goto q
	}
	goto a
y:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = aF
	k = aG
	v = aH
	l = aI
	N = aK
	O = aJ
	goto z
K:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = T
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
	goto e
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	P = aR
	goto B
C:
	aT = m.G0
	Q = aT - 32
	m.G0 = Q
	n = base.B2i32(d == 0)
	b = Q
	goto D
E:
	if n == 0 {
		goto L
	}
	R = n
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	aV = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4155
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	if d != 0 {
		goto N
	}
	w = S
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	x = b + 4
	T = R
	goto F
L:
	if k <= 0 {
		goto b
	}
	R = -1
	goto M
N:
	w = k - 1
	goto O
G:
	m.StepsLeft = e - 1
	aX = Fn7443(m, x, v, l)
	a = m.M
	e = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto K
	}
	goto H
I:
	if d == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(a1)
	goto b
J:
	m.G0 = b + 32
	goto e
o:
	m.G0 = c + 32
	goto p
}
func Fn4718(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, U, V, W, X, Y, o, Z, aa, ab, d, h, y, ac, ad, ae int32
	var af, ag, ah, ai, z, aj, ak, A, al, B, am, C, g, j, an, e int32
	var p, ao, D, ap, aq, E, ar, as, q, F, at, G, H, au, I, b int32
	var av, r, J, aw, K, L, ax, N, c, ay, s, az, O, P, aA, aB int32
	var aC, aD, aE, k, aF, aG, aH, aI, t, u, l, Q, aJ, aK, aL, aM int32
	var aN, aO, aP, R, aQ, aR, v, w, aS, S, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, n, a2, a3, a4, a5, a6, T, a7, a8, a9, ba, bb, bc int32
	var bd, be, x, bf, bg, bh int32
	var bi, bj int64
	_ = aT
	i = 0
	U = m.G1
	if U == 2 {
		goto i
	}
	d = l0
	h = l1
	y = i
j:
	ac = m.G1
	if ac == 2 {
		goto k
	}
	z = i
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	C = i
	g = y
	j = i
n:
	an = m.G1
	if an == 0 {
		goto o
	}
	s = d
p:
	az = m.G1
	O = 0
	if base.B2i32(az == O)|base.B2i32(z == O) != 0 {
		goto q
	}
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
c:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
u:
	m.StepsLeft = f
	return
i:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = Z
	h = aa
	y = ab
	goto j
v:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
	m.StepsLeft = f
	return
k:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	z = ai
	goto l
m:
	ak = m.G0
	A = ak - 16
	m.G0 = A
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	am = *(*int32)(unsafe.Add(a, uint32(B+36)))
	C = base.B2i32(al != am)
	g = A
	j = B
	goto n
o:
	if C != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+20)))
	p = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	bi = *(*int64)(unsafe.Add(a, uint32(p+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(p+4)))
	D = base.I32_wrap_i64(int64(uint64(bi*base.I64_extend_i32_u(e-ao)) >> 48))
	ap = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(D)>>3)&8188+60)))
	if int32(uint32(ap)>>(uint(D)%32))&1 != 0 {
		goto c
	}
	bj = *(*int64)(unsafe.Add(a, uint32(j+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(j+4)))
	E = base.I32_wrap_i64(int64(uint64(bj*base.I64_extend_i32_u(d-aq)) >> 48))
	ar = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(E)>>3)&8188+316)))
	if int32(uint32(ar)>>(uint(E)%32))&1 != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	F = as & 31
w:
	switch F {
	case 0:
		I = 16930049
		goto e
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	case 9:
		goto F
	case 10:
		goto G
	case 11:
		goto H
	case 12:
		goto I
	case 13:
		goto J
	case 14:
		goto K
	case 15:
		goto L
	default:
	case 17:
		goto M
	case 18:
		goto N
	case 19:
		goto O
	case 20:
		goto P
	case 21:
		goto Q
	case 22:
		goto R
	case 26:
		goto S
	case 28:
		goto T
	case 29:
		goto U
	case 30:
		goto V
	}
	b = 16837158
a:
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	J = av & 31
W:
	switch J {
	case 0:
		N = 16930049
		goto g
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	case 8:
		goto ae
	case 9:
		goto af
	case 10:
		goto ag
	case 11:
		goto ah
	case 12:
		goto ai
	case 13:
		goto aj
	case 14:
		goto ak
	case 15:
		goto al
	default:
	case 17:
		goto am
	case 18:
		goto an
	case 19:
		goto ao
	case 20:
		goto ap
	case 21:
		goto aq
	case 22:
		goto ar
	case 26:
		goto as
	case 28:
		goto at
	case 29:
		goto au
	case 30:
		goto av
	}
	c = 16837158
b:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	ay = *(*int32)(unsafe.Add(a, _consts[64]))
	s = ay
	goto p
e:
	b = I
	goto a
aw:
	au = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[65])))
	I = au
	goto e
d:
	q = base.I32_rotl(e, int32(31))
	if base.B2i32(uint32(q) <= 5)&(int32(base.Ui32(int32(43))>>(uint(q)%32))&1) != 0 {
		goto aw
	}
	F = e&1 | 20
	goto w
I:
	if e == 0 {
		goto ax
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+16)))
	G = *(*int32)(unsafe.Add(a, uint32(at&-2)))
	if G != 0 {
		goto ay
	}
	H = 16937949
az:
	b = H
	goto a
U:
	b = 16930895
	goto a
V:
	b = 16936521
	goto a
T:
	b = 16918474
	goto a
S:
	b = 16922946
	goto a
R:
	b = 16928763
	goto a
Q:
	b = 16925460
	goto a
P:
	b = 16925686
	goto a
O:
	b = 16929653
	goto a
N:
	b = 16929284
	goto a
M:
	b = 16926050
	goto a
L:
	b = 16926758
	goto a
K:
	b = 16914471
	goto a
J:
	b = 16927518
	goto a
H:
	b = 16930603
	goto a
G:
	b = 16925469
	goto a
F:
	b = 16917447
	goto a
E:
	b = 16927486
	goto a
D:
	b = 16914181
	goto a
C:
	b = 16922629
	goto a
B:
	b = 16927898
	goto a
A:
	b = 16917587
	goto a
z:
	b = 16930526
	goto a
y:
	b = 16918418
	goto a
x:
	b = 16917571
	goto a
ax:
	b = 16937949
	goto a
ay:
	H = G
	goto az
g:
	c = N
	goto b
aA:
	ax = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[65])))
	N = ax
	goto g
f:
	r = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(r) <= 5)&(int32(base.Ui32(int32(43))>>(uint(r)%32))&1) != 0 {
		goto aA
	}
	J = d&1 | 20
	goto W
ai:
	if d == 0 {
		goto aB
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	K = *(*int32)(unsafe.Add(a, uint32(aw&-2)))
	if K != 0 {
		goto aC
	}
	L = 16937949
aD:
	c = L
	goto b
au:
	c = 16930895
	goto b
av:
	c = 16936521
	goto b
at:
	c = 16918474
	goto b
as:
	c = 16922946
	goto b
ar:
	c = 16928763
	goto b
aq:
	c = 16925460
	goto b
ap:
	c = 16925686
	goto b
ao:
	c = 16929653
	goto b
an:
	c = 16929284
	goto b
am:
	c = 16926050
	goto b
al:
	c = 16926758
	goto b
ak:
	c = 16914471
	goto b
aj:
	c = 16927518
	goto b
ah:
	c = 16930603
	goto b
ag:
	c = 16925469
	goto b
af:
	c = 16917447
	goto b
ae:
	c = 16927486
	goto b
ad:
	c = 16914181
	goto b
ac:
	c = 16922629
	goto b
ab:
	c = 16927898
	goto b
aa:
	c = 16917587
	goto b
Z:
	c = 16930526
	goto b
Y:
	c = 16918418
	goto b
X:
	c = 16917571
	goto b
aB:
	c = 16937949
	goto b
aC:
	L = K
	goto aD
q:
	P = 0
	aA = m.G1
	if aA == 2 {
		goto aE
	}
	t = s
	u = 17000317
	l = g
	Q = P
aF:
	aJ = m.G1
	if aJ == 2 {
		goto aG
	}
	R = P
aH:
	aQ = m.G1
	if aQ == 0 {
		goto aI
	}
	w = Q
aJ:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(R == S) != 0 {
		goto aK
	}
aL:
	aV = m.G1
	if aV == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = m.G1
	if a5 == 1 {
		goto v
	}
	goto r
aE:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = aF
	u = aG
	l = aH
	Q = aI
	goto aF
aN:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	goto h
aG:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aP
	goto aH
aI:
	aR = m.G0
	v = aR - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	w = v
	goto aJ
aK:
	m.StepsLeft = f - 1
	aT = Fn9677(m, t, u, l)
	a = m.M
	f = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto aN
	}
	goto aL
aM:
	m.G0 = w + 16
	goto h
s:
	T = h + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a7 + 1
	goto c
t:
	m.G0 = g + 16
	goto u
}
func Fn4720(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, C, D, E, F, G, H, c, I, J, K, L, N, O, P int32
	var p, Q, l, q, e, r, s, t, d, f, g, h, u, R, n, v int32
	var i, j, o, S, T, U, w, x, V, W, y, X, Y, z, Z, aa int32
	var ab, ac, ad, ae, A, af, ag, ah, ai, aj int32
	var ak int64
	k = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	c = l0
e:
	I = m.G1
	if I == 2 {
		goto f
	}
	p = k
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
i:
	W = m.G1
	y = 0
	if base.B2i32(W == y)|base.B2i32(p == y) != 0 {
		goto j
	}
	z = c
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
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	c = H
	goto e
m:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + A
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = c
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + A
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
	p = P
	goto g
h:
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&-33519616 != 0 {
		goto a
	}
	q = 15
	e = int32(uint32(l)>>20) & q
	r = int32(uint32(l)>>16) & q
	if e == r {
		goto a
	}
	if e == 0 {
		goto b
	}
	s = c + 20
	t = c + 16
	d = k
	f = k
	g = 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = f + 1
	u = f + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if R != 0 {
		x = d
		goto c
	}
	if uint32(h) < uint32(d) {
		goto o
	}
	n = h
p:
	if uint32(e) <= uint32(n) {
		goto b
	}
	if uint32(g) < uint32(d) {
		goto q
	}
	v = g
r:
	i = s + v<<3
	j = n
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = j + t
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if S != 0 {
		goto t
	}
	w = j + 1
	if uint32(w) < uint32(e) {
		i = i + 8
		j = w
		goto s
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V&-15728641 | r<<20
a:
	goto i
c:
	if e != h {
		d = x
		f = h
		g = g + 1
		goto n
	}
	goto b
o:
	n = d
	goto p
q:
	v = d
	goto r
t:
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(s+f<<3))) = ak
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(i))) = 10
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(U)
	x = j + 1
	goto c
j:
	m.StepsLeft = b - 1
	X = Fn6077(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto m
	}
	z = X
	goto k
l:
	m.StepsLeft = b
	return z
}
func Fn4747(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ao, ap, aq, ar, as, n, at, au, av, aw, d, H, I, J, ax int32
	var ay, az, aA, aB, aC, aD, o, aE, K, aF, p, aG, aH, L, q, f int32
	var r, aI, N, s, aJ, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT int32
	var h, t, u, O, P, Q, aU, aV, aW, aX, aY, aZ, a0, A, a1, a2 int32
	var v, R, S, a3, a4, a5, w, k, B, a6, T, U, a7, a8, c, a9 int32
	var ba, V, i, C, x, D, bb, W, X, Y, Z, bc, aa, ab, ac, ad int32
	var ae, bd, af, be, bf, ag, ah, ai, aj, ak, bg, bh, bi, bj, bk, bl int32
	var j, bm, bn, bo, al, bp, e, bq, y, br, bs, am, bt, bu, bv, bw int32
	var bx, an, by, E, F, G, bz, bA, bB, bC, bD, bE, z, bF, bG, bH int32
	l = 0
	ao = m.G1
	if ao == 2 {
		goto g
	}
	d = l0
	H = l
	I = l
	J = l
h:
	ax = m.G1
	if ax == 2 {
		goto i
	}
	o = l
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	q = H
	f = I
	r = J
l:
	aI = m.G1
	N = 0
	if base.B2i32(aI == N)|base.B2i32(o == N) != 0 {
		goto m
	}
	e = q
n:
	bq = m.G1
	if bq == 0 {
		goto o
	}
	y = r
p:
	br = m.G1
	if br == 0 {
		goto q
	}
r:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
a:
	bu = m.G1
	if bu == 0 {
		goto t
	}
u:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
	an = d
w:
	by = m.G1
	if by == 0 {
		goto x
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
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = at
	H = aw
	I = au
	J = av
	goto h
b:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = G
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = F
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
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
	o = aD
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K&32768 == 0 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+28)))
	p = aF
z:
	aG = *(*int32)(unsafe.Add(a, _consts[28]))
	aH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if 4 < uint32(p) {
		goto d
	}
	if uint32(p) <= 2 {
		goto d
	}
	L = p<<3 + 20
A:
	q = L
	f = aH
	r = aG
	goto l
y:
	p = int32(uint32(K)>>16) & 15
	goto z
d:
	L = 40
	goto A
m:
	s = 0
	aJ = m.G1
	if aJ == 2 {
		goto B
	}
	h = r
	t = 8
	u = q
	O = s
	P = s
	Q = s
C:
	aU = m.G1
	if aU == 2 {
		goto D
	}
	A = s
E:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
	w = O
	k = P
	B = Q
G:
	a6 = m.G1
	T = 0
	if base.B2i32(a6 == T)|base.B2i32(A == T) != 0 {
		goto H
	}
	c = u
I:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if c&3 != 0 {
		C = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i&31 != 26 {
		C = i
		goto c
	}
	if i&127002 == 53274 {
		C = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i & -131078
	X = i
	Y = V
	Z = k
K:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	aa = X
	ab = Y
	ac = Z
	ad = base.B2i32(bc&64 == 0)
L:
	if ad != 0 {
		goto M
	}
	ae = 1
N:
	if ae != 0 {
		goto O
	}
P:
	bf = m.G1
	if bf == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G1
	if bp == 1 {
		E = q
		F = r
		G = 0
		goto b
	}
	e = al
	goto n
B:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aO
	t = aT
	u = aP
	O = aQ
	P = aR
	Q = aS
	goto C
f:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ak
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	al = 0
	goto e
D:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	A = a0
	goto E
F:
	a2 = m.G0
	v = a2 - 16
	m.G0 = v
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = R
	S = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(R+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+S)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+328)))
	w = v
	k = a5
	B = v + S
	goto G
H:
	U = 1
	m.StepsLeft = b - 1
	a7 = Fn4460(m, k, h, t, U, u, B)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == U {
		ag = h
		ah = t
		ai = u
		aj = k
		ak = 0
		goto f
	}
	c = a7
	goto I
J:
	aa = h
	ab = t
	ac = k
	ad = h
	goto L
c:
	x = int32(uint32(V-12) >> 2)
	D = 127
	bb = base.B2i32(uint32(x) < uint32(D))
	if uint32(x) < uint32(D) {
		goto R
	}
	W = D
S:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = W<<19 | 1610612736
	X = C
	Y = x
	Z = bb
	goto K
R:
	W = x
	goto S
M:
	ae = a9
	goto N
O:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(A == 1) != 0 {
		goto T
	}
U:
	goto P
T:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	be = m.G1
	if be == af {
		ag = aa
		ah = ab
		ai = c
		aj = ac
		ak = af
		goto f
	}
	goto U
Q:
	m.G0 = w + 16
	al = c
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = f
	y = base.B2i32(f == 0)
	goto p
q:
	if y != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn4467(m, e, f)
	a = m.M
	b = m.StepsLeft
	am = 1
	bt = m.G1
	if bt == am {
		E = e
		F = y
		G = am
		goto b
	}
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	goto u
v:
	m.StepsLeft = b - 1
	bw = Fn4746(m, e, d)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		E = e
		F = y
		G = 2
		goto b
	}
	an = bw
	goto w
x:
	m.StepsLeft = b
	return an
}
func Fn4841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ae, af, ag, ah, ai, j, aj, ak, al, am, v, g, c, P, an int32
	var ao, ap, aq, ar, as, at, k, au, av, d, Q, aw, R, w, S, ax int32
	var ay, l, h, n, az, x, y, o, z, aA, T, A, aB, U, aC, aD int32
	var V, p, q, aE, B, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO int32
	var aP, C, D, E, r, W, X, aQ, aR, aS, aT, aU, aV, aW, Y, aX int32
	var aY, F, Z, G, H, aZ, aa, a0, a1, ab, a2, a3, a4, a5, a6, a7 int32
	var a8, f, a9, ba, bb, ac, ad, bc, I, bd, s, t, i, be, bf, bg int32
	var J, K, L, N, bh, bi, bj, bk, bl, bm, u, bn, bo, bp int32
	O = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	v = l0
	g = l1
	c = l2
	P = O
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	k = O
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	h = v
	n = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	o = h
	z = g
k:
	aA = m.G1
	if o != 0 {
		goto l
	}
	T = 1
m:
	A = 0
	aB = m.G1
	if base.B2i32(aB == A)|base.B2i32(k == A) != 0 {
		goto n
	}
	U = A
o:
	if U != 0 {
		goto p
	}
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	p = o
	q = z
s:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	I = c
u:
	bd = m.G1
	if bd == 0 {
		goto v
	}
	s = p
	t = q
	i = I
a:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bg = m.G1
	if bg == 0 {
		goto y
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
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = aj
	g = am
	c = ak
	P = al
	goto e
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = N
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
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
	k = at
	goto g
h:
	av = m.G0
	d = av - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aw = m.G0
	R = 16
	w = aw - R
	m.G0 = w
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	ay = Fn8588(m, ax)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + R
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(base.B2i32(base.B2i32(ay != Q) != l))
	h = base.B2i32(c == l)
	n = d
	goto i
j:
	if h != 0 {
		s = h
		t = g
		i = c
		goto a
	}
	if c&3 != 0 {
		s = h
		t = g
		i = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x & 2048
	if y != 0 {
		s = x
		t = y
		i = c
		goto a
	}
	o = base.B2i32(x&16415 != 16389)
	z = y
	goto k
l:
	T = aA
	goto m
n:
	U = T
	goto o
p:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		J = o
		K = z
		L = c
		N = 0
		goto b
	}
	goto q
r:
	V = n + 12
	p = V
	q = V
	goto s
t:
	B = 0
	aF = m.G1
	if aF == 2 {
		goto z
	}
	C = 2758
	D = p
	E = 2759
	r = q
	W = B
	X = B
A:
	aQ = m.G1
	if aQ == 2 {
		goto B
	}
	Y = B
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	G = W
	H = X
E:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(Y == aa) != 0 {
		goto F
	}
	ab = r
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 1
	bc = m.G1
	if bc == ad {
		J = p
		K = q
		L = c
		N = ad
		goto b
	}
	I = ac
	goto u
z:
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
	C = aK
	D = aL
	E = aM
	r = aN
	W = aP
	X = aO
	goto A
I:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
	ac = 0
	goto c
B:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	Y = aW
	goto C
D:
	aY = m.G0
	F = aY - 16
	m.G0 = F
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Z
	G = Z
	H = F
	goto E
F:
	m.StepsLeft = b - 1
	a0 = Fn4149(m, G, C, D, E, r)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto I
	}
	ab = a0
	goto G
H:
	m.G0 = H + 16
	ac = ab
	goto c
v:
	m.G0 = n + 32
	m.StepsLeft = b
	return I
w:
	m.StepsLeft = b - 1
	Fn4103(m, i)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		J = s
		K = t
		L = i
		N = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4847(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, L, N, O, P, Q, r, R, S, T, b, z, e, U, V, W int32
	var X, Y, Z, aa, h, ab, f, ac, i, j, d, ad, A, ae, B, af int32
	var ag, ah, C, k, ai, aj, ak, s, l, D, E, al, F, am, an, n int32
	var ao, G, H, I, ap, J, t, K, aq, g, o, p, ar, as, at, u int32
	var v, w, x, au, av, aw, ax, ay, az, y, aA, aB, aC int32
	q = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	b = l0
	z = q
	e = q
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	h = q
f:
	ab = m.G1
	if ab != 0 {
		goto g
	}
	f = base.B2i32(b == 0)
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	j = f
	d = e
j:
	ad = m.G1
	if d != 0 {
		goto k
	}
	A = 1
l:
	if A != 0 {
		goto m
	}
	k = j
n:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto o
	}
	if k&32768 != 0 {
		goto p
	}
	s = int32(uint32(k)>>16) & 15
q:
	l = s
	D = base.B2i32(s == 0)
r:
	if D != 0 {
		goto s
	}
	E = 1
t:
	if E != 0 {
		goto u
	}
	I = d
v:
	ap = m.G1
	if ap != 0 {
		goto w
	}
	J = 2
x:
	t = J
	K = I
y:
	aq = m.G1
	if aq == 0 {
		goto z
	}
	g = t
	o = l
	p = K
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	at = m.G1
	if at == 0 {
		goto C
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
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	T = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b = R
	z = S
	e = T
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = x
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
	m.StepsLeft = c
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = aa
	goto f
g:
	f = z
	goto h
i:
	if f != 0 {
		g = b
		o = f
		p = e
		goto a
	}
	if b&3 != 0 {
		g = b
		o = f
		p = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i&2048 != 0 {
		g = b
		o = i
		p = e
		goto a
	}
	j = i
	d = base.B2i32(i&16415 != 16389)
	goto j
k:
	A = ad
	goto l
m:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(h == B) != 0 {
		goto D
	}
E:
	ag = m.G1
	if ag != 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	C = ah
G:
	k = C
	goto n
D:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	af = m.G1
	if af == 1 {
		u = b
		v = j
		w = d
		x = 0
		goto b
	}
	goto E
F:
	C = j
	goto G
o:
	l = k
	D = d
	goto r
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b+28)))
	s = ak
	goto q
s:
	E = ai
	goto t
u:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
I:
	an = m.G1
	if an == 0 {
		goto J
	}
	H = d
K:
	I = H
	goto v
H:
	m.StepsLeft = c - 1
	Fn4734(m, b, 2764, b)
	a = m.M
	c = m.StepsLeft
	F = 1
	am = m.G1
	if am == F {
		u = b
		v = l
		w = d
		x = F
		goto b
	}
	goto I
J:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n&32768 == 0 {
		goto L
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+28)))
	G = ao
M:
	if G != l {
		t = b
		K = n
		goto y
	}
	H = n
	goto K
L:
	G = int32(uint32(n)>>16) & 15
	goto M
w:
	J = b
	goto x
z:
	m.StepsLeft = c
	return t
A:
	m.StepsLeft = c - 1
	Fn4103(m, g)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = g
		v = o
		w = p
		x = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, ah, ai, aj, ak, al, F, am, an, ao, S, c, i, ap, aq, ar int32
	var as, at, au, av, r, aw, j, ax, s, T, ay, U, t, G, az, V int32
	var u, aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, f, l, W, X int32
	var Y, aK, aL, aM, aN, aO, aP, aQ, n, aR, aS, aT, aU, Z, v, d int32
	var w, H, aV, aa, aW, aX, e, aY, o, aZ, a0, ab, a1, a2, ac, I int32
	var a3, a4, a5, x, a6, a7, a8, y, z, A, B, a9, ba, bb, bc, bd int32
	var be, p, bf, bg, bh, ad, bi, g, bj, J, bk, ae, h, C, bl, bm int32
	var bn, af, bo, ag, K, bp, bq, D, q, E, br, bs, bt, L, N, O int32
	var P, bu, bv, bw, bx, by, bz, Q, bA, bB, bC int32
	R = 0
	ah = m.G1
	if ah == 2 {
		goto h
	}
	S = l0
	c = l1
	i = R
i:
	ap = m.G1
	if ap == 2 {
		goto j
	}
	r = R
k:
	aw = m.G1
	if aw != 0 {
		goto l
	}
	j = base.B2i32(c == 0)
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	t = j
	G = i
o:
	az = m.G1
	V = 0
	if base.B2i32(az == V)|base.B2i32(r == V) != 0 {
		goto p
	}
	g = t
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	h = c
	C = G
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
u:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	ag = h
w:
	K = ag
e:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	D = g
	q = K
	E = C
b:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 2) != 0 {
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
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	an = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+4))
	S = am
	c = ao
	i = an
	goto i
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = P
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	m.StepsLeft = b
	return 0
j:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	r = av
	goto k
l:
	j = S
	goto m
n:
	if j != 0 {
		D = j
		q = c
		E = i
		goto b
	}
	if c&3 != 0 {
		D = j
		q = c
		E = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&31 != 8 {
		D = s
		q = c
		E = i
		goto b
	}
	T = s & 32768
	if T != 0 {
		goto B
	}
	U = int32(uint32(s)>>16) & 15
C:
	t = U
	G = T
	goto o
B:
	ay = *(*int32)(unsafe.Add(a, uint32(c+28)))
	U = ay
	goto C
p:
	u = 0
	aA = m.G1
	if aA == 2 {
		goto D
	}
	f = c
	l = t
	W = u
	X = u
	Y = u
E:
	aK = m.G1
	if aK == 2 {
		goto F
	}
	n = u
G:
	aR = m.G1
	if aR == 0 {
		goto H
	}
	v = l
	d = W
	w = X
	H = Y
I:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(n == aa) != 0 {
		goto J
	}
	e = v
K:
	aY = m.G1
	if aY == 0 {
		goto L
	}
	o = w
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
O:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(n == 1) != 0 {
		goto P
	}
d:
	a2 = m.G1
	if a2 == 0 {
		goto Q
	}
	I = d
R:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
	x = I
T:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
V:
	a8 = m.G1
	if a8 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = m.G1
	if bi == 1 {
		L = t
		N = c
		O = G
		P = 0
		goto c
	}
	g = ad
	goto q
D:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = aF
	l = aJ
	W = aG
	X = aH
	Y = aI
	goto E
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = B
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = H
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	ad = 0
	goto f
F:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	n = aQ
	goto G
H:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aT = Fn6057(m, f)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if 4 < uint32(l) {
		goto g
	}
	if uint32(l) <= 2 {
		goto g
	}
	Z = l<<3 + 20
X:
	v = Z
	d = aU
	w = aS&16384 | 8
	H = aT
	goto I
g:
	Z = 40
	goto X
J:
	m.StepsLeft = b - 1
	aW = Fn4463(m, H, w, v)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		y = v
		z = d
		A = w
		B = 0
		goto a
	}
	e = aW
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
	o = base.B2i32(d == 0)
	goto M
N:
	if o != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn4467(m, e, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a1 = m.G1
	if a1 == ab {
		y = e
		z = d
		A = o
		B = ab
		goto a
	}
	goto d
Q:
	ac = e + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	I = ac
	goto R
S:
	m.StepsLeft = b - 1
	a4 = Fn4746(m, e, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		y = e
		z = I
		A = o
		B = 2
		goto a
	}
	x = a4
	goto T
U:
	m.StepsLeft = b - 1
	Fn8509(m, x, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		y = e
		z = x
		A = o
		B = 3
		goto a
	}
	goto V
W:
	ad = x
	goto f
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J&32768 == 0 {
		goto Y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ae = bk
Z:
	h = ae
	C = base.B2i32(J&16777216 == 0)
	goto s
Y:
	ae = int32(uint32(J)>>16) & 15
	goto Z
t:
	if C != 0 {
		K = h
		goto e
	}
	if h != 0 {
		K = h
		goto e
	}
	goto u
v:
	m.StepsLeft = b - 1
	bn = Fn4792(m, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	bo = m.G1
	if bo == af {
		L = g
		N = h
		O = C
		P = af
		goto c
	}
	ag = bn
	goto w
x:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bq | 8192
	m.StepsLeft = b
	return g
y:
	m.StepsLeft = b - 1
	Fn3996(m, q, 8)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		L = D
		N = q
		O = E
		P = 2
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4911(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, au, av, aw, ax, ay, x, az, aA, aB, c, T, U, aC, aD, aE int32
	var aF, aG, aH, aI, f, aJ, V, y, g, aK, aL, i, aM, W, aN, aO int32
	var aP, aQ, aR, X, aS, aT, j, z, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var Y, a2, a3, Z, a4, a5, a6, a7, a8, a9, ba, aa, bb, bc, bd, ab int32
	var be, A, bf, ac, k, ad, bg, l, B, C, bh, ae, bi, bj, n, h int32
	var af, bk, ag, ah, ai, aj, o, ak, D, bl, al, bm, p, q, bn, bo int32
	var bp, bq, br, bs, E, bt, bu, bv, F, G, H, bw, bx, by, bz, bA int32
	var bB, bC, bD, am, bE, bF, bG, bH, bI, bJ, bK, bL, I, bM, bN, bO int32
	var bP, r, an, ao, bQ, J, bR, bS, bT, bU, bV, d, bW, bX, bY, bZ int32
	var b0, b1, K, L, N, O, ap, aq, b2, b3, b4, b5, b6, b7, b8, ar int32
	var b9, ca, P, as, Q, R, cb, at, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, e, cl, cm, cn, co, s, t, u, v, cp, cq, cr, cs, ct, cu int32
	var S, cv, cw, cx int32
	_, _ = bE, cc
	w = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	c = l0
	T = w
	U = w
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	f = w
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	y = T
	g = U
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	i = y
l:
	aM = m.G1
	W = 0
	if base.B2i32(aM == W)|base.B2i32(f == W) != 0 {
		goto m
	}
	A = i
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	l = c
	B = A
	C = g
p:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	n = l
	h = B
	af = C
t:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	ai = h
	aj = af
v:
	o = n
	ak = ai
	D = aj
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	p = ak
	q = D
y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	r = o
	an = p
	ao = q
B:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 12
	ay = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = az
	T = aB
	U = aA
	goto f
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = v
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(S))) = s
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = u
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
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
	f = aI
	goto h
i:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	y = V
	g = base.B2i32(uint32(V) < 4261412864)
	goto j
k:
	if g != 0 {
		n = c
		h = y
		af = g
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, _consts[66]))
	i = aL
	goto l
m:
	aN = m.G1
	if aN == 2 {
		goto E
	}
	j = c
	z = i
F:
	aU = m.G1
	aV = m.G1
	if aV == 2 {
		goto G
	}
	Y = 0
H:
	if base.B2i32(aU == 0)|base.B2i32(Y == 0) != 0 {
		goto I
	}
	Z = j
J:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	be = m.G1
	if be == 1 {
		s = c
		t = i
		u = g
		v = 0
		goto a
	}
	A = ab
	goto n
E:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	aT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j = aS
	z = aT
	goto F
L:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = z
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 8
	ab = 0
	goto b
G:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	Y = a1
	goto H
I:
	m.StepsLeft = b - 1
	a2 = Fn8485(m, j, z, 2)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto L
	}
	Z = a2
	goto J
K:
	ab = Z
	goto b
o:
	ac = 1
	k = A>>(uint(ac)%32) + ac
	ad = base.B2i32(uint32(k) < 1073741824)
	if uint32(k) < 1073741824 {
		o = c
		ak = ad
		D = k
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, _consts[67]))
	l = bg
	B = ad
	C = k
	goto p
q:
	m.StepsLeft = b - 1
	Fn3993(m, l, 16806117, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bi = m.G1
	if bi == ae {
		s = l
		t = B
		u = C
		v = ae
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(n))) = h + 33554432
	ag = 127
	ah = base.B2i32(uint32(h) < 4227858432)
	if uint32(h) < 4227858432 {
		r = n
		an = ah
		ao = ag
		goto B
	}
	ai = ah
	aj = ag
	goto v
x:
	al = 1
	bm = *(*int32)(unsafe.Add(a, _consts[66]))
	p = bm
	q = D<<(uint(al)%32) | al
	goto y
z:
	bo = m.G1
	if bo == 2 {
		goto M
	}
	F = o
	G = p
	H = q
N:
	bw = m.G1
	bx = m.G1
	if bx == 2 {
		goto O
	}
	am = 0
P:
	if base.B2i32(bw == 0)|base.B2i32(am == 0) != 0 {
		goto Q
	}
c:
	bP = m.G1
	if bP == 1 {
		s = o
		t = p
		u = q
		v = 2
		goto a
	}
	goto A
M:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	bu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = bt
	G = bu
	H = bv
	goto N
R:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	goto c
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	am = bD
	goto P
Q:
	m.StepsLeft = b - 1
	bE = Fn8501(m, F, G, H)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto R
	}
	goto c
C:
	J = 0
	bR = m.G1
	if bR == 2 {
		goto S
	}
	K = 2777
	L = r
	N = 2618
	O = r
	ap = J
	aq = J
T:
	b2 = m.G1
	if b2 == 2 {
		goto U
	}
	ar = J
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	Q = ap
	R = aq
X:
	cb = m.G1
	at = 0
	if base.B2i32(cb == at)|base.B2i32(ar == at) != 0 {
		goto Y
	}
Z:
	ce = m.G1
	if ce == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	co = m.G1
	if co == 1 {
		s = r
		t = an
		u = ao
		v = 3
		goto a
	}
	goto D
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 24
	bV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	K = bW
	L = bX
	N = bY
	O = bZ
	ap = b1
	aq = b0
	goto T
ab:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	goto d
U:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ar = b8
	goto V
W:
	ca = m.G0
	P = ca - 16
	m.G0 = P
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = as
	Q = as
	R = P
	goto X
Y:
	m.StepsLeft = b - 1
	cc = Fn4149(m, Q, K, L, N, O)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ab
	}
	goto Z
aa:
	m.G0 = R + 16
	goto d
}
func Fn4985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ai, aj, ak, al, am, l, an, ao, ap, aq, O, c, f, g, ar int32
	var as, at, au, av, aw, ax, n, ay, e, az, aA, P, Q, x, h, i int32
	var aB, o, y, z, aC, R, aD, aE, S, aF, T, aG, U, A, V, W int32
	var X, B, p, aH, C, aI, aJ, aK, aL, aM, D, aN, aO, aP, j, Y int32
	var Z, aQ, aR, aS, aT, aU, aV, aW, aa, aX, ab, aY, q, r, aZ, ac int32
	var E, a0, a1, d, a2, F, ad, a3, ae, af, a4, a5, a6, a7, a8, a9 int32
	var G, ba, bb, bc, ag, ah, bd, H, be, s, k, t, u, bf, bg, bh int32
	var I, J, K, L, N, bi, bj, bk, bl, bm, bn, v, bo, bp, bq int32
	w = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	O = l0
	c = l1
	f = w
	g = w
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	n = w
g:
	ay = m.G1
	if ay != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	x = e
	h = f
	i = g
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	z = x
m:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(n == R) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	S = z
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	B = S
	p = c
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	H = B
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	s = H
	k = p
	t = h
	u = i
a:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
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
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = an
	c = aq
	f = ao
	g = ap
	goto e
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = N
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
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
	n = ax
	goto g
h:
	e = O
	goto i
j:
	if e != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	if c&3 != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	x = Q
	h = P
	i = Q
	goto k
l:
	o = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17969248 {
		S = o
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto z
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, i, 17969248)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		I = z
		J = c
		K = h
		L = i
		N = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = c + 20
	if h&1 != 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aG
B:
	A = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 0
	W = base.B2i32(A+1073741824 < V)
	if W == V {
		goto C
	}
	B = W
	p = A
	goto s
A:
	U = T
	goto B
C:
	X = 1
	m.StepsLeft = b
	return A<<(uint(X)%32) | X
t:
	C = 0
	aI = m.G1
	if aI == 2 {
		goto D
	}
	j = p
	Y = C
	Z = C
E:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	aa = C
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	q = Y
	r = Z
I:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(aa == ac) != 0 {
		goto J
	}
	d = q
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bd = m.G1
	if bd == ah {
		I = B
		J = p
		K = h
		L = i
		N = ah
		goto b
	}
	H = ag
	goto u
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	j = aN
	Y = aO
	Z = aP
	goto E
M:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	ag = 0
	goto c
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aa = aW
	goto G
H:
	ab = j >> 31
	aY = *(*int32)(unsafe.Add(a, _consts[68]))
	q = aY
	r = ab ^ j - ab
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	a0 = Fn3252(m, q, E, E)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == E {
		goto M
	}
	d = a0
	goto K
L:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = r
	ae = F
	af = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if j < 0 {
		goto P
	}
Q:
	ag = d
	goto c
N:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = r
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Q
v:
	m.StepsLeft = b
	return H
w:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16842424)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		I = s
		J = k
		K = t
		L = u
		N = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ai, aj, ak, al, am, l, an, ao, ap, aq, O, c, f, g, ar int32
	var as, at, au, av, aw, ax, n, ay, e, az, aA, P, Q, x, h, i int32
	var aB, o, y, z, aC, R, aD, aE, S, aF, T, aG, U, A, V, W int32
	var X, B, p, aH, C, aI, aJ, aK, aL, aM, D, aN, aO, aP, j, Y int32
	var Z, aQ, aR, aS, aT, aU, aV, aW, aa, aX, ab, aY, q, r, aZ, ac int32
	var E, a0, a1, d, a2, F, ad, a3, ae, af, a4, a5, a6, a7, a8, a9 int32
	var G, ba, bb, bc, ag, ah, bd, H, be, s, k, t, u, bf, bg, bh int32
	var I, J, K, L, N, bi, bj, bk, bl, bm, bn, v, bo, bp, bq int32
	w = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	O = l0
	c = l1
	f = w
	g = w
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	n = w
g:
	ay = m.G1
	if ay != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	x = e
	h = f
	i = g
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	z = x
m:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(n == R) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	S = z
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	B = S
	p = c
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	H = B
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	s = H
	k = p
	t = h
	u = i
a:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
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
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = an
	c = aq
	f = ao
	g = ap
	goto e
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = N
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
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
	n = ax
	goto g
h:
	e = O
	goto i
j:
	if e != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	if c&3 != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	x = Q
	h = P
	i = Q
	goto k
l:
	o = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17969248 {
		S = o
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto z
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, i, 17969248)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		I = z
		J = c
		K = h
		L = i
		N = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = c + 20
	if h&1 != 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aG
B:
	A = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = 0
	W = base.B2i32(A+1073741824 < V)
	if W == V {
		goto C
	}
	B = W
	p = A
	goto s
A:
	U = T
	goto B
C:
	X = 1
	m.StepsLeft = b
	return A<<(uint(X)%32) | X
t:
	C = 0
	aI = m.G1
	if aI == 2 {
		goto D
	}
	j = p
	Y = C
	Z = C
E:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	aa = C
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	q = Y
	r = Z
I:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(aa == ac) != 0 {
		goto J
	}
	d = q
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bd = m.G1
	if bd == ah {
		I = B
		J = p
		K = h
		L = i
		N = ah
		goto b
	}
	H = ag
	goto u
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	j = aN
	Y = aO
	Z = aP
	goto E
M:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	ag = 0
	goto c
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aa = aW
	goto G
H:
	ab = j >> 31
	aY = *(*int32)(unsafe.Add(a, _consts[68]))
	q = aY
	r = ab ^ j - ab
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	a0 = Fn3252(m, q, E, E)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == E {
		goto M
	}
	d = a0
	goto K
L:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = r
	ae = F
	af = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if j < 0 {
		goto P
	}
Q:
	ag = d
	goto c
N:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = r
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Q
v:
	m.StepsLeft = b
	return H
w:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16842424)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		I = s
		J = k
		K = t
		L = u
		N = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ai, aj, ak, al, am, l, an, ao, ap, aq, O, c, f, g, ar int32
	var as, at, au, av, aw, ax, n, ay, e, az, aA, P, Q, x, h, i int32
	var aB, o, y, z, aC, R, aD, aE, S, aF, T, aG, U, A, V, W int32
	var X, B, p, aH, C, aI, aJ, aK, aL, aM, D, aN, aO, aP, j, Y int32
	var Z, aQ, aR, aS, aT, aU, aV, aW, aa, aX, ab, aY, q, r, aZ, ac int32
	var E, a0, a1, d, a2, F, ad, a3, ae, af, a4, a5, a6, a7, a8, a9 int32
	var G, ba, bb, bc, ag, ah, bd, H, be, s, k, t, u, bf, bg, bh int32
	var I, J, K, L, N, bi, bj, bk, bl, bm, bn, v, bo, bp, bq int32
	w = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	O = l0
	c = l1
	f = w
	g = w
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	n = w
g:
	ay = m.G1
	if ay != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	x = e
	h = f
	i = g
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	z = x
m:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(n == R) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	S = z
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	B = S
	p = c
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	H = B
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	s = H
	k = p
	t = h
	u = i
a:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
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
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = an
	c = aq
	f = ao
	g = ap
	goto e
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = N
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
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
	n = ax
	goto g
h:
	e = O
	goto i
j:
	if e != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	if c&3 != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	x = Q
	h = P
	i = Q
	goto k
l:
	o = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17969248 {
		S = o
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto z
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, i, 17969248)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		I = z
		J = c
		K = h
		L = i
		N = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = c + 20
	if h&1 != 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aG
B:
	A = *(*int32)(unsafe.Add(a, uint32(U+8)))
	V = 0
	W = base.B2i32(A+1073741824 < V)
	if W == V {
		goto C
	}
	B = W
	p = A
	goto s
A:
	U = T
	goto B
C:
	X = 1
	m.StepsLeft = b
	return A<<(uint(X)%32) | X
t:
	C = 0
	aI = m.G1
	if aI == 2 {
		goto D
	}
	j = p
	Y = C
	Z = C
E:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	aa = C
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	q = Y
	r = Z
I:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(aa == ac) != 0 {
		goto J
	}
	d = q
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bd = m.G1
	if bd == ah {
		I = B
		J = p
		K = h
		L = i
		N = ah
		goto b
	}
	H = ag
	goto u
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	j = aN
	Y = aO
	Z = aP
	goto E
M:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	ag = 0
	goto c
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aa = aW
	goto G
H:
	ab = j >> 31
	aY = *(*int32)(unsafe.Add(a, _consts[68]))
	q = aY
	r = ab ^ j - ab
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	a0 = Fn3252(m, q, E, E)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == E {
		goto M
	}
	d = a0
	goto K
L:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = r
	ae = F
	af = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if j < 0 {
		goto P
	}
Q:
	ag = d
	goto c
N:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = r
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Q
v:
	m.StepsLeft = b
	return H
w:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16842424)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		I = s
		J = k
		K = t
		L = u
		N = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4988(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ai, aj, ak, al, am, l, an, ao, ap, aq, O, c, f, g, ar int32
	var as, at, au, av, aw, ax, n, ay, e, az, aA, P, Q, x, h, i int32
	var aB, o, y, z, aC, R, aD, aE, S, aF, T, aG, U, A, V, W int32
	var X, B, p, aH, C, aI, aJ, aK, aL, aM, D, aN, aO, aP, j, Y int32
	var Z, aQ, aR, aS, aT, aU, aV, aW, aa, aX, ab, aY, q, r, aZ, ac int32
	var E, a0, a1, d, a2, F, ad, a3, ae, af, a4, a5, a6, a7, a8, a9 int32
	var G, ba, bb, bc, ag, ah, bd, H, be, s, k, t, u, bf, bg, bh int32
	var I, J, K, L, N, bi, bj, bk, bl, bm, bn, v, bo, bp, bq int32
	w = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	O = l0
	c = l1
	f = w
	g = w
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	n = w
g:
	ay = m.G1
	if ay != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	x = e
	h = f
	i = g
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	z = x
m:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(n == R) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	S = z
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	B = S
	p = c
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	H = B
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	s = H
	k = p
	t = h
	u = i
a:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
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
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = an
	c = aq
	f = ao
	g = ap
	goto e
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = N
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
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
	n = ax
	goto g
h:
	e = O
	goto i
j:
	if e != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	if c&3 != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	x = Q
	h = P
	i = Q
	goto k
l:
	o = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17969248 {
		S = o
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto z
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, i, 17969248)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		I = z
		J = c
		K = h
		L = i
		N = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = c + 20
	if h&1 != 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aG
B:
	A = *(*int32)(unsafe.Add(a, uint32(U+12)))
	V = 0
	W = base.B2i32(A+1073741824 < V)
	if W == V {
		goto C
	}
	B = W
	p = A
	goto s
A:
	U = T
	goto B
C:
	X = 1
	m.StepsLeft = b
	return A<<(uint(X)%32) | X
t:
	C = 0
	aI = m.G1
	if aI == 2 {
		goto D
	}
	j = p
	Y = C
	Z = C
E:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	aa = C
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	q = Y
	r = Z
I:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(aa == ac) != 0 {
		goto J
	}
	d = q
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bd = m.G1
	if bd == ah {
		I = B
		J = p
		K = h
		L = i
		N = ah
		goto b
	}
	H = ag
	goto u
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	j = aN
	Y = aO
	Z = aP
	goto E
M:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	ag = 0
	goto c
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aa = aW
	goto G
H:
	ab = j >> 31
	aY = *(*int32)(unsafe.Add(a, _consts[68]))
	q = aY
	r = ab ^ j - ab
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	a0 = Fn3252(m, q, E, E)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == E {
		goto M
	}
	d = a0
	goto K
L:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = r
	ae = F
	af = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if j < 0 {
		goto P
	}
Q:
	ag = d
	goto c
N:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = r
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Q
v:
	m.StepsLeft = b
	return H
w:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16842424)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		I = s
		J = k
		K = t
		L = u
		N = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5167(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, G, H, I, J, K, L, N, c, O, P, Q, R, S, T, U int32
	var d, V, i, W, X, s, t, u, j, Y, v, Z, aa, e, ab, ac int32
	var ad, w, ae, af, x, ag, ah, h, ai, aj, ak, k, al, l, am, an int32
	var ao, ap, aq, y, ar, as, z, A, at, au, av, aw, ax, ay, az, B int32
	var aA, aB, n, C, o, p, aC, D, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var E, aL, aM, aN, aO, aP, aQ, q, aR, aS, aT, f, g, aU, aV, aW int32
	var aX, aY, F, aZ, a0, a1, a2, a3 int32
	r = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	c = l0
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	d = r
g:
	V = m.G1
	if V != 0 {
		goto h
	}
	i = base.B2i32(c == 0)
i:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto j
	}
	if i != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&2048 != 0 {
		goto b
	}
	t = base.B2i32(s&16415 != 16389)
k:
	if t != 0 {
		goto l
	}
	u = 1
m:
	j = 0
	Y = m.G1
	if base.B2i32(Y == j)|base.B2i32(d == j) != 0 {
		goto n
	}
	v = j
o:
	if v != 0 {
		goto p
	}
q:
	aa = m.G1
	if aa == 0 {
		goto r
	}
b:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
t:
	af = m.G1
	if af == 0 {
		goto u
	}
	x = c
v:
	ag = m.G1
	if ag == 0 {
		goto w
	}
	h = x
x:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	ak = m.G1
	if ak == 0 {
		goto A
	}
	k = h
B:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	aP = m.G1
	if aP == 0 {
		goto E
	}
	q = k
F:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	aT = m.G1
	if aT == 0 {
		goto I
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
	c = N
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = g
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + F
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = f
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + F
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
	d = U
	goto g
h:
	i = r
	goto i
j:
	t = i
	goto k
l:
	u = W
	goto m
n:
	v = u
	goto o
p:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		f = c
		g = 0
		goto a
	}
	goto q
r:
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		x = e
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ab < 0 {
		k = e
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b
	return ac << 29 >> 31 & 6
s:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	ae = m.G1
	if ae == w {
		f = c
		g = w
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ah = *(*int32)(unsafe.Add(a, _consts[69]))
	h = ah
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, h, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		f = h
		g = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	l = 0
	am = m.G1
	if am == 2 {
		goto J
	}
	z = l
	A = l
K:
	at = m.G1
	if at == 2 {
		goto L
	}
	B = l
M:
	aA = m.G1
	if aA == 0 {
		goto N
	}
	o = z
	p = A
O:
	aC = m.G1
	D = 0
	if base.B2i32(aC == D)|base.B2i32(B == D) != 0 {
		goto P
	}
Q:
	aE = m.G1
	if aE == 0 {
		goto R
	}
c:
	aO = m.G1
	if aO == 1 {
		f = k
		g = 3
		goto a
	}
	goto D
J:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 8
	aq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	as = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = as
	A = ar
	goto K
S:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = o
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	goto c
L:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	B = az
	goto M
N:
	aB = m.G0
	n = aB - 16
	m.G0 = n
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	o = C
	p = n
	goto O
P:
	m.StepsLeft = b - 1
	Fn8087(m, o)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto S
	}
	goto Q
R:
	m.G0 = p + 16
	goto c
E:
	aQ = *(*int32)(unsafe.Add(a, _consts[69]))
	q = aQ
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, q, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		f = q
		g = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5175(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ai, aj, ak, al, am, an, ao, c, ap, aq, ar, as, at, au, av int32
	var d, aw, q, ax, ay, F, G, H, r, az, I, aA, aB, j, aC, aD int32
	var f, aE, J, aF, s, aG, aH, aI, aJ, aK, K, aL, aM, L, N, aN int32
	var aO, aP, aQ, aR, aS, aT, O, aU, aV, k, aW, t, P, aX, aY, u int32
	var v, l, aZ, Q, a0, a1, w, a2, R, a3, a4, S, n, a5, a6, a7 int32
	var a8, a9, ba, bb, T, bc, bd, be, x, U, bf, V, o, bg, W, bh int32
	var bi, bj, bk, bl, X, bm, bn, p, Y, bo, bp, bq, br, bs, bt, bu int32
	var Z, bv, bw, aa, g, bx, by, y, ab, bz, z, ac, A, bA, ad, bB int32
	var bC, B, bD, bE, bF, bG, bH, bI, bJ, ae, bK, bL, bM, af, bN, C int32
	var bO, e, bP, bQ, bR, ag, bS, bT, D, bU, bV, bW, h, i, bX, bY int32
	var bZ, b0, b1, ah, b2, b3, b4, b5, b6 int32
	E = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	c = l0
h:
	ap = m.G1
	if ap == 2 {
		goto i
	}
	d = E
j:
	aw = m.G1
	if aw != 0 {
		goto k
	}
	q = base.B2i32(c == 0)
l:
	ax = m.G1
	ay = m.G1
	if ay != 0 {
		goto m
	}
	if q != 0 {
		e = c
		goto b
	}
	if c&3 != 0 {
		e = c
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		e = c
		goto b
	}
	G = base.B2i32(F&16415 != 16389)
n:
	if G != 0 {
		goto o
	}
	H = 1
p:
	r = 0
	az = m.G1
	if base.B2i32(az == r)|base.B2i32(d == r) != 0 {
		goto q
	}
	I = r
r:
	if I != 0 {
		goto s
	}
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	f = c
v:
	aE = m.G1
	if f != 0 {
		goto w
	}
	J = 1
x:
	if J != 0 {
		goto y
	}
	o = f
z:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	C = o
B:
	bO = m.G1
	if bO == 0 {
		goto C
	}
	e = C
b:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
E:
	bR = m.G1
	if bR == 0 {
		goto F
	}
	ag = e
G:
	bS = m.G1
	if bS == 0 {
		goto H
	}
	D = ag
I:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	bW = m.G1
	if bW == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	c = ao
	goto h
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = i
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + ah
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = h
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + ah
	m.StepsLeft = b
	return 0
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	d = av
	goto j
k:
	q = E
	goto l
m:
	G = q
	goto n
o:
	H = ax
	goto p
q:
	I = H
	goto r
s:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		h = c
		i = 0
		goto a
	}
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if j == 0 {
		ag = j
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j+72)))
	if aC != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(j+68)))
		f = aD
		goto v
	}
	m.StepsLeft = b
	return 2
w:
	J = aE
	goto x
y:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 1) != 0 {
		goto M
	}
	V = f
N:
	o = V
	goto z
M:
	s = 0
	aG = m.G1
	if aG == 2 {
		goto O
	}
	L = s
	N = s
P:
	aN = m.G1
	if aN == 2 {
		goto Q
	}
	O = s
R:
	aU = m.G1
	if aU == 0 {
		goto S
	}
	k = N
T:
	aW = m.G1
	if aW == 0 {
		goto U
	}
	v = L
	l = k
V:
	aZ = m.G1
	Q = 0
	if base.B2i32(aZ == Q)|base.B2i32(O == Q) != 0 {
		goto W
	}
	w = v
X:
	a2 = m.G1
	if a2 == 0 {
		goto Y
	}
	S = l
Z:
	n = S
c:
	a5 = m.G1
	if a5 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = 1
	bf = m.G1
	if bf == U {
		h = f
		i = U
		goto a
	}
	V = x
	goto N
O:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	aM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = aM
	N = aL
	goto P
ab:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(T))) = l
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = v
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 8
	x = 0
	goto d
Q:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	O = aT
	goto R
S:
	aV = *(*int32)(unsafe.Add(a, _consts[70]))
	k = aV
	goto T
U:
	if k != 0 {
		n = k
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	if !(0 <= t) {
		v = t
		l = 0
		goto V
	}
	P = t & 16777215
	aX = *(*int32)(unsafe.Add(a, _consts[16]))
	if P < aX {
		goto ac
	}
	u = 0
ad:
	*(*int32)(unsafe.Add(a, _consts[70])) = u
	x = u
	goto d
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[17])))
	u = aY
	goto ad
W:
	m.StepsLeft = b - 1
	a0 = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto ab
	}
	w = a0
	goto X
Y:
	if w < 0 {
		n = l
		goto c
	}
	R = w & 16777215
	a3 = *(*int32)(unsafe.Add(a, _consts[16]))
	if a3 <= R {
		n = 0
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R<<4)+uint32(_consts[17])))
	S = a4
	goto Z
aa:
	x = n
	goto d
A:
	W = 0
	bh = m.G1
	if bh == 2 {
		goto ae
	}
	p = o
	Y = W
af:
	bo = m.G1
	if bo == 2 {
		goto ag
	}
	Z = W
ah:
	bv = m.G1
	if bv == 0 {
		goto ai
	}
	g = Y
aj:
	bx = m.G1
	if bx == 0 {
		goto ak
	}
	A = p
al:
	bA = m.G1
	ad = 0
	if base.B2i32(bA == ad)|base.B2i32(Z == ad) != 0 {
		goto am
	}
an:
	bC = m.G1
	if bC == 0 {
		goto ao
	}
	B = A
e:
	bD = m.G1
	if bD == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = m.G1
	if bN == 1 {
		h = o
		i = 2
		goto a
	}
	C = af
	goto B
ae:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	bn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	p = bm
	Y = bn
	goto af
aq:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = g
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	af = 0
	goto f
ag:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	Z = bu
	goto ah
ai:
	bw = m.G0
	aa = bw - 16
	m.G0 = aa
	g = aa
	goto aj
ak:
	if p == 0 {
		goto ar
	}
	by = *(*int32)(unsafe.Add(a, uint32(p+68)))
	y = by & 16777215
	ab = base.B2i32(255 < uint32(y))
	if ab == 0 {
		goto as
	}
	ac = ab
at:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	A = ac
	goto al
ar:
	B = 2
	goto e
as:
	bz = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	z = Fn3087(m, bz, y)
	a = m.M
	b = m.StepsLeft
	if z != 2 {
		B = z
		goto e
	}
	ac = z
	goto at
am:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, g)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.G0 = g + 16
	af = B
	goto f
C:
	m.StepsLeft = b
	return C
D:
	m.StepsLeft = b - 1
	Fn4103(m, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = e
		i = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bT = *(*int32)(unsafe.Add(a, _consts[69]))
	D = bT
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		h = D
		i = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, am, an, ao, ap, aq, d, ar, as, at, au, av, aw, c, n, w int32
	var N, x, y, ax, ay, az, aA, aB, aC, aD, o, aE, z, aF, O, aG int32
	var aH, P, A, Q, aI, aJ, R, j, e, p, aK, aL, S, B, aM, aN int32
	var aO, aP, aQ, T, aR, aS, f, U, aT, aU, aV, aW, aX, aY, aZ, C int32
	var a0, V, q, W, a1, r, a2, X, a3, a4, D, a5, k, Y, a6, a7 int32
	var E, a8, a9, Z, ba, aa, bb, ab, ac, ad, bc, bd, be, bf, bg, bh int32
	var ae, bi, bj, bk, F, bl, s, bm, af, g, t, bn, ag, ah, l, u int32
	var v, bo, G, bp, bq, ai, aj, H, br, ak, bs, bt, al, bu, I, J int32
	var K, L, bv, bw, bx, by, bz, bA, h, bB, bC, bD int32
	i = 0
	am = m.G1
	if am == 2 {
		goto f
	}
	c = l0
	n = l1
	w = l2
	N = i
	x = i
	y = i
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	o = i
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	z = base.B2i32(0 < c)
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	R = i
	j = z
	e = x
	p = y
m:
	aK = m.G1
	if R&base.B2i32(aK == 0) != 0 {
		g = j
		t = p
		goto c
	}
	aL = m.G1
	S = 0
	if base.B2i32(aL == S)|base.B2i32(o == S) != 0 {
		goto n
	}
	s = p
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	g = j
	t = s
c:
	bn = m.G1
	if bn == 0 {
		goto q
	}
r:
	l = g
	u = e
	v = t
d:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	ai = l
	aj = u
	H = v
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
	al = c
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = ar
	n = as
	w = at
	N = au
	x = aw
	y = av
	goto g
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = L
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 24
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
	o = aD
	goto i
j:
	z = N
	goto k
l:
	if z != 0 {
		O = 2
		aG = *(*int32)(unsafe.Add(a, uint32(c<<(uint(O)%32)+n-4)))
		aH = m.G0
		P = 16
		A = aH - P
		m.G0 = A
		Q = *(*int32)(unsafe.Add(a, _consts[5]))
		*(*int32)(unsafe.Add(a, uint32(A)+12)) = Q
		aI = *(*int32)(unsafe.Add(a, uint32(Q+8)))
		m.StepsLeft = b - 1
		aJ = Fn8587(m, aI)
		a = m.M
		b = m.StepsLeft
		m.G0 = A + P
		R = base.B2i32(aJ == 0)
		j = c
		e = aG
		p = O
		goto m
	}
	l = c
	u = x
	v = y
	goto d
n:
	B = 0
	aM = m.G1
	if aM == 2 {
		goto z
	}
	f = e
	U = B
A:
	aT = m.G1
	if aT == 2 {
		goto B
	}
	C = B
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	q = U
	W = B
E:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
	r = q
G:
	a2 = m.G1
	X = 0
	if base.B2i32(a2 == X)|base.B2i32(C == X) != 0 {
		goto H
	}
	D = f
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
	k = D
	Y = r
K:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
	E = Y
M:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
	aa = k
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = m.G1
	if bl == 1 {
		I = j
		J = e
		K = p
		L = 0
		goto a
	}
	s = F
	goto o
z:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 8
	aQ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f = aR
	U = aS
	goto A
e:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ad
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	F = 0
	goto b
B:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	C = aZ
	goto C
D:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	q = V
	W = V & 32768
	goto E
F:
	if W != 0 {
		k = f
		Y = q
		goto K
	}
	r = int32(uint32(q)>>16) & 15
	goto G
H:
	m.StepsLeft = b - 1
	a3 = Fn4745(m, f, r)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		ab = f
		ac = r
		ad = 0
		goto e
	}
	D = a3
	goto I
J:
	F = D
	goto b
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	E = a7
	goto M
N:
	m.StepsLeft = b - 1
	a9 = Fn4745(m, k, E)
	a = m.M
	b = m.StepsLeft
	Z = 1
	ba = m.G1
	if ba == Z {
		ab = k
		ac = E
		ad = Z
		goto e
	}
	aa = a9
	goto O
P:
	F = aa
	goto b
p:
	af = j - 1
	if af != 0 {
		g = af
		t = s
		goto c
	}
	l = 0
	u = e
	v = s
	goto d
q:
	ag = 1
	if uint32(ag) < uint32(g) {
		goto Q
	}
	ah = ag
R:
	if ah == g {
		ai = g
		aj = e
		H = t
		goto v
	}
	goto r
Q:
	ah = 2
	goto R
s:
	G = 1
	m.StepsLeft = b - 1
	Fn8601(m, l, G, 2)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == G {
		I = l
		J = u
		K = v
		L = G
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ak = 1
	m.StepsLeft = b - 1
	bs = Fn5277(m, c, n, w, H, ak)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == ak {
		I = ai
		J = aj
		K = H
		L = 2
		goto a
	}
	al = bs
	goto x
y:
	m.StepsLeft = b
	return al
}
func Fn5205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, f, n, g, D int32
	var o, aE, aF, aG, aH, aI, aJ, aK, i, aL, Y, aM, aN, E, aO, p int32
	var aP, aQ, Z, c, q, aR, aS, aT, F, aa, aU, ab, aV, aW, ac, aX int32
	var ad, G, ae, aY, aZ, r, s, a0, t, a1, a2, a3, a4, a5, d, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, H, I, J, K, L, af, ag, ah, be int32
	var bf, bg, bh, bi, bj, bk, ai, bl, bm, N, O, bn, bo, aj, u, P int32
	var Q, R, bp, ak, bq, br, al, bs, bt, bu, bv, bw, bx, by, e, bz int32
	var bA, bB, am, an, bC, S, bD, j, v, w, bE, bF, bG, k, bH, T int32
	var U, V, W, bI, ao, bJ, bK, bL, bM, bN, bO, bP, ap, bQ, bR, bS int32
	var bT, bU, bV, bW, aq, bX, bY, X, bZ, ar, as, b0, b1, b2, b3, b4 int32
	var b5, b6, at, b7, b8, b9, ca, cb, cc, cd, x, y, z, A, B, ce int32
	var cf, cg, ch, ci, cj, l, ck, cl, cm int32
	C = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	f = l0
	n = l1
	g = l2
	D = C
	o = C
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	i = C
h:
	aL = m.G1
	Y = 0
	if base.B2i32(aL == Y)|base.B2i32(i == Y) != 0 {
		goto i
	}
	E = D
j:
	aO = m.G1
	if aO != 0 {
		goto k
	}
	p = base.B2i32(E == 0)
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	c = p
	q = o
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	r = g
	s = q
p:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	S = f
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	j = S
	v = r
	w = s
t:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	k = v
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	T = j
	U = k
	V = c
	W = w
b:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = az
	n = aD
	g = aA
	D = aB
	o = aC
	goto f
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = B
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = A
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = b
	return 0
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	i = aK
	goto h
i:
	m.StepsLeft = b - 1
	aM = Fn5093(m, g)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		x = f
		y = g
		z = D
		A = o
		B = 0
		goto a
	}
	E = aM
	goto j
k:
	p = E
	goto l
m:
	if p != 0 {
		T = f
		U = g
		V = p
		W = o
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	c = Z
	q = base.B2i32(Z == 0)
	goto n
o:
	if q != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS&31 == 11 {
		j = f
		v = g
		w = q
		goto t
	}
c:
	aT = m.G0
	F = aT - 16
	m.G0 = F
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aa
	aU = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn8605(m, aU)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto A
	}
	ac = 0
B:
	m.G0 = F + 16
	aX = m.G0
	ad = 16
	G = aX - ad
	m.G0 = G
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ae
	aY = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	aZ = Fn8587(m, aY)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + ad
	r = ac
	s = base.B2i32(aZ != 0)
	goto p
A:
	aV = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+32)))
	ac = aW
	goto B
q:
	t = 0
	a1 = m.G1
	if a1 == 2 {
		goto C
	}
	H = c
	I = r
	J = f
	K = n
	L = s
	af = t
	ag = t
	ah = t
D:
	be = m.G1
	if be == 2 {
		goto E
	}
	ai = t
F:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	u = L
	P = af
	Q = ag
	R = ah
H:
	bp = m.G1
	ak = 0
	if base.B2i32(bp == ak)|base.B2i32(ai == ak) != 0 {
		goto I
	}
	al = u
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	bC = m.G1
	if bC == an {
		x = f
		y = r
		z = c
		A = s
		B = an
		goto a
	}
	S = am
	goto r
C:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 32
	a5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	H = a6
	I = a7
	J = a8
	K = a9
	L = ba
	af = bd
	ag = bb
	ah = bc
	goto D
L:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 32
	am = 0
	goto d
E:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ai = bk
	goto F
G:
	bm = m.G0
	N = bm - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	bn = *(*int32)(unsafe.Add(a, uint32(O+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	if L != 0 {
		goto M
	}
	aj = 0
N:
	u = aj
	P = bo
	Q = N
	R = O
	goto H
M:
	aj = 3
	goto N
I:
	m.StepsLeft = b - 1
	bq = Fn8768(m, R, H, I, J, K, u, P)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto L
	}
	al = bq
	goto J
K:
	m.G0 = Q + 16
	am = al
	goto d
s:
	m.StepsLeft = b
	return S
u:
	m.StepsLeft = b - 1
	bF = Fn5094(m, j, n, v)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		x = j
		y = v
		z = c
		A = w
		B = 2
		goto a
	}
	k = bF
	goto v
w:
	if k == 2 {
		T = j
		U = k
		V = c
		W = w
		goto b
	}
	m.StepsLeft = b
	return k
x:
	ao = 0
	bJ = m.G1
	if bJ == 2 {
		goto O
	}
	ap = ao
P:
	bQ = m.G1
	if bQ == 2 {
		goto Q
	}
	aq = ao
R:
	bX = m.G1
	if bX == 0 {
		goto S
	}
	X = ap
T:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(aq == ar) != 0 {
		goto U
	}
V:
	b1 = m.G1
	if b1 == 0 {
		goto W
	}
X:
	cc = m.G1
	if cc == 1 {
		x = T
		y = U
		z = V
		A = W
		B = 3
		goto a
	}
	goto y
O:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ap = bP
	goto P
Y:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = as
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + at
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = X
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + at
	goto X
Q:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aq = bW
	goto R
S:
	bY = *(*int32)(unsafe.Add(a, _consts[73]))
	X = bY
	goto T
U:
	as = 0
	m.StepsLeft = b - 1
	Fn3993(m, X, 16902570, as)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto Y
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
}
func Fn5226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, as, at, au, av, aw, g, ax, ay, az, aA, aB, e, p, T, B int32
	var C, aC, aD, aE, aF, aG, aH, aI, q, aJ, aK, D, E, h, aL, U int32
	var aM, r, aN, V, s, aO, aP, aQ, aR, aS, F, aT, aU, aV, i, W int32
	var X, aW, aX, aY, aZ, a0, a1, a2, j, a3, a4, Y, Z, c, aa, k int32
	var a5, a6, a7, ab, a8, a9, G, ba, t, bb, l, bc, bd, ac, be, u int32
	var bf, ad, bg, v, bh, bi, bj, H, bk, I, bl, bm, bn, w, x, y int32
	var bo, bp, bq, br, bs, bt, J, bu, bv, bw, ae, bx, af, by, K, ag int32
	var bz, L, z, A, bA, ah, bB, bC, bD, bE, bF, ai, bG, bH, d, aj int32
	var bI, bJ, bK, bL, bM, bN, bO, ak, bP, bQ, N, bR, bS, O, bT, al int32
	var am, bU, bV, an, ao, bW, bX, bY, bZ, b0, b1, b2, ap, b3, b4, b5 int32
	var aq, ar, b6, f, b7, b8, b9, ca, P, Q, R, S, cb, cc, cd, ce int32
	var cf, cg, n, ch, ci, cj int32
	o = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	e = l0
	p = l1
	T = o
	B = o
	C = o
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	q = o
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	E = p
	h = T
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	r = E
n:
	aN = m.G1
	V = 0
	if base.B2i32(aN == V)|base.B2i32(q == V) != 0 {
		goto o
	}
	af = r
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	L = af
	z = B
	A = C
r:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	f = L
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
v:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(q == 2) != 0 {
		goto w
	}
a:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	e = ax
	p = aB
	T = ay
	B = az
	C = aA
	goto h
c:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = S
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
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
	q = aI
	goto j
k:
	aK = m.G0
	D = aK - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = p
	E = p & -3
	h = D
	goto l
m:
	if E != 0 {
		r = h + 12
		goto n
	}
	U = 20
	aM = *(*int32)(unsafe.Add(a, uint32(e+U)))
	*(*int32)(unsafe.Add(a, uint32(aM+U))) = 0
	goto a
o:
	s = 0
	aO = m.G1
	if aO == 2 {
		goto y
	}
	i = r
	W = s
	X = s
z:
	aW = m.G1
	if aW == 2 {
		goto A
	}
	j = s
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
	c = W
	aa = s
	k = X
D:
	a5 = m.G1
	if a5 == 0 {
		goto E
	}
F:
	a7 = m.G1
	ab = 0
	if base.B2i32(a7 == ab)|base.B2i32(j == ab) != 0 {
		goto G
	}
	G = c
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
J:
	t = G
K:
	bb = m.G1
	if bb != 0 {
		goto L
	}
	l = k + 12
M:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 1) != 0 {
		goto N
	}
	u = t
O:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	v = u
Q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(j == 2) != 0 {
		goto R
	}
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	H = v
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	I = H
W:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 3) != 0 {
		goto X
	}
Y:
	bn = m.G1
	if bn == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		P = r
		Q = B
		R = C
		S = 0
		goto c
	}
	af = ae
	goto p
y:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	aU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	i = aT
	W = aU
	X = aV
	goto z
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = y
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(J))) = w
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	ae = 0
	goto d
A:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	j = a2
	goto B
C:
	a4 = m.G0
	Y = a4 - 16
	m.G0 = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	c = Z
	aa = base.B2i32(Z == 0)
	k = Y
	goto D
E:
	if aa != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&31 == 5 {
		t = c
		goto K
	}
e:
	goto F
G:
	m.StepsLeft = b - 1
	a8 = Fn6094(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		w = i
		x = c
		y = 0
		goto b
	}
	G = a8
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	goto J
L:
	l = i
	goto M
N:
	m.StepsLeft = b - 1
	bd = Fn7614(m, t, l)
	a = m.M
	b = m.StepsLeft
	ac = 1
	be = m.G1
	if be == ac {
		w = l
		x = t
		y = ac
		goto b
	}
	u = bd
	goto O
P:
	if u != 0 {
		H = u
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, _consts[31]))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bg != 0 {
		I = ad
		goto W
	}
	v = ad
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		w = l
		x = v
		y = 2
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = k + 16
	ae = H
	goto d
X:
	m.StepsLeft = b - 1
	Fn3993(m, I, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		w = l
		x = I
		y = 3
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if bz != 0 {
		L = K
		z = K + 20
		A = ag
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(K+20))) = 2
	goto a
s:
	ah = 0
	bB = m.G1
	if bB == 2 {
		goto aa
	}
	d = A
	aj = ah
ab:
	bI = m.G1
	if bI == 2 {
		goto ac
	}
	ak = ah
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	N = aj
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
	O = N
ah:
	bT = m.G1
	al = 0
	if base.B2i32(bT == al)|base.B2i32(ak == al) != 0 {
		goto ai
	}
	an = d
aj:
	ao = an
ak:
	bW = m.G1
	if bW == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = 1
	b6 = m.G1
	if b6 == ar {
		P = L
		Q = z
		R = A
		S = ar
		goto c
	}
	f = aq
	goto t
aa:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	bH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d = bG
	aj = bH
	goto ab
am:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = d
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = O
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	aq = 0
	goto f
ac:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ak = bO
	goto ad
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	N = base.B2i32(bQ&18432 == 2048)
	goto af
ag:
	if N != 0 {
		ao = d
		goto ak
	}
	m.StepsLeft = b - 1
	bS = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	O = bS
	goto ah
ai:
	am = 1
	m.StepsLeft = b - 1
	bU = Fn7532(m, O, d, am)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == am {
		goto am
	}
	an = bU
	goto aj
al:
	aq = ao
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	if f == 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn4467(m, e, f)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		P = f
		Q = z
		R = A
		S = 2
		goto c
	}
	goto a
x:
	m.G0 = h + 16
	m.StepsLeft = b
	return e
}
func Fn5234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, at, au, av, aw, ax, f, ay, az, aA, aB, aC, o, U, B, C int32
	var D, aD, aE, aF, aG, aH, aI, aJ, p, aK, aL, E, aM, F, g, h int32
	var aN, V, aO, q, aP, W, r, aQ, aR, aS, aT, aU, G, aV, aW, aX int32
	var i, X, Y, aY, aZ, a0, a1, a2, a3, a4, j, a5, a6, Z, aa, c int32
	var ab, k, a7, a8, a9, ac, ba, bb, H, bc, s, bd, l, be, bf, ad int32
	var bg, t, bh, ae, bi, u, bj, bk, bl, I, bm, J, bn, bo, bp, v int32
	var w, x, bq, br, bs, bt, bu, bv, K, bw, bx, by, af, bz, ag, bA int32
	var L, ah, bB, N, y, z, bC, ai, bD, bE, bF, bG, bH, aj, bI, bJ int32
	var d, ak, bK, bL, bM, bN, bO, bP, bQ, al, bR, bS, O, bT, bU, P int32
	var bV, am, an, bW, bX, ao, ap, bY, bZ, b0, b1, b2, b3, b4, aq, b5 int32
	var b6, b7, ar, as, b8, e, b9, ca, cb, cc, Q, R, S, T, cd, ce int32
	var cf, cg, ch, ci, n, cj, ck, cl int32
	A = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	o = l0
	U = l1
	B = l2
	C = A
	D = A
h:
	aD = m.G1
	if aD == 2 {
		goto i
	}
	p = A
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	F = o
	g = U
	h = B
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	q = F
n:
	aP = m.G1
	W = 0
	if base.B2i32(aP == W)|base.B2i32(p == W) != 0 {
		goto o
	}
	ag = q
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	N = ag
	y = C
	z = D
r:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	e = N
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
a:
	cc = m.G1
	if cc == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = ay
	U = aC
	B = az
	C = aA
	D = aB
	goto h
c:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = T
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = S
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	m.StepsLeft = b
	return
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	p = aJ
	goto j
k:
	aL = m.G0
	E = aL - 16
	m.G0 = E
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	F = o & -3
	g = E
	h = aM
	goto l
m:
	if F != 0 {
		q = g + 12
		goto n
	}
	V = 20
	aO = *(*int32)(unsafe.Add(a, uint32(h+V)))
	*(*int32)(unsafe.Add(a, uint32(aO+V))) = 0
	goto a
o:
	r = 0
	aQ = m.G1
	if aQ == 2 {
		goto z
	}
	i = q
	X = r
	Y = r
A:
	aY = m.G1
	if aY == 2 {
		goto B
	}
	j = r
C:
	a5 = m.G1
	if a5 == 0 {
		goto D
	}
	c = X
	ab = r
	k = Y
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
G:
	a9 = m.G1
	ac = 0
	if base.B2i32(a9 == ac)|base.B2i32(j == ac) != 0 {
		goto H
	}
	H = c
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
K:
	s = H
L:
	bd = m.G1
	if bd != 0 {
		goto M
	}
	l = k + 12
N:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 1) != 0 {
		goto O
	}
	t = s
P:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	u = t
R:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 2) != 0 {
		goto S
	}
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	I = u
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	J = I
X:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(j == 3) != 0 {
		goto Y
	}
Z:
	bp = m.G1
	if bp == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G1
	if bz == 1 {
		Q = q
		R = C
		S = D
		T = 0
		goto c
	}
	ag = af
	goto p
z:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	i = aV
	X = aW
	Y = aX
	goto A
b:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = x
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(K))) = v
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	af = 0
	goto d
B:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	j = a4
	goto C
D:
	a6 = m.G0
	Z = a6 - 16
	m.G0 = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	c = aa
	ab = base.B2i32(aa == 0)
	k = Z
	goto E
F:
	if ab != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8&31 == 5 {
		s = c
		goto L
	}
e:
	goto G
H:
	m.StepsLeft = b - 1
	ba = Fn6094(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		v = i
		w = c
		x = 0
		goto b
	}
	H = ba
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	goto K
M:
	l = i
	goto N
O:
	m.StepsLeft = b - 1
	bf = Fn7614(m, s, l)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bg = m.G1
	if bg == ad {
		v = l
		w = s
		x = ad
		goto b
	}
	t = bf
	goto P
Q:
	if t != 0 {
		I = t
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, _consts[31]))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bi != 0 {
		J = ae
		goto X
	}
	u = ae
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, u, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		v = l
		w = u
		x = 2
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = k + 16
	af = I
	goto d
Y:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		v = l
		w = J
		x = 3
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if bB != 0 {
		N = L
		y = L + 20
		z = ah
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(L+20))) = 2
	goto a
s:
	ai = 0
	bD = m.G1
	if bD == 2 {
		goto ab
	}
	d = z
	ak = ai
ac:
	bK = m.G1
	if bK == 2 {
		goto ad
	}
	al = ai
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	O = ak
ag:
	bT = m.G1
	if bT == 0 {
		goto ah
	}
	P = O
ai:
	bV = m.G1
	am = 0
	if base.B2i32(bV == am)|base.B2i32(al == am) != 0 {
		goto aj
	}
	ao = d
ak:
	ap = ao
al:
	bY = m.G1
	if bY == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = 1
	b8 = m.G1
	if b8 == as {
		Q = N
		R = y
		S = z
		T = as
		goto c
	}
	e = ar
	goto t
ab:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d = bI
	ak = bJ
	goto ac
an:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = d
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = P
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	ar = 0
	goto f
ad:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	al = bQ
	goto ae
af:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	O = base.B2i32(bS&18432 == 2048)
	goto ag
ah:
	if O != 0 {
		ap = d
		goto al
	}
	m.StepsLeft = b - 1
	bU = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	P = bU
	goto ai
aj:
	an = 1
	m.StepsLeft = b - 1
	bW = Fn7532(m, P, d, an)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == an {
		goto an
	}
	ao = bW
	goto ak
am:
	ar = ap
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn4467(m, h, e)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		Q = e
		R = y
		S = z
		T = 2
		goto c
	}
	goto a
x:
	m.G0 = g + 16
	goto y
}
func Fn5365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, n, g, K, L int32
	var N, aq, ar, as, at, au, av, aw, o, ax, ay, p, c, v, h, az int32
	var O, aA, aB, q, aC, P, aD, aE, Q, R, e, w, x, aF, aG, aH int32
	var y, z, S, aI, aJ, T, A, U, r, V, s, aK, B, aL, aM, aN int32
	var aO, aP, C, aQ, aR, aS, i, W, X, aT, aU, aV, aW, aX, aY, aZ int32
	var Y, a0, Z, a1, t, u, a2, aa, D, a3, a4, d, a5, E, ab, a6 int32
	var ac, ad, a7, a8, a9, ba, bb, bc, F, bd, be, bf, ae, bg, af, j int32
	var bh, G, H, I, J, bi, bj, bk, bl, bm, bn, k, bo, bp, bq int32
	l = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	n = l0
	g = l1
	K = l
	L = l
	N = l
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	o = l
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	c = K
	v = L
	h = N
i:
	az = m.G1
	O = 0
	if base.B2i32(az == O)|base.B2i32(o == O) != 0 {
		goto j
	}
k:
	aB = m.G1
	if aB != 0 {
		goto l
	}
	q = c + 8
m:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(o == 1) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	e = q
	w = g
	x = h
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	s = e
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
	af = s
u:
	j = af
a:
	bh = m.G1
	if bh == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = al
	g = am
	K = an
	L = ap
	N = ao
	goto e
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = J
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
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
	o = aw
	goto g
h:
	ay = m.G0
	p = ay - 16
	m.G0 = p
	c = p
	v = p + 4
	h = p + 12
	goto i
j:
	m.StepsLeft = b - 1
	Fn5325(m, n, h, v)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		G = n
		H = g
		I = h
		J = 0
		goto b
	}
	goto k
l:
	q = n
	goto m
n:
	m.StepsLeft = b - 1
	Fn5325(m, g, q, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aD = m.G1
	if aD == P {
		G = q
		H = g
		I = h
		J = P
		goto b
	}
	goto o
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	e = Q
	w = R
	x = base.B2i32(uint32(R) <= uint32(Q))
	goto q
r:
	if x == 0 {
		j = -1
		goto a
	}
	if uint32(w) < uint32(e) {
		j = 3
		goto a
	}
	if e == 0 {
		j = 1
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto w
	}
x:
	r = 0
y:
	if 0 <= r+1073741824 {
		goto z
	}
	s = r
	goto s
w:
	y = aG
	z = aH
	S = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	T = aI - aJ
	if T != 0 {
		r = T
		goto y
	}
	A = 1
	U = S - A
	if U != 0 {
		y = y + A
		z = z + A
		S = U
		goto A
	}
	goto x
z:
	V = 1
	j = r<<(uint(V)%32) | V
	goto a
t:
	B = 0
	aL = m.G1
	if aL == 2 {
		goto B
	}
	i = s
	W = B
	X = B
C:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	Y = B
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	t = W
	u = X
G:
	a2 = m.G1
	aa = 0
	if base.B2i32(a2 == aa)|base.B2i32(Y == aa) != 0 {
		goto H
	}
	d = t
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		G = s
		H = w
		I = x
		J = 2
		goto b
	}
	af = ae
	goto u
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	i = aQ
	W = aR
	X = aS
	goto C
K:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = u
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	ae = 0
	goto c
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	Y = aZ
	goto E
F:
	Z = i >> 31
	a1 = *(*int32)(unsafe.Add(a, _consts[68]))
	t = a1
	u = Z ^ i - Z
	goto G
H:
	D = 1
	m.StepsLeft = b - 1
	a3 = Fn3252(m, t, D, D)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == D {
		goto K
	}
	d = a3
	goto I
J:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E&16384 != 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = u
	ac = E
	ad = 1
M:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ad
	if i < 0 {
		goto N
	}
O:
	ae = d
	goto c
L:
	ab = E&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	ac = ab
	ad = u
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac & -8193
	goto O
v:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
}
func Fn5591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, av, aw, ax, ay, az, s, aA, aB, aC, t, H, u, aD, aE, aF int32
	var aG, aH, aI, aJ, c, aK, aL, I, J, K, L, aM, g, d, h, N int32
	var aN, aO, v, O, P, w, i, aP, Q, aQ, aR, aS, aT, aU, aV, aW int32
	var R, aX, aY, aZ, a0, a1, a2, a3, S, a4, a5, x, a6, T, U, a7 int32
	var a8, a9, ba, bb, bc, bd, V, be, bf, bg, bh, bi, bj, W, bk, X int32
	var j, bl, bm, k, bn, Y, bo, bp, Z, e, bq, l, br, aa, bs, bt int32
	var bu, bv, bw, ab, bx, by, n, ac, bz, y, bA, bB, bC, bD, bE, bF int32
	var bG, bH, ad, bI, bJ, z, bK, ae, af, ag, bL, bM, ah, bN, bO, bP int32
	var bQ, bR, bS, ai, bT, bU, bV, aj, bW, A, bX, ak, bY, bZ, b0, b1 int32
	var b2, al, b3, b4, o, am, b5, b6, b7, b8, b9, ca, cb, an, cc, cd int32
	var ao, f, ce, cf, B, ap, cg, C, aq, D, ch, ar, ci, cj, E, ck int32
	var cl, cm, cn, co, cp, cq, as, cr, cs, ct, at, cu, au, cv, p, q int32
	var r, cw, cx, cy, cz, cA, cB, F, cC, cD, cE int32
	G = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	t = l0
	H = l1
	u = l2
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	c = G
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	g = t
	d = H
	h = u
	N = G
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	w = g
	i = h
l:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(c == Q) != 0 {
		goto m
	}
	W = w
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	X = W
	j = i
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	k = X
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(c == 1) != 0 {
		goto s
	}
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	Z = k
	e = j
v:
	bq = m.G1
	if bq != 0 {
		goto w
	}
	l = e + 8
x:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(c == 2) != 0 {
		goto y
	}
	A = l
z:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(c == 3) != 0 {
		goto A
	}
	au = e
B:
	cv = m.G1
	if cv == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = aA
	H = aB
	u = aC
	goto f
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = r
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = q
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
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
	c = aJ
	goto h
i:
	aL = m.G0
	I = aL - 16
	m.G0 = I
	J = 4
	K = (u-1)&-4 + J
	L = *(*int32)(unsafe.Add(a, uint32(t - -64)))
	aM = *(*int32)(unsafe.Add(a, uint32(L+J)))
	g = L
	d = I
	h = K
	N = base.B2i32(uint32(aM) <= uint32(K))
	goto j
k:
	if N != 0 {
		X = g
		j = h
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	v = h + aO
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	P = base.B2i32(O == 0)
	if O == 0 {
		Z = P
		e = v
		goto v
	}
	w = P
	i = v
	goto l
m:
	aQ = m.G1
	if aQ == 2 {
		goto D
	}
	R = i
E:
	aX = m.G1
	if aX == 2 {
		goto F
	}
	S = 0
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	x = R
I:
	a6 = m.G1
	T = 0
	if base.B2i32(a6 == T)|base.B2i32(S == T) != 0 {
		goto J
	}
K:
	a8 = m.G1
	if a8 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bj = m.G1
	if bj == 1 {
		p = w
		q = i
		r = 0
		goto a
	}
	W = 0
	goto n
D:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	R = aW
	goto E
N:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = U
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + V
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = x
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + V
	goto M
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	S = a3
	goto G
H:
	a5 = *(*int32)(unsafe.Add(a, _consts[31]))
	x = a5
	goto I
J:
	U = 0
	m.StepsLeft = b - 1
	Fn3993(m, x, 16896813, U)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto N
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	bm = *(*int32)(unsafe.Add(a, _consts[74]))
	k = bm
	goto r
s:
	m.StepsLeft = b - 1
	Fn3993(m, k, 16891188, d)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bo = m.G1
	if bo == Y {
		p = k
		q = j
		r = Y
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	l = Z
	goto x
y:
	aa = 0
	bs = m.G1
	if bs == 2 {
		goto O
	}
	n = l
	ac = aa
P:
	bz = m.G1
	if bz != 0 {
		goto Q
	}
	y = 0
R:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto S
	}
	ad = aa
T:
	if base.B2i32(bA == 0)|base.B2i32(ad == 0) != 0 {
		goto U
	}
	z = n
V:
	bK = m.G1
	if bK == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bW = m.G1
	if bW == 1 {
		p = l
		q = e
		r = 2
		goto a
	}
	A = aj
	goto z
X:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = n
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = y
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 8
	aj = 0
	goto b
O:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	by = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	n = bx
	ac = by
	goto P
Q:
	y = ac
	goto R
S:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ad = bH
	goto T
U:
	m.StepsLeft = b - 1
	bI = Fn3569(m, n)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto X
	}
	z = bI
	goto V
W:
	ae = 0
	if ae < z {
		goto Y
	}
	af = ae
Z:
	ag = af & 16777215
	bL = *(*int32)(unsafe.Add(a, _consts[16]))
	if ag < bL {
		goto aa
	}
	ah = y
ab:
	aj = ah
	goto b
Y:
	af = z
	goto Z
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(ag<<4)+uint32(_consts[17])))
	ah = bM
	goto ab
A:
	ak = 0
	bY = m.G1
	if bY == 2 {
		goto ac
	}
	o = A
	am = ak
ad:
	b5 = m.G1
	if b5 == 2 {
		goto ae
	}
	an = ak
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	f = am
ah:
	ce = m.G1
	if ce == 0 {
		goto ai
	}
	D = o
aj:
	ch = m.G1
	ar = 0
	if base.B2i32(ch == ar)|base.B2i32(an == ar) != 0 {
		goto ak
	}
al:
	cj = m.G1
	if cj == 0 {
		goto am
	}
	E = D
c:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		p = A
		q = e
		r = 3
		goto a
	}
	au = at
	goto B
ac:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	b4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	o = b3
	am = b4
	goto ad
ao:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(as))) = D
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = f
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	at = 0
	goto d
ae:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	an = cb
	goto af
ag:
	cd = m.G0
	ao = cd - 16
	m.G0 = ao
	f = ao
	goto ah
ai:
	if o == 0 {
		goto ap
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o+68)))
	B = cf & 16777215
	ap = base.B2i32(255 < uint32(B))
	if ap == 0 {
		goto aq
	}
	aq = ap
ar:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	D = aq
	goto aj
ap:
	E = 2
	goto c
aq:
	cg = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	C = Fn3087(m, cg, B)
	a = m.M
	b = m.StepsLeft
	if C != 2 {
		E = C
		goto c
	}
	aq = C
	goto ar
ak:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, f)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.G0 = f + 16
	at = E
	goto d
C:
	m.G0 = d + 16
	m.StepsLeft = b
	return au
}
func Fn5595(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, v, w, x, y, z, q, A, B, c, r, C, D, E, F, G int32
	var H, I, d, J, K, h, L, s, N, O, P, i, Q, t, R, S int32
	var T, j, U, V, W, X, k, Y, Z, aa, ab, l, ac, ad, ae, af int32
	var n, ag, ah, ai, aj, o, ak, al, e, f, g, am, an, ao, ap, aq int32
	var ar, u, as, at, au int32
	p = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	c = l0
	r = p
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	d = p
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	h = r
h:
	L = m.G1
	s = 0
	if base.B2i32(L == s)|base.B2i32(d == s) != 0 {
		goto i
	}
j:
	O = m.G1
	if O == 0 {
		goto k
	}
	i = h
l:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
n:
	S = m.G1
	if S == 0 {
		goto o
	}
	j = i
p:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
r:
	W = m.G1
	if W == 0 {
		goto s
	}
	k = j
t:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	aa = m.G1
	if aa == 0 {
		goto w
	}
	l = k
x:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
z:
	ae = m.G1
	if ae == 0 {
		goto A
	}
	n = l
B:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
D:
	ai = m.G1
	if ai == 0 {
		goto E
	}
	o = c
F:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
b:
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = A
	r = B
	goto d
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = g
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 8
	m.StepsLeft = b
	return
e:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = I
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(c+40)))
	h = K
	goto h
i:
	m.StepsLeft = b - 1
	Fn4514(m, h)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(c+44)))
	i = P
	goto l
m:
	m.StepsLeft = b - 1
	Fn4514(m, i)
	a = m.M
	b = m.StepsLeft
	t = 1
	R = m.G1
	if R == t {
		e = c
		f = i
		g = t
		goto a
	}
	goto n
o:
	T = *(*int32)(unsafe.Add(a, uint32(c+48)))
	j = T
	goto p
q:
	m.StepsLeft = b - 1
	Fn4514(m, j)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto r
s:
	X = *(*int32)(unsafe.Add(a, uint32(c+52)))
	k = X
	goto t
u:
	m.StepsLeft = b - 1
	Fn4514(m, k)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		e = c
		f = k
		g = 3
		goto a
	}
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(c+60)))
	l = ab
	goto x
y:
	m.StepsLeft = b - 1
	Fn4514(m, l)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		e = c
		f = l
		g = 4
		goto a
	}
	goto z
A:
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = af
	goto B
C:
	m.StepsLeft = b - 1
	Fn4514(m, n)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		e = c
		f = n
		g = 5
		goto a
	}
	goto D
E:
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	o = aj
	goto F
G:
	m.StepsLeft = b - 1
	Fn4514(m, o)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		e = o
		f = n
		g = 6
		goto a
	}
	goto b
	goto b
}
func Fn5628(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, C, I, i, d, D, aJ, aK, J, K, aL, aM, aN, s, aO int32
	var aP, aQ, aR, L, N, O, aS, P, aT, aU, aV, aW, aX, Q, R, aY int32
	var aZ, a0, S, T, a1, a2, a3, x, j, U, V, a4, a5, a6, t, a7 int32
	var a8, a9, ba, W, X, Y, bb, Z, bc, bd, be, bf, bg, E, aa, k int32
	var e, F, bh, bi, ab, ac, bj, bk, bl, u, bm, bn, bo, bp, ad, ae int32
	var af, bq, ag, br, bs, bt, bu, bv, ah, ai, bw, bx, by, aj, ak, bz int32
	var bA, bB, y, l, al, n, f, G, bC, bD, am, an, bE, bF, bG, v int32
	var bH, bI, bJ, bK, ao, ap, aq, bL, ar, bM, bN, bO, bP, bQ, as, at int32
	var bR, bS, bT, au, av, bU, bV, bW, z, o, aw, ax, ay, p, g, H int32
	var bX, bY, az, aA, bZ, b0, b1, w, b2, b3, b4, b5, aB, aC, aD, b6 int32
	var aE, b7, b8, b9, ca, cb, aF, aG, cc, cd, ce, aH, aI, cf, cg, ch int32
	var A, q, ci, B, r int32
	h = 0
	if l0 == h {
		r = h
		goto a
	}
	c = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch C - 115 {
	case 0:
		goto u
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 28, 29, 30, 31:
		r = h
		goto a
	case 23, 27:
		goto p
	case 26:
		goto v
	case 32:
		goto w
	default:
	}
	switch C - 47 {
	case 0:
		goto x
	case 1:
		goto y
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		r = h
		goto a
	case 21:
		goto z
	case 39:
		goto p
	default:
	}
	if C != 4 {
		r = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+20)))
	i = 0
	if I == i {
		j = i
		goto b
	}
	d = I
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch D - 115 {
	case 0:
		goto A
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 28, 29, 30, 31:
		j = i
		goto b
	case 23, 27:
		goto q
	case 26:
		goto B
	case 32:
		goto C
	default:
	}
	switch D - 47 {
	case 0:
		goto D
	case 1:
		goto E
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		j = i
		goto b
	case 21:
		goto F
	case 39:
		goto q
	default:
	}
	if D != 4 {
		j = i
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	m.StepsLeft = b - 1
	aK = Fn5628(m, aJ)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		j = i
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if J != 0 {
		d = J
		goto g
	}
	j = i
b:
	if j == 0 {
		r = h
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if U != 0 {
		c = U
		goto f
	}
	r = h
a:
	m.StepsLeft = b
	return r
G:
	r = 1
	goto a
p:
	goto G
k:
	if B != 0 {
		c = B
		goto f
	}
	r = h
	goto a
u:
	ay = *(*int32)(unsafe.Add(a, uint32(c+20)))
	p = 0
	if ay == p {
		q = p
		goto c
	}
	g = ay
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch H - 115 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 28, 29, 30, 31:
		q = p
		goto c
	case 23, 27:
		goto r
	case 26:
		goto I
	case 32:
		goto J
	default:
	}
	switch H - 47 {
	case 0:
		goto K
	case 1:
		goto L
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		q = p
		goto c
	case 21:
		goto M
	case 39:
		goto r
	default:
	}
	if H != 4 {
		q = p
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g+20)))
	m.StepsLeft = b - 1
	bY = Fn5628(m, bX)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		q = p
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if az != 0 {
		g = az
		goto h
	}
	q = p
c:
	if q == 0 {
		r = h
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = ci
	goto k
x:
	ax = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if ax != 0 {
		c = ax
		goto f
	}
	r = h
	goto a
w:
	al = *(*int32)(unsafe.Add(a, uint32(c+36)))
	n = 0
	if al == n {
		o = n
		goto d
	}
	f = al
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch G - 115 {
	case 0:
		goto N
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 28, 29, 30, 31:
		o = n
		goto d
	case 23, 27:
		goto s
	case 26:
		goto O
	case 32:
		goto P
	default:
	}
	switch G - 47 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		o = n
		goto d
	case 21:
		goto S
	case 39:
		goto s
	default:
	}
	if G != 4 {
		o = n
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f+20)))
	m.StepsLeft = b - 1
	bD = Fn5628(m, bC)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		o = n
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if am != 0 {
		f = am
		goto i
	}
	o = n
d:
	if o == 0 {
		r = h
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if aw != 0 {
		c = aw
		goto f
	}
	r = h
	goto a
z:
	X = *(*int32)(unsafe.Add(a, uint32(c+40)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bb = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if bb != 0 {
		goto T
	}
	Z = 20
	bc = *(*int32)(unsafe.Add(a, uint32(Y+Z)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(X+24)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+Z)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	E = bd
	aa = bg
U:
	k = 0
	if E == k {
		l = k
		goto e
	}
	e = E
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	switch F - 115 {
	case 0:
		goto V
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 28, 29, 30, 31:
		l = k
		goto e
	case 23, 27:
		goto t
	case 26:
		goto W
	case 32:
		goto X
	default:
	}
	switch F - 47 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		l = k
		goto e
	case 21:
		goto aa
	case 39:
		goto t
	default:
	}
	if F != 4 {
		l = k
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+20)))
	m.StepsLeft = b - 1
	bi = Fn5628(m, bh)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		l = k
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ab != 0 {
		e = ab
		goto j
	}
	l = k
e:
	if l != 0 {
		B = aa
		goto k
	}
	r = h
	goto a
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if a4 != 1 {
		r = h
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if a5&8 != 0 {
		r = h
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	t = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if a7 != 11 {
		B = t
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if a8 != 0 {
		r = h
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t+32)))
	if a9 != 0 {
		r = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if ba != 0 {
		r = h
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(t+24)))
	if W != 0 {
		c = W
		goto f
	}
	r = h
	goto a
y:
	V = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if V != 0 {
		c = V
		goto f
	}
	r = h
	goto a
ab:
	j = 1
	goto b
q:
	goto ab
l:
	if x != 0 {
		d = x
		goto g
	}
	j = i
	goto b
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	m.StepsLeft = b - 1
	a2 = Fn5628(m, a1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		j = i
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	x = a3
	goto l
D:
	T = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if T != 0 {
		d = T
		goto g
	}
	j = i
	goto b
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	a0 = Fn5628(m, aZ)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		j = i
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if S != 0 {
		d = S
		goto g
	}
	j = i
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(d+40)))
	O = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if aS != 0 {
		goto ac
	}
	P = 20
	aT = *(*int32)(unsafe.Add(a, uint32(O+P)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(N+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+P)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	Q = aU
	R = aX
ad:
	m.StepsLeft = b - 1
	aY = Fn5628(m, Q)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		x = R
		goto l
	}
	j = i
	goto b
B:
	aL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aL != 1 {
		j = i
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aM&8 != 0 {
		j = i
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+20)))
	s = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aO != 11 {
		x = s
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if aP != 0 {
		j = i
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s+32)))
	if aQ != 0 {
		j = i
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s+36)))
	if aR != 0 {
		j = i
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(s+24)))
	if L != 0 {
		d = L
		goto g
	}
	j = i
	goto b
E:
	K = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if K != 0 {
		d = K
		goto g
	}
	j = i
	goto b
ac:
	Q = O
	R = N
	goto ad
T:
	E = Y
	aa = X
	goto U
ae:
	l = 1
	goto e
t:
	goto ae
m:
	if y != 0 {
		e = y
		goto j
	}
	l = k
	goto e
V:
	bz = *(*int32)(unsafe.Add(a, uint32(e+20)))
	m.StepsLeft = b - 1
	bA = Fn5628(m, bz)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		l = k
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	y = bB
	goto m
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if ak != 0 {
		e = ak
		goto j
	}
	l = k
	goto e
X:
	bx = *(*int32)(unsafe.Add(a, uint32(e+36)))
	m.StepsLeft = b - 1
	by = Fn5628(m, bx)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		l = k
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+40)))
	if aj != 0 {
		e = aj
		goto j
	}
	l = k
	goto e
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(e+40)))
	af = *(*int32)(unsafe.Add(a, uint32(e+36)))
	bq = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if bq != 0 {
		goto af
	}
	ag = 20
	br = *(*int32)(unsafe.Add(a, uint32(af+ag)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+ag)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ah = bs
	ai = bv
ag:
	m.StepsLeft = b - 1
	bw = Fn5628(m, ah)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		y = ai
		goto m
	}
	l = k
	goto e
W:
	bj = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bj != 1 {
		l = k
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if bk&8 != 0 {
		l = k
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e+20)))
	u = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bm != 11 {
		y = u
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if bn != 0 {
		l = k
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u+32)))
	if bo != 0 {
		l = k
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u+36)))
	if bp != 0 {
		l = k
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u+24)))
	if ad != 0 {
		e = ad
		goto j
	}
	l = k
	goto e
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if ac != 0 {
		e = ac
		goto j
	}
	l = k
	goto e
af:
	ah = af
	ai = ae
	goto ag
ah:
	o = 1
	goto d
s:
	goto ah
n:
	if z != 0 {
		f = z
		goto i
	}
	o = n
	goto d
N:
	bU = *(*int32)(unsafe.Add(a, uint32(f+20)))
	m.StepsLeft = b - 1
	bV = Fn5628(m, bU)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		o = n
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f+16)))
	z = bW
	goto n
Q:
	av = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if av != 0 {
		f = av
		goto i
	}
	o = n
	goto d
P:
	bS = *(*int32)(unsafe.Add(a, uint32(f+36)))
	m.StepsLeft = b - 1
	bT = Fn5628(m, bS)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		o = n
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if au != 0 {
		f = au
		goto i
	}
	o = n
	goto d
S:
	ap = *(*int32)(unsafe.Add(a, uint32(f+40)))
	aq = *(*int32)(unsafe.Add(a, uint32(f+36)))
	bL = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if bL != 0 {
		goto ai
	}
	ar = 20
	bM = *(*int32)(unsafe.Add(a, uint32(aq+ar)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(ap+24)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+ar)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	as = bN
	at = bQ
aj:
	m.StepsLeft = b - 1
	bR = Fn5628(m, as)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		z = at
		goto n
	}
	o = n
	goto d
O:
	bE = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bE != 1 {
		o = n
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bF&8 != 0 {
		o = n
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f+20)))
	v = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bH != 11 {
		z = v
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if bI != 0 {
		o = n
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v+32)))
	if bJ != 0 {
		o = n
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v+36)))
	if bK != 0 {
		o = n
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v+24)))
	if ao != 0 {
		f = ao
		goto i
	}
	o = n
	goto d
R:
	an = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if an != 0 {
		f = an
		goto i
	}
	o = n
	goto d
ai:
	as = aq
	at = ap
	goto aj
ak:
	q = 1
	goto c
r:
	goto ak
o:
	if A != 0 {
		g = A
		goto h
	}
	q = p
	goto c
H:
	cf = *(*int32)(unsafe.Add(a, uint32(g+20)))
	m.StepsLeft = b - 1
	cg = Fn5628(m, cf)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		q = p
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g+16)))
	A = ch
	goto o
K:
	aI = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if aI != 0 {
		g = aI
		goto h
	}
	q = p
	goto c
J:
	cd = *(*int32)(unsafe.Add(a, uint32(g+36)))
	m.StepsLeft = b - 1
	ce = Fn5628(m, cd)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		q = p
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+40)))
	if aH != 0 {
		g = aH
		goto h
	}
	q = p
	goto c
M:
	aC = *(*int32)(unsafe.Add(a, uint32(g+40)))
	aD = *(*int32)(unsafe.Add(a, uint32(g+36)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if b6 != 0 {
		goto al
	}
	aE = 20
	b7 = *(*int32)(unsafe.Add(a, uint32(aD+aE)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aC+24)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+aE)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aF = b8
	aG = cb
am:
	m.StepsLeft = b - 1
	cc = Fn5628(m, aF)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		A = aG
		goto o
	}
	q = p
	goto c
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if bZ != 1 {
		q = p
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if b0&8 != 0 {
		q = p
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	w = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if b2 != 11 {
		A = w
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if b3 != 0 {
		q = p
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w+32)))
	if b4 != 0 {
		q = p
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w+36)))
	if b5 != 0 {
		q = p
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if aB != 0 {
		g = aB
		goto h
	}
	q = p
	goto c
L:
	aA = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if aA != 0 {
		g = aA
		goto h
	}
	q = p
	goto c
al:
	aF = aD
	aG = aC
	goto am
}
func Fn5732(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, I, J, K, L, h, N, O, P, Q, d, x, y, z, R int32
	var S, T, U, V, W, X, e, Y, Z, A, aa, i, c, f, ab, B int32
	var ac, ad, C, ae, D, af, j, k, ag, ah, E, ai, aj, ak, t, al int32
	var F, G, l, u, n, am, an, ao, ap, aq, v, w, ar, as, at, au int32
	var o, p, q, r, av, aw, ax, ay, az, aA, s, aB, aC, aD int32
	_, _ = ah, as
	g = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	d = l0
	x = g
	y = g
	z = g
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	e = g
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	i = x
	c = y
	f = z
g:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(e == B) != 0 {
		goto h
	}
	C = i
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	j = d
	k = C
k:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	l = j
	u = k
	n = c
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
	v = l
	w = n
s:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(e == 3) != 0 {
		goto t
	}
u:
	au = m.G1
	if au == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = N
	x = Q
	y = O
	z = P
	goto c
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = r
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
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
	e = X
	goto e
f:
	Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(A+36)))
	i = aa
	c = Z
	f = A
	goto g
h:
	m.StepsLeft = b - 1
	ac = Fn3126(m, i)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		o = d
		p = i
		q = c
		r = 0
		goto a
	}
	C = ac
	goto i
j:
	D = d + 8
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	j = D
	k = af
	goto k
l:
	m.StepsLeft = b - 1
	ah = Fn3077(m, c, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		o = j
		p = k
		q = c
		r = E
		goto a
	}
	goto m
n:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&8192 != 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+12)))
	F = al
x:
	G = 1
	l = ak
	u = t
	n = F<<(uint(G)%32) - G
	goto o
w:
	F = int32(uint32(t)>>15) & 127
	goto x
p:
	m.StepsLeft = b - 1
	Fn5766(m, f, l, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = l
		p = u
		q = n
		r = 2
		goto a
	}
	goto q
r:
	ap = *(*int32)(unsafe.Add(a, uint32(f+32)))
	aq = *(*int32)(unsafe.Add(a, uint32(f+36)))
	v = aq
	w = ap
	goto s
t:
	m.StepsLeft = b - 1
	as = Fn3125(m, v, w)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		o = v
		p = u
		q = w
		r = 3
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return 2
}
func Fn5847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, ao, ap, aq, v, ar, as, w, x, at, au, av, aw, ax, ay int32
	var az, j, aA, P, aB, aC, k, aD, aE, l, aF, Q, aG, aH, y, aI int32
	var R, n, aJ, o, aK, aL, aM, aN, aO, p, aP, aQ, aR, S, T, U int32
	var aS, aT, aU, aV, aW, aX, aY, z, aZ, a0, A, V, a1, q, r, B int32
	var a2, W, a3, a4, e, a5, C, a6, a7, a8, X, a9, ba, Y, Z, aa int32
	var bb, bc, bd, be, bf, bg, s, bh, bi, bj, ab, bk, ac, bl, D, E int32
	var bm, bn, bo, bp, bq, br, F, bs, bt, bu int32
	var bv, G, bw, c, h, d, H, t, ad, ae, af, f, ag, ah, I, ai float64
	var J, g, aj, u, ak, bx, by, K, L, bz, N, O float64
	var i, al int64
	am = m.G1
	if am == 2 {
		goto j
	}
	w = l0
	x = l1
	G = float64(0)
k:
	at = m.G1
	if at == 2 {
		goto l
	}
	j = 0
m:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(j == P) != 0 {
		goto n
	}
	c = G
o:
	aC = m.G1
	if aC != 0 {
		goto p
	}
	k = base.B2i32(base.F64_lt(c, float64(1)) == 0)
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	l = k
s:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
u:
	aH = m.G1
	if aH == 0 {
		goto v
	}
	y = l
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	L = c
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	ac = y
A:
	bl = m.G1
	if bl == 0 {
		goto B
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
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	bv = *(*float64)(unsafe.Add(a, uint32(v)+8))
	as = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = ar
	x = as
	G = bv
	goto k
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = E
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = x
	*(*float64)(unsafe.Add(a, uint32(F)+8)) = O
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	m.StepsLeft = b
	return 0
l:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	j = az
	goto m
n:
	m.StepsLeft = b - 1
	bw = Fn6117(m, x)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		D = w
		O = G
		E = 0
		goto b
	}
	c = bw
	goto o
p:
	k = w
	goto q
r:
	if k != 0 {
		y = k
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, _consts[75]))
	l = aE
	goto s
t:
	m.StepsLeft = b - 1
	Fn3993(m, l, 16856964, 0)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aG = m.G1
	if aG == Q {
		D = l
		O = c
		E = Q
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	R = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>52)) & 2047
	if uint32(R) <= 1023 {
		goto C
	}
	if uint32(R) <= 1048 {
		goto D
	}
	m.StepsLeft = b - 1
	by = Fn9784(m, c)
	a = m.M
	b = m.StepsLeft
	K = base.F64_add(by, float64(0.6931471805599453))
d:
	L = K
	goto y
C:
	h = base.F64_add(c, float64(-1))
	d = base.F64_add(h, base.F64_sqrt(base.F64_add(base.F64_mul(h, h), base.F64_add(h, h))))
	H = float64(0)
	i = base.I64_reinterpret_f64(d)
	if i <= 4601133429810003967 {
		goto E
	}
	if uint64(i) <= 9218868437227405311 {
		goto e
	}
	u = d
c:
	K = u
	goto d
f:
	u = aj
	goto c
g:
	I = base.F64_div(f, base.F64_add(f, float64(2)))
	ai = base.F64_mul(f, base.F64_mul(f, float64(0.5)))
	J = base.F64_mul(I, I)
	g = base.F64_mul(J, J)
	aj = base.F64_add(base.F64_mul(ag, float64(0.6931471803691238)), base.F64_add(f, base.F64_sub(base.F64_add(base.F64_mul(I, base.F64_add(ai, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(J, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), ah), ai)))
	goto f
e:
	t = base.F64_add(d, float64(1))
	al = base.I64_reinterpret_f64(t)
	n = base.I32_wrap_i64(int64(uint64(al)>>32)) + 614242
	if uint32(n) <= 1129316351 {
		goto F
	}
	ae = H
G:
	af = base.F64_convert_i32_s(int32(uint32(n)>>20) - 1023)
	f = base.F64_add(base.F64_reinterpret_i64(al&4294967295|base.I64_extend_i32_u(n&1048575+1072079006)<<32), float64(-1))
	ag = af
	ah = base.F64_add(base.F64_mul(af, float64(1.9082149292705877e-10)), ae)
	goto g
E:
	if 13830554455654793216 <= uint64(i) {
		goto H
	}
	if uint32(base.I32_wrap_i64(int64(uint64(i)>>31))) < 2034237440 {
		goto I
	}
	if 13822319959671308288 <= uint64(i) {
		goto e
	}
	f = d
	ag = H
	ah = H
	goto g
H:
	if base.F64_eq(d, float64(-1)) != 0 {
		aj = math.Float64frombits(uint64(0xfff0000000000000))
		goto f
	}
	u = base.F64_div(base.F64_sub(d, d), float64(0))
	goto c
I:
	u = d
	goto c
F:
	if 1074790399 < uint32(n) {
		goto J
	}
	ad = base.F64_sub(d, base.F64_add(t, float64(-1)))
K:
	ae = base.F64_div(ad, t)
	goto G
J:
	ad = base.F64_add(base.F64_sub(d, t), float64(1))
	goto K
D:
	ak = float64(-1)
	m.StepsLeft = b - 1
	bx = Fn9784(m, base.F64_add(base.F64_add(c, c), base.F64_div(ak, base.F64_add(c, base.F64_sqrt(base.F64_add(base.F64_mul(c, c), ak))))))
	a = m.M
	b = m.StepsLeft
	K = bx
	goto d
z:
	o = 0
	aK = m.G1
	if aK == 2 {
		goto L
	}
	N = L
	S = o
	T = o
	U = o
M:
	aS = m.G1
	if aS == 2 {
		goto N
	}
	z = o
O:
	aZ = m.G1
	if aZ == 0 {
		goto P
	}
	q = S
	r = T
	B = U
Q:
	a2 = m.G1
	W = 0
	if base.B2i32(a2 == W)|base.B2i32(z == W) != 0 {
		goto R
	}
	e = q
S:
	a5 = m.G1
	if a5 == 0 {
		goto T
	}
	C = r
U:
	a6 = m.G1
	if a6 == 0 {
		goto V
	}
W:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(z == 1) != 0 {
		goto X
	}
a:
	ba = m.G1
	if ba == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bk = m.G1
	if bk == 1 {
		D = y
		O = L
		E = 2
		goto b
	}
	ac = ab
	goto A
L:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aO)))
	bz = *(*float64)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	N = bz
	S = aR
	T = aP
	U = aQ
	goto M
i:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*float64)(unsafe.Add(a, uint32(s))) = N
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = B
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	ab = 0
	goto h
N:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	z = aY
	goto O
P:
	a0 = m.G0
	A = a0 - 16
	m.G0 = A
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = V
	a1 = *(*int32)(unsafe.Add(a, _consts[76]))
	q = V
	r = a1
	B = A
	goto Q
R:
	m.StepsLeft = b - 1
	a3 = Fn4462(m, q, r, 4, 20)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		Y = q
		Z = r
		aa = 0
		goto i
	}
	e = a3
	goto S
T:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = N
	C = base.B2i32(e == 0)
	goto U
V:
	if C != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if a7&8 != 0 {
		goto a
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	X = 1
	a9 = m.G1
	if a9 == X {
		Y = e
		Z = C
		aa = X
		goto i
	}
	goto a
Y:
	m.G0 = B + 16
	ab = e
	goto h
B:
	m.StepsLeft = b
	return ac
}
func Fn5893(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, am, an, ao, ap, aq, g, ar, as, at, s, t, J, au, av, aw int32
	var ax, ay, az, aA, u, aB, aC, v, K, L, aD, h, i, w, aE, N int32
	var x, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, y, j, k int32
	var l, O, P, aQ, aR, aS, aT, aU, aV, aW, z, aX, aY, A, Q, aZ int32
	var a0, a1, n, o, B, a2, R, S, a3, a4, c, a5, a6, T, p, q int32
	var C, a7, U, V, W, a8, X, Y, Z, aa, a9, ab, ba, bb, ac, ad int32
	var ae, af, bc, bd, be, bf, bg, bh, f, bi, bj, bk, ag, bl, d, bm int32
	var D, bn, bo, bp, ah, bq, br, ai, aj, ak, bs, bt, bu, bv, bw, bx int32
	var r, by, bz, bA int32
	var bB, al, E, F, G, H float64
	I = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	s = l0
	t = l1
	J = I
	al = float64(0)
h:
	au = m.G1
	if au == 2 {
		goto i
	}
	u = I
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	h = s
	i = t
	w = J
	H = al
l:
	aE = m.G1
	N = 0
	if base.B2i32(aE == N)|base.B2i32(u == N) != 0 {
		goto m
	}
	d = i
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	D = h
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
a:
	br = m.G1
	if br == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = ar
	t = at
	J = as
	al = bB
	goto h
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aj
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = w
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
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
	u = aA
	goto j
k:
	aC = m.G0
	v = aC - 16
	m.G0 = v
	K = 12
	E = *(*float64)(unsafe.Add(a, uint32(s+K)))
	F = *(*float64)(unsafe.Add(a, uint32(t+K)))
	if base.F64_ne(F, float64(0)) != 0 {
		goto u
	}
	if base.F64_eq(E, float64(0)) != 0 {
		G = math.Float64frombits(uint64(0x7ff8000000000000))
		goto d
	}
	G = base.F64_mul(base.F64_mul(E, base.F64_copysign(float64(1), F)), math.Float64frombits(uint64(0x7ff0000000000000)))
d:
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	aD = *(*int32)(unsafe.Add(a, _consts[76]))
	h = L
	i = aD
	w = v
	H = G
	goto l
u:
	G = base.F64_div(E, F)
	goto d
m:
	x = 0
	aF = m.G1
	if aF == 2 {
		goto v
	}
	y = h
	j = i
	k = 4
	l = 20
	O = x
	P = x
w:
	aQ = m.G1
	if aQ == 2 {
		goto x
	}
	z = x
y:
	aX = m.G1
	if aX == 0 {
		goto z
	}
	n = y
	o = O
	B = P
A:
	a2 = m.G1
	R = 0
	if base.B2i32(a2 == R)|base.B2i32(z == R) != 0 {
		goto B
	}
	c = n
C:
	a5 = m.G1
	a6 = m.G1
	if a6 != 0 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c&3 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&31 != 26 {
		goto b
	}
	if p&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p & -131078
	V = p
	W = T
E:
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	X = V
	Y = W
	Z = base.B2i32(a8&64 == 0)
F:
	if Z != 0 {
		goto G
	}
	aa = 1
H:
	if aa != 0 {
		goto I
	}
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bl = m.G1
	if bl == 1 {
		ai = h
		aj = i
		ak = 0
		goto c
	}
	d = ag
	goto n
v:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = aK
	j = aP
	k = aL
	l = aM
	O = aN
	P = aO
	goto w
f:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = af
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	ag = 0
	goto e
x:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto y
z:
	aY = m.G0
	A = aY - 16
	m.G0 = A
	Q = 12
	aZ = *(*int32)(unsafe.Add(a, uint32(y+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+Q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+328)))
	n = a1
	o = A
	B = A + Q
	goto A
B:
	S = 1
	m.StepsLeft = b - 1
	a3 = Fn4460(m, n, j, k, S, l, B)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == S {
		ac = n
		ad = k
		ae = l
		af = 0
		goto f
	}
	c = a3
	goto C
D:
	X = k
	Y = l
	Z = j
	goto F
b:
	q = int32(uint32(T-12) >> 2)
	C = 127
	a7 = base.B2i32(uint32(q) < uint32(C))
	if uint32(q) < uint32(C) {
		goto L
	}
	U = C
M:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = U<<19 | 1610612736
	V = a7
	W = q
	goto E
L:
	U = q
	goto M
G:
	aa = a5
	goto H
I:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(z == 1) != 0 {
		goto N
	}
O:
	goto J
N:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	ba = m.G1
	if ba == ab {
		ac = c
		ad = X
		ae = Y
		af = ab
		goto f
	}
	goto O
K:
	m.G0 = o + 16
	ag = c
	goto e
o:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = H
	D = base.B2i32(d == 0)
	goto p
q:
	if D != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bo&8 != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bq = m.G1
	if bq == ah {
		ai = D
		aj = d
		ak = ah
		goto c
	}
	goto a
t:
	m.G0 = w + 16
	m.StepsLeft = b
	return d
}
func Fn5935(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ay, az, aA, aB, aC, w, aD, aE, aF, g, S, T, aG, aH, aI int32
	var aJ, aK, aL, aM, k, aN, aO, U, l, f, aP, V, W, X, Y, Z int32
	var x, n, aQ, aa, y, aR, aS, aT, aU, aV, z, aW, aX, aY, h, ab int32
	var ac, aZ, a0, a1, a2, a3, a4, a5, ad, a6, ae, a7, o, p, a8, af int32
	var A, a9, ba, d, bb, B, ag, bc, ah, ai, bd, be, bf, bg, bh, bi int32
	var C, bj, bk, bl, aj, bm, D, bn, c, ak, bo, q, bp, al, am, an int32
	var E, bq, br, ao, bs, F, bt, e, r, bu, G, bv, ap, bw, bx, by int32
	var bz, bA, i, bB, bC, bD, bE, bF, s, H, t, I, J, bG, bH, bI int32
	var bJ, bK, bL, bM, K, bN, aq, bO, bP, L, bQ, bR, N, bS, bT, ar int32
	var bU, as, bV, at, au, av, bW, bX, bY, bZ, b0, b1, j, b2, b3, b4 int32
	var aw, b5, ax, u, b6, O, P, Q, b7, b8, b9, ca, cb, cc, R, cd int32
	var ce, cf int32
	v = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	g = l0
	S = v
	T = v
h:
	aG = m.G1
	if aG == 2 {
		goto i
	}
	k = v
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	l = S
	f = T
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	x = g
	n = l
n:
	aQ = m.G1
	aa = 0
	if base.B2i32(aQ == aa)|base.B2i32(k == aa) != 0 {
		goto o
	}
	D = x
p:
	bn = m.G1
	if bn == 0 {
		u = D
		goto a
	}
	c = D
	ak = n
q:
	bo = m.G1
	if bo != 0 {
		goto r
	}
	q = base.B2i32(c == 0)
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	E = q
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	F = c
w:
	bt = m.G1
	if bt == 0 {
		u = F
		goto a
	}
	e = F
	r = E
b:
	bu = m.G1
	if bu == 0 {
		goto x
	}
	G = r
y:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	ax = e
A:
	u = ax
a:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = aD
	S = aF
	T = aE
	goto h
c:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = Q
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = f
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	m.StepsLeft = b
	return 0
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	k = aM
	goto j
k:
	aO = m.G0
	U = aO - 16
	m.G0 = U
	l = base.B2i32(g&1 == 0)
	f = U
	goto l
m:
	if l != 0 {
		c = g
		ak = l
		goto q
	}
	V = 1
	W = g >> (uint(V) % 32)
	X = W + V
	Y = base.B2i32(W == 1073741823)
	if Y != 0 {
		x = Y
		n = X
		goto n
	}
	Z = 1
	u = X<<(uint(Z)%32) | Z
	goto a
o:
	y = 0
	aR = m.G1
	if aR == 2 {
		goto C
	}
	h = n
	ab = y
	ac = y
D:
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	ad = y
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	o = ab
	p = ac
H:
	a8 = m.G1
	af = 0
	if base.B2i32(a8 == af)|base.B2i32(ad == af) != 0 {
		goto I
	}
	d = o
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bm = m.G1
	if bm == 1 {
		O = x
		P = n
		Q = 0
		goto c
	}
	D = aj
	goto p
C:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h = aW
	ab = aX
	ac = aY
	goto D
L:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	aj = 0
	goto d
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ad = a5
	goto F
G:
	ae = h >> 31
	a7 = *(*int32)(unsafe.Add(a, _consts[68]))
	o = a7
	p = ae ^ h - ae
	goto H
I:
	A = 1
	m.StepsLeft = b - 1
	a9 = Fn3252(m, o, A, A)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == A {
		goto L
	}
	d = a9
	goto J
K:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&16384 != 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = p
	ah = B
	ai = 1
N:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ai
	if h < 0 {
		goto O
	}
P:
	aj = d
	goto d
M:
	ag = B&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	ah = ag
	ai = p
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = ah & -8193
	goto P
r:
	q = ak
	goto s
t:
	if q != 0 {
		e = c
		r = q
		goto b
	}
	al = c & 2
	if al != 0 {
		e = c
		r = al
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = base.B2i32(am&31 != 10)
	if am&31 != 10 {
		e = c
		r = an
		goto b
	}
	E = an
	goto u
v:
	m.StepsLeft = b - 1
	br = Fn3309(m, c, 3)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bs = m.G1
	if bs == ao {
		O = c
		P = E
		Q = ao
		goto c
	}
	F = br
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 43
	G = f + 8
	goto y
z:
	ap = 0
	bw = m.G1
	if bw == 2 {
		goto Q
	}
	s = 3284
	H = 3
	t = e
	I = G
	J = ap
R:
	bG = m.G1
	if bG == 2 {
		goto S
	}
	K = ap
T:
	bN = m.G1
	aq = 0
	if base.B2i32(bN == aq)|base.B2i32(K == aq) != 0 {
		goto U
	}
	L = t
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	N = J
X:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(K == 1) != 0 {
		goto Y
	}
	as = s
Z:
	bV = m.G1
	if bV == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b5 = m.G1
	if b5 == 1 {
		O = e
		P = G
		Q = 2
		goto c
	}
	ax = aw
	goto A
Q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = bB
	H = bF
	t = bC
	I = bD
	J = bE
	goto R
f:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = av
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = au
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	aw = 0
	goto e
S:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	K = bM
	goto T
U:
	m.StepsLeft = b - 1
	bO = Fn4500(m, t)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		at = t
		au = J
		av = 0
		goto f
	}
	L = bO
	goto V
W:
	m.StepsLeft = b - 1
	bR = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	N = bR
	goto X
Y:
	m.StepsLeft = b - 1
	bT = Fn8127(m, s, H, L, I, 0, N)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bU = m.G1
	if bU == ar {
		at = L
		au = N
		av = ar
		goto f
	}
	as = bT
	goto Z
aa:
	aw = as
	goto e
B:
	m.G0 = f + 16
	m.StepsLeft = b
	return u
}
func Fn5945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ao, ap, aq, ar, as, i, at, au, av, aw, d, k, P, Q, ax int32
	var ay, az, aA, aB, aC, aD, l, aE, aF, R, B, n, aG, o, aH, p int32
	var aI, S, aJ, aK, T, aL, q, r, aM, C, aN, aO, aP, aQ, aR, g int32
	var aS, aT, aU, aV, aW, aX, D, s, t, u, U, V, aY, aZ, a0, a1 int32
	var a2, a3, a4, E, a5, a6, F, W, a7, a8, a9, v, w, G, ba, X int32
	var Y, bb, bc, e, bd, be, Z, x, y, H, bf, aa, ab, ac, bg, ad int32
	var ae, af, ag, bh, ah, bi, bj, ai, aj, ak, al, bk, bl, bm, bn, bo int32
	var bp, h, bq, br, bs, am, an, bt, c, bu, bv, bw, bx, f, by, I int32
	var J, K, L, bz, bA, bB, bC, bD, bE, j, bF, bG, bH int32
	var bI, N, bJ, z, O float64
	A = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	d = l0
	k = l1
	P = A
	Q = A
	N = float64(0)
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	l = A
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	B = P
	n = Q
k:
	aG = m.G1
	if aG|B == 0 {
		goto l
	}
	p = B
m:
	aI = m.G1
	S = 0
	if base.B2i32(aI == S)|base.B2i32(l == S) != 0 {
		goto n
	}
	z = N
o:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	q = d
	r = k
q:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	c = p
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	f = c
a:
	by = m.G1
	if by == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bI = *(*float64)(unsafe.Add(a, uint32(i)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = at
	k = aw
	P = au
	Q = av
	N = bI
	goto g
b:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = L
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = O
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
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
	l = aD
	goto i
j:
	aF = m.G0
	R = aF - 16
	m.G0 = R
	B = d & 1
	n = R
	goto k
l:
	o = 2
	if d == 0 {
		f = o
		goto a
	}
	if d&2 != 0 {
		f = o
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&31 != 10 {
		f = o
		goto a
	}
	p = o
	goto m
n:
	m.StepsLeft = b - 1
	bJ = Fn5942(m, d, k)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		I = d
		J = k
		K = p
		O = N
		L = 0
		goto b
	}
	z = bJ
	goto o
p:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = T
	aL = *(*int32)(unsafe.Add(a, _consts[76]))
	q = T
	r = aL
	goto q
r:
	C = 0
	aN = m.G1
	if aN == 2 {
		goto y
	}
	D = q
	s = r
	t = 4
	u = 20
	U = C
	V = C
z:
	aY = m.G1
	if aY == 2 {
		goto A
	}
	E = C
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	v = D
	w = U
	G = V
D:
	ba = m.G1
	X = 0
	if base.B2i32(ba == X)|base.B2i32(E == X) != 0 {
		goto E
	}
	e = v
F:
	bd = m.G1
	be = m.G1
	if be != 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if e&3 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x&31 != 26 {
		goto c
	}
	if x&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x & -131078
	ab = x
	ac = Z
H:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	ad = ab
	ae = ac
	af = base.B2i32(bg&64 == 0)
I:
	if af != 0 {
		goto J
	}
	ag = 1
K:
	if ag != 0 {
		goto L
	}
M:
	bj = m.G1
	if bj == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	bt = m.G1
	if bt == an {
		I = q
		J = r
		K = p
		O = z
		L = an
		goto b
	}
	c = am
	goto s
y:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = aS
	s = aX
	t = aT
	u = aU
	U = aV
	V = aW
	goto z
e:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = al
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = G
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
	am = 0
	goto d
A:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	E = a4
	goto B
C:
	a6 = m.G0
	F = a6 - 16
	m.G0 = F
	W = 12
	a7 = *(*int32)(unsafe.Add(a, uint32(D+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+W)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+328)))
	v = a9
	w = F
	G = F + W
	goto D
E:
	Y = 1
	m.StepsLeft = b - 1
	bb = Fn4460(m, v, s, t, Y, u, G)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == Y {
		ai = v
		aj = t
		ak = u
		al = 0
		goto e
	}
	e = bb
	goto F
G:
	ad = t
	ae = u
	af = s
	goto I
c:
	y = int32(uint32(Z-12) >> 2)
	H = 127
	bf = base.B2i32(uint32(y) < uint32(H))
	if uint32(y) < uint32(H) {
		goto O
	}
	aa = H
P:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aa<<19 | 1610612736
	ab = bf
	ac = y
	goto H
O:
	aa = y
	goto P
J:
	ag = bd
	goto K
L:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(E == 1) != 0 {
		goto Q
	}
R:
	goto M
Q:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bi = m.G1
	if bi == ah {
		ai = e
		aj = ad
		ak = ae
		al = ah
		goto e
	}
	goto R
N:
	m.G0 = w + 16
	am = e
	goto d
t:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = z
	if c == 0 {
		f = c
		goto a
	}
	if c&3 != 0 {
		f = c
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bv&8 != 0 {
		f = c
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		I = q
		J = r
		K = c
		O = z
		L = 2
		goto b
	}
	goto w
x:
	m.G0 = n + 16
	m.StepsLeft = b
	return f
}
func Fn5992(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ay, az, aA, aB, aC, w, aD, aE, aF, g, S, T, aG, aH, aI int32
	var aJ, aK, aL, aM, k, aN, aO, U, l, f, aP, V, W, X, Y, Z int32
	var x, n, aQ, aa, y, aR, aS, aT, aU, aV, z, aW, aX, aY, h, ab int32
	var ac, aZ, a0, a1, a2, a3, a4, a5, ad, a6, ae, a7, o, p, a8, af int32
	var A, a9, ba, d, bb, B, ag, bc, ah, ai, bd, be, bf, bg, bh, bi int32
	var C, bj, bk, bl, aj, bm, D, bn, c, ak, bo, q, bp, al, am, an int32
	var E, bq, br, ao, bs, F, bt, e, r, bu, G, bv, ap, bw, bx, by int32
	var bz, bA, i, bB, bC, bD, bE, bF, s, H, t, I, J, bG, bH, bI int32
	var bJ, bK, bL, bM, K, bN, aq, bO, bP, L, bQ, bR, N, bS, bT, ar int32
	var bU, as, bV, at, au, av, bW, bX, bY, bZ, b0, b1, j, b2, b3, b4 int32
	var aw, b5, ax, u, b6, O, P, Q, b7, b8, b9, ca, cb, cc, R, cd int32
	var ce, cf int32
	v = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	g = l0
	S = v
	T = v
h:
	aG = m.G1
	if aG == 2 {
		goto i
	}
	k = v
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	l = S
	f = T
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	x = g
	n = l
n:
	aQ = m.G1
	aa = 0
	if base.B2i32(aQ == aa)|base.B2i32(k == aa) != 0 {
		goto o
	}
	D = x
p:
	bn = m.G1
	if bn == 0 {
		u = D
		goto a
	}
	c = D
	ak = n
q:
	bo = m.G1
	if bo != 0 {
		goto r
	}
	q = base.B2i32(c == 0)
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	E = q
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	F = c
w:
	bt = m.G1
	if bt == 0 {
		u = F
		goto a
	}
	e = F
	r = E
b:
	bu = m.G1
	if bu == 0 {
		goto x
	}
	G = r
y:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	ax = e
A:
	u = ax
a:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = aD
	S = aF
	T = aE
	goto h
c:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = Q
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = f
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	m.StepsLeft = b
	return 0
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	k = aM
	goto j
k:
	aO = m.G0
	U = aO - 16
	m.G0 = U
	l = base.B2i32(g&1 == 0)
	f = U
	goto l
m:
	if l != 0 {
		c = g
		ak = l
		goto q
	}
	V = 1
	W = g >> (uint(V) % 32)
	X = W - V
	Y = base.B2i32(W < -1073741823)
	if Y != 0 {
		x = Y
		n = X
		goto n
	}
	Z = 1
	u = X<<(uint(Z)%32) | Z
	goto a
o:
	y = 0
	aR = m.G1
	if aR == 2 {
		goto C
	}
	h = n
	ab = y
	ac = y
D:
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	ad = y
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	o = ab
	p = ac
H:
	a8 = m.G1
	af = 0
	if base.B2i32(a8 == af)|base.B2i32(ad == af) != 0 {
		goto I
	}
	d = o
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bm = m.G1
	if bm == 1 {
		O = x
		P = n
		Q = 0
		goto c
	}
	D = aj
	goto p
C:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h = aW
	ab = aX
	ac = aY
	goto D
L:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	aj = 0
	goto d
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ad = a5
	goto F
G:
	ae = h >> 31
	a7 = *(*int32)(unsafe.Add(a, _consts[68]))
	o = a7
	p = ae ^ h - ae
	goto H
I:
	A = 1
	m.StepsLeft = b - 1
	a9 = Fn3252(m, o, A, A)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == A {
		goto L
	}
	d = a9
	goto J
K:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&16384 != 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = p
	ah = B
	ai = 1
N:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ai
	if h < 0 {
		goto O
	}
P:
	aj = d
	goto d
M:
	ag = B&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	ah = ag
	ai = p
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = ah & -8193
	goto P
r:
	q = ak
	goto s
t:
	if q != 0 {
		e = c
		r = q
		goto b
	}
	al = c & 2
	if al != 0 {
		e = c
		r = al
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = base.B2i32(am&31 != 10)
	if am&31 != 10 {
		e = c
		r = an
		goto b
	}
	E = an
	goto u
v:
	m.StepsLeft = b - 1
	br = Fn3314(m, c, 3)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bs = m.G1
	if bs == ao {
		O = c
		P = E
		Q = ao
		goto c
	}
	F = br
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 45
	G = f + 8
	goto y
z:
	ap = 0
	bw = m.G1
	if bw == 2 {
		goto Q
	}
	s = 3284
	H = 3
	t = e
	I = G
	J = ap
R:
	bG = m.G1
	if bG == 2 {
		goto S
	}
	K = ap
T:
	bN = m.G1
	aq = 0
	if base.B2i32(bN == aq)|base.B2i32(K == aq) != 0 {
		goto U
	}
	L = t
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	N = J
X:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(K == 1) != 0 {
		goto Y
	}
	as = s
Z:
	bV = m.G1
	if bV == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b5 = m.G1
	if b5 == 1 {
		O = e
		P = G
		Q = 2
		goto c
	}
	ax = aw
	goto A
Q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = bB
	H = bF
	t = bC
	I = bD
	J = bE
	goto R
f:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = av
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = au
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	aw = 0
	goto e
S:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	K = bM
	goto T
U:
	m.StepsLeft = b - 1
	bO = Fn4500(m, t)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		at = t
		au = J
		av = 0
		goto f
	}
	L = bO
	goto V
W:
	m.StepsLeft = b - 1
	bR = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	N = bR
	goto X
Y:
	m.StepsLeft = b - 1
	bT = Fn8127(m, s, H, L, I, 0, N)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bU = m.G1
	if bU == ar {
		at = L
		au = N
		av = ar
		goto f
	}
	as = bT
	goto Z
aa:
	aw = as
	goto e
B:
	m.G0 = f + 16
	m.StepsLeft = b
	return u
}
func Fn6231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, A, B, C, D, E, e, F, G, H, I, J, K, h, b, i int32
	var c, p, q, L, N, O, P, Q, R, S, r, T, k, U, s, t int32
	var l, u, n, V, v, W, o, j, X, w, Y, Z, x, aa, ab, y int32
	var ac, z, ad, ae, af, ag, ah, ai, aj, ak, al, f, am, an, ao int32
	var ap, aq, ar, as int64
	g = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	h = l0
	b = l1
	i = l2
	c = l3
	p = g
	q = g
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	r = g
e:
	T = m.G1
	if T != 0 {
		goto f
	}
	k = base.B2i32(b == 0)
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	l = p
	u = g
	n = k
i:
	V = m.G1
	if V == 0 {
		goto j
	}
	o = l
	j = n
k:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(r == w) != 0 {
		goto l
	}
	x = h
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	y = j
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
q:
	z = y
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
a:
	af = m.G1
	if af == 0 {
		goto t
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
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	h = F
	b = G
	i = H
	c = I
	p = K
	q = J
	goto c
u:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 24
	m.StepsLeft = d
	return 0
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	r = S
	goto e
f:
	k = q
	goto g
h:
	if k != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = int32(uint32(s)>>8) & 127
	l = t
	u = base.B2i32(uint32(t-24) < 7)
	n = s
	goto i
j:
	if u != 0 {
		y = n
		goto o
	}
	if l != 103 {
		goto a
	}
	v = b + 32
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	o = W
	j = v
	goto k
l:
	m.StepsLeft = d - 1
	Y = Fn6276(m, h, o, i, c)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto u
	}
	x = Y
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aq
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ab
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = as
	goto q
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z&32767 | ae<<15
	goto a
t:
	m.StepsLeft = d
	return b
}
func Fn6235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, u, v, w, x, y, c, z, A, B, C, D, E, F, g, k int32
	var l, f, h, i, o, G, H, I, J, K, L, N, p, O, P, j int32
	var Q, q, R, S, b, T, r, s, U, V, W, X, Y, Z, aa, ab int32
	var d, ac, ad, ae int32
	var t, af, ag, ah, ai, aj, ak int64
	n = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	k = l1
	l = l2
	f = l3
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
	g = z
	k = A
	l = B
	f = C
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
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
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
	P = *(*int32)(unsafe.Add(a, uint32(g+204)))
	j = P
	goto f
g:
	m.StepsLeft = e - 1
	R = Fn5868(m, j, 88, 64)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 22528
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	r = g + 208
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = ak
	m.StepsLeft = e
	return b
}
func Fn6247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, u, v, w, x, y, c, z, A, B, C, D, E, F, g, k int32
	var l, f, h, i, o, G, H, I, J, K, L, N, p, O, P, j int32
	var Q, q, R, S, b, T, r, s, U, V, W, X, Y, Z, aa, ab int32
	var d, ac, ad, ae int32
	var t, af, ag, ah, ai, aj, ak int64
	n = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	k = l1
	l = l2
	f = l3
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
	g = z
	k = A
	l = B
	f = C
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
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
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
	P = *(*int32)(unsafe.Add(a, uint32(g+204)))
	j = P
	goto f
g:
	m.StepsLeft = e - 1
	R = Fn5868(m, j, 6, 64)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 1536
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	r = g + 208
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = ak
	m.StepsLeft = e
	return b
}
func Fn6250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, z, A, B, C, D, c, E, F, G, H, I, J, K, L, N int32
	var f, g, k, l, n, o, h, r, s, O, P, Q, R, S, T, U int32
	var t, V, W, u, X, p, q, i, Y, v, Z, aa, b, ab, w, x int32
	var ac, ad, ae, af, ag, ah, ai, aj, d, ak, al, am int32
	var y, an, ao int64
	j = 0
	z = m.G1
	if z == 2 {
		goto a
	}
	f = l0
	g = l1
	k = l2
	l = l3
	n = l4
	o = l5
	h = l6
	r = j
	s = j
b:
	O = m.G1
	if O == 2 {
		goto c
	}
	t = j
d:
	V = m.G1
	if V == 0 {
		goto e
	}
	p = g
	q = r
	i = s
f:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(t == v) != 0 {
		goto g
	}
	b = p
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 36
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = E
	g = F
	k = G
	l = H
	n = I
	o = J
	h = K
	r = N
	s = L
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
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 36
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
	t = U
	goto d
e:
	W = base.B2i32(g == 150)
	if g == 150 {
		goto k
	}
	u = 36
l:
	X = *(*int32)(unsafe.Add(a, uint32(f+204)))
	p = W
	q = X
	i = u
	goto f
k:
	u = 40
	goto l
g:
	m.StepsLeft = e - 1
	Z = Fn5868(m, q, i, 36)
	a = m.M
	e = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto j
	}
	b = Z
	goto h
i:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = y
	*(*int64)(unsafe.Add(a, uint32(b+12))) = y
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i << 8 & 32512
	an = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+32))) = n
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	w = f + 208
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac&32767 | ad<<15
	m.StepsLeft = e
	return b
}
func Fn6349(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, aG, aH, d, t int32
	var P, Q, R, S, u, aI, aJ, aK, aL, aM, aN, aO, v, aP, aQ, T int32
	var aR, aS, k, l, aT, U, aU, V, w, x, aV, W, i, aW, aX, aY int32
	var aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, a8, a9, b, n, y, o int32
	var z, X, Y, Z, A, ba, bb, bc, bd, be, bf, bg, B, bh, bi, aa int32
	var bj, bk, bl, ab, ac, bm, bn, p, q, C, D, bo, ad, bp, bq, ae int32
	var br, af, bs, bt, ag, bu, bv, bw, r, E, F, G, bx, by, ah, bz int32
	var ai, bA, aj, ak, al, am, an, bB, bC, bD, bE, bF, bG, f, bH, bI int32
	var bJ, bK, bL, H, I, ao, bM, bN, bO, J, K, L, N, O, bP, ap int32
	var bQ, s, bR, aq, ar, as, at, au, av, bS, bT, bU, bV, bW, bX, j int32
	var bY, bZ, b0 int32
	g = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	d = l0
	t = g
	P = g
	Q = g
	R = g
	S = g
	u = g
f:
	aI = m.G1
	if aI == 2 {
		goto g
	}
	v = g
h:
	aP = m.G1
	if aP == 0 {
		goto i
	}
	k = P
	l = Q
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	w = R
	x = S
l:
	aV = m.G1
	W = 0
	if base.B2i32(aV == W)|base.B2i32(v == W) != 0 {
		goto m
	}
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	J = t
	K = k
	L = w
	N = x
	O = u
p:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	s = L
a:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 28
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d = aB
	t = aH
	P = aC
	Q = aD
	R = aE
	S = aF
	u = aG
	goto f
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = av
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aq
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 28
	m.StepsLeft = c
	return 0
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	v = aO
	goto h
i:
	aQ = m.G0
	T = aQ - 16
	m.G0 = T
	aR = *(*int32)(unsafe.Add(a, uint32(d+128)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	k = aS
	l = T
	goto j
k:
	if k != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(d+148)))
		aU = *(*int32)(unsafe.Add(a, uint32(k)))
		V = aU >> 15
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
		*(*int32)(unsafe.Add(a, uint32(l))) = U
		w = U
		x = V
		goto l
	}
	s = 0
	goto a
m:
	i = 0
	aW = m.G1
	if aW == 2 {
		goto t
	}
	b = d
	n = i
	y = 16874819
	o = l
	z = i
	X = i
	Y = i
	Z = i
	A = i
u:
	ba = m.G1
	if ba == 2 {
		goto v
	}
	B = i
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	p = n
	q = X
	C = Y
	D = Z
y:
	bo = m.G1
	ad = 0
	if base.B2i32(bo == ad)|base.B2i32(B == ad) != 0 {
		goto z
	}
	ae = p
A:
	br = m.G1
	if br == 0 {
		goto B
	}
	r = b
	E = ae
	F = z
	G = A
C:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(B == 1) != 0 {
		goto D
	}
	ai = r
E:
	bA = m.G1
	if bA == 0 {
		goto F
	}
c:
	bK = m.G1
	if bK == 1 {
		aq = t
		ar = k
		as = w
		at = x
		au = u
		av = 0
		goto b
	}
	goto n
t:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a1
	n = a9
	y = a2
	o = a3
	z = a4
	X = a5
	Y = a6
	Z = a7
	A = a8
	goto u
d:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = an
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = am
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 36
	goto c
v:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	B = bg
	goto w
x:
	bi = m.G0
	aa = bi - 16
	m.G0 = aa
	if n != 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ab = bk - bl
	ac = b + 144
H:
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	bn = *(*int32)(unsafe.Add(a, uint32(b+180)))
	p = bn
	q = aa
	C = ab
	D = bm
	goto y
G:
	bj = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ab = bj
	ac = n + 8
	goto H
z:
	m.StepsLeft = c - 1
	bp = Fn5032(m, p)
	a = m.M
	c = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		aj = b
		ak = p
		al = z
		am = A
		an = 0
		goto d
	}
	ae = bp
	goto A
B:
	af = b + 240
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	bt = bs | 4096
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	ag = b + 260
	bu = *(*int32)(unsafe.Add(a, uint32(ag)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+152)))
	bw = *(*int32)(unsafe.Add(a, uint32(b+156)))
	r = bw
	E = ag
	F = bu
	G = bv
	goto C
D:
	m.StepsLeft = c - 1
	by = Fn3992(m, F, G, D, C, r, y, o)
	a = m.M
	c = m.StepsLeft
	ah = 1
	bz = m.G1
	if bz == ah {
		aj = r
		ak = E
		al = F
		am = G
		an = ah
		goto d
	}
	ai = by
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(E))) = ai
	m.G0 = q + 16
	goto c
o:
	H = 1
	I = k + 4
	if I == 0 {
		s = H
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+144)))
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if ao != bM {
		s = H
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d+260)))
	bO = *(*int32)(unsafe.Add(a, uint32(d+28)))
	J = bO
	K = I
	L = H
	N = ao
	O = bN
	goto p
q:
	m.StepsLeft = c - 1
	Fn6334(m, d, O, K, N, J)
	a = m.M
	c = m.StepsLeft
	ap = 1
	bQ = m.G1
	if bQ == ap {
		aq = J
		ar = K
		as = L
		at = N
		au = O
		av = ap
		goto b
	}
	goto r
s:
	m.G0 = l + 16
	m.StepsLeft = c
	return s
}
func Fn6414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, j, V, W, X, Y, k, f, g, l, Z, aa int32
	var ab, ac, ad, ae, af, n, ag, E, ah, ai, c, aj, ak, o, al, s int32
	var am, an, ao, ap, aq, h, ar, as, at, au, av, t, u, p, F, G int32
	var aw, ax, ay, az, aA, aB, aC, H, aD, aE, v, I, aF, aG, aH, w int32
	var x, aI, J, aJ, aK, K, aL, aM, aN, aO, aP, aQ, aR, i, aS, aT int32
	var aU, L, N, aV, e, aW, O, aX, aY, d, aZ, P, y, q, a0, a1 int32
	var a2, a3, a4, a5, z, A, B, C, D, a6, a7, a8, a9, ba, bb, r int32
	var bc, bd, be int32
	Q = m.G1
	if Q == 2 {
		goto d
	}
	k = l0
	f = l1
	g = l2
	l = 1
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	n = 0
g:
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(n == E) != 0 {
		goto h
	}
	c = l
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	o = k
k:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(n == 1) != 0 {
		goto l
	}
	e = f
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	y = o
	q = g
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
q:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(n == 2) != 0 {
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
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = V
	f = W
	g = Y
	l = X
	goto e
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = D
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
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
	n = af
	goto g
h:
	m.StepsLeft = b - 1
	ah = Fn6413(m, k, f, l, g)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		z = k
		A = f
		B = g
		C = l
		D = 0
		goto b
	}
	c = ah
	goto i
j:
	ak = *(*int32)(unsafe.Add(a, _consts[77]))
	o = ak
	goto k
l:
	s = 0
	am = m.G1
	if am == 2 {
		goto t
	}
	t = o
	u = 32
	p = 18074496
	F = s
	G = s
u:
	aw = m.G1
	if aw == 2 {
		goto v
	}
	H = s
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	w = F
	x = G
y:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(H == J) != 0 {
		goto z
	}
	K = p
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = 1
	aV = m.G1
	if aV == N {
		z = o
		A = f
		B = g
		C = c
		D = N
		goto b
	}
	e = L
	goto m
t:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = ar
	u = as
	p = at
	F = av
	G = au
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
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	L = 0
	goto c
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	H = aC
	goto w
x:
	aE = m.G0
	v = aE - 16
	m.G0 = v
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	aF = *(*int32)(unsafe.Add(a, uint32(I+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+328)))
	w = aH
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn4474(m, w, t, u, p)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto C
	}
	K = aJ
	goto A
B:
	m.G0 = x + 16
	L = K
	goto c
n:
	O = e + 20
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if aX&1 == 0 {
		goto D
	}
	d = O
E:
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aZ)
	P = d + 24
	*(*int32)(unsafe.Add(a, uint32(d+8))) = P
	*(*int64)(unsafe.Add(a, uint32(P))) = 44667633799
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c
	y = base.B2i32(c == 0)
	q = d
	goto o
D:
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	d = aY
	goto E
p:
	if y != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4467(m, e, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		z = y
		A = e
		B = q
		C = c
		D = 2
		goto b
	}
	goto a
s:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	a5 = a4 | 512
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(a5)
	m.StepsLeft = b
	return e
}
func Fn6478(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, R, S, T, U, V, s, W, X, t, u, Y, Z, aa, ab, ac int32
	var ad, ae, i, af, ag, v, j, w, x, f, k, y, l, z, ah, n int32
	var A, B, o, ai, d, c, C, p, D, aj, E, ak, F, al, am, G int32
	var an, H, I, J, ao, ap, g, aq, K, L, ar, as, q, at, h, au int32
	var av, r, aw, N, ax, ay, O, P, az, aA, aB, aC, aD, aE, Q, aF int32
	var aG, aH int32
	e = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	t = l0
	u = e
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	i = e
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	c = t
	C = e
	p = u
	D = e
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	g = c
l:
	aq = m.G1
	K = 0
	if base.B2i32(aq == K)|base.B2i32(i == K) != 0 {
		goto m
	}
	q = g
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	h = q
c:
	au = m.G1
	if au == 0 {
		goto p
	}
	r = h
q:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	X = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = W
	u = X
	goto f
d:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = P
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = p
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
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
	i = ae
	goto h
i:
	ag = m.G0
	v = 16
	j = ag - v
	m.G0 = j
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(x+v)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	l = y & 2147418113
	if l == 858980353 {
		d = f
		goto a
	}
	if l == 1145307137 {
		d = f
		goto a
	}
	if y&2 == 0 {
		goto u
	}
	B = k
	o = l
v:
	if o == 858980353 {
		d = f
		goto a
	}
	if o == 1145307137 {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B-4)))
	d = ai
a:
	c = d
	C = x
	p = j
	D = base.B2i32(d == 0)
	goto j
u:
	z = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z-4)))
	n = ah & -4
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A&2 == 0 {
		z = n
		goto w
	}
	B = n
	o = A & 2147418113
	goto v
k:
	if D != 0 {
		goto b
	}
	E = c & 3
	switch E - 1 {
	case 0:
		goto x
	default:
	case 2:
		h = c
		goto c
	}
	if c&255 == 14 {
		goto b
	}
	if E == 0 {
		goto y
	}
z:
	F = c + 20
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if al&1 != 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	G = am
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	H = an & 2
	if H == 0 {
		h = H
		goto c
	}
b:
	ap = *(*int32)(unsafe.Add(a, _consts[77]))
	g = ap
	goto l
x:
	I = *(*int32)(unsafe.Add(a, uint32(c&-4+4)))
	J = *(*int32)(unsafe.Add(a, uint32(C+44)))
	ao = base.B2i32(I != J)
	if I != J {
		h = ao
		goto c
	}
	goto b
y:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&31 == 20 {
		goto b
	}
	goto z
A:
	G = F
	goto B
m:
	L = 1
	m.StepsLeft = b - 1
	ar = Fn6416(m, g, L)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == L {
		O = g
		P = 0
		goto d
	}
	q = ar
	goto n
o:
	m.G0 = p + 16
	m.StepsLeft = b
	return q
p:
	av = *(*int32)(unsafe.Add(a, _consts[31]))
	r = av
	goto q
r:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16853984, 0)
	a = m.M
	b = m.StepsLeft
	N = 1
	ax = m.G1
	if ax == N {
		O = r
		P = N
		goto d
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, I, J, K, L, N, g, O, P, Q, R, b, h, p, y, S int32
	var T, U, V, W, X, Y, i, Z, aa, z, d, ab, A, ac, ad, q int32
	var ae, e, af, ag, ah, B, f, j, ai, C, r, aj, D, E, k, l int32
	var ak, F, al, am, G, H, an, n, s, ao, ap, t, aq, ar, as, u int32
	var v, w, at, au, av, aw, ax, ay, o, az, aA, aB int32
	x = 0
	I = m.G1
	if I == 2 {
		goto f
	}
	b = l0
	h = l1
	p = l2
	y = x
g:
	S = m.G1
	if S == 2 {
		goto h
	}
	i = x
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	d = y
k:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(i == A) != 0 {
		goto l
	}
	q = h
m:
	ae = m.G1
	if ae != 0 {
		goto n
	}
	e = base.B2i32(q == 0)
o:
	af = m.G1
	if af == 0 {
		goto p
	}
	k = b
	l = e
q:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	G = k
	H = l
u:
	an = m.G1
	if an == 0 {
		goto v
	}
	n = G
	s = H
c:
	ao = m.G1
	if ao == 0 {
		goto w
	}
	t = n
x:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	as = m.G1
	if as == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = O
	h = R
	p = P
	y = Q
	goto g
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = w
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	m.StepsLeft = c
	return 0
h:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	i = Y
	goto i
j:
	aa = m.G0
	z = aa - 32
	m.G0 = z
	d = z
	goto k
l:
	m.StepsLeft = c - 1
	ac = Fn6539(m, p, b, h)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		u = b
		v = h
		w = 0
		goto b
	}
	q = ac
	goto m
n:
	e = q
	goto o
p:
	if e != 0 {
		G = b
		H = e
		goto u
	}
	if b&255 == 14 {
		n = b
		s = e
		goto c
	}
	if b == 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag&31 == 20 {
		n = b
		s = e
		goto c
	}
d:
	ah = *(*int32)(unsafe.Add(a, _consts[31]))
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	f = b + 4
a:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto B
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ai&8220 != 0 {
		goto C
	}
	D = j
D:
	E = D
E:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	k = d + 16
	l = ah
	goto q
e:
	switch b {
	case 0:
		f = 18725124
		goto a
	default:
	case 2:
		goto F
	case 6:
		goto G
	}
	if b&1 != 0 {
		goto H
	}
	B = 18726620
I:
	f = B
	goto a
G:
	f = 18725120
	goto a
F:
	f = 18725116
	goto a
H:
	B = 18725052
	goto I
B:
	E = 0
	goto E
C:
	C = j
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = *(*int32)(unsafe.Add(a, uint32(C+20)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if aj&8220 != 0 {
		C = r
		goto J
	}
	D = r
	goto D
r:
	m.StepsLeft = c - 1
	Fn3993(m, l, 16996832, k)
	a = m.M
	c = m.StepsLeft
	F = 1
	al = m.G1
	if al == F {
		u = k
		v = l
		w = F
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = d + 32
	m.StepsLeft = c
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	ap = *(*int32)(unsafe.Add(a, _consts[31]))
	t = ap
	goto x
y:
	m.StepsLeft = c - 1
	Fn3993(m, t, 16997927, d)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		u = t
		v = s
		w = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, u, N, O, P, g, d, y, Q, R, S, T int32
	var U, V, W, e, X, o, Y, z, p, v, Z, aa, c, f, ab, ac int32
	var A, B, ad, ae, af, h, ag, q, ah, C, ai, aj, r, ak, al, am int32
	var D, s, t, i, an, ao, ap, w, E, F, aq, G, ar, as, j, k int32
	var l, n, at, au, av, aw, ax, ay, x, az, aA, aB int32
	H = m.G1
	if H == 2 {
		goto c
	}
	g = l0
	d = l1
	y = l2
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	e = 0
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	o = base.B2i32(2 <= uint32(g))
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	p = g
	v = o
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	c = p
	f = v
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
n:
	ac = m.G1
	A = 0
	if base.B2i32(ac == A)|base.B2i32(e == A) != 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
r:
	af = m.G1
	if af != 0 {
		goto s
	}
	h = base.B2i32(c&1 == 0)
t:
	ag = m.G1
	if ag == 0 {
		goto u
	}
	q = c
v:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	aj = m.G1
	if aj == 0 {
		goto y
	}
	r = q
z:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	D = f
B:
	s = r
	t = h
	i = D
b:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	ap = m.G1
	if ap == 0 {
		goto E
	}
	w = s
	E = t
	F = i
F:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	as = m.G1
	if as == 0 {
		goto I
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
	u = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = *(*int32)(unsafe.Add(a, uint32(u)+8))
	g = N
	d = O
	y = P
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = n
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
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
	o = y
	goto h
i:
	if o != 0 {
		w = g
		E = d
		F = o
		goto F
	}
	z = 1
	p = base.B2i32(g != z)
	v = z
	goto j
k:
	if p != 0 {
		s = p
		t = d
		i = v
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	c = aa
	f = 0
	goto l
m:
	switch c {
	case 0:
	default:
		goto r
	case 6:
		s = c
		t = d
		i = f
		goto b
	}
	goto n
o:
	B = 1
	m.StepsLeft = b - 1
	Fn9688(m, B)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == B {
		j = c
		k = d
		l = f
		n = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h = d
	goto t
u:
	if h != 0 {
		r = c
		goto z
	}
	q = c >> 1
	goto v
w:
	m.StepsLeft = b - 1
	Fn9688(m, q)
	a = m.M
	b = m.StepsLeft
	C = 1
	ai = m.G1
	if ai == C {
		j = q
		k = h
		l = f
		n = C
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	al = Fn5901(m, r)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		j = r
		k = h
		l = f
		n = 2
		goto a
	}
	D = al
	goto B
C:
	m.StepsLeft = b - 1
	Fn9688(m, i)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		j = s
		k = t
		l = i
		n = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	G = 1
	m.StepsLeft = b - 1
	Fn8601(m, w, 0, G)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == G {
		j = w
		k = E
		l = F
		n = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6789(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, al, am, an, ao, q, ap, aq, ar, as, c, i, P, j, at int32
	var au, av, aw, ax, ay, az, r, aA, g, aB, aC, Q, R, F, e, k int32
	var aD, s, G, H, aE, S, aF, aG, T, aH, aI, U, aJ, V, l, W int32
	var X, aK, I, aL, aM, aN, aO, aP, t, aQ, aR, aS, aT, f, u, Y int32
	var Z, aU, aV, aW, aX, aY, aZ, a0, n, a1, a2, aa, a3, v, d, a4 int32
	var ab, a5, ac, a6, a7, ad, a8, a9, ae, w, ba, bb, af, bc, x, bd int32
	var be, bf, bg, h, bh, bi, bj, bk, y, z, bl, bm, bn, bo, bp, bq int32
	var A, br, bs, bt, ag, ah, bu, ai, aj, bv, bw, o, B, C, D, bx int32
	var by, bz, J, K, L, N, O, bA, bB, bC, bD, bE, bF, E, bG, bH int32
	var bI int32
	p = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	c = l0
	i = p
	P = p
	j = p
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	r = p
i:
	aA = m.G1
	if aA != 0 {
		goto j
	}
	g = base.B2i32(c == 0)
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	F = i
	e = g
	k = j
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	H = F
o:
	aE = m.G1
	S = 0
	if base.B2i32(aE == S)|base.B2i32(r == S) != 0 {
		goto p
	}
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	T = H
s:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto t
	}
	U = c + 20
	if k&1 == 0 {
		goto u
	}
	V = U
v:
	l = V
	W = base.B2i32(e != 18076136)
w:
	if W != 0 {
		goto x
	}
	X = 1
y:
	if X != 0 {
		goto z
	}
	aj = c
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	o = aj
	B = l
	C = e
	D = k
c:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(r == 2) != 0 {
		goto C
	}
D:
	bz = m.G1
	if bz == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = ap
	i = as
	P = aq
	j = ar
	goto g
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = O
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(E))) = J
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = N
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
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
	r = az
	goto i
j:
	g = P
	goto k
l:
	if g != 0 {
		o = c
		B = i
		C = g
		D = j
		goto c
	}
	if c&3 != 0 {
		o = c
		B = i
		C = g
		D = j
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		o = c
		B = i
		C = g
		D = j
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = Q & -2
	F = R
	e = R
	k = Q
	goto m
n:
	s = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18076036 {
		T = s
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if G != 0 {
		s = G
		goto F
	}
	H = G
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, e, 18076036)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		J = c
		K = H
		L = e
		N = k
		O = 0
		goto d
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	l = T
	W = e
	goto w
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aJ
	goto v
x:
	X = aH
	goto y
z:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(r == 1) != 0 {
		goto G
	}
	ai = c
H:
	aj = ai
	goto A
G:
	I = 0
	aL = m.G1
	if aL == 2 {
		goto I
	}
	f = l
	u = c
	Y = I
	Z = I
J:
	aU = m.G1
	if aU == 2 {
		goto K
	}
	n = I
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	v = Y
	d = Z
N:
	a4 = m.G1
	if v != 0 {
		goto O
	}
	ab = 1
P:
	if ab == 0 {
		goto a
	}
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(n == ac) != 0 {
		goto Q
	}
	ad = v
R:
	a8 = m.G1
	if a8 == 0 {
		goto S
	}
	w = ad
T:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(n == 1) != 0 {
		goto U
	}
	x = w
V:
	bd = m.G1
	if bd == 0 {
		goto W
	}
X:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(n == 2) != 0 {
		goto Y
	}
	h = x
Z:
	bh = m.G1
	if bh == 0 {
		goto aa
	}
ab:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(n == 3) != 0 {
		goto ac
	}
a:
	bk = m.G1
	if bk == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = 1
	bu = m.G1
	if bu == ah {
		J = c
		K = l
		L = e
		N = k
		O = ah
		goto d
	}
	ai = ag
	goto H
I:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = aQ
	u = aT
	Y = aR
	Z = aS
	goto J
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = z
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	ag = 0
	goto e
K:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	n = a0
	goto L
M:
	a2 = m.G0
	aa = a2 - 32
	m.G0 = aa
	a3 = *(*int32)(unsafe.Add(a, uint32(f+2500)))
	v = a3
	d = aa
	goto N
O:
	ab = a4
	goto P
Q:
	m.StepsLeft = b - 1
	a6 = Fn6775(m, d, 16, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		y = v
		z = 0
		goto b
	}
	ad = a6
	goto R
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(a9) <= 1 {
		goto ae
	}
	ae = 4
af:
	w = ae
	goto T
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	ae = 5
	goto af
U:
	m.StepsLeft = b - 1
	bb = Fn3274(m, d, w, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	af = 1
	bc = m.G1
	if bc == af {
		y = w
		z = af
		goto b
	}
	x = bb
	goto V
W:
	m.StepsLeft = b - 1
	Fn9829(m, d, 16)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	bf = Fn6776(m, 18076100, f, x)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		y = x
		z = 2
		goto b
	}
	h = bf
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	if u == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	if h&3 != 0 {
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4467(m, u, h)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		y = h
		z = 3
		goto b
	}
	goto a
ad:
	m.G0 = d + 32
	ag = f
	goto e
B:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b
	return bw
C:
	m.StepsLeft = b - 1
	Fn4020(m, o, 16847999)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		J = o
		K = B
		L = C
		N = D
		O = 2
		goto d
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6826(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, P, Q, R, S, T, d, U, V, W, X, Y, b, h, x, y int32
	var z, Z, aa, ab, ac, ad, ae, af, p, ag, ah, ai, q, aj, A, i int32
	var e, j, ak, k, al, B, am, an, l, ao, ap, C, D, E, aq, n int32
	var ar, r, F, s, t, u, o, v, as, at, G, au, H, av, I, aw int32
	var J, w, ax, K, L, N, O, ay, az, aA, aB, aC, aD, f, aE, aF int32
	var aG int32
	g = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	b = l0
	h = l1
	x = g
	y = g
	z = g
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	p = g
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	i = x
	e = y
	j = z
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	k = i
k:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(p == B) != 0 {
		goto l
	}
	l = e
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	C = l
o:
	D = k
	E = C
p:
	aq = m.G1
	if aq != 0 {
		goto q
	}
	n = base.B2i32(j == 2)
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
	u = b
	o = n
	v = E
t:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
	H = u
v:
	av = m.G1
	if base.B2i32(av == 0)&base.B2i32(v < H) != 0 {
		w = o
		goto a
	}
	I = o
w:
	aw = m.G1
	if aw != 0 {
		goto x
	}
	J = 6
y:
	w = J
a:
	ax = m.G1
	if ax == 0 {
		goto z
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
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = U
	h = Y
	x = V
	y = W
	z = X
	goto e
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = O
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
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
	p = af
	goto g
h:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	if ah&4064 != 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+20)))
	q = ai
B:
	aj = *(*int32)(unsafe.Add(a, uint32(q+4)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	i = base.B2i32(A == 2)
	e = A
	j = aj
	goto i
A:
	q = b + 16
	goto B
j:
	if i != 0 {
		D = i
		E = e
		goto p
	}
	k = 0
	goto k
l:
	m.StepsLeft = c - 1
	am = Fn6852(m, e, h)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		K = b
		L = k
		N = e
		O = 0
		goto b
	}
	l = am
	goto m
n:
	ap = base.B2i32(0 < l)
	if 0 < l {
		w = k
		goto a
	}
	C = ap
	goto o
q:
	n = D
	goto r
s:
	if n != 0 {
		I = n
		goto w
	}
	r = 0
	if b == r {
		s = b
		t = r
		goto c
	}
	if b&3 != 0 {
		s = b
		t = 0
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	s = F
	t = F >> 31
c:
	u = s
	o = r
	v = t
	goto t
u:
	m.StepsLeft = c - 1
	at = Fn6852(m, h, j)
	a = m.M
	c = m.StepsLeft
	G = 1
	au = m.G1
	if au == G {
		K = u
		L = o
		N = v
		O = G
		goto b
	}
	H = at
	goto v
x:
	J = I
	goto y
z:
	m.StepsLeft = c
	return w
}
func Fn6920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ac, ad, ae, af, ag, A, ah, ai, aj, f, l, i, ak, al, am int32
	var an, ao, ap, aq, j, ar, as, P, Q, at, au, av, n, o, aw, R int32
	var S, ax, ay, az, aA, aB, B, aC, aD, aE, g, k, T, aF, aG, aH int32
	var aI, aJ, aK, aL, p, aM, U, aN, q, V, aO, W, aP, aQ, C, aR int32
	var c, aS, r, aT, aU, aV, aW, X, aX, D, aY, h, aZ, a0, a1, Y int32
	var a2, E, F, G, a3, a4, a5, a6, a7, a8, H, a9, ba, bb, s, bc int32
	var I, bd, Z, e, be, d, bf, t, bg, bh, aa, bi, J, bj, u, K int32
	var bk, ab, bl, bm, v, w, bn, bo, L, bp, bq, br, x, y, z, bs int32
	var bt, bu, bv, bw, bx, N, by, bz, bA int32
	O = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	f = l0
	l = l1
	i = l2
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	j = O
i:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto j
	}
	P = base.B2i32(2 <= uint32(f))
k:
	if P != 0 {
		goto l
	}
	Q = 1
m:
	if Q != 0 {
		goto n
	}
	u = f
	K = l
o:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 2) != 0 {
		goto p
	}
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	v = u
	w = K
c:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	L = v
t:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 3) != 0 {
		goto u
	}
v:
	br = m.G1
	if br == 0 {
		goto w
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
	A = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+8))
	f = ah
	l = ai
	i = aj
	goto g
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = z
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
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
	P = O
	goto k
l:
	Q = ar
	goto m
n:
	at = m.G1
	if at == 0 {
		goto x
	}
	n = f
	o = l
y:
	aw = m.G1
	R = 0
	if base.B2i32(aw == R)|base.B2i32(j == R) != 0 {
		goto z
	}
	I = n
A:
	bd = m.G1
	if bd == 0 {
		goto B
	}
	Z = I
	e = o
C:
	be = m.G1
	if be == 0 {
		goto D
	}
	t = Z
E:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 1) != 0 {
		goto F
	}
	J = t
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	u = J
	K = e
	goto o
x:
	if f != 0 {
		Z = f
		e = l
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+16)))
	av = *(*int32)(unsafe.Add(a, uint32(i+12)))
	n = av
	o = au
	goto y
z:
	S = 0
	ax = m.G1
	if ax == 2 {
		goto I
	}
	g = n
	k = o
	T = S
J:
	aF = m.G1
	if aF == 2 {
		goto K
	}
	p = S
L:
	aM = m.G1
	U = 1
	aN = m.G1
	if aN != 0 {
		goto M
	}
	q = base.B2i32(g&U == 0)
N:
	if q != 0 {
		goto O
	}
	V = U
P:
	if V != 0 {
		goto Q
	}
	c = g
R:
	aS = m.G1
	if aS != 0 {
		goto S
	}
	r = base.B2i32(c == 0)
T:
	aT = m.G1
	if aT == 0 {
		goto U
	}
V:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
	D = c
X:
	aY = m.G1
	if aY == 0 {
		goto Y
	}
	h = D
d:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(p == 2) != 0 {
		goto Z
	}
	Y = h
aa:
	a2 = m.G1
	if a2 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		x = n
		y = o
		z = 0
		goto a
	}
	I = s
	goto A
I:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 12
	aB = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g = aC
	k = aE
	T = aD
	goto J
e:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = G
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	s = 0
	goto b
K:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	p = aL
	goto L
M:
	q = T
	goto N
O:
	V = aM
	goto P
Q:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(p == W) != 0 {
		goto ac
	}
	C = g
ad:
	aR = m.G1
	if aR == 0 {
		goto ae
	}
	c = C
	goto R
ac:
	m.StepsLeft = b - 1
	aP = Fn5912(m, g, k, 3697)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		E = g
		F = q
		G = 0
		goto e
	}
	C = aP
	goto ad
ae:
	s = C
	goto b
S:
	r = q
	goto T
U:
	if r != 0 {
		h = c
		goto d
	}
	if c&2 != 0 {
		h = c
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 10 {
		h = c
		goto d
	}
	goto V
W:
	m.StepsLeft = b - 1
	aW = Fn3321(m, c, k)
	a = m.M
	b = m.StepsLeft
	X = 1
	aX = m.G1
	if aX == X {
		E = c
		F = r
		G = X
		goto e
	}
	D = aW
	goto X
Y:
	s = D
	goto b
Z:
	m.StepsLeft = b - 1
	a0 = Fn5943(m, h, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		E = h
		F = r
		G = 2
		goto e
	}
	Y = a0
	goto aa
ab:
	s = Y
	goto b
B:
	m.StepsLeft = b
	return I
D:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d&1 == 0 {
		goto af
	}
ag:
	t = d
	goto E
af:
	if d == 0 {
		v = d
		w = e
		goto c
	}
	if d&2 != 0 {
		v = d
		w = e
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if bf&31 != 10 {
		v = d
		w = e
		goto c
	}
	goto ag
F:
	m.StepsLeft = b - 1
	bh = Fn6887(m, i, t, 3867)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bi = m.G1
	if bi == aa {
		x = t
		y = e
		z = aa
		goto a
	}
	J = bh
	goto G
H:
	m.StepsLeft = b
	return J
p:
	ab = 1
	m.StepsLeft = b - 1
	Fn8601(m, u, 0, ab)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == ab {
		x = u
		y = K
		z = 2
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	L = bo
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16829342, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		x = L
		y = w
		z = 3
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7409(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ah, ai, aj, ak, al, i, am, an, ao, ap, b, d, F, G, aq int32
	var ar, as, at, au, av, aw, H, ax, v, ay, I, w, az, J, K, L int32
	var j, x, aA, N, k, aB, aC, aD, aE, aF, g, aG, aH, aI, aJ, aK int32
	var f, e, O, P, Q, aL, aM, aN, aO, aP, aQ, aR, y, aS, aT, R int32
	var S, T, aU, z, l, n, aV, aW, aX, o, p, aY, U, aZ, a0, A int32
	var a1, a2, V, q, B, W, a3, a4, C, r, a5, s, a6, a7, X, D int32
	var a8, Y, Z, aa, ab, ac, a9, ba, bb, bc, bd, be, h, bf, bg, bh int32
	var ad, bi, E, bj, bk, bl, ae, bm, af, ag, bn, bo, bp, bq, br, bs int32
	var bt, t, bu, bv, bw int32
	u = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	b = l0
	d = l1
	F = u
	G = u
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	H = u
g:
	ax = m.G1
	if ax != 0 {
		goto h
	}
	v = b & 67108864
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	w = v
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	j = w
	x = G
m:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(H == N) != 0 {
		goto n
	}
	E = j
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	af = b
s:
	ag = af
t:
	bn = m.G1
	if bn == 0 {
		goto u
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
	b = am
	d = an
	F = ao
	G = ap
	goto e
v:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = x
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	m.StepsLeft = c
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	H = aw
	goto g
h:
	v = F
	goto i
j:
	if v != 0 {
		ag = b
		goto t
	}
	if d&67108864 == 0 {
		w = base.B2i32(d&268435456 == 0)
		goto k
	}
	if b&268435456 != 0 {
		goto w
	}
	I = 67108864
x:
	m.StepsLeft = c
	return b&1677197312 | I
w:
	I = 335544321
	goto x
l:
	if w != 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, _consts[78]))
	K = 524287
	L = 20
	j = d&K*L + J
	x = J + b&K*L
	goto m
n:
	k = 0
	aB = m.G1
	if aB == 2 {
		goto y
	}
	f = x
	e = j
	O = k
	P = k
	Q = k
z:
	aL = m.G1
	if aL == 2 {
		goto A
	}
	y = k
B:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	z = O
	l = P
	n = Q
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	o = z
	p = l
F:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(y == U) != 0 {
		goto G
	}
	A = f
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	V = o
J:
	q = A
	B = V
	W = p
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	C = e
	r = B
M:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(y == 1) != 0 {
		goto N
	}
	X = r
O:
	D = X
a:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bi = m.G1
	if bi == 1 {
		goto v
	}
	E = ad
	goto o
y:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = aG
	e = aK
	O = aH
	P = aI
	Q = aJ
	goto z
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ac
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	ad = 0
	goto b
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	y = aR
	goto B
C:
	aT = m.G0
	R = aT - 16
	m.G0 = R
	S = 18
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+S))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f+S))))
	z = T
	l = base.B2i32(T == aU)
	n = R
	goto D
E:
	if l != 0 {
		q = f
		B = z
		W = l
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, _consts[78]))
	aX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	o = 0
	p = aW + aX&524287*20
	goto F
G:
	m.StepsLeft = c - 1
	aZ = Fn7410(m, f, p)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		Y = f
		Z = e
		aa = o
		ab = p
		ac = 0
		goto c
	}
	A = aZ
	goto H
I:
	if A == 0 {
		D = o
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	V = a2
	goto J
L:
	if B&255 == 1 {
		a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
		C = a4
		r = n + 15
		goto M
	}
	D = q
	goto a
N:
	s = 1
	m.StepsLeft = c - 1
	a6 = Fn7401(m, q, C, s, r, s)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == s {
		Y = q
		Z = C
		aa = r
		ab = W
		ac = s
		goto c
	}
	X = a6
	goto O
P:
	m.G0 = n + 16
	ad = D
	goto b
p:
	if E != 0 {
		goto Q
	}
	if b&268435456 != 0 {
		goto R
	}
	ae = 67108864
S:
	m.StepsLeft = c
	return (b|d)&1677197312 | ae
Q:
	bk = *(*int32)(unsafe.Add(a, _consts[78]))
	bl = base.I32_div_s(E-bk, int32(20))
	m.StepsLeft = c
	return bl | b&1677197312
R:
	ae = 335544321
	goto S
r:
	af = b&2079850496 | d&524287
	goto s
u:
	m.StepsLeft = c
	return ag
}
func Fn7418(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, y, z, A, B, C, D, c, E, F, G, H, I, J, K int32
	var l, L, N, n, O, P, Q, R, S, i, T, U, V, d, o, p int32
	var W, X, Y, Z, aa, ab, ac, j, ad, q, ae, f, g, af, ag, h int32
	var ah, r, ai, aj, s, ak, t, al, am, u, v, an, ao, ap, aq, ar int32
	var as, k, at, au, av, aw, ax, ay, az, aA, aB, w, aC, aD, aE, aF int32
	var aG int32
	e = 0
	x = m.G1
	if x == 2 {
		goto e
	}
	c = l0
f:
	E = m.G1
	if E == 2 {
		goto g
	}
	l = e
h:
	L = m.G1
	if L == 0 {
		goto i
	}
j:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(l == n) != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
e:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	c = D
	goto f
m:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + w
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + w
	m.StepsLeft = b
	return
g:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto h
i:
	if 65 <= uint32(c) {
		goto n
	}
	switch c - 9 {
	case 0, 10:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[79]))) = 0
b:
	goto j
n:
	*(*int32)(unsafe.Add(a, _consts[39])) = 28
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[39])) = 28
	goto b
k:
	O = m.G1
	if O == 2 {
		goto p
	}
	d = c
	o = e
	p = e
q:
	W = m.G1
	if W == 2 {
		goto r
	}
	j = e
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
	f = o
	g = p
u:
	af = m.G1
	if af == 0 {
		goto v
	}
	h = g
w:
	ah = m.G1
	r = 0
	if base.B2i32(ah == r)|base.B2i32(j == r) != 0 {
		goto x
	}
y:
	aj = m.G1
	if aj == 0 {
		goto a
	}
	s = h
z:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
c:
	am = m.G1
	if am == 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = T
	o = V
	p = U
	goto q
a:
	aw = m.G1
	if aw == 1 {
		goto m
	}
	goto l
d:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	goto a
r:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	j = ac
	goto s
t:
	if !(65 <= uint32(d)) {
		q = d << 2
		ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[79])))
		f = ae
		g = q
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 28
	goto a
v:
	if f != 0 {
		s = g
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	h = ag
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = h
		v = 0
		goto d
	}
	goto y
A:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	t = 1
	al = m.G1
	if al == t {
		u = s
		v = t
		goto d
	}
	goto c
	goto c
}
func Fn7501(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var k, l, n, D, o, E, p, q, r, d, s, e, j, g, F, t int32
	var u, v, G, H, w, x, y, I, f, b, J, K, L, N, h, z int32
	var i, O, A, B, C int32
	var P int64
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(k) < uint32(l) {
		n = 20
		D = *(*int32)(unsafe.Add(a, uint32(l1+n)))
		o = l0 + 2
		E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		q = l0 + n
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		d = int32(int64(r) + int64(int32(8)<<(uint(p)%32)))
		s = l0 + 12
		e = 0
		j = k
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			g = D + j<<3
			F = *(*int32)(unsafe.Add(a, uint32(g)))
			if F != -1 {
				t = r + e<<3
				if g != t {
					P = *(*int64)(unsafe.Add(a, uint32(g)))
					*(*int64)(unsafe.Add(a, uint32(t))) = P
				} else {
				}
				if base.B2i32(uint32(p) < 5)|base.B2i32(d == 0) != 0 {
				} else {
					u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
					v = -1
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
					w = *(*int32)(unsafe.Add(a, uint32(g)))
					x = w
					y = w
					for {
						c--
						if c < 0 {
							c = base.StepsOut(m, c)
						}
						if 5 <= uint32(u) {
							I = *(*int32)(unsafe.Add(a, uint32(q)))
							f = int32(int64(I) + int64(int32(8)<<(uint(u)%32)))
						} else {
							f = 0
						}
						b = x & int32(int64(v<<(uint(G)%32))^int64(v))
						switch H {
						case 0:
							J = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
							h = J
						case 1:
							K = int32(*(*uint16)(unsafe.Add(a, uint32(f+b<<1))))
							h = K
						case 2:
							L = *(*int32)(unsafe.Add(a, uint32(f+b<<2)))
							h = L
						default:
							N = *(*int32)(unsafe.Add(a, uint32(f+b<<2)))
							h = N
						}
						if 2 <= uint32(h) {
							z = int32(uint32(y) >> 11)
							x = z + b*5 + 1
							y = z
							continue
						}
						break
						break
					}
					i = e + 2
					switch E {
					case 0:
						*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(i)
					case 1:
						*(*uint16)(unsafe.Add(a, uint32(d+b<<1))) = uint16(i)
					case 2:
						*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = i
					default:
						*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = i
					}
				}
				O = *(*int32)(unsafe.Add(a, uint32(s)))
				A = 1
				*(*int32)(unsafe.Add(a, uint32(s))) = O + A
				B = e + A
			} else {
				B = e
			}
			C = j + 1
			if C != l {
				e = B
				j = C
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = c
	return
}
func Fn7536(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, z, A, B, C, D, j, E, F, G, e, d, u, H, I, J int32
	var K, L, N, O, f, P, Q, k, b, R, v, l, S, w, T, U int32
	var g, V, W, X, h, Y, Z, x, aa, n, ab, i, o, ac, ad, ae int32
	var y, af, p, q, r, ag, ah, ai, aj, ak, al, s, am, an, ao int32
	t = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	e = l0
	d = l1
	u = t
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	f = t
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	b = u
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	l = e
j:
	S = m.G1
	w = 0
	if base.B2i32(S == w)|base.B2i32(f == w) != 0 {
		goto k
	}
l:
	U = m.G1
	if U == 0 {
		goto m
	}
	g = l
b:
	V = m.G1
	if V == 0 {
		goto n
	}
	h = g
o:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	n = h
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	i = n
	o = d
s:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	y = i
u:
	af = m.G1
	if af == 0 {
		goto v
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
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = E
	d = G
	u = F
	goto d
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = r
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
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
	f = O
	goto f
g:
	Q = m.G0
	k = Q - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1610612736
	b = k
	goto h
i:
	if e != 0 {
		g = e
		goto b
	}
	v = 17013876
	if d == 0 {
		g = v
		goto b
	}
	l = v
	goto j
k:
	m.StepsLeft = c - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	c = m.StepsLeft
	T = m.G1
	if T == 1 {
		p = l
		q = d
		r = 0
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(X)
	h = b + 4
	goto o
p:
	m.StepsLeft = c - 1
	Z = Fn7529(m, h)
	a = m.M
	c = m.StepsLeft
	x = 1
	aa = m.G1
	if aa == x {
		p = h
		q = d
		r = x
		goto a
	}
	n = Z
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	i = b + 4
	o = b + 30
	goto s
t:
	m.StepsLeft = c - 1
	ad = Fn7513(m, 18726576, i, o)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		p = i
		q = o
		r = 2
		goto a
	}
	y = ad
	goto u
v:
	m.G0 = b + 32
	m.StepsLeft = c
	return y
}
func Fn7726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, L, N, O, P, Q, h, R, S, T, U, d, i, c, x, V int32
	var W, X, Y, Z, aa, ab, e, ac, j, ad, ae, y, z, A, af, ag int32
	var ah, ai, B, f, aj, ak, C, D, k, l, al, E, am, an, F, ao int32
	var G, n, ap, H, I, aq, ar, v, as, g, o, at, au, av, p, aw int32
	var ax, J, K, ay, az, aA, aB, q, r, s, t, aC, aD, aE, aF, aG int32
	var aH, u, aI, aJ, aK int32
	_ = az
	w = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	i = l1
	c = l2
	x = w
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	e = w
f:
	ac = m.G1
	if ac != 0 {
		goto g
	}
	j = 2
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
j:
	ae = m.G1
	y = 0
	if base.B2i32(ae == y)|base.B2i32(e == y) != 0 {
		goto k
	}
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
	B = j
p:
	f = B
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	k = d
	l = i
s:
	al = m.G1
	if l != 0 {
		goto t
	}
	E = 1
u:
	if E != 0 {
		goto v
	}
	n = k
w:
	ap = m.G1
	if ap == 0 {
		goto x
	}
	g = n
	o = l
y:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	p = f
A:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto B
	}
	J = base.B2i32(p == 2)
C:
	if J != 0 {
		goto D
	}
	K = 1
E:
	if K != 0 {
		goto F
	}
G:
	aB = m.G1
	if aB == 0 {
		goto H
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
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = R
	i = U
	c = S
	x = T
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = t
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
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
	e = ab
	goto f
g:
	j = x
	goto h
i:
	switch d {
	case 0:
		f = j
		goto q
	case 1:
		goto n
	default:
	}
	goto j
k:
	z = 0
	A = 1
	m.StepsLeft = b - 1
	Fn8601(m, d, z, A)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == A {
		q = d
		r = i
		s = j
		t = z
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	B = ai
	goto p
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	C = 127
	D = int32(uint32(ak)>>22) & C
	k = D
	l = base.B2i32(D != C)
	goto s
t:
	E = al
	goto u
v:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 1) != 0 {
		goto I
	}
	G = k
J:
	n = G
	goto w
I:
	m.StepsLeft = b - 1
	an = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	ao = m.G1
	if ao == F {
		q = k
		r = l
		s = f
		t = F
		goto a
	}
	G = an
	goto J
x:
	H = 0
	if n < H {
		v = H
		goto b
	}
	I = n & 16777215
	aq = *(*int32)(unsafe.Add(a, _consts[16]))
	if aq <= I {
		v = 0
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I<<4)+uint32(_consts[17])))
	v = ar
b:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	g = v
	o = as & 3145728
	goto y
z:
	m.StepsLeft = b - 1
	au = Fn7669(m, g, c, f, o)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		q = g
		r = o
		s = f
		t = 2
		goto a
	}
	p = au
	goto A
B:
	J = g
	goto C
D:
	K = aw
	goto E
F:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	goto G
K:
	m.StepsLeft = b - 1
	az = Fn7598(m, c, p)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		q = g
		r = o
		s = p
		t = 3
		goto a
	}
	goto L
H:
	m.StepsLeft = b
	return c
}
func Fn7729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, ao, ap, aq, ar, as, J, at, au, av, g, K, L, aw, ax, ay int32
	var az, aA, aB, aC, h, aD, aE, aF, V, i, W, X, aG, Y, j, Z int32
	var aH, aI, aa, aJ, aK, ab, o, aL, ac, p, aM, k, aN, aO, aP, aQ int32
	var aR, d, aS, aT, aU, aV, aW, aX, N, e, q, ad, r, s, aY, aZ int32
	var a0, a1, a2, a3, a4, l, a5, a6, t, u, c, a7, ae, a8, a9, af int32
	var ba, bb, v, bc, ag, bd, be, O, ah, bf, bg, ai, aj, bh, w, x int32
	var y, bi, bj, bk, n, bl, P, bm, bn, z, bo, bp, bq, A, br, ak int32
	var B, C, D, E, F, bs, bt, bu, bv, bw, bx, f, by, bz, bA, al int32
	var am, bB, Q, bC, G, bD, an, bE, bF, R, bG, bH, S, bI, bJ, bK int32
	var H, I, bL, bM, bN, bO, bP, bQ, T, bR, bS, bT int32
	U = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	g = l0
	K = l2
	L = U
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	h = U
h:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto i
	}
	aF = m.G0
	V = aF - 16
	m.G0 = V
	i = V
	W = base.B2i32(2 <= uint32(g))
j:
	if W != 0 {
		goto k
	}
	X = 1
l:
	if X != 0 {
		goto m
	}
	G = g
n:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 2) != 0 {
		goto o
	}
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	R = G
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	S = R
t:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 3) != 0 {
		goto u
	}
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	au = *(*int32)(unsafe.Add(a, uint32(J)+4))
	av = *(*int32)(unsafe.Add(a, uint32(J)+8))
	g = at
	K = au
	L = av
	goto f
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = I
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = H
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = i
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	m.StepsLeft = b
	return 0
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	h = aC
	goto h
i:
	i = L
	W = L
	goto j
k:
	X = aD
	goto l
m:
	aG = m.G1
	if aG != 0 {
		goto x
	}
	if g == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Y
	Z = base.B2i32(Y&1 == 0)
z:
	aH = m.G1
	if Z|aH == 0 {
		goto A
	}
	aI = m.G1
	aa = 0
	if base.B2i32(aI == aa)|base.B2i32(h == aa) != 0 {
		goto B
	}
	ab = j
C:
	o = ab
D:
	aL = m.G1
	ac = 0
	if base.B2i32(aL == ac)&base.B2i32(o < ac) != 0 {
		R = o
		goto r
	}
	p = o
E:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	Q = p
G:
	bC = m.G1
	if bC == 0 {
		goto H
	}
	G = Q
	goto n
x:
	j = g
	Z = l1
	goto z
y:
	p = 10
	goto E
A:
	o = j >> 1
	goto D
B:
	m.StepsLeft = b - 1
	aJ = Fn5901(m, j)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		H = j
		I = 0
		goto a
	}
	ab = aJ
	goto C
F:
	k = 0
	aN = m.G1
	if aN == 2 {
		goto I
	}
	N = K
	e = p
	q = k
	ad = k
	r = k
	s = k
J:
	aY = m.G1
	if aY == 2 {
		goto K
	}
	l = k
L:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
	u = N
	c = ad
N:
	a7 = m.G1
	ae = 0
	if base.B2i32(a7 == ae)|base.B2i32(l == ae) != 0 {
		goto O
	}
	af = u
P:
	ba = m.G1
	if ba == 0 {
		goto Q
	}
	v = af
R:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 1) != 0 {
		goto S
	}
T:
	be = m.G1
	if be == 0 {
		goto U
	}
	w = v
	x = r
	y = s
V:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(l == 2) != 0 {
		goto W
	}
	n = w
X:
	bl = m.G1
	if bl != 0 {
		goto Y
	}
	P = base.B2i32(q == 0)
Z:
	bm = m.G1
	if bm == 0 {
		goto aa
	}
	z = n
ab:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 3) != 0 {
		goto ac
	}
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
	A = z
c:
	br = m.G1
	if br == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bB = m.G1
	if bB == am {
		H = p
		I = am
		goto a
	}
	Q = al
	goto G
I:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = aS
	e = aX
	q = aT
	ad = aU
	r = aV
	s = aW
	goto J
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = F
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	al = 0
	goto d
K:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	l = a4
	goto L
M:
	a6 = m.G0
	t = a6 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
	u = t + 12
	c = t
	goto N
O:
	m.StepsLeft = b - 1
	a8 = Fn7606(m, u)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		B = u
		C = e
		D = r
		E = s
		F = 0
		goto b
	}
	af = a8
	goto P
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = bb
	goto R
S:
	m.StepsLeft = b - 1
	Fn7610(m, v)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bd = m.G1
	if bd == ag {
		B = v
		C = e
		D = r
		E = s
		F = ag
		goto b
	}
	goto T
U:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = O + 16
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if bf&32 != 0 {
		goto ag
	}
	ai = ah
ah:
	if q != 0 {
		goto ai
	}
	aj = c + 8
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(O+12)))
	w = bh
	x = ai
	y = aj
	goto V
ag:
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bg
	goto ah
ai:
	aj = 0
	goto aj
W:
	m.StepsLeft = b - 1
	bj = Fn3281(m, x, w, y, 0, e, 7)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		B = w
		C = e
		D = x
		E = y
		F = 2
		goto b
	}
	n = bj
	goto X
Y:
	P = e
	goto Z
aa:
	if P != 0 {
		A = n
		goto c
	}
	if n != 2 {
		A = n
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = bn
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3286(m, z)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		B = z
		C = P
		D = x
		E = y
		F = 3
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.G0 = c + 16
	if A == 2 {
		goto ak
	}
	ak = A
al:
	al = ak
	goto d
ak:
	ak = 1
	goto al
H:
	m.G0 = i + 16
	m.StepsLeft = b
	return Q
o:
	an = 1
	m.StepsLeft = b - 1
	Fn8601(m, G, 0, an)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == an {
		H = G
		I = 2
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	bH = *(*int32)(unsafe.Add(a, _consts[31]))
	S = bH
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16905131, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		H = S
		I = 3
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ak, al, am, an, ao, f, ap, aq, ar, as, at, c, g, j, x int32
	var Q, au, av, aw, ax, ay, az, aA, k, aB, aC, aD, R, aE, aF, d int32
	var y, S, T, aG, U, l, aH, aI, aJ, aK, aL, n, aM, aN, aO, aP int32
	var h, V, W, X, aQ, aR, aS, aT, aU, aV, aW, z, aX, aY, e, aZ int32
	var A, B, C, a0, Y, Z, a1, a2, D, a3, E, a4, a5, a6, aa, ab int32
	var a7, a8, a9, ba, bb, bc, o, bd, be, bf, bg, bh, bi, bj, p, bk int32
	var bl, bm, q, r, s, bn, bo, bp, bq, br, bs, t, bt, bu, bv, bw int32
	var u, F, G, H, bx, by, bz, bA, bB, bC, bD, bE, ac, ad, bF, bG int32
	var ae, bH, bI, bJ, bK, bL, bM, bN, v, bO, bP, bQ, af, ag, bR, I int32
	var bS, J, ah, ai, bT, aj, bU, bV, K, L, N, O, bW, bX, bY, bZ int32
	var b0, b1, i, b2, b3, b4 int32
	var P int64
	_ = a4
	w = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	g = l1
	j = l2
	x = w
	Q = w
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	k = w
h:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto i
	}
	aD = m.G0
	R = aD - 16
	m.G0 = R
	aE = *(*int32)(unsafe.Add(a, _consts[81]))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	d = R
	y = aE
	S = aF
j:
	if S != 0 {
		goto k
	}
	T = 1
l:
	if T != 0 {
		goto m
	}
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	p = j
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	q = c
	r = g
	s = p
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	I = q
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	J = I
	ah = r
	ai = s
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ap
	g = at
	j = aq
	x = ar
	Q = as
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = O
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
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
	k = aA
	goto h
i:
	d = x
	y = Q
	S = x
	goto j
k:
	T = aB
	goto l
m:
	aG = m.G1
	U = 0
	if base.B2i32(aG == U)|base.B2i32(k == U) != 0 {
		goto z
	}
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
C:
	goto n
z:
	l = 0
	aH = m.G1
	if aH == 2 {
		goto D
	}
	h = 16909590
	V = l
	W = l
	X = l
E:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	z = l
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	A = V
	B = W
	C = X
I:
	a0 = m.G1
	Y = 0
	if base.B2i32(a0 == Y)|base.B2i32(z == Y) != 0 {
		goto J
	}
	D = h
K:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(z == 1) != 0 {
		goto L
	}
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = m.G1
	if bg == 1 {
		K = c
		L = g
		N = j
		O = 0
		goto a
	}
	goto A
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = aM
	V = aP
	W = aN
	X = aO
	goto E
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ab
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	goto b
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto G
H:
	aY = m.G0
	e = aY - 32
	m.G0 = e
	P = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = P
	m.StepsLeft = b - 1
	aZ = Fn9840(m, h)
	a = m.M
	b = m.StepsLeft
	A = e
	B = e + 8
	C = aZ
	goto I
J:
	Z = 0
	m.StepsLeft = b - 1
	a1 = Fn7535(m, B, h, C, Z)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		aa = h
		ab = Z
		goto c
	}
	D = a1
	goto K
L:
	E = 1
	m.StepsLeft = b - 1
	a4 = Fn5739(m, D, E)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == E {
		aa = D
		ab = E
		goto c
	}
	goto M
N:
	m.G0 = A + 32
	goto b
B:
	bi = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(bi)
	goto C
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	p = base.B2i32(2 <= uint32(c))
	goto p
q:
	if p != 0 {
		J = c
		ah = g
		ai = p
		goto v
	}
	if c != 0 {
		goto O
	}
P:
	bm = *(*int32)(unsafe.Add(a, _consts[83]))
	q = c + 1
	r = bm
	s = d + 8
	goto r
O:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	goto P
s:
	bo = m.G1
	if bo == 2 {
		goto Q
	}
	u = r
	F = y
	G = q
	H = s
R:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto S
	}
	ac = 0
T:
	if base.B2i32(bx == 0)|base.B2i32(ac == 0) != 0 {
		goto U
	}
	ae = u
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bR = m.G1
	if bR == ag {
		K = q
		L = r
		N = s
		O = ag
		goto a
	}
	I = af
	goto t
Q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bt
	F = bu
	G = bv
	H = bw
	goto R
X:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	af = 0
	goto d
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ac = bE
	goto T
U:
	ad = 1
	m.StepsLeft = b - 1
	bF = Fn8649(m, u, F, G, H, ad)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == ad {
		goto X
	}
	ae = bF
	goto V
W:
	af = ae
	goto d
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return I
w:
	aj = 1
	m.StepsLeft = b - 1
	Fn8601(m, J, 0, aj)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == aj {
		K = J
		L = ah
		N = ai
		O = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ak, al, am, an, ao, f, ap, aq, ar, as, at, c, g, j, x int32
	var Q, au, av, aw, ax, ay, az, aA, k, aB, aC, aD, R, aE, aF, d int32
	var y, S, T, aG, U, l, aH, aI, aJ, aK, aL, n, aM, aN, aO, aP int32
	var h, V, W, X, aQ, aR, aS, aT, aU, aV, aW, z, aX, aY, e, aZ int32
	var A, B, C, a0, Y, Z, a1, a2, D, a3, E, a4, a5, a6, aa, ab int32
	var a7, a8, a9, ba, bb, bc, o, bd, be, bf, bg, bh, bi, bj, p, bk int32
	var bl, bm, q, r, s, bn, bo, bp, bq, br, bs, t, bt, bu, bv, bw int32
	var u, F, G, H, bx, by, bz, bA, bB, bC, bD, bE, ac, ad, bF, bG int32
	var ae, bH, bI, bJ, bK, bL, bM, bN, v, bO, bP, bQ, af, ag, bR, I int32
	var bS, J, ah, ai, bT, aj, bU, bV, K, L, N, O, bW, bX, bY, bZ int32
	var b0, b1, i, b2, b3, b4 int32
	var P int64
	_ = a4
	w = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	g = l1
	j = l2
	x = w
	Q = w
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	k = w
h:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto i
	}
	aD = m.G0
	R = aD - 16
	m.G0 = R
	aE = *(*int32)(unsafe.Add(a, _consts[84]))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	d = R
	y = aE
	S = aF
j:
	if S != 0 {
		goto k
	}
	T = 1
l:
	if T != 0 {
		goto m
	}
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	p = j
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	q = c
	r = g
	s = p
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	I = q
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	J = I
	ah = r
	ai = s
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ap
	g = at
	j = aq
	x = ar
	Q = as
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = O
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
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
	k = aA
	goto h
i:
	d = x
	y = Q
	S = x
	goto j
k:
	T = aB
	goto l
m:
	aG = m.G1
	U = 0
	if base.B2i32(aG == U)|base.B2i32(k == U) != 0 {
		goto z
	}
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
C:
	goto n
z:
	l = 0
	aH = m.G1
	if aH == 2 {
		goto D
	}
	h = 16909590
	V = l
	W = l
	X = l
E:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	z = l
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	A = V
	B = W
	C = X
I:
	a0 = m.G1
	Y = 0
	if base.B2i32(a0 == Y)|base.B2i32(z == Y) != 0 {
		goto J
	}
	D = h
K:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(z == 1) != 0 {
		goto L
	}
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = m.G1
	if bg == 1 {
		K = c
		L = g
		N = j
		O = 0
		goto a
	}
	goto A
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = aM
	V = aP
	W = aN
	X = aO
	goto E
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ab
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	goto b
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto G
H:
	aY = m.G0
	e = aY - 32
	m.G0 = e
	P = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = P
	m.StepsLeft = b - 1
	aZ = Fn9840(m, h)
	a = m.M
	b = m.StepsLeft
	A = e
	B = e + 8
	C = aZ
	goto I
J:
	Z = 0
	m.StepsLeft = b - 1
	a1 = Fn7535(m, B, h, C, Z)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		aa = h
		ab = Z
		goto c
	}
	D = a1
	goto K
L:
	E = 1
	m.StepsLeft = b - 1
	a4 = Fn5739(m, D, E)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == E {
		aa = D
		ab = E
		goto c
	}
	goto M
N:
	m.G0 = A + 32
	goto b
B:
	bi = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(bi)
	goto C
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	p = base.B2i32(2 <= uint32(c))
	goto p
q:
	if p != 0 {
		J = c
		ah = g
		ai = p
		goto v
	}
	if c != 0 {
		goto O
	}
P:
	bm = *(*int32)(unsafe.Add(a, _consts[83]))
	q = c + 1
	r = bm
	s = d + 8
	goto r
O:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	goto P
s:
	bo = m.G1
	if bo == 2 {
		goto Q
	}
	u = r
	F = y
	G = q
	H = s
R:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto S
	}
	ac = 0
T:
	if base.B2i32(bx == 0)|base.B2i32(ac == 0) != 0 {
		goto U
	}
	ae = u
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bR = m.G1
	if bR == ag {
		K = q
		L = r
		N = s
		O = ag
		goto a
	}
	I = af
	goto t
Q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bt
	F = bu
	G = bv
	H = bw
	goto R
X:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	af = 0
	goto d
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ac = bE
	goto T
U:
	ad = 1
	m.StepsLeft = b - 1
	bF = Fn8649(m, u, F, G, H, ad)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == ad {
		goto X
	}
	ae = bF
	goto V
W:
	af = ae
	goto d
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return I
w:
	aj = 1
	m.StepsLeft = b - 1
	Fn8601(m, J, 0, aj)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == aj {
		K = J
		L = ah
		N = ai
		O = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7941(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, A, B, C, D, E, o, F, G, H, p, v, q, I, J, K int32
	var L, N, O, P, d, Q, R, e, i, r, S, w, x, T, U, f int32
	var V, g, W, s, t, X, y, Y, Z, c, aa, ab, ac, ad, ae, h int32
	var af, ag, ah, z, ai, j, k, l, aj, ak, al, am, an, ao, u, ap int32
	var aq, ar int32
	n = 0
	A = m.G1
	if A == 2 {
		goto d
	}
	p = l0
	v = n
	q = n
e:
	I = m.G1
	if I == 2 {
		goto f
	}
	d = n
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	i = p
	r = v
i:
	S = m.G1
	w = 0
	if base.B2i32(S == w)|base.B2i32(d == w) != 0 {
		goto j
	}
	f = i
k:
	V = m.G1
	if V != 0 {
		goto l
	}
	g = base.B2i32(f&1 == 0)
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	t = f
o:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	Z = m.G1
	if Z == 0 {
		goto r
	}
	c = t
s:
	aa = m.G1
	if aa == 0 {
		goto t
	}
u:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
w:
	ae = m.G1
	if ae == 0 {
		goto x
	}
	h = c
b:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 3) != 0 {
		goto y
	}
	z = h
z:
	ai = m.G1
	if ai == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 12
	E = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+8))
	H = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = F
	v = H
	q = G
	goto e
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = l
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 12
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
	d = P
	goto g
h:
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	i = e + 8 | 1
	r = e
	goto i
j:
	x = 0
	m.StepsLeft = b - 1
	T = Fn7513(m, 18691688, i, x)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		j = i
		k = q
		l = x
		goto a
	}
	f = T
	goto k
l:
	g = q
	goto m
n:
	if g != 0 {
		c = f
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(f&-2)))
	if s&255 == 14 {
		h = s
		goto b
	}
	t = s
	goto o
p:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	y = 1
	Y = m.G1
	if Y == y {
		j = t
		k = g
		l = y
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if c == 0 {
		goto c
	}
	if c&2 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&31 == 20 {
		h = c
		goto b
	}
c:
	goto u
v:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		j = c
		k = g
		l = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	ag = Fn7932(m, h)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		j = h
		k = g
		l = 3
		goto a
	}
	z = ag
	goto z
A:
	m.G0 = r + 16
	m.StepsLeft = b
	return z
}
func Fn8067(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, O, P, Q, R, S, g, T, U, V, W, c, x, y, z, X int32
	var Y, Z, aa, ab, ac, ad, s, ae, d, A, e, af, ag, h, i, j int32
	var ah, ai, aj, k, l, ak, B, al, am, t, an, C, D, ao, ap, n int32
	var aq, ar, as, at, au, av, o, aw, ax, ay, az, p, u, v, w, aA int32
	var aB, aC, aD, aE, aF, aG, aH, E, F, aI, aJ, G, aK, aL, aM, aN int32
	var aO, aP, aQ, q, aR, aS, aT, H, I, aU, J, aV, K, L, N, aW int32
	var aX, aY, aZ, a0, a1, r, a2, a3, a4 int32
	f = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	c = l0
	x = f
	y = f
	z = f
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	s = f
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	h = x
	i = y
	j = z
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
	k = c
	l = h
l:
	ak = m.G1
	B = 0
	if base.B2i32(ak == B)|base.B2i32(s == B) != 0 {
		goto m
	}
	t = k
n:
	an = m.G1
	if an == 0 {
		goto o
	}
	C = t
	D = l
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	n = C
r:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	J = n
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = T
	x = W
	y = U
	z = V
	goto f
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = N
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	s = ad
	goto h
i:
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	e = d + 4
a:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, _consts[26]))
	h = base.B2i32(af != ag)
	i = d
	j = c + 8
	goto j
c:
	switch d {
	case 0:
		e = 18725124
		goto a
	default:
	case 2:
		goto v
	case 6:
		goto w
	}
	if d&1 != 0 {
		goto x
	}
	A = 18726620
y:
	e = A
	goto a
w:
	e = 18725120
	goto a
v:
	e = 18725116
	goto a
x:
	A = 18725052
	goto y
k:
	if h != 0 {
		C = c
		D = h
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	k = aj
	l = ai
	goto l
m:
	m.StepsLeft = b - 1
	al = Fn8029(m, k, i, l)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		K = k
		L = l
		N = 0
		goto b
	}
	t = al
	goto n
o:
	m.StepsLeft = b
	return t
q:
	ap = *(*int32)(unsafe.Add(a, _consts[85]))
	n = ap
	goto r
s:
	ar = m.G1
	if ar == 2 {
		goto z
	}
	p = i
	u = n
	v = 1
	w = j
A:
	aA = m.G1
	aB = m.G1
	if aB == 2 {
		goto B
	}
	E = 0
C:
	if base.B2i32(aA == 0)|base.B2i32(E == 0) != 0 {
		goto D
	}
	G = p
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = 1
	aU = m.G1
	if aU == I {
		K = n
		L = D
		N = I
		goto b
	}
	J = H
	goto t
z:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aw
	u = ax
	v = ay
	w = az
	goto A
G:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	H = 0
	goto d
B:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	E = aH
	goto C
D:
	F = 1
	m.StepsLeft = b - 1
	aI = Fn8649(m, p, u, v, w, F)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == F {
		goto G
	}
	G = aI
	goto E
F:
	H = G
	goto d
u:
	m.StepsLeft = b
	return J
}
func Fn8104(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ah, ai, aj, ak, al, h, am, an, ao, ap, aq, k, F, G, H int32
	var I, ar, as, at, au, av, aw, ax, v, ay, az, J, K, d, f, w int32
	var aA, L, N, aB, l, n, x, O, aC, o, aD, p, aE, aF, aG, aH int32
	var aI, y, aJ, aK, aL, c, i, P, aM, aN, aO, aP, aQ, aR, aS, z int32
	var aT, g, aU, aV, Q, R, S, q, r, aW, A, T, aX, U, aY, aZ int32
	var a0, V, a1, B, a2, s, t, a3, W, a4, a5, X, Y, Z, a6, a7 int32
	var a8, a9, ba, bb, C, bc, bd, be, bf, bg, D, bh, u, bi, bj, aa int32
	var bk, bl, E, bm, ab, ac, ad, bn, ae, af, ag, bo, bp, bq, br, bs int32
	var bt, j, bu, bv, bw int32
	_ = bj
	e = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	k = l0
	F = e
	G = e
	H = e
	I = e
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	v = e
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	d = G
	f = H
	w = I
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	l = k
	n = F
	x = w
	O = e
m:
	aC = m.G1
	o = 0
	aD = m.G1
	if base.B2i32(O&base.B2i32(aC == o) == o)&(base.B2i32(aD == o)|base.B2i32(v == o)) != 0 {
		goto n
	}
o:
	bg = m.G1
	if bg != 0 {
		goto p
	}
	D = base.B2i32(l&-3 == 0)
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	u = d
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
u:
	bl = m.G1
	if bl == 0 {
		goto a
	}
	E = u
v:
	bm = m.G1
	if bm == 0 {
		goto w
	}
a:
	bn = m.G1
	if bn == 0 {
		goto x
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
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	k = am
	F = aq
	G = an
	H = ao
	I = ap
	goto g
c:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ag
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ae
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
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
	v = ax
	goto i
j:
	az = m.G0
	J = az - 16
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, uint32(k+4)))
	d = K
	f = J
	w = base.B2i32(K == 0)
	goto k
l:
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(d+12)))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = *(*int32)(unsafe.Add(a, uint32(N+144)))
	l = aB
	n = L
	x = N
	O = base.B2i32(L == 2)
	goto m
n:
	p = 0
	aE = m.G1
	if aE == 2 {
		goto y
	}
	c = n
	i = p
	P = p
z:
	aM = m.G1
	if aM == 2 {
		goto A
	}
	z = p
B:
	aT = m.G1
	if aT != 0 {
		goto C
	}
	g = base.B2i32(c == 0)
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
	S = p
	q = i
	r = g
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
H:
	aX = m.G1
	U = 0
	if base.B2i32(aX == U)|base.B2i32(z == U) != 0 {
		goto I
	}
J:
	aZ = m.G1
	if aZ == 0 {
		goto K
	}
L:
	a0 = m.G1
	if a0 == 0 {
		goto M
	}
	s = q
	t = r
b:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(z == 1) != 0 {
		goto N
	}
O:
	a5 = m.G1
	if a5 == 0 {
		goto P
	}
d:
	bf = m.G1
	if bf == 1 {
		ae = n
		af = d
		ag = 0
		goto c
	}
	goto o
y:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = aJ
	i = aL
	P = aK
	goto z
e:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = Z
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = X
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	goto d
A:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	z = aS
	goto B
C:
	g = P
	goto D
E:
	if g != 0 {
		s = i
		t = g
		goto b
	}
	if c&3 != 0 {
		s = i
		t = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		s = i
		t = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = Q & -2
	S = R
	q = Q
	r = R
	goto F
G:
	A = S
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 18081052 {
		goto L
	}
	T = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if T != 0 {
		A = T
		goto Q
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, r, 18081052)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		X = q
		Y = r
		Z = 0
		goto e
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	V = c + 20
	if q&1 == 0 {
		goto R
	}
	B = V
S:
	*(*int64)(unsafe.Add(a, uint32(B))) = 8589934594
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(B+8))) = uint8(a2)
	goto d
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(V)))
	B = a1
	goto S
N:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16796625)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		X = s
		Y = t
		Z = W
		goto e
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	D = n
	goto q
r:
	if D != 0 {
		E = d
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	u = f + 8
	goto s
t:
	m.StepsLeft = b - 1
	bj = Fn8033(m, l, 4419, u)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bk = m.G1
	if bk == aa {
		ae = D
		af = u
		ag = aa
		goto c
	}
	goto u
w:
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	ac = 4
	ad = *(*int32)(unsafe.Add(a, uint32(E+ac)))
	*(*int32)(unsafe.Add(a, uint32(ab+ac))) = ad
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	goto a
x:
	m.G0 = f + 16
	m.StepsLeft = b
	return -1
}
func Fn8177(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, au, av, aw, ax, ay, d, az, aA, aB, aC, aD, aE, v, w, P int32
	var x, Q, y, aF, aG, aH, aI, aJ, aK, aL, z, aM, R, S, A, l int32
	var aN, T, e, aO, aP, aQ, aR, aS, g, aT, aU, aV, aW, aX, U, V int32
	var W, B, n, aY, aZ, a0, a1, a2, a3, a4, o, a5, a6, X, a7, a8 int32
	var h, p, q, a9, Y, ba, Z, bb, bc, C, bd, r, be, aa, s, bf int32
	var bg, ab, bh, i, bi, ac, ad, D, E, bj, bk, bl, ae, bm, af, bn int32
	var F, G, H, I, bo, bp, bq, br, bs, bt, j, bu, bv, bw, ag, bx int32
	var t, by, ah, ai, bz, bA, aj, J, ak, K, al, u, bB, am, an, k int32
	var bC, bD, L, bE, bF, N, bG, bH, ao, bI, bJ, O, bK, bL, ap, aq int32
	var ar, as, at, bM, bN, bO, bP, bQ, bR, f, bS, bT, bU int32
	_ = bH
	c = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	v = l0
	w = c
	P = c
	x = c
	Q = c
	y = c
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	z = c
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	A = P
	l = Q
j:
	aN = m.G1
	T = 0
	if base.B2i32(aN == T)|base.B2i32(z == T) != 0 {
		goto k
	}
	t = x
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	K = w
	al = A
	u = y
n:
	bB = m.G1
	if K != 0 {
		goto o
	}
	am = 1
p:
	if am != 0 {
		goto q
	}
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = az
	w = aA
	P = aB
	x = aE
	Q = aC
	y = aD
	goto f
b:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = at
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = as
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	m.StepsLeft = b
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	z = aL
	goto h
i:
	R = m.G0
	S = R - 16
	m.G0 = S
	A = R
	l = S
	goto j
k:
	e = 0
	aO = m.G1
	if aO == 2 {
		goto t
	}
	U = e
	V = e
	W = e
	B = e
	n = e
u:
	aY = m.G1
	if aY == 2 {
		goto v
	}
	o = e
w:
	a5 = m.G1
	if a5 == 0 {
		goto x
	}
	h = U
	p = V
	q = W
y:
	a9 = m.G1
	if p != 0 {
		goto z
	}
	Y = 1
A:
	if Y != 0 {
		goto B
	}
	r = h
C:
	be = m.G1
	if be == 0 {
		goto D
	}
	s = p
E:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(o == 1) != 0 {
		goto F
	}
	i = r
G:
	bi = m.G1
	if bi == 0 {
		goto H
	}
	D = s
	E = n
I:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 2) != 0 {
		goto J
	}
	ae = B
K:
	bm = m.G1
	if bm == 0 {
		goto L
	}
M:
	af = i
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = m.G1
	if bx == 1 {
		ap = w
		aq = A
		ar = x
		as = y
		at = 0
		goto b
	}
	t = ag
	goto l
t:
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
	U = aT
	V = aU
	W = aV
	B = aX
	n = aW
	goto u
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = I
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	ag = 0
	goto c
v:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	o = a4
	goto w
x:
	a6 = m.G0
	X = a6 - 16
	m.G0 = X
	a7 = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	a8 = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	h = a7
	p = base.B2i32(a8 == 0)
	q = X
	goto y
z:
	Y = a9
	goto A
B:
	ba = m.G1
	Z = 0
	if base.B2i32(ba == Z)|base.B2i32(o == Z) != 0 {
		goto P
	}
	C = h
Q:
	bd = m.G1
	if bd == 0 {
		af = C
		goto N
	}
	r = C
	goto C
P:
	m.StepsLeft = b - 1
	bb = Fn4463(m, h, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		F = h
		G = p
		H = n
		I = 0
		goto a
	}
	C = bb
	goto Q
D:
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aa
	s = aa
	goto E
F:
	m.StepsLeft = b - 1
	bg = Fn4462(m, s, r, 7, 24)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bh = m.G1
	if bh == ab {
		F = r
		G = s
		H = n
		I = ab
		goto a
	}
	i = bg
	goto G
H:
	ac = i + 20
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = i + 12
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	D = ac
	E = ad
	goto I
J:
	m.StepsLeft = b - 1
	bk = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		F = i
		G = D
		H = E
		I = 2
		goto a
	}
	ae = bk
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	goto M
O:
	m.G0 = q + 16
	ag = af
	goto c
m:
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
	if ah != 0 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ai
	bz = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	aj = bA
S:
	J = aj + 160
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	K = base.B2i32(ak == J)
	al = ak
	u = J
	goto n
R:
	aj = ah
	goto S
o:
	am = bB
	goto p
q:
	an = K
	k = al
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto U
	}
	L = an
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	N = L
X:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(z == 1) != 0 {
		goto Y
	}
d:
	bJ = m.G1
	if bJ == 0 {
		goto Z
	}
aa:
	goto r
U:
	bD = *(*int32)(unsafe.Add(a, uint32(k+172)))
	L = base.B2i32(bD != v)
	goto V
W:
	if L != 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k+8)))
	N = bF
	goto X
Y:
	m.StepsLeft = b - 1
	bH = Fn3077(m, t, N)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bI = m.G1
	if bI == ao {
		ap = N
		aq = k
		ar = t
		as = u
		at = ao
		goto b
	}
	goto d
Z:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	bK = base.B2i32(u != O)
	if u != O {
		an = bK
		k = O
		goto T
	}
	goto aa
s:
	m.G0 = l + 16
	m.StepsLeft = b
	return t
}
func Fn8184(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ak, al, am, an, ao, k, ap, aq, ar, as, l, n, t, u, at int32
	var au, av, aw, ax, ay, az, o, aA, Q, v, aB, aC, aD, aE, aF, f int32
	var aG, aH, aI, aJ, aK, w, x, p, R, S, aL, aM, aN, aO, aP, aQ int32
	var aR, T, aS, aT, y, U, aU, aV, aW, z, A, aX, V, aY, aZ, W int32
	var a0, a1, a2, a3, a4, a5, a6, g, a7, a8, a9, X, ba, d, bb, Y int32
	var bc, bd, Z, be, q, e, bf, B, bg, bh, bi, bj, bk, h, bl, bm int32
	var bn, bo, bp, C, D, r, aa, ab, bq, br, bs, bt, bu, bv, bw, ac int32
	var bx, by, E, ad, bz, bA, bB, F, G, bC, ae, bD, bE, af, bF, bG int32
	var bH, bI, bJ, bK, bL, i, bM, bN, bO, ag, ah, bP, c, bQ, ai, bR int32
	var bS, H, aj, I, J, bT, bU, bV, bW, K, L, N, O, P, bX, bY int32
	var bZ, b0, b1, b2, s, b3, b4, b5 int32
	j = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	l = l0
	n = j
	t = j
	u = j
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	o = j
h:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(o == Q) != 0 {
		goto i
	}
	d = u
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	q = l
	e = t
l:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(o == 1) != 0 {
		goto m
	}
	c = q
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	J = n
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
r:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(o == 2) != 0 {
		goto s
	}
a:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = ap
	n = aq
	t = ar
	u = as
	goto f
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = P
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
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
	v = 0
	aB = m.G1
	if aB == 2 {
		goto u
	}
	w = l
	x = 24
	p = 18085408
	R = v
	S = v
v:
	aL = m.G1
	if aL == 2 {
		goto w
	}
	T = v
x:
	aS = m.G1
	if aS == 0 {
		goto y
	}
	z = R
	A = S
z:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(T == V) != 0 {
		goto A
	}
	W = p
B:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		K = l
		L = n
		N = t
		O = u
		P = 0
		goto b
	}
	d = X
	goto j
u:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = aG
	x = aH
	p = aI
	R = aK
	S = aJ
	goto v
D:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	X = 0
	goto c
w:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	T = aR
	goto x
y:
	aT = m.G0
	y = aT - 16
	m.G0 = y
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = U
	aU = *(*int32)(unsafe.Add(a, uint32(U+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	z = aW
	A = y
	goto z
A:
	m.StepsLeft = b - 1
	aY = Fn4474(m, z, w, x, p)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto D
	}
	W = aY
	goto B
C:
	m.G0 = A + 16
	X = W
	goto c
k:
	Y = d + 20
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if bc&1 == 0 {
		goto E
	}
	Z = Y
F:
	be = *(*int32)(unsafe.Add(a, _consts[26]))
	q = be
	e = Z
	goto l
E:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bd
	goto F
m:
	B = 0
	bg = m.G1
	if bg == 2 {
		goto G
	}
	C = q
	D = 24
	r = 18084512
	aa = B
	ab = B
H:
	bq = m.G1
	if bq == 2 {
		goto I
	}
	ac = B
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	F = aa
	G = ab
L:
	bC = m.G1
	ae = 0
	if base.B2i32(bC == ae)|base.B2i32(ac == ae) != 0 {
		goto M
	}
	af = r
N:
	bF = m.G1
	if bF == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = 1
	bP = m.G1
	if bP == ah {
		K = q
		L = n
		N = e
		O = d
		P = ah
		goto b
	}
	c = ag
	goto n
G:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	C = bl
	D = bm
	r = bn
	aa = bp
	ab = bo
	goto H
P:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	ag = 0
	goto d
I:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ac = bw
	goto J
K:
	by = m.G0
	E = by - 16
	m.G0 = E
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ad
	bz = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+328)))
	F = bB
	G = E
	goto L
M:
	m.StepsLeft = b - 1
	bD = Fn4474(m, F, C, D, r)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto P
	}
	af = bD
	goto N
O:
	m.G0 = G + 16
	ag = af
	goto d
o:
	ai = c + 20
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bR&1 == 0 {
		goto Q
	}
	H = ai
R:
	aj = 16
	I = H + aj
	*(*int32)(unsafe.Add(a, uint32(H+20))) = I
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = c
	*(*int32)(unsafe.Add(a, uint32(I))) = I
	J = base.B2i32(c == 0)
	goto p
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = bS
	goto R
q:
	if J != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn4467(m, d, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		K = c
		L = J
		N = e
		O = d
		P = 2
		goto b
	}
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	m.StepsLeft = b
	return d
}
func Fn8463(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, r, s, t int32
	var ae, F, G, aQ, aR, aS, aT, aU, aV, aW, u, aX, aY, H, c, aZ int32
	var af, e, a0, a1, a2, a3, a4, f, a5, a6, a7, a8, a9, ba, g, ag int32
	var ah, ai, I, J, bb, bc, bd, be, bf, bg, bh, v, bi, bj, K, bk int32
	var w, x, h, bl, aj, bm, ak, bn, bo, L, bp, i, bq, al, am, o int32
	var j, k, br, y, bs, bt, an, bu, z, bv, bw, N, bx, A, by, ao int32
	var B, bz, O, ap, C, P, bA, bB, bC, aq, bD, ar, bE, Q, R, S int32
	var T, U, V, bF, bG, bH, bI, bJ, bK, l, bL, bM, bN, as, bO, p int32
	var bP, D, bQ, bR, at, bS, W, bT, bU, bV, au, av, bW, X, bX, bY int32
	var bZ, b0, b1, aw, b2, b3, ax, ay, b4, b5, b6, b7, b8, b9, ca, az int32
	var cb, cc, Y, cd, ce, Z, aa, cf, aA, cg, ch, ci, cj, ck, cl, cm int32
	var cn, aB, co, cp, cq, cr, cs, ct, E, aC, aD, aE, ab, ac, ad, cu int32
	var cv, cw, cx, cy, cz, n, cA, cB, cC int32
	q = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	r = l0
	s = l1
	t = l2
	ae = q
	F = q
	G = q
f:
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	u = q
h:
	aX = m.G1
	if aX == 0 {
		goto i
	}
	c = ae
j:
	aZ = m.G1
	af = 0
	if base.B2i32(aZ == af)|base.B2i32(u == af) != 0 {
		goto k
	}
	p = F
l:
	bP = m.G1
	if bP != 0 {
		goto m
	}
	D = c + 15
n:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(u == 1) != 0 {
		goto o
	}
	W = D
p:
	bT = m.G1
	bU = m.G1
	if bU != 0 {
		goto q
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	au = base.B2i32(bV != 1)
r:
	if au != 0 {
		goto s
	}
	av = 1
t:
	if av != 0 {
		goto u
	}
v:
	ct = m.G1
	if ct == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = aK
	s = aP
	t = aL
	ae = aM
	F = aN
	G = aO
	goto f
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ad
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = G
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	m.StepsLeft = b
	return
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	u = aW
	goto h
i:
	aY = m.G0
	H = aY - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 2
	c = H
	goto j
k:
	e = 0
	a0 = m.G1
	if a0 == 2 {
		goto y
	}
	g = r
	ag = e
	ah = e
	ai = e
	I = e
	J = e
z:
	bb = m.G1
	if bb == 2 {
		goto A
	}
	v = e
B:
	bi = m.G1
	if bi == 0 {
		goto C
	}
	w = ag
	x = ah
	h = ai
D:
	bl = m.G1
	if x != 0 {
		goto E
	}
	aj = 1
F:
	if aj != 0 {
		goto G
	}
	i = g
H:
	bq = m.G1
	if bq == 0 {
		goto I
	}
	o = x
	j = I
	k = J
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	y = w
L:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(v == 1) != 0 {
		goto M
	}
	z = y
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	N = z
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
	ao = N
R:
	B = ao
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	ap = o
U:
	C = B
	P = ap
c:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(v == 2) != 0 {
		goto V
	}
	aq = i
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
Y:
	ar = aq
Z:
	bE = m.G1
	if bE == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G1
	if bO == 1 {
		ab = r
		ac = F
		ad = 0
		goto a
	}
	p = as
	goto l
y:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = a5
	ag = ba
	ah = a6
	ai = a7
	I = a8
	J = a9
	goto z
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = V
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	as = 0
	goto d
A:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	v = bh
	goto B
C:
	bj = m.G0
	K = bj - 16
	m.G0 = K
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	w = K
	x = base.B2i32(bk != 36)
	h = K
	goto D
E:
	aj = bl
	goto F
G:
	bm = m.G1
	ak = 0
	if base.B2i32(bm == ak)|base.B2i32(v == ak) != 0 {
		goto ab
	}
	L = g
ac:
	bp = m.G1
	if bp == 0 {
		ar = L
		goto Z
	}
	i = L
	goto H
ab:
	m.StepsLeft = b - 1
	bn = Fn7940(m, g)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		Q = g
		R = w
		S = x
		T = I
		U = J
		V = 0
		goto b
	}
	L = bn
	goto ac
I:
	m.StepsLeft = b - 1
	al = Fn9840(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	am = al + 1
	o = base.B2i32(uint32(am) < 1024)
	j = al
	k = am
	goto J
K:
	if o != 0 {
		N = w
		goto P
	}
	y = h + 12
	goto L
M:
	m.StepsLeft = b - 1
	bt = Fn4950(m, y, k, 0)
	a = m.M
	b = m.StepsLeft
	an = 1
	bu = m.G1
	if bu == an {
		Q = i
		R = y
		S = o
		T = j
		U = k
		V = an
		goto b
	}
	z = bt
	goto N
O:
	bw = 36
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bw)
	B = z
	goto S
Q:
	A = N - (k+15)&-16
	m.G0 = A
	by = 36
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(by)
	if j == 0 {
		C = A
		P = o
		goto c
	}
	ao = A
	goto R
T:
	O = B + 1
	if j == 0 {
		C = B
		P = O
		goto c
	}
	base.MemoryCopy(m, O, i, j)
	ap = O
	goto U
V:
	m.StepsLeft = b - 1
	bB = Fn7939(m, C, k)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		Q = i
		R = C
		S = P
		T = j
		U = k
		V = 2
		goto b
	}
	aq = bB
	goto W
X:
	m.StepsLeft = b - 1
	Fn4951(m, h+12)
	a = m.M
	b = m.StepsLeft
	goto Y
aa:
	m.G0 = h + 16
	as = ar
	goto d
m:
	D = r
	goto n
o:
	m.StepsLeft = b - 1
	bR = Fn8450(m, p, D)
	a = m.M
	b = m.StepsLeft
	at = 1
	bS = m.G1
	if bS == at {
		ab = D
		ac = p
		ad = at
		goto a
	}
	W = bR
	goto p
q:
	au = G
	goto r
s:
	av = bT
	goto t
u:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(u == 2) != 0 {
		goto ad
	}
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	goto v
ad:
	X = 0
	bX = m.G1
	if bX == 2 {
		goto ag
	}
	ax = X
	ay = X
ah:
	b4 = m.G1
	if b4 == 2 {
		goto ai
	}
	az = X
aj:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	Z = ax
	aa = ay
al:
	cf = m.G1
	aA = 0
	if base.B2i32(cf == aA)|base.B2i32(az == aA) != 0 {
		goto am
	}
an:
	ch = m.G1
	if ch == 0 {
		goto ao
	}
ap:
	cr = m.G1
	if cr == 1 {
		ab = W
		ac = p
		ad = 2
		goto a
	}
	goto ae
ag:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = b3
	ay = b2
	goto ah
aq:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aa
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = Z
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	goto ap
ai:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	az = ca
	goto aj
ak:
	cc = m.G0
	Y = cc - 16
	m.G0 = Y
	cd = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	ce = Fn7947(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	Z = cd
	aa = Y
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16821689, aa)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	E = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(E+20))) = 4657
	if t != 0 {
		goto ar
	}
	aC = 2981
as:
	*(*int32)(unsafe.Add(a, uint32(E+16))) = aC
	if s != 0 {
		goto at
	}
	aD = 4650
au:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = aD
	aE = 8
	*(*int32)(unsafe.Add(a, uint32(E+aE))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + aE
	m.G0 = c + 16
	goto x
ar:
	aC = t
	goto as
at:
	aD = s
	goto au
}
func Fn8491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ad, ae, af, ag, ah, h, ai, aj, ak, al, am, c, d, r, s int32
	var G, an, ao, ap, aq, ar, as, at, t, au, H, av, u, I, aw, J int32
	var ax, K, L, N, k, v, w, ay, O, x, az, aA, aB, aC, aD, f int32
	var aE, aF, aG, aH, aI, aJ, y, l, n, o, P, Q, aK, aL, aM, aN int32
	var aO, aP, aQ, z, aR, aS, A, e, B, aT, R, aU, aV, S, aW, T int32
	var U, C, p, D, aX, E, aY, aZ, i, a0, V, W, X, Y, a1, a2 int32
	var a3, a4, a5, a6, g, a7, a8, a9, Z, ba, q, bb, aa, bc, bd, ab int32
	var ac, be, bf, bg, bh, bi, bj, j, bk, bl, bm int32
	var bn, bo, bp int64
	F = 0
	ad = m.G1
	if ad == 2 {
		goto f
	}
	c = l0
	d = l1
	r = l2
	s = l3
	G = F
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	t = F
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	v = s
	w = G
k:
	ay = m.G1
	O = 0
	if base.B2i32(ay == O)|base.B2i32(t == O) != 0 {
		goto l
	}
	q = c
m:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(t == 1) != 0 {
		goto n
	}
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ai
	d = am
	r = aj
	s = ak
	G = al
	goto g
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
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
	H = 0
	if d != 0 {
		goto q
	}
	K = H
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&256 == 0 {
		k = H
		goto a
	}
	N = 1
	if c == 0 {
		k = N
		goto a
	}
	if c&3 != 0 {
		k = N
		goto a
	}
	k = base.B2i32(L&30 != 2)
a:
	v = s + K
	w = k
	goto k
q:
	av = *(*int32)(unsafe.Add(a, _consts[78]))
	if d&3 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u&31 != 26 {
		goto b
	}
	if u&127002 == 53274 {
		goto b
	}
	if u&131072 != 0 {
		goto s
	}
	I = 1610612736
t:
	J = I
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av+J&524287*20+16))))
	K = ax
	goto r
b:
	aw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	J = aw
	goto u
s:
	I = 1879048193
	goto t
l:
	x = 0
	az = m.G1
	if az == 2 {
		goto v
	}
	y = c
	l = r
	n = v
	o = w
	P = x
	Q = x
w:
	aK = m.G1
	if aK == 2 {
		goto x
	}
	z = x
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
	e = P
	B = Q
A:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(z == R) != 0 {
		goto B
	}
	S = n
C:
	aW = m.G1
	if aW == 0 {
		goto D
	}
	C = l
	p = S
	D = o
E:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(z == 1) != 0 {
		goto F
	}
	i = p
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = m.G1
	if ba == 1 {
		ab = c
		ac = 0
		goto c
	}
	q = Z
	goto m
v:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = aE
	l = aJ
	n = aF
	o = aG
	P = aH
	Q = aI
	goto w
e:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = Y
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 24
	Z = 0
	goto d
x:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	z = aQ
	goto y
z:
	aS = m.G0
	A = aS - 32
	m.G0 = A
	e = A
	B = A + 4
	goto A
B:
	m.StepsLeft = b - 1
	aU = Fn7451(m, B, n)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		V = l
		W = n
		X = o
		Y = 0
		goto e
	}
	S = aU
	goto C
D:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T
	if o != 0 {
		goto I
	}
	U = 53274
J:
	C = l & -1610612737
	p = T
	D = U
	goto E
I:
	U = 53530
	goto J
F:
	E = 1
	m.StepsLeft = b - 1
	aY = Fn4459(m, p, y, D, C, E, 36)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == E {
		V = C
		W = p
		X = D
		Y = E
		goto e
	}
	i = aY
	goto G
H:
	bn = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(i+28))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(i+20))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(i+12))) = bp
	m.G0 = e + 32
	Z = i
	goto d
n:
	m.StepsLeft = b - 1
	Fn8493(m, d, 4668, q, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bc = m.G1
	if bc == aa {
		ab = q
		ac = aa
		goto c
	}
	goto o
p:
	m.StepsLeft = b
	return q
}
func Fn8682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, E, F, G, H, d, I, J, K, L, N, O, e, j, f int32
	var h, k, v, P, Q, R, S, T, U, V, l, W, X, w, x, c int32
	var o, Y, y, Z, i, aa, z, A, ab, ac, p, ad, q, ae, B, af int32
	var C, ag, ah, r, ai, aj, ak, s, t, u, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	n = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	e = l0
	j = l1
	f = l2
	h = l3
	k = l4
	v = n
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	l = n
e:
	W = m.G1
	if W == 0 {
		goto f
	}
	c = v
	o = n
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	y = o
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	i = f
k:
	aa = m.G1
	z = 0
	if base.B2i32(aa == z)|base.B2i32(l == z) != 0 {
		goto l
	}
m:
	ac = m.G1
	if ac == 0 {
		B = i
		goto n
	}
	p = i
o:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
q:
	B = p
n:
	af = m.G1
	if af == 0 {
		goto r
	}
	C = B
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
	r = e
u:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	ak = m.G1
	if ak == 0 {
		goto x
	}
	m.StepsLeft = b
	return
b:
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
	e = I
	j = J
	f = K
	h = L
	k = N
	v = O
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 24
	m.StepsLeft = b
	return
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	l = V
	goto e
f:
	X = m.G0
	w = 16
	x = X - w
	m.G0 = x
	c = x
	o = base.B2i32(uint32(h-w) <= 4294967277)
	goto g
h:
	if o != 0 {
		C = f
		goto s
	}
	y = base.B2i32(f == 410)
	goto i
j:
	if y != 0 {
		p = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	i = c + 4
	goto k
l:
	A = 1
	m.StepsLeft = b - 1
	Fn8683(m, e, j, A, i, k)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == A {
		s = e
		t = i
		u = 0
		goto a
	}
	goto m
p:
	q = 1
	m.StepsLeft = b - 1
	Fn8683(m, e, j, 8, q, k)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == q {
		s = e
		t = p
		u = q
		goto a
	}
	goto q
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	ah = *(*int32)(unsafe.Add(a, _consts[31]))
	r = ah
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16947591, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		s = r
		t = C
		u = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, Q, R, S, T, U, e, V, W, X, Y, Z, b, q, r, z int32
	var A, aa, ab, ac, ad, ae, af, ag, s, ah, i, f, ai, B, aj, d int32
	var t, ak, u, C, al, D, am, E, j, k, l, n, an, F, ao, ap int32
	var o, aq, G, H, I, J, p, v, w, x, ar, y, as, at, K, L int32
	var N, O, P, au, av, aw, ax, ay, az, g, aA, aB, aC int32
	h = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	b = l0
	q = l2
	r = h
	z = h
	A = h
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	s = h
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	i = z
	f = A
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	j = b
	k = r
	l = i
	n = f
j:
	an = m.G1
	F = 0
	if base.B2i32(an == F)|base.B2i32(s == F) != 0 {
		goto k
	}
	o = j
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	p = o
	v = k
	w = l
	x = n
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(s == 1) != 0 {
		goto n
	}
o:
	at = m.G1
	if at == 0 {
		goto p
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
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = V
	q = W
	r = Z
	z = X
	A = Y
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = P
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 20
	m.StepsLeft = c
	return 0
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	s = ag
	goto f
g:
	i = 1
	f = base.B2i32(b <= 0)
	goto h
i:
	if f != 0 {
		p = b
		v = r
		w = i
		x = f
		goto a
	}
	B = 1
	if b != B {
		goto q
	}
	d = i
	t = 2
r:
	if uint32(b) <= uint32(d) {
		u = B
		C = d
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d<<2+l1)))
	u = base.B2i32(ak&-3 == 0)
	C = d + 1
s:
	if C != b {
		p = b
		v = u
		w = d
		x = f
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 2 {
		goto t
	}
	D = t
u:
	am = base.B2i32(uint32(b) < 3)
	if uint32(b) < 3 {
		goto v
	}
	E = t
w:
	j = base.B2i32(E&-3 != 0)
	k = u
	l = am
	n = al
	goto j
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d = 2
	t = aj
	goto r
t:
	D = 4
	goto u
v:
	E = D
	goto w
k:
	m.StepsLeft = c - 1
	ao = Fn8755(m, q, n, j)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		K = j
		L = k
		N = l
		O = n
		P = 0
		goto b
	}
	o = ao
	goto l
m:
	switch o - 1 {
	case 0, 2:
		goto x
	case 1:
		goto y
	default:
		J = o
	}
z:
	m.StepsLeft = c
	return J
y:
	G = 0
	if k != 0 {
		goto A
	}
	H = 6
B:
	if l != 0 {
		goto C
	}
	I = H
D:
	J = I
	goto z
x:
	m.StepsLeft = c
	return 6
A:
	H = G
	goto B
C:
	I = G
	goto D
n:
	y = 1
	m.StepsLeft = c - 1
	Fn8601(m, p, y, 3)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == y {
		K = p
		L = v
		N = w
		O = x
		P = y
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8806(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, k, C, D, d, l, E, e, n, f int32
	var o, p, q, F, G, c, g, H, I, r, J, h, i, K, j, s int32
	var L, t, u, N, O, P, Q, R, S, T int32
	v = m.G1
	if v == 2 {
		goto c
	}
	k = 0
d:
	C = m.G1
	if C == 0 {
		goto e
	}
f:
	L = m.G1
	t = 0
	if base.B2i32(L == t)|base.B2i32(k == t) != 0 {
		goto g
	}
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	m.StepsLeft = b
	return
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	k = B
	goto d
e:
	D = m.G0
	d = D - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&30 != 2 {
		goto b
	}
	if l&4096 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = e | 4096
	if n == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == f {
		goto l
	}
	o = f
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if e != f {
		e = f
		goto k
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	if p == 0 {
		goto n
	}
	c = p
o:
	g = *(*int32)(unsafe.Add(a, uint32(c+132)))
	H = *(*int32)(unsafe.Add(a, uint32(c+136)))
	if g != H {
		goto p
	}
	r = c + 128
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if g != 0 {
		goto q
	}
	h = 64
r:
	m.StepsLeft = b - 1
	i = Fn9851(m, J, h<<2)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+136))) = h
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	K = *(*int32)(unsafe.Add(a, uint32(c+132)))
	j = K
	s = i
s:
	*(*int32)(unsafe.Add(a, uint32(c+132))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(s+j<<2))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
l:
	o = n
	goto m
n:
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	F = *(*int32)(unsafe.Add(a, uint32(q+28)))
	G = *(*int32)(unsafe.Add(a, uint32(F+12)))
	c = G
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(c+128)))
	j = g
	s = I
	goto s
q:
	h = g << 1
	goto r
g:
	u = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16778800, u)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8856(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aq, ar, as, at, au, h, av, aw, ax, ay, c, d, T, U, az int32
	var aA, aB, aC, aD, aE, aF, i, aG, aH, t, V, W, aI, aJ, X, j int32
	var Y, k, aK, aL, aM, e, u, l, aN, v, w, x, y, z, aO, Z int32
	var aa, aP, aQ, aR, aS, aT, A, aU, aV, aW, n, B, C, aX, aY, aZ int32
	var a0, a1, a2, a3, D, a4, ab, a5, a6, E, a7, ac, a8, a9, ad, ae int32
	var ba, bb, bc, bd, be, bf, F, bg, bh, bi, bj, bk, af, o, bl, p int32
	var bm, ag, ah, bn, bo, bp, bq, br, q, bs, bt, bu, bv, G, H, I int32
	var J, bw, bx, by, bz, bA, bB, bC, bD, ai, K, bE, bF, f, bG, bH int32
	var bI, bJ, bK, bL, bM, r, bN, bO, bP, aj, ak, bQ, L, bR, bS, al int32
	var bT, bU, bV, bW, bX, bY, bZ, N, b0, b1, b2, b3, b4, b5, b6, am int32
	var b7, an, b8, O, b9, ao, ca, cb, cc, cd, ce, cf, cg, ap, ch, ci int32
	var cj, ck, cl, cm, cn, P, Q, R, S, co, cp, cq, cr, cs, ct, s int32
	var cu, cv, cw int32
	g = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	d = l1
	T = g
	U = g
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	i = g
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	j = T
	Y = g
	k = U
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	y = j
	z = k
l:
	aO = m.G1
	Z = 0
	if base.B2i32(aO == Z)|base.B2i32(i == Z) != 0 {
		goto m
	}
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	af = y
	o = z
p:
	bl = m.G1
	if bl != 0 {
		goto q
	}
	p = c + 76
r:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	L = d
t:
	bR = m.G1
	if bR == 0 {
		goto u
	}
v:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	cn = m.G1
	if cn == 0 {
		goto y
	}
	m.StepsLeft = b
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = av
	d = aw
	T = ay
	U = ax
	goto f
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = S
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	m.StepsLeft = b
	return
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	i = aF
	goto h
i:
	aH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = aH + 16
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	W = t + 28
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aI&2 != 0 {
		t = W
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V-4)))
	X = aJ & -4
	j = base.B2i32(X == 0)
	Y = X
	k = W
	goto j
k:
	if j != 0 {
		w = j
		x = k
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = aL + aM<<2
	u = k - 44
	if uint32(e) <= uint32(u) {
		w = e
		x = u
		goto b
	}
	l = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if Y == aN {
		af = e
		o = l
		goto p
	}
	v = l + 28
	if uint32(v) < uint32(e) {
		l = v
		goto A
	}
	w = e
	x = v
b:
	y = w
	z = x
	goto l
m:
	aa = 2
	aP = m.G1
	if aP == aa {
		goto B
	}
	n = 16855584
	B = d
	C = aa
C:
	aX = m.G1
	if aX == 2 {
		goto D
	}
	D = 0
E:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(D == ab) != 0 {
		goto F
	}
	E = n
G:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(D == 1) != 0 {
		goto H
	}
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
K:
	bj = m.G1
	if bj == 1 {
		P = d
		Q = y
		R = z
		S = 0
		goto a
	}
	goto n
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n = aU
	B = aV
	C = aW
	goto C
c:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ae
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	goto K
D:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	D = a3
	goto E
F:
	m.StepsLeft = b - 1
	a5 = Fn8854(m, n, B, C)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		ad = n
		ae = 0
		goto c
	}
	E = a5
	goto G
H:
	m.StepsLeft = b - 1
	Fn4122(m, E)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a8 = m.G1
	if a8 == ac {
		ad = E
		ae = ac
		goto c
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	p = af
	goto r
s:
	ag = 2
	ah = 0
	bn = m.G1
	if bn == ag {
		goto L
	}
	G = d
	H = o
	I = ag
	J = ah
M:
	bw = m.G1
	bx = m.G1
	if bx == 2 {
		goto N
	}
	ai = ah
O:
	if base.B2i32(bw == 0)|base.B2i32(ai == 0) != 0 {
		goto P
	}
	f = J
Q:
	bG = m.G1
	if bG == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = 1
	bQ = m.G1
	if bQ == ak {
		P = d
		Q = p
		R = o
		S = ak
		goto a
	}
	L = aj
	goto t
L:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = bs
	H = bt
	I = bu
	J = bv
	goto M
S:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = K
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = J
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	aj = 0
	goto d
N:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ai = bD
	goto O
P:
	K = 0
	m.StepsLeft = b - 1
	bE = Fn4949(m, 3, K, 16, K)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto S
	}
	f = bE
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = I
	*(*int32)(unsafe.Add(a, uint32(f+8))) = H
	*(*int32)(unsafe.Add(a, uint32(f+4))) = G
	aj = f
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	goto v
w:
	al = 2
	bT = m.G1
	if bT == al {
		goto T
	}
	N = c
U:
	b0 = m.G1
	if b0 == 2 {
		goto V
	}
	am = 0
W:
	b7 = m.G1
	if b7 == 0 {
		goto X
	}
	O = N
Y:
	b9 = m.G1
	ao = 0
	if base.B2i32(b9 == ao)|base.B2i32(am == ao) != 0 {
		goto Z
	}
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
ac:
	cm = m.G1
	if cm == 1 {
		P = L
		Q = p
		R = o
		S = 2
		goto a
	}
	goto x
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	N = bZ
	goto U
ad:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + ap
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = O
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + ap
	goto ac
V:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	am = b6
	goto W
X:
	an = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(an+16))) = al
	b8 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	O = b8
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn9661(m, O)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, G, H, I, J, K, c, L, N, O, P, Q, R, S, w, j int32
	var e, k, x, y, z, T, U, V, W, X, Y, Z, g, aa, ab, l int32
	var A, n, o, B, ac, C, p, q, h, r, ad, D, ae, af, i, ag int32
	var ah, E, ai, s, aj, ak, al, F, t, u, v, am, an, ao, ap, aq int32
	var ar, d, as, at, au int32
	f = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	w = l0
	j = l1
	e = l2
	k = l3
	x = f
	y = f
	z = f
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	g = f
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	p = w
	q = x
	h = y
	r = z
g:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(g == D) != 0 {
		goto h
	}
	i = p
i:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
	s = e
k:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(g == 2) != 0 {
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
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 28
	K = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = L
	j = S
	e = N
	k = O
	x = P
	y = Q
	z = R
	goto c
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = v
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 28
	m.StepsLeft = b
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = Z
	goto e
f:
	ab = m.G0
	l = ab - 16
	m.G0 = l
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	n = A + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 28
	B = o + 32
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	p = C
	q = l
	h = n
	r = ac
	goto g
h:
	m.StepsLeft = b - 1
	ae = Fn7932(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		t = p
		u = e
		v = 0
		goto a
	}
	i = ae
	goto i
j:
	m.StepsLeft = b - 1
	ah = Fn7932(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		t = i
		u = e
		v = E
		goto a
	}
	s = ah
	goto k
l:
	m.StepsLeft = b - 1
	Fn8727(m, j, i, s, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		t = i
		u = s
		v = 2
		goto a
	}
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(F+4))) = r
	*(*int32)(unsafe.Add(a, uint32(h))) = F - 28
	m.G0 = q + 16
	m.StepsLeft = b
	return 2
}
func Fn8986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, E, F, G, H, I, b, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, g, h, d, i, t, u, v, w, x, y, z, A, W int32
	var X, Y, Z, aa, ab, ac, B, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, j, k, l, n, o, p, q, r, s, an, C, ao, ap, D, aq int32
	var ar, as, at, au, av, aw, c, ax, ay, az int32
	e = 0
	E = m.G1
	if E == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	t = e
	u = e
	v = e
	w = e
	x = e
	y = e
	z = e
	A = e
b:
	W = m.G1
	if W == 2 {
		goto c
	}
	B = e
d:
	ad = m.G1
	if ad == 0 {
		goto e
	}
	j = d
	k = t
	l = u
	n = v
	o = w
	p = x
	q = y
	r = z
	s = A
f:
	an = m.G1
	C = 0
	if base.B2i32(an == C)|base.B2i32(B == C) != 0 {
		goto g
	}
	D = g
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 48
	I = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = J
	h = K
	d = L
	i = N
	t = V
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = U
	goto b
j:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 48
	m.StepsLeft = f
	return 0
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = ac
	goto d
e:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+24)))
	al = *(*int32)(unsafe.Add(a, uint32(d+28)))
	am = *(*int32)(unsafe.Add(a, uint32(d+32)))
	j = am
	k = al
	l = ae
	n = af
	o = ag
	p = ah
	q = ai
	r = aj
	s = ak
	goto f
g:
	m.StepsLeft = f - 1
	ao = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, k, j)
	a = m.M
	f = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto j
	}
	D = ao
	goto h
i:
	m.StepsLeft = f
	return D
}
func Fn9061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, D, E, F, G, H, i, I, J, K, L, c, d, u, f, N int32
	var O, P, Q, R, S, T, j, U, e, V, W, v, w, x, k, g int32
	var X, q, y, Y, z, Z, aa, ab, A, ac, B, l, ad, ae, C, af int32
	var ag, n, o, ah, ai, aj, r, s, t, ak, al, am, an, ao, ap, p int32
	var aq, ar, as int32
	h = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	c = l0
	d = l1
	u = h
	f = h
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	j = h
g:
	U = m.G1
	if U != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	V = m.G1
	if V == 0 {
		goto j
	}
	x = h
	k = e
	g = f
k:
	X = m.G1
	if X == 0 {
		goto l
	}
m:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(j == z) != 0 {
		goto n
	}
o:
	aa = m.G1
	if aa == 0 {
		goto p
	}
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	l = k
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
u:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
a:
	ag = m.G1
	if ag == 0 {
		goto w
	}
	n = l
	o = g
b:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	aj = m.G1
	if aj == 0 {
		goto z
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
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = I
	d = J
	u = K
	f = L
	goto e
c:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = t
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = s
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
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
	j = T
	goto g
h:
	e = u
	goto i
j:
	if e != 0 {
		n = e
		o = f
		goto b
	}
	if c&3 != 0 {
		n = e
		o = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&31 != 12 {
		n = e
		o = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = v & -2
	x = w
	k = w
	g = v
	goto k
l:
	q = x
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18091032 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if y != 0 {
		q = y
		goto A
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, k, 18091032)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		r = k
		s = g
		t = 0
		goto c
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	A = c + 20
	if g&1 != 0 {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ac
C:
	*(*int32)(unsafe.Add(a, uint32(B+4))) = d
	l = base.B2i32(d == 0)
	goto s
B:
	B = A
	goto C
t:
	if l != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn4467(m, c, d)
	a = m.M
	b = m.StepsLeft
	C = 1
	af = m.G1
	if af == C {
		r = l
		s = g
		t = C
		goto c
	}
	goto a
w:
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16890617)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		r = n
		s = o
		t = 2
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9071(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, H, I, J, K, t, L, N, O, c, g, x, P, Q, R int32
	var S, T, U, V, h, W, d, X, Y, y, z, A, e, f, Z, u int32
	var B, aa, C, ab, ac, ad, D, ae, E, af, k, ag, ah, F, ai, l int32
	var aj, ak, al, v, am, i, n, o, an, ao, ap, p, q, r, s, aq int32
	var ar, as, at, au, av, w, aw, ax, ay int32
	j = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	g = j
	x = j
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	h = j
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
	A = j
	e = g
	f = d
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	C = 0
	if base.B2i32(aa == C)|base.B2i32(h == C) != 0 {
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
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	l = k
t:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	v = l
v:
	am = m.G1
	if am == 0 {
		goto w
	}
	i = v
	n = e
	o = f
b:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(h == 3) != 0 {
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
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	N = *(*int32)(unsafe.Add(a, uint32(t)+4))
	O = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = L
	g = O
	x = N
	goto d
a:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = s
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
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
	h = V
	goto f
g:
	d = x
	goto h
i:
	if d != 0 {
		i = c
		n = g
		o = d
		goto b
	}
	if c&3 != 0 {
		i = c
		n = g
		o = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		i = c
		n = g
		o = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = y & -2
	A = z
	e = y
	f = z
	goto j
k:
	u = A
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 18090968 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if B != 0 {
		u = B
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, f, 18090968)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		p = c
		q = e
		r = f
		s = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = c + 20
	if e&1 != 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ae
C:
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	k = af
	goto r
B:
	E = D
	goto C
s:
	m.StepsLeft = b - 1
	ah = Fn9055(m, k)
	a = m.M
	b = m.StepsLeft
	F = 1
	ai = m.G1
	if ai == F {
		p = k
		q = e
		r = f
		s = F
		goto a
	}
	l = ah
	goto t
u:
	m.StepsLeft = b - 1
	ak = Fn7660(m, l)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		p = l
		q = e
		r = f
		s = 2
		goto a
	}
	v = ak
	goto v
w:
	m.StepsLeft = b
	return v
x:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16836960)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = i
		q = n
		r = o
		s = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9093(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ae, af, ag, ah, ai, e, aj, ak, al, am, t, f, z, A, an int32
	var ao, ap, aq, ar, as, at, u, au, av, B, aw, g, h, ax, c, ay int32
	var C, d, az, aA, aB, aC, aD, i, aE, aF, aG, aH, j, D, E, F int32
	var aI, aJ, aK, aL, aM, aN, aO, G, aP, aQ, v, H, I, J, K, L int32
	var aR, k, aS, N, l, O, n, aT, P, aU, Q, R, S, T, U, aV int32
	var w, x, aW, V, aX, aY, aZ, a0, a1, a2, a3, a4, o, a5, a6, a7 int32
	var a8, a9, ba, W, bb, y, X, p, bc, bd, Y, be, Z, bf, bg, q int32
	var bh, bi, aa, bj, ab, ac, ad, bk, bl, bm, bn, bo, bp, r, bq, br int32
	var bs int32
	s = 0
	ae = m.G1
	if ae == 2 {
		goto h
	}
	t = l0
	f = l1
	z = s
	A = s
i:
	an = m.G1
	if an == 2 {
		goto j
	}
	u = s
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	g = z
	h = A
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	c = g
o:
	ay = m.G1
	C = 0
	if base.B2i32(ay == C)|base.B2i32(u == C) != 0 {
		goto p
	}
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	X = c
s:
	p = X
a:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
	Z = f
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	t = aj
	f = am
	z = ak
	A = al
	goto i
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	m.StepsLeft = b
	return 0
j:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	u = at
	goto k
l:
	av = m.G0
	B = av - 16
	m.G0 = B
	aw = *(*int32)(unsafe.Add(a, _consts[18]))
	g = aw
	h = B
	goto m
n:
	if g != 0 {
		p = g
		goto a
	}
	c = h + 12
	goto o
p:
	d = 0
	az = m.G1
	if az == 2 {
		goto w
	}
	j = c
	D = d
	E = d
	F = d
x:
	aI = m.G1
	if aI == 2 {
		goto y
	}
	G = d
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	N = d
	l = D
	O = E
	n = F
B:
	aT = m.G1
	if aT == 0 {
		goto C
	}
	x = O
D:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(G == V) != 0 {
		goto E
	}
c:
	aY = m.G1
	if aY == 0 {
		goto F
	}
d:
	a8 = m.G1
	if a8 == 1 {
		ac = c
		ad = 0
		goto b
	}
	goto q
w:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = aE
	D = aH
	E = aF
	F = aG
	goto x
G:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	goto d
y:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	G = aO
	goto z
A:
	aQ = m.G0
	v = aQ - 16
	m.G0 = v
	H = *(*int32)(unsafe.Add(a, _consts[63]))
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	if I != 0 {
		k = I
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if L == K {
		k = K
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(L+12)))
	k = aR
e:
	aS = *(*int32)(unsafe.Add(a, uint32(H+44)))
	N = base.B2i32(k != aS)
	l = v
	O = k
	n = H
	goto B
C:
	if N == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	if R != 0 {
		w = R
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if U == T {
		w = T
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(U+12)))
	w = aV
f:
	x = w
	goto D
H:
	P = n + 48
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aU + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	goto c
E:
	m.StepsLeft = b - 1
	Fn9086(m, x, n, j)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto G
	}
	goto c
F:
	m.G0 = l + 16
	goto d
r:
	ba = *(*int32)(unsafe.Add(a, _consts[18]))
	if ba != 0 {
		p = c
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[63]))
	bb = *(*int32)(unsafe.Add(a, uint32(W+184)))
	y = *(*int32)(unsafe.Add(a, uint32(W+44)))
	if bb == y {
		p = y
		goto a
	}
	X = y
	goto s
t:
	m.StepsLeft = b - 1
	bd = m.T0[t].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	Y = 1
	be = m.G1
	if be == Y {
		ac = p
		ad = Y
		goto b
	}
	Z = bd
	goto u
v:
	bg = *(*int32)(unsafe.Add(a, _consts[18]))
	if bg != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[63]))
	bh = *(*int32)(unsafe.Add(a, uint32(q+184)))
	bi = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if bh == bi {
	}
	aa = q + 48
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bj - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q+44))) = 0
g:
	m.G0 = h + 16
	m.StepsLeft = b
	return Z
}
func Fn9132(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, A, B, C, D, E, F, G, l, H, I, J, K, L, N, O int32
	var e, P, Q, h, n, o, d, p, q, R, S, c, r, T, s, U int32
	var t, V, f, W, u, v, X, Y, w, Z, aa, g, ab, x, ac, ad int32
	var y, ae, af, ag, i, j, ah, ai, aj, ak, al, z, am, an, ao, ap int32
	var aq int32
	k = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	l = l0
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	e = k
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	d = l
	p = l1
	q = k
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	f = d
j:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(e == u) != 0 {
		goto k
	}
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	w = f
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
	g = w
p:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	y = g
t:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	ag = m.G1
	if ag == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
a:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = j
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	z = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + z
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = i
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + z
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
	e = O
	goto f
g:
	Q = m.G0
	h = Q - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n+72)))
	d = o
	p = h
	q = base.B2i32(o == 0)
	goto h
i:
	if q != 0 {
		V = *(*int32)(unsafe.Add(a, _consts[67]))
		f = V
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if S&16 == 0 {
		w = d
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if c == 10 {
		y = c
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if r&127007 == 28698 {
		t = 2
		goto x
	}
b:
	if r&8192 != 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+20)))
	s = T
z:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	t = U
x:
	m.G0 = p + 16
	m.StepsLeft = b
	return t
y:
	s = c + 12
	goto z
k:
	v = 0
	m.StepsLeft = b - 1
	Fn3993(m, f, 16888673, v)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		i = f
		j = v
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aa = *(*int32)(unsafe.Add(a, _consts[67]))
	g = aa
	goto p
q:
	m.StepsLeft = b - 1
	Fn3993(m, g, 16789631, 0)
	a = m.M
	b = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		i = g
		j = x
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn4013(m, 16882328, 0)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		i = y
		j = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, z, A, B, C, D, c, E, F, G, H, I, J, K, L, h int32
	var j, k, l, n, o, r, p, N, O, P, Q, R, S, T, s, U int32
	var t, e, u, V, W, q, v, w, i, X, x, Y, Z, y, b, aa int32
	var ab, ac, ad, ae, af, ag, ah, d, ai, aj, ak int32
	var al, am int64
	g = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	r = g
	p = g
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	s = g
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	e = r
	u = g
g:
	V = m.G1
	if V == 0 {
		goto h
	}
i:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(s == x) != 0 {
		goto j
	}
	y = e
k:
	b = y
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 32
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = E
	j = L
	k = G
	l = H
	n = I
	o = J
	r = K
	p = F
	goto c
n:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 32
	m.StepsLeft = f
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	s = T
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	e = t
	u = base.B2i32(t == 0)
	goto g
h:
	if u != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = W - q
	w = e + q
	i = (-12 - w) & 3
	if uint32(v) < uint32(i) {
		goto a
	}
	if !(uint32(v-i) < 32) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = i + q + 32
		b = i + (w + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	Y = Fn9182(m, h, 32, 4)
	a = m.M
	f = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto n
	}
	y = Y
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(p)
	ab = 3
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ab)
	al = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	m.StepsLeft = f
	return b
}
func Fn9269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, z, A, B, C, D, c, E, F, G, H, I, J, K, L, h int32
	var j, k, l, n, o, r, p, N, O, P, Q, R, S, T, s, U int32
	var t, e, u, V, W, q, v, w, i, X, x, Y, Z, y, b, aa int32
	var ab, ac, ad, ae, af, ag, ah, d, ai, aj, ak int32
	var al, am, an int64
	g = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	r = g
	p = g
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	s = g
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	e = r
	u = g
g:
	V = m.G1
	if V == 0 {
		goto h
	}
i:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(s == x) != 0 {
		goto j
	}
	y = e
k:
	b = y
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 32
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = E
	j = L
	k = G
	l = H
	n = I
	o = J
	r = K
	p = F
	goto c
n:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 32
	m.StepsLeft = f
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	s = T
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	e = t
	u = base.B2i32(t == 0)
	goto g
h:
	if u != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = W - q
	w = e + q
	i = (-12 - w) & 3
	if uint32(v) < uint32(i) {
		goto a
	}
	if !(uint32(v-i) < 36) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = i + q + 36
		b = i + (w + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	Y = Fn9182(m, h, 36, 4)
	a = m.M
	f = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto n
	}
	y = Y
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(p)
	ab = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ab)
	al = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	m.StepsLeft = f
	return b
}
func Fn9283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, z, A, B, C, D, c, E, F, G, H, I, J, K, L, g int32
	var j, k, l, n, o, p, r, N, O, P, Q, R, S, T, s, U int32
	var t, e, u, V, W, q, v, w, h, X, x, Y, Z, y, b, aa int32
	var ab, ac, ad, ae, af, ag, ah, d, ai, aj, ak int32
	var al, am, an int64
	i = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	r = i
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	s = i
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	e = r
	u = i
g:
	V = m.G1
	if V == 0 {
		goto h
	}
i:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(s == x) != 0 {
		goto j
	}
	y = e
k:
	b = y
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 32
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = E
	j = L
	k = F
	l = G
	n = H
	o = I
	p = J
	r = K
	goto c
n:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 32
	m.StepsLeft = f
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	s = T
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	e = t
	u = base.B2i32(t == 0)
	goto g
h:
	if u != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = W - q
	w = e + q
	h = (-12 - w) & 3
	if uint32(v) < uint32(h) {
		goto a
	}
	if !(uint32(v-h) < 36) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + q + 36
		b = h + (w + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	Y = Fn9182(m, g, 36, 4)
	a = m.M
	f = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto n
	}
	y = Y
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ab = 117
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ab)
	al = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	m.StepsLeft = f
	return b
}
func Fn9288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, z, A, B, C, D, c, E, F, G, H, I, J, K, L, h int32
	var j, k, l, n, o, r, p, N, O, P, Q, R, S, T, s, U int32
	var t, e, u, V, W, q, v, w, i, X, x, Y, Z, y, b, aa int32
	var ab, ac, ad, ae, af, ag, ah, d, ai, aj, ak int32
	var al, am int64
	g = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	r = g
	p = g
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	s = g
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	e = r
	u = g
g:
	V = m.G1
	if V == 0 {
		goto h
	}
i:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(s == x) != 0 {
		goto j
	}
	y = e
k:
	b = y
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 32
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = E
	j = L
	k = G
	l = H
	n = I
	o = J
	r = K
	p = F
	goto c
n:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 32
	m.StepsLeft = f
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	s = T
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	e = t
	u = base.B2i32(t == 0)
	goto g
h:
	if u != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = W - q
	w = e + q
	i = (-12 - w) & 3
	if uint32(v) < uint32(i) {
		goto a
	}
	if !(uint32(v-i) < 32) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = i + q + 32
		b = i + (w + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	Y = Fn9182(m, h, 32, 4)
	a = m.M
	f = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto n
	}
	y = Y
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(p)
	ab = 129
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ab)
	al = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	m.StepsLeft = f
	return b
}
func Fn9388(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, E, F, G, H, I, i, J, K, L, d, o, p, N, O, P int32
	var Q, R, S, T, q, U, r, s, t, g, u, v, V, W, w, e int32
	var X, j, x, y, h, k, l, Y, z, Z, aa, A, b, ab, B, ac int32
	var C, ad, ae, af, ag, ah, ai, aj, ak, n, al, am, an int32
	var D int64
	f = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	d = l0
	o = f
	p = f
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	q = f
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	g = o
	u = f
	v = f
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	k = g
	l = p
j:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(q == z) != 0 {
		goto k
	}
	A = k
l:
	b = A
b:
	ab = m.G1
	if ab == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = J
	o = L
	p = K
	goto d
o:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	q = T
	goto f
g:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d+456))) = r
	s = d + 152
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	g = t
	u = s
	v = base.B2i32(t == r)
	goto h
i:
	if v == 0 {
		goto p
	}
	w = d + 16
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	if e == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+4)))
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = X - j
	y = e + j
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if uint32(x-h) < 36 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h + j + 36
	b = h + (y + 12)
	goto b
p:
	W = *(*int32)(unsafe.Add(a, uint32(g+32)))
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	b = g
	goto b
a:
	k = e
	l = w
	goto j
k:
	m.StepsLeft = c - 1
	Z = Fn9182(m, l, 36, 4)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto o
	}
	A = Z
	goto l
m:
	B = d + 112
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(C)
	ad = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+13)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	goto n
}
func Fn9390(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, D, E, F, G, H, i, I, J, K, d, p, q, L, N, O int32
	var P, Q, R, S, r, T, s, t, u, g, v, w, U, V, x, e int32
	var W, j, y, z, h, k, l, X, A, Y, Z, B, b, aa, C, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, n, al, am, an int32
	var o int64
	f = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	d = l0
	p = f
	q = f
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	r = f
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	g = p
	v = f
	w = f
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	k = g
	l = q
j:
	X = m.G1
	A = 0
	if base.B2i32(X == A)|base.B2i32(r == A) != 0 {
		goto k
	}
	B = k
l:
	b = B
b:
	aa = m.G1
	if aa == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = I
	p = K
	q = J
	goto d
o:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	r = S
	goto f
g:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d+456))) = s
	t = d + 152
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = u
	v = t
	w = base.B2i32(u == s)
	goto h
i:
	if w == 0 {
		goto p
	}
	x = d + 16
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = W - j
	z = e + j
	h = (-12 - z) & 3
	if uint32(y) < uint32(h) {
		goto a
	}
	if uint32(y-h) < 36 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h + j + 36
	b = h + (z + 12)
	goto b
p:
	V = *(*int32)(unsafe.Add(a, uint32(g+32)))
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	b = g
	goto b
a:
	k = e
	l = x
	goto j
k:
	m.StepsLeft = c - 1
	Y = Fn9182(m, l, 36, 4)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto o
	}
	B = Y
	goto l
m:
	C = d + 112
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ac)
	ad = int32(*(*uint16)(unsafe.Add(a, _consts[89])))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(C))) = b
	goto n
}
func Fn9411(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, D, E, F, G, H, h, I, J, K, L, g, c, p, q, N int32
	var O, P, Q, R, S, T, r, U, s, t, i, u, v, V, W, w int32
	var e, X, l, x, y, j, n, o, Y, z, Z, aa, A, b, ab, B int32
	var C, ac, ad, ae, af, ag, ah, k, ai, aj, ak int32
	var al, am, an, ao int64
	f = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	g = l0
	c = l1
	p = f
	q = f
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	r = f
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	i = p
	u = f
	v = f
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	n = i
	o = q
j:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(r == z) != 0 {
		goto k
	}
	A = n
l:
	b = A
b:
	ab = m.G1
	if ab == 0 {
		goto m
	}
n:
	m.StepsLeft = d
	return
c:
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
	g = I
	c = L
	p = J
	q = K
	goto d
o:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
	m.StepsLeft = d
	return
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
	s = g + 152
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	i = t
	u = s
	v = base.B2i32(t == 0)
	goto h
i:
	if v == 0 {
		goto p
	}
	w = g + 16
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	if e == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+4)))
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = X - l
	y = e + l
	j = (-12 - y) & 3
	if uint32(x) < uint32(j) {
		goto a
	}
	if uint32(x-j) < 36 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = j + l + 36
	b = j + (y + 12)
	goto b
p:
	W = *(*int32)(unsafe.Add(a, uint32(i+32)))
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	b = i
	goto b
a:
	n = e
	o = w
	goto j
k:
	m.StepsLeft = d - 1
	Z = Fn9182(m, o, 36, 4)
	a = m.M
	d = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto o
	}
	A = Z
	goto l
m:
	B = g + 112
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	al = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	goto n
}
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, af, ag, ah, ai, aj, h, ak, al, am, an, ao, c, l, n, O int32
	var P, ap, aq, ar, as, at, au, av, o, aw, Q, p, q, i, ax, r int32
	var ay, R, az, aA, s, t, aB, S, j, aC, aD, aE, aF, aG, e, aH int32
	var aI, aJ, aK, aL, aM, aN, f, x, y, T, U, V, W, aO, aP, aQ int32
	var aR, aS, aT, aU, X, aV, aW, Y, Z, aa, z, A, d, B, aX, C int32
	var aY, aZ, D, E, a0, ab, a1, a2, a3, a4, a5, a6, a7, a8, a9, g int32
	var ba, bb, bc, bd, F, G, be, u, bf, ac, bg, bh, v, ad, H, bi int32
	var I, bj, bk, bl, ae, bm, J, K, L, N, bn, bo, bp, bq, br, bs int32
	var k, bt, bu, bv int32
	var bw int64
	w = 0
	af = m.G1
	if af == 2 {
		goto d
	}
	c = l0
	l = l1
	n = l2
	O = w
	P = w
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	o = w
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	p = n
	q = O
	i = P
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	r = p
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	s = r
	t = i
m:
	aB = m.G1
	S = 0
	if base.B2i32(aB == S)|base.B2i32(o == S) != 0 {
		goto n
	}
o:
	F = s
	G = t
p:
	be = m.G1
	if be != 0 {
		goto q
	}
	u = q & 255
r:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	v = u
	ad = F
	H = G
v:
	bi = m.G1
	if bi != 0 {
		goto w
	}
	I = q & 255
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
z:
	bl = m.G1
	ae = 0
	if base.B2i32(bl == ae)&base.B2i32(H < ae) != 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
d:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 20
	aj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = ak
	l = al
	n = am
	O = ao
	P = an
	goto e
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = N
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	m.StepsLeft = b
	return
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	o = av
	goto g
h:
	Q = n << 6
	p = n & 8
	q = Q & 16256
	i = base.I32_extend8_s(Q)
	goto i
j:
	if p != 0 {
		v = c
		ad = p
		H = i
		goto v
	}
	r = base.B2i32(0 <= i)
	goto k
l:
	if r != 0 {
		F = r
		G = i
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+200)))
	az = *(*int32)(unsafe.Add(a, uint32(c+172)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+204)))
	s = aA - R
	t = R - az
	goto m
n:
	j = 0
	aC = m.G1
	if aC == 2 {
		goto C
	}
	f = c
	x = t
	y = s
	T = j
	U = j
	V = j
	W = j
D:
	aO = m.G1
	if aO == 2 {
		goto E
	}
	X = j
F:
	aV = m.G1
	if aV == 0 {
		goto G
	}
	z = T
	A = U
	d = V
	B = W
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	D = A
	E = B
J:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(X == ab) != 0 {
		goto K
	}
b:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
c:
	bd = m.G1
	if bd == 1 {
		J = c
		K = s
		L = t
		N = 0
		goto a
	}
	goto o
C:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	f = aH
	x = aI
	y = aJ
	T = aN
	U = aK
	V = aL
	W = aM
	goto D
M:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 28
	goto c
E:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	X = aU
	goto F
G:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	Z = f + 456
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	z = Z
	A = base.B2i32(aa == 0)
	d = Y
	B = aa
	goto H
I:
	if A != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f+336)))
	if B == C {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(C+9))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	bw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bw
	D = f + 4
	E = f + 276
	goto J
K:
	m.StepsLeft = b - 1
	Fn9231(m, D, E, x, y, 187, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto M
	}
	goto b
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(f+336)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	m.G0 = d + 16
	goto c
q:
	u = c
	goto r
s:
	m.StepsLeft = b - 1
	Fn9198(m, l, u)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bg = m.G1
	if bg == ac {
		J = u
		K = F
		L = G
		N = ac
		goto a
	}
	goto t
u:
	m.StepsLeft = b
	return
w:
	I = ad
	goto x
y:
	m.StepsLeft = b - 1
	Fn9194(m, l, I)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		J = v
		K = I
		L = H
		N = 2
		goto a
	}
	goto z
A:
	bm = *(*int32)(unsafe.Add(a, uint32(v+336)))
	*(*int32)(unsafe.Add(a, uint32(v+456))) = bm
	goto B
}
func Fn9577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	b := m.M
	var j, r, am, an, ao, G, ap, s, H, k, c, I, t, J, aq, K int32
	var u, v, l, w, ar, as, L, n, d, N, x, O, at, P, y, Q int32
	var z, R, S, T, o, e, U, A, V, au, W, B, X, f, av, Y int32
	var p, g, Z, C, aa, aw, ab, D, h, E, ac, i, ax, F, ay, az int32
	var q int32
	var ad, aA, ae, af, aB, ag, ah, aC, ai, aj, aD, ak, al int64
	j = 0
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(b, uint32(l0))) = ad
	if l2 == j {
		q = j
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l2-1))))
	if l3 == 0 {
		goto a
	}
	if uint32(l2) < 3 {
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if am != 48111 {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(b, uint32(l1+1))))
	if an != 49083 {
		goto a
	}
	ao = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+12)) = uint8(ao)
	G = 3
	h = l1 + G
	E = l2 - G
d:
	ac = 10
	i = E - base.B2i32(r == ac)
	if r != ac {
		F = i
		goto e
	}
	if i == 0 {
		F = i
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(h+i-1))))
	F = i - base.B2i32(ax == 13)
e:
	if F != 7 {
		q = j
		goto b
	}
	ay = *(*int32)(unsafe.Add(b, uint32(h)))
	if ay != 1313169247 {
		q = j
		goto b
	}
	az = *(*int32)(unsafe.Add(b, uint32(h+3)))
	q = base.B2i32(az == 1600078926)
b:
	*(*uint8)(unsafe.Add(b, uint32(l0)+13)) = uint8(q)
	m.StepsLeft = a
	return
a:
	if uint32(l2) < 3 {
		h = l1
		E = l2
		goto d
	}
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if ap != 8483 {
		h = l1
		E = l2
		goto d
	}
	s = l2 - base.B2i32(r == 10)
	if uint32(s) < 4 {
		goto f
	}
	H = 114
	k = l1
	c = s - 3
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < 8 {
		goto i
	}
	I = 8
	aA = *(*int64)(unsafe.Add(b, uint32(k)))
	ae = aA ^ base.I64_extend_i32_u(H)*72340172838076673
	af = -9187201950435737472
	if (72340172838076672-ae|ae)&af == af {
		k = k + I
		c = c - I
		goto h
	}
j:
	t = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = t + k
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aq == H {
		u = J
		goto l
	}
	K = t + 1
	if c != K {
		t = K
		goto k
	}
m:
	u = 0
l:
	if u == 0 {
		goto f
	}
	v = l1 + s
	l = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = l + 1
	ar = int32(*(*uint16)(unsafe.Add(b, uint32(w))))
	if ar == 25205 {
		goto o
	}
p:
	L = 114
	n = w
	d = v - 3 - w
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < 8 {
		goto r
	}
	N = 8
	aB = *(*int64)(unsafe.Add(b, uint32(n)))
	ag = aB ^ base.I64_extend_i32_u(L)*72340172838076673
	ah = -9187201950435737472
	if (72340172838076672-ag|ag)&ah == ah {
		n = n + N
		d = d - N
		goto q
	}
s:
	x = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = x + n
	at = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if at == L {
		y = O
		goto u
	}
	P = x + 1
	if d != P {
		x = P
		goto t
	}
v:
	y = 0
u:
	if y != 0 {
		l = y
		goto n
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
	m.StepsLeft = a
	return
w:
	Q = 2
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = Q
	z = l + 4
	R = v - z
	if uint32(R) < uint32(Q) {
		goto c
	}
	S = 32
	T = R - 1
	o = z
	e = T
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < 8 {
		goto y
	}
	U = 8
	aC = *(*int64)(unsafe.Add(b, uint32(o)))
	ai = aC ^ base.I64_extend_i32_u(S)*72340172838076673
	aj = -9187201950435737472
	if (72340172838076672-ai|ai)&aj == aj {
		o = o + U
		e = e - U
		goto x
	}
z:
	A = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = A + o
	au = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if au == S {
		B = V
		goto B
	}
	W = A + 1
	if e != W {
		A = W
		goto A
	}
C:
	B = 0
B:
	if B == 0 {
		goto c
	}
	X = B
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = X + 1
	av = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if av != 45 {
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = v - f
c:
	m.StepsLeft = a
	return
i:
	if c == 0 {
		goto m
	}
	goto j
o:
	as = int32(*(*uint16)(unsafe.Add(b, uint32(l+2))))
	if as == 31074 {
		goto w
	}
	goto p
r:
	if d == 0 {
		goto v
	}
	goto s
y:
	if e == 0 {
		goto C
	}
	goto z
E:
	Y = 32
	p = f
	g = z + T - f
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < 8 {
		goto g
	}
	Z = 8
	aD = *(*int64)(unsafe.Add(b, uint32(p)))
	ak = aD ^ base.I64_extend_i32_u(Y)*72340172838076673
	al = -9187201950435737472
	if (72340172838076672-ak|ak)&al == al {
		p = p + Z
		g = g - Z
		goto F
	}
G:
	C = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = C + p
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if aw == Y {
		D = aa
		goto I
	}
	ab = C + 1
	if g != ab {
		C = ab
		goto H
	}
J:
	D = 0
I:
	if D != 0 {
		X = D
		goto D
	}
	goto c
g:
	if g == 0 {
		goto J
	}
	goto G
	goto g
}
func Fn9741(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aj, ak, al, am, an, i, ao, ap, aq, ar, c, L, N, j, as int32
	var at, au, av, aw, ax, ay, k, az, aA, O, l, d, aB, e, aC, P int32
	var Q, aD, aE, z, aF, n, R, aG, aH, o, p, aI, S, aJ, aK, aL int32
	var aM, aN, f, aO, aP, aQ, aR, aS, q, r, s, A, T, aT, aU, aV int32
	var aW, aX, aY, aZ, B, a0, a1, C, t, u, a2, v, a3, U, V, a4 int32
	var a5, D, a6, E, a7, a8, W, a9, X, Y, ba, Z, aa, bb, bc, bd int32
	var be, bf, bg, g, bh, bi, bj, ab, ac, bk, ad, w, ae, af, bl, ag int32
	var F, G, bm, bn, x, bo, bp, bq, ah, ai, br, H, I, J, K, bs int32
	var bt, bu, bv, bw, bx, y, by, bz, bA int32
	h = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	c = l0
	L = h
	N = h
	j = h
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	k = h
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	l = L
	d = N
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	e = l
k:
	aC = m.G1
	P = 0
	if base.B2i32(aC == P)|base.B2i32(k == P) != 0 {
		goto l
	}
	z = c
m:
	aF = m.G1
	if aF == 0 {
		w = z
		ae = e
		af = j
		goto n
	}
	n = z
	R = e
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	o = R
	p = j
q:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ad = n
s:
	w = ad
	ae = o
	af = p
n:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	F = ae
	G = af
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	x = F
w:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	ah = x
y:
	ai = ah
z:
	br = m.G1
	if br == 0 {
		goto A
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
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ao
	L = ar
	N = ap
	j = aq
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = K
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(y))) = H
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = J
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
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
	k = ay
	goto g
h:
	aA = m.G0
	O = aA - 16
	m.G0 = O
	l = 0
	d = O
	goto i
j:
	if l != 0 {
		n = c
		R = l
		goto o
	}
	e = d + 12
	goto k
l:
	Q = 1
	m.StepsLeft = b - 1
	aD = Fn9729(m, c, e, 18890516, 18890520, Q)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == Q {
		H = c
		I = e
		J = j
		K = 0
		goto a
	}
	z = aD
	goto m
p:
	aH = *(*int32)(unsafe.Add(a, _consts[91]))
	o = d + 12
	p = aH
	goto q
r:
	S = 0
	aJ = m.G1
	if aJ == 2 {
		goto B
	}
	q = n
	r = o
	s = 18890516
	A = p
	T = S
C:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	B = S
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	t = A
	u = T
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
	v = t
I:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(B == U) != 0 {
		goto J
	}
	D = v
K:
	a6 = m.G1
	if a6 == 0 {
		Y = D
		goto L
	}
	E = D
M:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(B == 1) != 0 {
		goto N
	}
	X = E
O:
	Y = X
L:
	ba = m.G1
	if ba == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = 1
	bk = m.G1
	if bk == ac {
		H = n
		I = o
		J = p
		K = ac
		goto a
	}
	ad = ab
	goto s
B:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = aO
	r = aS
	s = aP
	A = aQ
	T = aR
	goto C
c:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	ab = 0
	goto b
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	B = aZ
	goto E
F:
	a1 = m.G0
	C = a1 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	t = 0
	u = C
	goto G
H:
	if t != 0 {
		E = t
		goto M
	}
	v = u + 12
	goto I
J:
	V = 0
	m.StepsLeft = b - 1
	a4 = Fn9729(m, q, r, s, v, V)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		Z = v
		aa = V
		goto c
	}
	D = a4
	goto K
N:
	m.StepsLeft = b - 1
	a8 = Fn9749(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	W = 1
	a9 = m.G1
	if a9 == W {
		Z = E
		aa = W
		goto c
	}
	X = a8
	goto O
P:
	m.G0 = u + 16
	ab = Y
	goto b
t:
	ag = -1
	F = ag
	G = base.B2i32(w != ag)
	goto u
v:
	if G != 0 {
		bn = *(*int32)(unsafe.Add(a, _consts[92]))
		x = bn
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 44
	ai = F
	goto z
x:
	m.StepsLeft = b - 1
	bp = Fn9723(m, w, x)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		H = w
		I = x
		J = G
		K = 2
		goto a
	}
	ah = bp
	goto y
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return ai
}
func Fn9742(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aj, ak, al, am, an, i, ao, ap, aq, ar, c, L, N, j, as int32
	var at, au, av, aw, ax, ay, k, az, aA, O, l, d, aB, e, aC, P int32
	var Q, aD, aE, z, aF, n, R, aG, aH, o, p, aI, S, aJ, aK, aL int32
	var aM, aN, f, aO, aP, aQ, aR, aS, q, r, s, A, T, aT, aU, aV int32
	var aW, aX, aY, aZ, B, a0, a1, C, t, u, a2, v, a3, U, V, a4 int32
	var a5, D, a6, E, a7, a8, W, a9, X, Y, ba, Z, aa, bb, bc, bd int32
	var be, bf, bg, g, bh, bi, bj, ab, ac, bk, ad, w, ae, af, bl, ag int32
	var F, G, bm, bn, x, bo, bp, bq, ah, ai, br, H, I, J, K, bs int32
	var bt, bu, bv, bw, bx, y, by, bz, bA int32
	h = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	c = l0
	L = h
	N = h
	j = h
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	k = h
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	l = L
	d = N
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	e = l
k:
	aC = m.G1
	P = 0
	if base.B2i32(aC == P)|base.B2i32(k == P) != 0 {
		goto l
	}
	z = c
m:
	aF = m.G1
	if aF == 0 {
		w = z
		ae = e
		af = j
		goto n
	}
	n = z
	R = e
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	o = R
	p = j
q:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ad = n
s:
	w = ad
	ae = o
	af = p
n:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	F = ae
	G = af
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	x = F
w:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	ah = x
y:
	ai = ah
z:
	br = m.G1
	if br == 0 {
		goto A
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
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ao
	L = ar
	N = ap
	j = aq
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = K
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(y))) = H
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = J
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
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
	k = ay
	goto g
h:
	aA = m.G0
	O = aA - 16
	m.G0 = O
	l = 0
	d = O
	goto i
j:
	if l != 0 {
		n = c
		R = l
		goto o
	}
	e = d + 12
	goto k
l:
	Q = 1
	m.StepsLeft = b - 1
	aD = Fn9729(m, c, e, 18890516, 18890520, Q)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == Q {
		H = c
		I = e
		J = j
		K = 0
		goto a
	}
	z = aD
	goto m
p:
	aH = *(*int32)(unsafe.Add(a, _consts[91]))
	o = d + 12
	p = aH
	goto q
r:
	S = 0
	aJ = m.G1
	if aJ == 2 {
		goto B
	}
	q = n
	r = o
	s = 18890516
	A = p
	T = S
C:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	B = S
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	t = A
	u = T
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
	v = t
I:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(B == U) != 0 {
		goto J
	}
	D = v
K:
	a6 = m.G1
	if a6 == 0 {
		Y = D
		goto L
	}
	E = D
M:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(B == 1) != 0 {
		goto N
	}
	X = E
O:
	Y = X
L:
	ba = m.G1
	if ba == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = 1
	bk = m.G1
	if bk == ac {
		H = n
		I = o
		J = p
		K = ac
		goto a
	}
	ad = ab
	goto s
B:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = aO
	r = aS
	s = aP
	A = aQ
	T = aR
	goto C
c:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	ab = 0
	goto b
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	B = aZ
	goto E
F:
	a1 = m.G0
	C = a1 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	t = 0
	u = C
	goto G
H:
	if t != 0 {
		E = t
		goto M
	}
	v = u + 12
	goto I
J:
	V = 0
	m.StepsLeft = b - 1
	a4 = Fn9729(m, q, r, s, v, V)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		Z = v
		aa = V
		goto c
	}
	D = a4
	goto K
N:
	m.StepsLeft = b - 1
	a8 = Fn9749(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	W = 1
	a9 = m.G1
	if a9 == W {
		Z = E
		aa = W
		goto c
	}
	X = a8
	goto O
P:
	m.G0 = u + 16
	ab = Y
	goto b
t:
	ag = -1
	F = ag
	G = base.B2i32(w != ag)
	goto u
v:
	if G != 0 {
		bn = *(*int32)(unsafe.Add(a, _consts[92]))
		x = bn
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 44
	ai = F
	goto z
x:
	m.StepsLeft = b - 1
	bp = Fn9724(m, w, x)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		H = w
		I = x
		J = G
		K = 2
		goto a
	}
	ah = bp
	goto y
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return ai
}
func Fn9743(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aj, ak, al, am, an, h, ao, ap, aq, ar, c, L, N, i, as int32
	var at, au, av, aw, ax, ay, j, az, aA, O, d, k, aB, e, aC, P int32
	var Q, aD, aE, z, aF, l, R, aG, aH, n, o, aI, S, aJ, aK, aL int32
	var aM, aN, f, aO, aP, aQ, aR, aS, p, q, r, A, T, aT, aU, aV int32
	var aW, aX, aY, aZ, B, a0, a1, C, s, t, a2, u, a3, U, V, a4 int32
	var a5, D, a6, E, a7, a8, W, a9, X, Y, ba, Z, aa, bb, bc, bd int32
	var be, bf, bg, g, bh, bi, bj, ab, ac, bk, ad, v, ae, af, bl, ag int32
	var F, G, bm, bn, w, bo, bp, bq, ah, ai, br, H, I, J, K, bs int32
	var bt, bu, bv, bw, bx, x, by, bz, bA int32
	y = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	c = l0
	L = l1
	N = y
	i = y
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	j = y
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	d = L
	k = N
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	e = k
k:
	aC = m.G1
	P = 0
	if base.B2i32(aC == P)|base.B2i32(j == P) != 0 {
		goto l
	}
	z = c
m:
	aF = m.G1
	if aF == 0 {
		v = z
		ae = e
		af = i
		goto n
	}
	l = z
	R = e
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	n = R
	o = i
q:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	ad = l
s:
	v = ad
	ae = n
	af = o
n:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	F = ae
	G = af
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	w = F
w:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	ah = w
y:
	ai = ah
z:
	br = m.G1
	if br == 0 {
		goto A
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
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ao
	L = ar
	N = ap
	i = aq
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = K
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = J
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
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
	j = ay
	goto g
h:
	aA = m.G0
	O = aA - 16
	m.G0 = O
	d = O
	k = 0
	goto i
j:
	if k != 0 {
		l = c
		R = k
		goto o
	}
	e = d + 12
	goto k
l:
	Q = 1
	m.StepsLeft = b - 1
	aD = Fn9729(m, c, e, 18890516, 18890520, Q)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == Q {
		H = c
		I = e
		J = i
		K = 0
		goto a
	}
	z = aD
	goto m
p:
	aH = *(*int32)(unsafe.Add(a, _consts[91]))
	n = d + 12
	o = aH
	goto q
r:
	S = 0
	aJ = m.G1
	if aJ == 2 {
		goto B
	}
	p = l
	q = n
	r = 18890516
	A = o
	T = S
C:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	B = S
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	s = A
	t = T
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
	u = s
I:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(B == U) != 0 {
		goto J
	}
	D = u
K:
	a6 = m.G1
	if a6 == 0 {
		Y = D
		goto L
	}
	E = D
M:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(B == 1) != 0 {
		goto N
	}
	X = E
O:
	Y = X
L:
	ba = m.G1
	if ba == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = 1
	bk = m.G1
	if bk == ac {
		H = l
		I = n
		J = o
		K = ac
		goto a
	}
	ad = ab
	goto s
B:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = aO
	q = aS
	r = aP
	A = aQ
	T = aR
	goto C
c:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	ab = 0
	goto b
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	B = aZ
	goto E
F:
	a1 = m.G0
	C = a1 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	s = 0
	t = C
	goto G
H:
	if s != 0 {
		E = s
		goto M
	}
	u = t + 12
	goto I
J:
	V = 0
	m.StepsLeft = b - 1
	a4 = Fn9729(m, p, q, r, u, V)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		Z = u
		aa = V
		goto c
	}
	D = a4
	goto K
N:
	m.StepsLeft = b - 1
	a8 = Fn9749(m, p, q, r)
	a = m.M
	b = m.StepsLeft
	W = 1
	a9 = m.G1
	if a9 == W {
		Z = E
		aa = W
		goto c
	}
	X = a8
	goto O
P:
	m.G0 = t + 16
	ab = Y
	goto b
t:
	ag = -1
	F = ag
	G = base.B2i32(v != ag)
	goto u
v:
	if G != 0 {
		bn = *(*int32)(unsafe.Add(a, _consts[92]))
		w = bn
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 44
	ai = F
	goto z
x:
	m.StepsLeft = b - 1
	bp = Fn9720(m, v, w)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		H = v
		I = w
		J = G
		K = 2
		goto a
	}
	ah = bp
	goto y
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return ai
}
