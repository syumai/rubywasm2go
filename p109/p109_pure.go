package p109

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p99"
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
	bg = Fn8010(m, bf, 5, 18619792)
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
	w = Fn8209(m, 128)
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
	ai = Fn4428(m, c, d)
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
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	h = al
	goto m
n:
	m.StepsLeft = b - 1
	an = Fn4428(m, c, h)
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
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	j = ar
	goto s
t:
	I = 1
	m.StepsLeft = b - 1
	at = Fn6978(m, d, j, I, f)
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
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aP = Fn4439(m, k, A, B, K)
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
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn6940(m, aH)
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
	a2 = Fn3097(m, g, s)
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
	a8 = Fn3097(m, i, L)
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
	Fn6954(m, n, P, P)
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
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aI = Fn6940(m, aH)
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
	a2 = Fn3097(m, g, s)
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
	a8 = Fn3097(m, i, L)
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
	Fn6954(m, n, P, P)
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
	aI = Fn6940(m, aH)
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
	a2 = Fn3097(m, g, s)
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
	a8 = Fn3097(m, i, L)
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
	Fn6954(m, n, P, P)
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
	aI = Fn6940(m, aH)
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
	a2 = Fn3097(m, g, s)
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
	a8 = Fn3097(m, i, L)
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
	Fn6954(m, n, P, P)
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
	if q == 17163796 {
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
	Fn2371(m, g, 17163796)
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
	Fn2372(m, i, 16855314)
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
func Fn261(m *base.Module, l0 int32) int32 {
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
	if q == 17163796 {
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
	Fn2371(m, g, 17163796)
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
	G = 1
	m.StepsLeft = b
	return F<<(uint(G)%32) | G
B:
	ak = base.I32_rem_u_s(-2-h, int32(7))
	F = 6 - ak
	goto C
v:
	m.StepsLeft = b - 1
	Fn2372(m, i, 16855314)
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
func Fn262(m *base.Module, l0 int32) int32 {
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
	if q == 17163796 {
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
	Fn2371(m, g, 17163796)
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
	if F != 0 {
		goto D
	}
	G = 6
E:
	m.StepsLeft = b
	return G
B:
	ak = base.I32_rem_u_s(-2-h, int32(7))
	F = 6 - ak
	goto C
D:
	G = 0
	goto E
v:
	m.StepsLeft = b - 1
	Fn2372(m, i, 16855314)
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
	if q == 17163796 {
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
	Fn2371(m, g, 17163796)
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
	Fn2372(m, i, 16855314)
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
	if q == 17163796 {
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
	Fn2371(m, g, 17163796)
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
	Fn2372(m, i, 16855314)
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
	if q == 17163796 {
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
	Fn2371(m, g, 17163796)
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
	Fn2372(m, i, 16855314)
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
	if q == 17163796 {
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
	Fn2371(m, g, 17163796)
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
	Fn2372(m, i, 16855314)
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
	if q == 17163796 {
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
	Fn2371(m, g, 17163796)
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
	Fn2372(m, i, 16855314)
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
	if q == 17163796 {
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
	Fn2371(m, g, 17163796)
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
	Fn2372(m, i, 16855314)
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
	i = 16921864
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
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	q = aR
	goto C
D:
	m.StepsLeft = b - 1
	aT = Fn5906(m, q, i, p, 2)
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
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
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
	x = 16882855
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
	bv = Fn5793(m, w, x, g)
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
func Fn635(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ax, ay, az, aA, aB, O, aC, aD, P, s, aE, aF, aG, aH, aI int32
	var aJ, aK, l, aL, aM, Q, aN, t, R, S, T, U, u, aO, V, v int32
	var aP, aQ, aR, aS, aT, W, aU, aV, w, X, aW, aX, aY, aZ, a0, a1 int32
	var a2, e, a3, a4, f, a5, Y, a6, Z, aa, a7, a8, c, a9, ab, ba int32
	var bb, x, y, bc, ac, bd, be, n, ad, bf, z, bg, bh, bi, o, bj int32
	var bk, bl, bm, bn, A, bo, bp, bq, br, bs, bt, ae, af, bu, g, h int32
	var i, bv, bw, bx, by, bz, bA, ag, bB, bC, bD, ah, bE, d, bF, ai int32
	var B, bG, bH, j, bI, aj, bJ, ak, bK, bL, bM, bN, bO, p, bP, bQ int32
	var bR, bS, C, k, D, E, bT, bU, bV, bW, bX, bY, bZ, F, al, b0 int32
	var b1, am, an, G, b2, ao, b3, b4, ap, b5, b6, q, b7, b8, aq, b9 int32
	var ar, ca, as, at, cb, cc, cd, ce, cf, cg, r, ch, ci, cj, au, av int32
	var ck, H, cl, I, cm, cn, co, cp, J, K, L, cq, cr, cs, ct, cu int32
	var cv, aw, cw, cx, cy int32
	_ = cn
	N = 0
	ax = m.G1
	if ax == 2 {
		goto g
	}
	P = l0
	s = N
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	l = N
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	u = P
l:
	aO = m.G1
	V = 0
	if base.B2i32(aO == V)|base.B2i32(l == V) != 0 {
		goto m
	}
	d = s
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	B = u
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	j = B
r:
	bI = m.G1
	if j != 0 {
		goto s
	}
	aj = 1
t:
	if aj != 0 {
		goto u
	}
	I = j
v:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
c:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = aC
	s = aD
	goto h
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = L
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = J
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = K
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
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
	l = aK
	goto j
k:
	aM = 1
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(aM)
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if Q != 0 {
		goto y
	}
	aN = 1
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(aN)
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	if t <= 255 {
		goto z
	}
	T = 0
A:
	U = T
B:
	u = U
	goto l
y:
	U = Q
	goto B
z:
	R = 1
	*(*int32)(unsafe.Add(a, _consts[10])) = t + R
	S = t << 3
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11]))) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12]))) = 460
	T = R
	goto A
m:
	v = 0
	aP = m.G1
	if aP == 2 {
		goto C
	}
	w = v
	X = v
D:
	aW = m.G1
	if aW == 2 {
		goto E
	}
	e = v
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	f = X
H:
	a5 = m.G1
	if f != 0 {
		goto I
	}
	Y = 1
J:
	if Y != 0 {
		goto K
	}
	af = f
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		J = u
		K = s
		L = 0
		goto b
	}
	d = ah
	goto n
C:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	aV = *(*int32)(unsafe.Add(a, uint32(W)+4))
	w = aV
	X = aU
	goto D
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = i
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = h
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = g
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	ah = 0
	goto d
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	e = a2
	goto F
G:
	a4 = *(*int32)(unsafe.Add(a, _consts[13]))
	f = a4
	goto H
I:
	Y = a5
	goto J
K:
	a6 = m.G1
	Z = 0
	if base.B2i32(a6 == Z)|base.B2i32(e == Z) != 0 {
		goto N
	}
	c = f
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	y = w
Q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 1) != 0 {
		goto R
	}
S:
	be = m.G1
	if be == 0 {
		goto T
	}
	z = y
U:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 2) != 0 {
		goto V
	}
	o = z
W:
	bj = m.G1
	if bj == 0 {
		goto X
	}
Y:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	A = o
aa:
	bo = m.G1
	if bo == 0 {
		goto ab
	}
ac:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
ae:
	bs = m.G1
	if bs != 0 {
		goto af
	}
	bt = *(*int32)(unsafe.Add(a, _consts[13]))
	ae = bt
ag:
	af = ae
	goto L
N:
	aa = 0
	m.StepsLeft = b - 1
	a7 = Fn2825(m, aa, 24, 17180732)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		g = w
		h = f
		i = aa
		goto a
	}
	c = a7
	goto O
P:
	ab = c + 20
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ba&1 == 0 {
		goto ah
	}
	x = ab
ai:
	*(*int32)(unsafe.Add(a, _consts[13])) = x
	y = x
	goto Q
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	x = bb
	goto ai
R:
	m.StepsLeft = b - 1
	Fn2903(m, c)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bd = m.G1
	if bd == ac {
		g = y
		h = c
		i = ac
		goto a
	}
	goto S
T:
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ad
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bf
	z = n
	goto U
V:
	m.StepsLeft = b - 1
	bh = Fn5808(m)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = z
		h = c
		i = 2
		goto a
	}
	o = bh
	goto W
X:
	bk = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = o
	goto Y
Z:
	m.StepsLeft = b - 1
	bm = Fn5810(m)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = o
		h = c
		i = 3
		goto a
	}
	A = bm
	goto aa
ab:
	bp = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = A
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2829(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = A
		h = c
		i = 4
		goto a
	}
	goto ae
af:
	ae = c
	goto ag
M:
	ah = af
	goto d
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	B = base.B2i32(0 < ai)
	goto p
q:
	if B != 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = bH
	goto r
s:
	aj = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 1) != 0 {
		goto aj
	}
	H = j
ak:
	cl = m.G1
	if cl == 0 {
		goto al
	}
am:
	I = H
	goto v
aj:
	ak = 0
	bK = m.G1
	if bK == 2 {
		goto an
	}
	C = d
	k = ak
	D = 457
	E = 4194304
ao:
	bT = m.G1
	if bT == 2 {
		goto ap
	}
	F = ak
aq:
	al = 1
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto ar
	}
	am = k & -3
as:
	if am != 0 {
		goto at
	}
	an = b0
au:
	G = 0
	b2 = m.G1
	if base.B2i32(b2 == G)|base.B2i32(F == G) != 0 {
		goto av
	}
	ao = G
aw:
	if ao != 0 {
		goto ax
	}
	ap = k
ay:
	b5 = m.G1
	if b5 == 0 {
		goto az
	}
	q = ap
aA:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(F == 1) != 0 {
		goto aB
	}
	ar = q
aC:
	ca = m.G1
	if ca == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = 1
	ck = m.G1
	if ck == av {
		J = j
		K = d
		L = av
		goto b
	}
	H = au
	goto ak
an:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = bS
	k = bP
	D = bR
	E = bQ
	goto ao
f:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = at
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	au = 0
	goto e
ap:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	F = bZ
	goto aq
ar:
	am = al
	goto as
at:
	an = al
	goto au
av:
	ao = an
	goto aw
ax:
	m.StepsLeft = b - 1
	b3 = Fn2373(m, k, 18012304)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		as = k
		at = 0
		goto f
	}
	ap = b3
	goto ay
az:
	b6 = *(*int32)(unsafe.Add(a, _consts[14]))
	q = b6
	goto aA
aB:
	m.StepsLeft = b - 1
	b8 = Fn7462(m, q, E, D, C, 10)
	a = m.M
	b = m.StepsLeft
	aq = 1
	b9 = m.G1
	if b9 == aq {
		as = q
		at = aq
		goto f
	}
	ar = b8
	goto aC
aD:
	au = ar
	goto e
al:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	goto am
w:
	m.StepsLeft = b - 1
	cn = Fn7456(m, I)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		J = I
		K = d
		L = 2
		goto b
	}
	goto c
x:
	m.StepsLeft = b
	return 2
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
	aj = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ba = Fn2800(m, L)
	a = m.M
	b = m.StepsLeft
	al = ba
N:
	am = 0
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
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
	an = *(*int32)(unsafe.Add(a, _consts[15]))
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
	bj = Fn2800(m, P)
	a = m.M
	b = m.StepsLeft
	t = bj
U:
	u = 0
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bi = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bO = Fn3111(m, R, y, T)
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
	b5 = Fn3127(m, B, c, 6)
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
	cn = Fn2832(m, C)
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
	cD = *(*int32)(unsafe.Add(a, _consts[18]))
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
	j = 17180796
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
	c0 = *(*int32)(unsafe.Add(a, _consts[19]))
	H = c0
	goto ay
az:
	aI = 0
	m.StepsLeft = b - 1
	Fn2345(m, H, 16887556, aI)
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
	c9 = Fn2823(m, ad, ac, 0, Y, j, 24)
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
	dp = Fn1428(m, af, ae)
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
	as = *(*int32)(unsafe.Add(a, _consts[20]))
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
	aJ = Fn6838(m, o, z, 2)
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
	aX = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	C = bg
	goto L
M:
	m.StepsLeft = b - 1
	bi = Fn5881(m, C, q, A, B)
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
	bw = *(*int32)(unsafe.Add(a, _consts[22]))
	s = bw
	goto q
r:
	V = 1
	m.StepsLeft = b - 1
	by = Fn6978(m, d, s, V, i)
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
	bD = Fn4254(m, e)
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
	af = Fn4221(m, k, 106, 36)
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
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+241)))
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
	K = 16844426
x:
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	goto o
w:
	K = l0
	goto x
p:
	m.StepsLeft = b - 1
	Fn4557(m, e, 16950964, l)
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
	P = 16833729
S:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aN
	C = o + 16
	h = o
	goto D
R:
	P = 16833160
	goto S
E:
	m.StepsLeft = b - 1
	Fn4557(m, c, 16943040, C)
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
	bx = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(h))) = bw
	goto H
I:
	m.StepsLeft = b - 1
	Fn4557(m, c, 16883268, h)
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
	Fn4557(m, c, 16956812, 0)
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
	Fn881(m, n, B, c)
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
	Fn4557(m, c, 16943024, 0)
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
	Fn4557(m, e, 16976653, 0)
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
	bi = *(*int32)(unsafe.Add(a, _consts[23]))
	if bi != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn8210(m, w)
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
	Fn2967(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, v)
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
	Fn2967(m, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	T = *(*int32)(unsafe.Add(a, _consts[15]))
	if T == 0 {
		goto W
	}
	q = T
X:
	if q == 0 {
		x = q
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, _consts[17]))
	if bk != 0 {
		x = q
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn2890(m, bl, w)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	bm = Fn2800(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, bm, w)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	E = *(*int32)(unsafe.Add(a, _consts[5]))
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
	as = *(*int32)(unsafe.Add(a, _consts[25]))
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
	aL = Fn7002(m, n, v, w, x, N)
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
	a2 = Fn4555(m, t, c)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[19]))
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
		f = 18652948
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
	V = 18654428
P:
	f = V
	goto a
N:
	f = 18652944
	goto a
M:
	f = 18652940
	goto a
O:
	V = 18652876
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
	Fn2345(m, B, 16935128, e)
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
func Fn1158(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ei, ej, ek, el, em, en, eo, c, ep, cI, D, eq, er, es, et, eu int32
	var E, ev, ew, ex, ey, ez, r, cJ, cK, cL, cM, eA, eB, eC, eD, eE int32
	var eF, eG, ao, eH, eI, cN, eJ, eK, eL, ap, e, aq, ar, eM, as, eN int32
	var cO, eO, bm, eP, eQ, cP, eR, bn, eS, bo, eT, eU, eV, bp, cQ, eW int32
	var eX, eY, bq, br, bs, eZ, e0, e1, e2, e3, e4, F, e5, e6, e7, e8 int32
	var e9, G, fa, fb, fc, fd, fe, H, ff, fg, fh, fi, fj, s, cR, cS int32
	var cT, cU, fk, fl, fm, fn, fo, fp, fq, at, fr, fs, cV, ft, fu, fv int32
	var au, f, av, aw, fw, ax, fx, cW, fy, bt, fz, fA, cX, fB, bu, fC int32
	var bv, fD, fE, fF, bw, cY, fG, fH, fI, bx, by, bz, fJ, fK, fL, fM int32
	var fN, fO, I, fP, fQ, fR, cZ, fS, fT, J, fU, fV, fW, fX, fY, K int32
	var fZ, f0, f1, f2, f3, t, c0, c1, c2, c3, f4, f5, f6, f7, f8, f9 int32
	var ga, ay, gb, gc, c4, gd, ge, gf, az, g, aA, aB, gg, aC, gh, c5 int32
	var gi, bA, gj, gk, c6, gl, bB, gm, bC, gn, gp, gq, bD, c7, gr, gs int32
	var gt, bE, bF, bG, gu, gv, gw, gx, gy, gz, L, gA, gB, gC, gD, gE int32
	var N, gF, gG, gH, gI, gJ, O, gK, gL, gM, gN, gO, u, c8, c9, da int32
	var db, gP, gQ, gR, gS, gT, gU, gV, aD, gW, gX, dc, gY, gZ, g0, aE int32
	var h, aF, aG, g1, aH, g2, dd, g3, bH, g4, g5, de, g6, bI, g7, bJ int32
	var g8, g9, ha, bK, df, hb, hc, hd, bL, bM, bN, he, hf, hg, hh, hi int32
	var hj, P, hk, hl, hm, hn, ho, Q, hp, hq, hr, hs, ht, R, hu, hv int32
	var hw, hx, hy, v, dg, dh, di, dj, hz, hA, hB, hC, hD, hE, hF, aI int32
	var hG, hH, dk, hI, hJ, hK, aJ, i, aK, aL, hL, aM, hM, dl, hN, bO int32
	var hO, hP, dm, hQ, bP, hR, bQ, hS, hT, hU, bR, dn, hV, hW, hX, bS int32
	var bT, bU, hY, hZ, h0, h1, h2, h3, S, h4, h5, h6, h7, h8, T, h9 int32
	var ia, ib, ic, id, U, ie, ig, ih, ii, ij, w, do, dp, dq, dr, ik int32
	var il, im, in, io, ip, iq, aN, ir, is, ds, it, iu, iv, aO, j, aP int32
	var aQ, iw, aR, ix, dt, iy, bV, iz, iA, du, iB, bW, iC, bX, iD, iE int32
	var iF, bY, dv, iG, iH, iI, bZ, b0, b1, iJ, iK, iL, iM, iN, iO, V int32
	var iP, iQ, iR, iS, iT, W, iU, iV, iW, iX, iY, X, iZ, i0, i1, i2 int32
	var i3, x, dw, dx, dy, dz, i4, i5, i6, i7, i8, i9, ja, aS, jb, jc int32
	var dA, jd, je, jf, aT, k, aU, aV, jg, aW, jh, dB, ji, b2, jj, jk int32
	var dC, jl, b3, jm, b4, jn, jo, jp, b5, dD, jq, jr, js, b6, b7, b8 int32
	var jt, ju, jv, jw, jx, jy, Y, jz, jA, jB, jC, jD, Z, jE, jF, jG int32
	var jH, jI, aa, jJ, jK, jL, jM, jN, y, dE, dF, dG, dH, jO, jP, jQ int32
	var jR, jS, jT, jU, aX, jV, jW, dI, jX, jY, jZ, aY, l, aZ, a0, j0 int32
	var a1, j1, dJ, j2, b9, j3, j4, dK, j5, ca, j6, cb, j7, j8, j9, cc int32
	var dL, ka, kb, kc, cd, ce, cf, kd, ke, kf, kg, kh, ki, ab, kj, kk int32
	var kl, km, kn, ac, ko, kp, kq, kr, ks, ad, kt, ku, kv, kw, kx, z int32
	var dM, dN, dO, dP, ky, kz, kA, kB, kC, kD, kE, a2, kF, kG, dQ, kH int32
	var kI, kJ, a3, n, a4, a5, kK, a6, kL, dR, kM, cg, kN, kO, dS, kP int32
	var ch, kQ, ci, kR, kS, kT, cj, dT, kU, kV, kW, ck, cl, cm, kX, kY int32
	var kZ, k0, k1, k2, ae, k3, k4, k5, k6, k7, af, k8, k9, la, lb, lc int32
	var ag, ld, le, lf, lg, lh, A, dU, dV, dW, dX, li, lj, lk, ll, lm int32
	var ln, lo, a7, lp, lq, dY, lr, ls, lt, a8, o, a9, ba, lu, bb, lv int32
	var dZ, lw, cn, lx, ly, d0, lz, co, lA, cp, lB, lC, lD, cq, d1, lE int32
	var lF, lG, cr, cs, ct, lH, lI, lJ, lK, lL, lM, ah, lN, lO, lP, lQ int32
	var lR, ai, lS, lT, lU, lV, lW, aj, lX, lY, lZ, l0, l1, B, d2, d3 int32
	var d4, d5, l2, l3, l4, l5, l6, l7, l8, bc, l9, ma, d6, mb, mc, md int32
	var bd, p, be, bf, me, bg, mf, d7, mg, cu, mh, mi, d8, mj, cv, mk int32
	var cw, ml, mm, mn, cx, d9, mo, mp, mq, cy, cz, cA, mr, ms, mt, mu int32
	var mv, mw, ak, mx, my, mz, mA, mB, al, mC, mD, mE, mF, mG, am, mH int32
	var mI, mJ, mK, mL, C, ea, eb, ec, ed, mM, mN, mO, mP, mQ, mR, mS int32
	var bh, mT, mU, ee, mV, mW, mX, bi, q, bj, bk, mY, bl, mZ, ef, m0 int32
	var cB, m1, m2, eg, m3, cC, m4, cD, m5, m6, m7, cE, eh, m8, m9, na int32
	var cF, cG, cH, nb, nc, nd, ne, nf, ng, an, nh, ni, nj, nk, d, nl int32
	var nm, nn, no, np int32
	ei = m.G1
	if ei == 2 {
		goto z
	}
	c = 0
A:
	ep = m.G1
	cI = 0
	if base.B2i32(ep == cI)|base.B2i32(c == cI) != 0 {
		goto B
	}
C:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(c == 1) != 0 {
		goto D
	}
E:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(c == 2) != 0 {
		goto F
	}
G:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(c == 3) != 0 {
		goto H
	}
I:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
K:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(c == 5) != 0 {
		goto L
	}
M:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(c == 6) != 0 {
		goto N
	}
O:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 7) != 0 {
		goto P
	}
Q:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(c == 8) != 0 {
		goto R
	}
S:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(c == 9) != 0 {
		goto T
	}
U:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(c == 10) != 0 {
		goto V
	}
W:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(c == 11) != 0 {
		goto X
	}
Y:
	m.StepsLeft = b
	return
a:
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = d
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 4
	m.StepsLeft = b
	return
z:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	c = eo
	goto A
B:
	D = 0
	eq = m.G1
	if eq == 2 {
		goto Z
	}
	r = 17869304
	cJ = D
	cK = D
	cL = D
	cM = D
aa:
	eA = m.G1
	if eA == 2 {
		goto ab
	}
	ao = D
ac:
	eH = m.G1
	if eH == 0 {
		goto ad
	}
	ap = cJ
	e = cK
	aq = cL
	ar = cM
ae:
	eM = m.G1
	if eM == 0 {
		goto af
	}
	as = ap
ag:
	eN = m.G1
	cO = 0
	if base.B2i32(eN == cO)|base.B2i32(ao == cO) != 0 {
		goto ah
	}
ai:
	bm = as
aj:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ao == 1) != 0 {
		goto ak
	}
	bn = bm
al:
	eS = m.G1
	if eS == 0 {
		goto am
	}
	bp = r
	cQ = bn
an:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(ao == 2) != 0 {
		goto ao
	}
ap:
	eY = m.G1
	if eY == 0 {
		goto aq
	}
n:
	e8 = m.G1
	if e8 == 1 {
		d = 0
		goto a
	}
	goto C
Z:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 20
	eu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(E)))
	ew = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(E)+4))
	r = ev
	cJ = ez
	cK = ew
	cL = ex
	cM = ey
	goto aa
b:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bs
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ar
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 20
	goto n
ab:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	ao = eG
	goto ac
ad:
	eI = m.G0
	cN = eI - 16
	m.G0 = cN
	eJ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	eK = *(*int32)(unsafe.Add(a, uint32(r)))
	eL = *(*int32)(unsafe.Add(a, _consts[15]))
	ap = eL
	e = cN
	aq = eJ
	ar = eK
	goto ae
af:
	if ap != 0 {
		bm = ap
		goto aj
	}
	as = e + 12
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn7436(m, as)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bq = r
		br = as
		bs = 0
		goto b
	}
	goto ai
ak:
	m.StepsLeft = b - 1
	eQ = Fn6685(m, ar, aq)
	a = m.M
	b = m.StepsLeft
	cP = 1
	eR = m.G1
	if eR == cP {
		bq = r
		br = bm
		bs = cP
		goto b
	}
	bn = eQ
	goto al
am:
	bo = bn + 12
	eT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if eT != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = ar
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
		eV = *(*int32)(unsafe.Add(a, _consts[26]))
		bp = eV
		cQ = bo
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = r
	eU = *(*int32)(unsafe.Add(a, _consts[15]))
	if eU == 0 {
		goto ar
	}
as:
	m.G0 = e + 16
	goto n
ar:
	m.StepsLeft = b - 1
	Fn7439(m, e+12)
	a = m.M
	b = m.StepsLeft
	goto as
ao:
	m.StepsLeft = b - 1
	Fn2345(m, bp, 16879434, e)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		bq = bp
		br = cQ
		bs = 2
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	G = 0
	fa = m.G1
	if fa == 2 {
		goto at
	}
	s = 17869396
	cR = G
	cS = G
	cT = G
	cU = G
au:
	fk = m.G1
	if fk == 2 {
		goto av
	}
	at = G
aw:
	fr = m.G1
	if fr == 0 {
		goto ax
	}
	au = cR
	f = cS
	av = cT
	aw = cU
ay:
	fw = m.G1
	if fw == 0 {
		goto az
	}
	ax = au
aA:
	fx = m.G1
	cW = 0
	if base.B2i32(fx == cW)|base.B2i32(at == cW) != 0 {
		goto aB
	}
aC:
	bt = ax
aD:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(at == 1) != 0 {
		goto aE
	}
	bu = bt
aF:
	fC = m.G1
	if fC == 0 {
		goto aG
	}
	bw = s
	cY = bu
aH:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(at == 2) != 0 {
		goto aI
	}
aJ:
	fI = m.G1
	if fI == 0 {
		goto aK
	}
o:
	cZ = 1
	fS = m.G1
	if fS == cZ {
		d = cZ
		goto a
	}
	goto E
at:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 20
	fe = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(H)))
	fg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s = ff
	cR = fj
	cS = fg
	cT = fh
	cU = fi
	goto au
c:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = bz
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aw
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 20
	goto o
av:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	at = fq
	goto aw
ax:
	fs = m.G0
	cV = fs - 16
	m.G0 = cV
	ft = *(*int32)(unsafe.Add(a, uint32(s+4)))
	fu = *(*int32)(unsafe.Add(a, uint32(s)))
	fv = *(*int32)(unsafe.Add(a, _consts[15]))
	au = fv
	f = cV
	av = ft
	aw = fu
	goto ay
az:
	if au != 0 {
		bt = au
		goto aD
	}
	ax = f + 12
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn7436(m, ax)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bx = s
		by = ax
		bz = 0
		goto c
	}
	goto aC
aE:
	m.StepsLeft = b - 1
	fA = Fn6685(m, aw, av)
	a = m.M
	b = m.StepsLeft
	cX = 1
	fB = m.G1
	if fB == cX {
		bx = s
		by = bt
		bz = cX
		goto c
	}
	bu = fA
	goto aF
aG:
	bv = bu + 12
	fD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fD != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = aw
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
		fF = *(*int32)(unsafe.Add(a, _consts[26]))
		bw = fF
		cY = bv
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = s
	fE = *(*int32)(unsafe.Add(a, _consts[15]))
	if fE == 0 {
		goto aL
	}
aM:
	m.G0 = f + 16
	goto o
aL:
	m.StepsLeft = b - 1
	Fn7439(m, f+12)
	a = m.M
	b = m.StepsLeft
	goto aM
aI:
	m.StepsLeft = b - 1
	Fn2345(m, bw, 16879434, f)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		bx = bw
		by = cY
		bz = 2
		goto c
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	J = 0
	fU = m.G1
	if fU == 2 {
		goto aN
	}
	t = 17869488
	c0 = J
	c1 = J
	c2 = J
	c3 = J
aO:
	f4 = m.G1
	if f4 == 2 {
		goto aP
	}
	ay = J
aQ:
	gb = m.G1
	if gb == 0 {
		goto aR
	}
	az = c0
	g = c1
	aA = c2
	aB = c3
aS:
	gg = m.G1
	if gg == 0 {
		goto aT
	}
	aC = az
aU:
	gh = m.G1
	c5 = 0
	if base.B2i32(gh == c5)|base.B2i32(ay == c5) != 0 {
		goto aV
	}
aW:
	bA = aC
aX:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(ay == 1) != 0 {
		goto aY
	}
	bB = bA
aZ:
	gm = m.G1
	if gm == 0 {
		goto a0
	}
	bD = t
	c7 = bB
a1:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(ay == 2) != 0 {
		goto a2
	}
a3:
	gt = m.G1
	if gt == 0 {
		goto a4
	}
p:
	gD = m.G1
	if gD == 1 {
		d = 2
		goto a
	}
	goto G
aN:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(K)))
	f0 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	t = fZ
	c0 = f3
	c1 = f0
	c2 = f1
	c3 = f2
	goto aO
d:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = bG
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aB
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 20
	goto p
aP:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	ay = ga
	goto aQ
aR:
	gc = m.G0
	c4 = gc - 16
	m.G0 = c4
	gd = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ge = *(*int32)(unsafe.Add(a, uint32(t)))
	gf = *(*int32)(unsafe.Add(a, _consts[15]))
	az = gf
	g = c4
	aA = gd
	aB = ge
	goto aS
aT:
	if az != 0 {
		bA = az
		goto aX
	}
	aC = g + 12
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn7436(m, aC)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		bE = t
		bF = aC
		bG = 0
		goto d
	}
	goto aW
aY:
	m.StepsLeft = b - 1
	gk = Fn6685(m, aB, aA)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	gl = m.G1
	if gl == c6 {
		bE = t
		bF = bA
		bG = c6
		goto d
	}
	bB = gk
	goto aZ
a0:
	bC = bB + 12
	gn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if gn != 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = aB
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = aA
		gq = *(*int32)(unsafe.Add(a, _consts[26]))
		bD = gq
		c7 = bC
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = t
	gp = *(*int32)(unsafe.Add(a, _consts[15]))
	if gp == 0 {
		goto a5
	}
a6:
	m.G0 = g + 16
	goto p
a5:
	m.StepsLeft = b - 1
	Fn7439(m, g+12)
	a = m.M
	b = m.StepsLeft
	goto a6
a2:
	m.StepsLeft = b - 1
	Fn2345(m, bD, 16879434, g)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		bE = bD
		bF = c7
		bG = 2
		goto d
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	N = 0
	gF = m.G1
	if gF == 2 {
		goto a7
	}
	u = 17869580
	c8 = N
	c9 = N
	da = N
	db = N
a8:
	gP = m.G1
	if gP == 2 {
		goto a9
	}
	aD = N
ba:
	gW = m.G1
	if gW == 0 {
		goto bb
	}
	aE = c8
	h = c9
	aF = da
	aG = db
bc:
	g1 = m.G1
	if g1 == 0 {
		goto bd
	}
	aH = aE
be:
	g2 = m.G1
	dd = 0
	if base.B2i32(g2 == dd)|base.B2i32(aD == dd) != 0 {
		goto bf
	}
bg:
	bH = aH
bh:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(aD == 1) != 0 {
		goto bi
	}
	bI = bH
bj:
	g7 = m.G1
	if g7 == 0 {
		goto bk
	}
	bK = u
	df = bI
bl:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(aD == 2) != 0 {
		goto bm
	}
bn:
	hd = m.G1
	if hd == 0 {
		goto bo
	}
