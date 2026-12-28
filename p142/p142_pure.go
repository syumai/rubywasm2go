package p142

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p132"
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
	bg = Fn9627(m, bf, 5, 18690256)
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
	w = Fn9833(m, 128)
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
func Fn52(m *base.Module, l0 int32) int32 {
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
	aq = Fn6044(m, d, k)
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
	av = Fn7908(m, 16799781, 6)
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
	aA = Fn7908(m, 16884062, 12)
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
	aE = Fn8594(m, d, g, L, L)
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
	a0 = Fn8594(m, c, 3473, B, B)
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
	a6 = Fn6041(m, c)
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
func Fn107(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aN = Fn6390(m, o, w, x, y, N)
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
	a6 = Fn104(m, g, q, E)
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
func Fn129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, P, Q, R, S, T, g, U, V, W, X, d, c, s, E, Y int32
	var Z, aa, ab, ac, ad, ae, e, af, ag, F, f, ah, G, ai, aj, t int32
	var ak, al, h, am, an, H, ao, u, ap, i, aq, ar, j, as, I, at int32
	var au, v, av, w, aw, ax, x, ay, y, az, aA, aB, aC, aD, z, aE int32
	var aF, aG, k, A, B, aH, aI, aJ, aK, aL, aM, aN, aO, J, K, aP int32
	var aQ, L, aR, aS, aT, aU, aV, aW, aX, C, aY, aZ, a0, N, a1, O int32
	var D, a2, l, n, o, p, a3, a4, a5, a6, a7, a8, q, a9, ba, bb int32
	r = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	d = l0
	c = l1
	s = r
	E = r
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	e = r
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	f = E
i:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(e == G) != 0 {
		goto j
	}
	t = s
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	h = t
m:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	u = h
o:
	ap = m.G1
	if ap != 0 {
		goto p
	}
	i = base.B2i32(u == 0)
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	j = c
s:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	v = j
u:
	av = m.G1
	if av == 0 {
		D = v
		goto b
	}
	w = v
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	x = d
x:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	O = w
z:
	D = O
b:
	a2 = m.G1
	if a2 == 0 {
		goto A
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
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = U
	c = X
	s = V
	E = W
	goto e
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = p
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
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
	e = ae
	goto g
h:
	ag = m.G0
	F = ag - 16
	m.G0 = F
	f = F
	goto i
j:
	m.StepsLeft = b - 1
	ai = Fn6044(m, c, d)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		l = d
		n = c
		o = s
		p = 0
		goto a
	}
	t = ai
	goto k
l:
	if t != 0 {
		D = c
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	h = al
	goto m
n:
	m.StepsLeft = b - 1
	an = Fn6044(m, c, h)
	a = m.M
	b = m.StepsLeft
	H = 1
	ao = m.G1
	if ao == H {
		l = d
		n = c
		o = h
		p = H
		goto a
	}
	u = an
	goto o
p:
	i = u
	goto q
r:
	if i != 0 {
		w = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	j = ar
	goto s
t:
	I = 1
	m.StepsLeft = b - 1
	at = Fn8594(m, d, j, I, f)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == I {
		l = d
		n = j
		o = i
		p = 2
		goto a
	}
	v = at
	goto u
w:
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	x = ax
	goto x
y:
	y = 0
	az = m.G1
	if az == 2 {
		goto B
	}
	k = y
	A = y
	B = x
C:
	aH = m.G1
	aI = m.G1
	if aI == 2 {
		goto D
	}
	J = y
E:
	if base.B2i32(aH == 0)|base.B2i32(J == 0) != 0 {
		goto F
	}
	L = k
G:
	aR = m.G1
	if aR == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		l = x
		n = w
		o = i
		p = 3
		goto a
	}
	O = N
	goto z
B:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	k = aE
	A = aF
	B = aG
	goto C
I:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = K
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	N = 0
	goto c
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	J = aO
	goto E
F:
	K = 0
	m.StepsLeft = b - 1
	aP = Fn6055(m, k, A, B, K)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto I
	}
	L = aP
	goto G
H:
	N = L
	goto c
A:
	m.G0 = f + 16
	m.StepsLeft = b
	return D
}
func Fn234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8556(m, aH)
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
	a2 = Fn4714(m, g, s)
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
	a8 = Fn4714(m, i, L)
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
	bp = Fn352(m, k, e)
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
	bs = Fn430(m, v)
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
	Fn8570(m, n, P, P)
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
func Fn236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8556(m, aH)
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
	a2 = Fn4714(m, g, s)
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
	a8 = Fn4714(m, i, L)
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
	bp = Fn352(m, k, e)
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
	bs = Fn433(m, v)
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
	Fn8570(m, n, P, P)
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
func Fn238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8556(m, aH)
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
	a2 = Fn4714(m, g, s)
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
	a8 = Fn4714(m, i, L)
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
	bp = Fn352(m, k, e)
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
	bs = Fn434(m, v)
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
	Fn8570(m, n, P, P)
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
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8556(m, aH)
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
	a2 = Fn4714(m, g, s)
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
	a8 = Fn4714(m, i, L)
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
	bp = Fn352(m, k, e)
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
	bs = Fn435(m, v)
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
	Fn8570(m, n, P, P)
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
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8556(m, aH)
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
	a2 = Fn4714(m, g, s)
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
	a8 = Fn4714(m, i, L)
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
	bp = Fn352(m, k, e)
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
	bs = Fn438(m, v)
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
	Fn8570(m, n, P, P)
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
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn8556(m, aH)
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
	a2 = Fn4714(m, g, s)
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
	a8 = Fn4714(m, i, L)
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
	bp = Fn352(m, k, e)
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
	Fn8570(m, n, P, P)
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
func Fn260(m *base.Module, l0 int32) int32 {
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
	if q == 17199156 {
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
	Fn3988(m, g, 17199156)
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
	ai = Fn356(m, l)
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
	Fn3989(m, i, 16870980)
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
func Fn263(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, p, N, O, P, c, e, w, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, x, y, z, f, g, aa, q int32
	var A, ab, B, ac, ad, ae, C, af, D, l, ag, ah, E, ai, h, aj int32
	var ak, al, F, G, i, n, o, am, an, ao, r, s, t, u, ap, aq int32
	var ar, as, at, au, v, av, aw, ax int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	w = j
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
	z = j
	f = e
	g = d
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(k == B) != 0 {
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
	l = c
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	h = l
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	i = h
	n = f
	o = g
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = N
	e = P
	w = O
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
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
	d = w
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
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		i = c
		n = e
		o = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	q = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17199156 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if A != 0 {
		q = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, g, 17199156)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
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
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af
A:
	l = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ah = Fn356(m, l)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		r = l
		s = f
		t = g
		u = E
		goto b
	}
	h = ah
	goto t
u:
	if h <= -2 {
		goto B
	}
	al = base.I32_rem_u_s(h+1, int32(7))
	F = al
C:
	if F == 1 {
		goto D
	}
	G = 0
E:
	m.StepsLeft = b
	return G
B:
	ak = base.I32_rem_u_s(-2-h, int32(7))
	F = 6 - ak
	goto C
D:
	G = 6
	goto E
v:
	m.StepsLeft = b - 1
	Fn3989(m, i, 16870980)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		r = i
		s = n
		t = o
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn264(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, p, N, O, P, c, e, w, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, x, y, z, f, g, aa, q int32
	var A, ab, B, ac, ad, ae, C, af, D, l, ag, ah, E, ai, h, aj int32
	var ak, al, F, G, i, n, o, am, an, ao, r, s, t, u, ap, aq int32
	var ar, as, at, au, v, av, aw, ax int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	w = j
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
	z = j
	f = e
	g = d
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(k == B) != 0 {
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
	l = c
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	h = l
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	i = h
	n = f
	o = g
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = N
	e = P
	w = O
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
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
	d = w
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
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		i = c
		n = e
		o = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	q = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17199156 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if A != 0 {
		q = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, g, 17199156)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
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
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af
A:
	l = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ah = Fn356(m, l)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		r = l
		s = f
		t = g
		u = E
		goto b
	}
	h = ah
	goto t
u:
	if h <= -2 {
		goto B
	}
	al = base.I32_rem_u_s(h+1, int32(7))
	F = al
C:
	if F == 2 {
		goto D
	}
	G = 0
E:
	m.StepsLeft = b
	return G
B:
	ak = base.I32_rem_u_s(-2-h, int32(7))
	F = 6 - ak
	goto C
D:
	G = 6
	goto E
v:
	m.StepsLeft = b - 1
	Fn3989(m, i, 16870980)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		r = i
		s = n
		t = o
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn265(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, p, N, O, P, c, e, w, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, x, y, z, f, g, aa, q int32
	var A, ab, B, ac, ad, ae, C, af, D, l, ag, ah, E, ai, h, aj int32
	var ak, al, F, G, i, n, o, am, an, ao, r, s, t, u, ap, aq int32
	var ar, as, at, au, v, av, aw, ax int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	w = j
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
	z = j
	f = e
	g = d
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(k == B) != 0 {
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
	l = c
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	h = l
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	i = h
	n = f
	o = g
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = N
	e = P
	w = O
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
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
	d = w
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
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		i = c
		n = e
		o = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	q = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17199156 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if A != 0 {
		q = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, g, 17199156)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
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
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af
A:
	l = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ah = Fn356(m, l)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		r = l
		s = f
		t = g
		u = E
		goto b
	}
	h = ah
	goto t
u:
	if h <= -2 {
		goto B
	}
	al = base.I32_rem_u_s(h+1, int32(7))
	F = al
C:
	if F == 3 {
		goto D
	}
	G = 0
E:
	m.StepsLeft = b
	return G
B:
	ak = base.I32_rem_u_s(-2-h, int32(7))
	F = 6 - ak
	goto C
D:
	G = 6
	goto E
v:
	m.StepsLeft = b - 1
	Fn3989(m, i, 16870980)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		r = i
		s = n
		t = o
		u = 2
		goto b
	}
	goto w
x:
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
	var j, H, I, J, K, L, p, N, O, P, c, e, w, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, x, y, z, f, g, aa, q int32
	var A, ab, B, ac, ad, ae, C, af, D, l, ag, ah, E, ai, h, aj int32
	var ak, al, F, G, i, n, o, am, an, ao, r, s, t, u, ap, aq int32
	var ar, as, at, au, v, av, aw, ax int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	w = j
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
	z = j
	f = e
	g = d
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(k == B) != 0 {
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
	l = c
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	h = l
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	i = h
	n = f
	o = g
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = N
	e = P
	w = O
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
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
	d = w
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
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		i = c
		n = e
		o = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	q = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17199156 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if A != 0 {
		q = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, g, 17199156)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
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
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af
A:
	l = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ah = Fn356(m, l)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		r = l
		s = f
		t = g
		u = E
		goto b
	}
	h = ah
	goto t
u:
	if h <= -2 {
		goto B
	}
	al = base.I32_rem_u_s(h+1, int32(7))
	F = al
C:
	if F == 4 {
		goto D
	}
	G = 0
E:
	m.StepsLeft = b
	return G
B:
	ak = base.I32_rem_u_s(-2-h, int32(7))
	F = 6 - ak
	goto C
D:
	G = 6
	goto E
v:
	m.StepsLeft = b - 1
	Fn3989(m, i, 16870980)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		r = i
		s = n
		t = o
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn267(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, p, N, O, P, c, e, w, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, x, y, z, f, g, aa, q int32
	var A, ab, B, ac, ad, ae, C, af, D, l, ag, ah, E, ai, h, aj int32
	var ak, al, F, G, i, n, o, am, an, ao, r, s, t, u, ap, aq int32
	var ar, as, at, au, v, av, aw, ax int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	w = j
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
	z = j
	f = e
	g = d
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(k == B) != 0 {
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
	l = c
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	h = l
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	i = h
	n = f
	o = g
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = N
	e = P
	w = O
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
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
	d = w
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
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		i = c
		n = e
		o = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	q = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17199156 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if A != 0 {
		q = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, g, 17199156)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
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
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af
A:
	l = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ah = Fn356(m, l)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		r = l
		s = f
		t = g
		u = E
		goto b
	}
	h = ah
	goto t
u:
	if h <= -2 {
		goto B
	}
	al = base.I32_rem_u_s(h+1, int32(7))
	F = al
C:
	if F == 5 {
		goto D
	}
	G = 0
E:
	m.StepsLeft = b
	return G
B:
	ak = base.I32_rem_u_s(-2-h, int32(7))
	F = 6 - ak
	goto C
D:
	G = 6
	goto E
v:
	m.StepsLeft = b - 1
	Fn3989(m, i, 16870980)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		r = i
		s = n
		t = o
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn268(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, p, N, O, P, c, e, w, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, x, y, z, f, g, aa, q int32
	var A, ab, B, ac, ad, ae, C, af, D, l, ag, ah, E, ai, h, aj int32
	var ak, al, F, G, i, n, o, am, an, ao, r, s, t, u, ap, aq int32
	var ar, as, at, au, v, av, aw, ax int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	w = j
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
	z = j
	f = e
	g = d
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(k == B) != 0 {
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
	l = c
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	h = l
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	i = h
	n = f
	o = g
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = N
	e = P
	w = O
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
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
	d = w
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
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		i = c
		n = e
		o = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	q = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17199156 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if A != 0 {
		q = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, g, 17199156)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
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
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af
A:
	l = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ah = Fn356(m, l)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		r = l
		s = f
		t = g
		u = E
		goto b
	}
	h = ah
	goto t
u:
	if h <= -2 {
		goto B
	}
	al = base.I32_rem_u_s(h+1, int32(7))
	F = al
C:
	if F == 6 {
		goto D
	}
	G = 0
E:
	m.StepsLeft = b
	return G
B:
	ak = base.I32_rem_u_s(-2-h, int32(7))
	F = 6 - ak
	goto C
D:
	G = 6
	goto E
v:
	m.StepsLeft = b - 1
	Fn3989(m, i, 16870980)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		r = i
		s = n
		t = o
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn409(m *base.Module, l0 int32) int32 {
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
	i = 16949451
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
	aT = Fn7521(m, q, i, p, 2)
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
	Fn365(m, f)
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
	x = 16903385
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
	bv = Fn7408(m, w, x, g)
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
func Fn515(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = Fn7071(m, i, g, h)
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
func Fn678(m *base.Module, l0 int32, l1 int32) {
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
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ba = Fn4417(m, L)
	a = m.M
	b = m.StepsLeft
	al = ba
N:
	am = 0
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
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
	an = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bj = Fn4417(m, P)
	a = m.M
	b = m.StepsLeft
	t = bj
U:
	u = 0
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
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
	K = *(*int32)(unsafe.Add(a, _consts[8]))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	O = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bi = *(*int32)(unsafe.Add(a, _consts[13]))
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
	bO = Fn4728(m, R, y, T)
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
	b5 = Fn4744(m, B, c, 6)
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
	cn = Fn4449(m, C)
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
	cD = *(*int32)(unsafe.Add(a, _consts[14]))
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
	j = 17216156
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
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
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
	c0 = *(*int32)(unsafe.Add(a, _consts[15]))
	H = c0
	goto ay
az:
	aI = 0
	m.StepsLeft = b - 1
	Fn3962(m, H, 16909307, aI)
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
	c9 = Fn4440(m, ad, ac, 0, Y, j, 24)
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
	dp = Fn3046(m, af, ae)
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
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, _consts[16]))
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
	aJ = Fn8454(m, o, z, 2)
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
	aX = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bi = Fn7496(m, C, q, A, B)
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
	bw = *(*int32)(unsafe.Add(a, _consts[18]))
	s = bw
	goto q
r:
	V = 1
	m.StepsLeft = b - 1
	by = Fn8594(m, d, s, V, i)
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
	bD = Fn5870(m, e)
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
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Y = Fn817(m, d, e, u, f)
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
	af = Fn5837(m, k, 106, 36)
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
func Fn960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, t, h, G, H int32
	var I, aj, ak, al, am, an, ao, ap, i, aq, ar, J, as, e, j, k int32
	var at, K, u, au, av, aw, ax, ay, l, az, aA, aB, aC, n, v, w int32
	var x, aD, aE, aF, aG, aH, aI, aJ, aK, L, N, aL, aM, O, aN, aO int32
	var aP, aQ, aR, aS, aT, o, aU, aV, aW, P, aX, c, aY, p, aZ, a0 int32
	var Q, R, S, y, a1, a2, T, a3, U, z, a4, q, a5, a6, V, f int32
	var r, a7, W, A, a8, X, Y, B, a9, ba, bb, C, D, E, F, bc int32
	var bd, be, bf, bg, bh, g, bi, bj, bk int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto f
	}
	t = l0
	h = l1
	G = l2
	H = s
	I = s
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	i = s
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	e = G
	j = H
	k = I
k:
	at = m.G1
	K = 0
	if base.B2i32(at == K)|base.B2i32(i == K) != 0 {
		goto l
	}
	c = h
m:
	aY = m.G1
	if aY != 0 {
		goto n
	}
	p = base.B2i32(c == 2)
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	y = j
q:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	U = y
s:
	z = U
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
	q = z
b:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	B = q
w:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = ae
	h = ai
	G = af
	H = ag
	I = ah
	goto g
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = F
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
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
	J = ar - 16
	m.G0 = J
	as = *(*int32)(unsafe.Add(a, _consts[19]))
	e = J
	j = 0
	k = as
	goto k
l:
	u = 0
	au = m.G1
	if au == 2 {
		goto A
	}
	n = h
	v = k
	w = u
	x = u
B:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto C
	}
	L = u
D:
	if base.B2i32(aD == 0)|base.B2i32(L == 0) != 0 {
		goto E
	}
	O = n
F:
	aN = m.G1
	if aN == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G1
	if aX == 1 {
		C = h
		D = j
		E = k
		F = 0
		goto c
	}
	c = P
	goto m
A:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = az
	v = aA
	w = aB
	x = aC
	goto B
H:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = N
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	P = 0
	goto d
C:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	L = aK
	goto D
E:
	N = 0
	m.StepsLeft = b - 1
	aL = Fn8618(m, n, v, w, x, N)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto H
	}
	O = aL
	goto F
G:
	P = O
	goto d
n:
	p = k
	goto o
p:
	if p != 0 {
		z = j
		goto t
	}
	a0 = base.B2i32(c == 0)
	if c == 0 {
		q = a0
		goto b
	}
	Q = c & 3
	if Q != 0 {
		q = Q
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = base.B2i32(R&31 != 5)
	if R&31 != 5 {
		q = S
		goto b
	}
	y = S
	goto q
r:
	m.StepsLeft = b - 1
	a2 = Fn6171(m, t, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	a3 = m.G1
	if a3 == T {
		C = c
		D = y
		E = p
		F = T
		goto c
	}
	U = a2
	goto s
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return z
v:
	a6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	f = c + 4
a:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == 0 {
		goto I
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if a7&8220 != 0 {
		goto J
	}
	X = r
K:
	Y = X
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	B = a6
	goto w
e:
	switch c {
	case 0:
		f = 18731348
		goto a
	default:
	case 2:
		goto M
	case 6:
		goto N
	}
	if c&1 != 0 {
		goto O
	}
	V = 18732892
P:
	f = V
	goto a
N:
	f = 18731344
	goto a
M:
	f = 18731340
	goto a
O:
	V = 18731276
	goto P
I:
	Y = 0
	goto L
J:
	W = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(W+20)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if a8&8220 != 0 {
		W = A
		goto Q
	}
	X = A
	goto K
x:
	m.StepsLeft = b - 1
	Fn3962(m, B, 16963746, e)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		C = c
		D = B
		E = p
		F = 2
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1264(m *base.Module, l0 int32) int32 {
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
	if o == 17922584 {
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
	Fn3988(m, g, 17922584)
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
	Fn3989(m, c, 16847934)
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
	am = *(*int32)(unsafe.Add(a, _consts[20]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3962(m, p, 16780901, 0)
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
func Fn1266(m *base.Module, l0 int32) int32 {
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
	if n == 17922584 {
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
	Fn3988(m, g, 17922584)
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
	Fn3989(m, c, 16847934)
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
	ak = *(*int32)(unsafe.Add(a, _consts[20]))
	p = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn3962(m, p, 16780901, 0)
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
func Fn1283(m *base.Module, l0 int32) int32 {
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
	i = 17922584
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
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	a5 = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+328)))
	C = a7
	D = B
	goto C
D:
	m.StepsLeft = b - 1
	a9 = Fn4443(m, C, z, A, i)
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
	bF = *(*int32)(unsafe.Add(a, _consts[21]))
	H = bF
	goto O
P:
	m.StepsLeft = b - 1
	bH = Fn4442(m, H, 24, 18077952)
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 910
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 911
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 17922660
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	bX = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ce = *(*int32)(unsafe.Add(a, _consts[5]))
	o = ce
	goto aa
ab:
	m.StepsLeft = b - 1
	cg = Fn4432(m, o, 8, 40)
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
	Fn8467(m, p)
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
	cN = Fn8470(m, p, O, P)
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
func Fn1334(m *base.Module, l0 int32, l1 int32) int32 {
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
	if G == 17922672 {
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
	Fn3988(m, g, 17922672)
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
	Fn3989(m, d, 16878750)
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
	bb = *(*int32)(unsafe.Add(a, _consts[23]))
	w = bb
	goto T
U:
	m.StepsLeft = b - 1
	Fn3962(m, w, 16847991, 0)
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
	bg = *(*int32)(unsafe.Add(a, _consts[24]))
	J = bg
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3962(m, J, 16802482, 0)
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
	bA = Fn5870(m, c)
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
	Fn1375(m, h, O, ap)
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
func Fn1465(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aq, ar, as, at, au, av, aw, d, ax, ay, az, aA, aB, aC, aD int32
	var i, aE, L, j, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN, c, N int32
	var O, P, aO, aP, aQ, aR, aS, aT, aU, e, aV, Q, R, z, l, n int32
	var aW, S, f, T, aX, aY, o, aZ, U, a0, a1, p, V, W, X, A int32
	var q, a2, a3, r, a4, Y, a5, a6, a7, s, a8, a9, ba, bb, B, bc int32
	var bd, t, u, v, w, be, bf, bg, bh, bi, bj, x, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, Z, bu, bv, aa, g, bw, bx, by, bz, bA int32
	var bB, bC, C, bD, bE, D, bF, ab, bG, bH, bI, E, bJ, ac, bK, ad int32
	var ae, bL, bM, bN, bO, bP, bQ, af, bR, bS, bT, ag, bU, bV, F, bW int32
	var ah, bX, bY, bZ, b0, b1, ai, b2, b3, h, aj, b4, b5, b6, b7, b8 int32
	var b9, ca, G, cb, cc, H, cd, ak, ce, cf, cg, I, ch, al, ci, am int32
	var an, cj, ck, cl, cm, cn, co, ao, cp, cq, cr, cs, J, K, ct, cu int32
	var cv, cw, cx, ap, cy, cz, cA, cB, cC int32
	y = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	d = l0
i:
	ax = m.G1
	if ax == 2 {
		goto j
	}
	i = y
k:
	aE = m.G1
	L = 0
	if base.B2i32(aE == L)|base.B2i32(i == L) != 0 {
		goto l
	}
m:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
o:
	bV = m.G1
	if bV != 0 {
		goto p
	}
	F = d + 96
q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 2) != 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	d = aw
	goto i
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = K
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + ap
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = J
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + ap
	m.StepsLeft = b
	return
j:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	i = aD
	goto k
l:
	j = 0
	aF = m.G1
	if aF == 2 {
		goto t
	}
	c = d
	N = j
	O = j
	P = j
u:
	aO = m.G1
	if aO == 2 {
		goto v
	}
	e = j
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
	z = N
	l = O
	n = P
y:
	aW = m.G1
	if n != 0 {
		goto z
	}
	S = 1
A:
	if S != 0 {
		goto B
	}
	A = z
	q = n
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	r = A
E:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
G:
	a6 = m.G1
	if a6 == 0 {
		goto H
	}
	s = r
I:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	B = c
M:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
d:
	bn = m.G1
	if bn == 1 {
		J = d
		K = 0
		goto b
	}
	goto m
t:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c = aK
	N = aL
	O = aN
	P = aM
	goto u
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = w
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	goto d
v:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	e = aU
	goto w
x:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = c + 8
	z = Q
	l = R
	n = base.B2i32(Q == R)
	goto y
z:
	S = aW
	goto A
B:
	f = z
	T = n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = m.G1
	if aX == 0 {
		goto P
	}
	o = T
Q:
	aZ = m.G1
	U = 0
	if base.B2i32(aZ == U)|base.B2i32(e == U) != 0 {
		goto R
	}
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	W = f
	X = o
U:
	A = W
	q = X
	goto C
P:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = aY
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4483(m, o)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		t = c
		u = f
		v = o
		w = 0
		goto a
	}
	goto S
T:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = base.B2i32(l != p)
	if l != p {
		f = p
		T = V
		goto O
	}
	W = p
	X = V
	goto U
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	r = a3
	goto E
F:
	m.StepsLeft = b - 1
	Fn4483(m, r)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a5 = m.G1
	if a5 == Y {
		t = c
		u = r
		v = q
		w = Y
		goto a
	}
	goto G
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	s = a7
	goto I
J:
	m.StepsLeft = b - 1
	Fn4483(m, s)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		t = c
		u = s
		v = q
		w = 2
		goto a
	}
	goto K
L:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	B = bb
	goto M
N:
	m.StepsLeft = b - 1
	Fn4483(m, B)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		t = B
		u = s
		v = q
		w = 3
		goto a
	}
	goto d
n:
	bp = m.G1
	if bp == 2 {
		goto V
	}
	aa = y
	g = d
W:
	bw = m.G1
	if bw == 2 {
		goto X
	}
	C = y
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	D = aa
aa:
	bF = m.G1
	ab = 0
	if base.B2i32(bF == ab)|base.B2i32(C == ab) != 0 {
		goto ab
	}
ac:
	bH = m.G1
	if bH == 0 {
		goto ad
	}
	E = g
ae:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(C == 1) != 0 {
		goto af
	}
e:
	ag = 1
	bU = m.G1
	if bU == ag {
		J = d
		K = ag
		goto b
	}
	goto o
V:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	bv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = bv
	g = bu
	goto W
f:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ae
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = D
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	goto e
X:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	C = bC
	goto Y
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+88))
	D = bE
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4483(m, D)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		ad = g
		ae = 0
		goto f
	}
	goto ac
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+84))
	E = bI
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4483(m, E)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bK = m.G1
	if bK == ac {
		ad = E
		ae = ac
		goto f
	}
	goto e
p:
	F = d
	goto q
r:
	ah = 0
	bX = m.G1
	if bX == 2 {
		goto ag
	}
	h = F
	aj = ah
ah:
	b4 = m.G1
	if b4 == 2 {
		goto ai
	}
	G = ah
aj:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	H = aj
al:
	cd = m.G1
	ak = 0
	if base.B2i32(cd == ak)|base.B2i32(G == ak) != 0 {
		goto am
	}
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	I = h
ap:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(G == 1) != 0 {
		goto aq
	}
c:
	cs = m.G1
	if cs == 1 {
		J = F
		K = 2
		goto b
	}
	goto s
ag:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	h = b2
	aj = b3
	goto ah
g:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = an
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = H
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	goto c
ai:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	G = ca
	goto aj
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	H = cc
	goto al
am:
	m.StepsLeft = b - 1
	Fn4483(m, H)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		am = h
		an = 0
		goto g
	}
	goto an
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = cg
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4483(m, I)
	a = m.M
	b = m.StepsLeft
	al = 1
	ci = m.G1
	if ci == al {
		am = I
		an = al
		goto g
	}
	goto c
	goto c
}
func Fn1493(m *base.Module, l0 int32) int32 {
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
	if n == 17922932 {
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
	Fn3988(m, g, 17922932)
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
	Fn3989(m, c, 16828558)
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
	an = *(*int32)(unsafe.Add(a, _consts[25]))
	q = an
	goto w
x:
	m.StepsLeft = b - 1
	Fn3962(m, q, 16797776, 0)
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
func Fn1528(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, l, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, n int32
	var z, ab, A, ac, ad, ae, B, o, C, af, h, i, ag, D, ah, ai int32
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
	if n == 17923060 {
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
	Fn3988(m, g, 17923060)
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
	C = B
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C)+392)))
	m.StepsLeft = b
	return af << 30 >> 31 & 6
B:
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	if o == 0 {
		E = o
		F = f
		G = g
		goto u
	}
	C = o
	goto C
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16828499)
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
	Fn3962(m, p, 16797746, 0)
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
func Fn1529(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, l, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, n int32
	var z, ab, A, ac, ad, ae, B, o, C, af, h, i, ag, D, ah, ai int32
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
	if n == 17923060 {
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
	Fn3988(m, g, 17923060)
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
	C = B
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C)+392)))
	m.StepsLeft = b
	return af << 29 >> 31 & 6
B:
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	if o == 0 {
		E = o
		F = f
		G = g
		goto u
	}
	C = o
	goto C
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16828499)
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
	Fn3962(m, p, 16797746, 0)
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
func Fn1530(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, l, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, n int32
	var z, ab, A, ac, ad, ae, B, o, C, af, h, i, ag, D, ah, ai int32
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
	if n == 17923060 {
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
	Fn3988(m, g, 17923060)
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
	C = B
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C)+392)))
	m.StepsLeft = b
	return af << 28 >> 31 & 6