q:
	hn = m.G1
	if hn == 1 {
		d = 3
		goto a
	}
	goto I
a7:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 20
	gJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(O)))
	gL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	u = gK
	c8 = gO
	c9 = gL
	da = gM
	db = gN
	goto a8
e:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = bN
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aG
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 20
	goto q
a9:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	aD = gV
	goto ba
bb:
	gX = m.G0
	dc = gX - 16
	m.G0 = dc
	gY = *(*int32)(unsafe.Add(a, uint32(u+4)))
	gZ = *(*int32)(unsafe.Add(a, uint32(u)))
	g0 = *(*int32)(unsafe.Add(a, _consts[15]))
	aE = g0
	h = dc
	aF = gY
	aG = gZ
	goto bc
bd:
	if aE != 0 {
		bH = aE
		goto bh
	}
	aH = h + 12
	goto be
bf:
	m.StepsLeft = b - 1
	Fn7436(m, aH)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		bL = u
		bM = aH
		bN = 0
		goto e
	}
	goto bg
bi:
	m.StepsLeft = b - 1
	g5 = Fn6685(m, aG, aF)
	a = m.M
	b = m.StepsLeft
	de = 1
	g6 = m.G1
	if g6 == de {
		bL = u
		bM = bH
		bN = de
		goto e
	}
	bI = g5
	goto bj
bk:
	bJ = bI + 12
	g8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if g8 != 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = aG
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aF
		ha = *(*int32)(unsafe.Add(a, _consts[26]))
		bK = ha
		df = bJ
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = u
	g9 = *(*int32)(unsafe.Add(a, _consts[15]))
	if g9 == 0 {
		goto bp
	}
bq:
	m.G0 = h + 16
	goto q
bp:
	m.StepsLeft = b - 1
	Fn7439(m, h+12)
	a = m.M
	b = m.StepsLeft
	goto bq
bm:
	m.StepsLeft = b - 1
	Fn2345(m, bK, 16879434, h)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		bL = bK
		bM = df
		bN = 2
		goto e
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Q = 0
	hp = m.G1
	if hp == 2 {
		goto br
	}
	v = 17869672
	dg = Q
	dh = Q
	di = Q
	dj = Q
bs:
	hz = m.G1
	if hz == 2 {
		goto bt
	}
	aI = Q
bu:
	hG = m.G1
	if hG == 0 {
		goto bv
	}
	aJ = dg
	i = dh
	aK = di
	aL = dj
bw:
	hL = m.G1
	if hL == 0 {
		goto bx
	}
	aM = aJ
by:
	hM = m.G1
	dl = 0
	if base.B2i32(hM == dl)|base.B2i32(aI == dl) != 0 {
		goto bz
	}
bA:
	bO = aM
bB:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(aI == 1) != 0 {
		goto bC
	}
	bP = bO
bD:
	hR = m.G1
	if hR == 0 {
		goto bE
	}
	bR = v
	dn = bP
bF:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(aI == 2) != 0 {
		goto bG
	}
bH:
	hX = m.G1
	if hX == 0 {
		goto bI
	}
r:
	h7 = m.G1
	if h7 == 1 {
		d = 4
		goto a
	}
	goto K
br:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 20
	ht = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(R)))
	hv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	v = hu
	dg = hy
	dh = hv
	di = hw
	dj = hx
	goto bs
f:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = bU
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aL
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 20
	goto r
bt:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	aI = hF
	goto bu
bv:
	hH = m.G0
	dk = hH - 16
	m.G0 = dk
	hI = *(*int32)(unsafe.Add(a, uint32(v+4)))
	hJ = *(*int32)(unsafe.Add(a, uint32(v)))
	hK = *(*int32)(unsafe.Add(a, _consts[15]))
	aJ = hK
	i = dk
	aK = hI
	aL = hJ
	goto bw
bx:
	if aJ != 0 {
		bO = aJ
		goto bB
	}
	aM = i + 12
	goto by
bz:
	m.StepsLeft = b - 1
	Fn7436(m, aM)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		bS = v
		bT = aM
		bU = 0
		goto f
	}
	goto bA
bC:
	m.StepsLeft = b - 1
	hP = Fn6685(m, aL, aK)
	a = m.M
	b = m.StepsLeft
	dm = 1
	hQ = m.G1
	if hQ == dm {
		bS = v
		bT = bO
		bU = dm
		goto f
	}
	bP = hP
	goto bD
bE:
	bQ = bP + 12
	hS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if hS != 0 {
		*(*int32)(unsafe.Add(a, uint32(i))) = aL
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = aK
		hU = *(*int32)(unsafe.Add(a, _consts[26]))
		bR = hU
		dn = bQ
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = v
	hT = *(*int32)(unsafe.Add(a, _consts[15]))
	if hT == 0 {
		goto bJ
	}
bK:
	m.G0 = i + 16
	goto r
bJ:
	m.StepsLeft = b - 1
	Fn7439(m, i+12)
	a = m.M
	b = m.StepsLeft
	goto bK
bG:
	m.StepsLeft = b - 1
	Fn2345(m, bR, 16879434, i)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		bS = bR
		bT = dn
		bU = 2
		goto f
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	T = 0
	h9 = m.G1
	if h9 == 2 {
		goto bL
	}
	w = 17869764
	do = T
	dp = T
	dq = T
	dr = T
bM:
	ik = m.G1
	if ik == 2 {
		goto bN
	}
	aN = T
bO:
	ir = m.G1
	if ir == 0 {
		goto bP
	}
	aO = do
	j = dp
	aP = dq
	aQ = dr
bQ:
	iw = m.G1
	if iw == 0 {
		goto bR
	}
	aR = aO
bS:
	ix = m.G1
	dt = 0
	if base.B2i32(ix == dt)|base.B2i32(aN == dt) != 0 {
		goto bT
	}
bU:
	bV = aR
bV:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(aN == 1) != 0 {
		goto bW
	}
	bW = bV
bX:
	iC = m.G1
	if iC == 0 {
		goto bY
	}
	bY = w
	dv = bW
bZ:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(aN == 2) != 0 {
		goto b0
	}
b1:
	iI = m.G1
	if iI == 0 {
		goto b2
	}
s:
	iS = m.G1
	if iS == 1 {
		d = 5
		goto a
	}
	goto M
bL:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 20
	id = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(U)))
	ig = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(U)+4))
	w = ie
	do = ij
	dp = ig
	dq = ih
	dr = ii
	goto bM
g:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = b1
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = aQ
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 20
	goto s
bN:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	aN = iq
	goto bO
bP:
	is = m.G0
	ds = is - 16
	m.G0 = ds
	it = *(*int32)(unsafe.Add(a, uint32(w+4)))
	iu = *(*int32)(unsafe.Add(a, uint32(w)))
	iv = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = iv
	j = ds
	aP = it
	aQ = iu
	goto bQ
bR:
	if aO != 0 {
		bV = aO
		goto bV
	}
	aR = j + 12
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn7436(m, aR)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		bZ = w
		b0 = aR
		b1 = 0
		goto g
	}
	goto bU
bW:
	m.StepsLeft = b - 1
	iA = Fn6685(m, aQ, aP)
	a = m.M
	b = m.StepsLeft
	du = 1
	iB = m.G1
	if iB == du {
		bZ = w
		b0 = bV
		b1 = du
		goto g
	}
	bW = iA
	goto bX
bY:
	bX = bW + 12
	iD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if iD != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = aQ
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = aP
		iF = *(*int32)(unsafe.Add(a, _consts[26]))
		bY = iF
		dv = bX
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = w
	iE = *(*int32)(unsafe.Add(a, _consts[15]))
	if iE == 0 {
		goto b3
	}
b4:
	m.G0 = j + 16
	goto s
b3:
	m.StepsLeft = b - 1
	Fn7439(m, j+12)
	a = m.M
	b = m.StepsLeft
	goto b4
b0:
	m.StepsLeft = b - 1
	Fn2345(m, bY, 16879434, j)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		bZ = bY
		b0 = dv
		b1 = 2
		goto g
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	W = 0
	iU = m.G1
	if iU == 2 {
		goto b5
	}
	x = 17869856
	dw = W
	dx = W
	dy = W
	dz = W
b6:
	i4 = m.G1
	if i4 == 2 {
		goto b7
	}
	aS = W
b8:
	jb = m.G1
	if jb == 0 {
		goto b9
	}
	aT = dw
	k = dx
	aU = dy
	aV = dz
ca:
	jg = m.G1
	if jg == 0 {
		goto cb
	}
	aW = aT
cc:
	jh = m.G1
	dB = 0
	if base.B2i32(jh == dB)|base.B2i32(aS == dB) != 0 {
		goto cd
	}
ce:
	b2 = aW
cf:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(aS == 1) != 0 {
		goto cg
	}
	b3 = b2
ch:
	jm = m.G1
	if jm == 0 {
		goto ci
	}
	b5 = x
	dD = b3
cj:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(aS == 2) != 0 {
		goto ck
	}
cl:
	js = m.G1
	if js == 0 {
		goto cm
	}
t:
	jC = m.G1
	if jC == 1 {
		d = 6
		goto a
	}
	goto O
b5:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 20
	iY = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(X)))
	i0 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i2 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	x = iZ
	dw = i3
	dx = i0
	dy = i1
	dz = i2
	goto b6
h:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = b8
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = aV
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 20
	goto t
b7:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	aS = ja
	goto b8
b9:
	jc = m.G0
	dA = jc - 16
	m.G0 = dA
	jd = *(*int32)(unsafe.Add(a, uint32(x+4)))
	je = *(*int32)(unsafe.Add(a, uint32(x)))
	jf = *(*int32)(unsafe.Add(a, _consts[15]))
	aT = jf
	k = dA
	aU = jd
	aV = je
	goto ca
cb:
	if aT != 0 {
		b2 = aT
		goto cf
	}
	aW = k + 12
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn7436(m, aW)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		b6 = x
		b7 = aW
		b8 = 0
		goto h
	}
	goto ce
cg:
	m.StepsLeft = b - 1
	jk = Fn6685(m, aV, aU)
	a = m.M
	b = m.StepsLeft
	dC = 1
	jl = m.G1
	if jl == dC {
		b6 = x
		b7 = b2
		b8 = dC
		goto h
	}
	b3 = jk
	goto ch
ci:
	b4 = b3 + 12
	jn = *(*int32)(unsafe.Add(a, uint32(b4)))
	if jn != 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = aV
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = aU
		jp = *(*int32)(unsafe.Add(a, _consts[26]))
		b5 = jp
		dD = b4
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = x
	jo = *(*int32)(unsafe.Add(a, _consts[15]))
	if jo == 0 {
		goto cn
	}
co:
	m.G0 = k + 16
	goto t
cn:
	m.StepsLeft = b - 1
	Fn7439(m, k+12)
	a = m.M
	b = m.StepsLeft
	goto co
ck:
	m.StepsLeft = b - 1
	Fn2345(m, b5, 16879434, k)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		b6 = b5
		b7 = dD
		b8 = 2
		goto h
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Z = 0
	jE = m.G1
	if jE == 2 {
		goto cp
	}
	y = 17869948
	dE = Z
	dF = Z
	dG = Z
	dH = Z
cq:
	jO = m.G1
	if jO == 2 {
		goto cr
	}
	aX = Z
cs:
	jV = m.G1
	if jV == 0 {
		goto ct
	}
	aY = dE
	l = dF
	aZ = dG
	a0 = dH
cu:
	j0 = m.G1
	if j0 == 0 {
		goto cv
	}
	a1 = aY
cw:
	j1 = m.G1
	dJ = 0
	if base.B2i32(j1 == dJ)|base.B2i32(aX == dJ) != 0 {
		goto cx
	}
cy:
	b9 = a1
cz:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(aX == 1) != 0 {
		goto cA
	}
	ca = b9
cB:
	j6 = m.G1
	if j6 == 0 {
		goto cC
	}
	cc = y
	dL = ca
cD:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(aX == 2) != 0 {
		goto cE
	}
cF:
	kc = m.G1
	if kc == 0 {
		goto cG
	}
u:
	km = m.G1
	if km == 1 {
		d = 7
		goto a
	}
	goto Q
cp:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 20
	jI = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	jK = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	jN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	y = jJ
	dE = jN
	dF = jK
	dG = jL
	dH = jM
	goto cq
i:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = cf
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = a0
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 20
	goto u
cr:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	aX = jU
	goto cs
ct:
	jW = m.G0
	dI = jW - 16
	m.G0 = dI
	jX = *(*int32)(unsafe.Add(a, uint32(y+4)))
	jY = *(*int32)(unsafe.Add(a, uint32(y)))
	jZ = *(*int32)(unsafe.Add(a, _consts[15]))
	aY = jZ
	l = dI
	aZ = jX
	a0 = jY
	goto cu
cv:
	if aY != 0 {
		b9 = aY
		goto cz
	}
	a1 = l + 12
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn7436(m, a1)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		cd = y
		ce = a1
		cf = 0
		goto i
	}
	goto cy
cA:
	m.StepsLeft = b - 1
	j4 = Fn6685(m, a0, aZ)
	a = m.M
	b = m.StepsLeft
	dK = 1
	j5 = m.G1
	if j5 == dK {
		cd = y
		ce = b9
		cf = dK
		goto i
	}
	ca = j4
	goto cB
cC:
	cb = ca + 12
	j7 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if j7 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l))) = a0
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = aZ
		j9 = *(*int32)(unsafe.Add(a, _consts[26]))
		cc = j9
		dL = cb
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = y
	j8 = *(*int32)(unsafe.Add(a, _consts[15]))
	if j8 == 0 {
		goto cH
	}
cI:
	m.G0 = l + 16
	goto u
cH:
	m.StepsLeft = b - 1
	Fn7439(m, l+12)
	a = m.M
	b = m.StepsLeft
	goto cI
cE:
	m.StepsLeft = b - 1
	Fn2345(m, cc, 16879434, l)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		cd = cc
		ce = dL
		cf = 2
		goto i
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ac = 0
	ko = m.G1
	if ko == 2 {
		goto cJ
	}
	z = 17870040
	dM = ac
	dN = ac
	dO = ac
	dP = ac
cK:
	ky = m.G1
	if ky == 2 {
		goto cL
	}
	a2 = ac
cM:
	kF = m.G1
	if kF == 0 {
		goto cN
	}
	a3 = dM
	n = dN
	a4 = dO
	a5 = dP
cO:
	kK = m.G1
	if kK == 0 {
		goto cP
	}
	a6 = a3
cQ:
	kL = m.G1
	dR = 0
	if base.B2i32(kL == dR)|base.B2i32(a2 == dR) != 0 {
		goto cR
	}
cS:
	cg = a6
cT:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(a2 == 1) != 0 {
		goto cU
	}
	ch = cg
cV:
	kQ = m.G1
	if kQ == 0 {
		goto cW
	}
	cj = z
	dT = ch
cX:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(a2 == 2) != 0 {
		goto cY
	}
cZ:
	kW = m.G1
	if kW == 0 {
		goto c0
	}
v:
	k6 = m.G1
	if k6 == 1 {
		d = 8
		goto a
	}
	goto S
cJ:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 20
	ks = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(ad)))
	ku = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	kx = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	z = kt
	dM = kx
	dN = ku
	dO = kv
	dP = kw
	goto cK
j:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = cm
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = a5
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 20
	goto v
cL:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	a2 = kE
	goto cM
cN:
	kG = m.G0
	dQ = kG - 16
	m.G0 = dQ
	kH = *(*int32)(unsafe.Add(a, uint32(z+4)))
	kI = *(*int32)(unsafe.Add(a, uint32(z)))
	kJ = *(*int32)(unsafe.Add(a, _consts[15]))
	a3 = kJ
	n = dQ
	a4 = kH
	a5 = kI
	goto cO
cP:
	if a3 != 0 {
		cg = a3
		goto cT
	}
	a6 = n + 12
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn7436(m, a6)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		ck = z
		cl = a6
		cm = 0
		goto j
	}
	goto cS
cU:
	m.StepsLeft = b - 1
	kO = Fn6685(m, a5, a4)
	a = m.M
	b = m.StepsLeft
	dS = 1
	kP = m.G1
	if kP == dS {
		ck = z
		cl = cg
		cm = dS
		goto j
	}
	ch = kO
	goto cV
cW:
	ci = ch + 12
	kR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if kR != 0 {
		*(*int32)(unsafe.Add(a, uint32(n))) = a5
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = a4
		kT = *(*int32)(unsafe.Add(a, _consts[26]))
		cj = kT
		dT = ci
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = z
	kS = *(*int32)(unsafe.Add(a, _consts[15]))
	if kS == 0 {
		goto c1
	}
c2:
	m.G0 = n + 16
	goto v
c1:
	m.StepsLeft = b - 1
	Fn7439(m, n+12)
	a = m.M
	b = m.StepsLeft
	goto c2
cY:
	m.StepsLeft = b - 1
	Fn2345(m, cj, 16879434, n)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		ck = cj
		cl = dT
		cm = 2
		goto j
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	af = 0
	k8 = m.G1
	if k8 == 2 {
		goto c3
	}
	A = 17870132
	dU = af
	dV = af
	dW = af
	dX = af
c4:
	li = m.G1
	if li == 2 {
		goto c5
	}
	a7 = af
c6:
	lp = m.G1
	if lp == 0 {
		goto c7
	}
	a8 = dU
	o = dV
	a9 = dW
	ba = dX
c8:
	lu = m.G1
	if lu == 0 {
		goto c9
	}
	bb = a8
da:
	lv = m.G1
	dZ = 0
	if base.B2i32(lv == dZ)|base.B2i32(a7 == dZ) != 0 {
		goto db
	}
dc:
	cn = bb
dd:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(a7 == 1) != 0 {
		goto de
	}
	co = cn
df:
	lA = m.G1
	if lA == 0 {
		goto dg
	}
	cq = A
	d1 = co
dh:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(a7 == 2) != 0 {
		goto di
	}
dj:
	lG = m.G1
	if lG == 0 {
		goto dk
	}
w:
	lQ = m.G1
	if lQ == 1 {
		d = 9
		goto a
	}
	goto U
c3:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 20
	lc = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(ag)))
	le = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	lg = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	lh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	A = ld
	dU = lh
	dV = le
	dW = lf
	dX = lg
	goto c4
k:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = ct
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = ba
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 20
	goto w
c5:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 4
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	a7 = lo
	goto c6
c7:
	lq = m.G0
	dY = lq - 16
	m.G0 = dY
	lr = *(*int32)(unsafe.Add(a, uint32(A+4)))
	ls = *(*int32)(unsafe.Add(a, uint32(A)))
	lt = *(*int32)(unsafe.Add(a, _consts[15]))
	a8 = lt
	o = dY
	a9 = lr
	ba = ls
	goto c8
c9:
	if a8 != 0 {
		cn = a8
		goto dd
	}
	bb = o + 12
	goto da
db:
	m.StepsLeft = b - 1
	Fn7436(m, bb)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		cr = A
		cs = bb
		ct = 0
		goto k
	}
	goto dc
de:
	m.StepsLeft = b - 1
	ly = Fn6685(m, ba, a9)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	lz = m.G1
	if lz == d0 {
		cr = A
		cs = cn
		ct = d0
		goto k
	}
	co = ly
	goto df
dg:
	cp = co + 12
	lB = *(*int32)(unsafe.Add(a, uint32(cp)))
	if lB != 0 {
		*(*int32)(unsafe.Add(a, uint32(o))) = ba
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = a9
		lD = *(*int32)(unsafe.Add(a, _consts[26]))
		cq = lD
		d1 = cp
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = A
	lC = *(*int32)(unsafe.Add(a, _consts[15]))
	if lC == 0 {
		goto dl
	}
dm:
	m.G0 = o + 16
	goto w
dl:
	m.StepsLeft = b - 1
	Fn7439(m, o+12)
	a = m.M
	b = m.StepsLeft
	goto dm
di:
	m.StepsLeft = b - 1
	Fn2345(m, cq, 16879434, o)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		cr = cq
		cs = d1
		ct = 2
		goto k
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ai = 0
	lS = m.G1
	if lS == 2 {
		goto dn
	}
	B = 17870224
	d2 = ai
	d3 = ai
	d4 = ai
	d5 = ai
do:
	l2 = m.G1
	if l2 == 2 {
		goto dp
	}
	bc = ai
dq:
	l9 = m.G1
	if l9 == 0 {
		goto dr
	}
	bd = d2
	p = d3
	be = d4
	bf = d5
ds:
	me = m.G1
	if me == 0 {
		goto dt
	}
	bg = bd
du:
	mf = m.G1
	d7 = 0
	if base.B2i32(mf == d7)|base.B2i32(bc == d7) != 0 {
		goto dv
	}
dw:
	cu = bg
dx:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(bc == 1) != 0 {
		goto dy
	}
	cv = cu
dz:
	mk = m.G1
	if mk == 0 {
		goto dA
	}
	cx = B
	d9 = cv
dB:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(bc == 2) != 0 {
		goto dC
	}
dD:
	mq = m.G1
	if mq == 0 {
		goto dE
	}
x:
	mA = m.G1
	if mA == 1 {
		d = 10
		goto a
	}
	goto W
dn:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 20
	lW = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(aj)))
	lY = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	l0 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	l1 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	B = lX
	d2 = l1
	d3 = lY
	d4 = lZ
	d5 = l0
	goto do
l:
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = cA
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 4
	mw = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cy
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bf
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz + 20
	goto x
dp:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	bc = l8
	goto dq
dr:
	ma = m.G0
	d6 = ma - 16
	m.G0 = d6
	mb = *(*int32)(unsafe.Add(a, uint32(B+4)))
	mc = *(*int32)(unsafe.Add(a, uint32(B)))
	md = *(*int32)(unsafe.Add(a, _consts[15]))
	bd = md
	p = d6
	be = mb
	bf = mc
	goto ds
dt:
	if bd != 0 {
		cu = bd
		goto dx
	}
	bg = p + 12
	goto du
dv:
	m.StepsLeft = b - 1
	Fn7436(m, bg)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		cy = B
		cz = bg
		cA = 0
		goto l
	}
	goto dw
dy:
	m.StepsLeft = b - 1
	mi = Fn6685(m, bf, be)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	mj = m.G1
	if mj == d8 {
		cy = B
		cz = cu
		cA = d8
		goto l
	}
	cv = mi
	goto dz
dA:
	cw = cv + 12
	ml = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ml != 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = bf
		*(*int32)(unsafe.Add(a, uint32(p)+4)) = be
		mn = *(*int32)(unsafe.Add(a, _consts[26]))
		cx = mn
		d9 = cw
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = B
	mm = *(*int32)(unsafe.Add(a, _consts[15]))
	if mm == 0 {
		goto dF
	}
dG:
	m.G0 = p + 16
	goto x
dF:
	m.StepsLeft = b - 1
	Fn7439(m, p+12)
	a = m.M
	b = m.StepsLeft
	goto dG
dC:
	m.StepsLeft = b - 1
	Fn2345(m, cx, 16879434, p)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		cy = cx
		cz = d9
		cA = 2
		goto l
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	al = 0
	mC = m.G1
	if mC == 2 {
		goto dH
	}
	C = 17870316
	ea = al
	eb = al
	ec = al
	ed = al
dI:
	mM = m.G1
	if mM == 2 {
		goto dJ
	}
	bh = al
dK:
	mT = m.G1
	if mT == 0 {
		goto dL
	}
	bi = ea
	q = eb
	bj = ec
	bk = ed
dM:
	mY = m.G1
	if mY == 0 {
		goto dN
	}
	bl = bi
dO:
	mZ = m.G1
	ef = 0
	if base.B2i32(mZ == ef)|base.B2i32(bh == ef) != 0 {
		goto dP
	}
dQ:
	cB = bl
dR:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(bh == 1) != 0 {
		goto dS
	}
	cC = cB
dT:
	m4 = m.G1
	if m4 == 0 {
		goto dU
	}
	cE = C
	eh = cC
dV:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(bh == 2) != 0 {
		goto dW
	}
dX:
	na = m.G1
	if na == 0 {
		goto dY
	}
y:
	nk = m.G1
	if nk == 1 {
		d = 11
		goto a
	}
	goto Y
dH:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 20
	mG = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(am)))
	mI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(am)+16))
	mL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	C = mH
	ea = mL
	eb = mI
	ec = mJ
	ed = mK
	goto dI
m:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = cH
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(an))) = cF
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bk
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 20
	goto y
dJ:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 4
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	bh = mS
	goto dK
dL:
	mU = m.G0
	ee = mU - 16
	m.G0 = ee
	mV = *(*int32)(unsafe.Add(a, uint32(C+4)))
	mW = *(*int32)(unsafe.Add(a, uint32(C)))
	mX = *(*int32)(unsafe.Add(a, _consts[15]))
	bi = mX
	q = ee
	bj = mV
	bk = mW
	goto dM
dN:
	if bi != 0 {
		cB = bi
		goto dR
	}
	bl = q + 12
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn7436(m, bl)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		cF = C
		cG = bl
		cH = 0
		goto m
	}
	goto dQ
dS:
	m.StepsLeft = b - 1
	m2 = Fn6685(m, bk, bj)
	a = m.M
	b = m.StepsLeft
	eg = 1
	m3 = m.G1
	if m3 == eg {
		cF = C
		cG = cB
		cH = eg
		goto m
	}
	cC = m2
	goto dT
dU:
	cD = cC + 12
	m5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if m5 != 0 {
		*(*int32)(unsafe.Add(a, uint32(q))) = bk
		*(*int32)(unsafe.Add(a, uint32(q)+4)) = bj
		m7 = *(*int32)(unsafe.Add(a, _consts[26]))
		cE = m7
		eh = cD
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = C
	m6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if m6 == 0 {
		goto dZ
	}
d0:
	m.G0 = q + 16
	goto y
dZ:
	m.StepsLeft = b - 1
	Fn7439(m, q+12)
	a = m.M
	b = m.StepsLeft
	goto d0
dW:
	m.StepsLeft = b - 1
	Fn2345(m, cE, 16879434, q)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		cF = cE
		cG = eh
		cH = 2
		goto m
	}
	goto dX
dY:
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
	if o == 17887224 {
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
	Fn2371(m, g, 17887224)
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
	Fn2372(m, c, 16834528)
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
	am = *(*int32)(unsafe.Add(a, _consts[27]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, p, 16780507, 0)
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
	if n == 17887224 {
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
	Fn2371(m, g, 17887224)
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
	Fn2372(m, c, 16834528)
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
	ak = *(*int32)(unsafe.Add(a, _consts[27]))
	p = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, p, 16780507, 0)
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
	i = 17887224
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
	a9 = Fn2826(m, C, z, A, i)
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
	bF = *(*int32)(unsafe.Add(a, _consts[28]))
	H = bF
	goto O
P:
	m.StepsLeft = b - 1
	bH = Fn2825(m, H, 24, 18007488)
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 908
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 909
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 17887300
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	bX = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	o = ce
	goto aa
ab:
	m.StepsLeft = b - 1
	cg = Fn2815(m, o, 8, 40)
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
	Fn6851(m, p)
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
	cN = Fn6854(m, p, O, P)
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
func Fn1318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ar, as, at, au, av, o, aw, ax, ay, az, p, c, P, Q, aA int32
	var aB, aC, aD, aE, aF, aG, q, aH, R, S, B, h, aI, T, r, aJ int32
	var aK, aL, aM, aN, C, aO, aP, aQ, d, i, U, aR, aS, aT, aU, aV int32
	var aW, aX, j, aY, e, aZ, a0, V, W, X, f, g, a1, D, Y, a2 int32
	var Z, a3, a4, a5, aa, a6, k, ab, l, n, a7, ac, a8, a9, ad, E int32
	var F, ba, bb, s, bc, bd, be, ae, af, ag, bf, bg, G, bh, bi, bj int32
	var t, u, v, w, bk, bl, bm, bn, bo, bp, H, bq, br, bs, ah, bt int32
	var x, bu, I, bv, ai, bw, aj, bx, ak, by, al, am, an, J, bz, bA int32
	var ao, bB, ap, y, bC, K, bD, aq, bE, bF, L, N, O, bG, bH, bI int32
	var bJ, bK, bL, z, bM, bN, bO int32
	A = 0
	ar = m.G1
	if ar == 2 {
		goto g
	}
	p = l0
	c = l1
	P = A
	Q = A
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	q = A
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	B = P
	h = Q
l:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(q == T) != 0 {
		goto m
	}
	x = p
n:
	bu = m.G1
	if bu != 0 {
		goto o
	}
	I = base.B2i32(c == 0)
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	J = I
r:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	ap = J
t:
	y = ap
e:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	K = y
v:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(q == 2) != 0 {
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
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aw
	c = az
	P = ax
	Q = ay
	goto h
c:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = O
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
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
	q = aG
	goto j
k:
	R = m.G0
	S = R - 16
	m.G0 = S
	B = R
	h = S
	goto l
m:
	r = 0
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	d = p
	i = r
	U = r
A:
	aR = m.G1
	if aR == 2 {
		goto B
	}
	j = r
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
	X = r
	f = i
	g = e
G:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
I:
	a2 = m.G1
	Z = 0
	if base.B2i32(a2 == Z)|base.B2i32(j == Z) != 0 {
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
	l = f
	n = g
d:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 1) != 0 {
		goto O
	}
P:
	a9 = m.G1
	if a9 == 0 {
		goto Q
	}
	ad = d
	E = l
	F = n
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	s = ad
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	ae = s
	af = E
	ag = F
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
	G = ae
Z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(j == 3) != 0 {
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
		L = p
		N = B
		O = 0
		goto c
	}
	x = ah
	goto n
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	d = aO
	i = aQ
	U = aP
	goto A
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = w
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(H))) = t
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	ah = 0
	goto f
B:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	j = aX
	goto C
D:
	e = U
	goto E
F:
	if e != 0 {
		l = i
		n = e
		goto d
	}
	if d&3 != 0 {
		l = i
		n = e
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0&31 != 12 {
		l = i
		n = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = V & -2
	X = W
	f = V
	g = W
	goto G
H:
	D = X
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17887312 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if Y != 0 {
		D = Y
		goto ad
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn2371(m, g, 17887312)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		t = d
		u = f
		v = g
		w = 0
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aa = d + 20
	if f&1 == 0 {
		goto ae
	}
	k = aa
af:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab&1 == 0 {
		ad = k
		E = f
		F = g
		goto R
	}
	if ab&64 != 0 {
		ae = k
		af = f
		ag = g
		goto X
	}
	ah = k
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = a6
	goto af
O:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16861593)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a8 = m.G1
	if a8 == ac {
		t = d
		u = l
		v = n
		w = ac
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	s = bb
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, s, 16834585, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		t = s
		u = E
		v = F
		w = 2
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bg = *(*int32)(unsafe.Add(a, _consts[31]))
	G = bg
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, G, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		t = G
		u = af
		v = ag
		w = 3
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	I = B
	goto p
q:
	if I != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 5 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw <= 0 {
		goto b
	}
	aj = c + 16
	if ai&8192 != 0 {
		goto ag
	}
	ak = aj
ah:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	y = by
	goto e
b:
	al = 1
	am = 0
	an = base.B2i32(c&al == am)
	if an == am {
		y = c >> (uint(al) % 32)
		goto e
	}
	J = an
	goto r
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bx
	goto ah
s:
	m.StepsLeft = b - 1
	bA = Fn4254(m, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bB = m.G1
	if bB == ao {
		L = x
		N = J
		O = ao
		goto c
	}
	ap = bA
	goto t
u:
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(y)
	K = h + 15
	goto v
w:
	aq = 1
	m.StepsLeft = b - 1
	Fn1367(m, x, K, aq)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == aq {
		L = x
		N = K
		O = 2
		goto c
	}
	goto x
y:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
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
	if G == 17887312 {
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
	Fn2371(m, g, 17887312)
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
	Fn2372(m, d, 16861593)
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
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	w = bb
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, w, 16834585, 0)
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
	bg = *(*int32)(unsafe.Add(a, _consts[31]))
	J = bg
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16798448, 0)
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
	bA = Fn4254(m, c)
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
func Fn1523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, G, H, I, J, K, p, L, N, O, d, g, c, P, Q, R int32
	var S, T, U, V, e, W, X, t, u, Y, v, Z, w, x, aa, ab int32
	var y, ac, z, ad, A, k, f, ae, l, af, ag, B, ah, C, ai, n int32
	var aj, ak, al, o, am, an, ao, D, ap, q, E, aq, F, ar, as, h int32
	var i, j, at, au, av, aw, ax, ay, r, az, aA, aB int32
	s = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	d = l0
	g = l1
	c = l2
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	e = s
e:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto f
	}
	t = base.B2i32(2 <= uint32(d))
g:
	if t != 0 {
		goto h
	}
	u = 1
i:
	if u != 0 {
		goto j
	}
	q = d
	E = g
k:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(e == 4) != 0 {
		goto l
	}
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d = L
	g = N
	c = O
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = V
	goto e
f:
	t = s
	goto g
h:
	u = W
	goto i
j:
	Y = m.G1
	if d != 0 {
		goto o
	}
	v = 1
p:
	if v != 0 {
		goto q
	}
	z = d
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	k = z
	f = g
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	l = k
v:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	C = l
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	n = C
z:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	o = n
B:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	D = o
D:
	ap = m.G1
	if ap == 0 {
		goto E
	}
	q = D
	E = f
	goto k
o:
	v = Y
	goto p
q:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(e == w) != 0 {
		goto F
	}
	y = d
G:
	ac = m.G1
	if ac == 0 {
		goto H
	}
	z = y
	goto r
F:
	x = 1
	m.StepsLeft = b - 1
	aa = Fn1465(m, c, x)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == x {
		h = d
		i = g
		j = 0
		goto a
	}
	y = aa
	goto G
H:
	m.StepsLeft = b
	return c
s:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	k = A
	f = base.B2i32(A&1 == 0)
	goto t
u:
	if f != 0 {
		n = k
		goto z
	}
	l = k >> 1
	goto v
w:
	m.StepsLeft = b - 1
	ag = Fn1465(m, c, l)
	a = m.M
	b = m.StepsLeft
	B = 1
	ah = m.G1
	if ah == B {
		h = l
		i = f
		j = B
		goto a
	}
	C = ag
	goto x
y:
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	ak = Fn4254(m, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		h = n
		i = f
		j = 2
		goto a
	}
	o = ak
	goto B
C:
	m.StepsLeft = b - 1
	an = Fn1465(m, c, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = o
		i = f
		j = 3
		goto a
	}
	D = an
	goto D
E:
	m.StepsLeft = b
	return c
l:
	F = 1
	m.StepsLeft = b - 1
	Fn6954(m, q, 0, F)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == F {
		h = q
		i = E
		j = 4
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1654(m *base.Module, l0 int32, l1 int32) int32 {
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
	ai = Fn1649(m, x)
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
	al = Fn1619(m, l)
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
	ao = Fn1655(m, f, u)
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
func Fn1730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bt = Fn5829(m, s, t, ak)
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
	bz = Fn5829(m, J, K, L)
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
	Fn2967(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
T:
	bP = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	Fn6324(m, bP)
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
	bS = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[32])))
	N = bS
	goto W
w:
	m.StepsLeft = b - 1
	Fn2365(m, 16807696, i)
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
	ci = Fn5829(m, z, A, az)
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
	co = Fn5829(m, S, T, U)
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
	Fn6324(m, cT)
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
	Fn3314(m, Z)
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
	Fn2967(m, c0)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2967(m, e)
	a = m.M
	b = m.StepsLeft
	goto aA
D:
	m.G0 = i + 16
	m.StepsLeft = b
	return 0
}
func Fn1871(m *base.Module, l0 int32) int32 {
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
	bB = Fn3077(m, o, 1924)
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
	bS = Fn4254(m, g)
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
	cc = Fn3077(m, q, 1924)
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
	ct = Fn4254(m, h)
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
	ac = *(*int64)(unsafe.Add(a, _consts[33]))
	aa = c + 16
	ad = *(*int64)(unsafe.Add(a, _consts[34]))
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
func Fn1981(m *base.Module, l0 int32) int32 {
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
	b9 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	ca = Fn2931(m, 24)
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
	cd = Fn2815(m, j, 8199, 24)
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
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aM
	v = aM
	goto U
V:
	m.StepsLeft = b - 1
	ci = Fn2814(m, v, u, 7, 24)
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
	cm = Fn2889(m, 0, 4)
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
	cB = *(*int32)(unsafe.Add(a, _consts[15]))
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
	aX = *(*int32)(unsafe.Add(a, _consts[23]))
	aY = *(*int32)(unsafe.Add(a, _consts[15]))
	if aY != 0 {
		A = aY
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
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
	a6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if a6 != 0 {
		aj = a6
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn7437(m, ak, C, z)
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
	df = *(*int32)(unsafe.Add(a, _consts[36]))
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
	dA = *(*int32)(unsafe.Add(a, _consts[2]))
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
	dC = Fn2815(m, J, 8, K)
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
	bg = 17891680
aV:
	N = e + 16
	O = bg
	goto aG
aU:
	bg = 17891568
	goto aV
aH:
	m.StepsLeft = b - 1
	dI = Fn5804(m, N, O, c)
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
	dO = *(*int32)(unsafe.Add(a, _consts[26]))
	am = dO
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16936201, 0)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[36]))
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
	aw = 1231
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
	eo = Fn5833(m, av, 3470, aA, ay, aA)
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
	eC = *(*int32)(unsafe.Add(a, _consts[15]))
	if eC == 0 {
		goto a6
	}
a7:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return eH
a6:
	S = *(*int32)(unsafe.Add(a, _consts[23]))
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
func Fn1995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a0 <= ab {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<4)+uint32(_consts[38])))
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
	N = Fn8202(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bk)
	u = c + 4
	f = c
	O = N
	goto V
W:
	m.StepsLeft = b - 1
	bm = Fn5883(m, u)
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
	bq = Fn5867(m, 18654384, v, Q)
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
	Fn1426(m, D, d, w)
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
	bV = Fn8202(m, n)
	a = m.M
	b = m.StepsLeft
	S = bV
	goto ai
aj:
	m.StepsLeft = b - 1
	bX = Fn6033(m, n, S)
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
	cb = Fn3127(m, E, T, x)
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
func Fn2070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b1 = *(*int32)(unsafe.Add(a, _consts[35]))
	D = b1
	goto T
U:
	m.StepsLeft = b - 1
	b3 = Fn1414(m, D, f)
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
	Fn1418(m, d, 0, f, C, d)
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
	Fn6967(m, 16832027, 2, aX)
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
	cN = Fn7128(m, ae, J, K, ak, al, al, al, K)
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
	c4 = Fn7129(m, r)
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
	Fn6967(m, 16832027, 2, bi)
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
	dy = Fn7128(m, au, Q, ap, aq, R, R, R, R)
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
	dO = Fn1428(m, U, S)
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
func Fn2072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b1 = *(*int32)(unsafe.Add(a, _consts[35]))
	D = b1
	goto T
U:
	m.StepsLeft = b - 1
	b3 = Fn1414(m, D, f)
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
	Fn1418(m, d, 0, f, C, d)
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
	Fn6967(m, 16832027, 2, aX)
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
	cN = Fn7128(m, ae, J, K, ak, al, al, al, K)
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
	c4 = Fn7129(m, r)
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
	Fn6967(m, 16832027, 2, bi)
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
	dy = Fn7128(m, au, Q, ap, aq, R, R, R, R)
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
	dO = Fn1428(m, U, S)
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
func Fn2084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, aq, ar, as, at, f, au, av, aw, ax, ay, P, k, g, h, Q int32
	var az, aA, aB, aC, aD, aE, aF, l, aG, aH, R, d, n, aI, aJ, aK int32
	var S, x, aL, aM, aN, aO, aP, o, aQ, aR, aS, aT, e, p, T, y int32
	var aU, aV, aW, aX, aY, aZ, a0, z, a1, a2, q, a3, U, a4, a5, c int32
	var a6, A, a7, a8, V, a9, ba, W, bb, X, Y, Z, bc, bd, be, bf int32
	var bg, bh, r, bi, bj, bk, B, bl, aa, i, bm, bn, s, t, bo, bp int32
	var bq, br, bs, bt, u, bu, bv, bw, bx, v, C, D, E, by, bz, bA int32
	var bB, bC, bD, bE, bF, ab, ac, bG, bH, ad, bI, bJ, bK, bL, bM, bN int32
	var bO, w, bP, bQ, bR, ae, af, bS, F, bT, G, bU, ag, H, bV, ah int32
	var bW, bX, bY, bZ, b0, b1, b2, ai, b3, b4, b5, b6, b7, b8, b9, aj int32
	var ca, cb, ak, al, I, cc, am, cd, ce, cf, cg, ch, ci, cj, an, ck int32
	var cl, cm, cn, co, cp, cq, ao, cr, J, K, L, N, O, cs, ct, cu int32
	var cv, cw, cx, j, cy, cz, cA int32
	ap = m.G1
	if ap == 2 {
		goto g
	}
	P = l0
	k = l1
	g = l2
	h = l3
	Q = l4
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	l = 0
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	d = P
	n = Q
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
n:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(l == S) != 0 {
		goto o
	}
	aa = n
p:
	i = aa
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	s = g
	t = h
r:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	F = s
t:
	bT = m.G1
	if bT != 0 {
		goto u
	}
	G = base.B2i32(F&-3 == 0)
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	H = d
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	ao = H
B:
	cr = m.G1
	if cr == 0 {
		goto C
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
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = au
	k = av
	g = aw
	h = ax
	Q = ay
	goto h
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = O
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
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
	R = aH - 16
	m.G0 = R
	d = R
	n = 2
	goto l
m:
	switch g {
	case 0:
		i = n
		goto d
	case 1:
		goto D
	default:
	}
	goto n
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	i = aJ
	goto d
o:
	x = 0
	aL = m.G1
	if aL == 2 {
		goto E
	}
	e = g
	p = h
	T = x
	y = x
F:
	aU = m.G1
	if aU == 2 {
		goto G
	}
	z = x
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	q = T
J:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(z == U) != 0 {
		goto K
	}
	c = q
L:
	a6 = m.G1
	if a6 != 0 {
		goto M
	}
	A = base.B2i32(e <= 0)
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
P:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(z == 1) != 0 {
		goto Q
	}
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
b:
	bb = m.G1
	if bb == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		J = d
		K = g
		L = h
		N = n
		O = 0
		goto a
	}
	aa = B
	goto p
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aQ
	p = aT
	T = aR
	y = aS
	goto F
e:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	B = 0
	goto c
G:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	z = a0
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[35]))
	q = a2
	goto J
K:
	m.StepsLeft = b - 1
	a4 = Fn1414(m, q, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		X = q
		Y = y
		Z = 0
		goto e
	}
	c = a4
	goto L
M:
	A = y
	goto N
O:
	if A != 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1418(m, c, 0, e, p, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	a9 = m.G1
	if a9 == V {
		X = c
		Y = A
		Z = V
		goto e
	}
	goto R
S:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W&-4161537 | e<<15
	B = c
	goto c
T:
	B = c
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	s = bn
	t = d + 12
	goto r
s:
	bp = m.G1
	if bp == 2 {
		goto U
	}
	v = s
	C = 141
	D = 1
	E = t
V:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto W
	}
	ab = 0
X:
	if base.B2i32(by == 0)|base.B2i32(ab == 0) != 0 {
		goto Y
	}
	ad = v
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = 1
	bS = m.G1
	if bS == af {
		J = d
		K = s
		L = t
		N = i
		O = af
		goto a
	}
	F = ae
	goto t
U:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bu
	C = bv
	D = bw
	E = bx
	goto V
ab:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = E
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	ae = 0
	goto f
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ab = bF
	goto X
Y:
	ac = 1
	m.StepsLeft = b - 1
	bG = Fn7002(m, v, C, D, E, ac)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == ac {
		goto ab
	}
	ad = bG
	goto Z
aa:
	ae = ad
	goto f
u:
	G = F
	goto v
w:
	if G != 0 {
		ao = d
		goto B
	}
	ag = k + 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = 6
	H = ag
	goto x
y:
	ah = 0
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	ai = ah
ad:
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	aj = ah
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	I = ai
ah:
	cc = m.G1
	am = 0
	if base.B2i32(cc == am)|base.B2i32(aj == am) != 0 {
		goto ai
	}
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
al:
	cp = m.G1
	if cp == 1 {
		J = H
		K = G
		L = t
		N = i
		O = 2
		goto a
	}
	goto z
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ai = b2
	goto ad
am:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + an
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = I
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + an
	goto al
ae:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aj = b9
	goto af
ag:
	cb = m.G0
	ak = cb - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	I = al
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn7207(m, I, 2)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = ao + 16
	m.StepsLeft = b
	return 2
}
func Fn2090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, aq, ar, as, at, f, au, av, aw, ax, ay, P, k, g, h, Q int32
	var az, aA, aB, aC, aD, aE, aF, l, aG, aH, R, d, n, aI, aJ, aK int32
	var S, x, aL, aM, aN, aO, aP, o, aQ, aR, aS, aT, e, p, T, y int32
	var aU, aV, aW, aX, aY, aZ, a0, z, a1, a2, q, a3, U, a4, a5, c int32
	var a6, A, a7, a8, V, a9, ba, W, bb, X, Y, Z, bc, bd, be, bf int32
	var bg, bh, r, bi, bj, bk, B, bl, aa, i, bm, bn, s, t, bo, bp int32
	var bq, br, bs, bt, u, bu, bv, bw, bx, v, C, D, E, by, bz, bA int32
	var bB, bC, bD, bE, bF, ab, ac, bG, bH, ad, bI, bJ, bK, bL, bM, bN int32
	var bO, w, bP, bQ, bR, ae, af, bS, F, bT, G, bU, ag, H, bV, ah int32
	var bW, bX, bY, bZ, b0, b1, b2, ai, b3, b4, b5, b6, b7, b8, b9, aj int32
	var ca, cb, ak, al, I, cc, am, cd, ce, cf, cg, ch, ci, cj, an, ck int32
	var cl, cm, cn, co, cp, cq, ao, cr, J, K, L, N, O, cs, ct, cu int32
	var cv, cw, cx, j, cy, cz, cA int32
	ap = m.G1
	if ap == 2 {
		goto g
	}
	P = l0
	k = l1
	g = l2
	h = l3
	Q = l4
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	l = 0
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	d = P
	n = Q
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
n:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(l == S) != 0 {
		goto o
	}
	aa = n
p:
	i = aa
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	s = g
	t = h
r:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	F = s
t:
	bT = m.G1
	if bT != 0 {
		goto u
	}
	G = base.B2i32(F&-3 == 0)
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	H = d
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	ao = H
B:
	cr = m.G1
	if cr == 0 {
		goto C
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
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = au
	k = av
	g = aw
	h = ax
	Q = ay
	goto h
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = O
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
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
	R = aH - 16
	m.G0 = R
	d = R
	n = 2
	goto l
m:
	switch g {
	case 0:
		i = n
		goto d
	case 1:
		goto D
	default:
	}
	goto n
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	i = aJ
	goto d
o:
	x = 0
	aL = m.G1
	if aL == 2 {
		goto E
	}
	e = g
	p = h
	T = x
	y = x
F:
	aU = m.G1
	if aU == 2 {
		goto G
	}
	z = x
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	q = T
J:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(z == U) != 0 {
		goto K
	}
	c = q
L:
	a6 = m.G1
	if a6 != 0 {
		goto M
	}
	A = base.B2i32(e <= 0)
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
P:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(z == 1) != 0 {
		goto Q
	}
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
b:
	bb = m.G1
	if bb == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		J = d
		K = g
		L = h
		N = n
		O = 0
		goto a
	}
	aa = B
	goto p
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aQ
	p = aT
	T = aR
	y = aS
	goto F
e:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	B = 0
	goto c
G:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	z = a0
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[35]))
	q = a2
	goto J
K:
	m.StepsLeft = b - 1
	a4 = Fn1414(m, q, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		X = q
		Y = y
		Z = 0
		goto e
	}
	c = a4
	goto L
M:
	A = y
	goto N
O:
	if A != 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1418(m, c, 0, e, p, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	a9 = m.G1
	if a9 == V {
		X = c
		Y = A
		Z = V
		goto e
	}
	goto R
S:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W&-4161537 | e<<15
	B = c
	goto c
T:
	B = c
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	s = bn
	t = d + 12
	goto r
s:
	bp = m.G1
	if bp == 2 {
		goto U
	}
	v = s
	C = 141
	D = 1
	E = t
V:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto W
	}
	ab = 0
X:
	if base.B2i32(by == 0)|base.B2i32(ab == 0) != 0 {
		goto Y
	}
	ad = v
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = 1
	bS = m.G1
	if bS == af {
		J = d
		K = s
		L = t
		N = i
		O = af
		goto a
	}
	F = ae
	goto t
U:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bu
	C = bv
	D = bw
	E = bx
	goto V
ab:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = E
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	ae = 0
	goto f
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ab = bF
	goto X
Y:
	ac = 1
	m.StepsLeft = b - 1
	bG = Fn7002(m, v, C, D, E, ac)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == ac {
		goto ab
	}
	ad = bG
	goto Z
aa:
	ae = ad
	goto f
u:
	G = F
	goto v
w:
	if G != 0 {
		ao = d
		goto B
	}
	ag = k + 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	H = ag
	goto x
y:
	ah = 0
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	ai = ah
ad:
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	aj = ah
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	I = ai
ah:
	cc = m.G1
	am = 0
	if base.B2i32(cc == am)|base.B2i32(aj == am) != 0 {
		goto ai
	}
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
al:
	cp = m.G1
	if cp == 1 {
		J = H
		K = G
		L = t
		N = i
		O = 2
		goto a
	}
	goto z
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ai = b2
	goto ad
am:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + an
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = I
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + an
	goto al
ae:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aj = b9
	goto af
ag:
	cb = m.G0
	ak = cb - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	I = al
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn7207(m, I, 2)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = ao + 16
	m.StepsLeft = b
	return 2
}
func Fn2133(m *base.Module, l0 int32) {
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
	bQ = Fn1621(m, w)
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
	bW = Fn1659(m, c, 3)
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
	b1 = Fn6483(m, 2596, 3, f, U)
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
	cw = *(*int32)(unsafe.Add(a, _consts[39]))
	B = cw
	goto aj
ak:
	ac = 1
	m.StepsLeft = b - 1
	cy = Fn1604(m, B, ac, ac)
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
	c6 = Fn1621(m, F)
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
	dc = Fn1659(m, d, 3)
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
	dh = Fn6483(m, 2596, 3, g, aj)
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
	Fn2819(m, e, ao)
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
func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aZ = Fn7050(m, o, D, X)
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
	bd = *(*int32)(unsafe.Add(a, _consts[40]))
	be = m.G0
	ab = 16
	E = be - ab
	m.G0 = E
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ac
	bf = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	m.StepsLeft = b - 1
	bg = Fn6940(m, bf)
	a = m.M
	b = m.StepsLeft
	m.G0 = E + ab
	bh = *(*int32)(unsafe.Add(a, _consts[41]))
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
	q = 17889008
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
	bG = Fn2826(m, J, G, H, q)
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
	bX = Fn2196(m, c, g, h, am, am, 1483, an, i)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn6851(m, s)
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
	ck = Fn6854(m, s, Q, R)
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
func Fn2310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, _consts[43]))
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
	aY = Fn6838(m, n, C, 2)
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
	bv = Fn1419(m, o, p)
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
	b1 = Fn2815(m, ah, 20506, 16)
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
	cf = Fn2311(m, K, i, B, j, 0)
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
func Fn2376(m *base.Module, l0 int32, l1 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, _consts[44]))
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
	a1 = Fn6990(m, p, x, y, z, 10, U)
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
	bz = Fn6990(m, s, B, C, D, 10, E)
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
	b9 = Fn4449(m, d, 5, 16845851, 3377)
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
func Fn2389(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aH = *(*int32)(unsafe.Add(a, _consts[21]))
	if g != 0 {
		goto w
	}
	V = 16856317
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
	aI = *(*int32)(unsafe.Add(a, _consts[19]))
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
	W = 16850792
	goto z
A:
	D = 16836156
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
	F = 16806580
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
	a4 = Fn5793(m, q, F, r)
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
	a7 = Fn2349(m, E, t)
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
	Fn2474(m, G)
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
		i = 18652948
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
	ad = 18654428
X:
	i = ad
	goto a
V:
	i = 18652944
	goto a
U:
	i = 18652940
	goto a
W:
	ad = 18652876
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
	N = 16806622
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
	bK = Fn5793(m, x, N, y)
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
	bN = Fn2349(m, L, A)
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
	Fn2474(m, O)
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
func Fn2407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aY = Fn7115(m, c, 3345, A, A)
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
	bt = Fn7050(m, w, B, ae)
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
	bH = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn6851(m, x)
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
	b1 = Fn6854(m, x, E, F)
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
func Fn2555(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = 17890832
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
	aQ = Fn2826(m, C, z, A, k)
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
	a8 = Fn4254(m, c)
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
	bb = Fn6445(m, 1669, l, -1, 0, 4)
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
	bf = *(*int32)(unsafe.Add(a, _consts[46]))
	o = bf
	goto u
v:
	bh = m.G1
	if bh == 2 {
		goto M
	}
	p = o
	E = 16815834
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
	bw = Fn2444(m, p, E)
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
	Fn2474(m, G)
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
func Fn2562(m *base.Module, l0 int32) int32 {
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
	if o == 17890832 {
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
	Fn2371(m, e, 17890832)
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
	aQ = Fn4410(m, i)
	a = m.M
	b = m.StepsLeft
	y = aQ
	goto L
M:
	m.StepsLeft = b - 1
	aS = Fn5911(m, y, i)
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
	Fn2372(m, j, 16815930)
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
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	V = Fn6445(m, 1690, i, -1, u, 4)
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
	Z = *(*int32)(unsafe.Add(a, _consts[46]))
	switch Z - 44 {
	case 0, 10:
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 16795492
	q = d + 20
	goto n
o:
	m.StepsLeft = b - 1
	ab = Fn2500(m, 1638, q, 0)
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
func Fn2611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	V = Fn6445(m, 1690, i, -1, u, 4)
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
	Z = *(*int32)(unsafe.Add(a, _consts[46]))
	switch Z - 44 {
	case 0, 10:
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 16795547
	q = d + 20
	goto n
o:
	m.StepsLeft = b - 1
	ab = Fn2500(m, 1638, q, 0)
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
func Fn2650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, L, N, O, P, d, Q, R, S, T, U, V, W, l, e int32
	var n, w, x, y, o, X, Y, Z, aa, ab, ac, ad, z, ae, p, q int32
	var af, A, c, B, h, C, ag, ah, r, ai, i, D, E, aj, s, j int32
	var ak, F, t, al, G, am, an, H, ao, I, u, J, k, ap, aq, v int32
	var ar, as, at, au, av, aw, ax, f, ay, az, aA int32
	g = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	l = l0
	e = l1
	n = l2
	w = g
	x = g
	y = g
	o = 1
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	z = g
e:
	ae = m.G1
	if ae == 0 {
		goto f
	}
	p = w
	q = x
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	A = q
i:
	c = l
	B = p
	h = A
	C = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = m.G1
	if ag == 0 {
		goto k
	}
	r = B
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	s = r
	j = C
n:
	ak = m.G1
	if j != 0 {
		goto o
	}
	F = 1
p:
	t = 0
	al = m.G1
	if base.B2i32(al == t)|base.B2i32(z == t) != 0 {
		goto q
	}
	G = t
r:
	if G != 0 {
		goto s
	}
	H = s
t:
	ao = m.G1
	if ao != 0 {
		goto u
	}
	I = H + c
v:
	u = h
	J = j
	k = I
w:
	ap = m.G1
	if ap == 0 {
		goto x
	}
y:
	v = u
a:
	ar = m.G1
	if ar == 0 {
		goto z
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
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = Q
	e = W
	n = S
	w = T
	x = U
	y = V
	o = R
	goto c
A:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = j
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 28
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
	z = ad
	goto e
f:
	p = base.B2i32(uint32(e) <= uint32(l))
	q = 0
	goto g
h:
	if p != 0 {
		v = q
		goto a
	}
	A = 0
	goto i
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	r = base.B2i32(ah != 47)
	goto l
m:
	if r != 0 {
		s = 1
		j = base.B2i32(o == 0)
		goto n
	}
	i = c + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(i) {
		v = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = i + 1
	aj = base.B2i32(D == 47)
	if D == 47 {
		i = E
		goto B
	}
	u = c
	J = aj
	k = E - 1
	goto w
o:
	F = ak
	goto p
q:
	G = F
	goto r
s:
	m.StepsLeft = b - 1
	am = Fn1959(m, c, e, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto A
	}
	H = am
	goto t
u:
	I = c
	goto v
x:
	aq = base.B2i32(uint32(k) < uint32(e))
	if uint32(k) < uint32(e) {
		c = k
		B = aq
		h = u
		C = J
		goto j
	}
	goto y
z:
	m.StepsLeft = b
	return v
}
func Fn2765(m *base.Module, l0 int32) int32 {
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
	if n == 17890920 {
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
	Fn2371(m, g, 17890920)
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
	Fn2372(m, c, 16795558)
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
	al = *(*int32)(unsafe.Add(a, _consts[19]))
	o = al
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, o, 16795563, 0)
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
func Fn2798(m *base.Module, l0 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, _consts[46]))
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
func Fn2868(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, G, H, I, J, K, h, L, N, O, d, q, r, P, Q, R int32
	var S, T, U, V, s, W, X, t, i, b, Y, j, u, k, v, w int32
	var Z, e, x, aa, f, l, ab, ac, y, ad, ae, af, ag, z, ah, A int32
	var ai, n, B, C, aj, D, E, ak, o, al, F, am, an, ao, ap, aq int32
	var ar, as, at, p, au, av, aw int32
	g = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	d = l0
	q = g
	r = g
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	s = g
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	i = q
	b = r
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	o = i
j:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(s == F) != 0 {
		goto k
	}
a:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	m.StepsLeft = c
	return
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = L
	q = O
	r = N
	goto d
n:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	m.StepsLeft = c
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	s = V
	goto f
g:
	X = m.G0
	t = X - 16
	m.G0 = t
	i = base.B2i32(d == 0)
	b = t
	goto h
i:
	if i != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	j = 0
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	if u == j {
		goto o
	}
	e = u
p:
	x = e + 156
	if e != 0 {
		goto q
	}
r:
	f = e
	l = x
b:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if ab == 1 {
		goto s
	}
t:
	if f == 0 {
		goto u
	}
	z = f + 328
v:
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah
w:
	n = l
	B = A
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != 0 {
		goto y
	}
	D = 0
z:
	E = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(E)
	ak = D & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ak)
	o = b + 4
	goto j
A:
	ai = *(*int32)(unsafe.Add(a, uint32(e+328)))
	n = x
	B = ai
	goto x
o:
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	v = 156
	if k == 0 {
		f = j
		l = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if w == 0 {
		f = j
		l = v
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w+12)))
	e = Z
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, _consts[17]))
	if aa == 0 {
		goto A
	}
	goto r
s:
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	y = ac + 616
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if ad != 0 {
		z = y
		goto v
	}
	goto t
u:
	ae = *(*int32)(unsafe.Add(a, _consts[23]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+32)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+328)))
	A = ag
	goto w
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	D = aj
	goto z
k:
	m.StepsLeft = c - 1
	Fn2869(m, o, d)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto n
	}
	goto a
l:
	m.G0 = b + 16
	goto m
}
func Fn2884(m *base.Module, l0 int32) {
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
	D = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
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
	ao = *(*int32)(unsafe.Add(a, _consts[17]))
	if ao == 0 {
		goto B
	}
	goto s
t:
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	H = aq + 616
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	if ar != 0 {
		I = H
		goto w
	}
	goto u
v:
	as = *(*int32)(unsafe.Add(a, _consts[23]))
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
	t = 1848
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
	aT = Fn5833(m, s, 3470, x, v, x)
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
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, E, F, G, H, g, I, J, K, q, c, r, L, N, O int32
	var P, Q, R, S, h, T, U, i, j, s, k, t, V, d, W, e int32
	var X, Y, u, Z, aa, ab, ac, v, ad, w, ae, x, f, y, l, af int32
	var ag, ah, z, ai, aj, ak, al, n, am, A, an, ao, B, C, ap, aq int32
	var ar, as, at, au, o, av, aw, ax int32
	p = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	q = l0
	c = l2
	r = p
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	h = p
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	f = q
	y = l1
	l = r
i:
	af = m.G1
	if af == 0 {
		goto j
	}
k:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(h == z) != 0 {
		goto l
	}
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
a:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	n = f
p:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = I
	c = J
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
	o = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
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
	h = S
	goto g
h:
	U = m.G0
	i = U - 16
	m.G0 = i
	j = 0
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	if s == j {
		goto t
	}
	d = s
u:
	if d != 0 {
		goto v
	}
w:
	e = d
c:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if X == 1 {
		goto x
	}
y:
	if e == 0 {
		goto z
	}
	v = e + 328
A:
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad
B:
	x = w
C:
	f = x
	y = base.B2i32(c == 0)
	l = i
	goto i
D:
	ae = *(*int32)(unsafe.Add(a, uint32(d+328)))
	x = ae
	goto C
t:
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	if k == 0 {
		e = j
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if t == 0 {
		e = j
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(t+12)))
	d = V
	goto u
v:
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	if W == 0 {
		goto D
	}
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	u = Y + 616
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if Z != 0 {
		v = u
		goto A
	}
	goto y
z:
	aa = *(*int32)(unsafe.Add(a, _consts[23]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+32)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+328)))
	w = ac
	goto B
j:
	if y != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 8 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn3086(m, c, 1877, f)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		B = f
		C = 0
		goto b
	}
	goto m
n:
	m.G0 = l + 16
	m.StepsLeft = b
	return 2
o:
	al = *(*int32)(unsafe.Add(a, _consts[26]))
	n = al
	goto p