B:
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	if o == 0 {
		E = o
		F = f
		G = g
		goto u
	}
	C = o
	goto C
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16828499)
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
	Fn3962(m, p, 16797746, 0)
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
func Fn1610(m *base.Module, l0 int32) int32 {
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
	bv = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	bw = Fn4548(m, 24)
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
	bz = Fn4432(m, k, 8199, 24)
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
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ao
	z = ao
	goto P
Q:
	m.StepsLeft = b - 1
	bE = Fn4431(m, z, y, 7, 24)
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
	bI = Fn4506(m, 0, 4)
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
	cl = *(*int32)(unsafe.Add(a, _consts[25]))
	E = cl
	goto aj
ak:
	aA = 0
	m.StepsLeft = b - 1
	Fn3962(m, E, 16845058, aA)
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
	cr = Fn9825(m, q)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, _consts[27]))
	ad = cr
	ae = cs
	af = cq
	goto ap
aq:
	m.StepsLeft = b - 1
	cu = Fn7496(m, af, q, ad, ae)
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
	cI = Fn3046(m, e, G)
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
	cO = Fn3046(m, ag, e)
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
func Fn1618(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, f, C, D, E int32
	var r, aj, ak, al, am, an, ao, ap, l, aq, ar, F, as, at, g, h int32
	var s, au, G, av, H, aw, ax, t, ay, n, az, I, i, J, aA, K int32
	var aB, u, aC, aD, aE, aF, aG, v, aH, aI, aJ, j, L, N, aK, aL int32
	var aM, aN, aO, aP, aQ, O, aR, P, aS, o, p, aT, Q, w, aU, aV int32
	var c, aW, x, R, aX, S, T, aY, aZ, a0, a1, a2, a3, y, a4, a5 int32
	var a6, U, V, a7, W, q, a8, a9, X, ba, bb, Y, bc, z, A, B int32
	var bd, be, bf, bg, bh, bi, k, bj, bk, bl int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	f = l0
	C = d
	D = d
	E = d
	r = d
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	l = d
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	g = C
	h = D
	s = E
h:
	au = m.G1
	if g != 0 {
		goto i
	}
	G = 1
j:
	if G != 0 {
		goto k
	}
	n = g
l:
	az = m.G1
	if az != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = I
	J = base.B2i32(I+1073741824 < 0)
n:
	aA = m.G1
	if J|aA == 0 {
		goto o
	}
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	W = i
q:
	q = W
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
	Y = q
v:
	bc = m.G1
	if bc == 0 {
		goto w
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
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ae
	C = ai
	D = af
	E = ag
	r = ah
	goto d
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = B
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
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
	l = ap
	goto f
g:
	ar = m.G0
	F = ar - 16
	m.G0 = F
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, _consts[28]))
	g = at
	h = F
	s = as
	goto h
i:
	G = au
	goto j
k:
	av = m.G1
	H = 0
	if base.B2i32(av == H)|base.B2i32(l == H) != 0 {
		goto x
	}
	t = g
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
A:
	n = t
	goto l
x:
	m.StepsLeft = b - 1
	aw = Fn7908(m, 16849300, 4)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		z = f
		A = g
		B = 0
		goto a
	}
	t = aw
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[28])) = t
	goto A
m:
	i = f
	J = r
	goto n
o:
	K = 1
	q = i<<(uint(K)%32) | K
	goto r
p:
	u = 0
	aC = m.G1
	if aC == 2 {
		goto B
	}
	j = i
	L = u
	N = u
C:
	aK = m.G1
	if aK == 2 {
		goto D
	}
	O = u
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	o = L
	p = N
G:
	aT = m.G1
	Q = 0
	if base.B2i32(aT == Q)|base.B2i32(O == Q) != 0 {
		goto H
	}
	c = o
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = 1
	a7 = m.G1
	if a7 == V {
		z = i
		A = n
		B = V
		goto a
	}
	W = U
	goto q
B:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	j = aH
	L = aI
	N = aJ
	goto C
K:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = p
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	U = 0
	goto b
D:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	O = aQ
	goto E
F:
	P = j >> 31
	aS = *(*int32)(unsafe.Add(a, _consts[29]))
	o = aS
	p = P ^ j - P
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aU = Fn3221(m, o, w, w)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == w {
		goto K
	}
	c = aU
	goto I
J:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&16384 != 0 {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = p
	S = x
	T = 1
M:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = T
	if j < 0 {
		goto N
	}
O:
	U = c
	goto b
L:
	R = x&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = R
	T = p
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = S & -8193
	goto O
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	goto t
u:
	X = 1
	m.StepsLeft = b - 1
	ba = Fn8594(m, s, n, X, h)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == X {
		z = q
		A = n
		B = 2
		goto a
	}
	Y = ba
	goto v
w:
	m.G0 = h + 16
	m.StepsLeft = b
	return Y
}
func Fn1674(m *base.Module, l0 int32, l1 int32) int64 {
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
	z = *(*int64)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[30])))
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
	N = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	return A
a:
	B = *(*int64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[31])))
	c = 4294967295
	g = B & c
	b = 32
	C = int64(uint64(f) >> (uint(b) % 64))
	D = g * C
	h = int64(uint64(B) >> (uint(b) % 64))
	E = f & c
	F = h * E
	G = E * g
	H = int64(*(*uint32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[32]))))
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
	Q = *(*int64)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[30])))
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
	O = *(*int64)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[30])))
	A = O
	s = o
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -858993460
	return -3689348814741910324
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	P = *(*int64)(unsafe.Add(a, uint32(l0<<3)+uint32(_consts[31])))
	return P
e:
	K = 1
	x = 1
	L = int64(uint64(i)>>31)&K | j<<(uint(K)%64)
	y = w<<(uint(x)%32) | x
	goto f
}
func Fn1795(m *base.Module, l0 int32) {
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
	Fn1723(m, e)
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
	Fn1718(m, k, 16779097, 0)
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
func Fn1813(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1723(m, b)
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
	aj = Fn1719(m, b, d, 0)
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
func Fn1817(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, H, I, J, K, L, i, N, O, P, Q, f, g, q, r, R int32
	var S, T, U, V, W, X, s, Y, t, u, c, Z, aa, v, w, x int32
	var ab, y, j, z, A, ac, ad, b, l, n, ae, B, C, af, ag, o int32
	var ah, ai, D, aj, p, ak, E, al, F, G, d, am, an, ao, ap, aq int32
	var ar, as, k, at, au, av int32
	h = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	f = l0
	g = l1
	q = h
	r = h
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	s = h
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	u = h
	c = r
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	b = f
	l = g
	n = q
i:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(s == B) != 0 {
		goto j
	}
	o = c
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	G = o
m:
	d = G
a:
	am = m.G1
	if am == 0 {
		goto n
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
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = N
	g = O
	q = Q
	r = P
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
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	m.StepsLeft = e
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	s = X
	goto e
f:
	t = 0
	u = base.B2i32(g < t)
	c = t
	goto g
h:
	if u != 0 {
		d = c
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+153)))
	if aa&3 != 0 {
		d = c
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	if uint32(v) <= uint32(g) {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if w == 0 {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	y = 40
	j = w + v*y + g*y
	z = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	A = 514
	if z&A != A {
		goto p
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	if ac == 1 {
		ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
		m.StepsLeft = e
		return ad
	}
p:
	if z&1 != 0 {
		d = c
		goto a
	}
	b = x
	l = j
	n = ab
	goto i
j:
	C = 1
	m.StepsLeft = e - 1
	af = Fn1670(m, l, C)
	a = m.M
	e = m.StepsLeft
	ag = m.G1
	if ag == C {
		goto o
	}
	o = af
	goto k
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if uint32(ai) <= uint32(n) {
		d = o
		goto a
	}
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aj != 0 {
		d = D
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(p)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+328))
	E = ak - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = E
	if E != 0 {
		goto q
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	F = al
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(F)
	G = D
	goto m
q:
	F = p
	goto r
n:
	m.StepsLeft = e
	return d
}
func Fn1854(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1855(m, k, c, d)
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
	Fn1841(m, h, e, d, c)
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
func Fn1928(m *base.Module, l0 int32, l1 int32) int32 {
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
		ag = *(*int32)(unsafe.Add(a, _consts[33]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(ag + z)
		ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
		ai = *(*int32)(unsafe.Add(a, _consts[34]))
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
	an = *(*int32)(unsafe.Add(a, _consts[35]))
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
func Fn2073(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var c, k, u int64
	var F, f, g, l, h, G, n, o, H, I, v, w, e, p, i, x int32
	var J, y, z, K, L, N, A, j, B, C, q, r, D, O, s, E int32
	var t, d, P, Q, R, S, T, U, V, W int32
	c = l1
	if !(uint64(c) <= 72057594037927935) {
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
		t = base.I32_wrap_i64(c)
		d = 128
		P = int32(uint32(t)>>8) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(P)
		Q = int32(uint32(t)>>15) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(Q)
		R = int32(uint32(t)>>22) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(R)
		S = base.I32_wrap_i64(int64(uint64(c)>>29)) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(S)
		T = base.I32_wrap_i64(int64(uint64(c)>>36)) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(T)
		U = base.I32_wrap_i64(int64(uint64(c)>>43)) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(U)
		V = base.I32_wrap_i64(int64(uint64(c)>>50)) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(V)
		W = base.I32_wrap_i64(int64(uint64(c)>>57)) | d
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(W)
		m.StepsLeft = b
		return 9
	}
	F = m.G0
	f = F - 16
	k = c
	g = 1
	l = f + 3
	h = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = base.I32_wrap_i64(k) | 128
	*(*uint8)(unsafe.Add(a, uint32(h+(f+6)))) = uint8(G)
	n = 1
	o = h + n
	u = int64(uint64(k) >> 7)
	if u != 0 {
		k = u
		g = g + n
		l = l + n
		h = o
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	I = H & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(I)
	v = g & 3
	w = 0
	if 4 <= uint32(g) {
		goto b
	}
	B = h
	C = w
c:
	q = l0 + C
	r = f + 6 + B
	D = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(O)
	s = 1
	E = D - s
	if E != 0 {
		q = q + s
		r = r - s
		D = E
		goto d
	}
e:
	m.StepsLeft = b
	return o
b:
	e = l
	p = w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = l0 + p
	x = 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+x))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(J)
	y = 1
	z = 2
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(N)
	A = 4
	j = p + A
	if g&-4 != j {
		e = e - A
		p = j
		goto f
	}
	if v == 0 {
		goto e
	}
	B = j ^ -1 + o
	C = j
	goto c
}
func Fn2196(m *base.Module, l0 int32, l1 int32) {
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
	aB = Fn2202(m, b, c, w)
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
func Fn2218(m *base.Module, l0 int32, l1 int32) int32 {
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[36]))))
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
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[37]))))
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
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[37]))))
	if aW&8 == W {
		h = W
		i = 0
		goto b
	}
	X = 1
	Y = (int32(uint32(base.I32_extend8_s(x<<(uint(X)%32)))>>7)&9 + x) & 15
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[37]))))
	if aX&8 == 0 {
		h = Y
		i = X
		goto b
	}
	Z = 4
	aa = (int32(uint32(base.I32_extend8_s(C<<1))>>7)&9+C)&15 | Y<<(uint(Z)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g+Z))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[37]))))
	if aY&8 == 0 {
		goto I
	}
	ab = (int32(uint32(base.I32_extend8_s(D<<1))>>7)&9+D)&15 | aa<<4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[37]))))
	if aZ&8 == 0 {
		h = ab
		i = 3
		goto b
	}
	ac = 4
	ad = (int32(uint32(base.I32_extend8_s(E<<1))>>7)&9+E)&15 | ab<<(uint(ac)%32)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[37]))))
	if a0&8 == 0 {
		h = ad
		i = ac
		goto b
	}
	ae = 7
	af = (int32(uint32(base.I32_extend8_s(F<<1))>>(uint(ae)%32))&9+F)&15 | ad<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g+ae))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[37]))))
	if a1&8 == 0 {
		goto J
	}
	ag = (int32(uint32(base.I32_extend8_s(G<<1))>>7)&9+G)&15 | af<<4
	aC = 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+aC))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[37]))))
	if a2&aC == 0 {
		h = ag
		i = 6
		goto b
	}
	ah = 7
	ai = 9
	aj = (int32(uint32(base.I32_extend8_s(H<<1))>>(uint(ah)%32))&ai+H)&15 | ag<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+ai))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[37]))))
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
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[37]))))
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
func Fn2346(m *base.Module, l0 int32, l1 int32) {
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
func Fn2515(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aU = Fn2516(m, c, j, W)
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
	bo = Fn2516(m, e, o, ak)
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
	Fn2515(m, q, G, h)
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
func Fn2648(m *base.Module, l0 int32) {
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
	Fn1723(m, b)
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
	a5 = Fn1719(m, b, d, 0)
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
	Fn1723(m, g)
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
func Fn2695(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1723(m, c)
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
	bv = Fn1719(m, c, f, 0)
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
	Fn1780(m, l)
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
	bZ = Fn1790(m, y)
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
	Fn1723(m, n)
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
	Fn1718(m, R, 16779097, 0)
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
func Fn2711(m *base.Module, l0 int32) {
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
func Fn2796(m *base.Module, l0 int32) int32 {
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
	Fn2797(m, c)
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
	aa = *(*int32)(unsafe.Add(a, _consts[38]))
	g = base.B2i32(aa == 0)
	h = x
	goto n
o:
	if g != 0 {
		B = g
		C = h
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, _consts[40]))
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
	ah = 18705640
	ai = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = ai - n
	aj = 18705676
	ak = *(*int32)(unsafe.Add(a, _consts[42]))
	z = ak - 1
	*(*int32)(unsafe.Add(a, _consts[42])) = z
	A = z
	goto t
v:
	am = *(*int32)(unsafe.Add(a, _consts[39]))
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
func Fn2985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
func Fn3033(m *base.Module) int32 {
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
	bp = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	am = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bQ = Fn4429(m, o, g, w, ap, x, N)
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
	Fn4430(m, c)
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
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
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
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	cA = Fn4429(m, G, D, E, aM, F, V)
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
	Fn4430(m, d)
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
	cV = Fn4506(m, 0, 4)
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
func Fn3273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, O, P, Q, R, S, e, T, U, V, W, f, q, y, z, X int32
	var Y, Z, aa, ab, ac, ad, j, ae, af, A, r, g, h, ag, k, s int32
	var B, C, D, E, t, ah, F, ai, aj, l, ak, al, G, am, u, an int32
	var ao, ap, H, n, aq, v, w, ar, as, at, au, av, aw, i, ax, ay int32
	var az int32
	var aA, I, J, c, K, o, aB, x float64
	var d, L, N int64
	p = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	f = l0
	q = l1
	y = p
	z = p
	I = float64(0)
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	j = p
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	r = q
	g = y
	h = z
	c = I
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	t = r
	x = c
k:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(j == F) != 0 {
		goto l
	}
	l = t
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	u = l
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(j == 2) != 0 {
		goto p
	}
	H = g
q:
	n = H
a:
	aq = m.G1
	if aq == 0 {
		goto r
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
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*float64)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = T
	q = W
	y = V
	z = U
	I = aA
	goto e
b:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = w
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = g
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 24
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
	j = ad
	goto g
h:
	af = m.G0
	A = af - 16
	m.G0 = A
	J = *(*float64)(unsafe.Add(a, uint32(q+12)))
	r = base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(J)&9223372036854775807))
	g = 0
	h = A
	c = J
	goto i
j:
	if r != 0 {
		n = g
		goto a
	}
	k = h + 8
	d = base.I64_reinterpret_f64(c)
	s = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	B = s - 1023
	if 1075 <= uint32(s) {
		goto s
	}
	if uint32(s) <= 1022 {
		goto t
	}
	L = base.I64_extend_i32_u(B)
	if d<<(uint(L)%64)&4503599627370495 == 0 {
		goto u
	}
	N = int64(-4503599627370496) >> (uint(L) % 64) & d
	*(*int64)(unsafe.Add(a, uint32(k))) = N
	K = base.F64_sub(c, base.F64_reinterpret_i64(N))
v:
	o = K
c:
	if base.F64_ne(o, float64(0)) != 0 {
		n = g
		goto a
	}
	C = 0
	D = base.B2i32(f&1 == C)
	if D == C {
		goto w
	}
	aB = *(*float64)(unsafe.Add(a, uint32(h)+8))
	t = D
	x = aB
	goto k
s:
	*(*float64)(unsafe.Add(a, uint32(k))) = c
	if base.B2i32(B == 1024)&base.B2i32(d&4503599627370495 != 0) != 0 {
		K = c
		goto v
	}
	o = base.F64_reinterpret_i64(d & int64(-9223372036854775807-1))
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(k))) = d & int64(-9223372036854775807-1)
	o = c
	goto c
u:
	*(*float64)(unsafe.Add(a, uint32(k))) = c
	o = base.F64_reinterpret_i64(d & int64(-9223372036854775807-1))
	goto c
w:
	if base.F64_eq(base.F64_convert_i32_s(f>>1), c) != 0 {
		goto x
	}
	E = 0
y:
	n = E
	goto a
x:
	E = 6
	goto y
l:
	m.StepsLeft = b - 1
	ai = Fn3268(m, x)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		v = t
		w = 0
		goto b
	}
	l = ai
	goto m
n:
	m.StepsLeft = b - 1
	al = Fn3236(m, l)
	a = m.M
	b = m.StepsLeft
	G = 1
	am = m.G1
	if am == G {
		v = l
		w = G
		goto b
	}
	u = al
	goto o
p:
	m.StepsLeft = b - 1
	ao = Fn3274(m, f, u)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = u
		w = 2
		goto b
	}
	H = ao
	goto q
r:
	m.G0 = h + 16
	m.StepsLeft = b
	return n
}
func Fn3348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bt = Fn7444(m, s, t, ak)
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
	bz = Fn7444(m, J, K, L)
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
	Fn4584(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
T:
	bP = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	Fn7940(m, bP)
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
	bS = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[44])))
	N = bS
	goto W
w:
	m.StepsLeft = b - 1
	Fn3982(m, 16815463, i)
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
	ci = Fn7444(m, z, A, az)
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
	co = Fn7444(m, S, T, U)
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
	Fn7940(m, cT)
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
	Fn4931(m, Z)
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
	Fn4584(m, c0)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4584(m, e)
	a = m.M
	b = m.StepsLeft
	goto aA
D:
	m.G0 = i + 16
	m.StepsLeft = b
	return 0
}
func Fn3489(m *base.Module, l0 int32) int32 {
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
	bB = Fn4694(m, o, 2589)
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
	bS = Fn5870(m, g)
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
	cc = Fn4694(m, q, 2589)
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
	ct = Fn5870(m, h)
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
	ac = *(*int64)(unsafe.Add(a, _consts[45]))
	aa = c + 16
	ad = *(*int64)(unsafe.Add(a, _consts[46]))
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
func Fn3599(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, by, bz, bA, bB, bC, X, bD, bE, bF, aD, Y, g, bG, bH, bI int32
	var bJ, bK, bL, bM, h, bN, bO, aE, d, bP, aF, f, bQ, bR, bS, bT int32
	var bU, i, bV, bW, bX, bY, bZ, aG, aH, aI, Z, q, b0, b1, b2, b3 int32
	var b4, b5, b6, r, b7, b8, aJ, b9, ca, j, s, t, cb, aK, cc, aL int32
	var cd, ce, aa, cf, u, cg, aM, v, ch, ci, aN, cj, k, ck, aO, aP int32
	var ab, ac, cl, cm, cn, aQ, co, aR, cp, ad, ae, af, ag, cq, cr, cs int32
	var ct, cu, cv, l, cw, cx, cy, aS, cz, ah, cA, cB, w, cC, x, cD int32
	var n, cE, cF, cG, cH, cI, y, cJ, cK, cL, cM, z, aT, aU, aV, cN int32
	var cO, cP, cQ, cR, cS, cT, aW, cU, cV, ai, aX, aY, aZ, a0, a1, cW int32
	var A, cX, a2, B, a3, C, cY, a4, cZ, a5, a6, a7, a8, a9, c0, aj int32
	var ak, c1, ba, c2, c3, c4, c5, c6, c7, c8, c9, D, da, db, dc, bb int32
	var dd, bc, de, df, dg, E, dh, F, di, dj, dk, dl, dm, G, dn, do int32
	var dp, dq, c, bd, al, o, dr, ds, dt, du, dv, dw, dx, H, dy, I int32
	var dz, dA, be, J, K, dB, bf, dC, dD, e, dE, L, dF, dG, bg, N int32
	var O, dH, dI, bh, dJ, bi, dK, dL, bj, bk, bl, bm, bn, dM, bo, bp int32
	var bq, br, dN, dO, am, dP, dQ, dR, an, ao, ap, aq, ar, dS, dT, dU int32
	var dV, dW, dX, P, dY, dZ, d0, bs, d1, as, d2, d3, at, au, d4, bt int32
	var d5, d6, d7, d8, d9, Q, ea, eb, ec, ed, av, aw, ax, bu, ee, ef int32
	var eg, eh, ei, ej, ek, bv, el, em, p, ay, az, en, bw, aA, eo, ep int32
	var eq, er, es, et, eu, ev, ew, R, ex, ey, ez, eA, eB, eC, S, eD int32
	var eE, aB, eF, bx, eG, eH, T, U, V, eI, eJ, eK, eL, eM, eN, aC int32
	var eO, eP, eQ int32
	_ = eo
	W = 0
	by = m.G1
	if by == 2 {
		goto l
	}
	aD = l0
	Y = W
	g = W
m:
	bG = m.G1
	if bG == 2 {
		goto n
	}
	h = W
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	d = aD
q:
	bP = m.G1
	aF = 0
	if base.B2i32(bP == aF)|base.B2i32(h == aF) != 0 {
		goto r
	}
	ah = Y
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	w = ah
u:
	cC = m.G1
	if cC == 0 {
		goto v
	}
	x = w
w:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
y:
	bc = x
z:
	de = m.G1
	if de == 0 {
		goto A
	}
	E = bc
B:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	as = E
D:
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	at = as
	au = g
F:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	eB = m.G1
	if eB == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aD = bD
	Y = bF
	g = bE
	goto m
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = V
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = d
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = U
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	m.StepsLeft = b
	return 0
n:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	h = bM
	goto o
p:
	bO = m.G0
	aE = bO - 16
	m.G0 = aE
	d = aE
	goto q
r:
	f = 0
	bQ = m.G1
	if bQ == 2 {
		goto J
	}
	aG = f
	aH = f
	aI = f
	Z = f
	q = f
K:
	b0 = m.G1
	if b0 == 2 {
		goto L
	}
	r = f
M:
	b7 = m.G1
	if b7 == 0 {
		goto N
	}
	j = aG
	s = aH
	t = aI
O:
	cb = m.G1
	if s != 0 {
		goto P
	}
	aK = 1
Q:
	if aK != 0 {
		goto R
	}
	u = j
S:
	cg = m.G1
	if cg == 0 {
		goto T
	}
	v = s
U:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(r == 1) != 0 {
		goto V
	}
	k = u
W:
	ck = m.G1
	if ck == 0 {
		goto X
	}
	ab = v
	ac = q
Y:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(r == 2) != 0 {
		goto Z
	}
	aQ = Z
aa:
	co = m.G1
	if co == 0 {
		goto ab
	}
ac:
	aR = k
ad:
	cp = m.G1
	if cp == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cz = m.G1
	if cz == 1 {
		T = Y
		U = g
		V = 0
		goto a
	}
	ah = aS
	goto s
J:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 20
	bU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = bV
	aH = bW
	aI = bX
	Z = bZ
	q = bY
	goto K
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ag
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Z
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	aS = 0
	goto d
L:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	r = b6
	goto M
N:
	b8 = m.G0
	aJ = b8 - 16
	m.G0 = aJ
	b9 = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	ca = Fn4548(m, 24)
	a = m.M
	b = m.StepsLeft
	j = b9
	s = base.B2i32(ca == 0)
	t = aJ
	goto O
P:
	aK = cb
	goto Q
R:
	cc = m.G1
	aL = 0
	if base.B2i32(cc == aL)|base.B2i32(r == aL) != 0 {
		goto af
	}
	aa = j
ag:
	cf = m.G1
	if cf == 0 {
		aR = aa
		goto ad
	}
	u = aa
	goto S
af:
	m.StepsLeft = b - 1
	cd = Fn4432(m, j, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		ad = j
		ae = s
		af = q
		ag = 0
		goto b
	}
	aa = cd
	goto ag
T:
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aM
	v = aM
	goto U
V:
	m.StepsLeft = b - 1
	ci = Fn4431(m, v, u, 7, 24)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cj = m.G1
	if cj == aN {
		ad = u
		ae = v
		af = q
		ag = aN
		goto b
	}
	k = ci
	goto W
X:
	aO = k + 20
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = k + 12
	*(*int64)(unsafe.Add(a, uint32(aP))) = 0
	ab = aO
	ac = aP
	goto Y
Z:
	m.StepsLeft = b - 1
	cm = Fn4506(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ad = k
		ae = ab
		af = ac
		ag = 2
		goto b
	}
	aQ = cm
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = aQ
	goto ac
ae:
	m.G0 = t + 16
	aS = aR
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	cB = *(*int32)(unsafe.Add(a, _consts[11]))
	w = cB
	goto u
v:
	if w != 0 {
		bc = w
		goto z
	}
	x = d + 4
	goto w
x:
	n = 0
	cE = m.G1
	if cE == 2 {
		goto ah
	}
	z = x
	aT = n
	aU = n
	aV = n
ai:
	cN = m.G1
	if cN == 2 {
		goto aj
	}
	aW = n
ak:
	cU = m.G1
	if cU == 0 {
		goto al
	}
	a2 = n
	B = aT
	a3 = aU
	C = aV
am:
	cY = m.G1
	if cY == 0 {
		goto an
	}
	ak = a3
ao:
	c1 = m.G1
	ba = 0
	if base.B2i32(c1 == ba)|base.B2i32(aW == ba) != 0 {
		goto ap
	}
e:
	c3 = m.G1
	if c3 == 0 {
		goto aq
	}
f:
	bb = 1
	dd = m.G1
	if dd == bb {
		T = x
		U = g
		V = bb
		goto a
	}
	goto y
ah:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 16
	cI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = cJ
	aT = cM
	aU = cK
	aV = cL
	goto ai
ar:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	goto f
aj:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aW = cT
	goto ak
al:
	cV = m.G0
	ai = cV - 16
	m.G0 = ai
	aX = *(*int32)(unsafe.Add(a, _consts[48]))
	aY = *(*int32)(unsafe.Add(a, _consts[11]))
	if aY != 0 {
		A = aY
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aZ
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	if a1 == a0 {
		A = a0
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	A = cW
g:
	cX = *(*int32)(unsafe.Add(a, uint32(aX+44)))
	a2 = base.B2i32(A != cX)
	B = ai
	a3 = A
	C = aX
	goto am
an:
	if a2 == 0 {
		goto as
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a6 != 0 {
		aj = a6
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a7
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(a7+28)))
	if a9 == a8 {
		aj = a8
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	aj = c0
h:
	ak = aj
	goto ao
as:
	a4 = C + 48
	cZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	goto e
ap:
	m.StepsLeft = b - 1
	Fn9054(m, ak, C, z)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto ar
	}
	goto e
aq:
	m.G0 = B + 16
	goto f
A:
	df = *(*int32)(unsafe.Add(a, _consts[47]))
	dg = *(*int32)(unsafe.Add(a, uint32(df+12)))
	E = dg
	goto B
C:
	F = 0
	di = m.G1
	if di == 2 {
		goto at
	}
	c = E
	bd = F
	al = F
	o = F
au:
	dr = m.G1
	if dr == 2 {
		goto av
	}
	H = F
aw:
	dy = m.G1
	if dy != 0 {
		goto ax
	}
	I = base.B2i32(c < 0)
ay:
	dz = m.G1
	if dz == 0 {
		goto az
	}
	J = I
	K = al
aA:
	dB = m.G1
	bf = 0
	if base.B2i32(dB == bf)|base.B2i32(H == bf) != 0 {
		goto aB
	}
	e = J
aC:
	dE = m.G1
	if dE == 0 {
		goto aD
	}
	L = K
aE:
	dF = m.G1
	if dF == 0 {
		goto aF
	}
	N = L
	O = o
aG:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(H == 1) != 0 {
		goto aH
	}
	bi = c
aI:
	dK = m.G1
	if dK == 0 {
		goto aJ
	}
	bk = bi
aK:
	bl = bk
	bm = N
	bn = O
aL:
	dM = m.G1
	if dM == 0 {
		goto aM
	}
	bo = bl
	bp = e
	bq = bm
	br = bn
aN:
	dN = m.G1
	if dN == 0 {
		goto aO
	}
	am = bo
aP:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(H == 2) != 0 {
		goto aQ
	}
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d1 = m.G1
	if d1 == 1 {
		T = E
		U = g
		V = 2
		goto a
	}
	as = bs
	goto D
at:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(G)))
	do = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = dn
	bd = dq
	al = do
	o = dp
	goto au
c:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ar
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aq
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bs = 0
	goto i
av:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	H = dx
	goto aw
ax:
	I = bd
	goto ay
az:
	if I != 0 {
		bo = c
		bp = I
		bq = al
		br = o
		goto aN
	}
	dA = *(*int32)(unsafe.Add(a, _consts[5]))
	if 4 < uint32(c) {
		goto j
	}
	if uint32(c) <= 2 {
		goto j
	}
	be = c<<3 + 20
aT:
	J = dA
	K = be
	goto aA
j:
	be = 40
	goto aT
aB:
	m.StepsLeft = b - 1
	dC = Fn4432(m, J, 8, K)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		an = c
		ao = J
		ap = K
		aq = o
		ar = 0
		goto c
	}
	e = dC
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	L = base.B2i32(uint32(c) < 5)
	goto aE
aF:
	if L != 0 {
		bl = c
		bm = L
		bn = o
		goto aL
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	if dG&16777216 != 0 {
		goto aU
	}
	bg = 17962144
aV:
	N = e + 16
	O = bg
	goto aG
aU:
	bg = 17962032
	goto aV
aH:
	m.StepsLeft = b - 1
	dI = Fn7419(m, N, O, c)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dJ = m.G1
	if dJ == bh {
		an = c
		ao = e
		ap = N
		aq = O
		ar = bh
		goto c
	}
	bi = dI
	goto aI
aJ:
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = dL | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	bk = bj
	goto aK
aM:
	bs = e
	goto i
aO:
	dO = *(*int32)(unsafe.Add(a, _consts[25]))
	am = dO
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3962(m, am, 16964819, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		an = am
		ao = bp
		ap = bq
		aq = br
		ar = 2
		goto c
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as
	d3 = *(*int32)(unsafe.Add(a, _consts[47]))
	at = d3
	au = d + 8
	goto F
G:
	bt = 0
	d5 = m.G1
	if d5 == 2 {
		goto aW
	}
	av = at
	aw = 1896
	ax = au
	bu = bt
aX:
	ee = m.G1
	if ee == 2 {
		goto aY
	}
	bv = bt
aZ:
	el = m.G1
	if el == 0 {
		goto a0
	}
	ay = aw
	az = bu
a1:
	en = m.G1
	bw = 0
	if base.B2i32(en == bw)|base.B2i32(bv == bw) != 0 {
		goto a2
	}
a3:
	eq = m.G1
	if eq == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eA = m.G1
	if eA == 1 {
		T = at
		U = au
		V = 3
		goto a
	}
	goto H
aW:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(Q)))
	eb = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	av = ea
	aw = eb
	ax = ec
	bu = ed
	goto aX
a5:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = aA
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(R))) = av
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = az
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 16
	goto k