q:
	m.StepsLeft = b - 1
	Fn2345(m, n, 16797079, 0)
	a = m.M
	b = m.StepsLeft
	A = 1
	an = m.G1
	if an == A {
		B = n
		C = A
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = Fn2832(m, e)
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
	aj = Fn4428(m, e, i)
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
	an = Fn7129(m, e)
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
func Fn3099(m *base.Module, l0 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	a7 = Fn2812(m, k, h, t, U, u, B)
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
	Fn2813(m, c)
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
	Fn2819(m, e, f)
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
	bw = Fn3098(m, e, d)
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
func Fn3203(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, d, L, N, O, P, Q, e, i, q, r int32
	var k, R, S, T, U, V, W, X, l, Y, s, t, n, c, Z, u int32
	var aa, ab, f, ac, v, ad, w, x, ae, y, j, o, af, p, ag, z int32
	var ah, ai, aj, A, B, ak, C, D, E, F, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	e = l0
	i = l1
	q = h
	r = h
	k = h
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	l = h
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	n = q
	c = r
g:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	j = n
	o = k
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	p = f
m:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	ak = m.G1
	if ak == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = L
	i = Q
	q = N
	r = O
	k = P
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = F
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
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
	l = X
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	aa = Fn4447(m, i, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = i
		D = n
		E = k
		F = 0
		goto a
	}
	f = aa
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&32768 == 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+28)))
	w = ad
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+28)))
	y = ae
w:
	j = 0
	o = base.B2i32(uint32(y) < uint32(w))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn3086(m, e, 2081, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		C = p
		D = j
		E = o
		F = z
		goto a
	}
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aj
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn3204(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, d, L, N, O, P, Q, e, i, q, r int32
	var k, R, S, T, U, V, W, X, l, Y, s, t, n, c, Z, u int32
	var aa, ab, f, ac, v, ad, w, x, ae, y, j, o, af, p, ag, z int32
	var ah, ai, aj, A, B, ak, C, D, E, F, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	e = l0
	i = l1
	q = h
	r = h
	k = h
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	l = h
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	n = q
	c = r
g:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	j = n
	o = k
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	p = f
m:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	ak = m.G1
	if ak == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = L
	i = Q
	q = N
	r = O
	k = P
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = F
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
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
	l = X
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	aa = Fn4447(m, i, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = i
		D = n
		E = k
		F = 0
		goto a
	}
	f = aa
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&32768 == 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+28)))
	w = ad
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+28)))
	y = ae
w:
	j = 0
	o = base.B2i32(uint32(y) <= uint32(w))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn3086(m, e, 2081, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		C = p
		D = j
		E = o
		F = z
		goto a
	}
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aj
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn3205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, H, I, J, K, L, e, N, O, P, Q, R, d, i, q, r int32
	var k, S, T, U, V, W, X, Y, l, Z, s, t, n, c, aa, u int32
	var ab, ac, f, ad, v, ae, w, x, af, y, j, o, ag, p, ah, z int32
	var ai, aj, ak, A, B, al, C, D, E, F, G, am, an, ao, ap, aq int32
	var ar, g, as, at, au int32
	h = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	d = l0
	i = l1
	q = h
	r = h
	k = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	l = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	n = q
	c = r
g:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	j = n
	o = k
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	p = d
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	al = m.G1
	if al == 0 {
		goto s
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
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = N
	i = R
	q = O
	r = P
	k = Q
	goto c
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = G
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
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
	l = Y
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	ab = Fn4447(m, i, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		C = d
		D = i
		E = n
		F = k
		G = 0
		goto a
	}
	f = ab
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v&32768 == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+28)))
	w = ae
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+28)))
	y = af
w:
	j = 0
	o = base.B2i32(uint32(w) < uint32(y))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn3086(m, f, 2081, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ai = m.G1
	if ai == z {
		C = p
		D = f
		E = j
		F = o
		G = z
		goto a
	}
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = ak
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn3206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, H, I, J, K, L, e, N, O, P, Q, R, d, i, q, r int32
	var k, S, T, U, V, W, X, Y, l, Z, s, t, n, c, aa, u int32
	var ab, ac, f, ad, v, ae, w, x, af, y, j, o, ag, p, ah, z int32
	var ai, aj, ak, A, B, al, C, D, E, F, G, am, an, ao, ap, aq int32
	var ar, g, as, at, au int32
	h = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	d = l0
	i = l1
	q = h
	r = h
	k = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	l = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	n = q
	c = r
g:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	j = n
	o = k
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	p = d
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	al = m.G1
	if al == 0 {
		goto s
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
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = N
	i = R
	q = O
	r = P
	k = Q
	goto c
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = G
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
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
	l = Y
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	ab = Fn4447(m, i, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		C = d
		D = i
		E = n
		F = k
		G = 0
		goto a
	}
	f = ab
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v&32768 == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+28)))
	w = ae
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+28)))
	y = af
w:
	j = 0
	o = base.B2i32(uint32(w) <= uint32(y))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn3086(m, f, 2081, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ai = m.G1
	if ai == z {
		C = p
		D = f
		E = j
		F = o
		G = z
		goto a
	}
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = ak
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn3209(m *base.Module, l0 int32, l1 int32) int32 {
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
	aT = Fn4410(m, f)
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
	aW = Fn2815(m, H, w, v)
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
	Fn2819(m, e, d)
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
	a4 = Fn3098(m, e, f)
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
	Fn6862(m, x, f)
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
	bn = Fn3144(m, g)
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
	Fn2348(m, q, 8)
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
func Fn3260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, F, G, H, I, c, J, K, L, N, O, P, Q, f, n int32
	var g, w, x, y, z, R, S, T, U, V, W, X, h, Y, Z, o int32
	var aa, ab, i, j, p, q, ac, A, ad, ae, r, af, k, ag, s, B int32
	var ah, t, ai, aj, C, ak, D, l, al, am, an, ao, u, v, ap, aq int32
	var ar, as, at, au, d, av, aw, ax int32
	_ = am
	e = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	f = l0
	n = l1
	g = l2
	w = e
	x = e
	y = e
	z = e
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	h = e
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	i = w
	j = x
	p = y
	q = z
h:
	ac = m.G1
	A = 0
	if base.B2i32(ac == A)|base.B2i32(h == A) != 0 {
		goto i
	}
	r = i
j:
	af = m.G1
	if af != 0 {
		goto k
	}
	k = base.B2i32(r == 0)
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	t = k
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	D = t
p:
	l = D
b:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 28
	I = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = J
	n = Q
	g = K
	w = L
	x = N
	y = O
	z = P
	goto d
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = v
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 28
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
	h = X
	goto f
g:
	Z = m.G0
	o = Z - 16
	m.G0 = o
	aa = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	i = ab
	j = o
	p = aa
	q = o + 12
	goto h
i:
	m.StepsLeft = b - 1
	ad = Fn3111(m, i, f, q)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		u = i
		v = 0
		goto a
	}
	r = ad
	goto j
k:
	k = r
	goto l
m:
	if k == 0 {
		goto t
	}
	B = k
u:
	ah = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ah == 0 {
		goto v
	}
	t = B
	goto n
t:
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if s != 10 {
		l = s
		goto b
	}
	B = s
	goto u
v:
	l = f
	goto b
o:
	m.StepsLeft = b - 1
	aj = Fn7129(m, f)
	a = m.M
	b = m.StepsLeft
	C = 1
	ak = m.G1
	if ak == C {
		u = t
		v = C
		goto a
	}
	D = aj
	goto p
q:
	m.StepsLeft = b - 1
	am = Fn3127(m, p, l, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		u = l
		v = 2
		goto a
	}
	goto r
s:
	m.G0 = j + 16
	m.StepsLeft = b
	return 0
}
func Fn3332(m *base.Module, l0 int32, l1 int32) int32 {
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
	if l == 17891756 {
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
	Fn2371(m, h, 17891756)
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
	ao = Fn3319(m, n, o)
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
	Fn2372(m, i, 16866328)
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
func Fn3373(m *base.Module, l0 int32) {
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
	Fn3374(m, c, v)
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
	af = *(*int32)(unsafe.Add(a, _consts[49]))
	g = af
	goto v
w:
	m.StepsLeft = b - 1
	Fn2345(m, g, 16834645, 0)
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
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	o = B
	p = n
	goto Q
R:
	m.StepsLeft = b - 1
	Fn6440(m, o)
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
	aO = *(*int32)(unsafe.Add(a, _consts[49]))
	h = aO
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, h, 17892304, 0)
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
	aT = *(*int32)(unsafe.Add(a, _consts[49]))
	q = aT
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, q, 16844360, 0)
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
func Fn3459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ae, af, ag, ah, ai, h, aj, ak, al, am, an, e, o, f, x int32
	var y, ao, ap, aq, ar, as, at, au, i, av, O, aw, ax, g, ay, az int32
	var j, P, aA, aB, Q, aC, R, aD, k, aE, aF, l, aG, S, aH, aI int32
	var aJ, z, aK, A, aL, aM, T, B, U, aN, aO, C, aP, p, aQ, aR int32
	var aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, D, E, F, G int32
	var H, V, W, X, a3, a4, a5, a6, a7, a8, a9, Y, ba, bb, I, J int32
	var bc, bd, Z, q, K, L, N, be, aa, bf, bg, ab, bh, bi, bj, bk int32
	var bl, bm, bn, d, bo, bp, bq, ac, br, ad, bs, r, s, t, u, v int32
	var bt, bu, bv, bw, bx, by, n, bz, bA, bB int32
	w = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	e = l0
	o = l1
	f = l2
	x = w
	y = w
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	i = w
f:
	av = m.G1
	O = 0
	if base.B2i32(av == O)|base.B2i32(i == O) != 0 {
		goto g
	}
	g = y
h:
	ay = m.G1
	az = m.G1
	if az != 0 {
		goto i
	}
	j = base.B2i32(f != g)
j:
	if j != 0 {
		goto k
	}
	P = 1
l:
	if P != 0 {
		goto m
	}
	k = e
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	l = f
p:
	aG = m.G1
	if l != 0 {
		goto q
	}
	S = 1
r:
	if S != 0 {
		goto s
	}
	A = l
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	C = j
v:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(i == 3) != 0 {
		goto w
	}
	ad = k
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	e = aj
	o = an
	f = ak
	x = al
	y = am
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = v
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	m.StepsLeft = b
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	i = au
	goto f
g:
	m.StepsLeft = b - 1
	aw = Fn5001(m)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		r = e
		s = f
		t = x
		u = y
		v = 0
		goto a
	}
	g = aw
	goto h
i:
	j = x
	goto j
k:
	P = ay
	goto l
m:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	R = e
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	k = R
	goto n
z:
	m.StepsLeft = b - 1
	aB = Fn3431(m, e, o, f)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aC = m.G1
	if aC == Q {
		r = e
		s = f
		t = j
		u = g
		v = Q
		goto a
	}
	R = aB
	goto A
B:
	m.StepsLeft = b
	return 2
o:
	aF = *(*int32)(unsafe.Add(a, _consts[50]))
	l = aF
	goto p
q:
	S = aG
	goto r
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	z = l
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
F:
	A = z
	goto t
C:
	m.StepsLeft = b - 1
	aI = Fn6292(m, 16796645, 4)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		r = k
		s = l
		t = j
		u = g
		v = 2
		goto a
	}
	z = aI
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[50])) = z
	goto F
u:
	aM = m.G0
	T = 16
	B = aM - T
	m.G0 = B
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = U
	aN = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	aO = Fn6940(m, aN)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + T
	C = base.B2i32(aO != 0)
	goto v
w:
	p = 0
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	D = g
	E = A
	F = k
	G = o
	H = C
	V = p
	W = p
	X = p
H:
	a3 = m.G1
	if a3 == 2 {
		goto I
	}
	Y = p
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	q = H
	K = V
	L = W
	N = X
L:
	be = m.G1
	aa = 0
	if base.B2i32(be == aa)|base.B2i32(Y == aa) != 0 {
		goto M
	}
	ab = q
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	br = m.G1
	if br == 1 {
		r = k
		s = A
		t = C
		u = g
		v = 3
		goto a
	}
	ad = ac
	goto x
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 32
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	D = aV
	E = aW
	F = aX
	G = aY
	H = aZ
	V = a2
	W = a0
	X = a1
	goto H
P:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 32
	ac = 0
	goto b
I:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Y = a9
	goto J
K:
	bb = m.G0
	I = bb - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	bc = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	if H != 0 {
		goto Q
	}
	Z = 1
R:
	q = Z
	K = bd
	L = I
	N = J
	goto L
Q:
	Z = 4
	goto R
M:
	m.StepsLeft = b - 1
	bf = Fn7121(m, N, D, E, F, G, q, K)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto P
	}
	ab = bf
	goto N
O:
	m.G0 = L + 16
	ac = ab
	goto b
y:
	m.StepsLeft = b
	return ad
}
func Fn3515(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ak, al, am, an, ao, l, ap, aq, ar, as, d, L, N, O, at int32
	var au, av, aw, ax, ay, az, n, aA, aB, P, Q, o, c, p, aC, aD int32
	var e, aE, R, aF, S, aG, aH, h, aI, q, aJ, aK, T, D, U, aL int32
	var aM, r, s, t, aN, i, aO, aP, aQ, aR, aS, f, aT, aU, aV, aW int32
	var aX, aY, u, v, w, V, E, W, aZ, a0, a1, a2, a3, a4, a5, F int32
	var a6, a7, X, Y, x, a8, Z, a9, ba, j, bb, bc, aa, ab, bd, be int32
	var ac, bf, y, bg, bh, bi, bj, ad, bk, bl, ae, af, bm, bn, bo, bp int32
	var bq, br, g, bs, bt, bu, ag, bv, bw, z, A, B, bx, ah, ai, aj int32
	var by, bz, G, bA, bB, bC, H, I, J, K, bD, bE, bF, bG, bH, bI int32
	var C, bJ, bK, bL int32
	k = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	d = l0
	L = k
	N = k
	O = k
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	n = k
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	o = L
	c = N
	p = O
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	e = o
m:
	aE = m.G1
	if e != 0 {
		goto n
	}
	R = 1
o:
	if R == 0 {
		z = d
		A = e
		B = c
		goto a
	}
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(n == S) != 0 {
		goto p
	}
	h = d
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	r = h
	s = e
	t = c
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
w:
	z = r
	A = s
	B = t
a:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	ah = z
	ai = A
	aj = B
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	G = ah
A:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
C:
	bC = m.G1
	if bC == 0 {
		goto D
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
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ap
	L = as
	N = aq
	O = ar
	goto g
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(C))) = H
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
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
	n = az
	goto i
j:
	aB = m.G0
	P = aB - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	o = Q
	c = base.B2i32(Q == 0)
	p = P
	goto k
l:
	if c != 0 {
		ah = d
		ai = o
		aj = c
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o+8)))
	e = base.B2i32(aD < 0)
	goto m
n:
	R = aE
	goto o
p:
	m.StepsLeft = b - 1
	aG = Fn3409(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		H = d
		I = e
		J = c
		K = 0
		goto b
	}
	h = aG
	goto q
r:
	if h == 0 {
		z = h
		A = e
		B = c
		goto a
	}
	q = h + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aJ == 0 {
		z = q
		A = e
		B = c
		goto a
	}
	aK = m.G0
	T = 16
	D = aK - T
	m.G0 = D
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = U
	aL = *(*int32)(unsafe.Add(a, uint32(U+28)))
	*(*int32)(unsafe.Add(a, uint32(aL+144))) = 2
	m.G0 = D + T
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	r = q
	s = aM
	t = p + 12
	goto s
t:
	i = 0
	aO = m.G1
	if aO == 2 {
		goto E
	}
	u = s
	v = t
	w = i
	V = i
	E = i
	W = i
F:
	aZ = m.G1
	if aZ == 2 {
		goto G
	}
	F = i
H:
	a6 = m.G1
	if a6 == 0 {
		goto I
	}
	Y = V
	x = W
J:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(F == Z) != 0 {
		goto K
	}
	j = w
L:
	bb = m.G1
	bc = m.G1
	if bc != 0 {
		goto M
	}
	aa = base.B2i32(j == 2)
N:
	if aa != 0 {
		goto O
	}
	ab = 1
P:
	if ab == 0 {
		goto c
	}
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(F == 1) != 0 {
		goto Q
	}
	y = E
R:
	bg = m.G1
	if bg == 0 {
		goto S
	}
c:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bv = m.G1
	if bv == ag {
		H = r
		I = s
		J = t
		K = ag
		goto b
	}
	goto u
E:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = aT
	v = aY
	w = aU
	V = aV
	E = aX
	W = aW
	goto F
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = af
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	goto d
G:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	F = a5
	goto H
I:
	a7 = m.G0
	X = a7 - 16
	m.G0 = X
	Y = 0
	x = X
	goto J
K:
	m.StepsLeft = b - 1
	a9 = Fn4887(m, u, w)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ae = w
		af = 0
		goto e
	}
	j = a9
	goto L
M:
	aa = u
	goto N
O:
	ab = bb
	goto P
Q:
	m.StepsLeft = b - 1
	be = Fn2373(m, j, 17997804)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bf = m.G1
	if bf == ac {
		ae = j
		af = ac
		goto e
	}
	y = be
	goto R
S:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if v != 0 {
		goto U
	}
V:
	if bh == -1 {
		goto W
	}
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ad
	bk = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	*(*int32)(unsafe.Add(a, uint32(bk+144))) = j
	goto c
U:
	bi = *(*int32)(unsafe.Add(a, uint32(y+4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	goto V
W:
	bj = *(*int32)(unsafe.Add(a, uint32(y+8)))
	*(*int32)(unsafe.Add(a, _consts[46])) = bj
	goto c
T:
	m.G0 = x + 16
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto w
x:
	m.G0 = p + 16
	m.StepsLeft = b
	return 2
z:
	bz = *(*int32)(unsafe.Add(a, _consts[49]))
	G = bz
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, G, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		H = G
		I = ai
		J = aj
		K = 2
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3528(m *base.Module, l0 int32) int32 {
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
	Fn5918(m, c)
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
	aV = *(*int32)(unsafe.Add(a, _consts[51]))
	k = aV
	goto T
U:
	if k != 0 {
		n = k
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	if !(0 <= t) {
		v = t
		l = 0
		goto V
	}
	P = t & 16777215
	aX = *(*int32)(unsafe.Add(a, _consts[37]))
	if P < aX {
		goto ac
	}
	u = 0
ad:
	*(*int32)(unsafe.Add(a, _consts[51])) = u
	x = u
	goto d
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[38])))
	u = aY
	goto ad
W:
	m.StepsLeft = b - 1
	a0 = Fn1965(m)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a3 <= R {
		n = 0
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R<<4)+uint32(_consts[38])))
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
	bz = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	z = Fn1438(m, bz, y)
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
	Fn2365(m, 16792454, g)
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
	Fn2455(m, e)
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
	bT = *(*int32)(unsafe.Add(a, _consts[49]))
	D = bT
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, D, 16834645, 0)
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
func Fn3556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		aJ = Fn6940(m, aI)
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
	a3 = Fn3097(m, f, r)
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
	a9 = Fn3097(m, k, E)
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
	Fn6954(m, l, G, 2)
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
	bs = Fn3630(m, c, n, w, H, ak)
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
func Fn3563(m *base.Module, l0 int32) int32 {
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
	aA = Fn3446(m, f)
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
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	aI = *(*int32)(unsafe.Add(a, uint32(T+8)))
	m.StepsLeft = b - 1
	U = Fn6958(m, aI)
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
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	aM = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	aN = Fn6940(m, aM)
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
	G = *(*int32)(unsafe.Add(a, _consts[5]))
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
	be = Fn7121(m, J, A, B, C, D, o, H)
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
	bt = Fn3509(m, p)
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
	bx = *(*int32)(unsafe.Add(a, _consts[26]))
	P = bx
	goto y
z:
	m.StepsLeft = b - 1
	Fn2345(m, P, 16835436, 0)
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
func Fn3663(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bb, bc, bd, be, bf, V, bg, bh, bi, d, n, at, bj, bk, bl int32
	var bm, bn, bo, bp, o, bq, g, br, bs, au, av, aw, h, i, bt, W int32
	var ax, bu, ay, bv, bw, bx, az, by, aA, w, bz, x, bA, bB, bC, bD int32
	var bE, y, bF, bG, bH, bI, z, X, aB, Y, bJ, bK, bL, bM, bN, bO int32
	var bP, A, bQ, bR, B, bS, aC, Z, j, k, l, bT, e, bU, aD, aE int32
	var C, p, D, aa, bV, E, ab, ac, bW, aF, bX, bY, ad, bZ, aG, b0 int32
	var F, b1, ae, aH, aI, af, aJ, aK, aL, b2, aM, ag, ah, ai, b3, b4 int32
	var G, b5, aN, b6, b7, q, H, I, J, b8, b9, ca, aj, ak, al, am int32
	var an, cb, cc, cd, ce, cf, cg, K, ch, ci, cj, aO, aP, ck, L, cl int32
	var N, cm, cn, co, cp, cq, aQ, cr, cs, c, aR, ct, cu, cv, cw, cx int32
	var cy, cz, ao, cA, aS, aT, ap, r, aU, cB, aV, aW, cC, f, cD, aX int32
	var aY, aZ, cE, a0, cF, cG, a1, aq, O, cH, a2, cI, cJ, a3, s, t int32
	var cK, a4, a5, cL, cM, ar, cN, a6, cO, cP, a7, a8, a9, cQ, cR, cS int32
	var cT, cU, cV, ba, cW, cX, cY, cZ, c0, u, P, Q, c1, c2, c3, R int32
	var S, T, U, c4, c5, c6, c7, c8, c9, as, da, db, dc int32
	v = 0
	bb = m.G1
	if bb == 2 {
		goto j
	}
	d = l0
	n = v
	at = v
k:
	bj = m.G1
	if bj == 2 {
		goto l
	}
	o = v
m:
	bq = m.G1
	if bq != 0 {
		goto n
	}
	g = base.B2i32(d == 0)
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	aw = v
	h = n
	i = g
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
s:
	bu = m.G1
	ay = 0
	if base.B2i32(bu == ay)|base.B2i32(o == ay) != 0 {
		goto t
	}
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	w = d
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	L = w
A:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	c0 = m.G1
	if c0 == 0 {
		goto D
	}
	u = L
	P = h
	Q = i
c:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
F:
	c3 = m.G1
	if c3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	bh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = bg
	n = bi
	at = bh
	goto k
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = U
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(as))) = R
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = S
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	m.StepsLeft = b
	return 0
l:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	o = bp
	goto m
n:
	g = at
	goto o
p:
	if g != 0 {
		u = d
		P = n
		Q = g
		goto c
	}
	if d&3 != 0 {
		u = d
		P = n
		Q = g
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 != 12 {
		u = d
		P = n
		Q = g
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+16)))
	av = au & -2
	aw = av
	h = au
	i = av
	goto q
r:
	W = aw
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17892528 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ax != 0 {
		W = ax
		goto H
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn2371(m, i, 17892528)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		R = d
		S = h
		T = i
		U = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	az = d + 20
	if h&1 != 0 {
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = by
J:
	w = aA
	goto y
I:
	aA = az
	goto J
z:
	x = 0
	bA = m.G1
	if bA == 2 {
		goto K
	}
	z = w
	X = x
	aB = x
	Y = x
L:
	bJ = m.G1
	if bJ == 2 {
		goto M
	}
	A = x
N:
	bQ = m.G1
	if bQ == 0 {
		goto O
	}
	B = aB
P:
	bS = m.G1
	if B != 0 {
		goto Q
	}
	aC = 1
R:
	if aC != 0 {
		goto S
	}
	af = z
	aJ = X
	aK = B
	aL = Y
T:
	b2 = m.G1
	if b2 == 0 {
		goto U
	}
	aM = af
	ag = aJ
	ah = aK
	ai = aL
V:
	b3 = m.G1
	if b3 == 0 {
		goto W
	}
	G = aM
X:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(A == 1) != 0 {
		goto Y
	}
Z:
	b7 = m.G1
	if b7 == 0 {
		goto aa
	}
	q = G
	H = ag
	I = ah
	J = ai
d:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = 1
	ck = m.G1
	if ck == aP {
		R = w
		S = h
		T = i
		U = aP
		goto a
	}
	L = aO
	goto A
K:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bF
	X = bI
	aB = bG
	Y = bH
	goto L
e:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = an
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ak
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	aO = 0
	goto f
M:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	A = bP
	goto N
O:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	B = base.B2i32(bR&2 == 0)
	goto P
Q:
	aC = bS
	goto R
S:
	Z = z
	j = X
	k = B
	l = Y
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = m.G1
	if bT == 0 {
		goto af
	}
	C = Z
	p = j
	D = k
	aa = l
ag:
	bV = m.G1
	if bV == 0 {
		goto ah
	}
	ac = aa
ai:
	bW = m.G1
	aF = 0
	if base.B2i32(bW == aF)|base.B2i32(A == aF) != 0 {
		goto aj
	}
ak:
	bY = m.G1
	if bY == 0 {
		goto al
	}
	ad = ac
am:
	bZ = m.G1
	if bZ == 0 {
		goto an
	}
	aH = C
	aI = D
ao:
	af = aH
	aJ = p
	aK = aI
	aL = ad
	goto T
af:
	e = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if e == 2 {
		aM = e
		ag = j
		ah = k
		ai = l
		goto V
	}
	if e == 0 {
		q = e
		H = j
		I = k
		J = l
		goto d
	}
	if e&3 != 0 {
		q = e
		H = j
		I = k
		J = l
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if bU&31 != 12 {
		q = e
		H = j
		I = k
		J = l
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aE = aD & -2
	C = e
	p = aD
	D = aE
	aa = aE
	goto ag
ah:
	E = aa
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17892528 {
		ad = E
		goto am
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if ab != 0 {
		E = ab
		goto ap
	}
	ac = ab
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2371(m, D, 17892528)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aj = C
		ak = p
		al = D
		am = ac
		an = 0
		goto e
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aG = C + 20
	if p&1 == 0 {
		goto aq
	}
	F = aG
ar:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(F+9))))
	ae = b1 & 2
	if ae != 0 {
		Z = F
		j = p
		k = ae
		l = ad
		goto ae
	}
	aH = F
	aI = ae
	goto ao
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = b0
	goto ar
U:
	aO = af
	goto f
W:
	b4 = *(*int32)(unsafe.Add(a, _consts[54]))
	G = b4
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2345(m, G, 16950067, 0)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b6 = m.G1
	if b6 == aN {
		aj = G
		ak = ag
		al = ah
		am = ai
		an = aN
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn2372(m, q, 16819401)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aj = q
		ak = H
		al = I
		am = J
		an = 2
		goto e
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	N = 0
	cm = m.G1
	if cm == 2 {
		goto as
	}
	c = L
	aR = N
at:
	ct = m.G1
	if ct == 2 {
		goto au
	}
	ao = N
av:
	cA = m.G1
	if cA == 0 {
		goto aw
	}
	ap = N
	r = aR
	aU = N
ax:
	cB = m.G1
	if cB == 0 {
		goto ay
	}
	aW = ap
az:
	cC = m.G1
	if cC == 0 {
		goto aA
	}
	aq = c
	O = r
aB:
	cH = m.G1
	a2 = 0
	if base.B2i32(cH == a2)|base.B2i32(ao == a2) != 0 {
		goto aC
	}
	a3 = aq
aD:
	s = a3
	t = O
b:
	cK = m.G1
	if cK == 0 {
		goto g
	}
	a4 = s
	a5 = t
aE:
	cL = m.G1
	if cL == 0 {
		goto aF
	}
	ar = a4
aG:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ao == 1) != 0 {
		goto aH
	}
aI:
	cP = m.G1
	if cP == 0 {
		goto aJ
	}
g:
	cZ = m.G1
	if cZ == 1 {
		R = L
		S = h
		T = i
		U = 2
		goto a
	}
	goto C
as:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	c = cr
	aR = cs
	goto at
h:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = a9
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a7
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	goto g
au:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	ao = cz
	goto av
aw:
	aS = c + 16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	ap = aT
	r = aS
	aU = base.B2i32(aT == 0)
	goto ax
ay:
	if aU != 0 {
		a4 = c
		a5 = r
		goto aE
	}
	aV = ap - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	aW = aV
	goto az
aA:
	if aW != 0 {
		s = c
		t = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		s = c
		t = f
		goto b
	}
	if f&3 != 0 {
		s = c
		t = f
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD&2079 != 5 {
		s = c
		t = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX == 0 {
		goto i
	}
	aY = c + 8
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ&2 != 0 {
		goto aK
	}
	a0 = aZ
aL:
	if a0&4 == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn8018(m, cF, cG)
	a = m.M
	b = m.StepsLeft
i:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	a1 = c + 8
	*(*int64)(unsafe.Add(a, uint32(a1))) = 8589934592
	aq = a1
	O = f
	goto aB
aK:
	m.StepsLeft = b - 1
	Fn8210(m, aX)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = cE
	goto aL
aC:
	m.StepsLeft = b - 1
	cI = Fn5980(m, O)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		a7 = aq
		a8 = O
		a9 = 0
		goto h
	}
	a3 = cI
	goto aD
aF:
	cM = *(*int32)(unsafe.Add(a, _consts[55]))
	ar = cM
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2345(m, ar, 16950285, 0)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cO = m.G1
	if cO == a6 {
		a7 = ar
		a8 = a5
		a9 = a6
		goto h
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b
	return 2
E:
	m.StepsLeft = b - 1
	Fn2372(m, u, 16819401)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		R = u
		S = P
		T = Q
		U = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3682(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, W, X, Y, Z, r, aa, ab, ac, c, f, B, ad, ae, af int32
	var ag, ah, ai, aj, k, ak, d, al, am, C, D, E, g, h, an, s int32
	var F, ao, G, ap, aq, ar, H, as, I, t, J, l, at, K, au, av int32
	var aw, ax, ay, L, az, aA, n, N, aB, aC, aD, aE, aF, aG, aH, O int32
	var aI, aJ, o, aK, P, u, aL, aM, e, aN, Q, aO, R, aP, aQ, aR int32
	var aS, aT, aU, S, aV, aW, aX, T, U, aY, v, aZ, i, p, q, a0 int32
	var a1, a2, w, x, y, z, a3, a4, a5, a6, a7, a8, A, a9, ba, bb int32
	j = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	f = j
	B = j
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	k = j
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = j
	g = f
	h = d
k:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(k == G) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	l = c
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	v = l
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	i = v
	p = g
	q = h
a:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 2) != 0 {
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
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aa
	f = ac
	B = ab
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
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	k = aj
	goto g
h:
	d = B
	goto i
j:
	if d != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	if c&3 != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		i = c
		p = f
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	g = C
	h = D
	goto k
l:
	s = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17892528 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if F != 0 {
		s = F
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, h, 17892528)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		w = c
		x = g
		y = h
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
	if g&1 != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	I = as
B:
	t = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if uint32(t) <= 1073741823 {
		goto C
	}
	l = t
	goto s
A:
	I = H
	goto B
C:
	J = 1
	m.StepsLeft = b
	return t<<(uint(J)%32) | J
t:
	K = 0
	au = m.G1
	if au == 2 {
		goto D
	}
	n = l
	N = K
E:
	aB = m.G1
	if aB == 2 {
		goto F
	}
	O = K
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	o = N
I:
	aK = m.G1
	P = 0
	if base.B2i32(aK == P)|base.B2i32(O == P) != 0 {
		goto J
	}
	e = o
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	aY = m.G1
	if aY == U {
		w = l
		x = g
		y = h
		z = U
		goto b
	}
	v = T
	goto u
D:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = az
	N = aA
	goto E
M:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	T = 0
	goto c
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = aH
	goto G
H:
	aJ = *(*int32)(unsafe.Add(a, _consts[39]))
	o = aJ
	goto I
J:
	u = 1
	m.StepsLeft = b - 1
	aL = Fn1604(m, o, u, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == u {
		goto M
	}
	e = aL
	goto K
L:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	R = 1
O:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = R
	T = e
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q&-16744449 | 32768
	R = n
	goto O
v:
	m.StepsLeft = b
	return v
w:
	m.StepsLeft = b - 1
	Fn2372(m, i, 16819401)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		w = i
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
func Fn3683(m *base.Module, l0 int32) {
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
	Fn8210(m, L-24)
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
	Fn8210(m, H)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	K = az
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[46])) = 28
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
	Fn5918(m, d)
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
	Fn2455(m, d)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[56]))
	v = a3
	goto U
V:
	m.StepsLeft = b - 1
	Fn2345(m, v, 16845712, 0)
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
	bj = *(*int32)(unsafe.Add(a, _consts[55]))
	z = bj
	goto v
w:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16950285, 0)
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
func Fn3718(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3678(m, n, h, v)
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
	Fn3678(m, g, q, c)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[39]))
	t = a1
	u = Z ^ i - Z
	goto G
H:
	D = 1
	m.StepsLeft = b - 1
	a3 = Fn1604(m, t, D, D)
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
func Fn3839(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, X, Y, Z, aa, ab, p, ac, ad, ae, c, B, C, af, ag, ah int32
	var ai, aj, ak, al, q, am, an, ao, ap, h, aq, r, ar, D, s, t int32
	var E, as, d, at, au, i, av, e, f, F, u, G, H, v, I, g int32
	var aw, ax, ay, j, J, K, az, w, L, aA, aB, N, aC, aD, O, k int32
	var l, aE, aF, n, aG, P, aH, Q, aI, R, x, y, aJ, aK, z, aL int32
	var S, aM, T, U, V, W, aN, aO, aP, aQ, aR, aS, A, aT, aU, aV int32
	o = 0
	X = m.G1
	if X == 2 {
		goto g
	}
	c = l0
	B = o
	C = o
h:
	af = m.G1
	if af == 2 {
		goto i
	}
	q = o
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	k = B
	l = C
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	n = l
n:
	aG = m.G1
	P = 0
	if base.B2i32(aG == P)|base.B2i32(q == P) != 0 {
		goto o
	}
p:
	Q = n
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	x = k
	y = Q
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
	z = c
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
b:
	m.StepsLeft = b
	return
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = ac
	B = ae
	C = ad
	goto h
d:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = W
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	m.StepsLeft = b
	return
i:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	q = al
	goto j
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+152))))
	if an != 1 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+116)))
	m.StepsLeft = b - 1
	Fn2967(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+128))))
	if ap != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+120)))
	aq = m.G0
	r = aq - 16
	m.G0 = r
	if h == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	if ar != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn8210(m, h)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = r + 16