aY:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bv = ek
	goto aZ
a0:
	em = m.G0
	p = em - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aw
	ay = p + 8
	az = p
	goto a1
a2:
	aA = 0
	m.StepsLeft = b - 1
	eo = Fn7448(m, av, 4135, aA, ay, aA)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto a5
	}
	goto a3
a4:
	m.G0 = az + 16
	goto k
I:
	eC = *(*int32)(unsafe.Add(a, _consts[11]))
	if eC == 0 {
		goto a6
	}
a7:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return eH
a6:
	S = *(*int32)(unsafe.Add(a, _consts[48]))
	eD = *(*int32)(unsafe.Add(a, uint32(S+184)))
	eE = *(*int32)(unsafe.Add(a, uint32(S+44)))
	if eD == eE {
	}
	aB = S + 48
	eF = *(*int32)(unsafe.Add(a, uint32(aB)))
	bx = eF - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bx
	*(*int32)(unsafe.Add(a, uint32(d+4))) = bx
	eG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eG == 0 {
		goto a8
	}
a9:
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(S+44))) = 0
	goto a9
}
func Fn3613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aD, aE, aF, aG, aH, g, aI, aJ, aK, aL, aM, e, d, q, U int32
	var V, aN, aO, aP, aQ, aR, aS, aT, h, aU, aV, i, W, aW, aX, X int32
	var r, B, Y, Z, aY, j, C, aa, D, E, aZ, ab, a0, ac, ad, F int32
	var G, k, l, ae, af, ag, ah, H, I, ai, aj, s, a1, ak, J, a2 int32
	var a3, a4, a5, a6, K, a7, a8, a9, t, al, am, ba, bb, bc, bd, be int32
	var bf, bg, L, bh, bi, c, N, bj, bk, u, f, O, bl, an, bm, bn int32
	var P, bo, v, Q, bp, bq, ao, br, ap, bs, aq, ar, as, bt, bu, bv int32
	var bw, bx, by, R, bz, bA, bB, at, bC, w, bD, au, bE, x, bF, av int32
	var bG, bH, bI, bJ, bK, aw, bL, bM, n, ax, bN, bO, bP, bQ, bR, bS int32
	var bT, ay, bU, bV, S, bW, az, bX, bY, aA, bZ, b0, b1, b2, b3, b4 int32
	var b5, aB, b6, b7, b8, aC, b9, T, ca, cb, cc, cd, y, z, A, ce int32
	var cf, cg, ch, ci, cj, o, ck, cl, cm int32
	_ = cb
	p = 0
	aD = m.G1
	if aD == 2 {
		goto g
	}
	e = l0
	d = l1
	q = l2
	U = p
	V = p
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	h = p
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	C = q
	aa = p
	D = U
	E = V
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	s = C
n:
	a1 = m.G1
	ak = 0
	if base.B2i32(a1 == ak)|base.B2i32(h == ak) != 0 {
		goto o
	}
	w = s
p:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	x = w
s:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	T = e
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
a:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = aI
	d = aJ
	q = aK
	U = aM
	V = aL
	goto h
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = A
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = b
	return 0
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	h = aT
	goto j
k:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	i = *(*int32)(unsafe.Add(a, uint32(q+4)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W&8192 != 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aX = *(*int32)(unsafe.Add(a, uint32(i+12)))
	X = aW
	r = aX
y:
	B = 2
	if r == 0 {
		j = B
		goto c
	}
	if d < 0 {
		goto z
	}
	if r <= d {
		j = B
		goto c
	}
	Z = d
A:
	aY = *(*int32)(unsafe.Add(a, uint32(X+Z<<2)))
	j = aY
c:
	C = j
	aa = base.B2i32(j != 2)
	D = i
	E = aV
	goto l
x:
	X = i + 12
	r = int32(uint32(W)>>15) & 127
	goto y
z:
	Y = r + d
	if 0 <= Y {
		Z = Y
		goto A
	}
	j = B
	goto c
m:
	if aa != 0 {
		x = C
		goto s
	}
	if d < 0 {
		goto a
	}
	ab = d & 16777215
	a0 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a0 <= ab {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<4)+uint32(_consts[50])))
	if ac == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	F = e
	G = ad
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if l != 0 {
		goto C
	}
	ae = 0
D:
	if ae == 0 {
		goto E
	}
	ah = 1
	if uint32((k-65)&255) < 26 {
		goto F
	}
	H = k
G:
	if uint32((l-65)&255) < 26 {
		goto H
	}
	I = l
I:
	if H == I&255 {
		F = F + ah
		G = G + ah
		goto B
	}
	if base.I32_extend8_s(I) < base.I32_extend8_s(H) {
		goto J
	}
	ai = -1
K:
	aj = ai
L:
	if aj == 0 {
		goto a
	}
	s = ad
	goto n
C:
	ae = k
	goto D
E:
	if l&255 != 0 {
		goto M
	}
	af = 0
N:
	if k != 0 {
		goto O
	}
	ag = af
P:
	aj = ag
	goto L
M:
	af = -1
	goto N
O:
	ag = 1
	goto P
F:
	H = k | 32
	goto G
H:
	I = l | 32
	goto I
J:
	ai = 1
	goto K
o:
	J = 0
	a2 = m.G1
	if a2 == 2 {
		goto Q
	}
	t = s
	al = J
	am = J
R:
	ba = m.G1
	if ba == 2 {
		goto S
	}
	L = J
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
	u = t
	f = al
	O = am
V:
	bl = m.G1
	an = 0
	if base.B2i32(bl == an)|base.B2i32(L == an) != 0 {
		goto W
	}
	P = u
X:
	bo = m.G1
	if bo == 0 {
		goto Y
	}
	v = P
	Q = O
Z:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(L == 1) != 0 {
		goto aa
	}
	ap = v
ab:
	bs = m.G1
	if bs == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G1
	if bC == 1 {
		y = e
		z = s
		A = 0
		goto b
	}
	w = at
	goto p
Q:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	t = a7
	al = a9
	am = a8
	goto R
e:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = as
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ar
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	at = 0
	goto d
S:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	L = bg
	goto T
U:
	bi = m.G0
	c = bi - 32
	m.G0 = c
	m.StepsLeft = b - 1
	N = Fn9825(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	bj = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bk)
	u = c + 4
	f = c
	O = N
	goto V
W:
	m.StepsLeft = b - 1
	bm = Fn7498(m, u)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		aq = u
		ar = O
		as = 0
		goto e
	}
	P = bm
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	v = f + 4
	Q = f + 30
	goto Z
aa:
	m.StepsLeft = b - 1
	bq = Fn7482(m, 18732848, v, Q)
	a = m.M
	b = m.StepsLeft
	ao = 1
	br = m.G1
	if br == ao {
		aq = v
		ar = Q
		as = ao
		goto e
	}
	ap = bq
	goto ab
ac:
	m.G0 = f + 32
	at = ap
	goto d
q:
	m.StepsLeft = b - 1
	Fn3044(m, D, d, w)
	a = m.M
	b = m.StepsLeft
	au = 1
	bE = m.G1
	if bE == au {
		y = e
		z = w
		A = au
		goto b
	}
	goto r
t:
	av = 0
	bG = m.G1
	if bG == 2 {
		goto ad
	}
	n = e
	ax = av
ae:
	bN = m.G1
	if bN == 2 {
		goto af
	}
	ay = av
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	S = ax
ai:
	bW = m.G1
	az = 0
	if base.B2i32(bW == az)|base.B2i32(ay == az) != 0 {
		goto aj
	}
	aA = n
ak:
	bZ = m.G1
	if bZ == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b9 = m.G1
	if b9 == 1 {
		y = e
		z = x
		A = 2
		goto b
	}
	T = aC
	goto u
ad:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 8
	bK = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	bM = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	n = bL
	ax = bM
	goto ae
am:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = n
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = S
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	aC = 0
	goto f
af:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ay = bT
	goto ag
ah:
	m.StepsLeft = b - 1
	bV = Fn9825(m, n)
	a = m.M
	b = m.StepsLeft
	S = bV
	goto ai
aj:
	m.StepsLeft = b - 1
	bX = Fn7648(m, n, S)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto am
	}
	aA = bX
	goto ak
al:
	aC = aA
	goto f
v:
	m.StepsLeft = b - 1
	cb = Fn4744(m, E, T, x)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		y = T
		z = x
		A = 3
		goto b
	}
	goto a
w:
	m.StepsLeft = b
	return 0
}
func Fn3631(m *base.Module, l0 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aN
	bU = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	m.StepsLeft = b - 1
	bV = Fn8557(m, bU)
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
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aO
	bY = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	aP = Fn8574(m, bY)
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
	b1 = Fn7914(m, E)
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
	af = 1953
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
	cm = Fn4113(m)
	a = m.M
	b = m.StepsLeft
	ag = cm
	goto Q
R:
	m.StepsLeft = b - 1
	co = Fn3812(m, H, ac, ad, ae, af, ag)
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
	cW = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	cX = Fn4548(m, 24)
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
	c0 = Fn4432(m, r, 8199, 24)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a5
	P = a5
	goto ag
ah:
	m.StepsLeft = b - 1
	c5 = Fn4431(m, P, O, 7, 24)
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
	c9 = Fn4506(m, 0, 4)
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
	do = Fn6396(m)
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
	at = 1963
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
	dP = Fn6382(m, at, au, bj, -1)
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
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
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
	dU = Fn8753(m, 4720, ax, x, ay)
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
	U = 1964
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
	ev = Fn6382(m, U, aC, bw, -1)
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
	bx = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bx
	aI = y + 8
	aJ = bx
	goto aY
aZ:
	m.StepsLeft = b - 1
	ez = Fn8753(m, 4720, aI, aH, aJ)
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
func Fn3679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a3 = 2023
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
	bP = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	bQ = Fn4548(m, 24)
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
	bT = Fn4432(m, o, 8199, 24)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aJ
	D = aJ
	goto R
S:
	m.StepsLeft = b - 1
	bY = Fn4431(m, D, C, 7, 24)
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
	b2 = Fn4506(m, 0, 4)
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
	cy = Fn4432(m, aS, 20506, 16)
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
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aW
	cO = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	m.StepsLeft = b - 1
	cP = Fn8557(m, cO)
	a = m.M
	b = m.StepsLeft
	m.G0 = am + aV
	H = base.B2i32(base.B2i32(cP != 0) == 0)
	goto t
u:
	if H == 0 {
		ar = H
		N = 2021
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
	dc = Fn8587(m, s, ao, a1)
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
	N = 2022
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
	dR = Fn6382(m, Q, au, a7, -1)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = a8
	aA = v + 8
	aB = a8
	goto aJ
aK:
	m.StepsLeft = b - 1
	dV = Fn8753(m, 4720, aA, az, aB)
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
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b9 = *(*int32)(unsafe.Add(a, _consts[26]))
	D = b9
	goto U
V:
	m.StepsLeft = b - 1
	cb = Fn3032(m, D, f)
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
	Fn3036(m, d, 0, f, C, d)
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
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8583(m, 16845135, 2, a0)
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
	cV = Fn8745(m, af, J, K, al, am, am, am, K)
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
	dc = Fn8746(m, r)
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
	au = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8583(m, 16845135, 2, bl)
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
	dG = Fn8745(m, av, Q, aq, ar, R, R, R, R)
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
	Fn3754(m, T, aC)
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
	Fn8823(m)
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
func Fn3688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b1 = *(*int32)(unsafe.Add(a, _consts[26]))
	D = b1
	goto T
U:
	m.StepsLeft = b - 1
	b3 = Fn3032(m, D, f)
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
	Fn3036(m, d, 0, f, C, d)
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
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8583(m, 16845135, 2, aX)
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
	cN = Fn8745(m, ae, J, K, ak, al, al, al, K)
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
	c4 = Fn8746(m, r)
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
	at = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8583(m, 16845135, 2, bi)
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
	dy = Fn8745(m, au, Q, ap, aq, R, R, R, R)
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
	dO = Fn3046(m, U, S)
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
func Fn3690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b1 = *(*int32)(unsafe.Add(a, _consts[26]))
	D = b1
	goto T
U:
	m.StepsLeft = b - 1
	b3 = Fn3032(m, D, f)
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
	Fn3036(m, d, 0, f, C, d)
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
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8583(m, 16845135, 2, aX)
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
	cN = Fn8745(m, ae, J, K, ak, al, al, al, K)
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
	c4 = Fn8746(m, r)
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
	at = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8583(m, 16845135, 2, bi)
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
	dy = Fn8745(m, au, Q, ap, aq, R, R, R, R)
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
	dO = Fn3046(m, U, S)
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
func Fn3695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b2 = *(*int32)(unsafe.Add(a, _consts[26]))
	E = b2
	goto R
S:
	m.StepsLeft = b - 1
	b4 = Fn3032(m, E, g)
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
	Fn3036(m, d, 0, g, D, d)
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
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8583(m, 16845135, 2, aZ)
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
	cO = Fn8745(m, af, K, L, al, am, am, am, L)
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
	c5 = Fn8746(m, s)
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
	au = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8583(m, 16845135, 2, bk)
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
	dz = Fn8745(m, av, R, aq, ar, S, S, S, S)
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
	dP = Fn3046(m, aC, T)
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
func Fn3751(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bd, be, bf, bg, bh, N, bi, bj, bk, e, aq, ar, bl, bm, bn int32
	var bo, bp, bq, br, n, bs, as, bt, bu, o, h, at, bv, au, bw, av int32
	var O, bx, by, bz, bA, bB, P, bC, bD, bE, p, aw, ax, bF, bG, bH int32
	var bI, bJ, bK, bL, u, bM, bN, ay, v, i, bO, az, aA, aB, aC, aD int32
	var Q, w, bP, aE, bQ, bR, R, bS, c, aF, bT, x, bU, aG, aH, aI int32
	var S, bV, bW, aJ, bX, T, bY, f, y, bZ, U, b0, b1, b2, aK, z int32
	var b3, V, W, X, b4, b5, b6, b7, b8, b9, Y, ca, cb, cc, aL, cd int32
	var j, ce, Z, cf, aa, ab, q, cg, aM, ch, ci, cj, ck, cl, aN, cm int32
	var cn, A, aO, co, cp, cq, cr, cs, ct, cu, aP, cv, cw, B, cx, aQ int32
	var ac, cy, cz, k, cA, aR, cB, aS, cC, cD, cE, cF, cG, cH, aT, cI int32
	var cJ, cK, aU, aV, cL, C, cM, ad, cN, cO, cP, cQ, cR, ae, cS, cT int32
	var cU, r, aW, aX, cV, cW, cX, cY, cZ, c0, c1, D, c2, c3, aY, E int32
	var l, c4, aZ, a0, a1, a2, a3, af, F, c5, a4, c6, c7, ag, c8, d int32
	var a5, c9, G, da, a6, a7, a8, ah, db, dc, a9, dd, ai, de, g, H int32
	var df, aj, dg, dh, di, ba, I, dj, ak, al, am, dk, dl, dm, dn, do int32
	var dp, an, dq, dr, ds, bb, dt, s, du, ao, bc, dv, dw, dx, dy, J int32
	var K, L, dz, dA, dB, dC, dD, dE, ap, dF, dG, dH int32
	t = 0
	bd = m.G1
	if bd == 2 {
		goto m
	}
	e = l0
	aq = t
	ar = t
n:
	bl = m.G1
	if bl == 2 {
		goto o
	}
	n = t
p:
	bs = m.G1
	if bs != 0 {
		goto q
	}
	as = e + 12
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	o = bt
	h = as
	at = base.B2i32(bu&4 == 0)
r:
	bv = m.G1
	au = 0
	if at&base.B2i32(bv == au) == au {
		goto s
	}
	Z = o
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	ab = Z
	q = h
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	C = ab
x:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	s = C
z:
	du = m.G1
	if du == 0 {
		goto A
	}
B:
	ao = s
	bc = q
C:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
a:
	dx = m.G1
	if dx == 0 {
		goto E
	}
i:
	m.StepsLeft = b
	return
m:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	bj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e = bi
	aq = bj
	ar = bk
	goto n
b:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = L
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = e
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = K
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	m.StepsLeft = b
	return
o:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	n = br
	goto p
q:
	o = aq
	h = ar
	at = t
	goto r
s:
	bw = m.G1
	av = 0
	if base.B2i32(bw == av)|base.B2i32(n == av) != 0 {
		goto F
	}
	j = o
G:
	ce = m.G1
	if ce == 0 {
		goto H
	}
	Z = j
	goto t
F:
	O = 0
	bx = m.G1
	if bx == 2 {
		goto I
	}
	p = o
	aw = O
	ax = O
J:
	bF = m.G1
	if bF == 2 {
		goto K
	}
	u = O
L:
	bM = m.G1
	if bM == 0 {
		goto M
	}
	v = aw
	i = ax
N:
	bO = m.G1
	if bO == 0 {
		goto O
	}
	Q = p
	w = v
P:
	bP = m.G1
	aE = 0
	if base.B2i32(bP == aE)|base.B2i32(u == aE) != 0 {
		goto Q
	}
	R = Q
R:
	bS = m.G1
	if bS == 0 {
		z = R
		goto c
	}
	c = R
	aF = w
S:
	bT = m.G1
	if bT != 0 {
		goto T
	}
	x = base.B2i32(c == 0)
U:
	bU = m.G1
	if bU == 0 {
		goto V
	}
	S = x
W:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(u == 1) != 0 {
		goto X
	}
	T = c
Y:
	bY = m.G1
	if bY == 0 {
		z = T
		goto c
	}
	f = T
	y = S
d:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
	U = y
aa:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(u == 2) != 0 {
		goto ab
	}
	aK = f
ac:
	z = aK
c:
	b3 = m.G1
	if b3 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cd = m.G1
	if cd == 1 {
		J = o
		K = h
		L = 0
		goto b
	}
	j = aL
	goto G
I:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 12
	bB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	bD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	p = bC
	aw = bE
	ax = bD
	goto J
e:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = X
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = i
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	aL = 0
	goto j
K:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	u = bL
	goto L
M:
	bN = m.G0
	ay = bN - 16
	m.G0 = ay
	v = base.B2i32(p&1 == 0)
	i = ay
	goto N
O:
	if v != 0 {
		c = p
		aF = v
		goto S
	}
	az = 1
	aA = p >> (uint(az) % 32)
	aB = aA + az
	aC = base.B2i32(aA == 1073741823)
	if aC != 0 {
		Q = aC
		w = aB
		goto P
	}
	aD = 1
	z = aB<<(uint(aD)%32) | aD
	goto c
Q:
	m.StepsLeft = b - 1
	bQ = Fn3238(m, w)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		V = Q
		W = w
		X = 0
		goto e
	}
	R = bQ
	goto R
T:
	x = aF
	goto U
V:
	if x != 0 {
		f = c
		y = x
		goto d
	}
	aG = c & 2
	if aG != 0 {
		f = c
		y = aG
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = base.B2i32(aH&31 != 10)
	if aH&31 != 10 {
		f = c
		y = aI
		goto d
	}
	S = aI
	goto W
X:
	m.StepsLeft = b - 1
	bW = Fn3278(m, c, 3)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bX = m.G1
	if bX == aJ {
		V = c
		W = S
		X = aJ
		goto e
	}
	T = bW
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 43
	U = i + 8
	goto aa
ab:
	m.StepsLeft = b - 1
	b1 = Fn8099(m, 3261, 3, f, U)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		V = f
		W = U
		X = 2
		goto e
	}
	aK = b1
	goto ac
ad:
	m.G0 = i + 16
	aL = z
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	if j == 0 {
		goto a
	}
	if j&3 == 0 {
		ao = j
		bc = h
		goto C
	}
	goto a
u:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto i
	}
	ab = aa
	q = e + 12
	goto v
w:
	aM = 0
	ch = m.G1
	if ch == 2 {
		goto ae
	}
	A = -1
	aO = aM
af:
	co = m.G1
	if co == 2 {
		goto ag
	}
	aP = aM
ah:
	cv = m.G1
	if cv == 0 {
		goto ai
	}
	B = aO
aj:
	cx = m.G1
	aQ = 0
	if base.B2i32(cx == aQ)|base.B2i32(aP == aQ) != 0 {
		goto ak
	}
	k = B
al:
	cA = m.G1
	if cA == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = 1
	cL = m.G1
	if cL == aV {
		J = ab
		K = q
		L = aV
		goto b
	}
	C = aU
	goto x
ae:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aN)))
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	A = cm
	aO = cn
	goto af
an:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = A
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = B
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	aU = 0
	goto k
ag:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aP = cu
	goto ah
ai:
	cw = *(*int32)(unsafe.Add(a, _consts[29]))
	B = cw
	goto aj
ak:
	ac = 1
	m.StepsLeft = b - 1
	cy = Fn3221(m, B, ac, ac)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == ac {
		goto an
	}
	k = cy
	goto al
am:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if aR&16384 != 0 {
		goto ao
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = A
	aS = 1
ap:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aS
	aU = k
	goto k
ao:
	*(*int32)(unsafe.Add(a, uint32(k))) = aR&-16744449 | 32768
	aS = A
	goto ap
y:
	ad = 0
	cN = m.G1
	if cN == 2 {
		goto aq
	}
	r = C
	aW = ad
	aX = ad
ar:
	cV = m.G1
	if cV == 2 {
		goto as
	}
	D = ad
at:
	c2 = m.G1
	if c2 == 0 {
		goto au
	}
	E = aW
	l = aX
av:
	c4 = m.G1
	if c4 == 0 {
		goto aw
	}
	af = r
	F = E
ax:
	c5 = m.G1
	a4 = 0
	if base.B2i32(c5 == a4)|base.B2i32(D == a4) != 0 {
		goto ay
	}
	ag = af
az:
	c8 = m.G1
	if c8 == 0 {
		I = ag
		goto f
	}
	d = ag
	a5 = F
aA:
	c9 = m.G1
	if c9 != 0 {
		goto aB
	}
	G = base.B2i32(d == 0)
aC:
	da = m.G1
	if da == 0 {
		goto aD
	}
	ah = G
aE:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(D == 1) != 0 {
		goto aF
	}
	ai = d
aG:
	de = m.G1
	if de == 0 {
		I = ai
		goto f
	}
	g = ai
	H = ah
g:
	df = m.G1
	if df == 0 {
		goto aH
	}
	aj = H
aI:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(D == 2) != 0 {
		goto aJ
	}
	ba = g
aK:
	I = ba
f:
	dj = m.G1
	if dj == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dt = m.G1
	if dt == 1 {
		J = C
		K = q
		L = 2
		goto b
	}
	s = bb
	goto z
aq:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	cT = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	r = cS
	aW = cU
	aX = cT
	goto ar
h:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = am
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = l
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bb = 0
	goto l
as:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	D = c1
	goto at
au:
	c3 = m.G0
	aY = c3 - 16
	m.G0 = aY
	E = base.B2i32(r&1 == 0)
	l = aY
	goto av
aw:
	if E != 0 {
		d = r
		a5 = E
		goto aA
	}
	aZ = 1
	a0 = r >> (uint(aZ) % 32)
	a1 = a0 + aZ
	a2 = base.B2i32(a0 == 1073741823)
	if a2 != 0 {
		af = a2
		F = a1
		goto ax
	}
	a3 = 1
	I = a1<<(uint(a3)%32) | a3
	goto f
ay:
	m.StepsLeft = b - 1
	c6 = Fn3238(m, F)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		ak = af
		al = F
		am = 0
		goto h
	}
	ag = c6
	goto az
aB:
	G = a5
	goto aC
aD:
	if G != 0 {
		g = d
		H = G
		goto g
	}
	a6 = d & 2
	if a6 != 0 {
		g = d
		H = a6
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = base.B2i32(a7&31 != 10)
	if a7&31 != 10 {
		g = d
		H = a8
		goto g
	}
	ah = a8
	goto aE
aF:
	m.StepsLeft = b - 1
	dc = Fn3278(m, d, 3)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dd = m.G1
	if dd == a9 {
		ak = d
		al = ah
		am = a9
		goto h
	}
	ai = dc
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 43
	aj = l + 8
	goto aI
aJ:
	m.StepsLeft = b - 1
	dh = Fn8099(m, 3261, 3, g, aj)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		ak = g
		al = aj
		am = 2
		goto h
	}
	ba = dh
	goto aK
aL:
	m.G0 = l + 16
	bb = I
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	if s == 0 {
		goto a
	}
	if s&3 != 0 {
		goto a
	}
	goto B
D:
	m.StepsLeft = b - 1
	Fn4436(m, e, ao)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		J = ao
		K = bc
		L = 3
		goto b
	}
	goto a
E:
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dy | 262144
	goto i
}
func Fn3778(m *base.Module, l0 int32) int32 {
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
	if o == 17959380 {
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
	Fn3988(m, g, 17959380)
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
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[51]))))
	m.StepsLeft = b
	return af << 28 >> 31 & 6
B:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	l = ae
	goto C
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16831011)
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
	ak = *(*int32)(unsafe.Add(a, _consts[52]))
	p = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn3962(m, p, 16830920, 0)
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
func Fn3853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aZ = Fn8666(m, o, D, X)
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
	bd = *(*int32)(unsafe.Add(a, _consts[53]))
	be = m.G0
	ab = 16
	E = be - ab
	m.G0 = E
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ac
	bf = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	m.StepsLeft = b - 1
	bg = Fn8556(m, bf)
	a = m.M
	b = m.StepsLeft
	m.G0 = E + ab
	bh = *(*int32)(unsafe.Add(a, _consts[54]))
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
	q = 17959472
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
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ag
	bC = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+328)))
	J = bE
	K = I
	goto L
M:
	m.StepsLeft = b - 1
	bG = Fn4443(m, J, G, H, q)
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
	bX = Fn3814(m, c, g, h, am, am, 2148, an, i)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn8467(m, s)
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
	ck = Fn8470(m, s, Q, R)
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
func Fn3928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ak, al, am, an, ao, d, ap, aq, ar, as, at, au, N, c, e int32
	var g, O, P, av, aw, ax, ay, az, aA, aB, h, aC, aD, aE, A, aF int32
	var aG, aH, i, B, l, aI, Q, aJ, aK, aL, aM, aN, R, aO, aP, n int32
	var C, aQ, aR, aS, aT, aU, aV, aW, aX, S, aY, aZ, T, a0, a1, a2 int32
	var a3, a4, a5, a6, U, a7, a8, a9, V, ba, j, bb, W, bc, bd, be int32
	var bf, bg, D, bh, bi, bj, o, p, X, bk, bl, bm, bn, bo, bp, bq int32
	var Y, br, q, bs, bt, bu, Z, bv, bw, aa, ab, bx, by, bz, bA, bB int32
	var bC, bD, E, bE, bF, bG, F, ac, bH, r, bI, ad, ae, s, bJ, af int32
	var bK, bL, bM, bN, bO, t, bP, bQ, bR, bS, G, H, I, J, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, ag, ah, b1, b2, k, b3, b4, b5, b6, b7 int32
	var b8, b9, u, ca, cb, cc, ai, cd, K, ce, cf, cg, aj, ch, v, w int32
	var x, y, z, ci, cj, ck, cl, cm, cn, f, co, cp, cq int32
	L = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	N = l0
	c = l1
	e = l2
	g = l3
	O = l4
	P = L
f:
	av = m.G1
	if av == 2 {
		goto g
	}
	h = L
h:
	aC = m.G1
	if aC == 0 {
		goto i
	}
	i = N
	B = O
	l = P
j:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(h == Q) != 0 {
		goto k
	}
	j = l
l:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	r = g
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	s = e
p:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
	K = c
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 3) != 0 {
		goto s
	}
	aj = i
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = ap
	c = au
	e = aq
	g = ar
	O = as
	P = at
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = z
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = b
	return 0
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	h = aB
	goto h
i:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aD&32 != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+20)))
	A = aE
w:
	aF = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aG = *(*int32)(unsafe.Add(a, _consts[56]))
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	i = aH
	B = aF
	l = aG
	goto j
v:
	A = c + 12
	goto w
k:
	aJ = m.G1
	if aJ == 2 {
		goto x
	}
	n = i
	C = l
y:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto z
	}
	S = 0
A:
	if base.B2i32(aQ == 0)|base.B2i32(S == 0) != 0 {
		goto B
	}
	T = n
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		v = c
		w = e
		x = g
		y = l
		z = 0
		goto a
	}
	j = V
	goto l
x:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	aP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n = aO
	C = aP
	goto y
E:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(U))) = n
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = C
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	V = 0
	goto c
z:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	S = aX
	goto A
B:
	m.StepsLeft = b - 1
	aY = Fn8454(m, n, C, 2)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto E
	}
	T = aY
	goto C
D:
	V = T
	goto c
m:
	W = 0
	bc = m.G1
	if bc == 2 {
		goto F
	}
	o = e
	p = g
	X = W
G:
	bk = m.G1
	if bk == 2 {
		goto H
	}
	Y = W
I:
	br = m.G1
	if br != 0 {
		goto J
	}
	q = 2
K:
	bs = m.G1
	if bs == 0 {
		goto L
	}
M:
	bu = m.G1
	Z = 0
	if base.B2i32(bu == Z)|base.B2i32(Y == Z) != 0 {
		goto N
	}
	aa = q
O:
	ab = aa
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = 1
	bH = m.G1
	if bH == ac {
		v = c
		w = e
		x = g
		y = j
		z = ac
		goto a
	}
	r = F
	goto n
F:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 12
	bg = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	bi = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	o = bh
	p = bi
	X = bj
	goto G
R:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = q
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	F = 0
	goto b
H:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	Y = bq
	goto I
J:
	q = X
	goto K
L:
	switch o {
	case 0:
		ab = q
		goto P
	case 1:
		goto S
	default:
	}
	goto M
S:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	F = bt
	goto b
N:
	m.StepsLeft = b - 1
	bv = Fn3037(m, o, p)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto R
	}
	aa = bv
	goto O
Q:
	F = ab
	goto b
o:
	ad = 2
	if ad <= e {
		goto T
	}
	ae = 0
U:
	s = ae
	goto p
T:
	ae = ad
	goto U
q:
	af = 0
	bK = m.G1
	if bK == 2 {
		goto V
	}
	G = c
	H = r
	I = s
	J = af
W:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto X
	}
	ag = af
Y:
	if base.B2i32(bT == 0)|base.B2i32(ag == 0) != 0 {
		goto Z
	}
	k = J
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		v = c
		w = s
		x = r
		y = j
		z = 2
		goto a
	}
	K = ai
	goto r
V:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	G = bP
	H = bQ
	I = bR
	J = bS
	goto W
ac:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ah
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	ai = 0
	goto d
X:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ag = b0
	goto Y
Z:
	ah = 0
	m.StepsLeft = b - 1
	b1 = Fn4432(m, ah, 20506, 16)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ac
	}
	k = b1
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = I
	*(*int32)(unsafe.Add(a, uint32(k+8))) = H
	*(*int32)(unsafe.Add(a, uint32(k+4))) = G
	ai = k
	goto d
s:
	m.StepsLeft = b - 1
	cf = Fn3929(m, K, i, B, j, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		v = K
		w = s
		x = r
		y = j
		z = 3
		goto a
	}
	aj = cf
	goto t
u:
	m.StepsLeft = b
	return aj
}
func Fn3993(m *base.Module, l0 int32, l1 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, _consts[57]))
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
	a1 = Fn8606(m, p, x, y, z, 10, U)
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
	bz = Fn8606(m, s, B, C, D, 10, E)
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
	b9 = Fn6065(m, d, 5, 16860276, 3377)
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
func Fn4006(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, g, j, k int32
	var R, S, T, ay, az, aA, aB, aC, aD, aE, C, aF, aG, U, aH, V int32
	var W, D, aI, l, c, X, n, Y, aJ, o, aK, Z, aL, aM, aN, aO int32
	var aP, p, aQ, aR, aS, aT, q, E, F, r, aU, aV, aW, aX, aY, aZ int32
	var a0, s, a1, a2, aa, a3, ab, a4, a5, t, a6, a7, ac, a8, G, a9 int32
	var ba, bb, H, I, bc, bd, be, bf, bg, bh, u, bi, bj, bk, bl, bm int32
	var d, bn, ad, i, v, bo, ae, J, bp, af, K, ag, bq, br, bs, bt int32
	var bu, bv, w, bw, bx, by, bz, x, L, N, y, bA, bB, bC, bD, bE int32
	var bF, bG, z, bH, bI, ah, bJ, ai, bK, bL, A, bM, bN, aj, bO, O int32
	var bP, bQ, bR, P, Q, bS, bT, bU, bV, bW, bX, B, bY, bZ, b0, ak int32
	var b1, b2, al, am, b3, b4, b5, b6, b7, b8, h, b9, ca, cb int32
	e = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	g = l0
	j = l1
	k = l2
	R = e
	S = e
	T = e
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	C = e
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	l = R
	c = S
	X = e
	n = T
	Y = e
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	o = g
m:
	aK = m.G1
	Z = 0
	if base.B2i32(aK == Z)|base.B2i32(C == Z) != 0 {
		goto n
	}
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	d = o
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	ag = d
s:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(C == 1) != 0 {
		goto t
	}
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	m.StepsLeft = b
	return
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = as
	j = at
	k = au
	R = ax
	S = av
	T = aw
	goto g
d:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = am
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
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
	C = aE
	goto i
j:
	aG = m.G0
	U = aG - 32
	m.G0 = U
	aH = *(*int32)(unsafe.Add(a, _consts[17]))
	if g != 0 {
		goto w
	}
	V = 16872324
x:
	if g == 6 {
		goto y
	}
	W = V
z:
	if g == 2 {
		goto A
	}
	D = W
B:
	aI = *(*int32)(unsafe.Add(a, _consts[15]))
	l = aI
	c = U
	X = base.B2i32(D == 0)
	n = aH
	Y = D
	goto k
w:
	V = 0
	goto x
y:
	W = 16866183
	goto z
A:
	D = 16849783
	goto B
l:
	if X != 0 {
		d = g
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	o = c + 16
	goto m
n:
	aL = m.G1
	if aL == 2 {
		goto C
	}
	q = n
	E = l
	F = 16813240
	r = o
D:
	aU = m.G1
	if aU == 2 {
		goto E
	}
	s = 0
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
H:
	a3 = m.G1
	ab = 0
	if base.B2i32(a3 == ab)|base.B2i32(s == ab) != 0 {
		goto I
	}
	t = q
J:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(s == 1) != 0 {
		goto K
	}
	G = t
L:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 2) != 0 {
		goto M
	}
N:
	bb = m.G1
	if bb == 0 {
		goto O
	}
P:
	bl = m.G1
	if bl == 1 {
		al = o
		am = 0
		goto d
	}
	goto o
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aQ
	E = aR
	F = aS
	r = aT
	goto D
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = I
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	goto P
E:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	s = a0
	goto F
G:
	a2 = m.G0
	aa = a2 - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = r
	goto H
I:
	m.StepsLeft = b - 1
	a4 = Fn7408(m, q, F, r)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		H = q
		I = 0
		goto b
	}
	t = a4
	goto J
K:
	m.StepsLeft = b - 1
	a7 = Fn3966(m, E, t)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a8 = m.G1
	if a8 == ac {
		H = t
		I = ac
		goto b
	}
	G = a7
	goto L
M:
	m.StepsLeft = b - 1
	Fn4091(m, G)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		H = G
		I = 2
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	i = d + 4
a:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v == 0 {
		goto Q
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bo&8220 != 0 {
		goto R
	}
	af = v
S:
	K = af
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	ag = K
	goto s
e:
	switch d {
	case 0:
		i = 18731348
		goto a
	default:
	case 2:
		goto U
	case 6:
		goto V
	}
	if d&1 != 0 {
		goto W
	}
	ad = 18732892
X:
	i = ad
	goto a
V:
	i = 18731344
	goto a
U:
	i = 18731340
	goto a
W:
	ad = 18731276
	goto X
Q:
	K = 0
	goto T
R:
	ae = v
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bp&8220 != 0 {
		ae = J
		goto Y
	}
	af = J
	goto S
t:
	br = m.G1
	if br == 2 {
		goto Z
	}
	x = n
	L = l
	N = 16813282
	y = c
aa:
	bA = m.G1
	if bA == 2 {
		goto ab
	}
	z = 0
ac:
	bH = m.G1
	if bH == 0 {
		goto ad
	}
ae:
	bJ = m.G1
	ai = 0
	if base.B2i32(bJ == ai)|base.B2i32(z == ai) != 0 {
		goto af
	}
	A = x
ag:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(z == 1) != 0 {
		goto ah
	}
	O = A
ai:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(z == 2) != 0 {
		goto aj
	}
ak:
	bR = m.G1
	if bR == 0 {
		goto al
	}
am:
	ak = 1
	b1 = m.G1
	if b1 == ak {
		al = ag
		am = ak
		goto d
	}
	goto u
Z:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bw
	L = bx
	N = by
	y = bz
	goto aa
c:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	goto am
ab:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	z = bG
	goto ac
ad:
	bI = m.G0
	ah = bI - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = y
	goto ae
af:
	m.StepsLeft = b - 1
	bK = Fn7408(m, x, N, y)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		P = x
		Q = 0
		goto c
	}
	A = bK
	goto ag
ah:
	m.StepsLeft = b - 1
	bN = Fn3966(m, L, A)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bO = m.G1
	if bO == aj {
		P = A
		Q = aj
		goto c
	}
	O = bN
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4091(m, O)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		P = O
		Q = 2
		goto c
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, an, ao, ap, aq, ar, l, as, at, au, av, aw, d, e, q, O int32
	var P, ax, ay, az, aA, aB, aC, aD, r, aE, s, j, aF, t, u, aG int32
	var Q, R, aH, aI, aJ, aK, aL, S, aM, aN, c, T, aO, aP, aQ, aR int32
	var aS, aT, aU, U, aV, aW, z, aX, V, A, aY, aZ, f, a0, W, a1 int32
	var X, v, a2, a3, a4, a5, a6, a7, Y, a8, a9, ba, n, bb, o, bc int32
	var Z, aa, ab, g, h, k, i, bd, be, bf, bg, bh, bi, ac, bj, bk int32
	var w, B, bl, bm, bn, bo, bp, bq, br, bs, ad, ae, bt, bu, af, bv int32
	var bw, bx, by, bz, bA, bB, ag, bC, bD, bE, ah, ai, bF, aj, bG, bH int32
	var C, bI, bJ, bK, bL, bM, bN, D, bO, bP, bQ, x, E, F, bR, bS int32
	var bT, bU, bV, bW, bX, G, bY, ak, bZ, b0, b1, al, b2, b3, am, b4 int32
	var b5, b6, b7, b8, b9, H, ca, cb, cc, cd, ce, I, J, K, L, N int32
	var cf, cg, ch, ci, cj, ck, p, cl, cm, cn int32
	_ = b1
	y = 0
	an = m.G1
	if an == 2 {
		goto i
	}
	d = l0
	e = l1
	q = l2
	O = y
	P = y
j:
	ax = m.G1
	if ax == 2 {
		goto k
	}
	r = y
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	s = O
	j = P
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	u = s
p:
	aG = m.G1
	Q = 0
	if base.B2i32(aG == Q)|base.B2i32(r == Q) != 0 {
		goto q
	}
	o = u
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
	Z = d
	aa = e
	ab = j
t:
	g = Z
	h = aa
	k = o
	i = ab
b:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	aj = g
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
	C = aj
x:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(r == 2) != 0 {
		goto y
	}
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = as
	e = aw
	q = at
	O = au
	P = av
	goto j
c:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = N
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = L
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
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
	r = aD
	goto l
m:
	s = base.B2i32(d <= 0)
	j = 1
	goto n
o:
	if s != 0 {
		g = d
		h = e
		k = s
		i = j
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	switch t {
	case 0:
		goto B
	default:
	case 6:
		goto C
	}
	u = t
	goto p
B:
	g = d - 1
	h = e + 4
	k = t
	i = 3
	goto b
C:
	g = d - 1
	h = e + 4
	k = t
	i = j
	goto b
q:
	R = 0
	aH = m.G1
	if aH == 2 {
		goto D
	}
	c = u
	T = R
E:
	aO = m.G1
	if aO == 2 {
		goto F
	}
	U = R
G:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	z = T
I:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(U == V) != 0 {
		goto J
	}
	f = c
K:
	a0 = m.G1
	if a0 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bb = m.G1
	if bb == 1 {
		I = d
		J = e
		K = u
		L = j
		N = 0
		goto c
	}
	o = n
	goto r
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	aN = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c = aM
	T = aN
	goto E
M:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = A
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = z
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	n = 0
	goto a
F:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	U = aU
	goto G
H:
	if c&1 != 0 {
		goto N
	}
	if c == 0 {
		goto d
	}
	if c&2 != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 != 10 {
		goto d
	}
	n = c
	goto a
N:
	n = c
	goto a
d:
	z = 2
	goto I
J:
	A = 0
	m.StepsLeft = b - 1
	aY = Fn8731(m, c, 3345, A, A)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto M
	}
	f = aY
	goto K
L:
	if f == 10 {
		v = z
		goto e
	}
	if f&1 != 0 {
		goto O
	}
	W = 2
	if f == 0 {
		v = W
		goto e
	}
	if f&2 != 0 {
		v = W
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a1&31 != 10 {
		goto P
	}
	X = f
Q:
	v = X
e:
	n = v
	goto a
O:
	n = f
	goto a
P:
	X = 2
	goto Q
s:
	if o == 2 {
		g = d
		h = e
		k = o
		i = j
		goto b
	}
	Z = d - 1
	aa = e + 4
	ab = o
	goto t
u:
	be = m.G1
	if be == 2 {
		goto R
	}
	w = g
	B = h
S:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto T
	}
	ad = 0
U:
	if base.B2i32(bl == 0)|base.B2i32(ad == 0) != 0 {
		goto V
	}
	af = w
W:
	bv = m.G1
	if bv == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = 1
	bF = m.G1
	if bF == ai {
		I = g
		J = h
		K = k
		L = i
		N = ai
		goto c
	}
	aj = ah
	goto v
R:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	bk = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	w = bj
	B = bk
	goto S
Y:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = w
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = B
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	ah = 0
	goto f
T:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ad = bs
	goto U
V:
	ae = 0
	m.StepsLeft = b - 1
	bt = Fn8666(m, w, B, ae)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto Y
	}
	af = bt
	goto W
X:
	ah = af
	goto f
w:
	bH = *(*int32)(unsafe.Add(a, _consts[58]))
	C = bH
	goto x
y:
	bJ = m.G1
	if bJ == 2 {
		goto Z
	}
	x = q
	E = C
	F = i
aa:
	bR = m.G1
	if bR == 2 {
		goto ab
	}
	G = 0
ac:
	bY = m.G1
	ak = 0
	if base.B2i32(bY == ak)|base.B2i32(G == ak) != 0 {
		goto ad
	}
ae:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(G == 1) != 0 {
		goto af
	}
ag:
	b3 = m.G1
	if b3 == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cd = m.G1
	if cd == 1 {
		I = C
		J = h
		K = k
		L = i
		N = 2
		goto c
	}
	goto z
Z:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	bP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	x = bO
	E = bP
	F = bQ
	goto aa
h:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = am
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = x
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	goto g
ab:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	G = bX
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn8467(m, x)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		am = 0
		goto h
	}
	goto ae
af:
	m.StepsLeft = b - 1
	b1 = Fn8470(m, x, E, F)
	a = m.M
	b = m.StepsLeft
	al = 1
	b2 = m.G1
	if b2 == al {
		am = al
		goto h
	}
	goto ag
A:
	m.StepsLeft = b
	return q
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = 17961296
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
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = L
	aM = *(*int32)(unsafe.Add(a, uint32(L+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+328)))
	C = aO
	D = B
	goto F
G:
	m.StepsLeft = b - 1
	aQ = Fn4443(m, C, z, A, k)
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
	a8 = Fn5870(m, c)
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
	bb = Fn8061(m, 2334, l, -1, 0, 4)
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
	bf = *(*int32)(unsafe.Add(a, _consts[35]))
	o = bf
	goto u
v:
	bh = m.G1
	if bh == 2 {
		goto M
	}
	p = o
	E = 16825416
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
	bw = Fn4061(m, p, E)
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
	Fn4091(m, G)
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
func Fn4179(m *base.Module, l0 int32) int32 {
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
	if o == 17961296 {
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
	Fn3988(m, e, 17961296)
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
	aQ = Fn6026(m, i)
	a = m.M
	b = m.StepsLeft
	y = aQ
	goto L
M:
	m.StepsLeft = b - 1
	aS = Fn7526(m, y, i)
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
	Fn3989(m, j, 16825512)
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
func Fn4226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, z, A, B, C, D, e, E, F, G, H, I, J, k, g, h int32
	var l, n, s, K, L, N, O, P, Q, R, o, S, T, c, i, d int32
	var U, t, u, V, W, j, X, p, Y, Z, q, aa, ab, v, ac, ad int32
	var w, x, y, ae, af, ag, ah, ai, aj, f, ak, al, am int32
	_ = ab
	r = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	k = l0
	g = l1
	h = l2
	l = l3
	n = l4
	s = r
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	o = r
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	i = k
	d = s
h:
	U = m.G1
	t = 0
	if base.B2i32(U == t)|base.B2i32(o == t) != 0 {
		goto i
	}
	j = h
j:
	X = m.G1
	if X != 0 {
		goto k
	}
	p = base.B2i32(0 <= j)
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	q = p
n:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
a:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 24
	D = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = E
	g = J
	h = F
	l = G
	n = H
	s = I
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 24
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
	o = R
	goto f
g:
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	i = c + 4
	d = c
	goto h
i:
	u = 0
	m.StepsLeft = b - 1
	V = Fn8061(m, 2355, i, -1, u, 4)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		w = i
		x = h
		y = u
		goto b
	}
	j = V
	goto j
k:
	p = i
	goto l
m:
	if p != 0 {
		goto a
	}
	if 0 <= l {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[35]))
	switch Z - 44 {
	case 0, 10:
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 16798602
	q = d + 20
	goto n
o:
	m.StepsLeft = b - 1
	ab = Fn4117(m, 2303, q, 0)
	a = m.M
	b = m.StepsLeft
	v = 1
	ac = m.G1
	if ac == v {
		w = q
		x = j
		y = v
		goto b
	}
	goto a
p:
	m.G0 = d + 32
	m.StepsLeft = b
	return j
}
func Fn4228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, z, A, B, C, D, e, E, F, G, H, I, J, k, g, h int32
	var l, n, s, K, L, N, O, P, Q, R, o, S, T, c, i, d int32
	var U, t, u, V, W, j, X, p, Y, Z, q, aa, ab, v, ac, ad int32
	var w, x, y, ae, af, ag, ah, ai, aj, f, ak, al, am int32
	_ = ab
	r = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	k = l0
	g = l1
	h = l2
	l = l3
	n = l4
	s = r
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	o = r
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	i = k
	d = s
h:
	U = m.G1
	t = 0
	if base.B2i32(U == t)|base.B2i32(o == t) != 0 {
		goto i
	}
	j = h
j:
	X = m.G1
	if X != 0 {
		goto k
	}
	p = base.B2i32(0 <= j)
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	q = p
n:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
a:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 24
	D = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = E
	g = J
	h = F
	l = G
	n = H
	s = I
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 24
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
	o = R
	goto f
g:
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	i = c + 4
	d = c
	goto h
i:
	u = 0
	m.StepsLeft = b - 1
	V = Fn8061(m, 2355, i, -1, u, 4)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		w = i
		x = h
		y = u
		goto b
	}
	j = V
	goto j
k:
	p = i
	goto l