e:
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if e != 0 {
		goto x
	}
y:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F != 0 {
		goto z
	}
A:
	H = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if H != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, f)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if g != 0 {
		goto D
	}
E:
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	J = 0
	K = j + 32
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if az != 0 {
		goto F
	}
G:
	aD = *(*int32)(unsafe.Add(a, uint32(j+36)))
	m.StepsLeft = b - 1
	Fn2967(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, j)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c+28)))
	k = O
	l = base.B2i32(O == 0)
	goto l
w:
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	if D == 0 {
		goto H
	}
	d = D
I:
	if d == 0 {
		i = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[17]))
	if at != 0 {
		i = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn2890(m, au, h)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	av = Fn2800(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, av, h)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	t = 0
	if s == t {
		i = t
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if E == 0 {
		i = t
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(E+12)))
	d = as
	goto I
x:
	m.StepsLeft = b - 1
	Fn7555(m, e+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7535(m, e+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7535(m, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, e)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	u = F
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn2967(m, u)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		u = G
		goto J
	}
	goto A
B:
	v = H
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn2967(m, v)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		v = I
		goto K
	}
	goto C
D:
	aw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	switch aw - 2 {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
f:
	m.StepsLeft = b - 1
	Fn2967(m, g)
	a = m.M
	b = m.StepsLeft
	goto E
M:
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	m.StepsLeft = b - 1
	Fn7556(m, ay)
	a = m.M
	b = m.StepsLeft
	goto f
L:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn2967(m, ax)
	a = m.M
	b = m.StepsLeft
	goto f
F:
	w = J
	L = J
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j+36)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+w+4)))
	m.StepsLeft = b - 1
	Fn2967(m, aB)
	a = m.M
	b = m.StepsLeft
	N = L + 1
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(N) < uint32(aC) {
		w = w + 12
		L = N
		goto N
	}
	goto G
m:
	if l != 0 {
		Q = l
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+24)))
	n = aF
	goto n
o:
	m.StepsLeft = b - 1
	Fn5932(m, n, k)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		T = c
		U = k
		V = n
		W = 0
		goto d
	}
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(c+20)))
	x = R
	y = base.B2i32(R == 0)
	goto s
t:
	if y != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = aK
	goto u
v:
	m.StepsLeft = b - 1
	Fn5932(m, z, x)
	a = m.M
	b = m.StepsLeft
	S = 1
	aM = m.G1
	if aM == S {
		T = z
		U = x
		V = y
		W = S
		goto d
	}
	goto b
	goto b
}
func Fn3868(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aF, aG, aH, aI, aJ, w, aK, aL, aM, c, R, S, aN, aO, aP int32
	var aQ, aR, aS, aT, d, aU, aV, T, aW, U, x, e, f, aX, aY, V int32
	var W, aZ, X, y, a0, a1, a2, a3, a4, z, a5, a6, a7, A, Y, Z int32
	var a8, a9, ba, bb, bc, bd, be, B, bf, C, bg, bh, bi, n, o, D int32
	var bj, aa, bk, bl, g, bm, bn, bo, ab, ac, bp, bq, ad, br, bs, ae int32
	var af, bt, bu, bv, bw, bx, by, E, bz, bA, bB, ag, bC, F, bD, G int32
	var bE, H, bF, bG, bH, bI, bJ, ah, bK, bL, ai, aj, bM, bN, bO, bP int32
	var bQ, bR, bS, ak, bT, bU, al, bV, am, p, h, bW, bX, an, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, ao, b7, b8, b9, ap, aq, ca, q, cb int32
	var cc, cd, ce, r, cf, I, cg, ch, ci, cj, ck, J, cl, cm, cn, K int32
	var ar, as, co, cp, cq, cr, cs, ct, cu, L, cv, N, cw, cx, cy, s int32
	var t, O, cz, at, cA, cB, i, cC, cD, cE, au, av, cF, cG, aw, cH int32
	var cI, ax, ay, cJ, cK, cL, cM, cN, cO, P, cP, cQ, cR, az, cS, aA int32
	var u, cT, cU, cV, cW, cX, cY, cZ, c0, v, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, aB, c9, da, db, dc, dd, de, df, aC, dg, dh, di, dj, dk int32
	var aD, dl, aE, dm, j, k, dn, do, dp, dq, dr, ds, Q, dt, du, dv int32
	_, _ = bq, cG
	l = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	c = l0
	R = l
	S = l
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	d = l
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	x = l
	e = R
	f = S
m:
	aX = m.G1
	aY = m.G1
	if aY != 0 {
		goto n
	}
	if x != 0 {
		r = c
		goto o
	}
	V = base.B2i32(e != 63)
p:
	if V != 0 {
		goto q
	}
	W = 1
r:
	if W != 0 {
		goto s
	}
	G = c
t:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	q = G
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
x:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	r = q
o:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	aA = r
C:
	u = aA
D:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
	aE = u
F:
	dm = m.G1
	if dm == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = aK
	R = aM
	S = aL
	goto i
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = k
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = e
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	m.StepsLeft = b
	return 0
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	d = aT
	goto k
l:
	aV = m.G0
	T = aV - 16
	m.G0 = T
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	U = int32(uint32(aW)>>8) & 127
	x = base.B2i32(U == 110)
	e = U
	f = T
	goto m
n:
	V = x
	goto p
q:
	W = aX
	goto r
s:
	aZ = m.G1
	X = 0
	if base.B2i32(aZ == X)|base.B2i32(d == X) != 0 {
		goto H
	}
	F = c
I:
	bD = m.G1
	if bD == 0 {
		u = F
		goto D
	}
	G = F
	goto t
H:
	y = 0
	a0 = m.G1
	if a0 == 2 {
		goto J
	}
	A = c
	Y = y
	Z = y
K:
	a8 = m.G1
	if a8 == 2 {
		goto L
	}
	B = y
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	n = A
	o = Y
	D = Z
O:
	bj = m.G1
	aa = 0
	if base.B2i32(bj == aa)|base.B2i32(B == aa) != 0 {
		goto P
	}
	g = n
Q:
	bm = m.G1
	bn = m.G1
	if bn != 0 {
		goto R
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ab = bo & 48
S:
	if ab != 0 {
		goto T
	}
	ac = 1
U:
	if ac != 0 {
		goto V
	}
W:
	bs = m.G1
	if bs == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = m.G1
	if bC == 1 {
		j = c
		k = 0
		goto a
	}
	F = ag
	goto I
J:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = a5
	Y = a7
	Z = a6
	goto K
c:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = af
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	ag = 0
	goto b
L:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	B = be
	goto M
N:
	C = *(*int32)(unsafe.Add(a, uint32(A+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(C+12)))
	bh = *(*int32)(unsafe.Add(a, uint32(C+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(C+4)))
	n = bi
	o = bg
	D = bh
	goto O
P:
	m.StepsLeft = b - 1
	bk = Fn6036(m, o, D, n)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		ae = n
		af = 0
		goto c
	}
	g = bk
	goto Q
R:
	ab = o
	goto S
T:
	ac = bm
	goto U
V:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(B == 1) != 0 {
		goto Y
	}
Z:
	goto W
Y:
	m.StepsLeft = b - 1
	bq = Fn5895(m, g)
	a = m.M
	b = m.StepsLeft
	ad = 1
	br = m.G1
	if br == ad {
		ae = g
		af = ad
		goto c
	}
	goto Z
X:
	ag = g
	goto b
u:
	H = 0
	bF = m.G1
	if bF == 2 {
		goto aa
	}
	ai = H
	aj = H
ab:
	bM = m.G1
	if bM == 2 {
		goto ac
	}
	ak = H
ad:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	p = ai
	h = aj
af:
	bW = m.G1
	if bW == 0 {
		goto ag
	}
ah:
	bX = m.G1
	an = 0
	if base.B2i32(bX == an)|base.B2i32(ak == an) != 0 {
		goto ai
	}
aj:
	bZ = m.G1
	if bZ == 0 {
		goto ak
	}
al:
	b0 = m.G1
	if b0 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = 1
	ca = m.G1
	if ca == aq {
		j = G
		k = aq
		goto a
	}
	q = ap
	goto v
aa:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ah)))
	bL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = bL
	aj = bK
	goto ab
an:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = p
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	ap = 0
	goto d
ac:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ak = bS
	goto ad
ae:
	bU = m.G0
	al = bU - 16
	m.G0 = al
	if uint32(e) <= 111 {
		goto ao
	}
	am = 0
ap:
	p = am
	h = al
	goto af
ao:
	bV = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[57])))
	am = bV
	goto ap
ag:
	if p != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2365(m, 16884778, h)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto an
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.G0 = h + 16
	ap = p
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto x
y:
	m.StepsLeft = b - 1
	Fn2365(m, 16809172, f)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = q
		k = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	I = 0
	cg = m.G1
	if cg == 2 {
		goto aq
	}
	K = r
	ar = I
	as = I
ar:
	co = m.G1
	if co == 2 {
		goto as
	}
	L = I
at:
	cv = m.G1
	if cv == 0 {
		goto au
	}
	s = K
	t = ar
	O = as
av:
	cz = m.G1
	at = 0
	if base.B2i32(cz == at)|base.B2i32(L == at) != 0 {
		goto aw
	}
	i = s
ax:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto ay
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	au = cE & 48
az:
	if au != 0 {
		goto aA
	}
	av = 1
aB:
	if av != 0 {
		goto aC
	}
aD:
	cI = m.G1
	if cI == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		j = r
		k = 3
		goto a
	}
	aA = az
	goto C
aq:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	cm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = cl
	ar = cn
	as = cm
	goto ar
f:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = ay
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ax
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	az = 0
	goto e
as:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	L = cu
	goto at
au:
	N = *(*int32)(unsafe.Add(a, uint32(K+24)))
	cw = *(*int32)(unsafe.Add(a, uint32(N+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(N+8)))
	cy = *(*int32)(unsafe.Add(a, uint32(N+4)))
	s = cy
	t = cw
	O = cx
	goto av
aw:
	m.StepsLeft = b - 1
	cA = Fn6036(m, t, O, s)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ax = s
		ay = 0
		goto f
	}
	i = cA
	goto ax
ay:
	au = t
	goto az
aA:
	av = cC
	goto aB
aC:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(L == 1) != 0 {
		goto aF
	}
aG:
	goto aD
aF:
	m.StepsLeft = b - 1
	cG = Fn5895(m, i)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cH = m.G1
	if cH == aw {
		ax = i
		ay = aw
		goto f
	}
	goto aG
aE:
	az = i
	goto e
E:
	cU = m.G1
	if cU == 2 {
		goto aH
	}
	v = u
aI:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto aJ
	}
	aB = 0
aK:
	if base.B2i32(c1 == 0)|base.B2i32(aB == 0) != 0 {
		goto aL
	}
aM:
	da = m.G1
	if da == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dl = m.G1
	if dl == 1 {
		j = u
		k = 4
		goto a
	}
	aE = aD
	goto F
aH:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	v = c0
	goto aI
aO:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + aC
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = v
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + aC
	aD = 0
	goto g
aJ:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aB = c8
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4984(m, v)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aO
	}
	goto aM
aN:
	aD = v
	goto g
G:
	m.G0 = f + 16
	m.StepsLeft = b
	return aE
}
func Fn3944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[26]))
	x = a5
	goto I
J:
	U = 0
	m.StepsLeft = b - 1
	Fn2345(m, x, 16876856, U)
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
	bm = *(*int32)(unsafe.Add(a, _consts[58]))
	k = bm
	goto r
s:
	m.StepsLeft = b - 1
	Fn2345(m, k, 16871899, d)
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
	bI = Fn1920(m, n)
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
	bL = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bM = *(*int32)(unsafe.Add(a, uint32(ag<<4)+uint32(_consts[38])))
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
	cg = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	C = Fn1438(m, cg, B)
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
	Fn2365(m, 16792454, f)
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
func Fn3981(m *base.Module, l0 int32) int32 {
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
	aK = Fn3981(m, aJ)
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
	bY = Fn3981(m, bX)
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
	bD = Fn3981(m, bC)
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
	bi = Fn3981(m, bh)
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
	a2 = Fn3981(m, a1)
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
	a0 = Fn3981(m, aZ)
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
	aY = Fn3981(m, Q)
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
	bA = Fn3981(m, bz)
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
	by = Fn3981(m, bx)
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
	bw = Fn3981(m, ah)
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
	bV = Fn3981(m, bU)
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
	bT = Fn3981(m, bS)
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
	bR = Fn3981(m, as)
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
	cg = Fn3981(m, cf)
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
	ce = Fn3981(m, cd)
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
	cc = Fn3981(m, aF)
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
func Fn4073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	B = a6
	goto M
N:
	m.StepsLeft = b - 1
	a8 = Fn5911(m, B, n)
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
	bD = *(*int32)(unsafe.Add(a, _consts[35]))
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
	bG = Fn1440(m, h, F, ag, G)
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
	cd = *(*int32)(unsafe.Add(a, _consts[2]))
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
	cg = Fn2815(m, v, 8, u)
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
	Fn2819(m, f, i)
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
	co = Fn3098(m, f, e)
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
	cC = Fn1428(m, l, d)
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
	cG = Fn1428(m, l, N)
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
func Fn4085(m *base.Module, l0 int32) int32 {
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
	ac = Fn1477(m, i)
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
	ah = Fn1428(m, c, k)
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
	Fn4119(m, f, l, n)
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
	as = Fn1476(m, v, w)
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
func Fn4156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4132(m, g, n, o)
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
	Fn4132(m, l, j, k)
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
	ap = *(*int32)(unsafe.Add(a, _consts[56]))
	r = ap
	goto q
r:
	m.StepsLeft = b - 1
	Fn2345(m, r, 16822653, 0)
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
func Fn4184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, aG, aH, o, J, aI, c, aJ, h, ae, p, aK, K, d, aL, aM float64
	var aN, i, aO, L, e, N, aP, O, q, r float64
	var aQ, aR, aS, aT, aU, j, aV, aW, aX, s, P, Q, aY, aZ, a0, a1 int32
	var a2, a3, a4, k, a5, af, a6, a7, ag, a8, a9, t, ba, ah, bb, R int32
	var bc, u, bd, be, bf, bg, bh, v, bi, bj, bk, ai, aj, ak, bl, bm int32
	var bn, bo, bp, bq, br, S, bs, bt, T, al, bu, w, x, U, bv, am int32
	var bw, bx, f, by, V, bz, bA, bB, an, bC, bD, ao, ap, aq, bE, bF int32
	var bG, bH, bI, bJ, y, bK, bL, bM, ar, bN, W, bO, z, bP, X, as int32
	var at, A, l, B, bQ, C, bR, bS, bT, bU, bV, D, bW, bX, bY, au int32
	var av, aw, bZ, b0, b1, b2, b3, b4, b5, Y, b6, b7, Z, ax, b8, E int32
	var F, aa, b9, ay, ca, cb, g, cc, ab, cd, ce, cf, az, cg, ch, aA int32
	var aB, aC, ci, cj, ck, cl, cm, cn, G, co, cp, cq, aD, cr, aE, cs int32
	var H, I, ct, cu, cv, cw, cx, cy, n, cz, cA, cB int32
	var aF, ac int64
	ad = float64(0)
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	s = l0
	P = l1
	Q = l2
	o = ad
	J = ad
l:
	aY = m.G1
	if aY == 2 {
		goto m
	}
	k = 0
n:
	a5 = m.G1
	af = 0
	if base.B2i32(a5 == af)|base.B2i32(k == af) != 0 {
		goto o
	}
	c = J
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	h = o
r:
	a9 = m.G1
	if a9 != 0 {
		goto s
	}
	t = base.F64_ne(c, float64(0))
t:
	ba = m.G1
	if ba == 0 {
		goto u
	}
	R = t
	p = h
v:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	W = R
x:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	z = W
	d = p
e:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	N = d
A:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
	aE = z
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(j)+12))
	aH = *(*float64)(unsafe.Add(a, uint32(j)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = aV
	P = aX
	Q = aW
	o = aG
	J = aH
	goto l
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = I
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*float64)(unsafe.Add(a, uint32(n)+12)) = q
	*(*float64)(unsafe.Add(a, uint32(n)+20)) = r
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 28
	m.StepsLeft = b
	return 0
m:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	k = a4
	goto n
o:
	m.StepsLeft = b - 1
	aI = Fn4470(m, Q)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		H = s
		q = o
		r = J
		I = 0
		goto b
	}
	c = aI
	goto p
q:
	m.StepsLeft = b - 1
	aJ = Fn4470(m, P)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a8 = m.G1
	if a8 == ag {
		H = s
		q = o
		r = c
		I = ag
		goto b
	}
	h = aJ
	goto r
s:
	t = s
	goto t
u:
	if t != 0 {
		z = t
		d = h
		goto e
	}
	ah = base.F64_ne(h, float64(0))
	if ah != 0 {
		z = ah
		d = h
		goto e
	}
	bb = base.B2i32(base.I64_reinterpret_f64(c) < 0)
	if base.I64_reinterpret_f64(c) < 0 {
		goto E
	}
	ae = h
F:
	R = bb
	p = ae
	goto v
E:
	ae = base.F64_copysign(float64(3.141592653589793), h)
	goto F
w:
	u = 0
	bd = m.G1
	if bd == 2 {
		goto G
	}
	K = p
	ai = u
	aj = u
	ak = u
H:
	bl = m.G1
	if bl == 2 {
		goto I
	}
	S = u
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	w = ai
	x = aj
	U = ak
L:
	bv = m.G1
	am = 0
	if base.B2i32(bv == am)|base.B2i32(S == am) != 0 {
		goto M
	}
	f = w
N:
	by = m.G1
	if by == 0 {
		goto O
	}
	V = x
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
R:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(S == 1) != 0 {
		goto S
	}
c:
	bD = m.G1
	if bD == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = m.G1
	if bN == 1 {
		H = R
		q = p
		r = c
		I = 2
		goto b
	}
	W = ar
	goto x
G:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bh)))
	aK = *(*float64)(unsafe.Add(a, uint32(v)))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+8))
	K = aK
	ai = bk
	aj = bi
	ak = bj
	goto H
g:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*float64)(unsafe.Add(a, uint32(y))) = K
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = U
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	ar = 0
	goto f
I:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	S = br
	goto J
K:
	bt = m.G0
	T = bt - 16
	m.G0 = T
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = al
	bu = *(*int32)(unsafe.Add(a, _consts[59]))
	w = al
	x = bu
	U = T
	goto L
M:
	m.StepsLeft = b - 1
	bw = Fn2814(m, w, x, 4, 20)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ao = w
		ap = x
		aq = 0
		goto g
	}
	f = bw
	goto N
O:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = K
	V = base.B2i32(f == 0)
	goto P
Q:
	if V != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bA&8 != 0 {
		goto c
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn6784(m, f)
	a = m.M
	b = m.StepsLeft
	an = 1
	bC = m.G1
	if bC == an {
		ao = f
		ap = V
		aq = an
		goto g
	}
	goto c
T:
	m.G0 = U + 16
	ar = f
	goto f
y:
	m.StepsLeft = b
	return W
z:
	if base.F64_eq(c, c)&base.F64_eq(d, d) == 0 {
		goto U
	}
	aF = base.I64_reinterpret_f64(c)
	X = base.I32_wrap_i64(int64(uint64(aF) >> 32))
	as = base.I32_wrap_i64(aF)
	if X-1072693248|as == 0 {
		goto V
	}
	at = int32(uint32(X)>>30) & 2
	ac = base.I64_reinterpret_f64(d)
	A = at | base.I32_wrap_i64(int64(uint64(ac)>>63))
	l = base.I32_wrap_i64(int64(uint64(ac)>>32)) & 2147483647
	if l|base.I32_wrap_i64(ac) == 0 {
		goto W
	}
	B = X & 2147483647
	if B|as == 0 {
		goto X
	}
	if B == 2146435072 {
		goto Y
	}
	if base.B2i32(l != 2146435072)&base.B2i32(uint32(l) <= uint32(B+67108864)) == 0 {
		goto Z
	}
	if at != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	aN = Fn8125(m, base.F64_abs(base.F64_div(d, c)))
	a = m.M
	b = m.StepsLeft
	i = aN
ac:
	switch A - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
		L = i
	}
h:
	e = L
a:
	N = e
	goto A
U:
	e = base.F64_add(d, c)
	goto a
V:
	m.StepsLeft = b - 1
	aL = Fn8125(m, d)
	a = m.M
	b = m.StepsLeft
	e = aL
	goto a
W:
	switch A - 2 {
	case 0:
		goto ag
	case 1:
	default:
		L = d
		goto h
	}
	e = float64(-3.141592653589793)
	goto a
ag:
	e = float64(3.141592653589793)
	goto a
X:
	e = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
ah:
	aO = *(*float64)(unsafe.Add(a, uint32(A<<3)+uint32(_consts[60])))
	L = aO
	goto h
Y:
	if l != 2146435072 {
		goto ah
	}
	aM = *(*float64)(unsafe.Add(a, uint32(A<<3)+uint32(_consts[61])))
	e = aM
	goto a
Z:
	e = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
aa:
	if uint32(l+67108864) < uint32(B) {
		i = float64(0)
		goto ac
	}
	goto ab
af:
	e = base.F64_add(base.F64_add(i, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
ae:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(i, float64(-1.2246467991473532e-16)))
	goto a
ad:
	e = base.F64_neg(i)
	goto a
B:
	C = 0
	bR = m.G1
	if bR == 2 {
		goto ai
	}
	O = N
	au = C
	av = C
	aw = C
aj:
	bZ = m.G1
	if bZ == 2 {
		goto ak
	}
	Y = C
al:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
	E = au
	F = av
	aa = aw
an:
	b9 = m.G1
	ay = 0
	if base.B2i32(b9 == ay)|base.B2i32(Y == ay) != 0 {
		goto ao
	}
	g = E
ap:
	cc = m.G1
	if cc == 0 {
		goto aq
	}
	ab = F
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
at:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(Y == 1) != 0 {
		goto au
	}
d:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cr = m.G1
	if cr == 1 {
		H = z
		q = N
		r = c
		I = 3
		goto b
	}
	aE = aD
	goto C
ai:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bV)))
	aP = *(*float64)(unsafe.Add(a, uint32(D)))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	O = aP
	au = bY
	av = bW
	aw = bX
	goto aj
j:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*float64)(unsafe.Add(a, uint32(G))) = O
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aa
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	aD = 0
	goto i
ak:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	Y = b5
	goto al
am:
	b7 = m.G0
	Z = b7 - 16
	m.G0 = Z
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ax
	b8 = *(*int32)(unsafe.Add(a, _consts[59]))
	E = ax
	F = b8
	aa = Z
	goto an
ao:
	m.StepsLeft = b - 1
	ca = Fn2814(m, E, F, 4, 20)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aA = E
		aB = F
		aC = 0
		goto j
	}
	g = ca
	goto ap
aq:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = O
	ab = base.B2i32(g == 0)
	goto ar
as:
	if ab != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ce&8 != 0 {
		goto d
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn6784(m, g)
	a = m.M
	b = m.StepsLeft
	az = 1
	cg = m.G1
	if cg == az {
		aA = g
		aB = ab
		aC = az
		goto j
	}
	goto d
av:
	m.G0 = aa + 16
	aD = g
	goto i
D:
	m.StepsLeft = b
	return aE
}
func Fn4298(m *base.Module, l0 int32, l1 int32) int32 {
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
	bJ = Fn4295(m, d, k)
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
	aL = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	bb = Fn2812(m, v, s, t, Y, u, G)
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
	Fn2813(m, e)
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
	Fn6784(m, c)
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
func Fn4367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, G, H, I, J, K, p, L, N, O, c, f, g, P, Q, R int32
	var S, T, U, V, d, W, X, w, x, Y, y, Z, z, A, aa, ab int32
	var q, ac, B, ad, C, k, e, ae, l, af, ag, D, ah, r, ai, n int32
	var aj, ak, al, o, am, an, ao, s, ap, t, E, aq, F, ar, as, h int32
	var i, j, at, au, av, aw, ax, ay, u, az, aA, aB int32
	v = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	c = l0
	f = l1
	g = l2
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	d = v
e:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto f
	}
	w = base.B2i32(2 <= uint32(c))
g:
	if w != 0 {
		goto h
	}
	x = 1
i:
	if x != 0 {
		goto j
	}
	t = c
	E = f
k:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 4) != 0 {
		goto l
	}
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = L
	f = N
	g = O
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	d = V
	goto e
f:
	w = v
	goto g
h:
	x = W
	goto i
j:
	Y = m.G1
	if c != 0 {
		goto o
	}
	y = 1
p:
	if y != 0 {
		goto q
	}
	B = c
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	k = B
	e = f
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	l = k
v:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	r = l
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	n = r
z:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	o = n
B:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	s = o
D:
	ap = m.G1
	if ap == 0 {
		goto E
	}
	t = s
	E = e
	goto k
o:
	y = Y
	goto p
q:
	Z = m.G1
	z = 0
	if base.B2i32(Z == z)|base.B2i32(d == z) != 0 {
		goto F
	}
	q = c
G:
	ac = m.G1
	if ac == 0 {
		goto H
	}
	B = q
	goto r
F:
	A = 0
	m.StepsLeft = b - 1
	aa = Fn4260(m, g, A)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		h = c
		i = f
		j = A
		goto a
	}
	q = aa
	goto G
H:
	m.StepsLeft = b
	return q
s:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	k = C
	e = base.B2i32(C&1 == 0)
	goto t
u:
	if e != 0 {
		n = k
		goto z
	}
	l = k >> 1
	goto v
w:
	m.StepsLeft = b - 1
	ag = Fn4260(m, g, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	ah = m.G1
	if ah == D {
		h = l
		i = e
		j = D
		goto a
	}
	r = ag
	goto x
y:
	m.StepsLeft = b
	return r
A:
	m.StepsLeft = b - 1
	ak = Fn4254(m, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		h = n
		i = e
		j = 2
		goto a
	}
	o = ak
	goto B
C:
	m.StepsLeft = b - 1
	an = Fn4260(m, g, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = o
		i = e
		j = 3
		goto a
	}
	s = an
	goto D
E:
	m.StepsLeft = b
	return s
l:
	F = 1
	m.StepsLeft = b - 1
	Fn6954(m, t, 0, F)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == F {
		h = t
		i = E
		j = 4
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, G, H, I, J, K, p, L, N, O, c, f, g, P, Q, R int32
	var S, T, U, V, d, W, X, w, x, Y, y, Z, z, A, aa, ab int32
	var q, ac, B, ad, C, k, e, ae, l, af, ag, D, ah, r, ai, n int32
	var aj, ak, al, o, am, an, ao, s, ap, t, E, aq, F, ar, as, h int32
	var i, j, at, au, av, aw, ax, ay, u, az, aA, aB int32
	v = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	c = l0
	f = l1
	g = l2
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	d = v
e:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto f
	}
	w = base.B2i32(2 <= uint32(c))
g:
	if w != 0 {
		goto h
	}
	x = 1
i:
	if x != 0 {
		goto j
	}
	t = c
	E = f
k:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 4) != 0 {
		goto l
	}
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = L
	f = N
	g = O
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	d = V
	goto e
f:
	w = v
	goto g
h:
	x = W
	goto i
j:
	Y = m.G1
	if c != 0 {
		goto o
	}
	y = 1
p:
	if y != 0 {
		goto q
	}
	B = c
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	k = B
	e = f
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	l = k
v:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	r = l
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	n = r
z:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	o = n
B:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	s = o
D:
	ap = m.G1
	if ap == 0 {
		goto E
	}
	t = s
	E = e
	goto k
o:
	y = Y
	goto p
q:
	Z = m.G1
	z = 0
	if base.B2i32(Z == z)|base.B2i32(d == z) != 0 {
		goto F
	}
	q = c
G:
	ac = m.G1
	if ac == 0 {
		goto H
	}
	B = q
	goto r
F:
	A = 0
	m.StepsLeft = b - 1
	aa = Fn4267(m, g, A)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		h = c
		i = f
		j = A
		goto a
	}
	q = aa
	goto G
H:
	m.StepsLeft = b
	return q
s:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	k = C
	e = base.B2i32(C&1 == 0)
	goto t
u:
	if e != 0 {
		n = k
		goto z
	}
	l = k >> 1
	goto v
w:
	m.StepsLeft = b - 1
	ag = Fn4267(m, g, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	ah = m.G1
	if ah == D {
		h = l
		i = e
		j = D
		goto a
	}
	r = ag
	goto x
y:
	m.StepsLeft = b
	return r
A:
	m.StepsLeft = b - 1
	ak = Fn4254(m, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		h = n
		i = e
		j = 2
		goto a
	}
	o = ak
	goto B
C:
	m.StepsLeft = b - 1
	an = Fn4267(m, g, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = o
		i = e
		j = 3
		goto a
	}
	s = an
	goto D
E:
	m.StepsLeft = b
	return s
l:
	F = 1
	m.StepsLeft = b - 1
	Fn6954(m, t, 0, F)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == F {
		h = t
		i = E
		j = 4
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	R = Fn4221(m, j, 88, 64)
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
func Fn4600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	R = Fn4221(m, j, 6, 64)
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
func Fn4603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Z = Fn4221(m, q, i, 36)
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
func Fn4683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	K = 16844426
x:
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	goto o
w:
	K = l0
	goto x
p:
	m.StepsLeft = b - 1
	Fn4557(m, e, 16950964, l)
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
	P = 16833729
S:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aN
	C = o + 16
	h = o
	goto D
R:
	P = 16833160
	goto S
E:
	m.StepsLeft = b - 1
	Fn4557(m, c, 16943040, C)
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
	Fn4557(m, c, 16883268, h)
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
	Fn4557(m, c, 16956812, 0)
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
	Fn4684(m, n, B, c)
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
	Fn4557(m, c, 16943024, 0)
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
	Fn4557(m, e, 16976653, 0)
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
	bi = *(*int32)(unsafe.Add(a, _consts[23]))
	if bi != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn8210(m, w)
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
	Fn2967(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, v)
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
	Fn2967(m, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	T = *(*int32)(unsafe.Add(a, _consts[15]))
	if T == 0 {
		goto W
	}
	q = T
X:
	if q == 0 {
		x = q
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, _consts[17]))
	if bk != 0 {
		x = q
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn2890(m, bl, w)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	bm = Fn2800(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, bm, w)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	E = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn4767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ah = Fn4766(m, k, f, l, g)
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
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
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
	p = 17997472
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
	aJ = Fn2826(m, w, t, u, p)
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
	Fn2819(m, e, c)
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
func Fn4810(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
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
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17997408 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, h, 17997408)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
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
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[39]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn1604(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16864814)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4811(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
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
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17997408 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, h, 17997408)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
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
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[39]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn1604(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16864814)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4812(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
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
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17997408 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, h, 17997408)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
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
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[39]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn1604(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16864814)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4813(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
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
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17997408 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, h, 17997408)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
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
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O+20)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[39]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn1604(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16864814)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4889(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, k, l, n int32
	var E, y, F, ar, as, at, au, av, aw, ax, z, ay, az, G, o, p int32
	var aA, H, aB, aC, i, aD, aE, I, J, aF, q, aG, aH, aI, aJ, aK int32
	var r, aL, aM, aN, aO, c, e, j, K, aP, aQ, aR, aS, aT, aU, aV int32
	var A, aW, f, aX, aY, L, N, O, s, t, aZ, B, P, a0, Q, a1 int32
	var a2, a3, R, a4, S, u, v, a5, a6, C, a7, T, a8, a9, U, V int32
	var W, X, ba, bb, bc, bd, be, bf, w, bg, bh, bi, Y, Z, bj, x int32
	var bk, aa, bl, ab, bm, ac, bn, ad, D, bo, ae, af, bp, bq, br, bs int32
	var bt, bu, g, bv, bw, bx int32
	h = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	k = l0
	l = l1
	n = h
	E = h
	y = h
	F = h
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	z = h
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	o = E
	p = F
k:
	aA = m.G1
	H = 0
	if base.B2i32(aA == H)|base.B2i32(z == H) != 0 {
		goto l
	}
	i = n
m:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto n
	}
	I = base.B2i32(i == 2)
o:
	if I != 0 {
		goto p
	}
	J = 1
q:
	if J == 0 {
		D = o
		goto b
	}
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(z == 1) != 0 {
		goto r
	}
	x = y
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	ad = o
u:
	D = ad
b:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	k = al
	l = aq
	n = am
	E = an
	y = ap
	F = ao
	goto g
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = af
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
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
	z = ax
	goto i
j:
	az = m.G0
	G = az - 16
	m.G0 = G
	o = 0
	p = G
	goto k
l:
	m.StepsLeft = b - 1
	aB = Fn4887(m, k, n)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		ae = n
		af = 0
		goto c
	}
	i = aB
	goto m
n:
	I = k
	goto o
p:
	J = aD
	goto q
r:
	q = 0
	aG = m.G1
	if aG == 2 {
		goto w
	}
	c = i
	e = 17997804
	j = q
	K = q
x:
	aP = m.G1
	if aP == 2 {
		goto y
	}
	A = q
z:
	aW = m.G1
	if aW != 0 {
		goto A
	}
	f = base.B2i32(c == 0)
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	O = q
	s = j
	t = f
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
F:
	a0 = m.G1
	Q = 0
	if base.B2i32(a0 == Q)|base.B2i32(A == Q) != 0 {
		goto G
	}
H:
	a2 = m.G1
	if a2 == 0 {
		goto I
	}
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	u = s
	v = t
a:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	C = e
M:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(A == 1) != 0 {
		goto N
	}
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = 1
	bj = m.G1
	if bj == Z {
		ae = i
		af = Z
		goto c
	}
	x = Y
	goto s
w:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = aL
	e = aM
	j = aO
	K = aN
	goto x
e:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = V
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
	Y = 0
	goto d
y:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	A = aV
	goto z
A:
	f = K
	goto B
C:
	if f != 0 {
		u = j
		v = f
		goto a
	}
	if c&3 != 0 {
		u = j
		v = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		u = j
		v = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = L & -2
	O = N
	s = L
	t = N
	goto D
E:
	B = O
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == B {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if P != 0 {
		B = P
		goto Q
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn2371(m, t, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		U = e
		V = s
		W = t
		X = 0
		goto e
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	R = c + 20
	if s&1 != 0 {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a4
S:
	Y = S
	goto d
R:
	S = R
	goto S
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	C = a6
	goto M
N:
	m.StepsLeft = b - 1
	Fn2372(m, c, C)
	a = m.M
	b = m.StepsLeft
	T = 1
	a8 = m.G1
	if a8 == T {
		U = C
		V = u
		W = v
		X = T
		goto e
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if l != 0 {
		goto T
	}
U:
	ab = -1
	if aa == ab {
		goto V
	}
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ac
	bn = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	*(*int32)(unsafe.Add(a, uint32(bn+144))) = i
	ad = aa
	goto u
T:
	bl = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	goto U
V:
	bm = *(*int32)(unsafe.Add(a, uint32(x+8)))
	*(*int32)(unsafe.Add(a, _consts[46])) = bm
	D = ab
	goto b
v:
	m.G0 = p + 16
	m.StepsLeft = b
	return D
}
func Fn4899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ac = Fn4892(m, p, b, h)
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
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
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
		f = 18652948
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
	B = 18654428
I:
	f = B
	goto a
G:
	f = 18652944
	goto a
F:
	f = 18652940
	goto a
H:
	B = 18652876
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
	Fn2345(m, l, 16959639, k)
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
	ap = *(*int32)(unsafe.Add(a, _consts[26]))
	t = ap
	goto x
y:
	m.StepsLeft = c - 1
	Fn2345(m, t, 16960734, d)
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
func Fn4940(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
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
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17997804 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, h, 17997804)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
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
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[39]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn1604(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16796516)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4943(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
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
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17997804 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, h, 17997804)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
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
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[39]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn1604(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16796516)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5018(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, as, at, au, av, aw, s, ax, ay, az, b, t, K, aA, aB, aC int32
	var aD, aE, aF, aG, u, aH, aI, aJ, f, aK, v, L, w, N, aL, k int32
	var aM, x, aN, aO, O, P, aP, aQ, aR, l, n, aS, y, Q, aT, o int32
	var z, A, d, aU, R, g, aV, aW, aX, aY, aZ, h, a0, a1, a2, a3 int32
	var a4, e, S, T, U, V, a5, a6, a7, a8, a9, ba, bb, W, bc, bd int32
	var X, Y, Z, be, aa, bf, ab, B, i, p, bg, bh, C, D, bi, ac int32
	var ad, bj, bk, q, bl, ae, af, bm, ag, bn, bo, bp, ah, ai, bq, br int32
	var bs, bt, bu, bv, bw, j, bx, by, bz, aj, bA, E, bB, bC, ak, bD int32
	var F, G, al, am, an, H, I, bE, bF, ao, bG, ap, aq, ar, bH, bI int32
	var bJ, bK, bL, bM, J, bN, bO, bP int32
	_ = bF
	r = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	b = l0
	t = r
	K = r
i:
	aA = m.G1
	if aA == 2 {
		goto j
	}
	u = r
k:
	aH = m.G1
	if aH == 0 {
		goto l
	}
	n = K
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	A = t
	d = n
o:
	aU = m.G1
	R = 0
	if base.B2i32(aU == R)|base.B2i32(u == R) != 0 {
		goto p
	}
	E = A
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	am = E
	an = d
s:
	H = am
	I = an
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
a:
	m.StepsLeft = c
	return
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	az = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b = ax
	t = az
	K = ay
	goto i
e:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ar
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(J))) = b
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ap
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	m.StepsLeft = c
	return
j:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	u = aG
	goto k
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aI&31 != 1 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[15]))
	if aJ != 0 {
		goto a
	}
	f = 0
	aK = m.G0
	v = aK - 16
	m.G0 = v
	if b == f {
		l = f
		goto c
	}
	if b&3 != 0 {
		l = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	if L == 0 {
		goto u
	}
	k = L
v:
	if k != 0 {
		goto w
	}
x:
	x = k
f:
	m.StepsLeft = c - 1
	aN = Fn2800(m, x)
	a = m.M
	c = m.StepsLeft
	O = aN
y:
	P = 0
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if aP == P {
		l = P
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+36)))
	l = base.B2i32(O != aR)
c:
	m.G0 = v + 16
	n = base.B2i32(l == 0)
	goto m
z:
	aO = *(*int32)(unsafe.Add(a, uint32(k+328)))
	O = aO
	goto y
u:
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	if w == 0 {
		x = f
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if N == 0 {
		x = f
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N+12)))
	k = aL
	goto v
w:
	aM = *(*int32)(unsafe.Add(a, _consts[17]))
	if aM == 0 {
		goto z
	}
	goto x
n:
	if n != 0 {
		H = t
		I = n
		goto d
	}
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y&31 != 26 {
		goto b
	}
	if y&127002 == 53274 {
		goto b
	}
	if y&131072 != 0 {
		goto A
	}
	Q = 1610612736
B:
	o = Q
C:
	z = o & 335544320
	if z != 0 {
		H = z
		I = o
		goto d
	}
	A = z
	d = o
	goto o
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	o = aT
	goto C
A:
	Q = 1879048193
	goto B
p:
	g = 0
	aV = m.G1
	if aV == 2 {
		goto D
	}
	e = d
	S = g
	T = g
	U = g
	V = g
E:
	a5 = m.G1
	if a5 == 2 {
		goto F
	}
	W = g
G:
	bc = m.G1
	if bc == 0 {
		goto H
	}
	ab = S
	B = T
	i = U
	p = V
I:
	bg = m.G1
	if bg == 0 {
		goto J
	}
	C = ab
	D = B
K:
	bi = m.G1
	ac = 0
	if base.B2i32(bi == ac)|base.B2i32(W == ac) != 0 {
		goto L
	}
	q = i
M:
	bl = m.G1
	if q != 0 {
		goto N
	}
	ae = 1
O:
	if ae == 0 {
		ag = q
		goto P
	}
	af = q
Q:
	bm = m.G1
	if bm == 0 {
		ai = e&1811415040 | 335544321
		goto R
	}
	ag = af
P:
	bn = m.G1
	if bn != 0 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, _consts[64]))
	bp = base.I32_div_s(ag-bo, int32(20))
	ah = bp | e&1878523904 | 268435456
T:
	ai = ah
R:
	bq = m.G1
	if bq == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = m.G1
	if bA == 1 {
		ap = A
		aq = d
		ar = 0
		goto e
	}
	E = aj
	goto q
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = a0
	S = a4
	T = a1
	U = a2
	V = a3
	goto E
V:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	aj = 0
	goto g
F:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	W = bb
	goto G
H:
	bd = m.G0
	X = 16
	Y = bd - X
	m.G0 = Y
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	be = *(*int32)(unsafe.Add(a, _consts[64]))
	aa = be + e&524287*20
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aa+X))))
	ab = Z
	B = base.B2i32(uint32(Z) <= uint32(bf))
	i = aa
	p = Y
	goto I
J:
	if B != 0 {
		af = i
		goto Q
	}
	bh = *(*int32)(unsafe.Add(a, _consts[66]))
	C = p + 15
	D = bh
	goto K
L:
	ad = 1
	m.StepsLeft = c - 1
	bj = Fn5755(m, i, D, 2, C, ad)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == ad {
		goto V
	}
	q = bj
	goto M
N:
	ae = bl
	goto O
S:
	ah = e
	goto T
U:
	m.G0 = p + 16
	aj = ai
	goto g
r:
	if E&67108864 != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[64]))
	ak = bC + d&524287*20
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	F = int32(uint32(d)>>19) & 255
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ak+17))))
	if uint32(G) < uint32(F) {
		goto W
	}
	al = G
X:
	if uint32(al) <= uint32(bD) {
		goto a
	}
	am = G
	an = F
	goto s
W:
	al = F
	goto X
t:
	m.StepsLeft = c - 1
	bF = Fn2833(m, b)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bG = m.G1
	if bG == ao {
		ap = H
		aq = I
		ar = ao
		goto e
	}
	goto a
	goto a
}
func Fn5021(m *base.Module, l0 int32, l1 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[67]))
	j = aX
	goto q
r:
	ae = 0
	aZ = m.G1
	if aZ == 2 {
		goto H
	}
	C = j
	l = 16849778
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
	bi = Fn5897(m, l, n)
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
	bm = Fn4440(m, G, F, C)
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
	bA = *(*int32)(unsafe.Add(a, _consts[68]))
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
	Fn6851(m, q)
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
	bU = Fn6854(m, q, I, r)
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
	ca = *(*int32)(unsafe.Add(a, _consts[68]))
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
	cw = Fn6831(m, d)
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
	cA = Fn6861(m, T, P)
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
	cO = *(*int32)(unsafe.Add(a, _consts[68]))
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
	Fn6851(m, u)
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
	c8 = Fn6854(m, u, Y, Z)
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
func Fn5041(m *base.Module, l0 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, _consts[15]))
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
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	if w != 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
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
	s = *(*int32)(unsafe.Add(a, _consts[5]))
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
	ae = Fn5818(m, j, f, g)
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
func Fn5042(m *base.Module, l0 int32, l1 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	if y != 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aE = Fn2944(m, 48)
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
	aH = Fn2944(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 18005712
	*(*int64)(unsafe.Add(a, uint32(c))) = 770
	K = c
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	goto x
o:
	m.StepsLeft = b - 1
	aW = Fn5821(m, u, h, i)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	if aZ == 0 {
		goto H
	}
d:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = i
I:
	m.G0 = j + 16
	goto r
H:
	N = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn5143(m *base.Module, l0 int32) int32 {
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
	W = base.B2i32(e != 17999112)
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
	if s == 17999012 {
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
	Fn2371(m, e, 17999012)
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
	a6 = Fn5129(m, d, 16, f)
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
	bb = Fn1626(m, d, w, 4, 0, 66)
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
	Fn8191(m, d, 16)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	bf = Fn5130(m, 17999076, f, x)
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
	Fn2819(m, u, h)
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
	Fn2372(m, o, 16834248)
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
func Fn5180(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = Fn5206(m, e, h)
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
	at = Fn5206(m, h, j)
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
func Fn5281(m *base.Module, l0 int32) int32 {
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
	I = 16943073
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
	bz = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = bz
	goto K
L:
	m.StepsLeft = b - 1
	bB = Fn5906(m, ae, I, ad, 2)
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
	b7 = Fn7065(m, K, 2865, ai, ai)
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
	ca = Fn5940(m, N)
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
	cd = Fn1972(m)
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
	cg = Fn1968(m)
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
	aI = Fn1916(m, x)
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
	cm = Fn5896(m, c)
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
	cq = Fn1921(m, c)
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
	cv = Fn5896(m, c)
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
	cz = Fn6013(m, c)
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
	cN = Fn5919(m, f, 16923300, aQ)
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
	c8 = Fn7065(m, S, 2865, aq, aq)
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
	db = Fn5940(m, U)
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
	de = Fn1972(m)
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
	dh = Fn1968(m)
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
	aV = Fn1916(m, y)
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
	dn = Fn5896(m, d)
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
	dr = Fn1921(m, d)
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
	dw = Fn5896(m, d)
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
	dA = Fn6013(m, d)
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
	dO = Fn5990(m, f, H)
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
	dR = Fn5990(m, e, f)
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
	dU = Fn5919(m, e, 16943024, a2)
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
func Fn5371(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = 16799746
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
	aX = *(*int32)(unsafe.Add(a, _consts[15]))
	f = W
	X = aX
	goto D
E:
	if X != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	if aZ == a1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	a2 = *(*int32)(unsafe.Add(a, _consts[70]))
	z = a2
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16810140, f)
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
	Fn2388(m, c, 16795689)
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
	cm = Fn1650(m, c)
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
	cn = Fn4468(m, c)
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
	Fn2388(m, c, 16795689)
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
	bR = Fn4447(m, c, aj, 16795689, 3505)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[26]))
	t = b5
	goto t
u:
	m.StepsLeft = b - 1
	Fn2345(m, t, 16959223, j)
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
	*(*int64)(unsafe.Add(a, _consts[69])) = ao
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
func Fn5458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var s, G, H, I, J, K, g, L, N, O, P, Q, c, j, h, d int32
	var t, R, S, T, U, V, W, X, n, Y, Z, k, aa, u, ab, ac int32
	var b, ad, o, ae, v, af, p, q, ag, w, ah, r, ai, aj, x, ak int32
	var f, al, y, z, l, am, A, B, an, C, D, E, F, ao, ap, aq int32
	var ar, as, at, i, au, av, aw int32
	s = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	j = l1
	h = l2
	d = l3
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	n = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	k = t
h:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(n == u) != 0 {
		goto i
	}
	b = j
j:
	ad = m.G1
	if ad != 0 {
		goto k
	}
	o = base.B2i32(uint32(h) <= uint32(b))
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	p = o
	q = k
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	r = p
p:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	f = c
r:
	al = m.G1
	if al != 0 {
		goto s
	}
	if uint32(d) < uint32(f+b) {
		goto t
	}
	y = f
u:
	if 0 < f {
		l = y
		goto a
	}
	if f <= -2 {
		l = d - b
		goto a
	}
	z = base.B2i32(uint32(b) < uint32(d))
v:
	l = z
a:
	am = m.G1
	if am != 0 {
		goto w
	}
	A = l + b
x:
	B = A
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
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = L
	j = Q
	h = N
	d = O
	t = P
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
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = e
	return 0
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	n = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c+56)))
	k = Z
	goto h
i:
	m.StepsLeft = e - 1
	ab = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, h, d, c)
	a = m.M
	e = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		C = j
		D = h
		E = k
		F = 0
		goto b
	}
	b = ab
	goto j
k:
	o = h
	goto l
m:
	if o != 0 {
		B = b
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	p = v
	q = base.B2i32(v != af)
	goto n
o:
	if uint32(b) < uint32(d) {
		goto A
	}
	w = 0
B:
	if q == 0 {
		l = w
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	r = ah
	goto p
A:
	w = p
	goto B
q:
	m.StepsLeft = e - 1
	aj = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, b, d, c)
	a = m.M
	e = m.StepsLeft
	x = 1
	ak = m.G1
	if ak == x {
		C = b
		D = r
		E = q
		F = x
		goto b
	}
	f = aj
	goto r
s:
	z = f
	goto v
t:
	y = d - b
	goto u
w:
	A = b
	goto x
z:
	m.StepsLeft = e
	return B
}
func Fn5464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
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
func Fn5595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ai = Fn3395(m, f, -1)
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
	az = Fn4555(m, i, g)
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
func Fn5828(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, C, D, E, F, G, h, H, I, J, K, L, c, q, r, s int32
	var t, N, O, P, Q, R, S, T, n, U, V, i, W, k, u, v int32
	var w, x, o, d, e, p, X, y, Y, Z, l, aa, ab, z, ac, f int32
	var ad, ae, af, A, B, ag, ah, ai, aj, ak, al, j, am, an, ao int32
	var ap, aq, ar, as int64
	g = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	q = g
	r = g
	s = g
	t = g
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	n = g
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	o = q
	d = r
	e = s
	p = t
h:
	X = m.G1
	y = 0
	if base.B2i32(X == y)|base.B2i32(n == y) != 0 {
		goto i
	}
	l = p
j:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(n == 1) != 0 {
		goto k
	}
	f = o
l:
	ad = m.G1
	if ad == 0 {
		goto m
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
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = H
	q = L
	r = I
	s = J
	t = K
	goto d
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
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
	V = m.G0
	i = V - 32
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = W
	ap = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aq
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	u = int32(12) << (uint(k) % 32)
	if 5 <= uint32(k) {
		goto n
	}
	w = k
	x = 0
o:
	o = w
	d = i
	e = int32(int64(x) + int64(u))
	p = u
	goto h
n:
	v = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[73])))
	w = v
	x = v << 2
	goto o
i:
	m.StepsLeft = b - 1
	Y = Fn2944(m, e)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		A = p
		B = 0
		goto a
	}
	l = Y
	goto j
k:
	m.StepsLeft = b - 1
	ab = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	z = 1
	ac = m.G1
	if ac == z {
		A = l
		B = z
		goto a
	}
	f = ab
	goto l
m:
	if e == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+20)))
	base.MemoryCopy(m, l, ae, e)
b:
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = af
	ar = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = as
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	m.G0 = d + 32
	m.StepsLeft = b
	return f
}
func Fn5855(m *base.Module, l0 int32, l1 int32) {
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
func Fn5890(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = 16976656
	if d == 0 {
		g = v
		goto b
	}
	l = v
	goto j
k:
	m.StepsLeft = c - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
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
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(X)
	h = b + 4
	goto o
p:
	m.StepsLeft = c - 1
	Z = Fn5883(m, h)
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
	ad = Fn5867(m, 18654384, i, o)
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
func Fn5991(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, c, o, w, x int32
	var p, ak, al, am, an, ao, ap, aq, q, ar, y, h, d, as, z, at int32
	var A, au, B, i, j, r, av, C, D, s, k, aw, E, t, ax, F int32
	var ay, az, l, aA, G, H, aB, aC, u, I, aD, J, K, L, N, v int32
	var aE, aF, n, O, P, Q, R, aG, aH, S, aI, T, aJ, U, V, W int32
	var X, Y, Z, aK, aL, aM, aN, aO, aP, g, aQ, aR, aS int32
	e = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	c = l0
	o = e
	w = e
	x = e
	p = e
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	q = e
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	h = w
	d = x
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	B = e
	i = o
	j = h
	r = p
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	s = d
	k = r
l:
	aw = m.G1
	if k != 0 {
		goto m
	}
	E = 1
n:
	t = 0
	ax = m.G1
	if base.B2i32(ax == t)|base.B2i32(q == t) != 0 {
		goto o
	}
	F = t
p:
	if F != 0 {
		goto q
	}
	l = s
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	J = c
	K = k
t:
	L = J
	N = l
	v = K
u:
	aE = m.G1
	if aE == 0 {
		goto v
	}
	n = L
	O = i
	P = j
	Q = N
	R = v
w:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	T = n
y:
	aJ = m.G1
	if aJ == 0 {
		goto z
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
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = af
	o = aj
	w = ag
	x = ah
	p = ai
	goto d
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Z
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = V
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
	q = aq
	goto f
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.B2i32(y&65536 == 0)
	d = y
	goto h
i:
	if h != 0 {
		n = c
		O = o
		P = h
		Q = d
		R = p
		goto w
	}
	z = c + 16
	if d&8192 != 0 {
		goto A
	}
	A = z
B:
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	B = base.B2i32(uint32(d&532676608) < 12582912)
	i = au
	j = A
	r = 1
	goto j
A:
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	A = at
	goto B
k:
	if B != 0 {
		L = c
		N = d
		v = r
		goto u
	}
	C = 127
	D = int32(uint32(d)>>22) & C
	s = D
	k = base.B2i32(D != C)
	goto l
m:
	E = aw
	goto n
o:
	F = E
	goto p
q:
	m.StepsLeft = b - 1
	ay = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		U = c
		V = i
		W = j
		X = s
		Y = k
		Z = 0
		goto a
	}
	l = ay
	goto r
s:
	G = 0
	if l < G {
		u = G
		goto b
	}
	H = l & 16777215
	aB = *(*int32)(unsafe.Add(a, _consts[37]))
	if aB <= H {
		u = 0
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H<<4)+uint32(_consts[38])))
	u = aC
b:
	I = u + 12
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	J = I
	K = aD
	goto t
v:
	aF = *(*int32)(unsafe.Add(a, uint32(v+(i+j))))
	m.StepsLeft = b
	return aF
x:
	m.StepsLeft = b - 1
	aH = Fn5883(m, n)
	a = m.M
	b = m.StepsLeft
	S = 1
	aI = m.G1
	if aI == S {
		U = n
		V = O
		W = P
		X = Q
		Y = R
		Z = S
		goto a
	}
	T = aH
	goto y
z:
	m.StepsLeft = b
	return T
}
func Fn6031(m *base.Module, l0 int32) int32 {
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
	F = 16845851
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
	bk = Fn7115(m, q, s, I, I)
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
	bp = Fn6300(m, s)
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
	bo = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[74])))
	J = j
	K = bo
	goto h
R:
	m.StepsLeft = b - 1
	Fn2392(m, q, F, L, d)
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
	bX = Fn5867(m, 18620560, w, ay)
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
	Fn2365(m, 16833444, 0)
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
	Fn2365(m, 16833444, 0)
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
	cm = *(*int32)(unsafe.Add(a, _consts[19]))
	ab = cm
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16845794, h)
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
func Fn6152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, _consts[75]))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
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
	h = 16887148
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
	aZ = Fn8202(m, h)
	a = m.M
	b = m.StepsLeft
	A = e
	B = e + 8
	C = aZ
	goto I
J:
	Z = 0
	m.StepsLeft = b - 1
	a1 = Fn5889(m, B, h, C, Z)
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
	a4 = Fn4092(m, D, E)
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
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(bi)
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
	bm = *(*int32)(unsafe.Add(a, _consts[77]))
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
	bF = Fn7002(m, u, F, G, H, ad)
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
	Fn6954(m, J, 0, aj)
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
func Fn6154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, _consts[78]))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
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
	h = 16887148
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
	aZ = Fn8202(m, h)
	a = m.M
	b = m.StepsLeft
	A = e
	B = e + 8
	C = aZ
	goto I
J:
	Z = 0
	m.StepsLeft = b - 1
	a1 = Fn5889(m, B, h, C, Z)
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
	a4 = Fn4092(m, D, E)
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
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(bi)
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
	bm = *(*int32)(unsafe.Add(a, _consts[77]))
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
	bF = Fn7002(m, u, F, G, H, ad)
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
	Fn6954(m, J, 0, aj)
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
func Fn6216(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, L, N, O, P, Q, r, R, S, T, c, y, z, U, V, W int32
	var X, Y, Z, aa, f, ab, o, s, ac, h, A, ad, i, t, ae, B int32
	var af, ag, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, ar, as, C int32
	var at, D, au, u, av, E, F, aw, ax, ay, az, aA, aB, aC, G, aD int32
	var aE, aF, aG, aH, v, aI, g, aJ, H, aK, aL, I, aM, p, aN, aO int32
	var aP, j, aQ, aR, aS, w, aT, aU, aV, J, aW, K, e, aX, k, l int32
	var n, aY, aZ, a0, a1, a2, a3, x, a4, a5, a6 int32
	q = 0
	L = m.G1
	if L == 2 {
		goto e
	}
	c = l0
	y = q
	z = q
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	f = q
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	o = y
	s = z
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	i = o
	t = s
l:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(f == B) != 0 {
		goto m
	}
	g = t
n:
	aJ = m.G1
	if g != 0 {
		goto o
	}
	H = 1
p:
	if H == 0 {
		e = i
		goto a
	}
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	p = i
r:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
	j = p
t:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 3) != 0 {
		goto u
	}
	w = g
v:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 4) != 0 {
		goto w
	}
	J = c
x:
	aW = m.G1
	if aW != 0 {
		goto y
	}
	K = base.B2i32(J <= 0)
z:
	e = K
a:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = R
	y = T
	z = S
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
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
	f = aa
	goto h
i:
	o = 1
	s = base.B2i32(c == 2)
	goto j
k:
	if s != 0 {
		e = o
		goto a
	}
	if c&1 != 0 {
		e = o
		goto a
	}
	h = 0
	if c == h {
		e = h
		goto a
	}
	if c&2 != 0 {
		e = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(A&31 != 10)
	if A&31 != 10 {
		e = h
		goto a
	}
	i = h
	t = ad
	goto l
m:
	af = m.G1
	if af == 2 {
		goto B
	}
	d = c
C:
	am = m.G1
	if am == 2 {
		goto D
	}
	C = 0
E:
	at = m.G1
	if at == 0 {
		goto F
	}
	u = d
G:
	av = m.G1
	E = 0
	if base.B2i32(av == E)|base.B2i32(C == E) != 0 {
		goto H
	}
I:
	ax = m.G1
	if ax == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = m.G1
	if aI == 1 {
		k = i
		l = t
		n = 0
		goto b
	}
	g = v
	goto n
B:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = al
	goto C
K:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = F
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + G
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + G
	v = 0
	goto c
D:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = as
	goto E
F:
	if d&1 != 0 {
		goto L
	}
	if d == 0 {
		goto d
	}
	if d&2 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&31 != 10 {
		goto d
	}
	v = base.B2i32(D&8192 == 0)
	goto c
L:
	v = int32(uint32(d) >> 31)
	goto c
d:
	au = *(*int32)(unsafe.Add(a, _consts[19]))
	u = au
	goto G
H:
	F = 0
	m.StepsLeft = b - 1
	Fn2345(m, u, 16819254, F)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto K
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = aJ
	goto p
q:
	m.StepsLeft = b - 1
	aL = Fn1640(m, -1)
	a = m.M
	b = m.StepsLeft
	I = 1
	aM = m.G1
	if aM == I {
		k = i
		l = g
		n = I
		goto b
	}
	p = aL
	goto r
s:
	m.StepsLeft = b - 1
	aO = Fn4307(m, c, p)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		k = p
		l = g
		n = 2
		goto b
	}
	j = aO
	goto t