m:
	if p != 0 {
		goto a
	}
	if 0 <= l {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[35]))
	switch Z - 44 {
	case 0, 10:
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 16798657
	q = d + 20
	goto n
o:
	m.StepsLeft = b - 1
	ab = Fn4117(m, 2303, q, 0)
	a = m.M
	b = m.StepsLeft
	v = 1
	ac = m.G1
	if ac == v {
		w = q
		x = j
		y = v
		goto b
	}
	goto a
p:
	m.G0 = d + 32
	m.StepsLeft = b
	return j
}
func Fn4255(m *base.Module, l0 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bc = Fn7908(m, 16856143, 7)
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
	*(*int32)(unsafe.Add(a, _consts[59])) = U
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
	by = Fn8606(m, B, W, X, Y, Z, an)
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
	b5 = Fn6063(m, f, 5, 16860276, 3377)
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
	cG = Fn3537(m, c)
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
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	if J == e {
		g = c
		j = J
		k = e
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aJ = Fn3590(m)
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
	cL = Fn7511(m, c)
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
	cO = Fn3544(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn3544(m, t)
	a = m.M
	b = m.StepsLeft
	K = cP
	L = cO
	goto aA
aB:
	m.StepsLeft = b - 1
	cR = Fn7535(m, c, L, K)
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
	cU = Fn4253(m, g)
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
	cX = Fn7541(m, N)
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
func Fn4339(m *base.Module, l0 int32, l1 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bc = Fn7908(m, 16856143, 7)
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
	*(*int32)(unsafe.Add(a, _consts[59])) = T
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
	by = Fn8606(m, B, V, W, X, Y, an)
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
	b5 = Fn6063(m, f, 5, 16860276, 3377)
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
	cG = Fn3537(m, c)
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
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	if J == e {
		g = c
		j = J
		k = e
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aJ = Fn3590(m)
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
	cL = Fn7511(m, c)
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
	cO = Fn3544(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn3544(m, t)
	a = m.M
	b = m.StepsLeft
	K = cP
	L = cO
	goto aA
aB:
	m.StepsLeft = b - 1
	cR = Fn7535(m, c, L, K)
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
	cU = Fn4253(m, g)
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
	cX = Fn7541(m, N)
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
func Fn4382(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, l, N, O, P, c, e, u, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, v, w, f, g, x, aa, n int32
	var y, ab, z, ac, ad, ae, A, af, B, C, ag, h, i, ah, D, ai int32
	var aj, E, F, G, ak, al, o, am, an, ao, p, q, r, s, ap, aq int32
	var ar, as, at, au, t, av, aw, ax int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	u = j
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
	x = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(k == z) != 0 {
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
	o = E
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
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = N
	e = P
	u = O
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = s
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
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
	d = u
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
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = v & -2
	f = v
	g = w
	x = w
	goto j
k:
	n = x
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17961384 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if y != 0 {
		n = y
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, g, 17961384)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		p = c
		q = f
		r = g
		s = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	A = c + 20
	if f&1 != 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	B = af
C:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+144))))
	ag = base.B2i32(C == 0)
	if C == 0 {
		E = ag
		F = f
		G = g
		goto u
	}
	m.StepsLeft = b
	return 0
B:
	B = A
	goto C
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16798681)
	a = m.M
	b = m.StepsLeft
	D = 1
	ai = m.G1
	if ai == D {
		p = c
		q = h
		r = i
		s = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	o = al
	goto w
x:
	m.StepsLeft = b - 1
	Fn3962(m, o, 16798686, 0)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		p = o
		q = F
		r = G
		s = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4415(m *base.Module, l0 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, _consts[35]))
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
func Fn4501(m *base.Module, l0 int32) {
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
	D = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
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
	o = *(*int32)(unsafe.Add(a, _consts[8]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[13]))
	if ao == 0 {
		goto B
	}
	goto s
t:
	aq = *(*int32)(unsafe.Add(a, _consts[48]))
	H = aq + 616
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	if ar != 0 {
		I = H
		goto w
	}
	goto u
v:
	as = *(*int32)(unsafe.Add(a, _consts[48]))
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
	t = 2513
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
	aT = Fn7448(m, s, 4135, x, v, x)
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
func Fn4594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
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
	p = *(*int32)(unsafe.Add(a, _consts[8]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[13]))
	if ag == 0 {
		goto v
	}
	goto o
p:
	ai = *(*int32)(unsafe.Add(a, _consts[48]))
	E = ai + 616
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if aj != 0 {
		F = E
		goto s
	}
	goto q
r:
	ak = *(*int32)(unsafe.Add(a, _consts[48]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	am = *(*int32)(unsafe.Add(a, uint32(al+328)))
	G = am
	goto t
h:
	m.StepsLeft = d - 1
	Fn4546(m, q, r, s, t, u, v)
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
func Fn4626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, c, N, O, P, Q, R, S, T, n, g int32
	var o, h, z, A, B, U, V, W, X, Y, Z, aa, k, ab, p, ac int32
	var q, e, r, l, ad, C, ae, af, s, ag, D, i, f, ah, E, ai int32
	var aj, F, ak, t, al, G, am, an, ao, ap, aq, u, ar, v, as, at int32
	var w, x, y, au, av, aw, ax, ay, az, d, aA, aB, aC int32
	_ = an
	j = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	n = l0
	g = l1
	o = l2
	h = l3
	z = j
	A = j
	B = j
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	k = j
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	p = base.B2i32(n == g)
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	q = A
k:
	e = n
	r = p
	l = B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = m.G1
	C = 0
	if base.B2i32(ad == C)|base.B2i32(k == C) != 0 {
		goto m
	}
	s = r
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	i = s
	f = l
p:
	ah = m.G1
	E = 0
	if f&base.B2i32(ah == E) == E {
		goto q
	}
	G = i
r:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
v:
	u = f
b:
	ar = m.G1
	if ar == 0 {
		goto w
	}
c:
	at = m.G1
	if at == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 28
	L = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = N
	g = T
	o = O
	h = P
	z = Q
	A = R
	B = S
	goto e
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = y
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 28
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
	p = z
	goto i
j:
	if p != 0 {
		goto c
	}
	q = h + 4
	goto k
m:
	m.StepsLeft = b - 1
	ae = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		w = r
		x = l
		y = 0
		goto a
	}
	s = ae
	goto n
o:
	if s != 0 {
		u = l
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	i = D
	f = base.B2i32(D == 0)
	goto p
q:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	t = i
z:
	al = m.G1
	if al|t == 0 {
		u = f
		goto b
	}
	G = t
	goto r
y:
	m.StepsLeft = b - 1
	aj = Fn6044(m, e, i)
	a = m.M
	b = m.StepsLeft
	F = 1
	ak = m.G1
	if ak == F {
		w = i
		x = f
		y = F
		goto a
	}
	t = aj
	goto z
s:
	m.StepsLeft = b - 1
	an = Fn8746(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		w = G
		x = f
		y = 2
		goto a
	}
	goto t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
	goto v
w:
	v = e + o
	as = base.B2i32(g != v)
	if g != v {
		e = v
		r = as
		l = u
		goto l
	}
	goto c
x:
	m.StepsLeft = b
	return 0
}
func Fn4689(m *base.Module, l0 int32) int32 {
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
	X = Fn6046(m, c)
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
func Fn4716(m *base.Module, l0 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	R = *(*int32)(unsafe.Add(a, _consts[8]))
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
	a7 = Fn4429(m, k, h, t, U, u, B)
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
	Fn4430(m, c)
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
	Fn4436(m, e, f)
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
	bw = Fn4715(m, e, d)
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
func Fn4826(m *base.Module, l0 int32, l1 int32) int32 {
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
	aT = Fn6026(m, f)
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
	aW = Fn4432(m, H, w, v)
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
	Fn4436(m, e, d)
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
	a4 = Fn4715(m, e, f)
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
	Fn8478(m, x, f)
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
	bn = Fn4761(m, g)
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
	Fn3965(m, q, 8)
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
func Fn4949(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, L, N, O, P, Q, j, R, S, T, U, E, c, e, f, V int32
	var W, X, Y, Z, aa, ab, k, ac, d, ad, ae, F, G, u, g, h int32
	var af, l, v, w, ag, H, ah, ai, I, aj, J, ak, x, al, am, n int32
	var o, an, ao, K, ap, y, aq, p, i, q, r, ar, as, at, z, A int32
	var B, C, D, au, av, aw, ax, ay, az, s, aA, aB, aC int32
	t = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	E = l0
	c = l1
	e = t
	f = t
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	k = t
f:
	ac = m.G1
	if ac != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	u = d
	g = e
	h = f
j:
	af = m.G1
	if af == 0 {
		goto k
	}
	w = u
l:
	ag = m.G1
	H = 0
	if base.B2i32(ag == H)|base.B2i32(k == H) != 0 {
		goto m
	}
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	I = w
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	n = I
	o = c
r:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	y = n
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	p = y
	i = o
	q = g
	r = h
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(k == 2) != 0 {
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
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	E = R
	c = U
	e = S
	f = T
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = D
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(s))) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = C
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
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
	k = ab
	goto f
g:
	d = E
	goto h
i:
	if d != 0 {
		p = d
		i = c
		q = e
		r = f
		goto a
	}
	if c&3 != 0 {
		p = d
		i = c
		q = e
		r = f
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&31 != 12 {
		p = d
		i = c
		q = e
		r = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	u = G
	g = F
	h = G
	goto j
k:
	l = u
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 17962220 {
		I = l
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l+52)))
	if v != 0 {
		l = v
		goto y
	}
	w = v
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17962220)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		z = w
		A = c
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
	J = c + 20
	if g&1 == 0 {
		goto z
	}
	x = J
A:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	am = *(*int32)(unsafe.Add(a, uint32(x+4)))
	n = al
	o = am
	goto r
z:
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	x = ak
	goto A
s:
	m.StepsLeft = b - 1
	ao = Fn4936(m, n, o)
	a = m.M
	b = m.StepsLeft
	K = 1
	ap = m.G1
	if ap == K {
		z = n
		A = o
		B = g
		C = h
		D = K
		goto b
	}
	y = ao
	goto t
u:
	m.StepsLeft = b
	return y
v:
	m.StepsLeft = b - 1
	Fn3989(m, i, 16884639)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		z = p
		A = i
		B = q
		C = r
		D = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4990(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, G, H, I, J, K, L, N, c, O, P, Q, R, S, T, U int32
	var d, V, i, W, X, Y, Z, aa, s, t, j, ab, u, v, ac, ad int32
	var ae, af, g, ag, w, ah, ai, k, aj, l, ak, al, am, an, ao, x int32
	var ap, aq, y, z, ar, as, at, au, av, aw, ax, A, ay, az, n, B int32
	var o, p, aA, C, aB, aC, aD, aE, aF, aG, aH, aI, D, aJ, aK, aL int32
	var aM, aN, aO, h, aP, aQ, aR, E, aS, aT, q, aU, aV, aW, e, f int32
	var aX, aY, aZ, a0, a1, F, a2, a3, a4, a5, a6 int32
	r = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	d = r
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	i = base.B2i32(c == 0)
h:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto i
	}
	if i != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if Y < 0 {
		k = c
		goto k
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if Z&2 == 0 {
		E = c
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+56)))
	s = base.B2i32(aa == 0)
m:
	if s != 0 {
		goto n
	}
	t = 1
o:
	j = 0
	ab = m.G1
	if base.B2i32(ab == j)|base.B2i32(d == j) != 0 {
		goto p
	}
	u = j
q:
	if u != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
j:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	g = c
v:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	k = g
k:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	aN = m.G1
	if aN == 0 {
		goto B
	}
	h = k
C:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	E = h
l:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	q = E
H:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	aW = m.G1
	if aW == 0 {
		goto K
	}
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
	c = N
	goto d
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = f
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + F
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = e
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + F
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
	d = U
	goto f
g:
	i = r
	goto h
i:
	s = i
	goto m
n:
	t = W
	goto o
p:
	u = t
	goto q
r:
	v = 1
	m.StepsLeft = b - 1
	Fn4991(m, c, v)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == v {
		e = c
		f = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return
u:
	af = *(*int32)(unsafe.Add(a, _consts[62]))
	g = af
	goto v
w:
	m.StepsLeft = b - 1
	Fn3962(m, g, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	ah = m.G1
	if ah == w {
		e = g
		f = w
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l = 0
	ak = m.G1
	if ak == 2 {
		goto L
	}
	y = l
	z = l
M:
	ar = m.G1
	if ar == 2 {
		goto N
	}
	A = l
O:
	ay = m.G1
	if ay == 0 {
		goto P
	}
	o = y
	p = z
Q:
	aA = m.G1
	C = 0
	if base.B2i32(aA == C)|base.B2i32(A == C) != 0 {
		goto R
	}
S:
	aC = m.G1
	if aC == 0 {
		goto T
	}
b:
	aM = m.G1
	if aM == 1 {
		e = k
		f = 2
		goto a
	}
	goto A
L:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 8
	ao = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = aq
	z = ap
	goto M
U:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 8
	goto b
N:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	A = ax
	goto O
P:
	az = m.G0
	n = az - 16
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	o = B
	p = n
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8056(m, o)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto U
	}
	goto S
T:
	m.G0 = p + 16
	goto b
B:
	aO = *(*int32)(unsafe.Add(a, _consts[62]))
	h = aO
	goto C
D:
	m.StepsLeft = b - 1
	Fn3962(m, h, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		e = h
		f = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = *(*int32)(unsafe.Add(a, _consts[62]))
	q = aT
	goto H
I:
	m.StepsLeft = b - 1
	Fn3962(m, q, 16858716, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		e = q
		f = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5144(m *base.Module, l0 int32) int32 {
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
	Fn7533(m, c)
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
	aV = *(*int32)(unsafe.Add(a, _consts[63]))
	k = aV
	goto T
U:
	if k != 0 {
		n = k
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	if !(0 <= t) {
		v = t
		l = 0
		goto V
	}
	P = t & 16777215
	aX = *(*int32)(unsafe.Add(a, _consts[49]))
	if P < aX {
		goto ac
	}
	u = 0
ad:
	*(*int32)(unsafe.Add(a, _consts[63])) = u
	x = u
	goto d
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[50])))
	u = aY
	goto ad
W:
	m.StepsLeft = b - 1
	a0 = Fn3583(m)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a3 <= R {
		n = 0
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R<<4)+uint32(_consts[50])))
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
	bz = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	z = Fn3056(m, bz, y)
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
	Fn3982(m, 16795082, g)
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
	Fn4072(m, e)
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
	bT = *(*int32)(unsafe.Add(a, _consts[62]))
	D = bT
	goto I
J:
	m.StepsLeft = b - 1
	Fn3962(m, D, 16848051, 0)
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
func Fn5172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		Q = *(*int32)(unsafe.Add(a, _consts[8]))
		*(*int32)(unsafe.Add(a, uint32(A)+12)) = Q
		aI = *(*int32)(unsafe.Add(a, uint32(Q+8)))
		m.StepsLeft = b - 1
		aJ = Fn8556(m, aI)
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
	a3 = Fn4714(m, f, r)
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
	a9 = Fn4714(m, k, E)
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
	Fn8570(m, l, G, 2)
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
	bs = Fn5246(m, c, n, w, H, ak)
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
func Fn5179(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ak, al, am, an, ao, v, ap, aq, ar, f, w, h, as, at, au int32
	var av, aw, ax, ay, i, az, R, aA, aB, x, aC, j, aD, aE, S, e int32
	var k, aF, aG, aH, y, T, aI, U, aJ, aK, V, aL, W, z, X, aM int32
	var aN, l, n, aO, g, aP, aQ, aR, aS, aT, c, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, A, B, C, D, E, Y, Z, aa, a2, a3, a4, a5, a6 int32
	var a7, a8, ab, a9, ba, F, G, bb, bc, ac, o, H, I, J, bd, ad int32
	var be, bf, ae, bg, bh, bi, bj, bk, bl, bm, d, bn, bo, bp, af, ag int32
	var bq, K, br, p, L, N, bs, bt, bu, O, bv, ah, ai, aj, bw, bx int32
	var P, by, bz, bA, q, r, s, t, bB, bC, bD, bE, bF, bG, Q, bH int32
	var bI, bJ int32
	u = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	f = l0
	w = u
	h = u
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	i = u
g:
	az = m.G1
	R = 0
	if base.B2i32(az == R)|base.B2i32(i == R) != 0 {
		goto h
	}
	x = w
i:
	aC = m.G1
	if aC != 0 {
		goto j
	}
	j = base.B2i32(x == 0)
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	e = f
	k = j
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	l = k
	n = h
o:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	K = e
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	p = K
	L = l
	N = n
s:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	O = p
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	ah = O
	ai = L
	aj = N
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	P = ah
y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = ap
	w = ar
	h = aq
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = t
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = s
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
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
	i = ay
	goto g
h:
	m.StepsLeft = b - 1
	aA = Fn5062(m, f)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		q = f
		r = w
		s = h
		t = 0
		goto a
	}
	x = aA
	goto i
j:
	j = x
	goto k
l:
	if j != 0 {
		ah = f
		ai = j
		aj = h
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+20)))
	S = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	e = S
	k = base.B2i32(S == 0)
	goto m
n:
	if k != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG&31 == 11 {
		p = e
		L = k
		N = h
		goto s
	}
b:
	aH = m.G0
	y = aH - 16
	m.G0 = y
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	aI = *(*int32)(unsafe.Add(a, uint32(T+8)))
	m.StepsLeft = b - 1
	U = Fn8574(m, aI)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto C
	}
	V = 0
D:
	m.G0 = y + 16
	aL = m.G0
	W = 16
	z = aL - W
	m.G0 = z
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	aM = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	aN = Fn8556(m, aM)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + W
	l = V
	n = base.B2i32(aN != 0)
	goto o
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(U+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+32)))
	V = aK
	goto D
p:
	g = 0
	aP = m.G1
	if aP == 2 {
		goto E
	}
	A = e
	B = l
	C = g
	D = g
	E = n
	Y = g
	Z = g
	aa = g
F:
	a2 = m.G1
	if a2 == 2 {
		goto G
	}
	ab = g
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	o = E
	H = Y
	I = Z
	J = aa
J:
	bd = m.G1
	ad = 0
	if base.B2i32(bd == ad)|base.B2i32(ab == ad) != 0 {
		goto K
	}
	ae = o
L:
	bg = m.G1
	if bg == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bq = m.G1
	if bq == ag {
		q = e
		r = l
		s = n
		t = ag
		goto a
	}
	K = af
	goto q
E:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 32
	aT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = aU
	B = aV
	C = aW
	D = aX
	E = aY
	Y = a1
	Z = aZ
	aa = a0
	goto F
N:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 32
	af = 0
	goto c
G:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ab = a8
	goto H
I:
	ba = m.G0
	F = ba - 16
	m.G0 = F
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = G
	bb = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	if E != 0 {
		goto O
	}
	ac = 0
P:
	o = ac
	H = bc
	I = F
	J = G
	goto J
O:
	ac = 3
	goto P
K:
	m.StepsLeft = b - 1
	be = Fn8737(m, J, A, B, C, D, o, H)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto N
	}
	ae = be
	goto L
M:
	m.G0 = I + 16
	af = ae
	goto c
r:
	m.StepsLeft = b
	return K
t:
	m.StepsLeft = b - 1
	bt = Fn5125(m, p)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		q = p
		r = L
		s = N
		t = 2
		goto a
	}
	O = bt
	goto u
v:
	m.StepsLeft = b
	return O
x:
	bx = *(*int32)(unsafe.Add(a, _consts[25]))
	P = bx
	goto y
z:
	m.StepsLeft = b - 1
	Fn3962(m, P, 16849007, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		q = P
		r = ai
		s = aj
		t = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5195(m *base.Module, l0 int32, l1 int32) int32 {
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
	a8 = Fn6063(m, c, 5, 16860276, 3377)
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
	bd = Fn7583(m, t, l)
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
	ad = *(*int32)(unsafe.Add(a, _consts[25]))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bg != 0 {
		I = ad
		goto W
	}
	v = ad
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3962(m, v, 16867534, 0)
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
	Fn3962(m, I, 16831703, 0)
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
	bS = Fn6026(m, d)
	a = m.M
	b = m.StepsLeft
	O = bS
	goto ah
ai:
	am = 1
	m.StepsLeft = b - 1
	bU = Fn7501(m, O, d, am)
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
	Fn4436(m, e, f)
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
func Fn5299(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ah, ai, aj, ak, al, A, am, an, c, B, ao, ap, aq, ar, as int32
	var at, au, r, av, C, D, s, f, E, aw, F, G, ax, e, ay, H int32
	var I, J, az, K, L, aA, aB, N, t, n, aC, O, u, aD, aE, aF int32
	var aG, aH, P, aI, aJ, d, Q, aK, aL, aM, aN, aO, aP, aQ, o, aR int32
	var g, aS, aT, p, q, R, S, aU, T, aV, aW, aX, U, h, aY, i int32
	var aZ, V, a0, a1, W, a2, a3, v, a4, a5, a6, w, x, y, a7, a8 int32
	var a9, ba, bb, bc, X, bd, be, bf, Y, bg, Z, j, k, bh, aa, ab int32
	var bi, bj, z, bk, ac, bl, bm, ad, ae, af, bn, bo, bp, bq, br, bs int32
	var ag, bt, bu, bv int32
	l = 0
	ah = m.G1
	if ah == 2 {
		goto g
	}
	c = l0
	B = l
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	r = l
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	s = l
	f = B
	E = l
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	G = s
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	t = c
	n = f
p:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(r == O) != 0 {
		goto q
	}
	Z = t
r:
	j = Z
	k = n
a:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	aa = j
	ab = k
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	z = aa
v:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
x:
	bm = m.G1
	if bm == 0 {
		goto y
	}
	m.StepsLeft = b
	return
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = am
	B = an
	goto h
e:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = af
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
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
	r = au
	goto j
k:
	C = c + 16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	s = D
	f = C
	E = base.B2i32(D == 0)
	goto l
m:
	if E != 0 {
		aa = c
		ab = f
		goto t
	}
	F = s - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	G = F
	goto n
o:
	if G != 0 {
		j = c
		k = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		j = c
		k = e
		goto a
	}
	if e&3 != 0 {
		j = c
		k = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay&2079 != 5 {
		j = c
		k = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H == 0 {
		goto b
	}
	I = c + 8
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J&2 != 0 {
		goto z
	}
	K = J
A:
	if K&4 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(L-8)))
	if aA != aB {
		goto B
	}
	m.StepsLeft = b - 1
	Fn9834(m, L-24)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	N = c + 8
	*(*int64)(unsafe.Add(a, uint32(N))) = 8589934592
	t = N
	n = e
	goto p
z:
	m.StepsLeft = b - 1
	Fn9834(m, H)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	K = az
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[35])) = 28
	goto b
q:
	u = 0
	aD = m.G1
	if aD == 2 {
		goto C
	}
	d = n
	Q = u
D:
	aK = m.G1
	if aK == 2 {
		goto E
	}
	o = u
F:
	aR = m.G1
	if aR != 0 {
		goto G
	}
	g = base.B2i32(d == 0)
H:
	aS = m.G1
	aT = m.G1
	if aT != 0 {
		goto I
	}
	if g != 0 {
		i = g
		goto c
	}
	if d&3 != 0 {
		i = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p&2048 != 0 {
		i = p
		goto c
	}
	q = p
	R = base.B2i32(p&16415 != 16389)
J:
	if R != 0 {
		goto K
	}
	S = 1
L:
	if S != 0 {
		goto M
	}
	h = q
N:
	aY = m.G1
	if aY == 0 {
		goto O
	}
	i = h
c:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(o == 1) != 0 {
		goto P
	}
Q:
	a1 = m.G1
	if a1 == 0 {
		goto R
	}
	W = i
S:
	a2 = m.G1
	if a2 == 0 {
		goto T
	}
	v = d
U:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(o == 2) != 0 {
		goto V
	}
W:
	a6 = m.G1
	if a6 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bg = m.G1
	if bg == 1 {
		ad = t
		ae = n
		af = 0
		goto e
	}
	Z = Y
	goto r
C:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d = aI
	Q = aJ
	goto D
d:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = y
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = x
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
	Y = 0
	goto f
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	o = aQ
	goto F
G:
	g = Q
	goto H
I:
	q = g
	R = u
	goto J
K:
	S = aS
	goto L
M:
	aU = m.G1
	T = 0
	if base.B2i32(aU == T)|base.B2i32(o == T) != 0 {
		goto Y
	}
Z:
	aW = m.G1
	if aW != 0 {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aX
ab:
	h = U
	goto N
Y:
	m.StepsLeft = b - 1
	Fn7533(m, d)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		w = d
		x = q
		y = 0
		goto d
	}
	goto Z
aa:
	U = q
	goto ab
O:
	if h&524288 == 0 {
		W = h
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h & -524289
	Y = d
	goto f
P:
	m.StepsLeft = b - 1
	Fn4072(m, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	a0 = m.G1
	if a0 == V {
		w = d
		x = i
		y = V
		goto d
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a3 = *(*int32)(unsafe.Add(a, _consts[67]))
	v = a3
	goto U
V:
	m.StepsLeft = b - 1
	Fn3962(m, v, 16860137, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		w = v
		x = W
		y = 2
		goto d
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return
u:
	bj = *(*int32)(unsafe.Add(a, _consts[66]))
	z = bj
	goto v
w:
	m.StepsLeft = b - 1
	Fn3962(m, z, 16984793, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bl = m.G1
	if bl == ac {
		ad = z
		ae = ab
		af = ac
		goto e
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5334(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5294(m, n, h, v)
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
	Fn5294(m, g, q, c)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[29]))
	t = a1
	u = Z ^ i - Z
	goto G
H:
	D = 1
	m.StepsLeft = b - 1
	a3 = Fn3221(m, t, D, D)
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
func Fn5560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[25]))
	x = a5
	goto I
J:
	U = 0
	m.StepsLeft = b - 1
	Fn3962(m, x, 16896123, U)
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
	bm = *(*int32)(unsafe.Add(a, _consts[68]))
	k = bm
	goto r
s:
	m.StepsLeft = b - 1
	Fn3962(m, k, 16890561, d)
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
	bI = Fn3538(m, n)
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
	bL = *(*int32)(unsafe.Add(a, _consts[49]))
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
	bM = *(*int32)(unsafe.Add(a, uint32(ag<<4)+uint32(_consts[50])))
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
	cg = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	C = Fn3056(m, cg, B)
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
	Fn3982(m, 16795082, f)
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
func Fn5564(m *base.Module, l0 int32) {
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
	Fn4483(m, h)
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
	Fn4483(m, i)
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
	Fn4483(m, j)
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
	Fn4483(m, k)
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
	Fn4483(m, l)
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
	Fn4483(m, n)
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
	Fn4483(m, o)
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
func Fn5597(m *base.Module, l0 int32) int32 {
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
	aK = Fn5597(m, aJ)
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
	bY = Fn5597(m, bX)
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
	bD = Fn5597(m, bC)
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
	bi = Fn5597(m, bh)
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
	a2 = Fn5597(m, a1)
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
	a0 = Fn5597(m, aZ)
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
	aY = Fn5597(m, Q)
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
	bA = Fn5597(m, bz)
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
	by = Fn5597(m, bx)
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
	bw = Fn5597(m, ah)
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
	bV = Fn5597(m, bU)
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
	bT = Fn5597(m, bS)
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
	bR = Fn5597(m, as)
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
	cg = Fn5597(m, cf)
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
	ce = Fn5597(m, cd)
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
	cc = Fn5597(m, aF)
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
func Fn5689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aw, ax, ay, az, aA, y, aB, aC, aD, c, z, l, aE, aF, aG int32
	var aH, aI, aJ, aK, g, aL, A, aM, aN, aO, Q, aP, aQ, R, S, aR int32
	var aS, aT, aU, aV, T, aW, aX, n, U, aY, aZ, a0, a1, a2, a3, a4 int32
	var V, a5, a6, B, a7, W, a8, a9, X, ba, bb, bc, bd, be, bf, bg int32
	var Y, bh, bi, bj, Z, bk, C, bl, o, bm, D, bn, bo, bp, bq, br int32
	var E, bs, bt, bu, h, aa, ab, bv, bw, bx, by, bz, bA, bB, ac, bC int32
	var bD, ad, bE, ae, F, G, bF, af, ag, bG, bH, ah, bI, bJ, bK, bL int32
	var bM, bN, bO, H, bP, bQ, bR, ai, aj, bS, I, bT, p, bU, q, bV int32
	var bW, bX, bY, bZ, r, b0, b1, b2, b3, e, ak, al, am, b4, b5, b6 int32
	var b7, b8, b9, ca, s, cb, an, cc, t, cd, ce, ao, u, i, v, cf int32
	var ap, cg, ch, f, ci, w, cj, ck, aq, cl, cm, cn, co, cp, ar, cq int32
	var J, K, L, cr, cs, ct, cu, cv, cw, x, cx, cy, cz, as, cA, at int32
	var d, cB, cC, cD, au, av, cE, N, cF, cG, cH, cI, j, k, cJ, cK int32
	var cL, cM, cN, cO, O, cP, cQ, cR int32
	_ = cG
	P = 0
	aw = m.G1
	if aw == 2 {
		goto i
	}
	c = l0
	z = l1
	l = l2
j:
	aE = m.G1
	if aE == 2 {
		goto k
	}
	g = P
l:
	aL = m.G1
	if aL != 0 {
		goto m
	}
	A = base.B2i32(c == 0)
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	Q = A
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
r:
	aQ = m.G1
	R = 0
	if base.B2i32(aQ == R)|base.B2i32(g == R) != 0 {
		goto s
	}
	C = c
t:
	bl = m.G1
	if bl == 0 {
		d = C
		goto a
	}
	o = C
u:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	I = o
w:
	bT = m.G1
	if bT == 0 {
		d = I
		goto a
	}
	p = I
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	at = p
z:
	d = at
a:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	au = d
B:
	av = 1
	cE = m.G1
	if cE != 0 {
		goto C
	}
	N = z<<(uint(av)%32) | av
D:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
F:
	cI = m.G1
	if cI == 0 {
		goto G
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
	y = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = aB
	z = aC
	l = aD
	goto j
b:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = k
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = l
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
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
	g = aK
	goto l
m:
	A = P
	goto n
o:
	if A != 0 {
		d = c
		goto a
	}
	if c&3 != 0 {
		d = c
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aN != 0 {
		d = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = aO&31 - 5
	goto p
q:
	switch Q {
	case 0:
	default:
		d = c
		goto a
	case 2:
		o = c
		goto u
	case 3:
		p = c
		goto x
	}
	goto r
s:
	S = 0
	aR = m.G1
	if aR == 2 {
		goto H
	}
	n = c
	U = S
I:
	aY = m.G1
	if aY == 2 {
		goto J
	}
	V = S
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	B = U
M:
	a7 = m.G1
	W = 0
	if base.B2i32(a7 == W)|base.B2i32(V == W) != 0 {
		goto N
	}
	X = n
O:
	ba = m.G1
	if ba == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bk = m.G1
	if bk == 1 {
		j = c
		k = 0
		goto b
	}
	C = Z
	goto t
H:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 8
	aV = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	aX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	n = aW
	U = aX
	goto I
Q:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = n
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = B
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	Z = 0
	goto e
J:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	V = a4
	goto K
L:
	a6 = *(*int32)(unsafe.Add(a, _consts[9]))
	B = a6
	goto M
N:
	m.StepsLeft = b - 1
	a8 = Fn7526(m, B, n)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto Q
	}
	X = a8
	goto O
P:
	Z = X
	goto e
v:
	D = 0
	bn = m.G1
	if bn == 2 {
		goto R
	}
	h = o
	aa = D
	ab = D
S:
	bv = m.G1
	if bv == 2 {
		goto T
	}
	ac = D
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	F = aa
	G = ab
W:
	bF = m.G1
	af = 0
	if base.B2i32(bF == af)|base.B2i32(ac == af) != 0 {
		goto X
	}
	ah = h
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = 1
	bS = m.G1
	if bS == aj {
		j = o
		k = aj
		goto b
	}
	I = ai
	goto w
R:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	bt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	h = bs
	aa = bu
	ab = bt
	goto S
aa:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ag
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	ai = 0
	goto f
T:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ac = bB
	goto U
V:
	bD = *(*int32)(unsafe.Add(a, _consts[26]))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad&8192 != 0 {
		goto ab
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ae = bE
ac:
	F = bD
	G = ae
	goto W
ab:
	ae = int32(uint32(ad)>>15) & 127
	goto ac
X:
	ag = 0
	m.StepsLeft = b - 1
	bG = Fn3058(m, h, F, ag, G)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto aa
	}
	ah = bG
	goto Y
Z:
	ai = ah
	goto f
y:
	q = 0
	bV = m.G1
	if bV == 2 {
		goto ad
	}
	e = p
	ak = q
	al = q
	am = q
ae:
	b4 = m.G1
	if b4 == 2 {
		goto af
	}
	s = q
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	u = ak
	i = al
	v = am
ai:
	cf = m.G1
	ap = 0
	if base.B2i32(cf == ap)|base.B2i32(s == ap) != 0 {
		goto aj
	}
	f = u
ak:
	ci = m.G1
	if ci == 0 {
		goto al
	}
	w = v
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
ao:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(s == 1) != 0 {
		goto ap
	}
c:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
ar:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(s == 2) != 0 {
		goto as
	}
	ar = e
at:
	cq = m.G1
	if cq == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cA = m.G1
	if cA == 1 {
		j = p
		k = 2
		goto b
	}
	at = as
	goto z
ad:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = b0
	ak = b3
	al = b1
	am = b2
	goto ae
d:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = L
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = K
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	as = 0
	goto g
af:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	s = ca
	goto ag
ah:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an&32768 == 0 {
		goto av
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+28)))
	t = cc
aw:
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	ce = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if 4 < uint32(t) {
		goto h
	}
	if uint32(t) <= 2 {
		goto h
	}
	ao = t<<3 + 20
ax:
	u = ao
	i = ce
	v = cd
	goto ai
av:
	t = int32(uint32(an)>>16) & 15
	goto aw
h:
	ao = 40
	goto ax
aj:
	m.StepsLeft = b - 1
	cg = Fn4432(m, v, 8, u)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		J = u
		K = v
		L = 0
		goto d
	}
	f = cg
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = i
	w = base.B2i32(i == 0)
	goto am
an:
	if w != 0 {
		goto c
	}
	if i&3 != 0 {
		goto c
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4436(m, f, i)
	a = m.M
	b = m.StepsLeft
	aq = 1
	cl = m.G1
	if cl == aq {
		J = f
		K = w
		L = aq
		goto d
	}
	goto c
aq:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 0
	goto ar
as:
	m.StepsLeft = b - 1
	co = Fn4715(m, f, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		J = f
		K = w
		L = 2
		goto d
	}
	ar = co
	goto at
au:
	as = ar
	goto g
A:
	m.StepsLeft = b - 1
	cC = Fn3046(m, l, d)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		j = d
		k = 3
		goto b
	}
	au = cC
	goto B
C:
	N = au
	goto D
E:
	m.StepsLeft = b - 1
	cG = Fn3046(m, l, N)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = N
		k = 4
		goto b
	}
	goto F
G:
	m.StepsLeft = b
	return 0
}
func Fn5701(m *base.Module, l0 int32) int32 {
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
	ac = Fn3095(m, i)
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
	ah = Fn3046(m, c, k)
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
	Fn5735(m, f, l, n)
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
	as = Fn3094(m, v, w)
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
func Fn5772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, H, I, J, K, L, c, N, O, P, Q, R, S, T, g, l int32
	var f, v, w, x, y, U, V, W, X, Y, Z, aa, h, ab, z, A int32
	var ac, B, ad, n, i, o, p, ae, C, af, ag, ah, ai, j, k, aj int32
	var D, ak, al, am, E, F, an, G, q, ao, ap, r, aq, ar, as, at int32
	var s, t, u, au, av, aw, ax, ay, az, d, aA, aB, aC int32
	e = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	g = l0
	l = l1
	f = l2
	v = e
	w = e
	x = e
	y = e
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	h = e
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	n = v
	i = w
	o = x
	p = y
g:
	ae = m.G1
	C = 0
	if base.B2i32(ae == C)|base.B2i32(h == C) != 0 {
		goto h
	}
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	j = g
	k = i
k:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	q = j
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	r = q
q:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
s:
	as = m.G1
	if as == 0 {
		goto t
	}
u:
	at = m.G1
	if at == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 28
	L = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = N
	l = O
	f = P
	v = T
	w = Q
	x = R
	y = S
	goto c
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = u
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 28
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
	h = aa
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = z + 4
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	B = z + 8
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	n = ac
	i = B
	o = ad
	p = A
	goto g
h:
	m.StepsLeft = b - 1
	Fn5748(m, g, n, o)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		s = g
		t = i
		u = 0
		goto a
	}
	goto i
j:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	j = ai
	k = ah
	goto k
l:
	m.StepsLeft = b - 1
	Fn5748(m, l, j, k)
	a = m.M
	b = m.StepsLeft
	D = 1
	ak = m.G1
	if ak == D {
		s = j
		t = k
		u = D
		goto a
	}
	goto m
n:
	am = *(*int32)(unsafe.Add(a, uint32(f+8)))
	E = *(*int32)(unsafe.Add(a, uint32(f+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F&32768 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(E+28)))
	G = an
x:
	q = base.B2i32(am == G)
	goto o
w:
	G = int32(uint32(F)>>16) & 15
	goto x
p:
	if q != 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, _consts[67]))
	r = ap
	goto q
r:
	m.StepsLeft = b - 1
	Fn3962(m, r, 16833203, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		s = r
		t = k
		u = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b
	return 0
}
func Fn5904(m *base.Module, l0 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[29]))
	o = a7
	p = ae ^ h - ae
	goto H
I:
	A = 1
	m.StepsLeft = b - 1
	a9 = Fn3221(m, o, A, A)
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
	br = Fn3278(m, c, 3)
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
	s = 3261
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
	bO = Fn4469(m, t)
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
	bR = Fn4122(m)
	a = m.M
	b = m.StepsLeft
	N = bR
	goto X
Y:
	m.StepsLeft = b - 1
	bT = Fn8096(m, s, H, L, I, 0, N)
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
func Fn5914(m *base.Module, l0 int32, l1 int32) int32 {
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
	bJ = Fn5911(m, d, k)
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
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = T
	aL = *(*int32)(unsafe.Add(a, _consts[69]))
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
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	bb = Fn4429(m, v, s, t, Y, u, G)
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
	Fn4430(m, e)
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
	Fn8400(m, c)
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
func Fn5961(m *base.Module, l0 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[29]))
	o = a7
	p = ae ^ h - ae
	goto H
I:
	A = 1
	m.StepsLeft = b - 1
	a9 = Fn3221(m, o, A, A)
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
	br = Fn3283(m, c, 3)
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
	s = 3261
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
	bO = Fn4469(m, t)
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
	bR = Fn4122(m)
	a = m.M
	b = m.StepsLeft
	N = bR
	goto X
Y:
	m.StepsLeft = b - 1
	bT = Fn8096(m, s, H, L, I, 0, N)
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
func Fn6204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	R = Fn5837(m, j, 88, 64)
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
func Fn6216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	R = Fn5837(m, j, 6, 64)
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
func Fn6219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Z = Fn5837(m, q, i, 36)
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
func Fn6299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, V, W, X, Y, Z, j, aa, ab, ac, ad, ae, k, d, z, e int32
	var H, af, ag, ah, ai, aj, ak, al, s, am, an, I, ao, l, J, ap int32
	var K, aq, L, ar, as, A, at, au, av, aw, ax, f, ay, az, aA, aB int32
	var aC, aD, n, B, t, c, N, O, aE, aF, aG, aH, aI, aJ, aK, g int32
	var aL, aM, o, P, aN, C, h, aO, Q, aP, aQ, aR, R, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, p, a0, a1, a2, a3, a4, a5, i, a6, a7, a8 int32
	var S, a9, ba, bb, bc, u, bd, be, v, bf, bg, w, bh, D, bi, T int32
	var E, F, U, bj, q, bk, bl, x, bm, G, bn, bo, bp, bq, br, bs int32
	var r, bt, bu, bv int32
	var bw, bx int64
	y = 0
	V = m.G1
	if V == 2 {
		goto h
	}
	k = l1
	d = l2
	z = l3
	e = l4
	H = y
i:
	af = m.G1
	if af == 2 {
		goto j
	}
	s = y
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	l = H
	J = y
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
o:
	aq = m.G1
	L = 0
	if base.B2i32(aq == L)|base.B2i32(s == L) != 0 {
		goto p
	}
q:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
s:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 2) != 0 {
		goto t
	}
f:
	bc = m.G1
	if bc == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
h:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = aa
	d = ab
	z = ac
	e = ad
	H = ae
	goto i
d:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = G
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	m.StepsLeft = b
	return
j:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = al
	goto k
l:
	an = m.G0
	I = an - 16
	m.G0 = I
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+241))))
	l = I
	J = base.B2i32(ao&1 == 0)
	goto m