u:
	m.StepsLeft = b - 1
	aR = Fn1640(m, -1)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		k = j
		l = g
		n = 3
		goto b
	}
	w = aR
	goto v
w:
	m.StepsLeft = b - 1
	aU = Fn1615(m, j, c, w)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		k = j
		l = w
		n = 4
		goto b
	}
	J = aU
	goto x
y:
	K = j
	goto z
A:
	m.StepsLeft = b
	return e
}
func Fn6228(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ak, al, am, an, ao, g, ap, aq, ar, as, at, c, D, t, E int32
	var u, au, av, aw, ax, ay, az, aA, v, aB, aC, F, G, h, l, aD int32
	var H, w, aE, I, J, n, e, aF, K, L, aG, aH, aI, aJ, aK, aL int32
	var aM, d, aN, aO, aP, aQ, aR, aS, aT, x, aU, N, aV, O, aW, o int32
	var aX, p, aY, aZ, P, Q, R, q, a0, S, a1, a2, r, y, a3, T int32
	var a4, a5, i, a6, a7, z, a8, U, a9, ba, V, W, bb, bc, bd, be int32
	var bf, X, bg, bh, bi, bj, bk, Y, bl, j, bm, Z, bn, aa, ab, bo int32
	var A, B, C, bp, bq, ac, br, ad, s, bs, ae, bt, bu, af, bv, ag int32
	var ah, ai, aj, bw, bx, by, bz, bA, bB, k, bC, bD, bE int32
	f = 0
	ak = m.G1
	if ak == 2 {
		goto h
	}
	c = l0
	D = f
	t = f
	E = f
	u = f
i:
	au = m.G1
	if au == 2 {
		goto j
	}
	v = f
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	n = D
	e = E
m:
	aF = m.G1
	K = 0
	if base.B2i32(aF == K)|base.B2i32(v == K) != 0 {
		goto n
	}
	j = t
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	B = n
	C = u
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	s = j
s:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	af = s
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = ap
	D = aq
	t = at
	E = ar
	u = as
	goto i
d:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aj
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ai
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	m.StepsLeft = b
	return 0
j:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	v = aA
	goto k
l:
	aC = m.G0
	F = aC - 16
	m.G0 = F
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	h = c + 4
a:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto y
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aD&8220 != 0 {
		goto z
	}
	I = l
A:
	J = I
B:
	n = J
	e = F
	goto m
e:
	switch c {
	case 0:
		h = 18652948
		goto a
	default:
	case 2:
		goto C
	case 6:
		goto D
	}
	if c&1 != 0 {
		goto E
	}
	G = 18654428
F:
	h = G
	goto a
D:
	h = 18652944
	goto a
C:
	h = 18652940
	goto a
E:
	G = 18652876
	goto F
y:
	J = 0
	goto B
z:
	H = l
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(H+20)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if aE&8220 != 0 {
		H = w
		goto G
	}
	I = w
	goto A
n:
	L = 0
	aG = m.G1
	if aG == 2 {
		goto H
	}
	d = n
I:
	aN = m.G1
	if aN == 2 {
		goto J
	}
	x = L
K:
	aU = m.G1
	if aU != 0 {
		goto L
	}
	N = base.B2i32(d == 0)
M:
	aV = m.G1
	if aV == 0 {
		goto N
	}
O:
	a3 = m.G1
	T = 0
	if base.B2i32(a3 == T)|base.B2i32(x == T) != 0 {
		goto P
	}
Q:
	a5 = m.G1
	if a5 == 0 {
		goto R
	}
	i = d
b:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
	z = i
T:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(x == 1) != 0 {
		goto U
	}
V:
	ba = m.G1
	if ba == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bl = m.G1
	if bl == 1 {
		ag = n
		ah = t
		ai = u
		aj = 0
		goto d
	}
	j = Y
	goto o
H:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	d = aM
	goto I
g:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = W
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + X
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = V
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + X
	Y = 0
	goto f
J:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	x = aT
	goto K
L:
	N = L
	goto M
N:
	if N != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O&31 != 2 {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if aW&32 == 0 {
		goto X
	}
	P = d
	Q = O
Y:
	if Q&65536 != 0 {
		goto Z
	}
	R = 96
aa:
	q = *(*int32)(unsafe.Add(a, uint32(R+P)))
	a0 = base.B2i32(q == 2)
	if q == 2 {
		i = a0
		goto b
	}
	S = q + 20
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if a1&1 == 0 {
		goto ab
	}
	r = S
ac:
	if r == 0 {
		i = r
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if y == 2 {
		i = y
		goto b
	}
	Y = y
	goto f
c:
	goto O
X:
	o = d
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if aX&8223 != 8194 {
		i = o
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn4409(m, o)
	a = m.M
	b = m.StepsLeft
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p+94))))
	if aY&32 == 0 {
		o = p
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	P = p
	Q = aZ
	goto Y
Z:
	R = 104
	goto aa
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	r = a2
	goto ac
P:
	m.StepsLeft = b - 1
	Fn2348(m, d, 2)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		V = d
		W = 0
		goto g
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	a7 = *(*int32)(unsafe.Add(a, _consts[19]))
	z = a7
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16794200, 0)
	a = m.M
	b = m.StepsLeft
	U = 1
	a9 = m.G1
	if a9 == U {
		V = z
		W = U
		goto g
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&1040384 != 0 {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = bn
af:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab&8192 != 0 {
		goto ag
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+12)))
	A = bo
ah:
	B = A
	C = base.B2i32(aa == A)
	goto q
ae:
	aa = int32(uint32(Z)>>13) & 127
	goto af
ag:
	A = int32(uint32(ab)>>15) & 127
	goto ah
r:
	if C != 0 {
		af = j
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&1040384 != 0 {
		goto ai
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = br
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	s = bq
	goto s
ai:
	ad = int32(uint32(ac)>>13) & 127
	goto aj
t:
	m.StepsLeft = b - 1
	Fn2345(m, s, 16934784, e)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bt = m.G1
	if bt == ae {
		ag = B
		ah = s
		ai = C
		aj = ae
		goto d
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = e + 16
	m.StepsLeft = b
	return af
}
func Fn6420(m *base.Module, l0 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[28]))
	h = base.B2i32(af != ag)
	i = d
	j = c + 8
	goto j
c:
	switch d {
	case 0:
		e = 18652948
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
	A = 18654428
y:
	e = A
	goto a
w:
	e = 18652944
	goto a
v:
	e = 18652940
	goto a
x:
	A = 18652876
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
	al = Fn6382(m, k, i, l)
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
	ap = *(*int32)(unsafe.Add(a, _consts[79]))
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
	aI = Fn7002(m, p, u, v, w, F)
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
func Fn6438(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, af, ag, ah, ai, aj, d, ak, al, j, B, am, an, ao, ap, aq int32
	var ar, as, p, at, au, c, C, D, av, q, e, aw, E, ax, ay, az int32
	var aA, F, aB, aC, G, aD, aE, aF, aG, aH, aI, f, aJ, aK, aL int32
	var r, aM, aN, aO, H, s, I, t, k, J, g, K, u, L, N, O int64
	var P, v, l, Q, h, R, w, S, T, U, V, aP, aQ, i, n, aR int64
	var o, x, W, X, y, Y, aS, Z, aT, aa, z, ab, ac, ad, ae int64
	_ = aA
	A = 0
	r = 0
	af = m.G1
	if af == 2 {
		goto b
	}
	j = l0
	B = A
	H = r
	s = r
	I = r
c:
	am = m.G1
	if am == 2 {
		goto d
	}
	p = A
e:
	at = m.G1
	if at == 0 {
		goto f
	}
	q = j
	e = B
	i = H
	n = I
g:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(p == E) != 0 {
		goto h
	}
	o = s
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	z = i
	ab = n
k:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(p == 1) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 32
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	j = ak
	B = al
	H = aM
	s = aO
	I = aN
	goto c
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = G
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 32
	m.StepsLeft = b
	return
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = as
	goto e
f:
	au = m.G0
	c = au - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	D = c + 16
	t = *(*int64)(unsafe.Add(a, uint32(j)))
	k = 0
	J = 1000000000
	g = 32
	K = int64(uint64(t) >> (uint(g) % 64))
	u = 4294967295
	L = t & u
	N = J * L
	O = int64(uint64(N)>>(uint(g)%64)) + J*K
	P = L*k + O&u
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = t*k + k + k*K + int64(uint64(O)>>(uint(g)%64)) + int64(uint64(P)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(D))) = N&u | P<<(uint(g)%64)
	v = *(*int64)(unsafe.Add(a, uint32(j)+8))
	l = 0
	Q = 1000
	h = 32
	R = int64(uint64(v) >> (uint(h) % 64))
	w = 4294967295
	S = v & w
	T = Q * S
	U = int64(uint64(T)>>(uint(h)%64)) + Q*R
	V = S*l + U&w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v*l + l + l*R + int64(uint64(U)>>(uint(h)%64)) + int64(uint64(V)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = T&w | V<<(uint(h)%64)
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(C+28)))
	q = av
	e = c
	i = aQ
	n = aP
	goto g
h:
	m.StepsLeft = b - 1
	aR = Fn6406(m)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		ac = i
		ad = s
		ae = n
		G = 0
		goto a
	}
	o = aR
	goto i
j:
	x = i + n
	if uint64(x) < uint64(i) {
		goto p
	}
	W = x
q:
	X = o + W
	y = -1
	if uint64(X) < uint64(o) {
		goto r
	}
	Y = X
s:
	aS = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if aS != 0 {
		goto t
	}
	Z = Y
u:
	aT = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if aT != 0 {
		goto v
	}
	aa = Z
w:
	z = aa
	ab = x
	goto k
p:
	W = -1
	goto q
r:
	Y = y
	goto s
t:
	Z = y
	goto u
v:
	aa = y
	goto w
l:
	m.StepsLeft = b - 1
	aA = Fn6439(m, q, z, 2)
	a = m.M
	b = m.StepsLeft
	F = 1
	aB = m.G1
	if aB == F {
		ac = z
		ad = o
		ae = ab
		G = F
		goto a
	}
	goto m
n:
	m.G0 = e + 48
	goto o
}
func Fn6457(m *base.Module, l0 int32) int32 {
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
	if A == 18004028 {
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
	Fn2371(m, r, 18004028)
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
	Fn2372(m, c, 16793804)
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
	bj = Fn6386(m, l, 3731, u)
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
func Fn6530(m *base.Module, l0 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	a8 = Fn2931(m, 24)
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
	bb = Fn2815(m, h, 8199, 24)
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
	bg = Fn2814(m, s, r, 7, 24)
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
	bk = Fn2889(m, 0, 4)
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
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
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
	bH = Fn1428(m, t, N)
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
func Fn6596(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, a2, a3, a4, a5, ae, a6, y, a7, a8, a9, ba, bb, bc, bd, h int32
	var be, af, j, bf, bg, bh, bi, bj, k, bk, bl, bm, bn, bo, c, l int32
	var n, ag, ah, bp, bq, br, bs, bt, bu, bv, z, bw, bx, ai, i, o int32
	var by, bz, aj, ak, N, p, q, bA, A, O, P, bB, al, bC, bD, am int32
	var bE, an, bF, B, bG, r, s, t, bH, ao, bI, bJ, ap, aq, ar, bK int32
	var bL, bM, Q, bN, bO, bP, R, S, T, U, bQ, bR, bS, bT, bU, bV int32
	var u, bW, bX, bY, as, bZ, V, b0, C, b1, D, b2, at, E, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, F, cb, cc, cd, ce, cf, cg, ch, ci, au int32
	var cj, ck, av, cl, aw, cm, cn, co, cp, cq, ax, cr, cs, ct, cu, cv int32
	var ay, az, cw, W, cx, X, cy, aA, cz, cA, cB, cC, cD, Y, cE, aB int32
	var cF, cG, cH, cI, cJ, cK, cL, aC, cM, aD, cN, G, cO, aE, aF, cP int32
	var cQ, d, cR, aG, aH, aI, cS, aJ, cT, cU, cV, cW, cX, cY, cZ, Z int32
	var c0, c1, c2, aa, c3, H, c4, c5, c6, c7, c8, c9, da, db, I, dc int32
	var dd, de, df, dg, dh, di, dj, aK, dk, dl, aL, dm, aM, dn, do, dp int32
	var dq, dr, aN, ds, dt, du, dv, dw, aO, dx, ab, dy, aP, dz, J, dA int32
	var dB, dC, dD, dE, dF, dG, dH, K, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var aQ, dQ, dR, aR, dS, aS, dT, dU, dV, dW, dX, aT, dY, dZ, d0, d1 int32
	var d2, aU, d3, aV, d4, v, w, d5, d6, d7, d8, d9, ea, aW, eb, ec int32
	var ed int32
	var ee, ac, aX, L, aY, f, ef, eg, g, aZ, a0, e, ad, x int64
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	y = l0
	ac = 0
j:
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	h = 0
l:
	be = m.G1
	af = 0
	if base.B2i32(be == af)|base.B2i32(h == af) != 0 {
		goto m
	}
	V = y
n:
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	C = V
	L = ac
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	D = C
	f = L
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	E = D
t:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	W = E
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	X = W
x:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	H = X
z:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	ab = H
B:
	dy = m.G1
	if dy == 0 {
		goto C
	}
	aP = ab
	ad = f
D:
	dz = m.G1
	if dz != 0 {
		goto E
	}
	J = base.I32_wrap_i64(ad)
F:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
	aV = J
H:
	d4 = m.G1
	if d4 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ee = *(*int64)(unsafe.Add(a, uint32(ae)+4))
	y = a6
	ac = ee
	goto j
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = w
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = v
	*(*int64)(unsafe.Add(a, uint32(aW)+4)) = x
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 12
	m.StepsLeft = b
	return 0
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	h = bd
	goto l
m:
	j = 0
	bf = m.G1
	if bf == 2 {
		goto J
	}
	c = y
	l = j
	n = j
	ag = j
	ah = j
K:
	bp = m.G1
	if bp == 2 {
		goto L
	}
	z = j
M:
	bw = m.G1
	if bw == 0 {
		goto N
	}
	i = ag
	o = ah
O:
	by = m.G1
	if by == 0 {
		goto P
	}
	N = l
	p = n
	q = i
Q:
	bA = m.G1
	if bA == 0 {
		goto R
	}
	P = N
S:
	bB = m.G1
	al = 0
	if base.B2i32(bB == al)|base.B2i32(z == al) != 0 {
		goto T
	}
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	am = P
W:
	bE = m.G1
	if bE == 0 {
		goto X
	}
	r = am
	s = p
	t = q
b:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(z == 1) != 0 {
		goto Y
	}
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	ap = r
	aq = s
	ar = t
ab:
	bK = m.G1
	if bK == 0 {
		goto ac
	}
	Q = ap
ad:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(z == 2) != 0 {
		goto ae
	}
af:
	bP = m.G1
	if bP == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bZ = m.G1
	if bZ == 1 {
		v = y
		x = ac
		w = 0
		goto a
	}
	V = as
	goto n
J:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = bk
	l = bl
	n = bo
	ag = bm
	ah = bn
	goto K
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = U
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = S
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	as = 0
	goto e
L:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	z = bv
	goto M
N:
	bx = m.G0
	ai = bx - 16
	m.G0 = ai
	i = base.B2i32(c == 0)
	o = ai
	goto O
P:
	if i != 0 {
		r = l
		s = n
		t = i
		goto b
	}
	if c&3 != 0 {
		r = l
		s = n
		t = i
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz&31 != 12 {
		r = l
		s = n
		t = i
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = aj & -2
	N = ak
	p = aj
	q = ak
	goto Q
R:
	A = N
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 18008752 {
		am = A
		goto W
	}
	O = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if O != 0 {
		A = O
		goto ah
	}
	P = O
	goto S
T:
	m.StepsLeft = b - 1
	Fn2371(m, q, 18008752)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		R = P
		S = p
		T = q
		U = 0
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	an = c + 20
	if p&1 == 0 {
		goto ai
	}
	B = an
aj:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(B+28))))
	if bG&14336 == 6144 {
		ap = B
		aq = p
		ar = q
		goto ab
	}
	m.G0 = o + 16
	as = B
	goto e
ai:
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	B = bF
	goto aj
Y:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16859712)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bI = m.G1
	if bI == ao {
		R = r
		S = s
		T = t
		U = ao
		goto c
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bL = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	bM = Fn4410(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	Q = bL
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16958983, o)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		R = Q
		S = aq
		T = ar
		U = 2
		goto c
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aX = *(*int64)(unsafe.Add(a, uint32(V)))
	C = base.B2i32(aX&1 == 0)
	L = aX
	goto p
q:
	if C != 0 {
		aP = C
		ad = L
		goto D
	}
	aY = L >> 1
	D = base.B2i32(2147483647 < uint64(aY+1073741824))
	f = aY
	goto r
s:
	if D != 0 {
		X = D
		goto x
	}
	at = 1
	E = base.I32_wrap_i64(f)<<(uint(at)%32) | at
	goto t
u:
	b4 = m.G1
	if b4 == 2 {
		goto ak
	}
	F = E
al:
	cb = m.G1
	cc = m.G1
	if cc == 2 {
		goto am
	}
	au = 0
an:
	if base.B2i32(cb == 0)|base.B2i32(au == 0) != 0 {
		goto ao
	}
	av = F
ap:
	cl = m.G1
	if cl == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = 1
	cw = m.G1
	if cw == az {
		v = E
		x = f
		w = az
		goto a
	}
	W = ay
	goto v
ak:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	F = ca
	goto al
ar:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + ax
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = F
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + ax
	ay = 0
	goto f
am:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	au = ci
	goto an
ao:
	m.StepsLeft = b - 1
	cj = Fn3077(m, F, 1924)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ar
	}
	av = cj
	goto ap
aq:
	aw = 1
	ay = av<<(uint(aw)%32) | aw
	goto f
w:
	m.StepsLeft = b
	return W
y:
	aA = 0
	cz = m.G1
	if cz == 2 {
		goto as
	}
	g = f
	aB = aA
	aZ = 0
at:
	cF = m.G1
	if cF == 2 {
		goto au
	}
	aC = aA
av:
	cM = m.G1
	if cM == 0 {
		goto aw
	}
	G = aB
	e = aZ
ax:
	cO = m.G1
	aE = 0
	if base.B2i32(cO == aE)|base.B2i32(aC == aE) != 0 {
		goto ay
	}
	d = G
az:
	cR = m.G1
	if cR == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c3 = m.G1
	if c3 == 1 {
		v = X
		x = f
		w = 2
		goto a
	}
	H = aa
	goto z
as:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 20
	cD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cD)))
	ef = *(*int64)(unsafe.Add(a, uint32(Y)))
	eg = *(*int64)(unsafe.Add(a, uint32(Y)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	g = ef
	aB = cE
	aZ = eg
	goto at
aB:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(Z)+12)) = e
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	aa = 0
	goto d
au:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aC = cL
	goto av
aw:
	if !(uint64(g+1073741824) <= 2147483647) {
		a0 = g >> 63
		cN = *(*int32)(unsafe.Add(a, _consts[39]))
		G = cN
		e = a0 ^ g - a0
		goto ax
	}
	aD = 1
	aa = base.I32_wrap_i64(g)<<(uint(aD)%32) | aD
	goto d
ay:
	aF = 1
	m.StepsLeft = b - 1
	cP = Fn1604(m, G, 2, aF)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == aF {
		goto aB
	}
	d = cP
	goto az
aA:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG&16384 != 0 {
		goto aC
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cS))) = e
	if 4294967296 <= uint64(e) {
		goto aD
	}
	aJ = base.B2i32(base.I32_wrap_i64(e) != 0)
aE:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aJ
aF:
	if g < 0 {
		goto aG
	}
aH:
	aa = d
	goto d
aC:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto aI
	}
	aH = 0
aJ:
	if 4294967296 <= uint64(e) {
		goto aK
	}
	aI = aH
aL:
	*(*int32)(unsafe.Add(a, uint32(d))) = aG&-16744449 | aI
	goto aF
aI:
	aH = 32768
	goto aJ
aK:
	aI = 65536
	goto aL
aD:
	aJ = 2
	goto aE
aG:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cT & -8193
	goto aH
A:
	c5 = m.G1
	if c5 == 2 {
		goto aM
	}
	I = H
aN:
	dc = m.G1
	dd = m.G1
	if dd == 2 {
		goto aO
	}
	aK = 0
aP:
	if base.B2i32(dc == 0)|base.B2i32(aK == 0) != 0 {
		goto aQ
	}
	aL = I
aR:
	dm = m.G1
	if dm == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dx = m.G1
	if dx == 1 {
		v = H
		x = f
		w = 3
		goto a
	}
	ab = aO
	goto B
aM:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	I = db
	goto aN
aT:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + aN
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = I
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + aN
	aO = 0
	goto g
aO:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	aK = dj
	goto aP
aQ:
	m.StepsLeft = b - 1
	dk = Fn3077(m, I, 1924)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aT
	}
	aL = dk
	goto aR
aS:
	aM = 1
	aO = aL<<(uint(aM)%32) | aM
	goto g
C:
	m.StepsLeft = b
	return ab
E:
	J = aP
	goto F
G:
	dB = m.G1
	if dB == 2 {
		goto aU
	}
	K = J
aV:
	dI = m.G1
	dJ = m.G1
	if dJ == 2 {
		goto aW
	}
	aQ = 0
aX:
	if base.B2i32(dI == 0)|base.B2i32(aQ == 0) != 0 {
		goto aY
	}
	aR = K
aZ:
	dS = m.G1
	if dS == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d3 = m.G1
	if d3 == 1 {
		v = J
		x = ad
		w = 4
		goto a
	}
	aV = aU
	goto H
aU:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	K = dH
	goto aV
a1:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + aT
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = K
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + aT
	aU = 0
	goto h
aW:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aQ = dP
	goto aX
aY:
	m.StepsLeft = b - 1
	dQ = Fn3077(m, K, 1924)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto a1
	}
	aR = dQ
	goto aZ
a0:
	aS = 1
	aU = aR<<(uint(aS)%32) | aS
	goto h
I:
	m.StepsLeft = b
	return aV
}
func Fn6667(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, E, F, G, H, I, h, J, K, L, N, b, d, w, x, O int32
	var P, Q, R, S, T, U, i, V, W, y, p, f, X, j, Y, z int32
	var A, B, q, Z, C, aa, ab, r, ac, e, g, ad, ae, s, af, ag int32
	var k, ah, ai, aj, D, l, ak, t, u, v, al, am, an, ao, ap, aq int32
	var n, ar, as, at int32
	o = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	b = l0
	d = l1
	w = o
	x = o
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	i = o
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	p = w
	f = x
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	j = p
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	q = j
m:
	Z = m.G1
	C = 0
	if base.B2i32(Z == C)|base.B2i32(i == C) != 0 {
		goto n
	}
	r = b
o:
	ac = m.G1
	if ac == 0 {
		l = r >> 1
		goto a
	}
	e = r
	g = q
b:
	ad = m.G1
	if ad == 0 {
		goto p
	}
q:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	k = g
s:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	D = k
u:
	l = D
a:
	ak = m.G1
	if ak == 0 {
		goto v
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
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = J
	d = N
	w = K
	x = L
	goto e
c:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = c
	return 0
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	i = U
	goto g
h:
	W = m.G0
	y = W - 16
	m.G0 = y
	p = base.B2i32(b&d&1 == 0)
	f = y
	goto i
j:
	if p != 0 {
		j = base.B2i32(b == 0)
		goto k
	}
	if b < d {
		l = -1
		goto a
	}
	l = base.B2i32(d < b)
	goto a
l:
	if j != 0 {
		e = b
		g = j
		goto b
	}
	z = b & 3
	if z != 0 {
		e = b
		g = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = base.B2i32(A&31 != 10)
	if A&31 != 10 {
		e = b
		g = B
		goto b
	}
	q = B
	goto m
n:
	m.StepsLeft = c - 1
	aa = Fn1653(m, b, d)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		t = b
		u = q
		v = 0
		goto c
	}
	r = aa
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	goto q
r:
	s = 1
	m.StepsLeft = c - 1
	af = Fn6978(m, e, 135, s, f)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == s {
		t = e
		u = g
		v = s
		goto c
	}
	k = af
	goto s
t:
	m.StepsLeft = c - 1
	ai = Fn1615(m, k, e, d)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		t = e
		u = k
		v = 2
		goto c
	}
	D = ai
	goto u
v:
	m.G0 = f + 16
	m.StepsLeft = c
	return l
}
func Fn6684(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, d, G, H, I int32
	var J, as, at, au, av, aw, ax, ay, i, az, aA, K, aB, aC, aD, j int32
	var c, k, l, aE, n, aF, L, g, aG, aH, aI, aJ, aK, o, aL, aM int32
	var aN, aO, p, N, O, P, aP, aQ, aR, aS, aT, aU, aV, Q, aW, aX int32
	var v, R, S, T, U, V, aY, q, aZ, W, r, X, s, a0, Y, a1 int32
	var Z, aa, ab, ac, ad, a2, w, x, a3, ae, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, t, bc, bd, be, bf, y, bg, bh, af, bi, z, bj, A, bk int32
	var bl, u, bm, bn, B, bo, ag, bp, bq, C, ah, br, bs, bt, D, E int32
	var F, bu, bv, bw, bx, by, bz, h, bA, bB, bC int32
	e = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	d = l0
	G = e
	H = e
	I = e
	J = e
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	i = e
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	j = G
	c = H
	k = I
	l = J
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	n = j
m:
	aF = m.G1
	L = 0
	if base.B2i32(aF == L)|base.B2i32(i == L) != 0 {
		goto n
	}
o:
	y = n
p:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	z = y
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	C = d
	ah = z
t:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	m.StepsLeft = b
	return
f:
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
	d = an
	G = ar
	H = ao
	I = ap
	J = aq
	goto g
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = F
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	m.StepsLeft = b
	return
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	i = ay
	goto i
j:
	aA = m.G0
	K = aA - 16
	m.G0 = K
	aB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, _consts[15]))
	j = aD
	c = K
	k = aB
	l = aC
	goto k
l:
	if j != 0 {
		y = j
		goto p
	}
	n = c + 12
	goto m
n:
	g = 0
	aG = m.G1
	if aG == 2 {
		goto x
	}
	p = n
	N = g
	O = g
	P = g
y:
	aP = m.G1
	if aP == 2 {
		goto z
	}
	Q = g
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	W = g
	r = N
	X = O
	s = P
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	x = X
E:
	a3 = m.G1
	ae = 0
	if base.B2i32(a3 == ae)|base.B2i32(Q == ae) != 0 {
		goto F
	}
b:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
c:
	bf = m.G1
	if bf == 1 {
		D = d
		E = n
		F = 0
		goto a
	}
	goto o
x:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aL
	N = aO
	O = aM
	P = aN
	goto y
H:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
	goto c
z:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	Q = aV
	goto A
B:
	aX = m.G0
	v = aX - 16
	m.G0 = v
	R = *(*int32)(unsafe.Add(a, _consts[23]))
	S = *(*int32)(unsafe.Add(a, _consts[15]))
	if S != 0 {
		q = S
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if V == U {
		q = U
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V+12)))
	q = aY
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(R+44)))
	W = base.B2i32(q != aZ)
	r = v
	X = q
	s = R
	goto C
D:
	if W == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
	if aa != 0 {
		w = aa
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if ad == ac {
		w = ac
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	w = a2
e:
	x = w
	goto E
I:
	Y = s + 48
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	goto b
F:
	m.StepsLeft = b - 1
	Fn7437(m, x, s, p)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto H
	}
	goto b
G:
	m.G0 = r + 16
	goto c
q:
	m.StepsLeft = b - 1
	bh = Fn6685(m, l, k)
	a = m.M
	b = m.StepsLeft
	af = 1
	bi = m.G1
	if bi == af {
		D = d
		E = y
		F = af
		goto a
	}
	z = bh
	goto r
s:
	A = z + 12
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if bk != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = l
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
		bq = *(*int32)(unsafe.Add(a, _consts[26]))
		C = bq
		ah = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	bl = *(*int32)(unsafe.Add(a, _consts[15]))
	if bl == 0 {
		goto J
	}
K:
	m.G0 = c + 16
	m.StepsLeft = b
	return
J:
	u = *(*int32)(unsafe.Add(a, _consts[23]))
	bm = *(*int32)(unsafe.Add(a, uint32(u+184)))
	bn = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if bm == bn {
	}
	B = u + 48
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = bo - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ag
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if bp == 0 {
		goto L
	}
M:
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(u+44))) = 0
	goto M