n:
	if J != 0 {
		goto f
	}
	if l0 != 0 {
		goto w
	}
	K = 16858782
x:
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	goto o
w:
	K = l0
	goto x
p:
	m.StepsLeft = b - 1
	Fn6173(m, e, 16985691, l)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		G = 0
		goto d
	}
	goto q
r:
	A = 0
	at = m.G1
	if at == 2 {
		goto y
	}
	n = k
	B = d
	t = z
	c = e
	N = A
	O = A
z:
	aE = m.G1
	if aE == 2 {
		goto A
	}
	g = A
B:
	aL = m.G1
	if aL == 0 {
		goto C
	}
	C = N
	h = O
D:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(g == Q) != 0 {
		goto E
	}
F:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
H:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto I
	}
J:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
L:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	aZ = m.G1
	if aZ == 0 {
		goto Q
	}
g:
	S = 1
	a9 = m.G1
	if a9 == S {
		G = S
		goto d
	}
	goto s
y:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = ay
	B = az
	t = aA
	c = aB
	N = aD
	O = aC
	goto z
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = p
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = C
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 24
	goto g
A:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	g = aK
	goto B
C:
	aM = m.G0
	o = aM - 32
	m.G0 = o
	if n < 162 {
		goto R
	}
	P = 16847001
S:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aN
	C = o + 16
	h = o
	goto D
R:
	P = 16846344
	goto S
E:
	m.StepsLeft = b - 1
	Fn6173(m, c, 16975045, C)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		p = 0
		goto a
	}
	goto F
G:
	bw = *(*int64)(unsafe.Add(a, uint32(t)))
	bx = *(*int64)(unsafe.Add(a, uint32(t+8)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(h))) = bw
	goto H
I:
	m.StepsLeft = b - 1
	Fn6173(m, c, 16904034, h)
	a = m.M
	b = m.StepsLeft
	R = 1
	aS = m.G1
	if aS == R {
		p = R
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn6173(m, c, 16992110, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		p = 2
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn6300(m, n, B, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		p = 3
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn6173(m, c, 16975013, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		p = 4
		goto a
	}
	goto P
Q:
	m.G0 = h + 32
	goto g
t:
	m.StepsLeft = b - 1
	Fn6173(m, e, 17012018, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		G = 2
		goto d
	}
	goto f
u:
	switch k - 259 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	if k != 325 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = m.G0
	D = bh - 16
	m.G0 = D
	if w == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, _consts[48]))
	if bi != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn9834(m, w)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = D + 16
b:
	m.G0 = l + 16
	goto v
U:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(v) < 2 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v+20)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if !(5 <= uint32(bg)) {
	}
	m.StepsLeft = b - 1
	Fn4584(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
T:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < 2 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u+20)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if !(5 <= uint32(be)) {
	}
	m.StepsLeft = b - 1
	Fn4584(m, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	if T == 0 {
		goto W
	}
	q = T
X:
	if q == 0 {
		x = q
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, _consts[13]))
	if bk != 0 {
		x = q
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn4507(m, bl, w)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	bm = Fn4417(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, bm, w)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	F = 0
	if E == F {
		x = F
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(E+28)))
	if U == 0 {
		x = F
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U+12)))
	q = bj
	goto X
}
func Fn6383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ah = Fn6382(m, k, f, l, g)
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
	ak = *(*int32)(unsafe.Add(a, _consts[71]))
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
	p = 18067936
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
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	aF = *(*int32)(unsafe.Add(a, uint32(I+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+328)))
	w = aH
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn4443(m, w, t, u, p)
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
	Fn4436(m, e, c)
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
func Fn6447(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[8]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[71]))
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
	ar = Fn6385(m, g, L)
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
	av = *(*int32)(unsafe.Add(a, _consts[25]))
	r = av
	goto q
r:
	m.StepsLeft = b - 1
	Fn3962(m, r, 16853512, 0)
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
func Fn6515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ac = Fn6508(m, p, b, h)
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
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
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
		f = 18731348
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
	B = 18732892
I:
	f = B
	goto a
G:
	f = 18731344
	goto a
F:
	f = 18731340
	goto a
H:
	B = 18731276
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
	Fn3962(m, l, 16994977, k)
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
	ap = *(*int32)(unsafe.Add(a, _consts[25]))
	t = ap
	goto x
y:
	m.StepsLeft = c - 1
	Fn3962(m, t, 16996072, d)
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
func Fn6636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aG, aH, aI, aJ, aK, i, aL, aM, aN, aO, A, c, B, ac, aP int32
	var aQ, aR, aS, aT, aU, aV, g, aW, aX, j, aY, ad, ae, aZ, a0, a1 int32
	var a2, a3, k, a4, a5, a6, a7, C, l, n, af, a8, a9, ba, bb, bc int32
	var bd, be, D, bf, bg, ag, h, bh, ah, bi, bj, E, bk, F, bl, G int32
	var bm, bn, ai, bo, aj, ak, bp, bq, br, bs, bt, bu, o, bv, bw, bx int32
	var al, by, e, bz, bA, p, bB, bC, bD, bE, bF, bG, H, bH, bI, bJ int32
	var q, I, r, bK, bL, bM, bN, bO, bP, bQ, J, bR, am, bS, bT, bU int32
	var an, bV, bW, ao, bX, bY, bZ, b0, b1, b2, K, b3, b4, b5, ap, aq int32
	var b6, ar, b7, L, b8, b9, ca, s, cb, N, cc, cd, ce, cf, cg, O int32
	var ch, ci, cj, d, P, as, ck, cl, cm, cn, co, cp, cq, Q, cr, at int32
	var R, f, cs, ct, cu, au, av, cv, aw, cw, cx, S, cy, T, cz, cA int32
	var ax, cB, ay, t, cC, az, aA, cD, cE, cF, cG, cH, cI, U, cJ, cK int32
	var cL, aB, cM, V, cN, cO, W, cP, aC, cQ, cR, cS, cT, cU, X, cV int32
	var cW, cX, u, Y, Z, cY, cZ, c0, c1, c2, c3, c4, aa, c5, aD, c6 int32
	var c7, c8, aE, c9, da, aF, db, dc, dd, de, df, dg, ab, dh, di, dj int32
	var dk, dl, v, w, x, dm, dn, do, dp, dq, dr, y, ds, dt, du int32
	_, _ = bU, c8
	z = 0
	aG = m.G1
	if aG == 2 {
		goto l
	}
	A = l0
	c = l1
	B = z
	ac = z
m:
	aP = m.G1
	if aP == 2 {
		goto n
	}
	g = z
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	j = ac
q:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(g == ad) != 0 {
		goto r
	}
	e = j
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	p = B
u:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	ar = p
w:
	b7 = m.G1
	if b7 != 0 {
		goto x
	}
	L = base.B2i32(c == 0)
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	s = L
A:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	V = s
C:
	cN = m.G1
	if cN == 0 {
		goto D
	}
	W = V
E:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
a:
	dl = m.G1
	if dl == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = aL
	c = aO
	B = aM
	ac = aN
	goto m
b:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = x
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	m.StepsLeft = b
	return 0
n:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	g = aV
	goto o
p:
	aX = *(*int32)(unsafe.Add(a, _consts[72]))
	j = aX
	goto q
r:
	ae = 0
	aZ = m.G1
	if aZ == 2 {
		goto H
	}
	C = j
	l = 16864777
	n = 22
	af = ae
I:
	a8 = m.G1
	if a8 == 2 {
		goto J
	}
	D = ae
K:
	bf = m.G1
	if bf == 0 {
		goto L
	}
	h = af
M:
	bh = m.G1
	ah = 0
	if base.B2i32(bh == ah)|base.B2i32(D == ah) != 0 {
		goto N
	}
	E = l
O:
	bk = m.G1
	if bk == 0 {
		goto P
	}
	F = E
Q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(D == 1) != 0 {
		goto R
	}
	ai = n
S:
	bo = m.G1
	if bo == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = m.G1
	if by == 1 {
		v = B
		w = j
		x = 0
		goto b
	}
	e = al
	goto s
H:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	C = a4
	l = a7
	n = a5
	af = a6
	goto I
e:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ak
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	al = 0
	goto d
J:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	D = be
	goto K
L:
	bg = m.G0
	ag = bg - 16
	m.G0 = ag
	h = ag
	goto M
N:
	m.StepsLeft = b - 1
	bi = Fn7512(m, l, n)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		aj = l
		ak = 0
		goto e
	}
	E = bi
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	F = h + 12
	goto Q
R:
	G = 1
	m.StepsLeft = b - 1
	bm = Fn6056(m, G, F, C)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == G {
		aj = F
		ak = G
		goto e
	}
	ai = bm
	goto S
T:
	m.G0 = h + 16
	al = ai
	goto d
t:
	bA = *(*int32)(unsafe.Add(a, _consts[73]))
	p = bA
	goto u
v:
	bC = m.G1
	if bC == 2 {
		goto U
	}
	q = e
	I = p
	r = c
V:
	bK = m.G1
	if bK == 2 {
		goto W
	}
	J = 0
X:
	bR = m.G1
	am = 0
	if base.B2i32(bR == am)|base.B2i32(J == am) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(J == 1) != 0 {
		goto aa
	}
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	b6 = m.G1
	if b6 == aq {
		v = p
		w = e
		x = aq
		goto b
	}
	ar = ap
	goto w
U:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	bI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	q = bH
	I = bI
	r = bJ
	goto V
g:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ao
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = r
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	ap = 0
	goto f
W:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	J = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8467(m, q)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		ao = 0
		goto g
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	bU = Fn8470(m, q, I, r)
	a = m.M
	b = m.StepsLeft
	an = 1
	bV = m.G1
	if bV == an {
		ao = an
		goto g
	}
	goto ab
ac:
	ap = r
	goto f
x:
	L = ar
	goto y
z:
	if L != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b9&8 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, _consts[73]))
	s = ca
	goto A
B:
	N = 0
	cc = m.G1
	if cc == 2 {
		goto ad
	}
	d = c
	P = s
	as = N
ae:
	ck = m.G1
	if ck == 2 {
		goto af
	}
	Q = N
ag:
	cr = m.G1
	if cr == 0 {
		goto ah
	}
	R = N
	f = as
ai:
	cs = m.G1
	ct = m.G1
	if ct != 0 {
		goto aj
	}
	if R != 0 {
		t = f
		goto c
	}
	if d&3 != 0 {
		t = f
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	au = base.B2i32(cu&30 != 2)
ak:
	if au != 0 {
		goto al
	}
	av = 1
am:
	if av != 0 {
		goto an
	}
	T = d
ao:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(Q == 1) != 0 {
		goto ap
	}
	ay = f
aq:
	t = ay
c:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cM = m.G1
	if cM == 1 {
		v = s
		w = e
		x = 2
		goto b
	}
	V = aB
	goto C
ad:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d = ch
	P = ci
	as = cj
	goto ae
i:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aA
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(U))) = az
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = f
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	aB = 0
	goto h
af:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	Q = cq
	goto ag
ah:
	at = 0
	R = base.B2i32(d == at)
	f = at
	goto ai
aj:
	au = R
	goto ak
al:
	av = cs
	goto am
an:
	cv = m.G1
	aw = 0
	if base.B2i32(cv == aw)|base.B2i32(Q == aw) != 0 {
		goto as
	}
	S = d
at:
	cy = m.G1
	if cy|S == 0 {
		t = f
		goto c
	}
	T = S
	goto ao
as:
	m.StepsLeft = b - 1
	cw = Fn8447(m, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		az = d
		aA = 0
		goto i
	}
	S = cw
	goto at
ap:
	m.StepsLeft = b - 1
	cA = Fn8477(m, T, P)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cB = m.G1
	if cB == ax {
		az = T
		aA = ax
		goto i
	}
	ay = cA
	goto aq
ar:
	aB = t
	goto h
D:
	if V != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[73]))
	W = cO
	goto E
F:
	aC = 2
	cQ = m.G1
	if cQ == aC {
		goto au
	}
	u = c
	Y = W
	Z = aC
av:
	cY = m.G1
	if cY == 2 {
		goto aw
	}
	aa = 0
ax:
	c5 = m.G1
	aD = 0
	if base.B2i32(c5 == aD)|base.B2i32(aa == aD) != 0 {
		goto ay
	}
az:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aa == 1) != 0 {
		goto aA
	}
aB:
	da = m.G1
	if da == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dk = m.G1
	if dk == 1 {
		v = W
		w = e
		x = 3
		goto b
	}
	goto a
au:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	cW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	u = cV
	Y = cW
	Z = cX
	goto av
k:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aF
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = u
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Z
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	goto j
aw:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aa = c4
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn8467(m, u)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aF = 0
		goto k
	}
	goto az
aA:
	m.StepsLeft = b - 1
	c8 = Fn8470(m, u, Y, Z)
	a = m.M
	b = m.StepsLeft
	aE = 1
	c9 = m.G1
	if c9 == aE {
		aF = aE
		goto k
	}
	goto aB
G:
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	m.StepsLeft = b
	return 0
}
func Fn6656(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, D, E, F, G, H, e, I, J, K, L, f, n, o, p, N int32
	var O, P, Q, R, S, T, q, U, V, r, W, i, b, X, s, t int32
	var Y, Z, aa, u, v, w, x, ab, ac, y, z, g, j, ad, A, ae int32
	var af, k, ag, ah, B, C, l, ai, aj, ak, al, am, an, ao, h, ap int32
	var aq, ar int32
	d = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	f = l0
	n = d
	o = d
	p = d
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	q = d
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	i = n
	b = p
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	g = i
	j = o
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(q == A) != 0 {
		goto j
	}
	k = g
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	C = k
m:
	l = C
a:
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
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = I
	n = J
	o = L
	p = K
	goto c
o:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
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
	q = T
	goto e
f:
	V = m.G0
	r = V - 16
	m.G0 = r
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	i = W
	b = r
	goto g
h:
	if i == 0 {
		goto p
	}
q:
	u = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if u == 10 {
		goto r
	}
	v = u
s:
	l = v
	goto a
t:
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	if w != 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	ab = *(*int32)(unsafe.Add(a, uint32(x+28)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	y = ac
v:
	z = *(*int32)(unsafe.Add(a, uint32(y+288)))
	if z == 0 {
		l = 0
		goto a
	}
	g = b + 4
	j = z
	goto i
p:
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(t+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(t+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	if Y != aa {
		goto t
	}
	goto q
r:
	v = 0
	goto s
u:
	y = w
	goto v
j:
	m.StepsLeft = c - 1
	ae = Fn7433(m, j, f, g)
	a = m.M
	c = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto o
	}
	k = ae
	goto k
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto w
	}
	B = 0
x:
	C = B
	goto m
w:
	B = ah
	goto x
n:
	m.G0 = b + 16
	m.StepsLeft = c
	return l
}
func Fn6657(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, S, T, U, V, d, W, X, Y, Z, aa, h, i, v, w int32
	var x, ab, ac, ad, ae, af, ag, ah, k, ai, aj, l, y, z, ak, al int32
	var A, B, am, e, j, n, an, C, ao, D, o, ap, aq, ar, as, at int32
	var E, au, av, p, q, aw, ax, ay, az, aA, aB, aC, r, aD, F, aE int32
	var aF, s, aG, aH, G, aI, c, aJ, H, I, aK, aL, aM, aN, aO, aP int32
	var J, aQ, aR, aS, K, aT, t, aU, u, aV, aW, L, aX, aY, aZ, N int32
	var O, a0, a1, a2, P, Q, a3, a4, a5, a6, a7, a8, f, a9, ba, bb int32
	_ = aW
	g = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	h = l0
	i = l1
	v = g
	w = g
	x = g
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	k = g
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	e = v
	j = w
	n = x
j:
	an = m.G1
	if e != 0 {
		goto k
	}
	C = 1
l:
	if C != 0 {
		goto m
	}
	u = e
n:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
e:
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
	i = aa
	v = X
	w = Y
	x = Z
	goto f
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Q
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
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
	aj = m.G0
	l = aj - 16
	m.G0 = l
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	if y != 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	ak = *(*int32)(unsafe.Add(a, uint32(z+28)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	A = al
t:
	B = A + 288
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	e = am
	j = l
	n = B
	goto j
s:
	A = y
	goto t
k:
	C = an
	goto l
m:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(k == D) != 0 {
		goto u
	}
	t = e
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
x:
	u = t
	goto n
u:
	o = 0
	ap = m.G1
	if ap == 2 {
		goto y
	}
	p = o
	q = o
z:
	aw = m.G1
	if aw == 2 {
		goto A
	}
	r = o
B:
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(r == F) != 0 {
		goto C
	}
	s = q
D:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
	c = p
F:
	aJ = m.G1
	if aJ == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
		P = e
		Q = 0
		goto a
	}
	t = K
	goto v
y:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	av = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = au
	q = av
	goto z
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	K = 0
	goto b
A:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	r = aC
	goto B
C:
	m.StepsLeft = b - 1
	aE = Fn4561(m, 48)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		H = q
		I = 0
		goto c
	}
	s = aE
	goto D
E:
	m.StepsLeft = b - 1
	aH = Fn4561(m, 24)
	a = m.M
	b = m.StepsLeft
	G = 1
	aI = m.G1
	if aI == G {
		H = s
		I = G
		goto c
	}
	c = aH
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 18076176
	*(*int64)(unsafe.Add(a, uint32(c))) = 770
	K = c
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	goto x
o:
	m.StepsLeft = b - 1
	aW = Fn7436(m, u, h, i)
	a = m.M
	b = m.StepsLeft
	L = 1
	aX = m.G1
	if aX == L {
		P = u
		Q = L
		goto a
	}
	goto p
q:
	aZ = *(*int32)(unsafe.Add(a, _consts[11]))
	if aZ == 0 {
		goto H
	}
d:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = i
I:
	m.G0 = j + 16
	goto r
H:
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(O+16)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+32)))
	if a0 != a2 {
		goto I
	}
	goto d
	goto d
}
func Fn6758(m *base.Module, l0 int32) int32 {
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
	W = base.B2i32(e != 18069576)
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
	if s == 18069476 {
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
	Fn3988(m, e, 18069476)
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
	a6 = Fn6744(m, d, 16, f)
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
	bb = Fn3243(m, d, w, 4, 0, 66)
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
	Fn9814(m, d, 16)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	bf = Fn6745(m, 18069540, f, x)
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
	Fn4436(m, u, h)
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
	Fn3989(m, o, 16847552)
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
func Fn6795(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = Fn6821(m, e, h)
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
	at = Fn6821(m, h, j)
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
func Fn6889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aP = Fn5881(m, g, k, 3697)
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
	aW = Fn3290(m, c, k)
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
	a0 = Fn5912(m, h, k)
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
	bh = Fn6856(m, i, t, 3844)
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
	Fn8570(m, u, 0, ab)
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
	bo = *(*int32)(unsafe.Add(a, _consts[15]))
	L = bo
	goto t
u:
	m.StepsLeft = b - 1
	Fn3962(m, L, 16829066, 0)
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
func Fn6896(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, a3, a4, a5, a6, a7, Z, a8, a9, ba, j, aa, ab, bb, bc, bd int32
	var be, bf, bg, bh, g, bi, ax, ay, bj, bk, bl, bm, bn, ac, bo, bp int32
	var bq, I, ad, az, br, bs, bt, bu, bv, bw, bx, aA, by, bz, ae, bA int32
	var aB, bB, bC, aC, bD, bE, bF, bG, bH, bI, bJ, af, bK, bL, bM, aD int32
	var bN, e, bO, bP, J, bQ, ag, bR, bS, bT, bU, bV, ah, bW, bX, bY int32
	var K, L, z, bZ, b0, b1, b2, b3, b4, b5, h, b6, aE, ai, b7, b8 int32
	var N, b9, ca, aF, cb, c, cc, cd, A, ce, aG, cf, cg, ch, aH, x int32
	var ci, cj, aj, ck, aI, aJ, O, cl, cm, cn, P, co, B, ak, cp, cq int32
	var cr, C, cs, ct, al, cu, cv, cw, am, cx, aK, aL, aM, cy, cz, cA int32
	var aN, Q, cB, k, l, n, o, cC, cD, cE, cF, cG, cH, an, cI, cJ int32
	var cK, aO, aP, cL, f, cM, aQ, cN, cO, cP, cQ, R, cR, ao, cS, cT int32
	var cU, cV, cW, ap, cX, cY, cZ, S, T, D, c0, c1, c2, c3, c4, c5 int32
	var c6, i, c7, aR, aq, c8, c9, U, da, db, aS, dc, d, dd, de, E int32
	var df, aT, dg, dh, di, aU, y, dj, dk, ar, dl, aV, aW, V, dm, dn int32
	var do, W, dp, F, as, dq, dr, ds, G, dt, du, at, dv, dw, dx, au int32
	var dy, aX, aY, aZ, dz, dA, dB, a0, X, dC, p, q, r, s, dD, dE int32
	var dF, dG, dH, dI, av, dJ, dK, dL, a1, dM, H, dN, dO, dP, dQ, dR int32
	var dS, dT, a2, dU, dV, dW, t, u, v, w, dX, dY, dZ, d0, d1, d2 int32
	var aw, d3, d4, d5 int32
	_, _, _, _ = cN, dO, dR, dU
	Y = 0
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	j = l0
	aa = Y
	ab = Y
j:
	bb = m.G1
	if bb == 2 {
		goto k
	}
	g = Y
l:
	bi = m.G1
	ax = 0
	if base.B2i32(bi == ax)|base.B2i32(g == ax) != 0 {
		goto m
	}
	e = ab
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	J = aa
p:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	f = J
r:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
t:
	cP = m.G1
	if cP == 0 {
		goto u
	}
	R = j
v:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
	H = R
x:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 4) != 0 {
		goto y
	}
z:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 5) != 0 {
		goto A
	}
B:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 6) != 0 {
		goto C
	}
D:
	dW = m.G1
	if dW == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	j = a8
	aa = ba
	ab = a9
	goto j
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = w
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = t
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = v
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	m.StepsLeft = b
	return 0
k:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	g = bh
	goto l
m:
	ay = 0
	bj = m.G1
	if bj == 2 {
		goto F
	}
	I = 16975099
	ad = 1
	az = ay
G:
	br = m.G1
	if br == 2 {
		goto H
	}
	aA = ay
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	ae = az
K:
	bA = m.G1
	aB = 0
	if base.B2i32(bA == aB)|base.B2i32(aA == aB) != 0 {
		goto L
	}
	aC = I
M:
	bD = m.G1
	if bD == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = m.G1
	if bN == 1 {
		t = j
		u = aa
		v = ab
		w = 0
		goto a
	}
	e = aD
	goto n
F:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(ac)))
	bp = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	I = bo
	ad = bp
	az = bq
	goto G
O:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = I
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	aD = 0
	goto f
H:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aA = bx
	goto I
J:
	bz = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = bz
	goto K
L:
	m.StepsLeft = b - 1
	bB = Fn7521(m, ae, I, ad, 2)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto O
	}
	aC = bB
	goto M
N:
	aD = aC
	goto f
o:
	bP = *(*int32)(unsafe.Add(a, uint32(j+12)))
	J = bP
	goto p
q:
	ag = 0
	bR = m.G1
	if bR == 2 {
		goto P
	}
	K = J
	L = ag
	z = ag
Q:
	bZ = m.G1
	if bZ == 2 {
		goto R
	}
	h = ag
S:
	b6 = m.G1
	aE = 0
	if base.B2i32(b6 == aE)|base.B2i32(h == aE) != 0 {
		goto T
	}
	N = K
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(h == 1) != 0 {
		goto V
	}
	c = N
W:
	cc = m.G1
	if cc == 0 {
		goto X
	}
	A = L
Y:
	ce = m.G1
	if A != 0 {
		goto Z
	}
	aG = 1
aa:
	if aG != 0 {
		goto ab
	}
	x = A
ac:
	ci = m.G1
	if ci == 0 {
		goto ad
	}
	aj = z
ae:
	ck = m.G1
	if ck|aj == 0 {
		goto af
	}
	O = aj
ag:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 3) != 0 {
		goto ah
	}
	P = x
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
	B = P
	ak = O
ak:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 4) != 0 {
		goto al
	}
	C = ak
am:
	cs = m.G1
	if cs == 0 {
		goto an
	}
	al = B
ao:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 5) != 0 {
		goto ap
	}
	am = al
aq:
	cx = m.G1
	if am != 0 {
		goto ar
	}
	aK = 1
as:
	if aK == 0 {
		Q = c
		goto d
	}
	aL = am
	aM = C
at:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 6) != 0 {
		goto au
	}
	aN = c
av:
	Q = aN
d:
	cB = m.G1
	if cB == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = 1
	cL = m.G1
	if cL == aP {
		t = j
		u = J
		v = e
		w = aP
		goto a
	}
	f = aO
	goto r
P:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	bX = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	K = bW
	L = bY
	z = bX
	goto Q
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = o
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = n
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	aO = 0
	goto g
R:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	h = b5
	goto S
T:
	ai = 0
	m.StepsLeft = b - 1
	b7 = Fn8681(m, K, 2865, ai, ai)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = K
		l = L
		n = z
		o = ai
		goto b
	}
	N = b7
	goto U
V:
	m.StepsLeft = b - 1
	ca = Fn7555(m, N)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cb = m.G1
	if cb == aF {
		k = N
		l = L
		n = z
		o = aF
		goto b
	}
	c = ca
	goto W
X:
	m.StepsLeft = b - 1
	cd = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	A = cd
	goto Y
Z:
	aG = ce
	goto aa
ab:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 2) != 0 {
		goto ax
	}
	aH = A
ay:
	x = aH
	goto ac
ax:
	m.StepsLeft = b - 1
	cg = Fn3586(m)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		k = c
		l = A
		n = z
		o = 2
		goto b
	}
	aH = cg
	goto ay
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(x+12)))
	aj = base.B2i32(cj != 1)
	goto ae
af:
	m.StepsLeft = b - 1
	aI = Fn3534(m, x)
	a = m.M
	b = m.StepsLeft
	aJ = base.B2i32(aI == 0)
	if aI == 0 {
		B = x
		ak = aJ
		goto ak
	}
	O = aJ
	goto ag
ah:
	m.StepsLeft = b - 1
	cm = Fn7511(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = c
		l = x
		n = O
		o = 3
		goto b
	}
	P = cm
	goto ai
aj:
	if P == 0 {
		aL = P
		aM = O
		goto at
	}
	Q = c
	goto d
al:
	m.StepsLeft = b - 1
	cq = Fn3539(m, c)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = c
		l = B
		n = ak
		o = 4
		goto b
	}
	C = cq
	goto am
an:
	ct = base.B2i32(B == C)
	if B == C {
		Q = c
		goto d
	}
	al = ct
	goto ao
ap:
	m.StepsLeft = b - 1
	cv = Fn7511(m, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		k = c
		l = al
		n = C
		o = 5
		goto b
	}
	am = cv
	goto aq
ar:
	aK = cx
	goto as
au:
	m.StepsLeft = b - 1
	cz = Fn7628(m, c)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = c
		l = aL
		n = aM
		o = 6
		goto b
	}
	aN = cz
	goto av
aw:
	aO = Q
	goto g
s:
	aQ = 1
	m.StepsLeft = b - 1
	cN = Fn7534(m, f, 16951262, aQ)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == aQ {
		t = j
		u = f
		v = e
		w = 2
		goto a
	}
	goto t
u:
	cQ = *(*int32)(unsafe.Add(a, uint32(j+16)))
	R = cQ
	goto v
w:
	ao = 0
	cS = m.G1
	if cS == 2 {
		goto az
	}
	S = R
	T = ao
	D = ao
aA:
	c0 = m.G1
	if c0 == 2 {
		goto aB
	}
	i = ao
aC:
	c7 = m.G1
	aR = 0
	if base.B2i32(c7 == aR)|base.B2i32(i == aR) != 0 {
		goto aD
	}
	U = S
aE:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(i == 1) != 0 {
		goto aF
	}
	d = U
aG:
	dd = m.G1
	if dd == 0 {
		goto aH
	}
	E = T
aI:
	df = m.G1
	if E != 0 {
		goto aJ
	}
	aT = 1
aK:
	if aT != 0 {
		goto aL
	}
	y = E
aM:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
	ar = D
aO:
	dl = m.G1
	if dl|ar == 0 {
		goto aP
	}
	V = ar
aQ:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 3) != 0 {
		goto aR
	}
	W = y
aS:
	dp = m.G1
	if dp == 0 {
		goto aT
	}
	F = W
	as = V
aU:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(i == 4) != 0 {
		goto aV
	}
	G = as
aW:
	dt = m.G1
	if dt == 0 {
		goto aX
	}
	at = F
aY:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 5) != 0 {
		goto aZ
	}
	au = at
a0:
	dy = m.G1
	if au != 0 {
		goto a1
	}
	aX = 1
a2:
	if aX == 0 {
		X = d
		goto e
	}
	aY = au
	aZ = G
a3:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 6) != 0 {
		goto a4
	}
	a0 = d
a5:
	X = a0
e:
	dC = m.G1
	if dC == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		t = R
		u = f
		v = e
		w = 3
		goto a
	}
	H = a1
	goto x
az:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	S = cX
	T = cZ
	D = cY
	goto aA
c:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = s
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(av))) = p
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = r
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	a1 = 0
	goto h
aB:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	i = c6
	goto aC
aD:
	aq = 0
	m.StepsLeft = b - 1
	c8 = Fn8681(m, S, 2865, aq, aq)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		p = S
		q = T
		r = D
		s = aq
		goto c
	}
	U = c8
	goto aE
aF:
	m.StepsLeft = b - 1
	db = Fn7555(m, U)
	a = m.M
	b = m.StepsLeft
	aS = 1
	dc = m.G1
	if dc == aS {
		p = U
		q = T
		r = D
		s = aS
		goto c
	}
	d = db
	goto aG
aH:
	m.StepsLeft = b - 1
	de = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	E = de
	goto aI
aJ:
	aT = df
	goto aK
aL:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(i == 2) != 0 {
		goto a7
	}
	aU = E
a8:
	y = aU
	goto aM
a7:
	m.StepsLeft = b - 1
	dh = Fn3586(m)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		p = d
		q = E
		r = D
		s = 2
		goto c
	}
	aU = dh
	goto a8
aN:
	dk = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ar = base.B2i32(dk != 1)
	goto aO
aP:
	m.StepsLeft = b - 1
	aV = Fn3534(m, y)
	a = m.M
	b = m.StepsLeft
	aW = base.B2i32(aV == 0)
	if aV == 0 {
		F = y
		as = aW
		goto aU
	}
	V = aW
	goto aQ
aR:
	m.StepsLeft = b - 1
	dn = Fn7511(m, d)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		p = d
		q = y
		r = V
		s = 3
		goto c
	}
	W = dn
	goto aS
aT:
	if W == 0 {
		aY = W
		aZ = V
		goto a3
	}
	X = d
	goto e
aV:
	m.StepsLeft = b - 1
	dr = Fn3539(m, d)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		p = d
		q = F
		r = as
		s = 4
		goto c
	}
	G = dr
	goto aW
aX:
	du = base.B2i32(F == G)
	if F == G {
		X = d
		goto e
	}
	at = du
	goto aY
aZ:
	m.StepsLeft = b - 1
	dw = Fn7511(m, d)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		p = d
		q = at
		r = G
		s = 5
		goto c
	}
	au = dw
	goto a0
a1:
	aX = dy
	goto a2
a4:
	m.StepsLeft = b - 1
	dA = Fn7628(m, d)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		p = d
		q = aY
		r = aZ
		s = 6
		goto c
	}
	a0 = dA
	goto a5
a6:
	a1 = X
	goto h
y:
	m.StepsLeft = b - 1
	dO = Fn7605(m, f, H)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		t = H
		u = f
		v = e
		w = 4
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	dR = Fn7605(m, e, f)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		t = H
		u = f
		v = e
		w = 5
		goto a
	}
	goto B
C:
	a2 = 1
	m.StepsLeft = b - 1
	dU = Fn7534(m, e, 16975013, a2)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == a2 {
		t = H
		u = f
		v = e
		w = 6
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return e
}
func Fn6986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ap, aq, ar, as, at, q, au, av, aw, Q, d, w, ax, ay, az int32
	var aA, aB, aC, aD, r, aE, aF, R, j, aG, S, x, aH, aI, aJ, aK int32
	var aL, T, aM, aN, y, U, aO, aP, aQ, aR, aS, aT, aU, V, aV, aW int32
	var W, aX, f, X, aY, Y, Z, aZ, a0, a1, a2, z, a3, aa, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, ab, bd, be, bf, bg, bh, s, bi, bj int32
	var ac, bk, bl, bm, bn, bo, A, bp, bq, c, ad, br, bs, bt, bu, bv int32
	var bw, bx, g, by, B, bz, bA, ae, af, C, bB, ag, bC, bD, ah, bE int32
	var bF, h, bG, bH, ai, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, aj, bR int32
	var bS, ak, bT, k, l, bU, bV, bW, bX, bY, bZ, D, b0, b1, b2, al int32
	var b3, b4, b5, t, b6, b7, b8, E, b9, F, G, H, ca, cb, cc, cd int32
	var ce, cf, u, cg, ch, ci int32
	var cj, I, v, ck, e, cl, cm, J, K, cn, L, N, am, co, n, i float64
	var o, p, O float64
	var an, ao int64
	P = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	Q = l0
	d = l1
	w = P
	I = float64(0)
h:
	ax = m.G1
	if ax == 2 {
		goto i
	}
	r = P
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	j = Q
l:
	aG = m.G1
	S = 0
	if base.B2i32(aG == S)|base.B2i32(r == S) != 0 {
		goto m
	}
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	s = w
	v = I
p:
	bi = m.G1
	if s&base.B2i32(bi == 0) != 0 {
		E = d
		p = v
		goto d
	}
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	o = v
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	t = d
t:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(r == 2) != 0 {
		goto u
	}
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	E = t
	p = o
d:
	b9 = m.G1
	if b9 == 0 {
		goto x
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
	q = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cj = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	Q = au
	d = av
	w = aw
	I = cj
	goto h
c:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = H
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = G
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 20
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
	r = aD
	goto j
k:
	aF = m.G0
	R = aF - 16
	m.G0 = R
	j = R
	goto l
m:
	x = 0
	aH = m.G1
	if aH == 2 {
		goto y
	}
	y = 16803862
	U = x
z:
	aO = m.G1
	if aO == 2 {
		goto A
	}
	V = x
B:
	aV = m.G1
	if aV == 0 {
		goto C
	}
	f = U
	X = x
D:
	aY = m.G1
	if aY == 0 {
		goto E
	}
	z = y
F:
	a3 = m.G1
	aa = 0
	if base.B2i32(a3 == aa)|base.B2i32(V == aa) != 0 {
		goto G
	}
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
e:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
f:
	bg = m.G1
	if bg == 1 {
		F = d
		G = w
		O = I
		H = 0
		goto c
	}
	goto n
y:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	aN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	y = aM
	U = aN
	goto z
K:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = f
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
	goto f
A:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	V = aU
	goto B
C:
	aW = m.G0
	W = aW - 16
	m.G0 = W
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	f = W
	X = aX
	goto D
E:
	if X != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	if aZ == a1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	a2 = *(*int32)(unsafe.Add(a, _consts[75]))
	z = a2
	goto F
G:
	m.StepsLeft = b - 1
	Fn3962(m, z, 16819443, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto K
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = f + 16
	goto f
o:
	s = base.B2i32(d == 2)
	v = float64(0)
	goto p
q:
	ac = 0
	bk = m.G1
	if bk == 2 {
		goto L
	}
	c = d
	ad = ac
	e = float64(0)
M:
	br = m.G1
	if br == 2 {
		goto N
	}
	g = ac
O:
	by = m.G1
	if by != 0 {
		goto P
	}
	B = base.B2i32(c == 0)
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	C = B
S:
	bB = m.G1
	ag = 0
	if base.B2i32(bB == ag)|base.B2i32(g == ag) != 0 {
		goto T
	}
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	ah = C
W:
	bE = m.G1
	if bE == 0 {
		goto X
	}
	h = ah
Y:
	bG = m.G1
	if bG == 0 {
		goto Z
	}
aa:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
	J = e
ac:
	bJ = m.G1
	if bJ == 0 {
		goto ad
	}
	K = J
ae:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
	L = K
ag:
	bM = m.G1
	if bM == 0 {
		goto ah
	}
	N = L
ai:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 3) != 0 {
		goto aj
	}
ak:
	bP = m.G1
	if bP == 0 {
		goto al
	}
	am = N
am:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 4) != 0 {
		goto an
	}
	ak = c
ao:
	bT = m.G1
	if bT == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = 1
	b3 = m.G1
	if b3 == al {
		F = d
		G = s
		O = v
		H = al
		goto c
	}
	o = i
	goto r
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ck = *(*float64)(unsafe.Add(a, uint32(A)+8))
	c = bp
	ad = bq
	e = ck
	goto M
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = l
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*float64)(unsafe.Add(a, uint32(D)+8)) = n
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	i = float64(0)
	goto a
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto O
P:
	B = ad
	goto Q
R:
	if B == 0 {
		goto aq
	}
ar:
	ae = 0
	af = base.B2i32(c&1 == ae)
	if af == ae {
		goto as
	}
	C = af
	goto S
aq:
	bA = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		ah = bA
		goto W
	}
	goto ar
as:
	i = base.F64_convert_i32_s(c >> 1)
	goto a
T:
	m.StepsLeft = b - 1
	Fn4005(m, c, 16798824)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = C
		n = e
		l = 0
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	h = bF&31 - 4
	goto Y
Z:
	switch h {
	case 0:
		goto at
	case 1:
		N = e
		goto ai
	default:
		am = e
		goto am
	case 6:
	case 11:
		K = e
		goto ae
	}
	goto aa
at:
	cl = *(*float64)(unsafe.Add(a, uint32(c+12)))
	i = cl
	goto a
ab:
	m.StepsLeft = b - 1
	cm = Fn3269(m, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bI = m.G1
	if bI == ai {
		k = h
		n = e
		l = ai
		goto b
	}
	J = cm
	goto ac
ad:
	i = J
	goto a
af:
	m.StepsLeft = b - 1
	cn = Fn6084(m, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		k = h
		n = K
		l = 2
		goto b
	}
	L = cn
	goto ag
ah:
	i = L
	goto a
aj:
	m.StepsLeft = b - 1
	Fn4005(m, c, 16798824)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		k = h
		n = N
		l = 3
		goto b
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aj = 4
	m.StepsLeft = b - 1
	bR = Fn6063(m, c, aj, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		k = h
		n = am
		l = aj
		goto b
	}
	ak = bR
	goto ao
ap:
	co = *(*float64)(unsafe.Add(a, uint32(ak+12)))
	i = co
	goto a
s:
	if base.F64_gt(o, float64(0)) != 0 {
		E = d
		p = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	b5 = *(*int32)(unsafe.Add(a, _consts[25]))
	t = b5
	goto t
u:
	m.StepsLeft = b - 1
	Fn3962(m, t, 16994561, j)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		F = t
		G = s
		O = o
		H = 2
		goto c
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if base.F64_le(p, float64(0)) != 0 {
		goto au
	}
	an = base.I64_trunc_sat_f64_u(base.F64_mul(p, float64(1e+09)))
av:
	if base.F64_ge(p, float64(9.223372036854776e+18)) != 0 {
		goto aw
	}
	ao = an
ax:
	*(*int64)(unsafe.Add(a, _consts[74])) = ao
	m.G0 = j + 16
	m.StepsLeft = b
	return E
au:
	an = 0
	goto av
aw:
	ao = -1
	goto ax
}
func Fn7079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, L, N, O, P, c, Q, R, S, T, U, V, W, t, j int32
	var k, u, v, w, x, X, Y, Z, aa, ab, ac, ad, q, ae, af, y int32
	var d, z, f, A, B, C, ag, D, ah, l, g, n, ai, E, F, aj int32
	var ak, o, al, p, am, r, an, ao, h, ap, G, aq, H, s, ar, I int32
	var J, as, at, au, av, aw, ax, e, ay, az, aA int32
	i = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	t = l0
	j = l1
	k = l2
	u = l3
	v = i
	w = i
	x = i
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	q = i
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	d = t
	z = u
h:
	f = z
	A = v
	B = w
	C = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = m.G1
	if ag == 0 {
		goto j
	}
	l = A
	g = B
	n = C
k:
	ai = m.G1
	E = 0
	if base.B2i32(ai == E)|base.B2i32(q == E) != 0 {
		goto l
	}
	o = l
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	p = o
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	h = p
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
s:
	aq = m.G1
	if aq != 0 {
		goto t
	}
	H = 0
u:
	s = H
a:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 28
	P = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = Q
	j = W
	k = R
	u = S
	v = T
	w = U
	x = V
	goto d
b:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = J
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 28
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
	q = ad
	goto f
g:
	af = m.G0
	y = af - 16
	m.G0 = y
	d = y
	z = -208
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	l = d + 12
	g = ah
	n = D
	goto k
l:
	F = 1
	m.StepsLeft = b - 1
	aj = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l, F, k)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == F {
		I = l
		J = 0
		goto b
	}
	o = aj
	goto m
n:
	if o != 0 {
		s = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	p = d + 12
	goto o
p:
	r = 1
	m.StepsLeft = b - 1
	an = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, p, r, k)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == r {
		I = p
		J = r
		goto b
	}
	h = an
	goto q
r:
	if h != 0 {
		s = h
		goto a
	}
	G = f + 8
	if G != 0 {
		f = G
		A = h
		B = g
		C = n
		goto i
	}
	goto s
t:
	H = h
	goto u
v:
	m.G0 = d + 16
	m.StepsLeft = b
	return s
}
func Fn7210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, A, B, C, D, E, c, F, G, H, I, i, d, n, j, J int32
	var e, K, L, N, O, P, Q, R, k, S, o, T, U, V, W, X int32
	var Y, Z, f, aa, ab, ac, ad, ae, af, ag, ah, p, ai, aj, q, ak int32
	var al, am, an, ao, ap, r, aq, ar, as, at, au, s, av, g, aw, ax int32
	var t, u, ay, az, v, aA, w, x, aB, y, z, aC, aD, aE, aF, aG int32
	var aH, h, aI, aJ, aK int32
	l = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	i = l0
	d = l1
	n = l2
	j = l
d:
	J = m.G1
	if J != 0 {
		goto e
	}
	e = 0
f:
	K = m.G1
	if K == 2 {
		goto g
	}
	k = l
h:
	S = m.G1
	o = 0
	if base.B2i32(S == o)|base.B2i32(k == o) != 0 {
		goto i
	}
	g = d
j:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto k
	}
	t = base.B2i32(g == 2)
l:
	if t != 0 {
		goto m
	}
	u = 1
n:
	if u != 0 {
		goto o
	}
	x = e
p:
	aB = m.G1
	if aB == 0 {
		goto q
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
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = F
	d = I
	n = G
	j = H
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = z
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
	m.StepsLeft = b
	return 0
e:
	e = n
	goto f
g:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = R
	goto h
i:
	T = m.G1
	if T == 2 {
		goto r
	}
	f = d
s:
	aa = m.G1
	ab = m.G1
	if ab == 2 {
		goto t
	}
	p = 0
u:
	if base.B2i32(aa == 0)|base.B2i32(p == 0) != 0 {
		goto v
	}
	q = f
w:
	ak = m.G1
	if ak == 0 {
		s = q
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = m.G1
	if av == 1 {
		y = d
		z = 0
		goto a
	}
	g = s
	goto j
r:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = Z
	goto s
x:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + r
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = f
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + r
	s = 0
	goto b
t:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	p = ah
	goto u
v:
	m.StepsLeft = b - 1
	ai = Fn5012(m, f, -1)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto x
	}
	q = ai
	goto w
k:
	t = j
	goto l
m:
	u = aw
	goto n
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	w = e
z:
	x = w
	goto p
y:
	m.StepsLeft = b - 1
	az = Fn6171(m, i, g)
	a = m.M
	b = m.StepsLeft
	v = 1
	aA = m.G1
	if aA == v {
		y = g
		z = v
		goto a
	}
	w = az
	goto z
q:
	m.StepsLeft = b
	return x
}
func Fn7269(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, s, P, Q, t, i, R, S, T, U, V int32
	var W, X, j, Y, Z, f, aa, u, k, ab, ac, ad, ae, af, c, ag int32
	var ah, ai, aj, ak, l, n, g, v, w, al, am, an, ao, ap, aq, ar int32
	var x, as, at, o, y, au, av, aw, p, q, ax, z, ay, az, A, aA int32
	var aB, aC, aD, aE, aF, aG, d, aH, aI, aJ, B, aK, e, aL, C, aM int32
	var aN, D, r, aO, aP, E, aQ, aR, F, G, H, aS, aT, aU, aV, aW int32
	var aX, I, aY, aZ, a0 int32
	_ = aP
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	t = h
	i = h
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	j = h
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	f = t
h:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(j == u) != 0 {
		goto i
	}
	e = f
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	r = i
l:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = P
	i = Q
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = H
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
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
	j = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, _consts[78]))
	f = Z
	goto h
i:
	k = 0
	ab = m.G1
	if ab == 2 {
		goto p
	}
	l = f
	n = 24
	g = 18074620
	v = k
	w = k
q:
	al = m.G1
	if al == 2 {
		goto r
	}
	x = k
s:
	as = m.G1
	if as == 0 {
		goto t
	}
	p = v
	q = w
u:
	ax = m.G1
	z = 0
	if base.B2i32(ax == z)|base.B2i32(x == z) != 0 {
		goto v
	}
	A = g
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		F = f
		G = i
		H = 0
		goto a
	}
	e = B
	goto j
p:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = ag
	n = ah
	g = ai
	v = ak
	w = aj
	goto q
y:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
	B = 0
	goto b
r:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	x = ar
	goto s
t:
	at = m.G0
	o = at - 16
	m.G0 = o
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	au = *(*int32)(unsafe.Add(a, uint32(y+28)))
	av = *(*int32)(unsafe.Add(a, uint32(au+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+328)))
	p = aw
	q = o
	goto u
v:
	m.StepsLeft = b - 1
	ay = Fn4443(m, p, l, n, g)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto y
	}
	A = ay
	goto w
x:
	m.G0 = q + 16
	B = A
	goto b