u:
	m.StepsLeft = b - 1
	Fn2345(m, C, 16879434, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		D = C
		E = ah
		F = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, j, q, r, s, c, t, u, v, w, x, y, z, g, A int32
	var B, Q, C, R, k, e, D, E, S, l, h int32
	var f, F, G, T, H, U, i, I, V, J, W, K, n, L, N, X int64
	var O, P, o int64
	p = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d <= p {
		goto b
	}
	j = d
c:
	q = j & 3
	r = l0 + 20
	f = base.I64_extend_i32_s(l1)
	F = base.I64_extend_i32_s(l2)
	if 4 <= d {
		goto d
	}
	z = r
	L = F
e:
	g = z
	A = q
	N = L
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	O = X*f + N
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(O)
	P = int64(uint64(O) >> 32)
	B = A - 1
	if B != 0 {
		g = g + 4
		A = B
		N = P
		goto f
	}
	o = P
g:
	if o == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d < Q {
		goto i
	}
	C = 4
	R = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	k = R + 1
	m.StepsLeft = b - 1
	e = Fn8209(m, int32(int64(C<<(uint(k)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto j
	}
	D = 8
	*(*int32)(unsafe.Add(a, uint32(e+D))) = int32(1) << (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(e+4))) = k
	E = e + 12
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = S<<2 + D
	if l == 0 {
		goto a
	}
	if l == 0 {
		goto a
	}
	base.MemoryCopy(m, E, l0+12, l)
a:
	m.StepsLeft = b - 1
	Fn8210(m, l0)
	a = m.M
	b = m.StepsLeft
	h = e
k:
	*(*uint32)(unsafe.Add(a, uint32(h+d<<2+20))) = uint32(o)
	*(*int32)(unsafe.Add(a, uint32(h+16))) = d + 1
	m.StepsLeft = b
	return h
b:
	j = p
	goto c
d:
	s = j & 2147483644
	c = r
	G = F
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	H = T*f + G
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(H)
	t = 4
	u = c + t
	U = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	i = 32
	I = U*f + int64(uint64(H)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(I)
	v = c + 8
	V = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	J = V*f + int64(uint64(I)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(J)
	w = c + 12
	W = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	K = W*f + int64(uint64(J)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(K)
	n = int64(uint64(K) >> (uint(i) % 64))
	x = c + 16
	y = s - t
	if y != 0 {
		s = y
		c = x
		G = n
		goto l
	}
	if q == 0 {
		o = n
		goto g
	}
	z = x
	L = n
	goto e
h:
	m.StepsLeft = b
	return l0
i:
	h = l0
	goto k
j:
	m.StepsLeft = b - 1
	Fn8210(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn6796(m *base.Module, l0 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
	if aa != 0 {
		n = aa
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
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
	ai = *(*int32)(unsafe.Add(a, _consts[15]))
	if ai != 0 {
		z = ai
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn7437(m, A, p, l)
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
	ao = *(*int32)(unsafe.Add(a, _consts[80]))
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
	bP = *(*int32)(unsafe.Add(a, _consts[15]))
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
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bW = *(*int32)(unsafe.Add(a, _consts[15]))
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
	u = *(*int32)(unsafe.Add(a, _consts[23]))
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
	ci = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	cj = Fn6300(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	P = ci
	Q = O
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2345(m, P, 16812034, Q)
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
func Fn6844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, _consts[64]))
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
	aU = Fn5805(m, B, n)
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
	aY = Fn2811(m, p, y, D, C, E, 36)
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
	Fn6846(m, d, 3980, q, 0)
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
func Fn6998(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, al, f, y, z int32
	var A, B, C, am, an, ao, ap, aq, ar, as, o, at, p, D, E, F int32
	var G, au, H, I, J, av, aw, ax, q, K, j, c, k, g, r, ay int32
	var L, s, az, N, O, aA, aB, aC, aD, aE, aF, aG, P, aH, aI, aJ int32
	var aK, aL, aM, aN, Q, aO, aP, i, R, aQ, l, aR, aS, S, aT, t int32
	var u, v, aU, T, aV, aW, aX, aY, aZ, a0, a1, U, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, n, w, x, bb, bc, V, bd, W, be, X, Y int32
	var Z, aa, bf, bg, bh, bi, bj, bk, h, bl, bm, bn int32
	d = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	f = l0
	y = d
	z = d
	A = d
	B = d
	C = d
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	o = d
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	j = y
	c = z
	k = A
	g = B
	r = C
j:
	ay = m.G1
	if j != 0 {
		goto k
	}
	L = 1
l:
	s = 0
	az = m.G1
	if base.B2i32(az == s)|base.B2i32(o == s) != 0 {
		goto m
	}
	N = s
n:
	if N != 0 {
		goto o
	}
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	n = f
	w = j
	x = c
r:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	W = n
t:
	be = m.G1
	if be == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ag
	y = al
	z = ah
	A = ai
	B = aj
	C = ak
	goto f
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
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
	o = as
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	D = 12
	E = *(*int32)(unsafe.Add(a, uint32(p+D)))
	F = 16
	G = E + F
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = *(*int32)(unsafe.Add(a, uint32(p+28)))
	J = *(*int32)(unsafe.Add(a, uint32(I+F)))
	av = *(*int32)(unsafe.Add(a, uint32(J+44)))
	aw = *(*int32)(unsafe.Add(a, uint32(I+D)))
	if av == aw {
		goto w
	}
	q = H
x:
	K = *(*int32)(unsafe.Add(a, uint32(E+20)))
	j = base.B2i32(q == K)
	c = K
	k = p
	g = q
	r = au
	goto j
w:
	ax = *(*int32)(unsafe.Add(a, uint32(J+48)))
	q = ax
	goto x
k:
	L = ay
	goto l
m:
	N = L
	goto n
o:
	O = 0
	aA = m.G1
	if aA == 2 {
		goto y
	}
	P = O
z:
	aH = m.G1
	if aH == 2 {
		goto A
	}
	Q = O
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	v = P
D:
	aU = m.G1
	T = 0
	if base.B2i32(aU == T)|base.B2i32(Q == T) != 0 {
		goto E
	}
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
b:
	a7 = m.G1
	if a7 == 1 {
		X = f
		Y = j
		Z = c
		aa = 0
		goto a
	}
	goto p
y:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	P = aG
	goto z
H:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + U
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = v
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + U
	goto b
A:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Q = aN
	goto B
C:
	aP = m.G0
	i = aP - 16
	m.G0 = i
	if !(uint32(c) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
		*(*int32)(unsafe.Add(a, uint32(i))) = c
		v = i
		goto D
	}
	if uint32(g) <= uint32(c) {
		goto c
	}
	R = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[15]))
	if aQ != 0 {
		u = R
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	aR = *(*int32)(unsafe.Add(a, uint32(l+184)))
	aS = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if aR == aS {
	}
	S = l + 48
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	t = aT - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = t
	if t != 0 {
		u = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l+44))) = 0
c:
	m.G0 = i + 16
	goto b
d:
	if uint32(c) < uint32(u) {
		R = u
		goto I
	}
	goto c
E:
	m.StepsLeft = b - 1
	Fn2365(m, 16783594, v)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto H
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+76)))
	ba = *(*int32)(unsafe.Add(a, uint32(f+4)))
	n = ba
	w = a9
	x = f + 8
	goto r
s:
	m.StepsLeft = b - 1
	bc = Fn7211(m, k, r, n, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bd = m.G1
	if bd == V {
		X = n
		Y = w
		Z = x
		aa = V
		goto a
	}
	W = bc
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	goto v
}
func Fn7035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	y = base.B2i32(f == 399)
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
	Fn7036(m, e, j, A, i, k)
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
	Fn7036(m, e, j, 8, q, k)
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
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	r = ah
	goto u
v:
	m.StepsLeft = b - 1
	Fn2345(m, r, 16919509, c)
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
func Fn7077(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, U, V, y, W, n, o, z, A, p, B, C int32
	var q, D, r, s, X, Y, t, Z, E, e, i, F, u, aa, v, G int32
	var ab, j, ac, w, k, ad, H, ae, I, af, x, ag, J, f, g, ah int32
	var K, ai, aj, l, ak, L, al, am, c, h, an, d, ao, N, O, ap int32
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
	e = 1
	i = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if i == 0 {
		d = e
		goto b
	}
	if i&3 != 0 {
		d = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F&31 != 26 {
		d = e
		goto b
	}
	switch int32(uint32(F)>>12)&31 - 1 {
	case 0:
		goto c
	case 1:
		goto s
	default:
		d = e
	}
b:
	m.StepsLeft = b
	return d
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
	d = an & 7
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
		d = e
		goto b
	}
	if u&3 != 0 {
		d = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa&127007 != 4122 {
		d = e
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
	Fn2365(m, 16864058, O)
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
func Fn7078(m *base.Module, l0 int32) int32 {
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
	Fn2365(m, 16864058, O)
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
func Fn7097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ao = Fn7108(m, q, n, j)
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
	Fn6954(m, p, y, 3)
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
func Fn7157(m *base.Module, l0 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[15]))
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
	i = Fn8212(m, J, h<<2)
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
	Fn2365(m, 16778590, u)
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
func Fn7182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, H, I, J, K, L, c, N, O, P, Q, R, S, d, g, q int32
	var r, s, t, T, U, V, W, X, Y, Z, o, aa, u, v, p, w int32
	var i, x, h, ab, ac, ad, j, ae, af, ag, k, ah, ai, l, aj, y int32
	var z, ak, al, A, am, B, C, an, D, ao, ap, aq, E, n, ar, as int32
	var F, G, at, au, av, aw, ax, ay, e, az, aA, aB int32
	_ = ak
	f = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	d = l0
	g = l1
	q = f
	r = f
	s = f
	t = f
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	o = f
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	p = q
	w = s
	i = t
h:
	x = r
	h = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = m.G1
	if ab == 0 {
		goto j
	}
	j = x
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	k = j
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	l = k
o:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(o == y) != 0 {
		goto p
	}
q:
	A = l
r:
	am = m.G1
	if am == 0 {
		goto s
	}
	C = A
t:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	E = h
x:
	n = E
y:
	ar = m.G1
	if ar == 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 24
	L = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = N
	g = O
	q = S
	r = P
	s = Q
	t = R
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = G
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 24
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
	u = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == g {
		goto a
	}
	p = d + 20
	w = v
	i = u
	goto h
j:
	ac = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = base.B2i32(ad&2147418113 == 1431633921)
	goto k
l:
	if j != 0 {
		C = j
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	k = base.B2i32(af&(ag^-1) == 0)
	goto m
n:
	if k != 0 {
		A = k
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+28)))
	l = ai
	goto o
p:
	z = 0
	m.StepsLeft = b - 1
	ak = Fn6366(m, l, z)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		F = l
		G = z
		goto b
	}
	goto q
s:
	B = h + 28
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	n = B
	goto y
u:
	m.StepsLeft = b - 1
	Fn7139(m)
	a = m.M
	b = m.StepsLeft
	D = 1
	ao = m.G1
	if ao == D {
		F = C
		G = D
		goto b
	}
	goto v
w:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	E = aq
	goto x
z:
	as = base.B2i32(g != n)
	if g != n {
		x = as
		h = n
		goto i
	}
	goto a
	goto a
}
func Fn7191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, D, E, F, G, H, c, I, J, K, L, N, O, P, Q, f int32
	var e, g, h, i, j, p, s, R, S, T, U, V, W, X, q, Y int32
	var Z, k, t, aa, ab, ac, u, ad, l, v, w, ae, x, y, af, ag int32
	var r, ah, n, ai, aj, z, ak, A, al, B, C, am, an, ao, ap, aq int32
	var ar, d, as, at, au int32
	o = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	f = l0
	e = l1
	g = l2
	h = l3
	i = l4
	j = l5
	p = l6
	s = o
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	q = o
f:
	Y = m.G1
	Z = m.G1
	if Z != 0 {
		goto g
	}
	k = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t != 3 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	k = ac
	goto h
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 32
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = I
	e = J
	g = K
	h = L
	i = N
	j = O
	p = P
	s = Q
	goto d
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = C
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 32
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
	q = X
	goto f
g:
	l = s
	v = o
j:
	if v != 0 {
		goto k
	}
	w = 1
l:
	if w != 0 {
		goto m
	}
	n = f
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
	A = n
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	l = u
	v = base.B2i32(ad&1 == 0)
	goto j
r:
	u = 10
	goto b
i:
	if t == 2 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k+4)))
	u = aa
	goto b
k:
	w = Y
	goto l
m:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(q == x) != 0 {
		goto s
	}
	r = f
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	n = r
	goto n
s:
	y = 0
	m.StepsLeft = b - 1
	af = Fn7192(m, f, e, l, g, h, i, j, y)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		B = f
		C = y
		goto a
	}
	r = af
	goto t
u:
	m.StepsLeft = b
	return r
o:
	m.StepsLeft = b - 1
	aj = Fn7193(m, n, e, l, g, h, i, j, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ak = m.G1
	if ak == z {
		B = n
		C = z
		goto a
	}
	A = aj
	goto p
q:
	m.StepsLeft = b
	return A
}
func Fn7237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = Fn6285(m, e)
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
	ah = Fn6285(m, k)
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
	Fn7080(m, j, i, s, 0)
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
func Fn7239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, F, G, H, I, c, J, K, L, N, O, P, Q, i, j int32
	var k, u, v, w, x, R, S, T, U, V, W, X, g, Y, Z, l int32
	var y, n, o, z, aa, A, p, q, h, r, ab, B, ac, ad, f, ae int32
	var C, af, ag, ah, ai, D, s, t, aj, ak, al, am, an, ao, d, ap int32
	var aq, ar int32
	e = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	i = l0
	j = l1
	k = l2
	u = e
	v = e
	w = e
	x = e
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	g = e
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	p = u
	q = v
	h = w
	r = x
g:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(g == B) != 0 {
		goto h
	}
	f = p
i:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
k:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(g == 2) != 0 {
		goto l
	}
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 28
	I = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = J
	j = Q
	k = K
	u = L
	v = N
	w = O
	x = P
	goto c
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 28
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
	g = X
	goto e
f:
	Z = m.G0
	l = Z - 16
	m.G0 = l
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	n = y + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 28
	z = o + 32
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	p = A
	q = l
	h = n
	r = aa
	goto g
h:
	m.StepsLeft = b - 1
	ac = Fn6285(m, k)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		s = p
		t = 0
		goto a
	}
	f = ac
	goto i
j:
	m.StepsLeft = b - 1
	Fn7079(m, j, f)
	a = m.M
	b = m.StepsLeft
	C = 1
	af = m.G1
	if af == C {
		s = f
		t = C
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn7016(m, i, f)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		s = f
		t = 2
		goto a
	}
	goto m
n:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(D+4))) = r
	*(*int32)(unsafe.Add(a, uint32(h))) = D - 28
	m.G0 = q + 16
	m.StepsLeft = b
	return 2
}
func Fn7337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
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
	C = *(*int32)(unsafe.Add(a, _consts[5]))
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
	at = *(*int32)(unsafe.Add(a, _consts[81]))
	j = at
	t = G
	goto j
k:
	I = 0
	m.StepsLeft = c - 1
	Fn2345(m, j, 16811110, I)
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
func Fn7396(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, S, T, U, V, W, p, X, Y, Z, e, y, z, aa, ab, ac int32
	var ad, ae, af, ag, q, ah, ai, aj, j, r, ak, k, al, am, an, c int32
	var d, f, A, ao, ap, aq, B, g, C, ar, l, as, D, at, au, av int32
	var aw, ax, E, ay, az, n, s, aA, t, aB, aC, aD, aE, aF, aG, aH int32
	var aI, F, aJ, aK, G, aL, aM, aN, aO, aP, aQ, aR, H, aS, aT, aU int32
	var I, aV, u, aW, J, v, aX, aY, K, aZ, L, h, a0, a1, N, w int32
	var a2, a3, O, o, a4, P, Q, R, a5, a6, a7, a8, a9, ba, x, bb int32
	var bc, bd int32
	i = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	e = l0
	y = i
	z = i
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	q = i
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	j = y
	r = z
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	c = e
	d = j
	f = r
	A = i
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	g = d
	C = A
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	l = c
p:
	as = m.G1
	D = 0
	if base.B2i32(as == D)|base.B2i32(q == D) != 0 {
		goto q
	}
	u = g
r:
	aW = m.G1
	if aW == 0 {
		h = u
		goto b
	}
	J = l
	v = u
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	L = v
u:
	h = L
b:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	N = h
w:
	w = N
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	O = w
z:
	o = O
a:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	e = X
	y = Y
	z = Z
	goto f
c:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = R
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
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
	ai = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	j = 0
	r = aj & 128
	goto j
k:
	if r != 0 {
		o = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+8)))
	al = base.B2i32(k == 0)
	if k == 0 {
		o = j
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(k+4)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	c = an
	d = am
	f = k
	A = al
	goto l
m:
	if c != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		g = B
		C = base.B2i32(B == c)
		goto n
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if ap&31 == 0 {
		w = d
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+36)))
	h = aq
	goto b
o:
	if C != 0 {
		J = c
		v = g
		goto s
	}
	l = (c - g) >> 2
	goto p
q:
	at = m.G1
	if at == 2 {
		goto B
	}
	n = f
	s = l
C:
	aA = m.G1
	if aA != 0 {
		goto D
	}
	t = s - 1
E:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto F
	}
	F = 0
G:
	if base.B2i32(aB == 0)|base.B2i32(F == 0) != 0 {
		goto H
	}
	G = n
I:
	aL = m.G1
	if aL == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = m.G1
	if aV == 1 {
		P = l
		Q = g
		R = 0
		goto c
	}
	u = I
	goto r
K:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	I = 0
	goto d
B:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	az = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = ay
	s = az
	goto C
D:
	t = s
	goto E
F:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	F = aI
	goto G
H:
	m.StepsLeft = b - 1
	aJ = Fn4027(m, n, t)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto K
	}
	G = aJ
	goto I
J:
	I = G
	goto d
t:
	m.StepsLeft = b - 1
	aY = Fn4027(m, f, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	aZ = m.G1
	if aZ == K {
		P = J
		Q = v
		R = K
		goto c
	}
	L = aY
	goto u
v:
	if h != 0 {
		o = h
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	N = a1
	goto w
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(w+36)))
	O = a3
	goto z
A:
	m.StepsLeft = b
	return o
}
func Fn7422(m *base.Module, l0 int32) int32 {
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
	if u == 18013944 {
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
	Fn2371(m, f, 18013944)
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
	ah = Fn7406(m, k)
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
	ak = Fn6014(m, l)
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
	Fn2372(m, i, 16825521)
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
func Fn7431(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, S, T, U, V, W, f, X, Y, Z, aa, ab, c, E, v, F int32
	var w, ac, ad, ae, af, ag, ah, ai, g, aj, G, l, x, ak, H, d int32
	var y, h, I, al, am, n, an, J, ao, ap, K, i, j, aq, L, ar int32
	var N, as, at, O, z, P, Q, A, B, R, C, au, av, o, aw, ax int32
	var ay, az, D, aA, aB, p, q, r, s, t, u, aC, aD, aE, aF, aG int32
	var aH, k, aI, aJ, aK int32
	e = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	E = e
	v = e
	F = e
	w = e
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	g = e
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	l = E
	x = F
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	H = l
j:
	d = H
	y = v
	h = x
	I = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = m.G1
	if al == 0 {
		goto l
	}
	n = I
m:
	an = m.G1
	J = 0
	if base.B2i32(an == J)|base.B2i32(g == J) != 0 {
		goto n
	}
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	i = y
	j = n
q:
	aq = m.G1
	L = 0
	if i&base.B2i32(aq == L) == L {
		goto r
	}
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	P = d
	Q = h
u:
	A = P
	B = i
	R = Q
	C = j
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	o = R
x:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	D = c
B:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
b:
	m.StepsLeft = b
	return
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = X
	E = Y
	v = ab
	F = Z
	w = aa
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = u
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
	m.StepsLeft = b
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.B2i32(G == 0)
	x = G
	goto h
i:
	if l != 0 {
		A = l
		B = v
		R = x
		C = w
		goto v
	}
	H = c + 16
	goto j
l:
	am = *(*int32)(unsafe.Add(a, uint32(d-4)))
	n = am
	goto m
n:
	m.StepsLeft = b - 1
	Fn2866(m, n)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = c
		q = d
		r = y
		s = h
		t = n
		u = 0
		goto a
	}
	goto o
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	i = base.B2i32(K == 0)
	j = K
	goto q
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	goto s
D:
	m.StepsLeft = b - 1
	Fn2863(m, j)
	a = m.M
	b = m.StepsLeft
	N = 1
	as = m.G1
	if as == N {
		p = c
		q = d
		r = i
		s = h
		t = j
		u = N
		goto a
	}
	goto E
t:
	O = d + 12
	z = h - 1
	if z != 0 {
		d = O
		y = i
		h = z
		I = j
		goto k
	}
	P = O
	Q = z
	goto u
w:
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	o = av
	goto x
y:
	m.StepsLeft = b - 1
	Fn2863(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = c
		q = A
		r = B
		s = o
		t = C
		u = 2
		goto a
	}
	goto z
A:
	az = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = az
	goto B
C:
	m.StepsLeft = b - 1
	Fn2863(m, D)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		p = D
		q = A
		r = B
		s = o
		t = C
		u = 3
		goto a
	}
	goto b
	goto b
}
func Fn7447(m *base.Module, l0 int32) {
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
	Fn2967(m, c)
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
	Fn2967(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn7448(m, s, j, q, r)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto l
	}
	goto a
	goto a
}
func Fn7507(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, W, X, Y, Z, r, aa, ab, ac, c, f, B, ad, ae, af int32
	var ag, ah, ai, aj, k, ak, d, al, am, C, D, E, g, h, an, s int32
	var F, ao, G, ap, aq, ar, H, as, I, at, t, J, l, au, K, av int32
	var aw, ax, ay, az, L, aA, aB, n, N, aC, aD, aE, aF, aG, aH, aI int32
	var O, aJ, aK, o, aL, P, u, aM, aN, e, aO, Q, aP, R, aQ, aR int32
	var aS, aT, aU, aV, S, aW, aX, aY, T, U, aZ, v, a0, i, p, q int32
	var a1, a2, a3, w, x, y, z, a4, a5, a6, a7, a8, a9, A, ba, bb int32
	var bc int32
	j = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	f = j
	B = j
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	k = j
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = j
	g = f
	h = d
k:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(k == G) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	l = c
s:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	v = l
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	i = v
	p = g
	q = h
a:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aa
	f = ac
	B = ab
	goto e
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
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
	k = aj
	goto g
h:
	d = B
	goto i
j:
	if d != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	if c&3 != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		i = c
		p = f
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	g = C
	h = D
	goto k
l:
	s = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18014580 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if F != 0 {
		s = F
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, h, 18014580)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		w = c
		x = g
		y = h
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
	if g&1 != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	I = as
B:
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	t = *(*int32)(unsafe.Add(a, uint32(at+12)))
	if uint32(t) <= 1073741823 {
		goto C
	}
	l = t
	goto s
A:
	I = H
	goto B
C:
	J = 1
	m.StepsLeft = b
	return t<<(uint(J)%32) | J
t:
	K = 0
	av = m.G1
	if av == 2 {
		goto D
	}
	n = l
	N = K
E:
	aC = m.G1
	if aC == 2 {
		goto F
	}
	O = K
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
	o = N
I:
	aL = m.G1
	P = 0
	if base.B2i32(aL == P)|base.B2i32(O == P) != 0 {
		goto J
	}
	e = o
K:
	aO = m.G1
	if aO == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	aZ = m.G1
	if aZ == U {
		w = l
		x = g
		y = h
		z = U
		goto b
	}
	v = T
	goto u
D:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = aA
	N = aB
	goto E
M:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 8
	T = 0
	goto c
F:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	O = aI
	goto G
H:
	aK = *(*int32)(unsafe.Add(a, _consts[39]))
	o = aK
	goto I
J:
	u = 1
	m.StepsLeft = b - 1
	aM = Fn1604(m, o, u, u)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == u {
		goto M
	}
	e = aM
	goto K
L:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = n
	R = 1
O:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = R
	T = e
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q&-16744449 | 32768
	R = n
	goto O
v:
	m.StepsLeft = b
	return v
w:
	m.StepsLeft = b - 1
	Fn2372(m, i, 16823213)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		w = i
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
func Fn7612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Y = Fn7533(m, h, 32, 4)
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
func Fn7682(m *base.Module, l0 int32) int32 {
	return l0 + 356
}
func Fn7731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, an, ao, ap, aq, ar, l, as, at, au, d, g, c, av, aw, ax int32
	var ay, az, aA, aB, P, aC, n, Q, o, p, q, h, R, r, S, T int32
	var s, U, t, u, v, w, i, V, x, W, X, y, Y, z, A, B int32
	var j, Z, C, aa, ab, D, ac, E, F, G, k, ad, H, ae, af, I int32
	var ag, e, ah, J, f, ai, aD, aj, aE, K, ak, aF, al, L, aG, am int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, N, aQ, aR, aS int32
	O = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	d = l0
	g = l1
	c = l2
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	P = O
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	J = g
	f = c
	ai = O
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	K = J
	ak = ai
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	L = K
o:
	aG = m.G1
	am = 0
	if base.B2i32(aG == am)|base.B2i32(P == am) != 0 {
		goto p
	}
b:
	aI = m.G1
	if aI == 0 {
		goto q
	}
c:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = as
	g = at
	c = au
	goto g
s:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	m.StepsLeft = b
	return 0
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	P = aB
	goto i
j:
	n = c - g
	if 6 <= uint32(n) {
		goto t
	}
	if n == 5 {
		goto d
	}
	e = c
a:
	m.StepsLeft = b - 1
	ah = Fn7592(m, g, e)
	a = m.M
	b = m.StepsLeft
	J = base.B2i32(ah == 0)
	f = ah
	ai = e
	goto k
d:
	t = c - 4
	u = t
	v = 16800853
	w = 3
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((i-65)&255) < 26 {
		goto v
	}
	V = i
w:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if uint32((x-65)&255) < 26 {
		goto x
	}
	W = x
y:
	X = V - W
	if X != 0 {
		Y = X
		goto z
	}
	if i == 0 {
		goto A
	}
	y = 1
	if w != 0 {
		u = u + y
		v = v + y
		w = w - y
		goto u
	}
A:
	Y = 0
z:
	if Y == 0 {
		goto e
	}
	z = t
	A = 16886110
	B = 3
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32((j-65)&255) < 26 {
		goto C
	}
	Z = j
D:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32((C-65)&255) < 26 {
		goto E
	}
	aa = C
F:
	ab = Z - aa
	if ab != 0 {
		ac = ab
		goto G
	}
	if j == 0 {
		goto H
	}
	D = 1
	if B != 0 {
		z = z + D
		A = A + D
		B = B - D
		goto B
	}
H:
	ac = 0
G:
	if ac == 0 {
		goto e
	}
	e = c
	goto a
t:
	Q = c - 5
	o = Q
	p = 16781591
	q = 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((h-65)&255) < 26 {
		goto J
	}
	R = h
K:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((r-65)&255) < 26 {
		goto L
	}
	S = r
M:
	T = R - S
	if T != 0 {
		U = T
		goto N
	}
	if h == 0 {
		goto O
	}
	s = 1
	if q != 0 {
		o = o + s
		p = p + s
		q = q - s
		goto I
	}
O:
	U = 0
N:
	if U == 0 {
		e = Q
		goto a
	}
	goto d
J:
	R = h | 32
	goto K
L:
	S = r | 32
	goto M
e:
	if n == 8 {
		goto P
	}
Q:
	e = t
	goto a
v:
	V = i | 32
	goto w
x:
	W = x | 32
	goto y
C:
	Z = j | 32
	goto D
E:
	aa = C | 32
	goto F
P:
	E = g
	F = 16886106
	G = 7
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32((k-65)&255) < 26 {
		goto S
	}
	ad = k
T:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((H-65)&255) < 26 {
		goto U
	}
	ae = H
V:
	af = ad - ae
	if af != 0 {
		ag = af
		goto W
	}
	if k == 0 {
		goto X
	}
	I = 1
	if G != 0 {
		E = E + I
		F = F + I
		G = G - I
		goto R
	}
X:
	ag = 0
W:
	if ag == 0 {
		e = c
		goto a
	}
	goto Q
S:
	ad = k | 32
	goto T
U:
	ae = H | 32
	goto V
l:
	if J != 0 {
		goto c
	}
	aj = d + 336
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	K = aj
	ak = base.B2i32(aE == f)
	goto m
n:
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	al = *(*int32)(unsafe.Add(a, uint32(d+340)))
	if al == 0 {
		goto b
	}
	L = al
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto s
	}
	goto b
q:
	*(*uint8)(unsafe.Add(a, uint32(d+486))) = uint8(base.B2i32(f != 18021520))
	goto c
r:
	m.StepsLeft = b
	return base.B2i32(f != 0)
}
func Fn7762(m *base.Module, l0 int32, l1 int32) {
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
	Z = Fn7533(m, o, 36, 4)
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
func Fn7764(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn7582(m, D, E, x, y, 187, d)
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
	Fn7549(m, l, u)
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
	Fn7545(m, l, I)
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
func Fn7999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, q, r, R, g, s, S, h, t, T, U, i, u, V, v int32
	var d, w, x, j, y, z, A, B, C, k, l, W, D, E, F, G int32
	var H, n, e, I, J, X, f, Y, K, Z, L, aa, N, O, P, Q int32
	var o int32
	p = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	if q < p {
		goto a
	}
	if l0+1 == l1 {
		i = p
		goto b
	}
	r = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r))))
	g = int32(*(*int8)(unsafe.Add(a, uint32(R|q<<8)+uint32(_consts[82]))))
	if g < 0 {
		goto e
	}
	if l0+2 == l1 {
		i = r
		goto b
	}
	s = 2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s))))
	h = int32(*(*int8)(unsafe.Add(a, uint32(S|g<<8)+uint32(_consts[82]))))
	if h < 0 {
		goto f
	}
	t = l0 + 3
	if t == l1 {
		i = s
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T|h<<8)+uint32(_consts[82]))))
	if U != 255 {
		goto a
	}
	d = 4
c:
	w = -1
	x = int32(int64(w<<(uint(7-d)%32))^int64(w)) & c
	j = d - 1
	y = j & 3
	if y != 0 {
		goto g
	}
	G = l0
	H = j
	n = x
h:
	if uint32(d-2) < 3 {
		o = n
		goto d
	}
	e = G + 4
	I = H
	J = n
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = 63
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e-2))))
	K = 12
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e-3))))
	L = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	N = X&f | ((Y&f|(J<<(uint(K)%32)|Z&f<<(uint(L)%32)))<<(uint(K)%32) | aa&f<<(uint(L)%32))
	O = 4
	P = I - O
	if P != 0 {
		e = e + O
		I = P
		J = N
		goto i
	}
	o = N
d:
	m.StepsLeft = b
	return o
a:
	if uint32(c) < 254 {
		o = c
		goto d
	}
	if c == 254 {
		goto j
	}
	Q = -1
k:
	m.StepsLeft = b
	return Q
b:
	u = 2
	V = *(*int32)(unsafe.Add(a, uint32(c<<(uint(u)%32))+uint32(_consts[83])))
	v = i - V
	if v < u {
		goto a
	}
	d = v
	goto c
e:
	if g != -1 {
		goto a
	}
	d = 2
	goto c
f:
	if h == -1 {
		d = 3
		goto c
	}
	goto a
g:
	z = l0
	A = j
	B = x
	C = y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 1
	l = z + k
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	D = W&63 | B<<6
	E = A - k
	F = C - k
	if F != 0 {
		z = l
		A = E
		B = D
		C = F
		goto l
	}
	G = l
	H = E
	n = D
	goto h
j:
	Q = -2
	goto k
}
func Fn8088(m *base.Module, l0 int32) int32 {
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
	aD = Fn8078(m, c, e, 18818324, 18818328, Q)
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
	aH = *(*int32)(unsafe.Add(a, _consts[84]))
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
	s = 18818324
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
	a4 = Fn8078(m, q, r, s, v, V)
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
	a8 = Fn8096(m, q, r, s)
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
		bn = *(*int32)(unsafe.Add(a, _consts[85]))
		x = bn
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 44
	ai = F
	goto z
x:
	m.StepsLeft = b - 1
	bp = Fn8072(m, w, x)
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
func Fn8089(m *base.Module, l0 int32) int32 {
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
	aD = Fn8078(m, c, e, 18818324, 18818328, Q)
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
	aH = *(*int32)(unsafe.Add(a, _consts[84]))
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
	s = 18818324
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
	a4 = Fn8078(m, q, r, s, v, V)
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
	a8 = Fn8096(m, q, r, s)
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
		bn = *(*int32)(unsafe.Add(a, _consts[85]))
		x = bn
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 44
	ai = F
	goto z
x:
	m.StepsLeft = b - 1
	bp = Fn8073(m, w, x)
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
func Fn8090(m *base.Module, l0 int32, l1 int32) int32 {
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
	aD = Fn8078(m, c, e, 18818324, 18818328, Q)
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
	aH = *(*int32)(unsafe.Add(a, _consts[84]))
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
	r = 18818324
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
	a4 = Fn8078(m, p, q, r, u, V)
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
	a8 = Fn8096(m, p, q, r)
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
		bn = *(*int32)(unsafe.Add(a, _consts[85]))
		w = bn
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 44
	ai = F
	goto z
x:
	m.StepsLeft = b - 1
	bp = Fn8069(m, v, w)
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
func Fn8113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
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