k:
	C = e + 20
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if aM&1 != 0 {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aN
A:
	r = D
	goto l
z:
	D = C
	goto A
m:
	m.StepsLeft = b - 1
	aP = Fn7461(m, r, 18074684, 0)
	a = m.M
	b = m.StepsLeft
	E = 1
	aQ = m.G1
	if aQ == E {
		F = e
		G = r
		H = E
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return e
}
func Fn7387(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[35])) = 28
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[35])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[35])) = 28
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
func Fn7470(m *base.Module, l0 int32, l1 int32) {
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
func Fn7505(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = 17012021
	if d == 0 {
		g = v
		goto b
	}
	l = v
	goto j
k:
	m.StepsLeft = c - 1
	Fn3986(m, 16908116, 755, 16820121, 16950392)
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
	Z = Fn7498(m, h)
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
	ad = Fn7482(m, 18732848, i, o)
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
func Fn7646(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aE, aF, aG, aH, aI, A, aJ, aK, aL, c, ag, ah, aM, aN, aO int32
	var aP, aQ, aR, aS, n, aT, aU, ai, o, h, aV, p, aW, B, aX, aj int32
	var aY, C, D, aZ, ak, E, a0, a1, a2, a3, a4, f, a5, a6, a7, a8 int32
	var a9, ba, q, r, F, s, G, al, bb, i, bc, bd, be, bf, bg, bh int32
	var bi, H, bj, am, I, bk, bl, d, bm, bn, an, j, bo, J, K, ao int32
	var bp, L, ap, bq, aq, br, bs, ar, as, at, au, bt, bu, bv, bw, bx int32
	var by, g, bz, bA, bB, av, bC, t, bD, u, bE, N, bF, bG, bH, bI int32
	var bJ, O, bK, bL, bM, P, aw, Q, bN, bO, bP, bQ, bR, bS, bT, v int32
	var bU, bV, k, w, R, bW, ax, ay, bX, bY, l, bZ, x, b0, S, T int32
	var b1, az, b2, b3, e, b4, b5, b6, b7, b8, U, b9, V, W, X, ca int32
	var cb, cc, cd, ce, cf, Y, cg, ch, ci, aA, aB, cj, aC, y, Z, ck int32
	var aa, aD, cl, cm, ab, cn, co, cp, ac, ad, ae, cq, cr, cs, ct, cu int32
	var cv, af, cw, cx, cy int32
	z = 0
	aE = m.G1
	if aE == 2 {
		goto l
	}
	c = l0
	ag = z
	ah = z
m:
	aM = m.G1
	if aM == 2 {
		goto n
	}
	n = z
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	o = ag
	h = ah
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	p = o
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	D = p
u:
	aZ = m.G1
	ak = 0
	if base.B2i32(aZ == ak)|base.B2i32(n == ak) != 0 {
		goto v
	}
	t = D
w:
	bD = m.G1
	if base.B2i32(bD == 0)&base.B2i32(t == 2) != 0 {
		aa = c
		aD = t
		goto x
	}
	u = t
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	aC = c
A:
	y = aC
	Z = u
d:
	ck = m.G1
	if ck == 0 {
		goto B
	}
	aa = y
	aD = Z
x:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	ab = aa
D:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = aJ
	ag = aL
	ah = aK
	goto m
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ae
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = h
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	m.StepsLeft = b
	return 0
n:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	n = aS
	goto o
p:
	aU = m.G0
	ai = aU - 16
	m.G0 = ai
	o = base.B2i32(c&255 == 14)
	h = ai
	goto q
r:
	if o != 0 {
		y = c
		Z = o
		goto d
	}
	p = base.B2i32(c == 0)
	goto s
t:
	if p != 0 {
		C = p
		goto b
	}
	B = c & 3
	if B != 0 {
		C = B
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&31 == 20 {
		y = c
		Z = B
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = base.B2i32(aj&31 != 5)
	if aj&31 != 5 {
		C = aY
		goto b
	}
	u = c
	goto y
b:
	D = C
	goto u
v:
	E = 0
	a0 = m.G1
	if a0 == 2 {
		goto H
	}
	q = c
	r = 5
	F = 16860276
	s = 3377
	G = E
	al = E
I:
	bb = m.G1
	if bb != 0 {
		goto J
	}
	i = 2
K:
	bc = m.G1
	if bc == 2 {
		goto L
	}
	H = E
M:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(H == am) != 0 {
		goto N
	}
	d = G
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	L = r
	ap = i
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(H == 1) != 0 {
		goto R
	}
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = m.G1
	if bC == 1 {
		ac = c
		ad = D
		ae = 0
		goto a
	}
	t = av
	goto w
f:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = au
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = as
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	av = 0
	goto e
H:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	q = a5
	r = a6
	F = a7
	s = a8
	G = a9
	al = ba
	goto I
J:
	i = al
	goto K
L:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	H = bi
	goto M
N:
	I = 0
	m.StepsLeft = b - 1
	bk = Fn8731(m, q, s, I, I)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		ar = r
		as = i
		at = G
		au = I
		goto f
	}
	d = bk
	goto O
P:
	switch d - 2 {
	case 0, 8:
		ao = i
		goto U
	default:
	}
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	J = i
	K = bn & 31
h:
	if K != r {
		goto V
	}
	ao = d
U:
	av = ao
	goto e
V:
	m.StepsLeft = b - 1
	bp = Fn7916(m, s)
	a = m.M
	b = m.StepsLeft
	L = bp
	ap = J
	goto Q
g:
	an = 1
	j = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(j) <= 5)&(int32(base.Ui32(int32(43))>>(uint(j)%32))&an) == 0 {
		J = j
		K = d&an | 20
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[81])))
	J = j
	K = bo
	goto h
R:
	m.StepsLeft = b - 1
	Fn4009(m, q, F, L, d)
	a = m.M
	b = m.StepsLeft
	aq = 1
	br = m.G1
	if br == aq {
		ar = L
		as = ap
		at = d
		au = aq
		goto f
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	N = 0
	bF = m.G1
	if bF == 2 {
		goto W
	}
	P = u
	aw = N
	Q = N
X:
	bN = m.G1
	if bN == 2 {
		goto Y
	}
	v = N
Z:
	bU = m.G1
	if bU == 0 {
		goto aa
	}
	w = P
	R = aw
ab:
	bW = m.G1
	ax = 0
	if base.B2i32(bW == ax)|base.B2i32(v == ax) != 0 {
		goto ac
	}
	l = w
ad:
	bZ = m.G1
	if bZ != 0 {
		goto ae
	}
	x = base.B2i32(l&1 == 0)
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	T = l
ah:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(v == 1) != 0 {
		goto ai
	}
aj:
	b3 = m.G1
	if b3 == 0 {
		goto ak
	}
	e = T
al:
	b4 = m.G1
	if b4 == 0 {
		goto am
	}
an:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(v == 2) != 0 {
		goto ao
	}
ap:
	b8 = m.G1
	if b8 == 0 {
		goto aq
	}
	U = e
i:
	b9 = m.G1
	if b9 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aB = 1
	cj = m.G1
	if cj == aB {
		ac = c
		ad = u
		ae = aB
		goto a
	}
	aC = aA
	goto A
W:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = bK
	aw = bM
	Q = bL
	goto X
c:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = X
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = W
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	aA = 0
	goto j
Y:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	v = bT
	goto Z
aa:
	bV = m.G0
	k = bV - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	w = k + 8 | 1
	R = k
	goto ab
ac:
	ay = 1
	m.StepsLeft = b - 1
	bX = Fn7482(m, 18697976, w, ay)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == ay {
		V = w
		W = Q
		X = 0
		goto c
	}
	l = bX
	goto ad
ae:
	x = Q
	goto af
ag:
	if x != 0 {
		e = l
		goto al
	}
	S = *(*int32)(unsafe.Add(a, uint32(l&-2)))
	if S&255 == 14 {
		U = S
		goto i
	}
	T = S
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3982(m, 16846666, 0)
	a = m.M
	b = m.StepsLeft
	az = 1
	b2 = m.G1
	if b2 == az {
		V = T
		W = x
		X = az
		goto c
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if e == 0 {
		goto k
	}
	if e&2 != 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b5&31 == 20 {
		U = e
		goto i
	}
k:
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3982(m, 16846666, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		V = e
		W = x
		X = 2
		goto c
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.G0 = R + 16
	aA = U
	goto j
B:
	m.G0 = h + 16
	m.StepsLeft = b
	return y
C:
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	cm = *(*int32)(unsafe.Add(a, _consts[15]))
	ab = cm
	goto D
E:
	m.StepsLeft = b - 1
	Fn3962(m, ab, 16860219, h)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		ac = ab
		ad = aD
		ae = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aJ = Fn5870(m, j)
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
	a8 = Fn7575(m, u)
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
	Fn7579(m, v)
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
	bj = Fn3250(m, x, w, y, 0, e, 7)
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
	Fn3255(m, z)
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
	Fn8570(m, G, 0, an)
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
	bH = *(*int32)(unsafe.Add(a, _consts[25]))
	S = bH
	goto t
u:
	m.StepsLeft = b - 1
	Fn3962(m, S, 16904395, i)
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
func Fn7767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, _consts[82]))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	h = 16908811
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
	aZ = Fn9825(m, h)
	a = m.M
	b = m.StepsLeft
	A = e
	B = e + 8
	C = aZ
	goto I
J:
	Z = 0
	m.StepsLeft = b - 1
	a1 = Fn7504(m, B, h, C, Z)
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
	a4 = Fn5708(m, D, E)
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
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(bi)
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
	bm = *(*int32)(unsafe.Add(a, _consts[84]))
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
	bF = Fn8618(m, u, F, G, H, ad)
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
	Fn8570(m, J, 0, aj)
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
func Fn7769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, _consts[85]))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	h = 16908811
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
	aZ = Fn9825(m, h)
	a = m.M
	b = m.StepsLeft
	A = e
	B = e + 8
	C = aZ
	goto I
J:
	Z = 0
	m.StepsLeft = b - 1
	a1 = Fn7504(m, B, h, C, Z)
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
	a4 = Fn5708(m, D, E)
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
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(bi)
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
	bm = *(*int32)(unsafe.Add(a, _consts[84]))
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
	bF = Fn8618(m, u, F, G, H, ad)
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
	Fn8570(m, J, 0, aj)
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
func Fn8036(m *base.Module, l0 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[21]))
	h = base.B2i32(af != ag)
	i = d
	j = c + 8
	goto j
c:
	switch d {
	case 0:
		e = 18731348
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
	A = 18732892
y:
	e = A
	goto a
w:
	e = 18731344
	goto a
v:
	e = 18731340
	goto a
x:
	A = 18731276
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
	al = Fn7998(m, k, i, l)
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
	ap = *(*int32)(unsafe.Add(a, _consts[86]))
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
	aI = Fn8618(m, p, u, v, w, F)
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
func Fn8073(m *base.Module, l0 int32) int32 {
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
	if A == 18074492 {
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
	Fn3988(m, r, 18074492)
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
	Fn3989(m, c, 16796570)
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
	bj = Fn8002(m, l, 4396, u)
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
func Fn8146(m *base.Module, l0 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	a8 = Fn4548(m, 24)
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
	bb = Fn4432(m, h, 8199, 24)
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
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aa
	s = aa
	goto E
F:
	m.StepsLeft = b - 1
	bg = Fn4431(m, s, r, 7, 24)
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
	bk = Fn4506(m, 0, 4)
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
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	if ah != 0 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bH = Fn3046(m, t, N)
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
func Fn8153(m *base.Module, l0 int32) int32 {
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
	p = 18078848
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
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = U
	aU = *(*int32)(unsafe.Add(a, uint32(U+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	z = aW
	A = y
	goto z
A:
	m.StepsLeft = b - 1
	aY = Fn4443(m, z, w, x, p)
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
	be = *(*int32)(unsafe.Add(a, _consts[21]))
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
	r = 18077952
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
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ad
	bz = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+328)))
	F = bB
	G = E
	goto L
M:
	m.StepsLeft = b - 1
	bD = Fn4443(m, F, C, D, r)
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
	Fn4436(m, d, c)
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
func Fn8412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aR, aS, aT, aU, aV, f, aW, aX, aY, aZ, a0, d, R, v, S int32
	var w, a1, a2, a3, a4, a5, a6, a7, x, a8, a9, T, ba, i, c, bb int32
	var j, bc, U, g, bd, be, bf, bg, bh, k, bi, bj, bk, bl, l, V int32
	var W, X, bm, bn, bo, bp, bq, br, bs, Y, bt, bu, y, Z, aa, ab int32
	var ac, ad, bv, n, bw, ae, o, af, p, bx, ag, by, ah, ai, aj, ak int32
	var al, bz, z, A, bA, am, bB, bC, bD, bE, bF, bG, bH, bI, q, bJ int32
	var bK, bL, bM, an, bN, ao, B, C, r, ap, aq, ar, as, at, D, au int32
	var av, E, aw, ax, F, ay, az, bO, G, bP, aA, aB, s, H, I, bQ int32
	var bR, J, K, aC, aD, bS, bT, bU, bV, t, bW, u, bX, bY, L, bZ int32
	var aE, b0, aF, b1, N, b2, b3, b4, b5, b6, aG, b7, b8, aH, aI, b9 int32
	var ca, cb, cc, cd, ce, cf, aJ, cg, ch, O, ci, cj, P, Q, ck, aK int32
	var cl, cm, cn, co, cp, cq, cr, cs, aL, ct, cu, cv, aM, cw, cx, cy int32
	var aN, aO, aP, aQ, cz, cA, cB, cC, cD, cE, h, cF, cG, cH int32
	e = 0
	aR = m.G1
	if aR == 2 {
		goto i
	}
	d = l0
	R = e
	v = e
	S = e
	w = e
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	x = e
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	i = R
	c = S
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	j = i
p:
	bc = m.G1
	U = 0
	if base.B2i32(bc == U)|base.B2i32(x == U) != 0 {
		goto q
	}
r:
	an = j
s:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	s = an
	H = v
	I = w
u:
	bQ = m.G1
	if bQ == 0 {
		goto v
	}
	aF = I
w:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(x == 1) != 0 {
		goto x
	}
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
a:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = aW
	R = aX
	v = a0
	S = aY
	w = aZ
	goto j
b:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aQ
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aO
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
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
	x = a7
	goto l
m:
	a9 = m.G0
	T = a9 - 16
	m.G0 = T
	ba = *(*int32)(unsafe.Add(a, _consts[11]))
	i = ba
	c = T
	goto n
o:
	if i != 0 {
		an = i
		goto s
	}
	j = c + 8
	goto p
q:
	g = 0
	bd = m.G1
	if bd == 2 {
		goto B
	}
	l = j
	V = g
	W = g
	X = g
C:
	bm = m.G1
	if bm == 2 {
		goto D
	}
	Y = g
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	ae = g
	o = V
	af = W
	p = X
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	A = af
I:
	bA = m.G1
	am = 0
	if base.B2i32(bA == am)|base.B2i32(Y == am) != 0 {
		goto J
	}
c:
	bC = m.G1
	if bC == 0 {
		goto K
	}
d:
	bM = m.G1
	if bM == 1 {
		aN = j
		aO = v
		aP = w
		aQ = 0
		goto b
	}
	goto r
B:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = bi
	V = bl
	W = bj
	X = bk
	goto C
L:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	goto d
D:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Y = bs
	goto E
F:
	bu = m.G0
	y = bu - 16
	m.G0 = y
	Z = *(*int32)(unsafe.Add(a, _consts[48]))
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	if aa != 0 {
		n = aa
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if ad == ac {
		n = ac
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	n = bv
e:
	bw = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	ae = base.B2i32(n != bw)
	o = y
	af = n
	p = Z
	goto G
H:
	if ae == 0 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	if ai != 0 {
		z = ai
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if al == ak {
		z = ak
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(al+12)))
	z = bz
f:
	A = z
	goto I
M:
	ag = p + 48
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = by + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	goto c
J:
	m.StepsLeft = b - 1
	Fn9054(m, A, p, l)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto L
	}
	goto c
K:
	m.G0 = o + 16
	goto d
t:
	ao = *(*int32)(unsafe.Add(a, _consts[87]))
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(ao)))
	if C <= B {
		G = B
		goto g
	}
	if 174 < uint32(d) {
		goto N
	}
	r = d
O:
	ap = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	aq = 2
	ar = ap + C<<(uint(aq)%32)
	as = 1
	at = C - as
	D = r & at
	au = *(*int32)(unsafe.Add(a, uint32(ar+D<<(uint(aq)%32))))
	if r != int32(uint32(au)>>(uint(as)%32)) {
		goto P
	}
	az = D
Q:
	bO = *(*int32)(unsafe.Add(a, uint32(ap+az<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bO
	G = 1
g:
	bP = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G != 0 {
		goto R
	}
	aB = 0
S:
	s = aB
	H = aA
	I = bP
	goto u
N:
	r = int32(uint32(d) >> 4)
	goto O
P:
	av = D
	E = 1
	aw = au
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw&1 == 0 {
		G = B
		goto g
	}
	ax = 1
	F = (av + E) & at
	ay = *(*int32)(unsafe.Add(a, uint32(ar+F<<2)))
	if r != int32(uint32(ay)>>(uint(ax)%32)) {
		av = F
		E = E + ax
		aw = ay
		goto T
	}
	az = F
	goto Q
R:
	aB = aA
	goto S
v:
	if I != 0 {
		goto a
	}
	bR = m.G0
	J = 16
	K = bR - J
	m.G0 = K
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(aC+28)))
	bS = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(aD+J)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+32)))
	m.G0 = K + J
	if bU == bS {
		t = 0
		goto h
	}
	if s == 0 {
		t = 1
		goto h
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(H+8))))
	t = bV ^ 1
h:
	bW = *(*int32)(unsafe.Add(a, _consts[11]))
	if bW == 0 {
		goto U
	}
V:
	if t&1 == 0 {
		goto a
	}
	aF = t
	goto w
U:
	u = *(*int32)(unsafe.Add(a, _consts[48]))
	bX = *(*int32)(unsafe.Add(a, uint32(u+184)))
	bY = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if bX == bY {
	}
	L = u + 48
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	aE = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aE
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b0 == 0 {
		goto W
	}
X:
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(u+44))) = 0
	goto X
x:
	N = 0
	b2 = m.G1
	if b2 == 2 {
		goto Y
	}
	aH = N
	aI = N
Z:
	b9 = m.G1
	if b9 == 2 {
		goto aa
	}
	aJ = N
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
	P = aH
	Q = aI
ad:
	ck = m.G1
	aK = 0
	if base.B2i32(ck == aK)|base.B2i32(aJ == aK) != 0 {
		goto ae
	}
af:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
ah:
	aM = 1
	cw = m.G1
	if cw == aM {
		aN = s
		aO = H
		aP = aF
		aQ = aM
		goto b
	}
	goto y
Y:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = b8
	aI = b7
	goto Z
ai:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = P
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	goto ah
aa:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aJ = cf
	goto ab
ac:
	ch = m.G0
	O = ch - 16
	m.G0 = O
	ci = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	cj = Fn7916(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	P = ci
	Q = O
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3962(m, P, 16821422, Q)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
}
func Fn8460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, _consts[88]))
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
	aU = Fn7420(m, B, n)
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
	T = *(*int32)(unsafe.Add(a, _consts[8]))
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
	aY = Fn4428(m, p, y, D, C, E, 36)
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
	Fn8462(m, d, 4645, q, 0)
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
func Fn8651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	y = base.B2i32(f == 401)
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
	Fn8652(m, e, j, A, i, k)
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
	Fn8652(m, e, j, 8, q, k)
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
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	r = ah
	goto u
v:
	m.StepsLeft = b - 1
	Fn3962(m, r, 16945885, c)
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
func Fn8694(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, U, V, y, W, n, o, z, A, p, B, C int32
	var q, D, r, s, X, Y, t, Z, E, d, i, F, u, aa, v, G int32
	var ab, j, ac, w, k, ad, H, ae, I, af, x, ag, J, f, g, ah int32
	var K, ai, aj, l, ak, L, al, am, c, h, an, e, ao, N, O, ap int32
	var aq, ar, as, at, au, av int32
	P = m.G1
	if P == 2 {
		goto g
	}
	y = 0
h:
	W = m.G1
	if W == 0 {
		goto i
	}
j:
	ao = m.G1
	N = 0
	if base.B2i32(ao == N)|base.B2i32(y == N) != 0 {
		goto k
	}
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = O
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	m.StepsLeft = b
	return 0
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	y = V
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = *(*int32)(unsafe.Add(a, uint32(n+16)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = z & 128
	if A != 0 {
		goto o
	}
	q = o
	D = z
p:
	if D&2 == 0 {
		goto q
	}
	E = q
r:
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if i == d {
		e = d
		goto b
	}
	if i&3 != 0 {
		e = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F&31 != 26 {
		e = d
		goto b
	}
	switch int32(uint32(F)>>12)&31 - 1 {
	case 0:
		goto c
	case 1:
		goto s
	default:
		e = d
	}
b:
	m.StepsLeft = b
	return e
o:
	p = n + 44
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C&128 != 0 {
		p = p + 28
		goto t
	}
	q = B
	D = C
	goto p
c:
	if A != 0 {
		goto u
	}
	j = o
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ac&2 == 0 {
		goto w
	}
	J = j
x:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if g == f {
		c = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	switch int32(uint32(ah)>>12)&31 - 1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		c = f
	case 5:
		goto A
	}
a:
	h = c
d:
	if h == 0 {
		goto j
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	e = int32(uint32(an)>>3) & 1
	goto b
q:
	r = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if s == 0 {
		goto f
	}
	if s&3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if X&127007 == 4122 {
		goto c
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(r-4)))
	t = Y & -4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z&2 == 0 {
		r = t
		goto B
	}
	E = t
	goto r
s:
	u = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if u == 0 {
		e = d
		goto b
	}
	if u&3 != 0 {
		e = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa&127007 != 4122 {
		e = d
		goto b
	}
	goto c
u:
	v = n + 44
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ab&128 != 0 {
		v = v + 28
		goto C
	}
	j = G
	goto v
w:
	w = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if k == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	switch int32(uint32(ad)>>12)&31 - 1 {
	case 0:
		c = k
		goto a
	default:
	case 5:
		goto E
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(w-4)))
	x = af & -4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ag&2 == 0 {
		w = x
		goto D
	}
	J = x
	goto x
E:
	H = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ae&15 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if I != 0 {
		c = I
		goto a
	}
	goto e
z:
	l = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if l == 0 {
		c = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	switch int32(uint32(ak)>>12)&31 - 1 {
	case 0:
		goto F
	default:
		c = f
		goto a
	case 5:
		goto G
	}
y:
	h = g
	goto d
A:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ai&15 != 0 {
		c = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+12)))
	h = aj
	goto d
F:
	c = l
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(l+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if al&15 != 0 {
		c = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(L+12)))
	h = am
	goto d
k:
	O = 0
	m.StepsLeft = b - 1
	Fn3982(m, 16881987, O)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto n
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ao = Fn8724(m, q, n, j)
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
	Fn8570(m, p, y, 3)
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
func Fn8774(m *base.Module, l0 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[11]))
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
	i = Fn9836(m, J, h<<2)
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
	q = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn3982(m, 16778779, u)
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
func Fn8854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[8]))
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
	ae = Fn7901(m, e)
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
	ah = Fn7901(m, k)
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
	Fn8696(m, j, i, s, 0)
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
func Fn8954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, U, V, W, X, Y, d, Z, aa, ab, ac, ad, ae, af, ag, h int32
	var B, b, k, l, n, o, p, ah, ai, aj, ak, al, am, an, q, ao int32
	var ap, i, aq, ar, r, s, C, D, E, as, F, G, at, j, t, au int32
	var H, I, av, aw, g, u, ax, ay, az, aA, aB, aC, aD, v, w, x int32
	var y, z, A, aE, aF, J, aG, K, aH, L, N, O, P, Q, R, S int32
	var T, aI, aJ, aK, aL, aM, aN, e, aO, aP, aQ int32
	f = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	h = l0
	B = l1
	b = l2
	k = l3
	l = f
	n = f
	o = f
	p = f
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	q = f
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	i = B
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	j = h
	t = i
j:
	au = m.G1
	H = 0
	if base.B2i32(au == H)|base.B2i32(q == H) != 0 {
		goto k
	}
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	g = j
	u = t
a:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	v = u
	w = b
	x = l
	y = n
	z = o
	A = p
o:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	K = g
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 32
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+28))
	h = Z
	B = aa
	b = ab
	k = ac
	l = ag
	n = ad
	o = ae
	p = af
	goto d
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = T
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 32
	m.StepsLeft = c
	return 0
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	q = an
	goto f
g:
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	i = ap
	goto h
i:
	if i != 0 {
		g = h
		u = i
		goto a
	}
	ar = m.G0
	r = 16
	s = ar - r
	m.G0 = s
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C+28)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	as = *(*int32)(unsafe.Add(a, uint32(D+r)))
	F = *(*int32)(unsafe.Add(a, uint32(as+32)))
	m.G0 = s + r
	G = base.B2i32(F == E)
	if F == E {
		g = h
		u = G
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[89]))
	j = at
	t = G
	goto j
k:
	I = 0
	m.StepsLeft = c - 1
	Fn3962(m, j, 16820498, I)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == 1 {
		L = j
		N = t
		O = b
		P = l
		Q = n
		R = o
		S = p
		T = I
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	v = ay
	w = aD
	x = aC
	y = az
	z = aA
	A = aB
	goto o
p:
	m.StepsLeft = c - 1
	aF = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, v, y, z, A, x, w)
	a = m.M
	c = m.StepsLeft
	J = 1
	aG = m.G1
	if aG == J {
		L = g
		N = v
		O = w
		P = x
		Q = y
		R = z
		S = A
		T = J
		goto b
	}
	K = aF
	goto q
r:
	m.StepsLeft = c
	return K
}
func Fn9029(m *base.Module, l0 int32, l1 int32) int32 {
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
	if q == 18084472 {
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
	Fn3988(m, k, 18084472)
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
	Fn4436(m, c, d)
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
	Fn3989(m, c, 16890000)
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
func Fn9039(m *base.Module, l0 int32) int32 {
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
	if u == 18084408 {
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
	Fn3988(m, f, 18084408)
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
	ah = Fn9023(m, k)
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
	ak = Fn7629(m, l)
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
	Fn3989(m, i, 16836613)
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
func Fn9064(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, J, K, L, N, O, g, P, Q, R, S, t, u, v, w, T int32
	var U, V, W, X, Y, Z, x, aa, e, f, ab, y, c, h, i, l int32
	var ac, ad, ae, z, A, B, C, af, ag, n, o, p, D, E, F, ah int32
	var ai, G, j, q, r, s, H, aj, ak, I, al, am, an, ao, ap, aq int32
	var ar, k, as, at, au int32
	d = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	t = d
	u = d
	v = d
	w = d
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	x = d
e:
	aa = m.G1
	if aa != 0 {
		goto f
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+16))) = uint8(e)
	f = l0 + 4
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto g
	}
	E = e
	F = e
h:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = 1
	j = ah
	q = E
	r = F
	s = ab
	H = base.B2i32(uint32(G) < uint32(ai-G))
i:
	aj = m.G1
	if H|aj == 0 {
		goto j
	}
	ak = m.G1
	I = 0
	if base.B2i32(ak == I)|base.B2i32(x == I) != 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = P
	u = R
	v = S
	w = Q
	goto c
l:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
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
	x = Z
	goto e
f:
	j = t
	q = u
	r = v
	s = w
	H = d
	goto i
g:
	c = y
	h = e
	i = e
	l = l0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac&2 != 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af | ag
	n = h
	o = i
	p = c + 16
o:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D != 0 {
		c = D
		h = n
		i = o
		l = p
		goto m
	}
	E = n
	F = o
	goto h
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 2 <= uint32(ae-1) {
		goto p
	}
	B = h
	C = i
q:
	m.StepsLeft = b - 1
	Fn4584(m, c)
	a = m.M
	b = m.StepsLeft
	n = B
	o = C
	p = l
	goto o
p:
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	A = 0
	B = h - base.B2i32(z&20351 != A)
	C = i - base.B2i32(z&96 != A)
	goto q
j:
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4584(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn9065(m, s, j, q, r)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto l
	}
	goto a
	goto a
}
func Fn9100(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn3962(m, f, 16888061, v)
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
	Fn3962(m, g, 16789597, 0)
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
	Fn3982(m, 16881756, 0)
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
func Fn9184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, L, N, O, P, Q, h, R, S, T, U, d, i, e, j, V int32
	var W, X, Y, Z, aa, ab, p, ac, t, u, c, f, ad, ae, q, v int32
	var w, k, af, x, ag, ah, y, l, ai, n, r, aj, z, A, ak, B int32
	var al, am, an, ao, ap, aq, ar, C, as, at, au, av, aw, ax, ay, D int32
	var az, aA, s, aB, E, F, aC, aD, aE, aF, aG, aH, aI, aJ, G, aK int32
	var aL, aM, aN, aO, H, aP, aQ, I, J, K, aR, aS, aT, aU, aV, aW int32
	var o, aX, aY, aZ int32
	_ = aC
	g = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	d = l0
	i = l1
	e = l2
	j = g
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	p = g
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	u = g
	c = j
	f = g
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
k:
	af = m.G1
	x = 0
	if base.B2i32(af == x)|base.B2i32(p == x) != 0 {
		goto l
	}
	y = d
m:
	l = y
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	n = l
	r = c
a:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	z = n
	A = r
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	m.StepsLeft = b
	return
d:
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
	d = R
	i = S
	e = T
	j = U
	goto e
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
	m.StepsLeft = b
	return
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = ab
	goto g
h:
	if e == 0 {
		goto v
	}
	if 1073741824 <= uint32(e) {
		z = d
		A = j
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = base.B2i32(t == 0)
	c = e << 2
	f = t
	goto i
v:
	n = 0
	r = j
	goto a
j:
	if u != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	v = ae - q
	w = f + q
	k = (-12 - w) & 3
	if uint32(v) < uint32(k) {
		goto c
	}
	if !(uint32(v-k) < uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = c + q + k
		l = k + (w + 12)
		goto n
	}
c:
	goto k
l:
	m.StepsLeft = b - 1
	ag = Fn9150(m, d, c, 4)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		I = d
		J = c
		K = 0
		goto b
	}
	y = ag
	goto m
o:
	if c == 0 {
		n = l
		r = c
		goto a
	}
	base.MemoryFill(m, l, int32(0), c)
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i+4))) = n
	m.StepsLeft = b
	return
s:
	B = 0
	al = m.G1
	if al == 2 {
		goto w
	}
	C = B
x:
	as = m.G1
	if as == 2 {
		goto y
	}
	D = B
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	s = C
B:
	aB = m.G1
	E = 0
	if base.B2i32(aB == E)|base.B2i32(D == E) != 0 {
		goto C
	}
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
F:
	H = 1
	aP = m.G1
	if aP == H {
		I = z
		J = A
		K = H
		goto b
	}
	goto t
w:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	C = ar
	goto x
G:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + G
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = s
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + G
	goto F
y:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	D = ay
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, _consts[90]))
	s = aA
	goto B
C:
	F = 1
	m.StepsLeft = b - 1
	aC = Fn9797(m, 17001210, 33, F, s)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == F {
		goto G
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Y = Fn9150(m, h, 32, 4)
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
func Fn9237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Y = Fn9150(m, h, 36, 4)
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
func Fn9256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Y = Fn9150(m, h, 32, 4)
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
func Fn9379(m *base.Module, l0 int32, l1 int32) {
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
	Z = Fn9150(m, o, 36, 4)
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
func Fn9381(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9199(m, D, E, x, y, 187, d)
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
	Fn9166(m, l, u)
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
	Fn9162(m, l, I)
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
func Fn9709(m *base.Module, l0 int32) int32 {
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
	aD = Fn9697(m, c, e, 18896788, 18896792, Q)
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
	s = 18896788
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
	a4 = Fn9697(m, q, r, s, v, V)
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
	a8 = Fn9717(m, q, r, s)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = 44
	ai = F
	goto z
x:
	m.StepsLeft = b - 1
	bp = Fn9691(m, w, x)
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
func Fn9710(m *base.Module, l0 int32) int32 {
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
	aD = Fn9697(m, c, e, 18896788, 18896792, Q)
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
	s = 18896788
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
	a4 = Fn9697(m, q, r, s, v, V)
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
	a8 = Fn9717(m, q, r, s)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = 44
	ai = F
	goto z
x:
	m.StepsLeft = b - 1
	bp = Fn9692(m, w, x)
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
func Fn9711(m *base.Module, l0 int32, l1 int32) int32 {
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
	aD = Fn9697(m, c, e, 18896788, 18896792, Q)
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
	r = 18896788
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
	a4 = Fn9697(m, p, q, r, u, V)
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
	a8 = Fn9717(m, p, q, r)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = 44
	ai = F
	goto z
x:
	m.StepsLeft = b - 1
	bp = Fn9688(m, v, w)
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
func Fn9736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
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
