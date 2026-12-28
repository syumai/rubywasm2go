package p107

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p97"
	"math"
	"unsafe"
)

func Fn45(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, x, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, cd, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, y, z, aC, aD, t int64
	var ce, b, h, d, n, o, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, i, s, aX, aY, j, e, p int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, cf, cg, ch, k, f, q, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, ci, cj, ck, l, g, r int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, cl, cm, cn, co, cp, u, A, B, bR, bS, v, C, bT, bU int32
	var bV, bW, bX, D, bY, bZ, b0, b1, cq, E, F, cr, G, b2, w, H int32
	var b3, b4, b5, b6, b7, I, b8, b9, ca, cb, cs, J, K, ct, L, cc int32
	N = 0
	ce = m.G0
	b = ce - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + l1
	if 0 < l1 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	v = 11
	m.StepsLeft = c - 1
	Fn41(m, b, 122)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn41(m, b, base.I64_extend_i32_u(v))
	a = m.M
	c = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != 0 {
		goto n
	}
	b0 = 128
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b0
	m.StepsLeft = c - 1
	b1 = Fn8209(m, b0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = b1
	F = cq
h:
	base.MemoryCopy(m, E+F, int32(16862244), v)
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr + v
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b2 == 0 {
		goto o
	}
	t = base.I64_extend_i32_u(b2) | base.I64_extend_i32_u(G)<<32
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return t
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	w = 12
	m.StepsLeft = c - 1
	Fn41(m, b, 122)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn41(m, b, base.I64_extend_i32_u(w))
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 0 {
		goto q
	}
	ca = 128
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	m.StepsLeft = c - 1
	cb = Fn8209(m, ca)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = cb
	K = cs
i:
	base.MemoryCopy(m, J+K, int32(16857866), w)
	ct = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct + w
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cc == 0 {
		goto r
	}
	t = base.I64_extend_i32_u(cc) | base.I64_extend_i32_u(L)<<32
	goto f
l:
	x = N
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = b + 16
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(n) <= uint32(d) {
		i = 0
		goto d
	}
	o = 1
	aE = d + o
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	aF = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	O = base.I64_extend_i32_u(aF & 127)
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	if 0 <= aF {
		i = o
		goto d
	}
	if uint32(n) <= uint32(aE) {
		goto t
	}
	aG = d + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	P = base.I64_extend_i32_u(aH&127)<<7 | O
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	if 0 <= aH {
		i = o
		goto d
	}
	if uint32(n) <= uint32(aG) {
		goto u
	}
	aI = d + 3
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	Q = base.I64_extend_i32_u(aJ&127)<<14 | P
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	if 0 <= aJ {
		i = o
		goto d
	}
	if uint32(n) <= uint32(aI) {
		goto v
	}
	aK = d + 4
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	aL = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	R = base.I64_extend_i32_u(aL&127)<<21 | Q
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	if 0 <= aL {
		i = o
		goto d
	}
	if uint32(n) <= uint32(aK) {
		goto w
	}
	aM = d + 5
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	S = base.I64_extend_i32_u(aN&127)<<28 | R
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	if 0 <= aN {
		i = o
		goto d
	}
	if uint32(n) <= uint32(aM) {
		goto x
	}
	aO = d + 6
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	T = base.I64_extend_i32_u(aP&127)<<35 | S
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	if 0 <= aP {
		i = o
		goto d
	}
	if uint32(n) <= uint32(aO) {
		goto y
	}
	aQ = d + 7
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	aR = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	U = base.I64_extend_i32_u(aR&127)<<42 | T
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	if 0 <= aR {
		i = o
		goto d
	}
	if uint32(n) <= uint32(aQ) {
		goto z
	}
	aS = d + 8
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	aT = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	V = base.I64_extend_i32_u(aT&127)<<49 | U
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	if 0 <= aT {
		i = o
		goto d
	}
	if uint32(n) <= uint32(aS) {
		goto A
	}
	aU = d + 9
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	aV = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	W = base.I64_extend_i32_u(aV&127)<<56 | V
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	if 0 <= aV {
		i = o
		goto d
	}
	if uint32(n) <= uint32(aU) {
		i = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d + 10
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+9)))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aW)<<63 | W
	i = base.B2i32(0 <= aW)
d:
	s = i
e:
	if s == 0 {
		z = x
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)))
	aX = base.I32_wrap_i64(X) & 7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	aY = base.I32_wrap_i64(int64(uint64(X) >> 3))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	if aY == 1 {
		goto B
	}
	switch aX {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	case 5:
		goto F
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = cp
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	A = u
G:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(A) <= uint32(B) {
		bR = A
		bS = B
		y = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	z = x
j:
	if z != 0 {
		goto p
	}
	goto m
t:
	s = 0
	goto e
u:
	s = 0
	goto e
v:
	s = 0
	goto e
w:
	s = 0
	goto e
x:
	s = 0
	goto e
y:
	s = 0
	goto e
z:
	s = 0
	goto e
A:
	s = 0
	goto e
k:
	if uint32(bR) < uint32(bS) {
		x = y
		goto s
	}
	z = y
	goto j
B:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	j = b + 16
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(p) <= uint32(e) {
		goto a
	}
	aZ = e + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	Z = base.I64_extend_i32_u(a0 & 127)
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	if 0 <= a0 {
		goto a
	}
	if uint32(p) <= uint32(aZ) {
		goto a
	}
	a1 = e + 2
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aa = base.I64_extend_i32_u(a2&127)<<7 | Z
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	if 0 <= a2 {
		goto a
	}
	if uint32(p) <= uint32(a1) {
		goto a
	}
	a3 = e + 3
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	ab = base.I64_extend_i32_u(a4&127)<<14 | aa
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	if 0 <= a4 {
		goto a
	}
	if uint32(p) <= uint32(a3) {
		goto a
	}
	a5 = e + 4
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	ac = base.I64_extend_i32_u(a6&127)<<21 | ab
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	if 0 <= a6 {
		goto a
	}
	if uint32(p) <= uint32(a5) {
		goto a
	}
	a7 = e + 5
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	ad = base.I64_extend_i32_u(a8&127)<<28 | ac
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	if 0 <= a8 {
		goto a
	}
	if uint32(p) <= uint32(a7) {
		goto a
	}
	a9 = e + 6
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	ba = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	ae = base.I64_extend_i32_u(ba&127)<<35 | ad
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	if 0 <= ba {
		goto a
	}
	if uint32(p) <= uint32(a9) {
		goto a
	}
	bb = e + 7
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	bc = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	af = base.I64_extend_i32_u(bc&127)<<42 | ae
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	if 0 <= bc {
		goto a
	}
	if uint32(p) <= uint32(bb) {
		goto a
	}
	bd = e + 8
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	be = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	ag = base.I64_extend_i32_u(be&127)<<49 | af
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	if 0 <= be {
		goto a
	}
	if uint32(p) <= uint32(bd) {
		goto a
	}
	bf = e + 9
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	bg = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	ah = base.I64_extend_i32_u(bg&127)<<56 | ag
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	if 0 <= bg {
		goto a
	}
	if uint32(p) <= uint32(bf) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = e + 10
	cf = int32(*(*int8)(unsafe.Add(a, uint32(e)+9)))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(cf)<<63 | ah
a:
	cd = *(*int64)(unsafe.Add(a, uint32(b)))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bR = ch
	bS = cg
	y = cd
	goto k
F:
	co = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = co + 4
	goto g
E:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	l = b + 16
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	r = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(r) <= uint32(g) {
		goto b
	}
	bz = g + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	bA = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	at = base.I64_extend_i32_u(bA & 127)
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	if 0 <= bA {
		goto b
	}
	if uint32(r) <= uint32(bz) {
		goto b
	}
	bB = g + 2
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	bC = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	au = base.I64_extend_i32_u(bC&127)<<7 | at
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	if 0 <= bC {
		goto b
	}
	if uint32(r) <= uint32(bB) {
		goto b
	}
	bD = g + 3
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	bE = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	av = base.I64_extend_i32_u(bE&127)<<14 | au
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	if 0 <= bE {
		goto b
	}
	if uint32(r) <= uint32(bD) {
		goto b
	}
	bF = g + 4
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	bG = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	aw = base.I64_extend_i32_u(bG&127)<<21 | av
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	if 0 <= bG {
		goto b
	}
	if uint32(r) <= uint32(bF) {
		goto b
	}
	bH = g + 5
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	bI = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	ax = base.I64_extend_i32_u(bI&127)<<28 | aw
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	if 0 <= bI {
		goto b
	}
	if uint32(r) <= uint32(bH) {
		goto b
	}
	bJ = g + 6
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	bK = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	ay = base.I64_extend_i32_u(bK&127)<<35 | ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	if 0 <= bK {
		goto b
	}
	if uint32(r) <= uint32(bJ) {
		goto b
	}
	bL = g + 7
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	bM = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	az = base.I64_extend_i32_u(bM&127)<<42 | ay
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	if 0 <= bM {
		goto b
	}
	if uint32(r) <= uint32(bL) {
		goto b
	}
	bN = g + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	bO = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	aA = base.I64_extend_i32_u(bO&127)<<49 | az
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	if 0 <= bO {
		goto b
	}
	if uint32(r) <= uint32(bN) {
		goto b
	}
	bP = g + 9
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+8)))
	aB = base.I64_extend_i32_u(bQ&127)<<56 | aA
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	if 0 <= bQ {
		goto b
	}
	if uint32(r) <= uint32(bP) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g + 10
	cl = int32(*(*int8)(unsafe.Add(a, uint32(g)+9)))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(cl)<<63 | aB
b:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	u = cm + cn
	goto g
D:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = ck + 8
	goto g
C:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	k = b + 16
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(q) <= uint32(f) {
		goto c
	}
	bh = f + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	bi = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aj = base.I64_extend_i32_u(bi & 127)
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	if 0 <= bi {
		goto c
	}
	if uint32(q) <= uint32(bh) {
		goto c
	}
	bj = f + 2
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	bk = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	ak = base.I64_extend_i32_u(bk&127)<<7 | aj
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	if 0 <= bk {
		goto c
	}
	if uint32(q) <= uint32(bj) {
		goto c
	}
	bl = f + 3
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	bm = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	al = base.I64_extend_i32_u(bm&127)<<14 | ak
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	if 0 <= bm {
		goto c
	}
	if uint32(q) <= uint32(bl) {
		goto c
	}
	bn = f + 4
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	bo = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	am = base.I64_extend_i32_u(bo&127)<<21 | al
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	if 0 <= bo {
		goto c
	}
	if uint32(q) <= uint32(bn) {
		goto c
	}
	bp = f + 5
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	bq = int32(*(*int8)(unsafe.Add(a, uint32(f)+4)))
	an = base.I64_extend_i32_u(bq&127)<<28 | am
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	if 0 <= bq {
		goto c
	}
	if uint32(q) <= uint32(bp) {
		goto c
	}
	br = f + 6
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	bs = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	ao = base.I64_extend_i32_u(bs&127)<<35 | an
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	if 0 <= bs {
		goto c
	}
	if uint32(q) <= uint32(br) {
		goto c
	}
	bt = f + 7
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	bu = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	ap = base.I64_extend_i32_u(bu&127)<<42 | ao
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	if 0 <= bu {
		goto c
	}
	if uint32(q) <= uint32(bt) {
		goto c
	}
	bv = f + 8
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	bw = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	aq = base.I64_extend_i32_u(bw&127)<<49 | ap
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	if 0 <= bw {
		goto c
	}
	if uint32(q) <= uint32(bv) {
		goto c
	}
	bx = f + 9
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	by = int32(*(*int8)(unsafe.Add(a, uint32(f)+8)))
	ar = base.I64_extend_i32_u(by&127)<<56 | aq
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	if 0 <= by {
		goto c
	}
	if uint32(q) <= uint32(bx) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f + 10
	ci = int32(*(*int8)(unsafe.Add(a, uint32(f)+9)))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(ci)<<63 | ar
c:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = cj
	goto G
n:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bU+v <= bT {
		E = C
		F = bU
		goto h
	}
	bV = C
	bW = bT
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bX = bW << 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	m.StepsLeft = c - 1
	D = Fn8212(m, bV, bX)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bY < bZ+v {
		bV = D
		bW = bY
		goto H
	}
	E = D
	F = bZ
	goto h
o:
	aC = 0
	if G == 0 {
		t = aC
		goto f
	}
	m.StepsLeft = c - 1
	Fn8210(m, G)
	a = m.M
	c = m.StepsLeft
	t = aC
	goto f
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b4+w <= b3 {
		J = H
		K = b4
		goto i
	}
	b5 = H
	b6 = b3
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b7 = b6 << 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	m.StepsLeft = c - 1
	I = Fn8212(m, b5, b7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b8 < b9+w {
		b5 = I
		b6 = b8
		goto I
	}
	J = I
	K = b9
	goto i
r:
	aD = 0
	if L == 0 {
		t = aD
		goto f
	}
	m.StepsLeft = c - 1
	Fn8210(m, L)
	a = m.M
	c = m.StepsLeft
	t = aD
	goto f
}
func Fn72(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, J, K, L, N, O, e, P, Q, R, S, T, c, r, f, A int32
	var g, U, V, W, X, Y, Z, aa, n, ab, ac, s, t, h, ad, ae int32
	var B, C, D, i, j, af, u, E, ag, F, ah, ai, aj, G, ak, H int32
	var o, al, am, I, an, v, ao, k, p, q, ap, aq, ar, w, x, y int32
	var z, as, at, au, av, aw, ax, l, ay, az, aA int32
	d = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	r = l1
	f = d
	A = d
	g = d
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	n = d
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	t = d
	h = A
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	D = t
	i = f
	j = g
j:
	af = m.G1
	if af == 0 {
		goto k
	}
l:
	ag = m.G1
	F = 0
	if base.B2i32(ag == F)|base.B2i32(n == F) != 0 {
		goto m
	}
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	o = c
r:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	v = o
t:
	ao = m.G1
	if ao == 0 {
		goto u
	}
	k = v
	p = i
	q = j
a:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	ar = m.G1
	if ar == 0 {
		goto x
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
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = P
	r = Q
	f = T
	A = R
	g = S
	goto d
b:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = z
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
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
	n = aa
	goto f
g:
	ac = m.G0
	s = ac - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	t = base.B2i32(c == 0)
	h = s
	goto h
i:
	if t != 0 {
		k = c
		p = f
		q = g
		goto a
	}
	if c&3 != 0 {
		k = c
		p = f
		q = g
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&31 != 12 {
		k = c
		p = f
		q = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = B & -2
	D = C
	i = C
	j = B
	goto j
k:
	u = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17150076 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if E != 0 {
		u = E
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, i, 17150076)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		w = c
		x = i
		y = j
		z = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = c + 20
	if j&1 != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ak
A:
	o = H
	goto r
z:
	H = G
	goto A
s:
	m.StepsLeft = b - 1
	am = Fn87(m, o, r)
	a = m.M
	b = m.StepsLeft
	I = 1
	an = m.G1
	if an == I {
		w = o
		x = i
		y = j
		z = I
		goto b
	}
	v = am
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	m.G0 = h + 16
	m.StepsLeft = b
	return v
v:
	m.StepsLeft = b - 1
	Fn2372(m, k, 16847291)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		w = k
		x = p
		y = q
		z = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn216(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	g := m.M
	var k, a, n, b, D, o, E, l, p, q, d, r, e, j, s, t int32
	var u, v, w, x, y, z, A, F, B, C, h, i, c int32
	_, _ = D, E
	if l1 != 0 {
		goto e
	}
f:
	c = 1
a:
	m.StepsLeft = f
	return c
e:
	k = l0 + l1
	a = l0
g:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	n = int32(*(*int8)(unsafe.Add(g, uint32(a))))
	if n < 0 {
		goto h
	}
	s = a + 1
	if uint32(s) <= uint32(k) {
		i = s
		goto b
	}
	m.StepsLeft = f
	return 0
b:
	if uint32(i) < uint32(k) {
		a = i
		goto g
	}
	goto f
i:
	t = int32(*(*uint8)(unsafe.Add(g, uint32(a)+1)))
	if t&192 != 128 {
		c = e
		goto a
	}
	u = r << 6
	if d == 2 {
		h = u
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(g, uint32(a)+2)))
	if v&192 != 128 {
		c = e
		goto a
	}
	w = (t&63 | u) << 6
	if d == 3 {
		h = w
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(g, uint32(a)+3)))
	if x&192 != 128 {
		c = e
		goto a
	}
	y = (v&63 | w) << 6
	if d == 4 {
		h = y
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(g, uint32(a)+4)))
	if z&192 != 128 {
		c = e
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(g, uint32(a)+5)))
	if A&192 != 128 {
		c = e
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(g, uint32(a)+6)))
	if -65 < F {
		c = e
		goto a
	}
	B = 63
	C = 6
	h = (A&B | (z<<(uint(C)%32)&4032 | (x&B|y)<<12)) << (uint(C) % 32)
c:
	if d != 2 {
		goto d
	}
	if uint32(h) <= 127 {
		goto d
	}
	i = j
	goto b
h:
	b = n & 255
	if b&224 != 192 {
		goto j
	}
	d = 2
	r = b & 31
k:
	e = 0
	j = a + d
	if uint32(k) < uint32(j) {
		c = e
		goto a
	}
	if 2 <= uint32(d) {
		goto i
	}
	i = j
	goto b
j:
	D = base.B2i32(b&248 == 240)
	if b&248 == 240 {
		goto l
	}
	o = 0
m:
	E = base.B2i32(b&240 == 224)
	if b&240 == 224 {
		goto n
	}
	l = o
o:
	if b&240 == 224 {
		goto p
	}
	if b&248 == 240 {
		goto q
	}
	p = 0
r:
	q = p
s:
	if l != 0 {
		d = l
		r = q
		goto k
	}
	m.StepsLeft = f
	return 0
l:
	o = 4
	goto m
n:
	l = 3
	goto o
p:
	q = b & 15
	goto s
q:
	p = b & 7
	goto r
d:
	if d != 3 {
		goto t
	}
	if !(uint32(h) <= 2047) {
		i = j
		goto b
	}
t:
	if d != 4 {
		c = e
		goto a
	}
	if uint32(h) < 65536 {
		c = e
		goto a
	}
	i = j
	goto b
}
func Fn224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, G, H, I, J, K, f, L, N, O, P, v, d, w, g, Q int32
	var R, S, T, U, V, W, h, X, Y, x, Z, c, i, aa, y, ab int32
	var ac, p, ad, j, ae, k, l, af, z, ag, ah, e, ai, A, aj, ak int32
	var B, C, D, E, F, al, am, q, an, ao, ap, r, s, t, u, aq int32
	var ar, as, at, au, av, n, aw, ax, ay int32
	o = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	v = l0
	d = l1
	w = o
	g = o
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	h = o
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	c = v
	i = w
g:
	aa = m.G1
	y = 0
	if base.B2i32(aa == y)|base.B2i32(h == y) != 0 {
		goto h
	}
	p = i
i:
	ad = m.G1
	if ad != 0 {
		goto j
	}
	j = base.B2i32(p&-3 == 0)
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	k = j
	l = g
m:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
	E = k
	F = l
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	q = d
s:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = L
	d = P
	w = N
	g = O
	goto c
a:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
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
	h = W
	goto e
f:
	Y = m.G0
	x = Y - 16
	m.G0 = x
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = x
	i = Z
	goto g
h:
	m.StepsLeft = b - 1
	ab = Fn4428(m, d, i)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		r = d
		s = i
		t = g
		u = 0
		goto a
	}
	p = ab
	goto i
j:
	j = p
	goto k
l:
	if j != 0 {
		E = j
		F = g
		goto q
	}
	k = c + 12
	l = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn344(m, d, float64(-1), k, l)
	a = m.M
	b = m.StepsLeft
	z = 1
	ag = m.G1
	if ag == z {
		r = d
		s = k
		t = l
		u = z
		goto a
	}
	goto o
p:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = base.I32_rem_s(e, int32(100))
	m.G0 = c + 16
	if e&3 == 0 {
		goto w
	}
x:
	A = 0
	if e < A {
		goto y
	}
	ak = base.I32_rem_u_s(e, int32(400))
	B = ak
z:
	if B != 0 {
		goto A
	}
	C = 6
B:
	D = C
C:
	m.StepsLeft = b
	return D
w:
	if ai != 0 {
		D = 6
		goto C
	}
	goto x
y:
	aj = base.I32_rem_u_s(e^-1, int32(400))
	B = 399 - aj
	goto z
A:
	C = A
	goto B
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16821289
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	q = am
	goto s
t:
	m.StepsLeft = b - 1
	Fn2345(m, q, 16939676, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		r = q
		s = E
		t = F
		u = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn361(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, f, g, h, i, j, k, c, l, n float64
	var o, d, p, q, r, s, t, u, v, e, B, C, w, x, y, D int32
	var z int32
	var A int64
	b = base.F64_convert_i32_s(l0)
	if uint32(l0-538000001) < 3392967295 {
		goto a
	}
	if base.B2i32(base.F64_le(l1, b) == 0)&base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	o = l0 << 2
	d = o - 6884477
	if d < 0 {
		goto b
	}
	s = 146097
	t = base.I32_div_u_s(d, s)
	u = d - t*s
	v = t
c:
	A = base.I64_extend_i32_u(u|3) * 2939745
	e = base.I32_wrap_i64(A)
	B = base.B2i32(3598247879 < uint32(e))
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.I32_wrap_i64(int64(uint64(A)>>32)) + v*100 + B
	C = base.I32_div_u_s(e, int32(11758980))
	w = C*2141 + 197913
	x = int32(uint32(w) >> 16)
	if 3598247879 < uint32(e) {
		goto d
	}
	y = x
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = y
	D = base.I32_div_u_s(w&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D + 1
	return
a:
	if base.F64_gt(l1, b) != 0 {
		goto f
	}
	f = base.F64_floor(base.F64_div(base.F64_add(b, float64(-1.86721625e+06)), float64(36524.25)))
	g = base.F64_sub(base.F64_add(f, base.F64_convert_i32_s(l0+1)), base.F64_floor(base.F64_mul(f, float64(0.25))))
g:
	h = base.F64_add(g, float64(1524))
	i = float64(365.25)
	j = base.F64_floor(base.F64_div(base.F64_add(h, float64(-122.1)), i))
	k = base.F64_sub(h, base.F64_floor(base.F64_mul(j, i)))
	c = base.F64_floor(base.F64_div(k, float64(30.6001)))
	z = base.F64_le(c, float64(13))
	if z != 0 {
		goto h
	}
	l = float64(-4715)
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.I32_trunc_sat_f64_s(base.F64_add(j, l))
	if z != 0 {
		goto j
	}
	n = float64(-13)
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.I32_trunc_sat_f64_s(base.F64_add(c, n))
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_trunc_sat_f64_s(base.F64_sub(k, base.F64_floor(base.F64_mul(c, float64(30.6001)))))
	return
b:
	p = 6884476 - o
	q = 146097
	r = base.I32_div_u_s(p, q)
	u = r*q - p + 146096
	v = r ^ -1
	goto c
d:
	y = x - 12
	goto e
f:
	g = b
	goto g
h:
	l = float64(-4716)
	goto i
j:
	n = float64(-1)
	goto k
}
func Fn382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, a8, f, b, a9, ba, bb, K, L, bc, l, N, bd, be, u, O int32
	var P, Q, R, v, w, p, q, i, bf, g, d, bg, bh, bi, S, T int32
	var bj, n, U, bk, bl, x, V, W, X, Y, y, bm, Z, bn, bo, bp int32
	var bq, z, br, bs, bt, bu, j, aa, bv, ab, A, ac, ad, B, ae, af int32
	var ag, ah, ai, aj, ak, C, bw, bx, al, am, an, by, ao, bz, bA, bB int32
	var o, bC, e, ap, bD, aq, ar, as, at, bE, bF, D, E, bG, au, av int32
	var aw, ax, bH, bI, F, ay, az, aA, aB, aC, r, aD, aE, G, aF, aG int32
	var aH, aI, aJ, aK, aL, H, bJ, bK, aM, aN, aO, bL, aP, bM, bN, bO int32
	var k int32
	var s, aQ, aR, aS, aT, aU, aV, I, aW, aX, t, aY, aZ, a0, a1, a2 float64
	var a3, J, a4, a5 float64
	var a6, a7 int64
	h = 0
	a8 = m.G0
	f = a8 - 16
	m.G0 = f
	if l1 < h {
		goto e
	}
	b = l1
f:
	if uint32(b-13) < 4294967284 {
		k = h
		goto a
	}
	if l2 < 0 {
		goto g
	}
	o = l2
h:
	bC = base.B2i32(b < 3)
	e = l0 - bC
	if base.F64_eq(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	if b < 3 {
		goto j
	}
	E = b
k:
	bG = base.I32_div_s(E*979-2919, int32(32))
	au = e * 1461
	av = 2
	if e < 0 {
		goto l
	}
	aw = int32(uint32(au) >> (uint(av) % 32))
m:
	if e < 0 {
		goto n
	}
	bI = base.I32_div_u_s(e, int32(100))
	F = bI
o:
	ay = o + bG + aw - F + F>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(ay), l3) != 0 {
		goto p
	}
	aB = ay
	aC = 1
q:
	*(*int32)(unsafe.Add(a, uint32(l7))) = aC
	*(*int32)(unsafe.Add(a, uint32(l6))) = aB
r:
	r = *(*int32)(unsafe.Add(a, uint32(l6)))
	aD = f + 4
	t = base.F64_convert_i32_s(r)
	if uint32(r-538000001) < 3392967295 {
		goto c
	}
	if base.B2i32(base.F64_le(l3, t) == 0)&base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	aE = r << 2
	G = aE - 6884477
	if G < 0 {
		goto s
	}
	aI = 146097
	aJ = base.I32_div_u_s(G, aI)
	aK = G - aJ*aI
	aL = aJ
t:
	a7 = base.I64_extend_i32_u(aK|3) * 2939745
	H = base.I32_wrap_i64(a7)
	bJ = base.B2i32(3598247879 < uint32(H))
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_wrap_i64(int64(uint64(a7)>>32)) + aL*100 + bJ
	bK = base.I32_div_u_s(H, int32(11758980))
	aM = bK*2141 + 197913
	aN = int32(uint32(aM) >> 16)
	if 3598247879 < uint32(H) {
		goto u
	}
	aO = aN
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aO
	bL = base.I32_div_u_s(aM&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bL + 1
w:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bM != l0 {
		k = h
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bN != b {
		k = h
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = base.B2i32(bO == o)
a:
	m.G0 = f + 16
	m.StepsLeft = c
	return k
e:
	b = l1 + 13
	goto f
x:
	k = h
	goto a
g:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto y
	}
	a9 = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto z
	}
A:
	if l0 < 0 {
		goto B
	}
	bb = base.I32_rem_u_s(l0, int32(400))
	K = bb
C:
	L = base.B2i32(K == 0)
D:
	bc = *(*int32)(unsafe.Add(a, uint32(L*52+b<<2)+uint32(_consts[2])))
	l = l0 - base.B2i32(uint32(b) < 3)
	if l < 0 {
		goto E
	}
	be = base.I32_div_u_s(l, int32(100))
	u = be
F:
	if uint32(b) < 3 {
		goto G
	}
	O = b
H:
	P = l * 1461
	Q = 2
	if l < 0 {
		goto I
	}
	R = int32(uint32(P) >> (uint(Q) % 32))
J:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bc + (int32(uint32(O*979+62617)>>5)&2047 + R) - u + u>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
K:
	bv = *(*int32)(unsafe.Add(a, uint32(l6)))
	ab = l2 + bv
	A = ab + 1
	ac = f + 4
	s = base.F64_convert_i32_s(A)
	if uint32(A-538000001) < 3392967295 {
		goto d
	}
	if base.B2i32(base.F64_le(l3, s) == 0)&base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	ad = A << 2
	B = ad - 6884477
	if B < 0 {
		goto L
	}
	ah = 146097
	ai = base.I32_div_u_s(B, ah)
	aj = B - ai*ah
	ak = ai
M:
	a6 = base.I64_extend_i32_u(aj|3) * 2939745
	C = base.I32_wrap_i64(a6)
	bw = base.B2i32(3598247879 < uint32(C))
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_wrap_i64(int64(uint64(a6)>>32)) + ak*100 + bw
	bx = base.I32_div_u_s(C, int32(11758980))
	al = bx*2141 + 197913
	am = int32(uint32(al) >> 16)
	if 3598247879 < uint32(C) {
		goto N
	}
	an = am
O:
	*(*int32)(unsafe.Add(a, uint32(l4))) = an
	by = base.I32_div_u_s(al&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(l5))) = by + 1
P:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bz != l0 {
		k = h
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bA != b {
		k = h
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l5)))
	o = bB
	goto h
y:
	v = 0
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = v ^ 31
	p = f + 12
	q = f + 8
	i = 0
	bf = m.G0
	g = bf - 16
	m.G0 = g
	if b < i {
		goto R
	}
	d = b
S:
	if uint32(d-13) < 4294967284 {
		j = i
		goto b
	}
	if w < 0 {
		goto T
	}
	z = w
U:
	m.StepsLeft = c - 1
	Fn367(m, l0, d, z, l3, l6, l7)
	a = m.M
	c = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = c - 1
	Fn361(m, br, l3, g+4, p, q)
	a = m.M
	c = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bs != l0 {
		j = i
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if bt != d {
		j = i
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	j = base.B2i32(bu == z)
b:
	m.G0 = g + 16
	if j != 0 {
		goto K
	}
	aa = v + 1
	if aa != 30 {
		v = aa
		goto Q
	}
	goto x
z:
	if a9 != 0 {
		L = 1
		goto D
	}
	goto A
B:
	ba = base.I32_rem_u_s(l0^-1, int32(400))
	K = 399 - ba
	goto C
E:
	N = -1
	bd = base.I32_div_u_s(l^N, int32(100))
	u = bd ^ N
	goto F
G:
	O = b + 12
	goto H
I:
	R = P >> (uint(Q) % 32)
	goto J
R:
	d = b + 13
	goto S
V:
	j = i
	goto b
T:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto W
	}
	bg = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto X
	}
Y:
	if l0 < 0 {
		goto Z
	}
	bi = base.I32_rem_u_s(l0, int32(400))
	S = bi
aa:
	T = base.B2i32(S == 0)
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(T*52+d<<2)+uint32(_consts[2])))
	n = l0 - base.B2i32(uint32(d) < 3)
	if n < 0 {
		goto ac
	}
	bl = base.I32_div_u_s(n, int32(100))
	x = bl
ad:
	if uint32(d) < 3 {
		goto ae
	}
	V = d
af:
	W = n * 1461
	X = 2
	if n < 0 {
		goto ag
	}
	Y = int32(uint32(W) >> (uint(X) % 32))
ah:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bj + (int32(uint32(V*979+62617)>>5)&2047 + Y) - x + x>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = c - 1
	Fn361(m, w+bn+1, l3, g+4, p, q)
	a = m.M
	c = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bo != l0 {
		j = i
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if bp != d {
		j = i
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	z = bq
	goto U
W:
	y = 0
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	bm = Fn382(m, l0, d, y^31, l3, g+12, g+8, l6, l7)
	a = m.M
	c = m.StepsLeft
	if bm != 0 {
		goto ai
	}
	Z = y + 1
	if Z != 30 {
		y = Z
		goto aj
	}
	goto V
X:
	if bg != 0 {
		T = 1
		goto ab
	}
	goto Y
Z:
	bh = base.I32_rem_u_s(l0^-1, int32(400))
	S = 399 - bh
	goto aa
ac:
	U = -1
	bk = base.I32_div_u_s(n^U, int32(100))
	x = bk ^ U
	goto ad
ae:
	V = d + 12
	goto af
ag:
	Y = W >> (uint(X) % 32)
	goto ah
d:
	if base.F64_gt(l3, s) != 0 {
		goto ak
	}
	aQ = base.F64_floor(base.F64_div(base.F64_add(s, float64(-1.86721625e+06)), float64(36524.25)))
	aR = base.F64_sub(base.F64_add(aQ, base.F64_convert_i32_s(ab+2)), base.F64_floor(base.F64_mul(aQ, float64(0.25))))
al:
	aS = base.F64_add(aR, float64(1524))
	aT = float64(365.25)
	aU = base.F64_floor(base.F64_div(base.F64_add(aS, float64(-122.1)), aT))
	aV = base.F64_sub(aS, base.F64_floor(base.F64_mul(aU, aT)))
	I = base.F64_floor(base.F64_div(aV, float64(30.6001)))
	ao = base.F64_le(I, float64(13))
	if ao != 0 {
		goto am
	}
	aW = float64(-4715)
an:
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_trunc_sat_f64_s(base.F64_add(aU, aW))
	if ao != 0 {
		goto ao
	}
	aX = float64(-13)
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_trunc_sat_f64_s(base.F64_add(I, aX))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.I32_trunc_sat_f64_s(base.F64_sub(aV, base.F64_floor(base.F64_mul(I, float64(30.6001)))))
	goto P
L:
	ae = 6884476 - ad
	af = 146097
	ag = base.I32_div_u_s(ae, af)
	aj = ag*af - ae + 146096
	ak = ag ^ -1
	goto M
N:
	an = am - 12
	goto O
ak:
	aR = s
	goto al
am:
	aW = float64(-4716)
	goto an
ao:
	aX = float64(-1)
	goto ap
i:
	if b < 3 {
		goto aq
	}
	ap = b
ar:
	bD = base.I32_div_s(ap*979-2919, int32(32))
	aq = e * 1461
	ar = 2
	if e < 0 {
		goto as
	}
	as = int32(uint32(aq) >> (uint(ar) % 32))
at:
	if e < 0 {
		goto au
	}
	bF = base.I32_div_u_s(e, int32(100))
	D = bF
av:
	*(*int32)(unsafe.Add(a, uint32(l6))) = o + bD + as - D + D>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto r
aq:
	ap = b + 12
	goto ar
as:
	as = aq >> (uint(ar) % 32)
	goto at
au:
	at = -1
	bE = base.I32_div_u_s(e^at, int32(100))
	D = bE ^ at
	goto av
j:
	E = b + 12
	goto k
l:
	aw = au >> (uint(av) % 32)
	goto m
n:
	ax = -1
	bH = base.I32_div_u_s(e^ax, int32(100))
	F = bH ^ ax
	goto o
p:
	az = 0
	if b < 3 {
		goto aw
	}
	aA = az
ax:
	aB = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(l0+aA+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(E+1), float64(30.6001)))), base.F64_convert_i32_s(o)), float64(-1524)))
	aC = az
	goto q
aw:
	aA = -1
	goto ax
c:
	if base.F64_gt(l3, t) != 0 {
		goto ay
	}
	aY = base.F64_floor(base.F64_div(base.F64_add(t, float64(-1.86721625e+06)), float64(36524.25)))
	aZ = base.F64_sub(base.F64_add(aY, base.F64_convert_i32_s(r+1)), base.F64_floor(base.F64_mul(aY, float64(0.25))))
az:
	a0 = base.F64_add(aZ, float64(1524))
	a1 = float64(365.25)
	a2 = base.F64_floor(base.F64_div(base.F64_add(a0, float64(-122.1)), a1))
	a3 = base.F64_sub(a0, base.F64_floor(base.F64_mul(a2, a1)))
	J = base.F64_floor(base.F64_div(a3, float64(30.6001)))
	aP = base.F64_le(J, float64(13))
	if aP != 0 {
		goto aA
	}
	a4 = float64(-4715)
aB:
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_trunc_sat_f64_s(base.F64_add(a2, a4))
	if aP != 0 {
		goto aC
	}
	a5 = float64(-13)
aD:
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_trunc_sat_f64_s(base.F64_add(J, a5))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.I32_trunc_sat_f64_s(base.F64_sub(a3, base.F64_floor(base.F64_mul(J, float64(30.6001)))))
	goto w
s:
	aF = 6884476 - aE
	aG = 146097
	aH = base.I32_div_u_s(aF, aG)
	aK = aH*aG - aF + 146096
	aL = aH ^ -1
	goto t
u:
	aO = aN - 12
	goto v
ay:
	aZ = t
	goto az
aA:
	a4 = float64(-4716)
	goto aB
aC:
	a5 = float64(-1)
	goto aD
}
func Fn414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, cC, cD, cE, cF, cG, S, cH, cI, cJ, cK, cL, g, ay, T, ac int32
	var az, cM, cN, cO, cP, cQ, cR, cS, v, cT, bh, aA, cU, cV, cW, cX int32
	var cY, ad, cZ, c0, c1, c2, h, c, bi, bj, c3, c4, c5, c6, c7, c8 int32
	var c9, aB, da, bk, w, l, db, dc, aC, aD, x, dd, bl, bm, aE, bn int32
	var de, aF, df, aG, aH, dg, dh, ae, af, aI, ag, di, bo, dj, dk, bp int32
	var y, z, n, A, dl, bq, br, bs, bt, dm, dn, aJ, do, bu, dp, dq int32
	var bv, bw, bx, by, bz, dr, ds, dt, du, dv, dw, ah, dx, dy, dz, bA int32
	var dA, B, dB, bB, aK, dC, dD, dE, dF, dG, ai, dH, dI, dJ, dK, i int32
	var d, bC, bD, dL, dM, dN, dO, dP, dQ, dR, aL, dS, bE, C, o, dT int32
	var dU, aM, aN, D, dV, bF, bG, aO, bH, dW, aP, dX, aQ, aR, dY, dZ int32
	var aj, ak, aS, al, d0, bI, d1, d2, bJ, E, F, p, G, d3, bK, bL int32
	var bM, bN, d4, d5, aT, d6, bO, d7, d8, bP, bQ, bR, bS, bT, d9, ea int32
	var eb, ec, ed, ee, am, ef, eg, eh, bU, bV, ei, U, ej, aU, ek, el int32
	var em, en, eo, an, ep, eq, er, es, j, e, bW, bX, et, eu, ev, ew int32
	var ex, ey, ez, aV, eA, bY, H, q, eB, eC, aW, aX, I, eD, bZ, b0 int32
	var aY, b1, eE, aZ, eF, a0, a1, eG, eH, ao, ap, a2, aq, eI, b2, eJ int32
	var eK, b3, J, K, r, L, eL, b4, b5, b6, b7, eM, eN, a3, eO, b8 int32
	var eP, eQ, b9, ca, cb, cc, cd, eR, eS, eT, eU, eV, eW, ar, eX, eY int32
	var eZ, ce, e0, s, e1, a4, e2, e3, e4, e5, e6, as, e7, e8, e9, fa int32
	var k, f, cf, cg, fb, fc, fd, fe, ff, fg, fh, a5, fi, ch, N, t int32
	var fj, fk, a6, a7, O, fl, ci, cj, a8, ck, fm, a9, fn, ba, bb, fo int32
	var fp, at, au, bc, av, fq, cl, fr, fs, cm, P, Q, u, R, ft, cn int32
	var co, cp, cq, fu, fv, bd, fw, cr, fx, fy, cs, ct, cu, cv, cw, fz int32
	var fA, fB, fC, fD, fE, aw, fF, fG, fH, cx, fI, be, fJ, fK, cy, fL int32
	var cz, fM, cA, cB, ax, bf, bg, fN, fO, fP, V, W, X, Y, Z, fQ int32
	var fR, fS, fT, fU, fV, aa, fW, fX, fY int32
	ab = 0
	cC = m.G1
	if cC == 2 {
		goto p
	}
	g = l0
	ay = l1
	T = ab
	ac = ab
	az = ab
q:
	cM = m.G1
	if cM == 2 {
		goto r
	}
	v = ab
s:
	cT = m.G1
	bh = 0
	if base.B2i32(cT == bh)|base.B2i32(v == bh) != 0 {
		goto t
	}
	B = az
u:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	U = ac
w:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(v == 2) != 0 {
		goto x
	}
	s = T
y:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(v == 3) != 0 {
		goto z
	}
	be = g
A:
	fJ = m.G1
	if fJ == 0 {
		goto B
	}
	bf = s
	bg = U
C:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(v == 4) != 0 {
		goto D
	}
E:
	fP = m.G1
	if fP == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 20
	cG = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	cI = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(S)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	g = cH
	ay = cL
	T = cI
	ac = cJ
	az = cK
	goto q
a:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = Z
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = V
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = Y
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 20
	m.StepsLeft = b
	return 0
r:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	v = cS
	goto s
t:
	aA = 0
	cU = m.G1
	if cU == 2 {
		goto G
	}
	h = 1
	c = g
	bi = aA
	bj = aA
H:
	c3 = m.G1
	if c3 == 2 {
		goto I
	}
	aB = aA
J:
	da = m.G1
	if da == 0 {
		goto K
	}
	w = bi
	l = bj
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	ae = h
	af = c
	aI = w
	ag = l
N:
	di = m.G1
	bo = 0
	if base.B2i32(di == bo)|base.B2i32(aB == bo) != 0 {
		goto O
	}
	bp = aI
P:
	y = ae
	z = af
	n = bp
	A = ag
b:
	dl = m.G1
	if dl == 0 {
		goto Q
	}
	bq = y
	br = z
	bs = n
	bt = A
R:
	dm = m.G1
	if dm == 0 {
		goto S
	}
	aJ = bq
T:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(aB == 1) != 0 {
		goto U
	}
V:
	dq = m.G1
	if dq == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dA = m.G1
	if dA == 1 {
		V = g
		W = T
		X = ac
		Y = az
		Z = 0
		goto a
	}
	B = bA
	goto u
G:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h = cZ
	c = c2
	bi = c0
	bj = c1
	goto H
h:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bz
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bv
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = by
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bA = 0
	goto g
I:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aB = c9
	goto J
K:
	bk = 2
	w = bk
	l = base.B2i32(c == bk)
	goto L
M:
	if l != 0 {
		y = h
		z = c
		n = w
		A = l
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dc == 0 {
		bq = h
		br = c
		bs = w
		bt = l
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aC <= h {
		y = h
		z = c
		n = w
		A = l
		goto b
	}
	if h < 0 {
		goto X
	}
	x = h
Y:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dd&32 == 0 {
		goto Z
	}
	bn = 2
	de = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aF = *(*int32)(unsafe.Add(a, uint32(de+x<<(uint(bn)%32))))
	if aF == -1 {
		y = x
		z = c
		n = bn
		A = aF
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aG = aF
	aH = df
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dh = *(*int32)(unsafe.Add(a, uint32(aH+x<<2)))
	ae = dh - aG
	af = dg
	aI = aH
	ag = aG
	goto N
X:
	aD = h + aC
	if aD <= 0 {
		y = aD
		z = c
		n = w
		A = l
		goto b
	}
	x = aD
	goto Y
Z:
	bl = 2
	bm = c + 36
	aE = *(*int32)(unsafe.Add(a, uint32(bm+x<<(uint(bl)%32))))
	if aE == -1 {
		y = x
		z = c
		n = bl
		A = aE
		goto b
	}
	aG = aE
	aH = bm + aC<<2
	goto aa
O:
	m.StepsLeft = b - 1
	dj = Fn5975(m, af, ag, ae)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bv = ae
		bw = af
		bx = aI
		by = ag
		bz = 0
		goto h
	}
	bp = dj
	goto P
Q:
	bA = n
	goto g
S:
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = dn
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, aJ, 16887532, 0)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dp = m.G1
	if dp == bu {
		bv = aJ
		bw = br
		bx = bs
		by = bt
		bz = bu
		goto h
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bB = 2
	aK = 0
	dC = m.G1
	if dC == bB {
		goto ab
	}
	i = bB
	d = g
	bC = aK
	bD = aK
ac:
	dL = m.G1
	if dL == 2 {
		goto ad
	}
	aL = aK
ae:
	dS = m.G1
	if dS == 0 {
		goto af
	}
	C = bC
	o = bD
ag:
	dT = m.G1
	if dT == 0 {
		goto ah
	}
	aj = i
	ak = d
	aS = C
	al = o
ai:
	d0 = m.G1
	bI = 0
	if base.B2i32(d0 == bI)|base.B2i32(aL == bI) != 0 {
		goto aj
	}
	bJ = aS
ak:
	E = aj
	F = ak
	p = bJ
	G = al
c:
	d3 = m.G1
	if d3 == 0 {
		goto al
	}
	bK = E
	bL = F
	bM = p
	bN = G
am:
	d4 = m.G1
	if d4 == 0 {
		goto an
	}
	aT = bK
ao:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aL == 1) != 0 {
		goto ap
	}
aq:
	d8 = m.G1
	if d8 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bV = 1
	ei = m.G1
	if ei == bV {
		V = g
		W = T
		X = ac
		Y = B
		Z = bV
		goto a
	}
	U = bU
	goto w
ab:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(ai)))
	dI = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	i = dH
	d = dK
	bC = dI
	bD = dJ
	goto ac
j:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bT
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bP
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bS
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	bU = 0
	goto i
ad:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aL = dR
	goto ae
af:
	bE = 2
	C = bE
	o = base.B2i32(d == bE)
	goto ag
ah:
	if o != 0 {
		E = i
		F = d
		p = C
		G = o
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dU == 0 {
		bK = i
		bL = d
		bM = C
		bN = o
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aM <= i {
		E = i
		F = d
		p = C
		G = o
		goto c
	}
	if i < 0 {
		goto as
	}
	D = i
at:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dV&32 == 0 {
		goto au
	}
	bH = 2
	dW = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aP = *(*int32)(unsafe.Add(a, uint32(dW+D<<(uint(bH)%32))))
	if aP == -1 {
		E = D
		F = d
		p = bH
		G = aP
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aQ = aP
	aR = dX
av:
	dY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aR+D<<2)))
	aj = dZ - aQ
	ak = dY
	aS = aR
	al = aQ
	goto ai
as:
	aN = i + aM
	if aN <= 0 {
		E = aN
		F = d
		p = C
		G = o
		goto c
	}
	D = aN
	goto at
au:
	bF = 2
	bG = d + 36
	aO = *(*int32)(unsafe.Add(a, uint32(bG+D<<(uint(bF)%32))))
	if aO == -1 {
		E = D
		F = d
		p = bF
		G = aO
		goto c
	}
	aQ = aO
	aR = bG + aM<<2
	goto av
aj:
	m.StepsLeft = b - 1
	d1 = Fn5975(m, ak, al, aj)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bP = aj
		bQ = ak
		bR = aS
		bS = al
		bT = 0
		goto j
	}
	bJ = d1
	goto ak
al:
	bU = p
	goto i
an:
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = d5
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2345(m, aT, 16887532, 0)
	a = m.M
	b = m.StepsLeft
	bO = 1
	d7 = m.G1
	if d7 == bO {
		bP = aT
		bQ = bL
		bR = bM
		bS = bN
		bT = bO
		goto j
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aU = 0
	ek = m.G1
	if ek == 2 {
		goto aw
	}
	j = 3
	e = g
	bW = aU
	bX = aU
ax:
	et = m.G1
	if et == 2 {
		goto ay
	}
	aV = aU
az:
	eA = m.G1
	if eA == 0 {
		goto aA
	}
	H = bW
	q = bX
aB:
	eB = m.G1
	if eB == 0 {
		goto aC
	}
	ao = j
	ap = e
	a2 = H
	aq = q
aD:
	eI = m.G1
	b2 = 0
	if base.B2i32(eI == b2)|base.B2i32(aV == b2) != 0 {
		goto aE
	}
	b3 = a2
aF:
	J = ao
	K = ap
	r = b3
	L = aq
d:
	eL = m.G1
	if eL == 0 {
		goto aG
	}
	b4 = J
	b5 = K
	b6 = r
	b7 = L
aH:
	eM = m.G1
	if eM == 0 {
		goto aI
	}
	a3 = b4
aJ:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(aV == 1) != 0 {
		goto aK
	}
aL:
	eQ = m.G1
	if eQ == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e0 = m.G1
	if e0 == 1 {
		V = g
		W = T
		X = U
		Y = B
		Z = 2
		goto a
	}
	s = ce
	goto y
aw:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	eq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	er = *(*int32)(unsafe.Add(a, uint32(an)+12))
	es = *(*int32)(unsafe.Add(a, uint32(an)+4))
	j = ep
	e = es
	bW = eq
	bX = er
	goto ax
l:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cd
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = b9
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cc
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	ce = 0
	goto k
ay:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	aV = ez
	goto az
aA:
	bY = 2
	H = bY
	q = base.B2i32(e == bY)
	goto aB
aC:
	if q != 0 {
		J = j
		K = e
		r = H
		L = q
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if eC == 0 {
		b4 = j
		b5 = e
		b6 = H
		b7 = q
		goto aH
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if aW <= j {
		J = j
		K = e
		r = H
		L = q
		goto d
	}
	if j < 0 {
		goto aN
	}
	I = j
aO:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eD&32 == 0 {
		goto aP
	}
	b1 = 2
	eE = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aZ = *(*int32)(unsafe.Add(a, uint32(eE+I<<(uint(b1)%32))))
	if aZ == -1 {
		J = I
		K = e
		r = b1
		L = aZ
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e+48)))
	a0 = aZ
	a1 = eF
aQ:
	eG = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eH = *(*int32)(unsafe.Add(a, uint32(a1+I<<2)))
	ao = eH - a0
	ap = eG
	a2 = a1
	aq = a0
	goto aD
aN:
	aX = j + aW
	if aX <= 0 {
		J = aX
		K = e
		r = H
		L = q
		goto d
	}
	I = aX
	goto aO
aP:
	bZ = 2
	b0 = e + 36
	aY = *(*int32)(unsafe.Add(a, uint32(b0+I<<(uint(bZ)%32))))
	if aY == -1 {
		J = I
		K = e
		r = bZ
		L = aY
		goto d
	}
	a0 = aY
	a1 = b0 + aW<<2
	goto aQ
aE:
	m.StepsLeft = b - 1
	eJ = Fn5975(m, ap, aq, ao)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		b9 = ao
		ca = ap
		cb = a2
		cc = aq
		cd = 0
		goto l
	}
	b3 = eJ
	goto aF
aG:
	ce = r
	goto k
aI:
	eN = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = eN
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2345(m, a3, 16887532, 0)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eP = m.G1
	if eP == b8 {
		b9 = a3
		ca = b5
		cb = b6
		cc = b7
		cd = b8
		goto l
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a4 = 0
	e2 = m.G1
	if e2 == 2 {
		goto aR
	}
	k = 4
	f = g
	cf = a4
	cg = a4
aS:
	fb = m.G1
	if fb == 2 {
		goto aT
	}
	a5 = a4
aU:
	fi = m.G1
	if fi == 0 {
		goto aV
	}
	N = cf
	t = cg
aW:
	fj = m.G1
	if fj == 0 {
		goto aX
	}
	at = k
	au = f
	bc = N
	av = t
aY:
	fq = m.G1
	cl = 0
	if base.B2i32(fq == cl)|base.B2i32(a5 == cl) != 0 {
		goto aZ
	}
	cm = bc
a0:
	P = at
	Q = au
	u = cm
	R = av
e:
	ft = m.G1
	if ft == 0 {
		goto a1
	}
	cn = P
	co = Q
	cp = u
	cq = R
a2:
	fu = m.G1
	if fu == 0 {
		goto a3
	}
	bd = cn
a4:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(a5 == 1) != 0 {
		goto a5
	}
a6:
	fy = m.G1
	if fy == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fI = m.G1
	if fI == 1 {
		V = g
		W = s
		X = U
		Y = B
		Z = 3
		goto a
	}
	be = cx
	goto A
aR:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 16
	e6 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(as)))
	e8 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = e7
	f = fa
	cf = e8
	cg = e9
	goto aS
n:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = cw
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cs
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cv
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 16
	cx = 0
	goto m
aT:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	a5 = fh
	goto aU
aV:
	ch = 2
	N = ch
	t = base.B2i32(f == ch)
	goto aW
aX:
	if t != 0 {
		P = k
		Q = f
		u = N
		R = t
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if fk == 0 {
		cn = k
		co = f
		cp = N
		cq = t
		goto a2
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if a6 <= k {
		P = k
		Q = f
		u = N
		R = t
		goto e
	}
	if k < 0 {
		goto a8
	}
	O = k
a9:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fl&32 == 0 {
		goto ba
	}
	ck = 2
	fm = *(*int32)(unsafe.Add(a, uint32(f+44)))
	a9 = *(*int32)(unsafe.Add(a, uint32(fm+O<<(uint(ck)%32))))
	if a9 == -1 {
		P = O
		Q = f
		u = ck
		R = a9
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f+48)))
	ba = a9
	bb = fn
bb:
	fo = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fp = *(*int32)(unsafe.Add(a, uint32(bb+O<<2)))
	at = fp - ba
	au = fo
	bc = bb
	av = ba
	goto aY
a8:
	a7 = k + a6
	if a7 <= 0 {
		P = a7
		Q = f
		u = N
		R = t
		goto e
	}
	O = a7
	goto a9
ba:
	ci = 2
	cj = f + 36
	a8 = *(*int32)(unsafe.Add(a, uint32(cj+O<<(uint(ci)%32))))
	if a8 == -1 {
		P = O
		Q = f
		u = ci
		R = a8
		goto e
	}
	ba = a8
	bb = cj + a6<<2
	goto bb
aZ:
	m.StepsLeft = b - 1
	fr = Fn5975(m, au, av, at)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		cs = at
		ct = au
		cu = bc
		cv = av
		cw = 0
		goto n
	}
	cm = fr
	goto a0
a1:
	cx = u
	goto m
a3:
	fv = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = fv
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn2345(m, bd, 16887532, 0)
	a = m.M
	b = m.StepsLeft
	cr = 1
	fx = m.G1
	if fx == cr {
		cs = bd
		ct = co
		cu = cp
		cv = cq
		cw = cr
		goto n
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	fK = Fn437(m, U)
	a = m.M
	b = m.StepsLeft
	cy = 1
	if s == 2 {
		ax = 0
		goto f
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if fL&32 == 0 {
		goto bc
	}
	fM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if cA != 66 {
		cB = cA
		goto o
	}
	ax = 1
f:
	bf = ax
	bg = fK<<(uint(cy)%32) | cy
	goto C
o:
	ax = base.B2i32(cB == 98)
	goto f
bc:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if cz != 66 {
		cB = cz
		goto o
	}
	ax = 1
	goto f
D:
	m.StepsLeft = b - 1
	Fn440(m, ay, be, bg, B, bf)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		V = be
		W = bf
		X = bg
		Y = B
		Z = 4
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return 1
}
func Fn415(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, cC, cD, cE, cF, cG, S, cH, cI, cJ, cK, cL, g, ay, T, az int32
	var ac, cM, cN, cO, cP, cQ, cR, cS, v, cT, bh, aA, cU, cV, cW, cX int32
	var cY, ad, cZ, c0, c1, c2, h, c, bi, bj, c3, c4, c5, c6, c7, c8 int32
	var c9, aB, da, bk, w, l, db, dc, aC, aD, x, dd, bl, bm, aE, bn int32
	var de, aF, df, aG, aH, dg, dh, ae, af, aI, ag, di, bo, dj, dk, bp int32
	var y, z, n, A, dl, bq, br, bs, bt, dm, dn, aJ, do, bu, dp, dq int32
	var bv, bw, bx, by, bz, dr, ds, dt, du, dv, dw, ah, dx, dy, dz, bA int32
	var dA, B, dB, bB, aK, dC, dD, dE, dF, dG, ai, dH, dI, dJ, dK, i int32
	var d, bC, bD, dL, dM, dN, dO, dP, dQ, dR, aL, dS, bE, C, o, dT int32
	var dU, aM, aN, D, dV, bF, bG, aO, bH, dW, aP, dX, aQ, aR, dY, dZ int32
	var aj, ak, aS, al, d0, bI, d1, d2, bJ, E, F, p, G, d3, bK, bL int32
	var bM, bN, d4, d5, aT, d6, bO, d7, d8, bP, bQ, bR, bS, bT, d9, ea int32
	var eb, ec, ed, ee, am, ef, eg, eh, bU, bV, ei, U, ej, aU, ek, el int32
	var em, en, eo, an, ep, eq, er, es, j, e, bW, bX, et, eu, ev, ew int32
	var ex, ey, ez, aV, eA, bY, H, q, eB, eC, aW, aX, I, eD, bZ, b0 int32
	var aY, b1, eE, aZ, eF, a0, a1, eG, eH, ao, ap, a2, aq, eI, b2, eJ int32
	var eK, b3, J, K, r, L, eL, b4, b5, b6, b7, eM, eN, a3, eO, b8 int32
	var eP, eQ, b9, ca, cb, cc, cd, eR, eS, eT, eU, eV, eW, ar, eX, eY int32
	var eZ, ce, e0, s, e1, a4, e2, e3, e4, e5, e6, as, e7, e8, e9, fa int32
	var k, f, cf, cg, fb, fc, fd, fe, ff, fg, fh, a5, fi, ch, N, t int32
	var fj, fk, a6, a7, O, fl, ci, cj, a8, ck, fm, a9, fn, ba, bb, fo int32
	var fp, at, au, bc, av, fq, cl, fr, fs, cm, P, Q, u, R, ft, cn int32
	var co, cp, cq, fu, fv, bd, fw, cr, fx, fy, cs, ct, cu, cv, cw, fz int32
	var fA, fB, fC, fD, fE, aw, fF, fG, fH, cx, fI, be, fJ, fK, cy, fL int32
	var cz, fM, cA, cB, ax, bf, bg, fN, fO, fP, V, W, X, Y, Z, fQ int32
	var fR, fS, fT, fU, fV, aa, fW, fX, fY int32
	ab = 0
	cC = m.G1
	if cC == 2 {
		goto p
	}
	g = l0
	ay = l1
	T = ab
	az = ab
	ac = ab
q:
	cM = m.G1
	if cM == 2 {
		goto r
	}
	v = ab
s:
	cT = m.G1
	bh = 0
	if base.B2i32(cT == bh)|base.B2i32(v == bh) != 0 {
		goto t
	}
	B = az
u:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	U = ac
w:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(v == 2) != 0 {
		goto x
	}
	s = T
y:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(v == 3) != 0 {
		goto z
	}
	be = g
A:
	fJ = m.G1
	if fJ == 0 {
		goto B
	}
	bf = s
	bg = B
C:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(v == 4) != 0 {
		goto D
	}
E:
	fP = m.G1
	if fP == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 20
	cG = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	cI = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(S)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	g = cH
	ay = cL
	T = cI
	az = cJ
	ac = cK
	goto q
a:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = Z
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = V
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = Y
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 20
	m.StepsLeft = b
	return 0
r:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	v = cS
	goto s
t:
	aA = 0
	cU = m.G1
	if cU == 2 {
		goto G
	}
	h = 1
	c = g
	bi = aA
	bj = aA
H:
	c3 = m.G1
	if c3 == 2 {
		goto I
	}
	aB = aA
J:
	da = m.G1
	if da == 0 {
		goto K
	}
	w = bi
	l = bj
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	ae = h
	af = c
	aI = w
	ag = l
N:
	di = m.G1
	bo = 0
	if base.B2i32(di == bo)|base.B2i32(aB == bo) != 0 {
		goto O
	}
	bp = aI
P:
	y = ae
	z = af
	n = bp
	A = ag
b:
	dl = m.G1
	if dl == 0 {
		goto Q
	}
	bq = y
	br = z
	bs = n
	bt = A
R:
	dm = m.G1
	if dm == 0 {
		goto S
	}
	aJ = bq
T:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(aB == 1) != 0 {
		goto U
	}
V:
	dq = m.G1
	if dq == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dA = m.G1
	if dA == 1 {
		V = g
		W = T
		X = az
		Y = ac
		Z = 0
		goto a
	}
	B = bA
	goto u
G:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h = cZ
	c = c2
	bi = c0
	bj = c1
	goto H
h:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bz
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bv
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = by
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bA = 0
	goto g
I:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aB = c9
	goto J
K:
	bk = 2
	w = bk
	l = base.B2i32(c == bk)
	goto L
M:
	if l != 0 {
		y = h
		z = c
		n = w
		A = l
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dc == 0 {
		bq = h
		br = c
		bs = w
		bt = l
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aC <= h {
		y = h
		z = c
		n = w
		A = l
		goto b
	}
	if h < 0 {
		goto X
	}
	x = h
Y:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dd&32 == 0 {
		goto Z
	}
	bn = 2
	de = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aF = *(*int32)(unsafe.Add(a, uint32(de+x<<(uint(bn)%32))))
	if aF == -1 {
		y = x
		z = c
		n = bn
		A = aF
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aG = aF
	aH = df
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dh = *(*int32)(unsafe.Add(a, uint32(aH+x<<2)))
	ae = dh - aG
	af = dg
	aI = aH
	ag = aG
	goto N
X:
	aD = h + aC
	if aD <= 0 {
		y = aD
		z = c
		n = w
		A = l
		goto b
	}
	x = aD
	goto Y
Z:
	bl = 2
	bm = c + 36
	aE = *(*int32)(unsafe.Add(a, uint32(bm+x<<(uint(bl)%32))))
	if aE == -1 {
		y = x
		z = c
		n = bl
		A = aE
		goto b
	}
	aG = aE
	aH = bm + aC<<2
	goto aa
O:
	m.StepsLeft = b - 1
	dj = Fn5975(m, af, ag, ae)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bv = ae
		bw = af
		bx = aI
		by = ag
		bz = 0
		goto h
	}
	bp = dj
	goto P
Q:
	bA = n
	goto g
S:
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = dn
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, aJ, 16887532, 0)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dp = m.G1
	if dp == bu {
		bv = aJ
		bw = br
		bx = bs
		by = bt
		bz = bu
		goto h
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bB = 2
	aK = 0
	dC = m.G1
	if dC == bB {
		goto ab
	}
	i = bB
	d = g
	bC = aK
	bD = aK
ac:
	dL = m.G1
	if dL == 2 {
		goto ad
	}
	aL = aK
ae:
	dS = m.G1
	if dS == 0 {
		goto af
	}
	C = bC
	o = bD
ag:
	dT = m.G1
	if dT == 0 {
		goto ah
	}
	aj = i
	ak = d
	aS = C
	al = o
ai:
	d0 = m.G1
	bI = 0
	if base.B2i32(d0 == bI)|base.B2i32(aL == bI) != 0 {
		goto aj
	}
	bJ = aS
ak:
	E = aj
	F = ak
	p = bJ
	G = al
c:
	d3 = m.G1
	if d3 == 0 {
		goto al
	}
	bK = E
	bL = F
	bM = p
	bN = G
am:
	d4 = m.G1
	if d4 == 0 {
		goto an
	}
	aT = bK
ao:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aL == 1) != 0 {
		goto ap
	}
aq:
	d8 = m.G1
	if d8 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bV = 1
	ei = m.G1
	if ei == bV {
		V = g
		W = T
		X = B
		Y = ac
		Z = bV
		goto a
	}
	U = bU
	goto w
ab:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(ai)))
	dI = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	i = dH
	d = dK
	bC = dI
	bD = dJ
	goto ac
j:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bT
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bP
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bS
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	bU = 0
	goto i
ad:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aL = dR
	goto ae
af:
	bE = 2
	C = bE
	o = base.B2i32(d == bE)
	goto ag
ah:
	if o != 0 {
		E = i
		F = d
		p = C
		G = o
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dU == 0 {
		bK = i
		bL = d
		bM = C
		bN = o
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aM <= i {
		E = i
		F = d
		p = C
		G = o
		goto c
	}
	if i < 0 {
		goto as
	}
	D = i
at:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dV&32 == 0 {
		goto au
	}
	bH = 2
	dW = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aP = *(*int32)(unsafe.Add(a, uint32(dW+D<<(uint(bH)%32))))
	if aP == -1 {
		E = D
		F = d
		p = bH
		G = aP
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aQ = aP
	aR = dX
av:
	dY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aR+D<<2)))
	aj = dZ - aQ
	ak = dY
	aS = aR
	al = aQ
	goto ai
as:
	aN = i + aM
	if aN <= 0 {
		E = aN
		F = d
		p = C
		G = o
		goto c
	}
	D = aN
	goto at
au:
	bF = 2
	bG = d + 36
	aO = *(*int32)(unsafe.Add(a, uint32(bG+D<<(uint(bF)%32))))
	if aO == -1 {
		E = D
		F = d
		p = bF
		G = aO
		goto c
	}
	aQ = aO
	aR = bG + aM<<2
	goto av
aj:
	m.StepsLeft = b - 1
	d1 = Fn5975(m, ak, al, aj)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bP = aj
		bQ = ak
		bR = aS
		bS = al
		bT = 0
		goto j
	}
	bJ = d1
	goto ak
al:
	bU = p
	goto i
an:
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = d5
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2345(m, aT, 16887532, 0)
	a = m.M
	b = m.StepsLeft
	bO = 1
	d7 = m.G1
	if d7 == bO {
		bP = aT
		bQ = bL
		bR = bM
		bS = bN
		bT = bO
		goto j
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aU = 0
	ek = m.G1
	if ek == 2 {
		goto aw
	}
	j = 3
	e = g
	bW = aU
	bX = aU
ax:
	et = m.G1
	if et == 2 {
		goto ay
	}
	aV = aU
az:
	eA = m.G1
	if eA == 0 {
		goto aA
	}
	H = bW
	q = bX
aB:
	eB = m.G1
	if eB == 0 {
		goto aC
	}
	ao = j
	ap = e
	a2 = H
	aq = q
aD:
	eI = m.G1
	b2 = 0
	if base.B2i32(eI == b2)|base.B2i32(aV == b2) != 0 {
		goto aE
	}
	b3 = a2
aF:
	J = ao
	K = ap
	r = b3
	L = aq
d:
	eL = m.G1
	if eL == 0 {
		goto aG
	}
	b4 = J
	b5 = K
	b6 = r
	b7 = L
aH:
	eM = m.G1
	if eM == 0 {
		goto aI
	}
	a3 = b4
aJ:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(aV == 1) != 0 {
		goto aK
	}
aL:
	eQ = m.G1
	if eQ == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e0 = m.G1
	if e0 == 1 {
		V = g
		W = T
		X = B
		Y = U
		Z = 2
		goto a
	}
	s = ce
	goto y
aw:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	eq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	er = *(*int32)(unsafe.Add(a, uint32(an)+12))
	es = *(*int32)(unsafe.Add(a, uint32(an)+4))
	j = ep
	e = es
	bW = eq
	bX = er
	goto ax
l:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cd
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = b9
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cc
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	ce = 0
	goto k
ay:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	aV = ez
	goto az
aA:
	bY = 2
	H = bY
	q = base.B2i32(e == bY)
	goto aB
aC:
	if q != 0 {
		J = j
		K = e
		r = H
		L = q
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if eC == 0 {
		b4 = j
		b5 = e
		b6 = H
		b7 = q
		goto aH
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if aW <= j {
		J = j
		K = e
		r = H
		L = q
		goto d
	}
	if j < 0 {
		goto aN
	}
	I = j
aO:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eD&32 == 0 {
		goto aP
	}
	b1 = 2
	eE = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aZ = *(*int32)(unsafe.Add(a, uint32(eE+I<<(uint(b1)%32))))
	if aZ == -1 {
		J = I
		K = e
		r = b1
		L = aZ
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e+48)))
	a0 = aZ
	a1 = eF
aQ:
	eG = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eH = *(*int32)(unsafe.Add(a, uint32(a1+I<<2)))
	ao = eH - a0
	ap = eG
	a2 = a1
	aq = a0
	goto aD
aN:
	aX = j + aW
	if aX <= 0 {
		J = aX
		K = e
		r = H
		L = q
		goto d
	}
	I = aX
	goto aO
aP:
	bZ = 2
	b0 = e + 36
	aY = *(*int32)(unsafe.Add(a, uint32(b0+I<<(uint(bZ)%32))))
	if aY == -1 {
		J = I
		K = e
		r = bZ
		L = aY
		goto d
	}
	a0 = aY
	a1 = b0 + aW<<2
	goto aQ
aE:
	m.StepsLeft = b - 1
	eJ = Fn5975(m, ap, aq, ao)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		b9 = ao
		ca = ap
		cb = a2
		cc = aq
		cd = 0
		goto l
	}
	b3 = eJ
	goto aF
aG:
	ce = r
	goto k
aI:
	eN = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = eN
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2345(m, a3, 16887532, 0)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eP = m.G1
	if eP == b8 {
		b9 = a3
		ca = b5
		cb = b6
		cc = b7
		cd = b8
		goto l
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a4 = 0
	e2 = m.G1
	if e2 == 2 {
		goto aR
	}
	k = 4
	f = g
	cf = a4
	cg = a4
aS:
	fb = m.G1
	if fb == 2 {
		goto aT
	}
	a5 = a4
aU:
	fi = m.G1
	if fi == 0 {
		goto aV
	}
	N = cf
	t = cg
aW:
	fj = m.G1
	if fj == 0 {
		goto aX
	}
	at = k
	au = f
	bc = N
	av = t
aY:
	fq = m.G1
	cl = 0
	if base.B2i32(fq == cl)|base.B2i32(a5 == cl) != 0 {
		goto aZ
	}
	cm = bc
a0:
	P = at
	Q = au
	u = cm
	R = av
e:
	ft = m.G1
	if ft == 0 {
		goto a1
	}
	cn = P
	co = Q
	cp = u
	cq = R
a2:
	fu = m.G1
	if fu == 0 {
		goto a3
	}
	bd = cn
a4:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(a5 == 1) != 0 {
		goto a5
	}
a6:
	fy = m.G1
	if fy == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fI = m.G1
	if fI == 1 {
		V = g
		W = s
		X = B
		Y = U
		Z = 3
		goto a
	}
	be = cx
	goto A
aR:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 16
	e6 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(as)))
	e8 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = e7
	f = fa
	cf = e8
	cg = e9
	goto aS
n:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = cw
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cs
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cv
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 16
	cx = 0
	goto m
aT:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	a5 = fh
	goto aU
aV:
	ch = 2
	N = ch
	t = base.B2i32(f == ch)
	goto aW
aX:
	if t != 0 {
		P = k
		Q = f
		u = N
		R = t
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if fk == 0 {
		cn = k
		co = f
		cp = N
		cq = t
		goto a2
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if a6 <= k {
		P = k
		Q = f
		u = N
		R = t
		goto e
	}
	if k < 0 {
		goto a8
	}
	O = k
a9:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fl&32 == 0 {
		goto ba
	}
	ck = 2
	fm = *(*int32)(unsafe.Add(a, uint32(f+44)))
	a9 = *(*int32)(unsafe.Add(a, uint32(fm+O<<(uint(ck)%32))))
	if a9 == -1 {
		P = O
		Q = f
		u = ck
		R = a9
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f+48)))
	ba = a9
	bb = fn
bb:
	fo = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fp = *(*int32)(unsafe.Add(a, uint32(bb+O<<2)))
	at = fp - ba
	au = fo
	bc = bb
	av = ba
	goto aY
a8:
	a7 = k + a6
	if a7 <= 0 {
		P = a7
		Q = f
		u = N
		R = t
		goto e
	}
	O = a7
	goto a9
ba:
	ci = 2
	cj = f + 36
	a8 = *(*int32)(unsafe.Add(a, uint32(cj+O<<(uint(ci)%32))))
	if a8 == -1 {
		P = O
		Q = f
		u = ci
		R = a8
		goto e
	}
	ba = a8
	bb = cj + a6<<2
	goto bb
aZ:
	m.StepsLeft = b - 1
	fr = Fn5975(m, au, av, at)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		cs = at
		ct = au
		cu = bc
		cv = av
		cw = 0
		goto n
	}
	cm = fr
	goto a0
a1:
	cx = u
	goto m
a3:
	fv = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = fv
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn2345(m, bd, 16887532, 0)
	a = m.M
	b = m.StepsLeft
	cr = 1
	fx = m.G1
	if fx == cr {
		cs = bd
		ct = co
		cu = cp
		cv = cq
		cw = cr
		goto n
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	fK = Fn437(m, B)
	a = m.M
	b = m.StepsLeft
	cy = 1
	if s == 2 {
		ax = 0
		goto f
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if fL&32 == 0 {
		goto bc
	}
	fM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if cA != 66 {
		cB = cA
		goto o
	}
	ax = 1
f:
	bf = ax
	bg = fK<<(uint(cy)%32) | cy
	goto C
o:
	ax = base.B2i32(cB == 98)
	goto f
bc:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if cz != 66 {
		cB = cz
		goto o
	}
	ax = 1
	goto f
D:
	m.StepsLeft = b - 1
	Fn440(m, ay, be, bg, U, bf)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		V = be
		W = bf
		X = bg
		Y = U
		Z = 4
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return 1
}
func Fn529(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, az, aA, aB, aC, aD, i, aE, aF, aG, aH, aI, w, N, O, j int32
	var k, aJ, aK, aL, aM, aN, aO, aP, x, aQ, aR, y, aS, ag, l, aT int32
	var aU, aV, aW, aX, n, aY, aZ, a0, a1, a2, f, ah, P, ai, g, a3 int32
	var a4, a5, a6, a7, a8, a9, o, ba, bb, aj, ak, z, e, bc, al, bd int32
	var be, c, bf, h, bg, bh, am, an, Q, p, q, bi, A, R, S, bj int32
	var ao, bk, bl, ap, bm, bn, T, bo, aq, bp, U, ar, as, bq, br, bs int32
	var B, C, D, bt, bu, bv, E, F, G, H, I, bw, bx, by, bz, bA int32
	var bB, r, bC, bD, bE, at, bF, d, bG, s, bH, bI, au, av, V, J int32
	var K, bJ, L, W, X, bK, aw, bL, bM, ax, bN, ay, bO, t, bP, Y int32
	var Z, aa, bQ, bR, bS, ab, ac, ad, ae, af, bT, bU, bV, bW, bX, bY int32
	var u, bZ, b0, b1 int32
	v = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	w = l0
	N = l1
	O = v
	j = v
	k = v
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	x = v
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	y = N
k:
	aS = m.G1
	ag = 0
	if base.B2i32(aS == ag)|base.B2i32(x == ag) != 0 {
		goto l
	}
	d = O
m:
	bG = m.G1
	if bG != 0 {
		goto n
	}
	s = d & 3
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	V = s
	J = j
	K = k
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	X = V
s:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(x == 1) != 0 {
		goto t
	}
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	ax = X
w:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	Y = ax
	Z = J
	aa = K
d:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(x == 2) != 0 {
		goto y
	}
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	m.StepsLeft = b
	return
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = aE
	N = aI
	O = aF
	j = aG
	k = aH
	goto g
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = af
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ae
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	m.StepsLeft = b
	return
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	x = aP
	goto i
j:
	aR = base.I32_div_u_s(N+8, int32(9))
	y = aR
	goto k
l:
	l = 0
	aT = m.G1
	if aT == 2 {
		goto B
	}
	f = y
	ah = l
	P = l
	ai = l
	g = l
C:
	a3 = m.G1
	if a3 == 2 {
		goto D
	}
	o = l
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	z = ah
	e = ai
G:
	bc = m.G1
	al = 0
	if base.B2i32(bc == al)|base.B2i32(o == al) != 0 {
		goto H
	}
	c = P
I:
	bf = m.G1
	if bf != 0 {
		goto J
	}
	h = base.B2i32(c == 0)
K:
	bg = m.G1
	if bg == 0 {
		goto L
	}
	Q = h
	p = e
	q = g
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	S = Q
O:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 1) != 0 {
		goto P
	}
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	ap = S
S:
	bm = m.G1
	bn = m.G1
	if bn != 0 {
		goto T
	}
	T = c + 20
	if q&1 != 0 {
		goto U
	}
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	aq = bo
V:
	*(*int32)(unsafe.Add(a, uint32(aq))) = f
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	U = T
	ar = bp & 8
W:
	if ar != 0 {
		goto X
	}
	as = 1
Y:
	if as != 0 {
		goto Z
	}
aa:
	bs = m.G1
	if bs == 0 {
		goto ab
	}
	B = U
	C = p
	D = q
c:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(o == 3) != 0 {
		goto ac
	}
ad:
	bv = m.G1
	if bv == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = m.G1
	if bF == 1 {
		ab = y
		ac = O
		ad = j
		ae = k
		af = 0
		goto b
	}
	d = at
	goto m
B:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = aY
	ah = aZ
	P = a2
	ai = a0
	g = a1
	goto C
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = I
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = H
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	at = 0
	goto e
D:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	o = a9
	goto E
F:
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = 1
	if uint32(f) <= uint32(aj) {
		goto af
	}
	ak = f
ag:
	z = bb
	e = ak<<2 + 16
	goto G
af:
	ak = aj
	goto ag
H:
	m.StepsLeft = b - 1
	bd = Fn2825(m, z, e, 17175504)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		E = z
		F = P
		G = e
		H = g
		I = 0
		goto a
	}
	c = bd
	goto I
J:
	h = z
	goto K
L:
	if h != 0 {
		B = h
		C = e
		D = g
		goto c
	}
	if c&3 != 0 {
		B = h
		C = e
		D = g
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh&31 != 12 {
		B = h
		C = e
		D = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = am & -2
	Q = an
	p = an
	q = am
	goto M
N:
	A = Q
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17175504 {
		ap = A
		goto S
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if R != 0 {
		A = R
		goto ah
	}
	S = R
	goto O
P:
	m.StepsLeft = b - 1
	Fn2371(m, p, 17175504)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bk = m.G1
	if bk == ao {
		E = S
		F = c
		G = p
		H = q
		I = ao
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	U = ap
	ar = f
	goto W
U:
	aq = T
	goto V
X:
	as = bm
	goto Y
Z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 2) != 0 {
		goto ai
	}
aj:
	goto aa
ai:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		E = U
		F = c
		G = p
		H = q
		I = 2
		goto a
	}
	goto aj
ab:
	at = c
	goto e
ac:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16837940)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		E = B
		F = c
		G = C
		H = D
		I = 3
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	s = y
	goto o
p:
	if s != 0 {
		Y = s
		Z = j
		aa = k
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if bI&31 != 12 {
		Y = s
		Z = j
		aa = k
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = au & -2
	V = av
	J = au
	K = av
	goto q
r:
	L = V
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 17175504 {
		ax = L
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if W != 0 {
		L = W
		goto ak
	}
	X = W
	goto s
t:
	m.StepsLeft = b - 1
	Fn2371(m, K, 17175504)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bL = m.G1
	if bL == aw {
		ab = X
		ac = d
		ad = J
		ae = K
		af = aw
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ay = d + 20
	if J&1 == 0 {
		goto al
	}
	t = ay
am:
	bP = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(bP)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	m.StepsLeft = b
	return
al:
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = bO
	goto am
y:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16837940)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ab = Y
		ac = d
		ad = Z
		ae = aa
		af = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn572(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, X, Y, Z, aa, ab, w, ac, ad, ae, c, H, p, af, ag, ah int32
	var ai, aj, ak, al, d, am, an, f, ao, I, ap, J, aq, ar, g, as int32
	var at, q, au, x, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, y int32
	var z, r, K, L, aF, aG, aH, aI, aJ, aK, aL, N, aM, aN, A, O int32
	var aO, aP, aQ, B, C, aR, P, aS, aT, Q, aU, aV, aW, aX, aY, aZ int32
	var a0, i, a1, a2, a3, R, S, a4, e, a5, a6, a7, s, j, a8, a9 int32
	var ba, t, bb, T, D, E, bc, bd, u, be, bf, bg, U, V, W, bh int32
	var bi, F, bj, bk, bl, k, l, n, o, bm, bn, bo, bp, bq, br, G int32
	var bs, bt, bu int32
	v = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	c = l0
	H = v
	p = v
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	d = v
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	f = H
h:
	ao = m.G1
	if f != 0 {
		goto i
	}
	I = 1
j:
	if I != 0 {
		goto k
	}
	T = c
	D = f
	E = p
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	u = T
n:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 3) != 0 {
		goto o
	}
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	U = u
	V = D
	W = E
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	F = U
t:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 4) != 0 {
		goto u
	}
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ac
	H = ae
	p = ad
	goto d
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = o
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = n
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	m.StepsLeft = b
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = al
	goto f
g:
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	f = base.B2i32(an == c)
	goto h
i:
	I = ao
	goto j
k:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(d == J) != 0 {
		goto x
	}
	g = f
y:
	as = m.G1
	if as == 0 {
		goto z
	}
	q = p
A:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
	e = c
C:
	a5 = m.G1
	if a5 == 0 {
		goto D
	}
	s = g
	j = q
E:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	t = s
G:
	bb = m.G1
	if bb == 0 {
		goto H
	}
	T = e
	D = t
	E = j
	goto l
x:
	m.StepsLeft = b - 1
	aq = Fn580(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		k = c
		l = f
		n = p
		o = 0
		goto a
	}
	g = aq
	goto y
z:
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = at
	goto A
B:
	x = 0
	av = m.G1
	if av == 2 {
		goto I
	}
	y = c
	z = q
	r = 17176000
	K = x
	L = x
J:
	aF = m.G1
	if aF == 2 {
		goto K
	}
	N = x
L:
	aM = m.G1
	if aM == 0 {
		goto M
	}
	B = K
	C = L
N:
	aR = m.G1
	P = 0
	if base.B2i32(aR == P)|base.B2i32(N == P) != 0 {
		goto O
	}
	Q = r
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = 1
	a4 = m.G1
	if a4 == S {
		k = c
		l = g
		n = q
		o = S
		goto a
	}
	e = R
	goto C
I:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	y = aA
	z = aB
	r = aC
	K = aE
	L = aD
	goto J
R:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 20
	R = 0
	goto b
K:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	N = aL
	goto L
M:
	aN = m.G0
	A = aN - 16
	m.G0 = A
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = O
	aO = *(*int32)(unsafe.Add(a, uint32(O+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+328)))
	B = aQ
	C = A
	goto N
O:
	m.StepsLeft = b - 1
	aS = Fn2826(m, B, y, z, r)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto R
	}
	Q = aS
	goto P
Q:
	m.G0 = C + 16
	R = Q
	goto b
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = a7
	j = a6
	goto E
F:
	m.StepsLeft = b - 1
	a9 = m.T0[s].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = e
		l = s
		n = j
		o = 2
		goto a
	}
	t = a9
	goto G
H:
	if t != 1 {
		U = e
		V = t
		W = j
		goto r
	}
	m.StepsLeft = b
	return e
m:
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	u = bd
	goto n
o:
	m.StepsLeft = b - 1
	Fn2345(m, u, 16799189, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = u
		l = D
		n = E
		o = 3
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bi = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bi
	goto t
u:
	m.StepsLeft = b - 1
	Fn2345(m, F, 16927100, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		k = F
		l = V
		n = W
		o = 4
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, X, Y, Z, aa, ab, s, ac, ad, ae, d, j, B, af, ag, ah int32
	var ai, aj, ak, al, h, am, an, t, c, C, ao, e, D, u, k, ap int32
	var E, aq, ar, F, v, f, as, l, at, G, au, av, H, i, I, aw int32
	var J, ax, K, ay, az, aA, aB, aC, L, aD, aE, n, N, aF, aG, aH int32
	var aI, aJ, aK, aL, O, aM, aN, o, aO, P, w, aP, aQ, g, aR, Q int32
	var aS, R, aT, aU, aV, aW, aX, aY, S, aZ, a0, a1, T, a2, U, x int32
	var a3, y, V, a4, W, a5, a6, p, q, r, a7, a8, a9, ba, bb, bc int32
	var z, bd, be, bf int32
	A = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	d = l0
	j = l1
	B = l2
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	h = A
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	c = B
	C = A
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	u = d
	k = j
k:
	ap = m.G1
	E = 0
	if base.B2i32(ap == E)|base.B2i32(h == E) != 0 {
		goto l
	}
	F = u
m:
	v = F
	f = k
b:
	as = m.G1
	if as == 0 {
		goto n
	}
	l = v
o:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	av = m.G1
	if av != 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	i = H
	I = base.B2i32(1073741823 < uint32(H))
s:
	aw = m.G1
	if I|aw == 0 {
		goto t
	}
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	U = i
v:
	x = U
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	y = x
	V = f
y:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	a6 = m.G1
	if a6 == 0 {
		goto B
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
	s = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d = ac
	j = ad
	B = ae
	goto e
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = r
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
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
	h = al
	goto g
h:
	an = m.G0
	t = an - 16
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	c = t
	C = base.B2i32(d <= 0)
	goto i
j:
	if C != 0 {
		v = d
		f = j
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if d != 1 {
		y = d
		V = e
		goto y
	}
	D = base.B2i32(e == 2)
	if e == 2 {
		v = D
		f = e
		goto b
	}
	u = D
	k = e
	goto k
l:
	m.StepsLeft = b - 1
	aq = Fn4428(m, 2, k)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		p = u
		q = k
		r = 0
		goto a
	}
	F = aq
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 483
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	l = c + 8
	goto o
p:
	m.StepsLeft = b - 1
	Fn2909(m, 484, l)
	a = m.M
	b = m.StepsLeft
	G = 1
	au = m.G1
	if au == G {
		p = l
		q = f
		r = G
		goto a
	}
	goto q
r:
	i = l
	I = f
	goto s
t:
	J = 1
	x = i<<(uint(J)%32) | J
	goto w
u:
	K = 0
	ay = m.G1
	if ay == 2 {
		goto C
	}
	n = i
	N = K
D:
	aF = m.G1
	if aF == 2 {
		goto E
	}
	O = K
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	o = N
H:
	aO = m.G1
	P = 0
	if base.B2i32(aO == P)|base.B2i32(O == P) != 0 {
		goto I
	}
	g = o
J:
	aR = m.G1
	if aR == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a2 = m.G1
	if a2 == 1 {
		p = i
		q = f
		r = 2
		goto a
	}
	U = T
	goto v
C:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	aE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = aD
	N = aE
	goto D
L:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 8
	T = 0
	goto c
E:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	O = aL
	goto F
G:
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	o = aN
	goto H
I:
	w = 1
	m.StepsLeft = b - 1
	aP = Fn1604(m, o, w, w)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == w {
		goto L
	}
	g = aP
	goto J
K:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q&16384 != 0 {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	R = 1
N:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = R
	T = g
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = Q&-16744449 | 32768
	R = n
	goto N
x:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
z:
	W = 1
	m.StepsLeft = b - 1
	Fn6954(m, y, 0, W)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == W {
		p = y
		q = V
		r = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, U, V, W, X, Y, A, Z, aa, c, e, ab, ac, ad, ae, af int32
	var ag, ah, f, ai, o, aj, B, ak, g, al, C, D, E, p, am, h int32
	var q, an, F, G, ao, ap, r, s, aq, H, ar, as, at, au, av, aw int32
	var ax, I, ay, az, aA, aB, aC, aD, aE, J, aF, aG, i, aH, K, aI int32
	var aJ, t, aK, aL, aM, aN, aO, aP, L, aQ, aR, aS, aT, aU, N, O int32
	var aV, u, aW, d, v, aX, aY, w, aZ, P, x, Q, R, a0, a1, a2 int32
	var j, y, a3, S, a4, a5, k, l, n, a6, a7, a8, a9, ba, bb, T int32
	var bc, bd, be int32
	z = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	c = l0
	e = l1
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	f = z
h:
	ai = m.G1
	if ai != 0 {
		goto i
	}
	o = base.B2i32(c < 0)
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	B = o
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	h = c
	q = e
n:
	an = m.G1
	F = 0
	if base.B2i32(an == F)|base.B2i32(f == F) != 0 {
		goto o
	}
p:
	ap = m.G1
	if ap == 0 {
		goto q
	}
	r = h
	s = q
r:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	u = r
t:
	aW = m.G1
	if aW == 0 {
		goto u
	}
	d = u
	v = s
v:
	aX = m.G1
	aY = m.G1
	if aY != 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w&32768 == 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	P = aZ
y:
	x = w
	Q = base.B2i32(P == 0)
z:
	if Q != 0 {
		goto A
	}
	R = 1
B:
	if R != 0 {
		goto C
	}
D:
	a2 = m.G1
	if a2 == 0 {
		goto E
	}
	j = d
	y = x
b:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = Z
	e = aa
	goto f
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = n
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 8
	m.StepsLeft = b
	return 0
g:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	f = ah
	goto h
i:
	o = z
	goto j
k:
	if o != 0 {
		j = c
		y = e
		goto b
	}
	B = base.B2i32(c == 0)
	goto l
m:
	if B != 0 {
		r = c
		s = e
		goto r
	}
	if c != 1 {
		j = c
		y = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	al = base.B2i32(g == 0)
	if g == 0 {
		p = al
		goto c
	}
	C = g & 3
	if C != 0 {
		p = C
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = base.B2i32(D&31 == 8)
	if D&31 == 8 {
		d = g
		v = E
		goto v
	}
	p = E
c:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	h = am
	q = p
	goto n
o:
	G = 0
	m.StepsLeft = b - 1
	Fn2345(m, h, 16832100, G)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		k = h
		l = q
		n = G
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	H = 0
	ar = m.G1
	if ar == 2 {
		goto I
	}
	I = H
J:
	ay = m.G1
	if ay == 2 {
		goto K
	}
	J = H
L:
	aF = m.G1
	if aF == 0 {
		goto M
	}
	i = I
N:
	aH = m.G1
	K = 0
	if base.B2i32(aH == K)|base.B2i32(J == K) != 0 {
		goto O
	}
	t = i
P:
	aK = m.G1
	if aK == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = 1
	aV = m.G1
	if aV == O {
		k = r
		l = s
		n = O
		goto a
	}
	u = N
	goto t
I:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	I = ax
	goto J
R:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + L
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + L
	N = 0
	goto d
K:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	J = aE
	goto L
M:
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	i = aG
	goto N
O:
	m.StepsLeft = b - 1
	aI = Fn2815(m, i, 8, 40)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto R
	}
	t = aI
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(t+12))) = 2
	N = t
	goto d
u:
	m.StepsLeft = b
	return u
w:
	x = v
	Q = v
	goto z
x:
	P = int32(uint32(w)>>16) & 15
	goto y
A:
	R = aX
	goto B
C:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 2) != 0 {
		goto S
	}
T:
	goto D
S:
	m.StepsLeft = b - 1
	Fn3086(m, d, 492, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		k = d
		l = x
		n = 2
		goto a
	}
	goto T
E:
	m.StepsLeft = b
	return d
F:
	S = 1
	m.StepsLeft = b - 1
	Fn6954(m, j, 0, S)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == S {
		k = j
		l = y
		n = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, B, C, D, E, F, c, G, H, I, J, K, L, N, h, o int32
	var p, q, g, t, u, O, P, Q, R, S, T, U, r, V, W, i int32
	var e, X, v, j, k, s, Y, w, Z, aa, ab, f, ac, ad, x, ae int32
	var l, af, ag, ah, y, ai, z, A, aj, ak, al, am, an, ao, d, ap int32
	var aq, ar int32
	n = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	h = l0
	o = l1
	p = l2
	q = l3
	g = l4
	t = n
	u = n
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	r = n
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	j = p
	k = t
	s = u
i:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)|base.B2i32(r == w) != 0 {
		goto j
	}
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	f = s
m:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	l = j
o:
	af = m.G1
	if af == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 28
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = G
	o = H
	p = I
	q = J
	g = K
	t = N
	u = L
	goto e
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = A
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 28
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
	r = U
	goto g
h:
	W = m.G0
	i = W - 16
	m.G0 = i
	e = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X&32512 != 4608 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if v != 0 {
		e = v
		goto q
	}
b:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	j = i + 12
	k = i
	s = e
	goto i
j:
	m.StepsLeft = b - 1
	Fn884(m, h, j)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		z = s
		A = 0
		goto a
	}
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = ab
	goto m
n:
	m.StepsLeft = b - 1
	ad = Fn768(m, h, o, f, q, g)
	a = m.M
	b = m.StepsLeft
	x = 1
	ae = m.G1
	if ae == x {
		z = f
		A = x
		goto a
	}
	l = ad
	goto o
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag&32767 | ah<<15
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(y)>>8)&127 - 19 {
	case 0, 2:
		goto r
	default:
	}
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return l
r:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y&32767 | ai<<15
	goto c
}
func Fn798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, v, w, x, y, z, c, A, B, C, D, E, F, G, H, I int32
	var f, l, n, o, g, h, i, j, q, J, K, L, N, O, P, Q int32
	var r, R, S, k, T, s, U, V, b, W, t, X, Y, Z, aa, ab int32
	var ac, ad, ae, d, af, ag, ah int32
	var u, ai, aj, ak, al, am, an, ao, ap int64
	p = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	f = l0
	l = l1
	n = l2
	o = l3
	g = l4
	h = l5
	i = l6
	j = l7
	q = p
b:
	J = m.G1
	if J == 2 {
		goto c
	}
	r = p
d:
	R = m.G1
	if R == 0 {
		goto e
	}
	k = q
f:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(r == s) != 0 {
		goto g
	}
	b = k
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
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 36
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = A
	l = B
	n = C
	o = D
	g = E
	h = F
	i = G
	j = H
	q = I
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
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 36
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
	r = Q
	goto d
e:
	S = *(*int32)(unsafe.Add(a, uint32(f)+204))
	k = S
	goto f
g:
	m.StepsLeft = e - 1
	U = Fn4221(m, k, 8, 84)
	a = m.M
	e = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto j
	}
	b = U
	goto h
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = u
	*(*int64)(unsafe.Add(a, uint32(b+12))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2048
	ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	t = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = t + 1
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X&32767 | Y<<15
	ak = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ap
	m.StepsLeft = e
	return b
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, w, x, y, z, A, f, B, C, D, E, F, g, j, e, h int32
	var l, G, H, I, J, K, L, N, p, O, n, P, Q, k, R, q int32
	var S, T, b, U, r, s, V, W, c, X, t, Y, u, Z, aa, ab int32
	var ac, ad, ae, af, i, ag, ah, ai int32
	var v, aj, ak, al int64
	o = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	g = l0
	j = l1
	e = l2
	h = l3
	l = o
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	p = o
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	n = l
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	k = n
i:
	R = m.G1
	q = 0
	if base.B2i32(R == q)|base.B2i32(p == q) != 0 {
		goto j
	}
	b = k
k:
	U = m.G1
	if U == 0 {
		goto l
	}
a:
	Z = m.G1
	if Z == 0 {
		goto m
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
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = B
	j = D
	e = E
	h = F
	l = C
	goto c
n:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 20
	m.StepsLeft = d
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	n = base.B2i32(j == 0)
	goto g
h:
	if n != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+204))
	k = Q
	goto i
j:
	m.StepsLeft = d - 1
	S = Fn4221(m, k, 43, 36)
	a = m.M
	d = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto n
	}
	b = S
	goto k
l:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = v
	*(*int64)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	aj = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ak
	r = *(*int32)(unsafe.Add(a, uint32(g)+208))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = r + s
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W&32767 | V<<15
	c = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	goto a
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if t != 0 {
		goto q
	}
	u = c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	al = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = al
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+28))
	u = Y
	goto r
m:
	m.StepsLeft = d
	return e
}
func Fn944(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aO, aP, aQ, aR, aS, t, aT, aU, aV, aW, d, J, ai, K, aX int32
	var aY, aZ, a0, a1, a2, a3, i, a4, a5, L, u, a6, aj, v, a7, a8 int32
	var a9, ba, bb, w, bc, bd, be, bf, c, j, ak, N, bg, bh, bi, bj int32
	var bk, bl, bm, x, bn, e, bo, bp, al, am, k, l, an, bq, O, ao int32
	var br, ap, bs, bt, bu, aq, bv, ar, P, bw, n, o, bx, as, by, bz int32
	var at, au, av, bA, bB, Q, bC, bD, bE, R, S, T, U, bF, bG, bH int32
	var bI, bJ, bK, y, bL, bM, bN, aw, bO, p, bP, bQ, q, bR, z, bS int32
	var ax, V, ay, bT, az, aA, aB, W, A, X, bU, aC, bV, bW, r, B int32
	var f, bX, bY, aD, Y, aE, bZ, b0, b1, Z, b2, b3, b4, b5, b6, g int32
	var b7, b8, b9, ca, cb, cc, aa, ab, ac, C, aF, aG, cd, ce, cf, cg int32
	var ch, ci, cj, aH, ck, cl, ad, aI, ae, af, cm, aJ, cn, co, aK, cp int32
	var cq, cr, cs, ct, cu, cv, h, cw, cx, cy, aL, cz, ag, cA, aM, ah int32
	var aN, cB, cC, cD, D, E, F, G, H, cE, cF, cG, cH, cI, cJ, I int32
	var cK, cL, cM int32
	s = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	d = l0
	J = s
	ai = s
	K = s
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	i = s
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	u = ai
k:
	a6 = m.G1
	aj = 0
	if base.B2i32(a6 == aj)|base.B2i32(i == aj) != 0 {
		goto l
	}
	p = J
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	q = K
o:
	bR = m.G1
	if bR == 0 {
		goto p
	}
	W = d
	A = p
	X = u
q:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	r = W
	B = A
	f = X
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
w:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ag = r
y:
	cA = m.G1
	if cA == 0 {
		goto z
	}
	aM = ag
	ah = B
	aN = f
A:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	cD = m.G1
	if cD == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = aT
	J = aW
	ai = aU
	K = aV
	goto g
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = H
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(I))) = D
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = G
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	m.StepsLeft = b
	return 0
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	i = a3
	goto i
j:
	a5 = m.G0
	L = a5 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d
	u = L
	goto k
l:
	v = 0
	a7 = m.G1
	if a7 == 2 {
		goto E
	}
	c = d
	j = v
	ak = v
	N = 1
F:
	bg = m.G1
	if bg == 2 {
		goto G
	}
	x = v
H:
	bn = m.G1
	if bn != 0 {
		goto I
	}
	e = base.B2i32(c == 0)
J:
	bo = m.G1
	if bo == 0 {
		goto K
	}
	k = j
	l = e
	an = v
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
N:
	br = m.G1
	ap = 0
	if base.B2i32(br == ap)|base.B2i32(x == ap) != 0 {
		goto O
	}
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	n = k
	o = l
b:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
U:
	bz = m.G1
	if bz == 0 {
		goto V
	}
	at = c
	au = n
	av = o
W:
	bA = m.G1
	if bA == 0 {
		goto X
	}
	Q = at
Y:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(x == 2) != 0 {
		goto Z
	}
aa:
	bE = m.G1
	if bE == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G1
	if bO == 1 {
		D = d
		E = J
		F = u
		G = K
		H = 0
		goto a
	}
	p = aw
	goto m
E:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	be = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c = bc
	j = bf
	ak = be
	N = bd
	goto F
c:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = U
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	aw = 0
	goto d
G:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	x = bm
	goto H
I:
	e = ak
	goto J
K:
	if e != 0 {
		n = j
		o = e
		goto b
	}
	if c&3 != 0 {
		n = j
		o = e
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp&31 != 12 {
		n = j
		o = e
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = al & -2
	k = al
	l = am
	an = am
	goto L
M:
	O = an
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 17275752 {
		goto R
	}
	ao = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if ao != 0 {
		O = ao
		goto ac
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn2371(m, l, 17275752)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		R = c
		S = k
		T = l
		U = 0
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aq = c + 20
	if k&1 != 0 {
		goto ad
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bv
ae:
	P = *(*int32)(unsafe.Add(a, uint32(ar)))
	if N != 0 {
		goto af
	}
ag:
	aw = P
	goto d
ad:
	ar = aq
	goto ae
af:
	bw = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if bw == 0 {
		at = P
		au = k
		av = l
		goto W
	}
	goto ag
T:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16818275)
	a = m.M
	b = m.StepsLeft
	as = 1
	by = m.G1
	if by == as {
		R = c
		S = n
		T = o
		U = as
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bB = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = bB
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16795060, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		R = Q
		S = au
		T = av
		U = 2
		goto c
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+264))
	q = base.B2i32(bQ == 2)
	goto o
p:
	if q != 0 {
		r = d
		B = p
		f = u
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+264))
	bS = m.G0
	ax = 16
	V = bS - ax
	m.G0 = V
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ay
	bT = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	az = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.G0 = V + ax
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = base.B2i32(az == z)
	if az == z {
		aM = aB
		ah = aA
		aN = z
		goto A
	}
	W = aB
	A = aA
	X = z
	goto q
r:
	m.StepsLeft = b - 1
	Fn2345(m, A, 16866065, 0)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bV = m.G1
	if bV == aC {
		D = W
		E = A
		F = X
		G = q
		H = aC
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bY = m.G0
	aD = 16
	Y = bY - aD
	m.G0 = Y
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aE
	bZ = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	m.G0 = Y + aD
	*(*int32)(unsafe.Add(a, uint32(B)+264)) = b0
	goto w
x:
	Z = 0
	b2 = m.G1
	if b2 == 2 {
		goto ah
	}
	aa = 579
	ab = r
	ac = 580
	C = r
	aF = Z
	aG = Z
ai:
	cd = m.G1
	if cd == 2 {
		goto aj
	}
	aH = Z
ak:
	ck = m.G1
	if ck == 0 {
		goto al
	}
	ae = aF
	af = aG
am:
	cm = m.G1
	aJ = 0
	if base.B2i32(cm == aJ)|base.B2i32(aH == aJ) != 0 {
		goto an
	}
	aK = C
ao:
	cp = m.G1
	if cp == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cz = m.G1
	if cz == 1 {
		D = r
		E = B
		F = f
		G = q
		H = 2
		goto a
	}
	ag = aL
	goto y
ah:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aa = b7
	ab = b8
	ac = b9
	C = ca
	aF = cc
	aG = cb
	goto ai
aq:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ae
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 24
	aL = 0
	goto e
aj:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aH = cj
	goto ak
al:
	cl = m.G0
	ad = cl - 16
	m.G0 = ad
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aI
	ae = aI
	af = ad
	goto am
an:
	m.StepsLeft = b - 1
	cn = Fn2501(m, ae, aa, ab, ac, C)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aq
	}
	aK = cn
	goto ao
ap:
	m.G0 = af + 16
	aL = aK
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return ag
B:
	m.StepsLeft = b - 1
	Fn2345(m, ah, 16791317, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		D = aM
		E = ah
		F = aN
		G = q
		H = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ad, ae, af, ag, ah, G, ai, aj, c, H, ak, al, am, an, ao int32
	var ap, aq, e, ar, i, as, y, j, at, I, z, au, J, av, aw, q int32
	var ax, ay, az, aA, aB, r, aC, aD, aE, aF, d, f, k, K, aG, aH int32
	var aI, aJ, aK, aL, aM, A, aN, g, aO, aP, L, N, O, s, t, aQ int32
	var B, P, aR, Q, aS, aT, aU, R, aV, S, u, v, aW, aX, C, aY int32
	var T, aZ, a0, U, V, W, X, a1, a2, a3, a4, a5, a6, w, a7, a8 int32
	var a9, Y, Z, ba, h, bb, bc, bd, l, be, bf, bg, D, bh, bi, x int32
	var bj, bk, bl, aa, ab, bm, bn, E, bo, bp, bq, n, o, p, br, bs int32
	var bt, bu, bv, bw, ac, bx, by, bz int32
	F = 0
	ad = m.G1
	if ad == 2 {
		goto f
	}
	c = l0
	H = F
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	e = F
i:
	ar = m.G1
	if ar != 0 {
		goto j
	}
	i = base.B2i32(c == 0)
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	j = i
m:
	at = m.G1
	if j != 0 {
		goto n
	}
	I = 1
o:
	z = 0
	au = m.G1
	if base.B2i32(au == z)|base.B2i32(e == z) != 0 {
		goto p
	}
	J = z
q:
	if J != 0 {
		goto r
	}
s:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	h = j
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	l = h
b:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	D = l
z:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	x = c
B:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
	aa = x
	ab = D
F:
	bm = m.G1
	if bm == 0 {
		goto G
	}
	E = aa
H:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = ai
	H = aj
	goto g
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = p
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = o
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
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
	e = aq
	goto i
j:
	i = H
	goto k
l:
	if i != 0 {
		l = i
		goto b
	}
	if c&3 != 0 {
		l = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&2048 != 0 {
		l = y
		goto b
	}
	j = base.B2i32(y&16415 != 16389)
	goto m
n:
	I = at
	goto o
p:
	J = I
	goto q
r:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		n = c
		o = j
		p = 0
		goto a
	}
	goto s
t:
	q = 0
	ax = m.G1
	if ax == 2 {
		goto L
	}
	d = c
	f = 17279996
	k = q
	K = q
M:
	aG = m.G1
	if aG == 2 {
		goto N
	}
	A = q
O:
	aN = m.G1
	if aN != 0 {
		goto P
	}
	g = base.B2i32(d == 0)
Q:
	aO = m.G1
	if aO == 0 {
		goto R
	}
	O = q
	s = k
	t = g
S:
	aQ = m.G1
	if aQ == 0 {
		goto T
	}
U:
	aR = m.G1
	Q = 0
	if base.B2i32(aR == Q)|base.B2i32(A == Q) != 0 {
		goto V
	}
W:
	aT = m.G1
	if aT == 0 {
		goto X
	}
Y:
	aU = m.G1
	if aU == 0 {
		goto Z
	}
	u = s
	v = t
c:
	aW = m.G1
	if aW == 0 {
		goto aa
	}
	C = f
ab:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(A == 1) != 0 {
		goto ac
	}
ad:
	a0 = m.G1
	if a0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = 1
	ba = m.G1
	if ba == Z {
		n = c
		o = j
		p = Z
		goto a
	}
	h = Y
	goto u
L:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d = aC
	f = aD
	k = aF
	K = aE
	goto M
e:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = X
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = V
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	Y = 0
	goto d
N:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	A = aM
	goto O
P:
	g = K
	goto Q
R:
	if g != 0 {
		u = k
		v = g
		goto c
	}
	if d&3 != 0 {
		u = k
		v = g
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP&31 != 12 {
		u = k
		v = g
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+16)))
	N = L & -2
	O = N
	s = L
	t = N
	goto S
T:
	B = O
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == B {
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if P != 0 {
		B = P
		goto af
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn2371(m, t, f)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		U = f
		V = s
		W = t
		X = 0
		goto e
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	R = d + 20
	if s&1 != 0 {
		goto ag
	}
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aV
ah:
	Y = S
	goto d
ag:
	S = R
	goto ah
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	C = aX
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2372(m, d, C)
	a = m.M
	b = m.StepsLeft
	T = 1
	aZ = m.G1
	if aZ == T {
		U = C
		V = u
		W = v
		X = T
		goto e
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if h == 0 {
		D = h
		goto z
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bc&1 == 0 {
		aa = c
		ab = h
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd & -65537
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		n = c
		o = l
		p = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bi = *(*int32)(unsafe.Add(a, _consts[11]))
	x = bi
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, x, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		n = x
		o = D
		p = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bn = *(*int32)(unsafe.Add(a, _consts[11]))
	E = bn
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16847221, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = E
		o = ab
		p = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1023(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ad, ae, af, ag, ah, G, ai, aj, c, H, ak, al, am, an, ao int32
	var ap, aq, e, ar, i, as, y, j, at, I, z, au, J, av, aw, q int32
	var ax, ay, az, aA, aB, r, aC, aD, aE, aF, d, f, k, K, aG, aH int32
	var aI, aJ, aK, aL, aM, A, aN, g, aO, aP, L, N, O, s, t, aQ int32
	var B, P, aR, Q, aS, aT, aU, R, aV, S, u, v, aW, aX, C, aY int32
	var T, aZ, a0, U, V, W, X, a1, a2, a3, a4, a5, a6, w, a7, a8 int32
	var a9, Y, Z, ba, h, bb, bc, bd, l, be, bf, bg, D, bh, bi, x int32
	var bj, bk, bl, aa, ab, bm, bn, E, bo, bp, bq, n, o, p, br, bs int32
	var bt, bu, bv, bw, ac, bx, by, bz int32
	F = 0
	ad = m.G1
	if ad == 2 {
		goto f
	}
	c = l0
	H = F
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	e = F
i:
	ar = m.G1
	if ar != 0 {
		goto j
	}
	i = base.B2i32(c == 0)
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	j = i
m:
	at = m.G1
	if j != 0 {
		goto n
	}
	I = 1
o:
	z = 0
	au = m.G1
	if base.B2i32(au == z)|base.B2i32(e == z) != 0 {
		goto p
	}
	J = z
q:
	if J != 0 {
		goto r
	}
s:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	h = j
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	l = h
b:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	D = l
z:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	x = c
B:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
	aa = x
	ab = D
F:
	bm = m.G1
	if bm == 0 {
		goto G
	}
	E = aa
H:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = ai
	H = aj
	goto g
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = p
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = o
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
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
	e = aq
	goto i
j:
	i = H
	goto k
l:
	if i != 0 {
		l = i
		goto b
	}
	if c&3 != 0 {
		l = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&2048 != 0 {
		l = y
		goto b
	}
	j = base.B2i32(y&16415 != 16389)
	goto m
n:
	I = at
	goto o
p:
	J = I
	goto q
r:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		n = c
		o = j
		p = 0
		goto a
	}
	goto s
t:
	q = 0
	ax = m.G1
	if ax == 2 {
		goto L
	}
	d = c
	f = 17279996
	k = q
	K = q
M:
	aG = m.G1
	if aG == 2 {
		goto N
	}
	A = q
O:
	aN = m.G1
	if aN != 0 {
		goto P
	}
	g = base.B2i32(d == 0)
Q:
	aO = m.G1
	if aO == 0 {
		goto R
	}
	O = q
	s = k
	t = g
S:
	aQ = m.G1
	if aQ == 0 {
		goto T
	}
U:
	aR = m.G1
	Q = 0
	if base.B2i32(aR == Q)|base.B2i32(A == Q) != 0 {
		goto V
	}
W:
	aT = m.G1
	if aT == 0 {
		goto X
	}
Y:
	aU = m.G1
	if aU == 0 {
		goto Z
	}
	u = s
	v = t
c:
	aW = m.G1
	if aW == 0 {
		goto aa
	}
	C = f
ab:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(A == 1) != 0 {
		goto ac
	}
ad:
	a0 = m.G1
	if a0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = 1
	ba = m.G1
	if ba == Z {
		n = c
		o = j
		p = Z
		goto a
	}
	h = Y
	goto u
L:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d = aC
	f = aD
	k = aF
	K = aE
	goto M
e:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = X
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = V
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	Y = 0
	goto d
N:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	A = aM
	goto O
P:
	g = K
	goto Q
R:
	if g != 0 {
		u = k
		v = g
		goto c
	}
	if d&3 != 0 {
		u = k
		v = g
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP&31 != 12 {
		u = k
		v = g
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+16)))
	N = L & -2
	O = N
	s = L
	t = N
	goto S
T:
	B = O
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == B {
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if P != 0 {
		B = P
		goto af
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn2371(m, t, f)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		U = f
		V = s
		W = t
		X = 0
		goto e
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	R = d + 20
	if s&1 != 0 {
		goto ag
	}
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aV
ah:
	Y = S
	goto d
ag:
	S = R
	goto ah
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	C = aX
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2372(m, d, C)
	a = m.M
	b = m.StepsLeft
	T = 1
	aZ = m.G1
	if aZ == T {
		U = C
		V = u
		W = v
		X = T
		goto e
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if h == 0 {
		D = h
		goto z
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bc&2 == 0 {
		aa = c
		ab = h
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd & -131073
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		n = c
		o = l
		p = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bi = *(*int32)(unsafe.Add(a, _consts[11]))
	x = bi
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, x, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		n = x
		o = D
		p = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bn = *(*int32)(unsafe.Add(a, _consts[11]))
	E = bn
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16844383, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = E
		o = ab
		p = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1102(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aN, aO, aP, aQ, aR, N, aS, aT, i, O, aU, x, aV, aW, aX int32
	var aY, aZ, a0, a1, y, a2, P, j, a3, a4, a5, a6, a7, k, a8, a9 int32
	var ba, bb, d, f, h, Q, bc, bd, be, bf, bg, bh, bi, z, bj, g int32
	var bk, bl, R, S, T, l, n, bm, A, U, bn, V, bo, bp, bq, W int32
	var br, X, o, p, bs, bt, B, bu, Y, bv, bw, Z, aa, ab, ac, bx int32
	var by, bz, bA, bB, bC, q, bD, bE, bF, ad, bG, c, bH, r, ae, s int32
	var bI, af, bJ, bK, ag, bL, ah, C, D, t, ai, aj, ak, u, al, v int32
	var e, w, E, am, an, F, ao, ap, G, H, aq, ar, as, at, I, au int32
	var av, aw, ax, ay, az, aA, bM, aB, aC, aD, bN, aE, aF, bO, bP, aG int32
	var bQ, bR, bS, bT, bU, bV, bW, aH, bX, J, bY, K, bZ, aI, b0, b1 int32
	var aJ, aK, b2, b3, b4, b5, b6, b7, aL, b8, b9, ca int32
	var aM int64
	L = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	i = l0
	O = L
i:
	aU = m.G1
	if aU != 0 {
		goto j
	}
	x = 2
k:
	aV = m.G1
	if aV == 2 {
		goto l
	}
	y = L
m:
	a2 = m.G1
	P = 0
	if base.B2i32(a2 == P)|base.B2i32(y == P) != 0 {
		goto n
	}
	c = i
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	K = c
q:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(y == 1) != 0 {
		goto r
	}
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aK
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = x
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	m.StepsLeft = b
	return 0
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	aT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i = aS
	O = aT
	goto i
j:
	x = O
	goto k
l:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	y = a1
	goto m
n:
	j = 0
	a3 = m.G1
	if a3 == 2 {
		goto u
	}
	d = i
	f = 17280060
	h = j
	Q = j
v:
	bc = m.G1
	if bc == 2 {
		goto w
	}
	z = j
x:
	bj = m.G1
	if bj != 0 {
		goto y
	}
	g = base.B2i32(d == 0)
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	T = j
	l = h
	n = g
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
D:
	bn = m.G1
	V = 0
	if base.B2i32(bn == V)|base.B2i32(z == V) != 0 {
		goto E
	}
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
H:
	bq = m.G1
	if bq == 0 {
		goto I
	}
	o = l
	p = n
b:
	bs = m.G1
	if bs == 0 {
		goto J
	}
	B = f
K:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(z == 1) != 0 {
		goto L
	}
M:
	bw = m.G1
	if bw == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bG = m.G1
	if bG == 1 {
		aJ = i
		aK = 0
		goto c
	}
	c = ad
	goto o
u:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d = a8
	f = a9
	h = bb
	Q = ba
	goto v
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ac
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aa
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	ad = 0
	goto d
w:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	z = bi
	goto x
y:
	g = Q
	goto z
A:
	if g != 0 {
		o = h
		p = g
		goto b
	}
	if d&3 != 0 {
		o = h
		p = g
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl&31 != 12 {
		o = h
		p = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+16)))
	S = R & -2
	T = S
	l = R
	n = S
	goto B
C:
	A = T
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == A {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if U != 0 {
		A = U
		goto O
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn2371(m, n, f)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		Z = f
		aa = l
		ab = n
		ac = 0
		goto e
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	W = d + 20
	if l&1 != 0 {
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	X = br
Q:
	ad = X
	goto d
P:
	X = W
	goto Q
J:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	B = bt
	goto K
L:
	m.StepsLeft = b - 1
	Fn2372(m, d, B)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bv = m.G1
	if bv == Y {
		Z = B
		aa = o
		ab = p
		ac = Y
		goto e
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == 2 {
		bY = *(*int32)(unsafe.Add(a, _consts[10]))
		K = bY
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae & -2
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bI <= s {
		J = x
		goto f
	}
	af = r + 16
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bJ&32 != 0 {
		goto R
	}
	ag = af
S:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ag+s))))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + ah
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = ae | ah
	C = c + 16
	D = 0
	t = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if t <= D {
		goto g
	}
	ai = t & 3
	aj = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if 4 <= uint32(t) {
		goto T
	}
	ao = D
U:
	ap = ao << 2
	G = ak + ap
	H = ap + aj
	aq = ai
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ar
	*(*int32)(unsafe.Add(a, uint32(H))) = ar
	as = 4
	at = aq - 1
	if at != 0 {
		G = G + as
		H = H + as
		aq = at
		goto V
	}
g:
	I = 1
	au = bL<<(uint(I)%32) | I
	av = 4
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw == 0 {
		goto W
	}
	if av <= aw {
		goto X
	}
	aA = c + 24
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = 16
	m.StepsLeft = b - 1
	aC = Fn8212(m, bM, aB)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC
	aD = c + 28
	bN = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.StepsLeft = b - 1
	aE = Fn8212(m, bN, aB)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
Y:
	*(*int32)(unsafe.Add(a, uint32(C))) = av
X:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = I
	aG = 0
Z:
	if aG != 0 {
		J = au
		goto f
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if bQ == 1 {
		goto aa
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = bV - bW
ab:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aH
	J = au
f:
	m.StepsLeft = b
	return J
R:
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bK
	goto S
T:
	u = 0
	al = D
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u + ak
	e = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	w = u + aj
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	E = 4
	*(*int32)(unsafe.Add(a, uint32(v+E))) = e
	*(*int32)(unsafe.Add(a, uint32(w+E))) = e
	am = 8
	*(*int32)(unsafe.Add(a, uint32(v+am))) = e
	*(*int32)(unsafe.Add(a, uint32(w+am))) = e
	an = 12
	*(*int32)(unsafe.Add(a, uint32(v+an))) = e
	*(*int32)(unsafe.Add(a, uint32(w+an))) = e
	F = al + E
	if t&2147483644 != F {
		u = u + 16
		al = F
		goto ac
	}
	if ai == 0 {
		goto g
	}
	ao = F
	goto U
a:
	aF = c + 24
	bO = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.StepsLeft = b - 1
	Fn8210(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(c+28)))
	m.StepsLeft = b - 1
	Fn8210(m, bP)
	a = m.M
	b = m.StepsLeft
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = aM
	*(*int64)(unsafe.Add(a, uint32(C))) = aM
	aG = -5
	goto Z
W:
	ax = 16
	m.StepsLeft = b - 1
	ay = Fn8209(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ay
	m.StepsLeft = b - 1
	az = Fn8209(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+28))) = az
	if ay == 0 {
		goto a
	}
	if az != 0 {
		goto Y
	}
	goto a
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = bT
	goto ab
r:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16794769, 0)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b0 = m.G1
	if b0 == aI {
		aJ = K
		aK = aI
		goto c
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1125(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aO, aP, aQ, aR, aS, q, aT, aU, aV, aW, e, N, Z, O, aX int32
	var aY, aZ, a0, a1, a2, a3, j, a4, a5, aa, f, a6, ab, r, a7, a8 int32
	var a9, ba, bb, s, bc, bd, be, bf, d, g, k, ac, bg, bh, bi, bj int32
	var bk, bl, bm, P, bn, h, bo, bp, ad, ae, af, t, u, bq, Q, ag int32
	var br, ah, bs, bt, bu, ai, bv, aj, v, w, bw, bx, R, by, ak, bz int32
	var bA, al, am, an, ao, bB, bC, bD, bE, bF, bG, x, bH, bI, bJ, ap int32
	var bK, i, bL, bM, l, bN, bO, aq, bP, bQ, bR, bS, bT, bU, bV, ar int32
	var bW, bX, bY, bZ, b0, b1, b2, as, b3, b4, y, b5, at, b6, b7, S int32
	var b8, b9, ca, cb, cc, cd, au, ce, cf, cg, ch, ci, av, aw, cj, z int32
	var ck, ax, A, B, cl, C, D, cm, n, cn, co, cp, cq, cr, E, cs int32
	var ct, cu, cv, o, ay, az, aA, cw, cx, cy, cz, cA, cB, cC, aB, cD int32
	var cE, T, U, aC, c, V, F, aD, cF, cG, W, cH, aE, cI, cJ, cK int32
	var cL, aF, aG, cM, cN, cO, cP, cQ, cR, cS, G, cT, cU, cV, aH, cW int32
	var aI, cX, cY, aJ, X, aK, cZ, aL, aM, aN, c0, c1, Y, c2, c3, c4 int32
	var H, I, J, K, c5, c6, c7, c8, c9, da, L, db, dc, dd int32
	_ = cI
	p = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	e = l0
	N = p
	Z = p
	O = p
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	j = p
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	f = Z
l:
	a6 = m.G1
	ab = 0
	if base.B2i32(a6 == ab)|base.B2i32(j == ab) != 0 {
		goto m
	}
	i = N
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	l = O
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
r:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	z = e
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	A = i
	B = l
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	C = z
	D = A
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	aI = C
z:
	cX = m.G1
	if cX == 0 {
		goto A
	}
	aJ = aI
B:
	X = aJ
	aK = D
C:
	cZ = m.G1
	if cZ == 0 {
		goto D
	}
	aL = X
	aM = aK
	aN = B
E:
	c0 = m.G1
	if c0 == 0 {
		goto F
	}
	Y = aL
G:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = aT
	N = aW
	Z = aU
	O = aV
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = K
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	m.StepsLeft = b
	return 0
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	j = a3
	goto j
k:
	a5 = m.G0
	aa = a5 - 16
	m.G0 = aa
	f = aa
	goto l
m:
	r = 0
	a7 = m.G1
	if a7 == 2 {
		goto K
	}
	d = e
	g = 17280060
	k = r
	ac = r
L:
	bg = m.G1
	if bg == 2 {
		goto M
	}
	P = r
N:
	bn = m.G1
	if bn != 0 {
		goto O
	}
	h = base.B2i32(d == 0)
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	af = r
	t = k
	u = h
R:
	bq = m.G1
	if bq == 0 {
		goto S
	}
T:
	br = m.G1
	ah = 0
	if base.B2i32(br == ah)|base.B2i32(P == ah) != 0 {
		goto U
	}
V:
	bt = m.G1
	if bt == 0 {
		goto W
	}
X:
	bu = m.G1
	if bu == 0 {
		goto Y
	}
	v = t
	w = u
b:
	bw = m.G1
	if bw == 0 {
		goto Z
	}
	R = g
aa:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(P == 1) != 0 {
		goto ab
	}
ac:
	bA = m.G1
	if bA == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = m.G1
	if bK == 1 {
		H = e
		I = N
		J = O
		K = 0
		goto a
	}
	i = ap
	goto n
K:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d = bc
	g = bd
	k = bf
	ac = be
	goto L
d:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = am
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	ap = 0
	goto c
M:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	P = bm
	goto N
O:
	h = ac
	goto P
Q:
	if h != 0 {
		v = k
		w = h
		goto b
	}
	if d&3 != 0 {
		v = k
		w = h
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if bp&31 != 12 {
		v = k
		w = h
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ae = ad & -2
	af = ae
	t = ad
	u = ae
	goto R
S:
	Q = af
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == Q {
		goto X
	}
	ag = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if ag != 0 {
		Q = ag
		goto ae
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn2371(m, u, g)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		al = g
		am = t
		an = u
		ao = 0
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ai = d + 20
	if t&1 != 0 {
		goto af
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bv
ag:
	ap = aj
	goto c
af:
	aj = ai
	goto ag
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	R = bx
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2372(m, d, R)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bz = m.G1
	if bz == ak {
		al = R
		am = v
		an = w
		ao = ak
		goto d
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l = base.B2i32(bM == 2)
	goto p
q:
	if l != 0 {
		aL = e
		aM = i
		aN = l
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	goto r
s:
	aq = 0
	bP = m.G1
	if bP == 2 {
		goto ah
	}
	ar = aq
ai:
	bW = m.G1
	if bW == 2 {
		goto aj
	}
	as = aq
ak:
	b3 = m.G1
	if b3 == 0 {
		goto al
	}
	y = ar
am:
	b5 = m.G1
	at = 0
	if base.B2i32(b5 == at)|base.B2i32(as == at) != 0 {
		goto an
	}
	S = y
ao:
	b8 = m.G1
	if b8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = 1
	cj = m.G1
	if cj == aw {
		H = e
		I = i
		J = l
		K = aw
		goto a
	}
	z = av
	goto t
ah:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ar = bV
	goto ai
aq:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + au
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = y
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + au
	av = 0
	goto e
aj:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	as = b2
	goto ak
al:
	b4 = *(*int32)(unsafe.Add(a, _consts[9]))
	y = b4
	goto am
an:
	m.StepsLeft = b - 1
	b6 = Fn2815(m, y, 8, 40)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto aq
	}
	S = b6
	goto ao
ap:
	*(*int64)(unsafe.Add(a, uint32(S+12))) = 2
	av = S
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	ax = *(*int32)(unsafe.Add(a, uint32(i)+32))
	A = ax
	B = base.B2i32(ax == 2)
	goto v
w:
	if B != 0 {
		X = z
		aK = A
		goto C
	}
	C = A + 20
	D = f + 8
	goto x
y:
	n = 0
	cn = m.G1
	if cn == 2 {
		goto ar
	}
	o = C
	ay = n
	az = n
	aA = n
as:
	cw = m.G1
	if cw == 2 {
		goto at
	}
	aB = n
au:
	cD = m.G1
	if cD == 0 {
		goto av
	}
	c = ay
	V = az
	F = aA
	aD = n
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	W = o
ay:
	cH = m.G1
	aE = 0
	if base.B2i32(cH == aE)|base.B2i32(aB == aE) != 0 {
		goto az
	}
aA:
	cK = m.G1
	if cK == 0 {
		goto aB
	}
	aF = F
aC:
	aG = aF
aD:
	cM = m.G1
	if cM == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cW = m.G1
	if cW == 1 {
		H = C
		I = D
		J = B
		K = 2
		goto a
	}
	aI = aH
	goto z
ar:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = cs
	ay = ct
	az = cv
	aA = cu
	goto as
aF:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(G))) = W
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = V
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
	aH = 0
	goto f
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aB = cC
	goto au
av:
	cE = m.G0
	T = cE - 32
	m.G0 = T
	U = 0
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = U
	aC = *(*int32)(unsafe.Add(a, uint32(o+68)))
	c = T
	V = aC
	F = U
	aD = base.B2i32(aC == U)
	goto aw
ax:
	if aD != 0 {
		aG = F
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 720
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	cG = *(*int32)(unsafe.Add(a, uint32(o+60)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cG
	W = c + 12
	goto ay
az:
	m.StepsLeft = b - 1
	cI = Fn5834(m, V, 3309, W)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aF
	}
	goto aA
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = cL
	goto aC
aE:
	m.G0 = c + 32
	aH = aG
	goto f
A:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = cY
	goto B
D:
	m.G0 = f + 16
	m.StepsLeft = b
	return X
F:
	c1 = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = c1
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16794769, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		H = Y
		I = aM
		J = aN
		K = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, z, h, i, j, A, k, B, C, l, n, D, o, e, f int32
	var p, q, E, r, F, G, s, H, g, t, d, I, u, J, v, K int32
	var w, L, x, y, N, O, P, Q, R int32
	b = l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if 14 <= c {
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
		h = int32(int64(z) | int64(l3<<(uint(c)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(h)
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + j
		A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(h)
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + j
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
		*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(C)
		l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
		n = int32(uint32(l3&65535) >> (uint(16-l) % 32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(n)
		e = n
		f = l - 13
	} else {
		D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
		o = int32(int64(D) | int64(l3<<(uint(c)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(o)
		e = o
		f = c + 3
	}
	if 9 <= f {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		q = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + q
		E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(p+E))) = uint8(e)
		r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + q
		F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
		*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(G)
	} else {
		if f <= 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
			H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*uint8)(unsafe.Add(a, uint32(s+H))) = uint8(e)
		}
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(g)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(t+I))) = uint8(b)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u + d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 8
	K = int32(uint32(b) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+J))) = uint8(K)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = b ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(w+L))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = int32(uint32(x) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y+N))) = uint8(O)
	if b == g {
	} else {
		if b == 0 {
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			base.MemoryCopy(m, P+Q, l1, b)
		}
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R + b
	return
}
func Fn1261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, am, an, ao, ap, aq, l, ar, as, at, au, c, f, Q, g, av int32
	var aw, ax, ay, az, aA, aB, n, aC, e, aD, aE, R, S, A, o, h int32
	var aF, p, B, C, aG, T, aH, aI, U, aJ, V, W, aK, X, Y, q int32
	var r, s, aL, D, Z, t, aM, E, aN, aO, aP, aQ, aR, F, aS, aT int32
	var aU, i, aa, ab, aV, aW, aX, aY, aZ, a0, a1, ac, a2, ad, a3, u int32
	var v, a4, ae, G, a5, a6, d, a7, H, af, a8, ag, ah, a9, ba, bb int32
	var bc, bd, be, I, bf, bg, bh, ai, aj, bi, ak, al, J, bj, j, w int32
	var x, y, bk, bl, bm, K, L, N, O, P, bn, bo, bp, bq, br, bs int32
	var z, bt, bu, bv int32
	k = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	c = l0
	f = k
	Q = k
	g = k
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	n = k
g:
	aC = m.G1
	if aC != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	A = f
	o = e
	h = g
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	C = A
m:
	aG = m.G1
	T = 0
	if base.B2i32(aG == T)|base.B2i32(n == T) != 0 {
		goto n
	}
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	U = C
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	q = c
	r = U
	s = o
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	t = q
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	ak = r
w:
	al = t
	J = ak
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	j = al
	w = J
	x = s
	y = h
a:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
A:
	bm = m.G1
	if bm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = ar
	f = au
	Q = as
	g = at
	goto e
b:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = P
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = O
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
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
	n = aB
	goto g
h:
	e = Q
	goto i
j:
	if e != 0 {
		j = c
		w = f
		x = e
		y = g
		goto a
	}
	if c&3 != 0 {
		j = c
		w = f
		x = e
		y = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE&31 != 12 {
		j = c
		w = f
		x = e
		y = g
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = R & -2
	A = S
	o = S
	h = R
	goto k
l:
	p = A
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17887224 {
		U = p
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if B != 0 {
		p = B
		goto C
	}
	C = B
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, o, 17887224)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		K = c
		L = C
		N = o
		O = h
		P = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = c + 20
	W = 1
	if h&W != 0 {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	X = aK
E:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	q = Y
	r = W
	s = base.B2i32(Y == 2)
	goto s
D:
	X = V
	goto E
t:
	if s != 0 {
		al = q
		J = r
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if !(0 <= D+1073741824) {
		t = D
		goto u
	}
	Z = 1
	m.StepsLeft = b
	return D<<(uint(Z)%32) | Z
v:
	E = 0
	aN = m.G1
	if aN == 2 {
		goto F
	}
	i = t
	aa = E
	ab = E
G:
	aV = m.G1
	if aV == 2 {
		goto H
	}
	ac = E
I:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	u = aa
	v = ab
K:
	a4 = m.G1
	ae = 0
	if base.B2i32(a4 == ae)|base.B2i32(ac == ae) != 0 {
		goto L
	}
	d = u
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 1
	bi = m.G1
	if bi == aj {
		K = t
		L = r
		N = s
		O = h
		P = aj
		goto b
	}
	ak = ai
	goto w
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	i = aS
	aa = aT
	ab = aU
	goto G
O:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
	ai = 0
	goto c
H:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ac = a1
	goto I
J:
	ad = i >> 31
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	u = a3
	v = ad ^ i - ad
	goto K
L:
	G = 1
	m.StepsLeft = b - 1
	a5 = Fn1604(m, u, G, G)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == G {
		goto O
	}
	d = a5
	goto M
N:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H&16384 != 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = v
	ag = H
	ah = 1
Q:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ah
	if i < 0 {
		goto R
	}
S:
	ai = d
	goto c
P:
	af = H&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	ag = af
	ah = v
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = ag & -8193
	goto S
y:
	m.StepsLeft = b
	return J
z:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16834528)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		K = j
		L = w
		N = x
		O = y
		P = 2
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, J, K, L, N, O, t, P, Q, R, c, h, y, S, T, U int32
	var V, W, X, Y, i, Z, d, aa, ab, z, A, B, e, f, ac, u int32
	var C, ad, D, ae, af, ag, E, ah, n, ai, o, aj, ak, F, al, v int32
	var am, g, j, k, an, ao, ap, G, H, I, aq, ar, w, as, at, au int32
	var p, q, r, s, av, aw, ax, ay, az, aA, x, aB, aC, aD int32
	l = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	h = l
	y = l
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	i = l
f:
	Z = m.G1
	if Z != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	B = l
	e = h
	f = d
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
l:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(i == D) != 0 {
		goto m
	}
n:
	af = m.G1
	if af == 0 {
		goto o
	}
p:
	ag = m.G1
	if ag == 0 {
		goto q
	}
	o = c
r:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	v = o
t:
	am = m.G1
	if am == 0 {
		goto u
	}
	g = v
	j = e
	k = f
b:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	ap = m.G1
	if ap == 0 {
		goto x
	}
	G = g
	H = j
	I = k
y:
	aq = m.G1
	if aq == 0 {
		goto z
	}
	w = G
A:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	au = m.G1
	if au == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	R = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = P
	h = R
	y = Q
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = s
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 12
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
	i = Y
	goto f
g:
	d = y
	goto h
i:
	if d != 0 {
		g = c
		j = h
		k = d
		goto b
	}
	if c&3 != 0 {
		g = c
		j = h
		k = d
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&31 != 12 {
		g = c
		j = h
		k = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = z & -2
	B = A
	e = z
	f = A
	goto j
k:
	u = B
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17887224 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if C != 0 {
		u = C
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17887224)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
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
	E = c + 20
	if e&1 == 0 {
		goto F
	}
	n = E
G:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ai&64 != 0 {
		G = n
		H = e
		I = f
		goto y
	}
	o = n
	goto r
F:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	n = ah
	goto G
s:
	m.StepsLeft = b - 1
	ak = Fn1346(m, o)
	a = m.M
	b = m.StepsLeft
	F = 1
	al = m.G1
	if al == F {
		p = o
		q = e
		r = f
		s = F
		goto a
	}
	v = ak
	goto t
u:
	m.StepsLeft = b
	return v
v:
	m.StepsLeft = b - 1
	Fn2372(m, g, 16834528)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = g
		q = j
		r = k
		s = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
	w = ar
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, w, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		p = w
		q = H
		r = I
		s = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1391(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, w, x, y, z, A, r, B, C, c, s, D, E, F, G, H int32
	var I, J, d, K, L, h, N, t, O, P, Q, i, R, u, S, T int32
	var U, j, V, W, X, Y, k, Z, aa, ab, ac, l, ad, ae, af, ag int32
	var n, ah, ai, aj, ak, o, al, am, an, ao, p, ap, aq, e, f, g int32
	var ar, as, at, au, av, aw, v, ax, ay, az int32
	q = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	c = l0
	s = q
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	d = q
f:
	K = m.G1
	if K == 0 {
		goto g
	}
	h = s
h:
	N = m.G1
	t = 0
	if base.B2i32(N == t)|base.B2i32(d == t) != 0 {
		goto i
	}
j:
	P = m.G1
	if P == 0 {
		goto k
	}
	i = h
l:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
n:
	T = m.G1
	if T == 0 {
		goto o
	}
	j = i
p:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
r:
	X = m.G1
	if X == 0 {
		goto s
	}
	k = j
t:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	ab = m.G1
	if ab == 0 {
		goto w
	}
	l = k
x:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
z:
	af = m.G1
	if af == 0 {
		goto A
	}
	n = l
B:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
D:
	aj = m.G1
	if aj == 0 {
		goto E
	}
	o = n
F:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
H:
	an = m.G1
	if an == 0 {
		goto I
	}
	p = c
J:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(d == 7) != 0 {
		goto K
	}
b:
	m.StepsLeft = b
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = B
	s = C
	goto d
a:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = g
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 8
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
	d = J
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	h = L
	goto h
i:
	m.StepsLeft = b - 1
	Fn2866(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = Q
	goto l
m:
	m.StepsLeft = b - 1
	Fn2866(m, i)
	a = m.M
	b = m.StepsLeft
	u = 1
	S = m.G1
	if S == u {
		e = c
		f = i
		g = u
		goto a
	}
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)+108))
	j = U
	goto p
q:
	m.StepsLeft = b - 1
	Fn2866(m, j)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto r
s:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = Y
	goto t
u:
	m.StepsLeft = b - 1
	Fn2866(m, k)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		e = c
		f = k
		g = 3
		goto a
	}
	goto v
w:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = ac
	goto x
y:
	m.StepsLeft = b - 1
	Fn2866(m, l)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		e = c
		f = l
		g = 4
		goto a
	}
	goto z
A:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = ag
	goto B
C:
	m.StepsLeft = b - 1
	Fn2866(m, n)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		e = c
		f = n
		g = 5
		goto a
	}
	goto D
E:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+144))
	o = ak
	goto F
G:
	m.StepsLeft = b - 1
	Fn2866(m, o)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		e = c
		f = o
		g = 6
		goto a
	}
	goto H
I:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+148))
	p = ao
	goto J
K:
	m.StepsLeft = b - 1
	Fn2866(m, p)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		e = p
		f = o
		g = 7
		goto a
	}
	goto b
	goto b
}
func Fn1421(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, D, E, F, G, H, i, I, J, K, c, j, o, L, N, O int32
	var P, Q, R, S, p, T, U, q, e, V, r, s, W, X, d, Y int32
	var Z, aa, k, t, l, u, v, w, x, y, f, z, A, B, C, ab int32
	var ac, ad, ae, af, ag, n, ah, ai, aj int32
	var g int64
	h = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	j = h
	o = h
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	p = h
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	e = o
g:
	V = m.G1
	r = 0
	if base.B2i32(V == r)|base.B2i32(p == r) != 0 {
		goto h
	}
	d = j
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = I
	j = K
	o = J
	goto c
k:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = s
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 12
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
	p = S
	goto e
f:
	U = m.G0
	q = U - 16
	m.G0 = q
	e = q
	goto g
h:
	s = 0
	m.StepsLeft = b - 1
	W = Fn1414(m, s, c)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto k
	}
	d = W
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Z&32 != 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+20)))
	k = aa
m:
	if c == 0 {
		goto a
	}
	t = c & 7
	if t == 0 {
		goto n
	}
	l = k
	u = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	v = l + 4
	w = u - 1
	if w != 0 {
		l = v
		u = w
		goto o
	}
	x = v
	y = c & -8
p:
	if uint32(c) < 8 {
		goto a
	}
	f = x
	z = y
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 8589934594
	*(*int64)(unsafe.Add(a, uint32(f))) = g
	*(*int64)(unsafe.Add(a, uint32(f+24))) = g
	*(*int64)(unsafe.Add(a, uint32(f+16))) = g
	A = 8
	*(*int64)(unsafe.Add(a, uint32(f+A))) = g
	B = z - A
	if B != 0 {
		f = f + 32
		z = B
		goto q
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&8192 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c
s:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
l:
	k = d + 12
	goto m
n:
	x = k
	y = c
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = C&-4161537 | c<<15
	goto s
}
func Fn1577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, S, i, T, U, V, W, u, j, c, e, X, Y int32
	var Z, aa, ab, ac, ad, g, ae, x, af, ag, k, ah, y, ai, aj, d int32
	var ak, al, z, am, an, l, A, B, f, n, h, ao, ap, o, aq, ar int32
	var as, C, at, D, au, E, v, av, F, aw, G, ax, ay, az, aA, aB int32
	var aC, aD, H, aE, aF, aG, aH, aI, aJ, aK, I, aL, aM, J, K, w int32
	var aN, L, aO, aP, aQ, aR, aS, aT, aU, N, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, p, q, r, s, a3, a4, a5, a6, a7, a8, t, a9, ba, bb int32
	O = m.G1
	if O == 2 {
		goto c
	}
	u = l0
	j = l1
	c = l2
	e = l3
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	g = 0
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	x = base.B2i32(c < 2)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	k = u
j:
	ah = m.G1
	y = 0
	if base.B2i32(ah == y)|base.B2i32(g == y) != 0 {
		goto k
	}
	d = k
l:
	ak = m.G1
	if ak|e == 0 {
		f = d
		n = c
		h = e
		goto b
	}
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto m
	}
n:
	an = m.G1
	if an == 0 {
		goto o
	}
	B = e
p:
	f = d
	n = c
	h = B
b:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	o = n
r:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	C = f
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	v = C
v:
	av = m.G1
	if v != 0 {
		goto w
	}
	F = 1
x:
	if F != 0 {
		goto y
	}
z:
	a2 = m.G1
	if a2 == 0 {
		goto A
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
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = T
	j = U
	c = V
	e = W
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = s
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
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
	g = ad
	goto f
g:
	x = l4
	goto h
i:
	if x != 0 {
		f = u
		n = c
		h = e
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[16]))
	k = ag
	goto j
k:
	m.StepsLeft = b - 1
	ai = Fn1414(m, k, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		p = k
		q = c
		r = e
		s = 0
		goto a
	}
	d = ai
	goto l
m:
	m.StepsLeft = b - 1
	Fn1418(m, d, 0, c, e, d)
	a = m.M
	b = m.StepsLeft
	z = 1
	am = m.G1
	if am == z {
		p = d
		q = c
		r = e
		s = z
		goto a
	}
	goto n
o:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = c
		B = l
		goto p
	}
	A = l&-4161537 | c<<15
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	f = d
	n = A
	h = l
	goto b
q:
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	o = ap
	goto r
s:
	m.StepsLeft = b - 1
	ar = Fn1428(m, o, f)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		p = f
		q = o
		r = h
		s = 2
		goto a
	}
	C = ar
	goto t
u:
	D = j + 12
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	E = au - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	v = E
	goto v
w:
	F = av
	goto x
y:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	goto z
B:
	G = 0
	ax = m.G1
	if ax == 2 {
		goto E
	}
	H = G
F:
	aE = m.G1
	if aE == 2 {
		goto G
	}
	I = G
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	w = H
J:
	aN = m.G1
	L = 0
	if base.B2i32(aN == L)|base.B2i32(I == L) != 0 {
		goto K
	}
L:
	aP = m.G1
	if aP == 0 {
		goto M
	}
N:
	a0 = m.G1
	if a0 == 1 {
		p = v
		q = o
		r = h
		s = 3
		goto a
	}
	goto C
E:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	H = aD
	goto F
O:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + N
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = w
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + N
	goto N
G:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	I = aK
	goto H
I:
	aM = m.G0
	J = aM - 16
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	w = K
	goto J
K:
	m.StepsLeft = b - 1
	Fn7207(m, w, 2)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b
	return 2
}
func Fn1760(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ai, aj, ak, al, am, k, an, ao, ap, aq, d, H, I, J, ar int32
	var as, at, au, av, aw, ax, h, ay, K, az, aA, l, g, i, aB, L int32
	var N, aC, aD, c, aE, n, aF, aG, aH, aI, aJ, x, aK, aL, aM, e int32
	var y, z, aN, aO, aP, aQ, aR, aS, aT, A, aU, O, aV, aW, f, aX int32
	var B, aY, C, P, Q, R, S, T, U, V, W, o, X, aZ, D, a0 int32
	var a1, Y, a2, a3, Z, aa, ab, ac, a4, a5, a6, a7, a8, a9, E, ba int32
	var bb, bc, ad, ae, bd, p, be, bf, bg, bh, bi, F, bj, bk, af, bl int32
	var ag, q, G, bm, bn, bo, r, s, t, u, v, bp, bq, br, bs, bt int32
	var bu, w, bv, bw, bx int32
	var ah int64
	j = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	d = l0
	H = j
	I = j
	J = j
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	h = j
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	l = H
	g = I
	i = J
k:
	aB = m.G1
	L = 0
	if base.B2i32(aB == L)|base.B2i32(h == L) != 0 {
		goto l
	}
	c = l
m:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	p = i
o:
	be = m.G1
	if be == 0 {
		goto p
	}
q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	F = g
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	G = d
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
a:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = an
	H = aq
	I = ao
	J = ap
	goto g
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = v
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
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
	h = ax
	goto i
j:
	K = d + 94
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
	l = aA
	g = K
	i = int32(uint32(az&32) >> 5)
	goto k
l:
	N = 0
	m.StepsLeft = b - 1
	aC = Fn1756(m, 2, l, N, i)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		r = d
		s = l
		t = g
		u = i
		v = N
		goto b
	}
	c = aC
	goto m
n:
	n = 0
	aF = m.G1
	if aF == 2 {
		goto z
	}
	e = n
	y = n
	z = n
A:
	aN = m.G1
	if aN == 2 {
		goto B
	}
	A = n
C:
	aU = m.G1
	O = 0
	if base.B2i32(aU == O)|base.B2i32(A == O) != 0 {
		goto D
	}
	f = z
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	B = y
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	o = e
	X = B
I:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(A == 1) != 0 {
		goto J
	}
	Y = o
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
c:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = 1
	bd = m.G1
	if bd == ae {
		r = d
		s = c
		t = g
		u = i
		v = ae
		goto b
	}
	p = ad
	goto o
z:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e = aK
	y = aL
	z = aM
	goto A
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ac
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ab
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	ad = 0
	goto d
B:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	A = aT
	goto C
D:
	m.StepsLeft = b - 1
	aV = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		Z = e
		aa = y
		ab = z
		ac = 0
		goto e
	}
	f = aV
	goto E
F:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	B = base.B2i32(e <= 0)
	goto G
H:
	if B != 0 {
		goto c
	}
	C = 2
	P = 3
	Q = int32(uint32(e) >> (uint(P) % 32))
	R = Q | int32(uint32(int32(uint32(e)>>(uint(C)%32))|e|Q)>>(uint(C)%32))
	S = 4
	T = R | int32(uint32(R)>>(uint(S)%32))
	U = T | int32(uint32(T)>>8)
	V = int32(uint32(U) >> 16)
	W = (U|V)<<(uint(C)%32) + S
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	o = W << (uint(P) % 32)
	X = V
	goto I
J:
	D = 1
	m.StepsLeft = b - 1
	a0 = Fn2827(m, D, o)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == D {
		Z = o
		aa = X
		ab = f
		ac = D
		goto e
	}
	Y = a0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	goto c
M:
	ad = f
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = p
	goto q
r:
	m.StepsLeft = b - 1
	Fn1755(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		r = d
		s = c
		t = g
		u = p
		v = 2
		goto b
	}
	goto s
t:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	F = base.B2i32(bi&32 == 0)
	goto u
v:
	if F != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&65536 != 0 {
		goto N
	}
	af = 96
O:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl&65536 != 0 {
		goto P
	}
	ag = 96
Q:
	q = *(*int32)(unsafe.Add(a, uint32(ag+d)))
	*(*int32)(unsafe.Add(a, uint32(c+af))) = q
	if q == 0 {
		goto a
	}
	if q&3 != 0 {
		goto a
	}
	G = q
	goto w
N:
	af = 104
	goto O
P:
	ag = 104
	goto Q
x:
	m.StepsLeft = b - 1
	Fn2819(m, c, G)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		r = G
		s = c
		t = F
		u = p
		v = 3
		goto b
	}
	goto a
y:
	m.StepsLeft = b
	return c
}
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, R, S, T, U, V, e, W, X, Y, Z, aa, ab, x, c, g int32
	var y, z, A, ac, ad, ae, af, ag, ah, ai, h, aj, I, ak, al, d int32
	var am, J, K, i, j, an, ao, p, ap, L, aq, q, ar, N, k, l int32
	var as, at, r, au, av, B, aw, ax, C, ay, az, aA, aB, aC, aD, D int32
	var aE, aF, aG, E, n, F, aH, aI, aJ, aK, aL, aM, aN, O, aO, P int32
	var G, aP, Q, aQ, aR, aS, aT, aU, aV, aW, aX, H, aY, aZ, a0, a1 int32
	var a2, s, t, u, v, w, a3, a4, a5, a6, a7, a8, f, a9, ba, bb int32
	var bc, bd int64
	o = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	x = l0
	c = l1
	g = l2
	y = o
	z = o
	A = o
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	h = o
h:
	aj = m.G1
	I = 0
	if base.B2i32(aj == I)|base.B2i32(h == I) != 0 {
		goto i
	}
	d = y
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	i = z
	j = A
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	p = j
n:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	q = p
b:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	k = c
	l = i
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	r = l
t:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	B = r
c:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	C = k
x:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
z:
	a2 = m.G1
	if a2 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = W
	c = X
	g = Y
	y = ab
	z = Z
	A = aa
	goto f
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = w
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
	m.StepsLeft = b
	return 0
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	h = ai
	goto h
i:
	m.StepsLeft = b - 1
	ak = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		s = c
		t = y
		u = z
		v = A
		w = 0
		goto a
	}
	d = ak
	goto j
k:
	J = c + 8
	bc = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	i = K
	j = base.B2i32(K == 0)
	goto l
m:
	if j != 0 {
		q = j
		goto b
	}
	if i&3 != 0 {
		q = j
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	p = ao
	goto n
o:
	m.StepsLeft = b - 1
	Fn2819(m, p, i)
	a = m.M
	b = m.StepsLeft
	L = 1
	aq = m.G1
	if aq == L {
		s = c
		t = d
		u = i
		v = p
		w = L
		goto a
	}
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = N
	l = base.B2i32(N == 0)
	goto r
s:
	if l != 0 {
		B = l
		goto c
	}
	if k&3 != 0 {
		B = l
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	r = at
	goto t
u:
	m.StepsLeft = b - 1
	Fn2819(m, r, k)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		s = k
		t = d
		u = r
		v = q
		w = 2
		goto a
	}
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	C = ax
	goto x
y:
	az = m.G1
	if az == 2 {
		goto B
	}
	E = C
	n = x
	F = d
C:
	aH = m.G1
	if aH == 2 {
		goto D
	}
	O = 0
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
	G = n
G:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(O == Q) != 0 {
		goto H
	}
I:
	aR = m.G1
	if aR == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = m.G1
	if a1 == 1 {
		s = C
		t = d
		u = B
		v = q
		w = 3
		goto a
	}
	goto z
B:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = aE
	n = aF
	F = aG
	goto C
J:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	goto d
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	O = aN
	goto E
F:
	if 174 < uint32(n) {
		goto K
	}
	P = n
L:
	G = P
	goto G
K:
	P = int32(uint32(n) >> 4)
	goto L
H:
	m.StepsLeft = b - 1
	Fn6329(m, E, G, F)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto J
	}
	goto I
A:
	m.StepsLeft = b
	return 0
}
func Fn1776(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a6, a7, a8, a9, ba, F, bb, bc, bd, c, ad, ae, be, bf, bg int32
	var bh, bi, bj, bk, f, bl, bm, G, h, bn, p, bo, af, H, bp, bq int32
	var br, bs, bt, ag, bu, bv, ah, ai, bw, bx, by, bz, bA, bB, bC, aj int32
	var bD, bE, ak, bF, q, r, bG, bH, al, s, bI, am, bJ, bK, an, I int32
	var bL, bM, bN, bO, bP, bQ, bR, ao, bS, bT, bU, ap, bV, t, bW, aq int32
	var i, J, bX, K, bY, bZ, b0, b1, b2, ar, b3, b4, as, at, b5, b6 int32
	var b7, b8, b9, ca, cb, au, cc, cd, av, ce, u, v, cf, cg, aw, w int32
	var ch, ax, ci, cj, ay, L, ck, cl, cm, cn, co, cp, cq, az, cr, cs int32
	var ct, aA, aB, cu, N, cv, O, P, cw, Q, cx, cy, cz, cA, cB, aC int32
	var cC, cD, aD, aE, cE, cF, cG, cH, cI, cJ, cK, aF, cL, cM, aG, cN int32
	var x, y, cO, cP, aH, z, cQ, aI, cR, cS, aJ, R, cT, cU, cV, cW int32
	var cX, cY, cZ, aK, c0, c1, c2, aL, c3, S, c4, c5, aM, j, g, c6 int32
	var A, c7, aN, c8, c9, B, da, T, db, C, dc, dd, de, df, dg, U int32
	var dh, di, dj, d, V, W, dk, dl, dm, dn, do, dp, dq, X, dr, aO int32
	var ds, dt, e, du, Y, dv, Z, aP, aQ, aR, aS, aT, aU, aV, aW, D int32
	var aX, dw, aa, dx, dy, aY, dz, dA, aZ, a0, a1, a2, dB, dC, dD, dE int32
	var dF, dG, ab, dH, dI, dJ, a3, dK, a4, dL, k, l, n, o, dM, dN int32
	var dO, dP, dQ, dR, ac, dS, dT, dU int32
	var a5 int64
	E = 0
	a6 = m.G1
	if a6 == 2 {
		goto l
	}
	c = l0
	ad = E
	ae = E
m:
	be = m.G1
	if be == 2 {
		goto n
	}
	f = E
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	G = ad
	h = ae
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	p = G
s:
	bo = m.G1
	af = 0
	if base.B2i32(bo == af)|base.B2i32(f == af) != 0 {
		goto t
	}
	t = h
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	i = p
	J = t
w:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	N = J
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
	P = N
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	S = i
C:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	aM = S
E:
	j = aM
	g = P
b:
	c6 = m.G1
	if c6 != 0 {
		goto F
	}
	A = j & 1
G:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	B = A
I:
	da = m.G1
	if da != 0 {
		goto J
	}
	T = B + 32
K:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a4 = g
M:
	dL = m.G1
	if dL == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = bb
	ad = bc
	ae = bd
	goto m
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = o
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = k
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = n
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	m.StepsLeft = b
	return 0
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	f = bk
	goto o
p:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	G = 0
	h = base.B2i32(bm != 1)
	goto q
r:
	if h != 0 {
		j = G
		g = h
		goto b
	}
	p = 0
	goto s
t:
	H = 0
	bp = m.G1
	if bp == 2 {
		goto O
	}
	ah = H
	ai = H
P:
	bw = m.G1
	if bw == 2 {
		goto Q
	}
	aj = H
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	q = ah
	r = ai
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	s = q
V:
	bI = m.G1
	am = 0
	if base.B2i32(bI == am)|base.B2i32(aj == am) != 0 {
		goto W
	}
	an = s
X:
	I = an
c:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		k = c
		l = p
		n = h
		o = 0
		goto a
	}
	t = ap
	goto u
O:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(ag)))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bu
	ai = bv
	goto P
Z:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = s
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = r
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	ap = 0
	goto d
Q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aj = bC
	goto R
S:
	bE = m.G0
	ak = bE - 16
	m.G0 = ak
	bF = *(*int32)(unsafe.Add(a, _consts[19]))
	q = bF
	r = ak
	goto T
U:
	if q == 0 {
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, _consts[20]))
	if bH == 0 {
		I = q
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = al
	s = al
	goto V
aa:
	I = 18637072
	goto c
W:
	m.StepsLeft = b - 1
	bJ = Fn7216(m, s)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto Z
	}
	an = bJ
	goto X
Y:
	m.G0 = r + 16
	ap = I
	goto d
v:
	aq = base.B2i32(t == 0)
	if t == 0 {
		j = p
		g = aq
		goto b
	}
	i = 0
	J = aq
	goto w
x:
	K = 0
	bY = m.G1
	if bY == 2 {
		goto ab
	}
	as = K
	at = K
ac:
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	au = K
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	u = as
	v = at
ag:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
	w = u
ai:
	ch = m.G1
	ax = 0
	if base.B2i32(ch == ax)|base.B2i32(au == ax) != 0 {
		goto aj
	}
	ay = w
ak:
	L = ay
e:
	ck = m.G1
	if ck == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = 1
	cu = m.G1
	if cu == aB {
		k = c
		l = i
		n = J
		o = aB
		goto a
	}
	N = aA
	goto y
ab:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = b3
	at = b4
	goto ac
am:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(az))) = w
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = v
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aA = 0
	goto f
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	au = cb
	goto ae
af:
	cd = m.G0
	av = cd - 16
	m.G0 = av
	ce = *(*int32)(unsafe.Add(a, _consts[19]))
	u = ce
	v = av
	goto ag
ah:
	if u == 0 {
		goto an
	}
	cg = *(*int32)(unsafe.Add(a, _consts[20]))
	if cg == 0 {
		L = u
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aw
	w = aw
	goto ai
an:
	L = 18637072
	goto e
aj:
	m.StepsLeft = b - 1
	ci = Fn7216(m, w)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto am
	}
	ay = ci
	goto ak
al:
	m.G0 = v + 16
	aA = L
	goto f
z:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+72))))
	if O != 0 {
		j = i
		g = O
		goto b
	}
	P = O
	goto A
B:
	Q = 0
	cx = m.G1
	if cx == 2 {
		goto ao
	}
	aD = Q
	aE = Q
ap:
	cE = m.G1
	if cE == 2 {
		goto aq
	}
	aF = Q
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	x = aD
	y = aE
at:
	cO = m.G1
	if cO == 0 {
		goto au
	}
	z = x
av:
	cQ = m.G1
	aI = 0
	if base.B2i32(cQ == aI)|base.B2i32(aF == aI) != 0 {
		goto aw
	}
	aJ = z
ax:
	R = aJ
g:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c3 = m.G1
	if c3 == 1 {
		k = c
		l = i
		n = P
		o = 2
		goto a
	}
	S = aL
	goto C
ao:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = cC
	aE = cD
	goto ap
az:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = z
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = y
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	aL = 0
	goto h
aq:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aF = cK
	goto ar
as:
	cM = m.G0
	aG = cM - 16
	m.G0 = aG
	cN = *(*int32)(unsafe.Add(a, _consts[19]))
	x = cN
	y = aG
	goto at
au:
	if x == 0 {
		goto aA
	}
	cP = *(*int32)(unsafe.Add(a, _consts[20]))
	if cP == 0 {
		R = x
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aH
	z = aH
	goto av
aA:
	R = 18637072
	goto g
aw:
	m.StepsLeft = b - 1
	cR = Fn7216(m, z)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto az
	}
	aJ = cR
	goto ax
ay:
	m.G0 = y + 16
	aL = R
	goto h
D:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(S+73))))
	aM = c5 ^ 1
	goto E
F:
	A = j
	goto G
H:
	aN = 3
	m.StepsLeft = b - 1
	c8 = Fn1756(m, aN, c, A, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		k = c
		l = A
		n = g
		o = aN
		goto a
	}
	B = c8
	goto I
J:
	T = c
	goto K
L:
	C = 0
	dc = m.G1
	if dc == 2 {
		goto aB
	}
	d = C
	V = C
	W = C
aC:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	X = C
aE:
	dr = m.G1
	aO = 0
	if base.B2i32(dr == aO)|base.B2i32(X == aO) != 0 {
		goto aF
	}
	e = W
aG:
	du = m.G1
	if du == 0 {
		goto aH
	}
	Y = V
aI:
	dv = m.G1
	if dv == 0 {
		goto aJ
	}
	D = d
	aX = Y
aK:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(X == 1) != 0 {
		goto aL
	}
	aY = D
aM:
	dz = m.G1
	if dz == 0 {
		goto aN
	}
i:
	dA = m.G1
	if dA == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dK = m.G1
	if dK == 1 {
		k = T
		l = B
		n = g
		o = 4
		goto a
	}
	a4 = a3
	goto M
aB:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(U)))
	di = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	d = dh
	V = di
	W = dj
	goto aC
k:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = a2
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = a1
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	a3 = 0
	goto j
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	X = dq
	goto aE
aF:
	m.StepsLeft = b - 1
	ds = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aZ = d
		a0 = V
		a1 = W
		a2 = 0
		goto k
	}
	e = ds
	goto aG
aH:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(e))) = a5
	Y = base.B2i32(d <= 0)
	goto aI
aJ:
	if Y != 0 {
		goto i
	}
	Z = 2
	aP = 3
	aQ = int32(uint32(d) >> (uint(aP) % 32))
	aR = aQ | int32(uint32(int32(uint32(d)>>(uint(Z)%32))|d|aQ)>>(uint(Z)%32))
	aS = 4
	aT = aR | int32(uint32(aR)>>(uint(aS)%32))
	aU = aT | int32(uint32(aT)>>8)
	aV = int32(uint32(aU) >> 16)
	aW = (aU|aV)<<(uint(Z)%32) + aS
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	D = aW << (uint(aP) % 32)
	aX = aV
	goto aK
aL:
	aa = 1
	m.StepsLeft = b - 1
	dx = Fn2827(m, aa, D)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == aa {
		aZ = D
		a0 = aX
		a1 = e
		a2 = aa
		goto k
	}
	aY = dx
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	goto i
aO:
	a3 = e
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(T))) = a4
	m.StepsLeft = b
	return B
}
func Fn1777(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a7, a8, a9, ba, bb, F, bc, bd, be, ad, ae, af, bf, bg, bh int32
	var bi, bj, bk, bl, f, bm, bn, bo, G, h, c, bp, q, bq, ag, H int32
	var br, bs, bt, bu, bv, ah, bw, bx, ai, aj, by, bz, bA, bB, bC, bD int32
	var bE, ak, bF, bG, al, bH, r, s, bI, bJ, am, t, bK, an, bL, bM int32
	var ao, I, bN, bO, bP, bQ, bR, bS, bT, ap, bU, bV, bW, aq, bX, u int32
	var bY, ar, i, J, bZ, K, b0, b1, b2, b3, b4, as, b5, b6, at, au int32
	var b7, b8, b9, ca, cb, cc, cd, av, ce, cf, aw, cg, v, w, ch, ci int32
	var ax, x, cj, ay, ck, cl, az, L, cm, cn, co, cp, cq, cr, cs, aA int32
	var ct, cu, cv, aB, aC, cw, N, cx, O, P, cy, Q, cz, cA, cB, cC int32
	var cD, aD, cE, cF, aE, aF, cG, cH, cI, cJ, cK, cL, cM, aG, cN, cO int32
	var aH, cP, y, z, cQ, cR, aI, A, cS, aJ, cT, cU, aK, R, cV, cW int32
	var cX, cY, cZ, c0, c1, aL, c2, c3, c4, aM, c5, S, c6, c7, aN, j int32
	var g, c8, B, c9, aO, da, db, C, dc, T, dd, D, de, df, dg, dh int32
	var di, U, dj, dk, dl, d, V, W, dm, dn, do, dp, dq, dr, ds, X int32
	var dt, aP, du, dv, e, dw, Y, dx, Z, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, E, aY, dy, aa, dz, dA, aZ, dB, dC, a0, a1, a2, a3, dD, dE int32
	var dF, dG, dH, dI, ab, dJ, dK, dL, a4, dM, a5, dN, k, l, n, o int32
	var dO, dP, dQ, dR, dS, dT, ac, dU, dV, dW int32
	var a6 int64
	p = 0
	a7 = m.G1
	if a7 == 2 {
		goto l
	}
	ad = p
	ae = p
	af = p
m:
	bf = m.G1
	if bf == 2 {
		goto n
	}
	f = p
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	G = ad
	h = ae
	c = af
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	q = G
s:
	bq = m.G1
	ag = 0
	if base.B2i32(bq == ag)|base.B2i32(f == ag) != 0 {
		goto t
	}
	u = h
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	i = q
	J = u
w:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	N = J
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	P = N
A:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	S = i
C:
	c6 = m.G1
	if c6 == 0 {
		goto D
	}
	aN = S
E:
	j = aN
	g = P
b:
	c8 = m.G1
	if c8 != 0 {
		goto F
	}
	B = j & 1
G:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	C = B
I:
	dc = m.G1
	if dc != 0 {
		goto J
	}
	T = C + 32
K:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a5 = g
M:
	dN = m.G1
	if dN == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	be = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ad = bc
	ae = be
	af = bd
	goto m
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = o
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = k
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = n
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	m.StepsLeft = b
	return 0
n:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	f = bl
	goto o
p:
	bn = *(*int32)(unsafe.Add(a, _consts[21]))
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	G = 0
	h = base.B2i32(bo != 1)
	c = bn
	goto q
r:
	if h != 0 {
		j = G
		g = h
		goto b
	}
	q = 0
	goto s
t:
	H = 0
	br = m.G1
	if br == 2 {
		goto O
	}
	ai = H
	aj = H
P:
	by = m.G1
	if by == 2 {
		goto Q
	}
	ak = H
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	r = ai
	s = aj
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	t = r
V:
	bK = m.G1
	an = 0
	if base.B2i32(bK == an)|base.B2i32(ak == an) != 0 {
		goto W
	}
	ao = t
X:
	I = ao
c:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bX = m.G1
	if bX == 1 {
		k = q
		l = h
		n = c
		o = 0
		goto a
	}
	u = aq
	goto u
O:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = bw
	aj = bx
	goto P
Z:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = t
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = s
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	aq = 0
	goto d
Q:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ak = bE
	goto R
S:
	bG = m.G0
	al = bG - 16
	m.G0 = al
	bH = *(*int32)(unsafe.Add(a, _consts[19]))
	r = bH
	s = al
	goto T
U:
	if r == 0 {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[20]))
	if bJ == 0 {
		I = r
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = am
	t = am
	goto V
aa:
	I = 18637072
	goto c
W:
	m.StepsLeft = b - 1
	bL = Fn7216(m, t)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto Z
	}
	ao = bL
	goto X
Y:
	m.G0 = s + 16
	aq = I
	goto d
v:
	ar = base.B2i32(u == 0)
	if u == 0 {
		j = q
		g = ar
		goto b
	}
	i = 0
	J = ar
	goto w
x:
	K = 0
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	at = K
	au = K
ac:
	b7 = m.G1
	if b7 == 2 {
		goto ad
	}
	av = K
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
	v = at
	w = au
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	x = v
ai:
	cj = m.G1
	ay = 0
	if base.B2i32(cj == ay)|base.B2i32(av == ay) != 0 {
		goto aj
	}
	az = x
ak:
	L = az
e:
	cm = m.G1
	if cm == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 1
	cw = m.G1
	if cw == aC {
		k = i
		l = J
		n = c
		o = aC
		goto a
	}
	N = aB
	goto y
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(as)))
	b6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = b5
	au = b6
	goto ac
am:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = x
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = w
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	aB = 0
	goto f
ad:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	av = cd
	goto ae
af:
	cf = m.G0
	aw = cf - 16
	m.G0 = aw
	cg = *(*int32)(unsafe.Add(a, _consts[19]))
	v = cg
	w = aw
	goto ag
ah:
	if v == 0 {
		goto an
	}
	ci = *(*int32)(unsafe.Add(a, _consts[20]))
	if ci == 0 {
		L = v
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ax
	x = ax
	goto ai
an:
	L = 18637072
	goto e
aj:
	m.StepsLeft = b - 1
	ck = Fn7216(m, x)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto am
	}
	az = ck
	goto ak
al:
	m.G0 = w + 16
	aB = L
	goto f
z:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+72))))
	if O != 0 {
		j = i
		g = O
		goto b
	}
	P = O
	goto A
B:
	Q = 0
	cz = m.G1
	if cz == 2 {
		goto ao
	}
	aE = Q
	aF = Q
ap:
	cG = m.G1
	if cG == 2 {
		goto aq
	}
	aG = Q
ar:
	cN = m.G1
	if cN == 0 {
		goto as
	}
	y = aE
	z = aF
at:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	A = y
av:
	cS = m.G1
	aJ = 0
	if base.B2i32(cS == aJ)|base.B2i32(aG == aJ) != 0 {
		goto aw
	}
	aK = A
ax:
	R = aK
g:
	cV = m.G1
	if cV == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c5 = m.G1
	if c5 == 1 {
		k = i
		l = P
		n = c
		o = 2
		goto a
	}
	S = aM
	goto C
ao:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aD)))
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = cE
	aF = cF
	goto ap
az:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = A
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = z
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	aM = 0
	goto h
aq:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aG = cM
	goto ar
as:
	cO = m.G0
	aH = cO - 16
	m.G0 = aH
	cP = *(*int32)(unsafe.Add(a, _consts[19]))
	y = cP
	z = aH
	goto at
au:
	if y == 0 {
		goto aA
	}
	cR = *(*int32)(unsafe.Add(a, _consts[20]))
	if cR == 0 {
		R = y
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aI
	A = aI
	goto av
aA:
	R = 18637072
	goto g
aw:
	m.StepsLeft = b - 1
	cT = Fn7216(m, A)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto az
	}
	aK = cT
	goto ax
ay:
	m.G0 = z + 16
	aM = R
	goto h
D:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(S+73))))
	aN = c7 ^ 1
	goto E
F:
	B = j
	goto G
H:
	aO = 3
	m.StepsLeft = b - 1
	da = Fn1756(m, aO, c, B, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		k = B
		l = g
		n = c
		o = aO
		goto a
	}
	C = da
	goto I
J:
	T = c
	goto K
L:
	D = 0
	de = m.G1
	if de == 2 {
		goto aB
	}
	d = D
	V = D
	W = D
aC:
	dm = m.G1
	if dm == 2 {
		goto aD
	}
	X = D
aE:
	dt = m.G1
	aP = 0
	if base.B2i32(dt == aP)|base.B2i32(X == aP) != 0 {
		goto aF
	}
	e = W
aG:
	dw = m.G1
	if dw == 0 {
		goto aH
	}
	Y = V
aI:
	dx = m.G1
	if dx == 0 {
		goto aJ
	}
	E = d
	aY = Y
aK:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(X == 1) != 0 {
		goto aL
	}
	aZ = E
aM:
	dB = m.G1
	if dB == 0 {
		goto aN
	}
i:
	dC = m.G1
	if dC == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dM = m.G1
	if dM == 1 {
		k = C
		l = g
		n = T
		o = 4
		goto a
	}
	a5 = a4
	goto M
aB:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(U)))
	dk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	d = dj
	V = dk
	W = dl
	goto aC
k:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = a3
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = a2
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	a4 = 0
	goto j
aD:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	X = ds
	goto aE
aF:
	m.StepsLeft = b - 1
	du = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		a0 = d
		a1 = V
		a2 = W
		a3 = 0
		goto k
	}
	e = du
	goto aG
aH:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(e))) = a6
	Y = base.B2i32(d <= 0)
	goto aI
aJ:
	if Y != 0 {
		goto i
	}
	Z = 2
	aQ = 3
	aR = int32(uint32(d) >> (uint(aQ) % 32))
	aS = aR | int32(uint32(int32(uint32(d)>>(uint(Z)%32))|d|aR)>>(uint(Z)%32))
	aT = 4
	aU = aS | int32(uint32(aS)>>(uint(aT)%32))
	aV = aU | int32(uint32(aU)>>8)
	aW = int32(uint32(aV) >> 16)
	aX = (aV|aW)<<(uint(Z)%32) + aT
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	E = aX << (uint(aQ) % 32)
	aY = aW
	goto aK
aL:
	aa = 1
	m.StepsLeft = b - 1
	dz = Fn2827(m, aa, E)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == aa {
		a0 = E
		a1 = aY
		a2 = e
		a3 = aa
		goto k
	}
	aZ = dz
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aZ
	goto i
aO:
	a4 = e
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	m.StepsLeft = b
	return C
}
func Fn1838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ab, ac, ad, ae, af, d, ag, ah, ai, aj, ak, al, c, e, k int32
	var I, J, K, am, an, ao, ap, aq, ar, as, g, at, au, l, h, n int32
	var o, av, L, aw, ax, ay, az, aA, p, aB, aC, aD, aE, q, z, A int32
	var B, aF, aG, aH, aI, aJ, aK, aL, aM, N, O, aN, aO, P, aP, aQ int32
	var aR, aS, aT, aU, aV, r, aW, aX, aY, Q, aZ, i, a0, a1, R, a2 int32
	var C, a3, D, a4, s, a5, a6, a7, a8, a9, ba, t, bb, bc, bd, be int32
	var u, E, F, G, bf, bg, bh, bi, bj, bk, bl, bm, S, T, bn, bo int32
	var U, bp, bq, br, bs, bt, bu, bv, v, bw, bx, by, V, bz, H, bA int32
	var bB, bC, W, bD, X, Y, Z, aa, bE, w, x, y, bF, bG, bH, bI int32
	var bJ, bK, f, bL, bM, bN int32
	j = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	c = l0
	e = l1
	k = l2
	I = j
	J = j
	K = j
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	g = j
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	h = I
	n = J
	o = K
i:
	av = m.G1
	L = 0
	if base.B2i32(av == L)|base.B2i32(g == L) != 0 {
		goto j
	}
	i = n
k:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	C = e
m:
	a3 = m.G1
	if a3 != 0 {
		goto n
	}
	D = base.B2i32(C < 0)
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	s = D
q:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	H = s
s:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto t
	}
	W = c
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	Z = o
w:
	aa = Z
x:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ag
	e = al
	k = ah
	I = ai
	J = aj
	K = ak
	goto e
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = y
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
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
	g = as
	goto g
h:
	au = m.G0
	l = au - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	h = l
	n = l + 8
	o = 0
	goto i
j:
	aw = m.G1
	if aw == 2 {
		goto z
	}
	q = c
	z = 135
	A = 1
	B = n
A:
	aF = m.G1
	aG = m.G1
	if aG == 2 {
		goto B
	}
	N = 0
C:
	if base.B2i32(aF == 0)|base.B2i32(N == 0) != 0 {
		goto D
	}
	P = q
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		w = e
		x = n
		y = 0
		goto a
	}
	i = Q
	goto k
z:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aB
	z = aC
	A = aD
	B = aE
	goto A
G:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	Q = 0
	goto b
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = aM
	goto C
D:
	O = 1
	m.StepsLeft = b - 1
	aN = Fn7002(m, q, z, A, B, O)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == O {
		goto G
	}
	P = aN
	goto E
F:
	Q = P
	goto b
l:
	m.StepsLeft = b - 1
	a1 = Fn1615(m, i, c, e)
	a = m.M
	b = m.StepsLeft
	R = 1
	a2 = m.G1
	if a2 == R {
		w = e
		x = i
		y = R
		goto a
	}
	C = a1
	goto m
n:
	D = C
	goto o
p:
	if D != 0 {
		aa = o
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	s = h + 12
	goto q
r:
	a6 = m.G1
	if a6 == 2 {
		goto H
	}
	u = c
	E = 135
	F = 1
	G = s
I:
	bf = m.G1
	bg = m.G1
	if bg == 2 {
		goto J
	}
	S = 0
K:
	if base.B2i32(bf == 0)|base.B2i32(S == 0) != 0 {
		goto L
	}
	U = u
M:
	bp = m.G1
	if bp == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		w = s
		x = i
		y = 2
		goto a
	}
	H = V
	goto s
H:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bb
	E = bc
	F = bd
	G = be
	goto I
O:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = G
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	V = 0
	goto c
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	S = bm
	goto K
L:
	T = 1
	m.StepsLeft = b - 1
	bn = Fn7002(m, u, E, F, G, T)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == T {
		goto O
	}
	U = bn
	goto M
N:
	V = U
	goto c
t:
	m.StepsLeft = b - 1
	bB = Fn1615(m, H, c, k)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		w = H
		x = i
		y = 3
		goto a
	}
	W = bB
	goto u
v:
	X = 0
	if W <= X {
		goto P
	}
	Y = X
Q:
	Z = Y
	goto w
P:
	Y = 6
	goto Q
y:
	m.G0 = h + 16
	m.StepsLeft = b
	return aa
}
func Fn1877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, G, H, I, J, K, o, L, N, O, P, c, d, p, A, Q int32
	var R, S, T, U, V, W, e, X, q, Y, w, j, Z, B, aa, ab int32
	var r, ac, x, ad, ae, y, af, k, s, ag, C, D, ah, ai, E, l int32
	var aj, ak, n, al, am, an, t, ao, ap, aq, u, ar, as, at, F, au int32
	var f, g, h, i, av, aw, ax, ay, az, aA, v, aB, aC, aD int32
	z = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	d = l1
	p = l2
	A = z
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	e = z
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	q = base.B2i32(c <= 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	j = q
j:
	Z = m.G1
	B = 0
	if base.B2i32(Z == B)|base.B2i32(e == B) != 0 {
		goto k
	}
	r = c
l:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	y = r
n:
	af = m.G1
	if af == 0 {
		goto o
	}
	k = y
	s = j
b:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
	E = k
	l = s
s:
	aj = m.G1
	if aj == 0 {
		goto t
	}
	n = E
u:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	t = d
w:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 4) != 0 {
		goto x
	}
	u = n
y:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(e == 5) != 0 {
		goto z
	}
	F = u
A:
	au = m.G1
	if au == 0 {
		goto B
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
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	P = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = L
	d = P
	p = N
	A = O
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = i
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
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
	q = A
	goto h
i:
	if q != 0 {
		k = c
		s = q
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	switch c - 1 {
	case 0:
	case 1:
		E = c
		l = w
		goto s
	default:
		k = c
		s = w
		goto b
	}
	j = w
	goto j
k:
	m.StepsLeft = b - 1
	aa = Fn1863(m, j)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		f = c
		g = d
		h = j
		i = 0
		goto a
	}
	r = aa
	goto l
m:
	x = 1
	m.StepsLeft = b - 1
	ad = Fn1864(m, p, r, x)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == x {
		f = r
		g = d
		h = j
		i = x
		goto a
	}
	y = ad
	goto n
o:
	m.StepsLeft = b
	return y
p:
	C = 1
	D = 2
	m.StepsLeft = b - 1
	Fn6954(m, k, C, D)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == C {
		f = k
		g = d
		h = s
		i = D
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = ak
	goto u
v:
	m.StepsLeft = b - 1
	am = Fn1863(m, l)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		f = n
		g = d
		h = l
		i = 3
		goto a
	}
	t = am
	goto w
x:
	m.StepsLeft = b - 1
	ap = Fn1863(m, n)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		f = n
		g = t
		h = l
		i = 4
		goto a
	}
	u = ap
	goto y
z:
	m.StepsLeft = b - 1
	as = Fn1864(m, p, t, u)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		f = u
		g = t
		h = l
		i = 5
		goto a
	}
	F = as
	goto A
B:
	m.StepsLeft = b
	return F
}
func Fn1888(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a4, a5, a6, a7, a8, l, a9, ba, bb, bc, f, F, G, z, bd int32
	var be, bf, bg, bh, bi, bj, i, bk, bl, H, bm, n, c, bn, I, bo int32
	var bp, bq, br, bs, bt, bu, o, bv, bw, bx, by, bz, bA, bB, bC, J int32
	var bD, bE, K, bF, L, bG, bH, bI, bJ, bK, N, bL, bM, bN, bO, bP int32
	var O, bQ, g, bR, bS, P, bT, bU, Q, bV, R, j, bW, bX, p, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, q, b6, b7, b8, b9, ca, cb, cc, cd int32
	var S, ce, cf, T, cg, U, ch, ci, cj, ck, cl, V, cm, cn, co, cp int32
	var cq, W, cr, h, cs, ct, X, cu, cv, cw, Y, Z, cx, aa, ab, A int32
	var ac, ad, B, r, s, t, cy, cz, cA, cB, cC, cD, u, cE, cF, cG int32
	var ae, af, C, ag, ah, ai, aj, ak, al, am, an, ao, D, ap, aq, ar int64
	var as, at, au, d, cH, av, cI, aw, cJ, ax, cK, ay, cL, az, cM, aA int64
	var cN, E, aB, v, aC, aD, w, aE, e, aF, aG, x, aH, aI, aJ, aK int64
	var y, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3 int64
	k = 0
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	f = l0
	F = k
	G = k
	z = k
k:
	bd = m.G1
	if bd == 2 {
		goto l
	}
	i = k
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	n = F
	c = G
o:
	bn = m.G1
	I = 0
	if base.B2i32(bn == I)|base.B2i32(i == I) != 0 {
		goto p
	}
	g = n
q:
	bR = m.G1
	bS = m.G1
	if bS != 0 {
		goto r
	}
	P = base.B2i32(g&1 == 0)
s:
	if bR|P != 0 {
		goto t
	}
	j = g >> 1
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	p = f
w:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	h = p
y:
	cs = m.G1
	ct = m.G1
	if ct != 0 {
		goto z
	}
	X = base.B2i32(h&1 == 0)
A:
	if cs|X != 0 {
		goto B
	}
	Z = h >> 1
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = a9
	F = bc
	G = ba
	z = bb
	goto k
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = t
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = z
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	m.StepsLeft = b
	return 0
l:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	i = bj
	goto m
n:
	bl = m.G0
	H = bl - 16
	m.G0 = H
	bm = *(*int32)(unsafe.Add(a, uint32(f+12)))
	n = bm
	c = H
	goto o
p:
	bo = m.G1
	if bo == 2 {
		goto E
	}
	o = n
F:
	bv = m.G1
	bw = m.G1
	if bw == 2 {
		goto G
	}
	J = 0
H:
	if base.B2i32(bv == 0)|base.B2i32(J == 0) != 0 {
		goto I
	}
	K = o
J:
	bF = m.G1
	if bF == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bQ = m.G1
	if bQ == 1 {
		r = f
		s = n
		t = 0
		goto a
	}
	g = O
	goto q
E:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	o = bu
	goto F
L:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + N
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = o
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + N
	O = 0
	goto b
G:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	J = bC
	goto H
I:
	m.StepsLeft = b - 1
	bD = Fn3077(m, o, 1924)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto L
	}
	K = bD
	goto J
K:
	L = 1
	O = K<<(uint(L)%32) | L
	goto b
r:
	P = z
	goto s
t:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 1) != 0 {
		goto M
	}
	R = g
N:
	j = R
	goto u
M:
	m.StepsLeft = b - 1
	bU = Fn4254(m, g)
	a = m.M
	b = m.StepsLeft
	Q = 1
	bV = m.G1
	if bV == Q {
		r = f
		s = g
		t = Q
		goto a
	}
	R = bU
	goto N
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	bX = *(*int32)(unsafe.Add(a, uint32(f+16)))
	p = bX
	goto w
x:
	bZ = m.G1
	if bZ == 2 {
		goto O
	}
	q = p
P:
	b6 = m.G1
	b7 = m.G1
	if b7 == 2 {
		goto Q
	}
	S = 0
R:
	if base.B2i32(b6 == 0)|base.B2i32(S == 0) != 0 {
		goto S
	}
	T = q
T:
	cg = m.G1
	if cg == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cr = m.G1
	if cr == 1 {
		r = p
		s = j
		t = 2
		goto a
	}
	h = W
	goto y
O:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = b5
	goto P
V:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + V
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = q
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + V
	W = 0
	goto c
Q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	S = cd
	goto R
S:
	m.StepsLeft = b - 1
	ce = Fn3077(m, q, 1924)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto V
	}
	T = ce
	goto T
U:
	U = 1
	W = T<<(uint(U)%32) | U
	goto c
z:
	X = j
	goto A
B:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	Y = h
X:
	Z = Y
	goto C
W:
	m.StepsLeft = b - 1
	cv = Fn4254(m, h)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		r = h
		s = j
		t = 3
		goto a
	}
	Y = cv
	goto X
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	aa = 8
	ae = *(*int64)(unsafe.Add(a, _consts[22]))
	ab = c + 16
	af = *(*int64)(unsafe.Add(a, _consts[23]))
	A = c + aa
	C = af ^ 7237128888997146477
	ag = ae ^ 7816392313619706465
	ah = ae ^ 8317987319222330741
	ai = af ^ 8387220255154660723
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int64)(unsafe.Add(a, uint32(A)))
	ak = aj ^ ai
	al = ak + ag
	am = C + ah
	an = am ^ base.I64_rotl(C, int64(13))
	ao = al + an
	D = ao ^ base.I64_rotl(an, int64(17))
	ap = base.I64_rotl(ak, int64(16)) ^ al
	aq = 32
	ar = ap + base.I64_rotl(am, aq)
	as = base.I64_rotl(ap, int64(21)) ^ ar
	at = base.I64_rotl(ao, aq)
	au = aj ^ ar
	ac = A + 8
	if ac != ab {
		A = ac
		C = D
		ag = at
		ah = au
		ai = as
		goto Y
	}
	d = base.I64_extend_i32_u(aa) << 56
	switch int32(-1) {
	case 0:
		aA = d
		goto d
	case 1:
		az = d
		goto e
	case 2:
		ay = d
		goto f
	case 3:
		ax = d
		goto g
	case 4:
		aw = d
		goto h
	case 5:
		av = d
		goto i
	case 6:
		goto Z
	default:
		E = d
	}
aa:
	aB = E ^ as
	v = 16
	aC = at + aB
	aD = base.I64_rotl(aB, v) ^ aC
	w = 21
	aE = D + au
	e = 32
	aF = aD + base.I64_rotl(aE, e)
	aG = base.I64_rotl(aD, w) ^ aF
	x = 13
	aH = aE ^ base.I64_rotl(D, x)
	aI = aC + aH
	aJ = base.I64_rotl(aI, e) ^ 255 + aG
	aK = base.I64_rotl(aG, v) ^ aJ
	y = 17
	aL = aI ^ base.I64_rotl(aH, y)
	aM = aL + (E ^ aF)
	aN = base.I64_rotl(aM, e) + aK
	aO = base.I64_rotl(aK, w) ^ aN
	aP = aM ^ base.I64_rotl(aL, x)
	aQ = aP + aJ
	aR = base.I64_rotl(aQ, e) + aO
	aS = base.I64_rotl(aO, v) ^ aR
	aT = base.I64_rotl(aP, y) ^ aQ
	aU = aT + aN
	aV = base.I64_rotl(aU, e) + aS
	aW = base.I64_rotl(aS, w) ^ aV
	aX = base.I64_rotl(aT, x) ^ aU
	aY = aX + aR
	aZ = base.I64_rotl(aY, e) + aW
	a0 = base.I64_rotl(aX, y) ^ aY
	a1 = base.I64_rotl(a0, x) ^ (a0 + aV)
	a2 = a1 + aZ
	a3 = base.I64_rotl(base.I64_rotl(aW, v)^aZ, w) ^ base.I64_rotl(a1, y) ^ base.I64_rotl(a2, e) ^ a2
	ad = base.I32_wrap_i64(int64(uint64(a3)>>(uint(e)%64)) ^ a3)
	m.G0 = c + 16
	B = 1
	m.StepsLeft = b
	return (ad&1073741823|int32(uint32(ad)>>(uint(B)%32))&1073741824)<<(uint(B)%32) | B
d:
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(ab))))
	E = aA | cN
	goto aa
e:
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	aA = cM<<8 | az
	goto d
f:
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	az = cL<<16 | ay
	goto e
g:
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(c+19))))
	ay = cK<<24 | ax
	goto f
h:
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	ax = cJ<<32 | aw
	goto g
i:
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	aw = cI<<40 | av
	goto h
Z:
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	av = cH<<48 | d
	goto i
}
func Fn1993(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, R, S, T, U, V, o, W, X, Y, c, h, w, Z, aa, ab int32
	var ac, ad, ae, af, p, ag, d, ah, ai, aj, x, l, ak, e, y, al int32
	var q, am, an, z, ao, ap, j, i, A, B, aq, C, ar, as, n, at int32
	var D, E, au, av, aw, F, f, g, ax, r, ay, az, aA, aB, aC, G int32
	var aD, aE, H, I, aF, aG, aH, aI, aJ, aK, aL, J, aM, aN, s, aO int32
	var aP, t, u, aQ, K, aR, aS, aT, aU, aV, aW, aX, aY, L, aZ, a0 int32
	var a1, N, a2, a3, O, P, Q, a4, a5, a6, a7, a8, a9, v, ba, bb int32
	var bc int32
	k = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	h = k
	w = k
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	p = k
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ah = m.G1
	ai = m.G1
	if ai != 0 {
		goto i
	}
	if d != 0 {
		f = h
		g = d
		goto a
	}
	if c&3 != 0 {
		f = h
		g = d
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		f = h
		g = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if x&-2 != 17888848 {
		f = h
		g = d
		goto a
	}
	l = c + 20
	if x&1 == 0 {
		goto j
	}
	e = l
k:
	y = 0
	if e != 0 {
		goto l
	}
	q = y
m:
	am = *(*int32)(unsafe.Add(a, _consts[24]))
	if q < am {
		goto n
	}
	z = y
o:
	if z != e {
		f = e
		g = l
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+68)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao&16777215<<4)+uint32(_consts[25])))
	j = e
	i = l
	A = ap
p:
	if A != 0 {
		goto q
	}
	B = 1
r:
	if B != 0 {
		goto s
	}
	E = j
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	f = E
	g = i
a:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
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
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = W
	h = Y
	w = X
	goto d
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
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
	p = af
	goto f
g:
	d = w
	goto h
i:
	j = h
	i = d
	A = k
	goto p
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	e = ak
	goto k
l:
	al = *(*int32)(unsafe.Add(a, uint32(e+68)))
	q = al & 16777215
	goto m
n:
	an = *(*int32)(unsafe.Add(a, uint32(q<<4)+uint32(_consts[26])))
	z = an
	goto o
q:
	B = ah
	goto r
s:
	aq = m.G1
	C = 0
	if base.B2i32(aq == C)|base.B2i32(p == C) != 0 {
		goto y
	}
	n = j
z:
	at = m.G1
	D = 0
	if base.B2i32(at == D)&base.B2i32(n < D) != 0 {
		f = n
		g = i
		goto a
	}
	E = n
	goto t
y:
	m.StepsLeft = b - 1
	ar = Fn1918(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		O = j
		P = i
		Q = 0
		goto b
	}
	n = ar
	goto z
u:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if av&1 != 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	F = aw
B:
	m.StepsLeft = b
	return F
A:
	F = i
	goto B
v:
	r = 0
	ay = m.G1
	if ay == 2 {
		goto C
	}
	H = r
	I = r
D:
	aF = m.G1
	if aF == 2 {
		goto E
	}
	J = r
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	t = H
	u = I
H:
	aQ = m.G1
	K = 0
	if base.B2i32(aQ == K)|base.B2i32(J == K) != 0 {
		goto I
	}
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
L:
	N = 1
	a2 = m.G1
	if a2 == N {
		O = f
		P = g
		Q = N
		goto b
	}
	goto w
C:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	aE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aE
	I = aD
	goto D
M:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 8
	goto L
E:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	J = aL
	goto F
G:
	aN = m.G0
	s = aN - 16
	m.G0 = s
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	aP = Fn4410(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	t = aO
	u = s
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, t, 16936069, u)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ao, ap, aq, ar, as, L, at, au, k, x, av, aw, ax, ay, az int32
	var aA, aB, d, aC, N, aD, o, aE, aF, p, aG, O, aH, aI, aJ, aK int32
	var aL, aM, aN, q, aO, aP, aQ, aR, aS, aT, aU, aV, P, aW, aX, Q int32
	var aY, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, S, a9, c, ba int32
	var T, bb, U, bc, bd, y, be, V, bf, bg, bh, bi, bj, bk, bl, W int32
	var bm, bn, bo, bp, bq, br, bs, X, bt, bu, r, bv, Y, bw, bx, z int32
	var by, bz, bA, bB, bC, bD, Z, bE, bF, bG, bH, bI, aa, bJ, ab, f int32
	var bK, s, bL, bM, bN, bO, bP, g, bQ, bR, bS, bT, bU, bV, A, t int32
	var B, u, C, ac, bW, bX, bY, bZ, b0, b1, b2, D, b3, b4, e, E int32
	var v, F, l, b5, ad, G, b6, ae, af, b7, b8, H, b9, ag, I, J int32
	var ca, cb, ah, cc, cd, ai, aj, ak, al, ce, cf, cg, ch, ci, cj, h int32
	var ck, cl, cm, cn, co, w, cp, am, cq, cr, n, cs, ct, cu, i, j int32
	var cv, cw, cx, cy, cz, cA, an, cB, cC, cD int32
	_ = cb
	K = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	k = l0
	x = l2
i:
	av = m.G1
	if av == 2 {
		goto j
	}
	d = K
k:
	aC = m.G1
	if aC != 0 {
		goto l
	}
	N = base.B2i32(2 <= uint32(k))
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	o = k
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	p = o
q:
	aG = m.G1
	O = 0
	if base.B2i32(aG == O)|base.B2i32(d == O) != 0 {
		goto r
	}
	c = p
s:
	ba = m.G1
	if ba == 0 {
		goto t
	}
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
w:
	bd = m.G1
	if bd == 0 {
		f = c
		goto c
	}
	y = c
x:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	ab = y
z:
	f = ab
c:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	co = m.G1
	if co == 0 {
		goto C
	}
	w = f
D:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	n = w
b:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(d == 5) != 0 {
		goto H
	}
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	au = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k = at
	x = au
	goto i
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = j
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(an))) = i
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = x
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	m.StepsLeft = b
	return 0
j:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	d = aB
	goto k
l:
	N = K
	goto m
n:
	if N != 0 {
		w = k
		goto D
	}
	o = base.B2i32(k == 0)
	goto o
p:
	if o != 0 {
		y = o
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = aF
	goto q
r:
	aH = m.G1
	if aH == 2 {
		goto K
	}
	q = p
L:
	aO = m.G1
	aP = m.G1
	if aP == 2 {
		goto M
	}
	P = 0
N:
	if base.B2i32(aO == 0)|base.B2i32(P == 0) != 0 {
		goto O
	}
	Q = q
P:
	aY = m.G1
	if aY == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = m.G1
	if a9 == 1 {
		i = p
		j = 0
		goto a
	}
	c = S
	goto s
K:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	q = aN
	goto L
R:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + R
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + R
	S = 0
	goto d
M:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	P = aV
	goto N
O:
	m.StepsLeft = b - 1
	aW = Fn4447(m, q, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto R
	}
	Q = aW
	goto P
Q:
	S = Q
	goto d
t:
	if c == 0 {
		n = c
		goto b
	}
	if c&3 != 0 {
		n = c
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&2048 != 0 {
		n = c
		goto b
	}
	if T&16415 != 16389 {
		f = c
		goto c
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	bc = m.G1
	if bc == U {
		i = c
		j = U
		goto a
	}
	goto w
y:
	V = 0
	bf = m.G1
	if bf == 2 {
		goto S
	}
	W = V
T:
	bm = m.G1
	if bm == 2 {
		goto U
	}
	X = V
V:
	bt = m.G1
	if bt == 0 {
		goto W
	}
	r = W
X:
	bv = m.G1
	Y = 0
	if base.B2i32(bv == Y)|base.B2i32(X == Y) != 0 {
		goto Y
	}
	z = r
Z:
	by = m.G1
	if by == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bJ = m.G1
	if bJ == 1 {
		i = y
		j = 2
		goto a
	}
	ab = aa
	goto z
S:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	W = bl
	goto T
ab:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + Z
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = r
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + Z
	aa = 0
	goto e
U:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	X = bs
	goto V
W:
	bu = *(*int32)(unsafe.Add(a, _consts[9]))
	r = bu
	goto X
Y:
	m.StepsLeft = b - 1
	bw = Fn2815(m, r, 8, 40)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ab
	}
	z = bw
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(z+12))) = 2
	aa = z
	goto e
A:
	s = 0
	bL = m.G1
	if bL == 2 {
		goto ac
	}
	A = x
	t = 3169
	B = s
	u = 1308
	C = f
	ac = s
ad:
	bW = m.G1
	if bW == 2 {
		goto ae
	}
	D = s
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	v = A
	F = B
	l = ac
ah:
	b5 = m.G1
	if v != 0 {
		goto ai
	}
	ad = 1
aj:
	G = 0
	b6 = m.G1
	if base.B2i32(b6 == G)|base.B2i32(D == G) != 0 {
		goto ak
	}
	ae = G
al:
	if ae != 0 {
		goto am
	}
	H = F
an:
	b9 = m.G1
	if b9 == 0 {
		goto ao
	}
	I = v
	J = t
ap:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(D == 1) != 0 {
		goto aq
	}
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cn = m.G1
	if cn == 1 {
		i = f
		j = 3
		goto a
	}
	goto B
ac:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 24
	bP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = bQ
	t = bR
	B = bS
	u = bT
	C = bU
	ac = bV
	goto ad
g:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = al
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	goto f
ae:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	D = b2
	goto af
ag:
	b4 = m.G0
	e = b4 - 32
	m.G0 = e
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	v = base.B2i32(u == E)
	F = E
	l = e
	goto ah
ai:
	ad = b5
	goto aj
ak:
	ae = ad
	goto al
am:
	af = 0
	m.StepsLeft = b - 1
	b7 = Fn4766(m, u, C, af, -1)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		ai = v
		aj = t
		ak = F
		al = af
		goto g
	}
	H = b7
	goto an
ao:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ag
	I = l + 8
	J = ag
	goto ap
aq:
	m.StepsLeft = b - 1
	cb = Fn7136(m, 4055, I, H, J)
	a = m.M
	b = m.StepsLeft
	ah = 1
	cc = m.G1
	if cc == ah {
		ai = I
		aj = J
		ak = H
		al = ah
		goto g
	}
	goto ar
as:
	m.G0 = l + 32
	goto f
C:
	m.StepsLeft = b
	return f
E:
	am = 1
	m.StepsLeft = b - 1
	Fn6954(m, w, 0, am)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == am {
		i = w
		j = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn2455(m, n)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		i = n
		j = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, J, n, i int32
	var j, K, w, ak, al, am, an, ao, ap, aq, o, ar, as, L, p, g int32
	var at, au, av, N, x, aw, ax, ay, az, aA, q, aB, aC, aD, aE, e int32
	var r, O, y, aF, aG, aH, aI, aJ, aK, aL, z, aM, aN, s, aO, P int32
	var aP, aQ, c, aR, A, aS, aT, Q, aU, aV, R, aW, S, T, U, aX int32
	var aY, aZ, a0, a1, a2, t, a3, a4, a5, B, a6, V, d, a7, W, X int32
	var k, u, v, a8, a9, ba, Y, bb, l, bc, C, bd, be, bf, D, E int32
	var F, G, H, bg, bh, bi, bj, bk, bl, h, bm, bn, bo int32
	I = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	J = l0
	n = l1
	i = l2
	j = l3
	K = l4
	w = I
h:
	ak = m.G1
	if ak == 2 {
		goto i
	}
	o = I
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	p = J
	g = K
l:
	at = m.G1
	if at == 0 {
		goto m
	}
n:
	av = m.G1
	N = 0
	if base.B2i32(av == N)|base.B2i32(o == N) != 0 {
		goto o
	}
	V = p
p:
	d = V
e:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	k = i
	u = j
	v = w
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
	l = d
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
x:
	C = l
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
a:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	J = ae
	n = aj
	i = af
	j = ag
	K = ah
	w = ai
	goto h
b:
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = G
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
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
	o = aq
	goto j
k:
	as = m.G0
	L = as - 16
	m.G0 = L
	p = 2
	g = L
	goto l
m:
	switch i {
	case 0:
		d = p
		goto e
	case 1:
		goto B
	default:
	}
	goto n
B:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	d = au
	goto e
o:
	x = 0
	aw = m.G1
	if aw == 2 {
		goto C
	}
	e = i
	r = j
	O = x
	y = x
D:
	aF = m.G1
	if aF == 2 {
		goto E
	}
	z = x
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	s = O
H:
	aO = m.G1
	P = 0
	if base.B2i32(aO == P)|base.B2i32(z == P) != 0 {
		goto I
	}
	c = s
J:
	aR = m.G1
	if aR != 0 {
		goto K
	}
	A = base.B2i32(e <= 0)
L:
	aS = m.G1
	if aS == 0 {
		goto M
	}
N:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(z == 1) != 0 {
		goto O
	}
P:
	aV = m.G1
	if aV == 0 {
		goto Q
	}
c:
	aW = m.G1
	if aW == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = m.G1
	if a6 == 1 {
		D = p
		E = i
		F = j
		G = w
		H = 0
		goto b
	}
	V = B
	goto p
C:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = aB
	r = aE
	O = aC
	y = aD
	goto D
f:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = U
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = T
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	B = 0
	goto d
E:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	z = aL
	goto F
G:
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
	s = aN
	goto H
I:
	m.StepsLeft = b - 1
	aP = Fn1414(m, s, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		S = s
		T = y
		U = 0
		goto f
	}
	c = aP
	goto J
K:
	A = y
	goto L
M:
	if A != 0 {
		goto c
	}
	if r == 0 {
		goto c
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn1418(m, c, 0, e, r, c)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aU = m.G1
	if aU == Q {
		S = c
		T = A
		U = Q
		goto f
	}
	goto P
Q:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R&-4161537 | e<<15
	B = c
	goto d
R:
	B = c
	goto d
q:
	W = n + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	k = W
	u = X
	v = base.B2i32(X != 10)
	goto r
s:
	if v != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(g))) = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	if d == 0 {
		goto a
	}
	if d&3 == 0 {
		C = d
		goto y
	}
	goto a
u:
	m.StepsLeft = b - 1
	ba = Fn7131(m, 2, g)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bb = m.G1
	if bb == Y {
		D = d
		E = k
		F = u
		G = v
		H = Y
		goto b
	}
	l = ba
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l == 0 {
		goto a
	}
	if l&3 != 0 {
		goto a
	}
	goto x
z:
	m.StepsLeft = b - 1
	Fn2819(m, n, C)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		D = C
		E = k
		F = u
		G = v
		H = 2
		goto b
	}
	goto a
A:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn2147(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, u, U, V, W, X, v, k, Y, w, x, Z, e, aa, l int32
	var y, z, A, B, c, ab, n, C, ac, f, ad, o, ae, af, p, g int32
	var D, q, E, r, F, G, H, ag, h, ah, I, J, K, ai, i, aj int32
	var s, t, ak, L, N, al, O, P, am, Q, an, ao, ap, aq, R, ar int32
	var j, as, S int32
	var at, au, av int64
	T = m.G0
	d = T - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	if u != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
		V = *(*int32)(unsafe.Add(a, _consts[29]))
		if V == 0 {
			W = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
			X = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
			v = X
			k = W
		} else {
			v = u
			k = U
		}
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
		w = *(*int32)(unsafe.Add(a, _consts[31]))
		if w == 0 {
			x = 12
			Z = m.G0
			e = Z - 16
			m.G0 = e
			m.StepsLeft = b - 1
			Fn6444(m, e+x)
			a = m.M
			b = m.StepsLeft
			aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
			if uint32(d+x) < uint32(aa) {
				l = 1
			} else {
				l = -1
			}
			*(*int32)(unsafe.Add(a, _consts[31])) = l
			m.G0 = e + 16
			y = l
		} else {
			y = w
		}
		z = *(*int32)(unsafe.Add(a, _consts[32]))
		A = 0
		if y <= A {
			B = Y - z
		} else {
			B = A
		}
		c = v + B
		at = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
		au = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = au
		av = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
		*(*int64)(unsafe.Add(a, uint32(c))) = av
		ab = *(*int32)(unsafe.Add(a, uint32(c)))
		n = *(*int32)(unsafe.Add(a, _consts[31]))
		if n == 0 {
			C = 12
			ac = m.G0
			f = ac - 16
			m.G0 = f
			m.StepsLeft = b - 1
			Fn6444(m, f+C)
			a = m.M
			b = m.StepsLeft
			ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
			if uint32(d+C) < uint32(ad) {
				o = 1
			} else {
				o = -1
			}
			*(*int32)(unsafe.Add(a, _consts[31])) = o
			m.G0 = f + 16
			ae = *(*int32)(unsafe.Add(a, _consts[32]))
			af = *(*int32)(unsafe.Add(a, _consts[31]))
			p = af
			g = ae
			D = o
		} else {
			p = n
			g = z
			D = n
		}
		q = c + 12
		E = *(*int32)(unsafe.Add(a, uint32(c+8)))
		*(*int32)(unsafe.Add(a, uint32(q))) = E
		r = c + 4
		F = 0
		if D <= F {
			G = E
		} else {
			G = F
		}
		*(*int32)(unsafe.Add(a, uint32(r))) = ab + G
		if p != 0 {
			t = p
		} else {
			H = 12
			ag = m.G0
			h = ag - 16
			m.G0 = h
			m.StepsLeft = b - 1
			Fn6444(m, h+H)
			a = m.M
			b = m.StepsLeft
			ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
			if uint32(d+H) < uint32(ah) {
				I = 1
			} else {
				I = -1
			}
			*(*int32)(unsafe.Add(a, _consts[31])) = I
			m.G0 = h + 16
			J = *(*int32)(unsafe.Add(a, _consts[31]))
			if J != 0 {
				t = J
			} else {
				K = 12
				ai = m.G0
				i = ai - 16
				m.G0 = i
				m.StepsLeft = b - 1
				Fn6444(m, i+K)
				a = m.M
				b = m.StepsLeft
				aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
				if uint32(d+K) < uint32(aj) {
					s = 1
				} else {
					s = -1
				}
				*(*int32)(unsafe.Add(a, _consts[31])) = s
				m.G0 = i + 16
				t = s
			}
		}
		ak = *(*int32)(unsafe.Add(a, uint32(r)))
		L = 0
		if L < t {
			N = g
		} else {
			N = L - g
		}
		*(*int32)(unsafe.Add(a, uint32(r))) = ak + N
		al = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = al - g
		O = 24
		P = k + 4
		am = *(*int32)(unsafe.Add(a, uint32(P)))
		*(*int32)(unsafe.Add(a, uint32(c+O))) = am
		*(*int32)(unsafe.Add(a, uint32(P))) = c
		Q = k + 28
		an = *(*int32)(unsafe.Add(a, uint32(Q)))
		*(*int32)(unsafe.Add(a, uint32(Q))) = an - 1
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
		ap = *(*int32)(unsafe.Add(a, uint32(ao+O)))
		if ap == 0 {
		} else {
			aq = *(*int32)(unsafe.Add(a, _consts[31]))
			if aq != 0 {
			} else {
				R = 12
				ar = m.G0
				j = ar - 16
				m.G0 = j
				m.StepsLeft = b - 1
				Fn6444(m, j+R)
				a = m.M
				b = m.StepsLeft
				as = *(*int32)(unsafe.Add(a, uint32(j)+12))
				if uint32(d+R) < uint32(as) {
					S = 1
				} else {
					S = -1
				}
				*(*int32)(unsafe.Add(a, _consts[31])) = S
				m.G0 = j + 16
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = 0
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = 0
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn2168(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, P, Q, R, S, T, i, U, V, W, X, f, g, E, F, Y int32
	var Z, aa, ab, ac, ad, ae, j, af, ag, G, ah, ai, k, c, aj, l int32
	var d, ak, al, am, e, n, o, an, h, ao, H, p, ap, aq, u, ar int32
	var I, v, as, q, at, au, J, av, K, L, w, aw, x, r, y, ax int32
	var ay, az, aA, aB, aC, aD, aE, z, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var N, aN, aO, aP, aQ, aR, aS, aT, O, aU, aV, aW, aX, aY, aZ, a0 int32
	var A, B, C, D, a1, a2, a3, a4, a5, a6, s, a7, a8, a9 int32
	t = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	f = l0
	g = l1
	E = t
	F = t
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	j = t
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	k = E
	c = F
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	e = f
	n = g
	o = k
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	h = n
l:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(j == H) != 0 {
		goto m
	}
	u = o
n:
	ar = m.G1
	if ar == 0 {
		L = h
		w = u
		goto o
	}
	I = h
	v = u
p:
	as = m.G1
	if as != 0 {
		goto q
	}
	q = c + 12
r:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	K = v
t:
	L = q
	w = K
o:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	x = e
	r = L
	y = w
b:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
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
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = U
	g = X
	E = V
	F = W
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = D
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = A
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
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
	j = ae
	goto f
g:
	ag = m.G0
	G = ag - 16
	m.G0 = G
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	k = base.B2i32(ai == f)
	c = G
	goto h
i:
	if k != 0 {
		x = f
		r = g
		y = k
		goto b
	}
	l = f
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))))
		e = l
		n = base.B2i32(am&7 != 2)
		o = d
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	if d != al {
		l = d
		goto y
	}
	x = d
	r = g
	y = d
	goto b
k:
	if n != 0 {
		I = n
		v = o
		goto p
	}
	h = c + 12
	goto l
m:
	p = 0
	m.StepsLeft = b - 1
	ap = Fn2153(m, e, -1, h, p, p, p)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		A = e
		B = h
		C = o
		D = p
		goto a
	}
	u = ap
	goto n
q:
	q = I
	goto r
s:
	m.StepsLeft = b - 1
	au = Fn2164(m, e, -1, q, 0)
	a = m.M
	b = m.StepsLeft
	J = 1
	av = m.G1
	if av == J {
		A = e
		B = q
		C = v
		D = J
		goto a
	}
	K = au
	goto t
u:
	m.G0 = c + 16
	m.StepsLeft = b
	return w
v:
	ay = m.G1
	if ay == 2 {
		goto z
	}
	z = r
A:
	aF = m.G1
	aG = m.G1
	if aG == 2 {
		goto B
	}
	N = 0
C:
	if base.B2i32(aF == 0)|base.B2i32(N == 0) != 0 {
		goto D
	}
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
G:
	aZ = m.G1
	if aZ == 1 {
		A = x
		B = r
		C = y
		D = 2
		goto a
	}
	goto w
z:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	z = aE
	goto A
H:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = z
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + O
	goto G
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = aM
	goto C
D:
	m.StepsLeft = b - 1
	Fn2486(m, z, 6, 10)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto H
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2363(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, u, i int32
	var ag, ah, L, N, O, a2, a3, a4, a5, a6, a7, a8, B, a9, ba, ai int32
	var aj, bb, ak, al, am, an, bc, P, bd, Q, j, be, bf, C, bg, ao int32
	var k, bh, bi, bj, bk, bl, v, bm, bn, bo, bp, bq, l, ap, aq, ar int32
	var as, br, bs, bt, bu, bv, bw, bx, at, by, bz, R, D, bA, bB, au int32
	var av, S, T, w, U, aw, bC, E, bD, bE, ax, ay, F, G, bF, az int32
	var bG, aA, bH, bI, aB, bJ, bK, bL, V, aC, bM, bN, aD, x, bO, bP int32
	var bQ, bR, bS, bT, bU, y, bV, bW, bX, aE, bY, H, bZ, b0, I, b1 int32
	var b2, aF, b3, W, b4, X, b5, aG, Y, b6, Z, b7, b8, b9, ca, cb int32
	var n, cc, cd, ce, cf, cg, ch, c, e, J, aa, aH, aI, ci, cj, ck int32
	var cl, cm, cn, co, f, cp, cq, aJ, cr, z, g, cs, aK, ct, cu, cv int32
	var aL, cw, aM, cx, o, cy, K, cz, cA, cB, aN, aO, cC, A, cD, cE int32
	var cF, cG, cH, aP, cI, cJ, cK, cL, cM, p, q, r, cN, cO, cP, cQ int32
	var cR, cS, s, cT, cU, cV, cW, cX, ab, ac, ad, ae, af, cY, cZ, c0 int32
	var c1, c2, c3, h, c4, c5, c6 int32
	_, _ = cF, cI
	t = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	u = l0
	i = l1
	ag = t
	ah = t
	L = t
	N = t
	O = 16920318
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	B = t
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	Q = ag
	j = ah
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	C = Q
p:
	bg = m.G1
	ao = 0
	if base.B2i32(bg == ao)|base.B2i32(B == ao) != 0 {
		goto q
	}
	H = C
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	I = L
t:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(B == 1) != 0 {
		goto u
	}
	W = i
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	Y = u
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(B == 2) != 0 {
		goto y
	}
c:
	cX = m.G1
	if cX == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = a1
	i = aX
	ag = aY
	ah = aZ
	L = a0
	N = aW
	O = aV
	goto j
d:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = af
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ae
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 28
	m.StepsLeft = b
	return
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	B = a8
	goto l
m:
	ba = m.G0
	ai = 16
	aj = ba - ai
	m.G0 = aj
	bb = m.G0
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	if ak != 0 {
		P = ak
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bb-ai)+12)) = al
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if an == am {
		P = am
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(an+12)))
	P = bc
e:
	bd = *(*int32)(unsafe.Add(a, uint32(P+312)))
	Q = base.B2i32(bd == 2)
	j = aj
	goto n
o:
	if Q != 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, _consts[35]))
	if bf&2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	C = j + 12
	goto p
q:
	k = 0
	bh = m.G1
	if bh == 2 {
		goto B
	}
	l = C
	ap = k
	aq = k
	ar = k
	as = k
C:
	br = m.G1
	if br == 2 {
		goto D
	}
	at = k
E:
	by = m.G1
	if by == 0 {
		goto F
	}
	S = ap
	T = aq
	w = ar
	U = as
	aw = k
G:
	bC = m.G1
	if bC == 0 {
		goto H
	}
	F = S
	G = T
I:
	bF = m.G1
	if G != 0 {
		goto J
	}
	az = 1
K:
	if az != 0 {
		goto L
	}
M:
	bK = m.G1
	if bK == 0 {
		goto N
	}
	aD = w
O:
	x = aD
b:
	bO = m.G1
	if bO == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bY = m.G1
	if bY == 1 {
		ab = u
		ac = i
		ad = C
		ae = L
		af = 0
		goto d
	}
	H = aE
	goto r
B:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	l = bm
	ap = bn
	aq = bq
	ar = bo
	as = bp
	goto C
Q:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = U
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	aE = 0
	goto f
D:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	at = bx
	goto E
F:
	bz = m.G0
	R = bz - 16
	m.G0 = R
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = D
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	bB = *(*int32)(unsafe.Add(a, uint32(D+4)))
	au = bA + bB<<2
	av = *(*int32)(unsafe.Add(a, uint32(D+8)))
	S = av
	T = au
	w = 0
	U = R
	aw = base.B2i32(uint32(au) <= uint32(av))
	goto G
H:
	if aw == 0 {
		goto R
	}
S:
	if l == 0 {
		x = w
		goto b
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	x = ay
	goto b
T:
	F = E
	G = base.B2i32(l == 0)
	goto I
R:
	E = S
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(E+16)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if bE&128 == 0 {
		goto T
	}
	ax = E + 28
	if uint32(ax) < uint32(T) {
		E = ax
		goto U
	}
	goto S
J:
	az = bF
	goto K
L:
	bG = m.G1
	aA = 0
	if base.B2i32(bG == aA)|base.B2i32(at == aA) != 0 {
		goto V
	}
	aB = G
W:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
Y:
	goto M
V:
	m.StepsLeft = b - 1
	bH = Fn7396(m, F)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto Q
	}
	aB = bH
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	goto Y
N:
	bL = *(*int32)(unsafe.Add(a, uint32(F+8)))
	m.StepsLeft = b - 1
	V = Fn4020(m, bL)
	a = m.M
	b = m.StepsLeft
	if V == 2 {
		x = w
		goto b
	}
	aC = V + 16
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if bM&32 == 0 {
		x = aC
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bN
	goto O
P:
	m.G0 = U + 16
	aE = x
	goto f
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	I = b0
	goto t
u:
	m.StepsLeft = b - 1
	b2 = Fn2352(m, 0, H, I, u, i)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b3 = m.G1
	if b3 == aF {
		ab = u
		ac = i
		ad = H
		ae = I
		af = aF
		goto d
	}
	W = b2
	goto v
w:
	X = *(*int32)(unsafe.Add(a, _consts[36]))
	if X&1 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	b5 = Fn6298(m, X)
	a = m.M
	b = m.StepsLeft
	aG = b5
aa:
	Y = aG
	goto x
Z:
	aG = X<<8 | 14
	goto aa
y:
	Z = 0
	b7 = m.G1
	if b7 == 2 {
		goto ab
	}
	c = W
	e = O
	J = N
	aa = Y
	aH = Z
	aI = Z
ac:
	ci = m.G1
	if ci == 2 {
		goto ad
	}
	f = Z
ae:
	cp = m.G1
	if cp == 0 {
		goto af
	}
	z = aH
	g = aI
ag:
	cs = m.G1
	aK = 0
	if base.B2i32(cs == aK)|base.B2i32(f == aK) != 0 {
		goto ah
	}
ai:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 1) != 0 {
		goto aj
	}
	aM = z
ak:
	cx = m.G1
	if cx != 0 {
		goto al
	}
	o = base.B2i32(e == 0)
am:
	cy = m.G1
	if cy == 0 {
		goto an
	}
	K = e
ao:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 2) != 0 {
		goto ap
	}
	aN = K
aq:
	aO = aN
ar:
	cC = m.G1
	if cC != 0 {
		goto as
	}
	A = base.B2i32(J == 0)
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
av:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 3) != 0 {
		goto aw
	}
g:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 4) != 0 {
		goto ax
	}
ay:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
aA:
	cM = m.G1
	if cM == 0 {
		goto aB
	}
h:
	cW = m.G1
	if cW == 1 {
		ab = Y
		ac = W
		ad = H
		ae = I
		af = 2
		goto d
	}
	goto c
ab:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	cd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = cc
	e = ch
	J = cd
	aa = ce
	aH = cf
	aI = cg
	goto ac
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = r
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	goto h
ad:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	f = co
	goto ae
af:
	cq = m.G0
	aJ = cq - 32
	m.G0 = aJ
	cr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	z = cr - 1
	g = aJ
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5915(m, c, z)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		p = e
		q = z
		r = 0
		goto a
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	cv = Fn5919(m, c, 16878404, 14)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cw = m.G1
	if cw == aL {
		p = e
		q = z
		r = aL
		goto a
	}
	aM = cv
	goto ak
al:
	o = aM
	goto am
an:
	if o != 0 {
		aO = e
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	K = g + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	cA = Fn5791(m, c, 16805606, K)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		p = K
		q = o
		r = 2
		goto a
	}
	aN = cA
	goto aq
as:
	A = aO
	goto at
au:
	if A != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	goto av
aw:
	m.StepsLeft = b - 1
	cF = Fn5791(m, c, 16882043, g)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = A
		q = o
		r = 3
		goto a
	}
	goto g
ax:
	aP = 1
	m.StepsLeft = b - 1
	cI = Fn5919(m, c, 16976653, aP)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == aP {
		p = A
		q = o
		r = 4
		goto a
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2354(m, c, aa)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		p = A
		q = o
		r = 5
		goto a
	}
	goto aA
aB:
	m.G0 = g + 32
	goto h
z:
	m.G0 = j + 16
	goto A
}
func Fn2530(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aT, aU, aV, aW, aX, x, aY, aZ, a0, a1, N, y, z, g, a2 int32
	var a3, a4, a5, a6, a7, a8, c, a9, af, d, ba, bb, bc, bd, be, ag int32
	var bf, bg, ah, ai, bh, bi, bj, bk, bl, bm, bn, aj, bo, bp, O, A int32
	var bq, br, ak, al, am, B, P, an, ao, bs, Q, ap, bt, aq, R, S int32
	var bu, ar, as, bv, bw, C, bx, by, bz, bA, bB, bC, bD, at, bE, bF int32
	var bG, au, bH, h, bI, e, bJ, bK, bL, bM, bN, i, bO, bP, bQ, bR int32
	var bS, av, aw, ax, T, D, bT, bU, bV, bW, bX, bY, bZ, E, b0, b1 int32
	var ay, b2, b3, j, F, G, b4, az, b5, aA, b6, b7, U, b8, H, b9 int32
	var aB, I, ca, cb, aC, cc, k, cd, aD, aE, V, W, ce, cf, cg, aF int32
	var ch, aG, ci, X, Y, Z, aa, cj, ck, cl, cm, cn, co, l, cp, cq int32
	var cr, aH, aI, cs, f, ct, cu, J, aJ, n, aK, aL, cv, aM, o, p int32
	var cw, aN, cx, cy, cz, ab, aO, aP, ac, ad, cA, cB, q, cC, aQ, cD int32
	var cE, cF, ae, cG, K, cH, aR, cI, cJ, aS, cK, r, s, t, u, v int32
	var cL, cM, cN, cO, cP, cQ, L, cR, cS, cT int32
	w = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	N = l0
	y = w
	z = w
	g = w
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = w
i:
	a9 = m.G1
	af = 0
	if base.B2i32(a9 == af)|base.B2i32(c == af) != 0 {
		goto j
	}
	h = N
k:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(c == 1) != 0 {
		goto l
	}
	f = y
m:
	ct = m.G1
	cu = m.G1
	if cu != 0 {
		goto n
	}
	J = base.B2i32(h == 0)
o:
	if J != 0 {
		goto p
	}
	aJ = 1
q:
	if aJ != 0 {
		goto r
	}
	aP = h
	ac = J
	ad = g
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	q = aP
u:
	cC = m.G1
	if q != 0 {
		goto v
	}
	aQ = 1
w:
	if aQ != 0 {
		goto x
	}
	K = q
y:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(c == 4) != 0 {
		goto z
	}
	aS = K
A:
	cK = m.G1
	if cK == 0 {
		goto B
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
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	N = aY
	y = a1
	z = aZ
	g = a0
	goto g
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = v
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = r
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = u
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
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
	c = a8
	goto i
j:
	d = 0
	ba = m.G1
	if ba == 2 {
		goto C
	}
	ah = d
	ai = d
D:
	bh = m.G1
	if bh == 2 {
		goto E
	}
	aj = d
F:
	bo = m.G1
	if bo == 0 {
		goto G
	}
	am = d
	B = ah
	P = ai
	an = d
	ao = d
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	S = B
J:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(aj == ar) != 0 {
		goto K
	}
L:
	bw = m.G1
	if bw == 0 {
		goto M
	}
	C = S
b:
	bx = m.G1
	if bx == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		r = N
		s = y
		t = z
		u = g
		v = 0
		goto a
	}
	h = au
	goto k
C:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bg
	ai = bf
	goto D
O:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = as
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(at))) = P
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = S
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	au = 0
	goto d
E:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aj = bn
	goto F
G:
	bp = m.G0
	O = bp - 16
	m.G0 = O
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = A
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	br = *(*int32)(unsafe.Add(a, uint32(A+4)))
	ak = bq + br<<2
	al = *(*int32)(unsafe.Add(a, uint32(A+8)))
	am = al
	B = 0
	P = O
	an = ak
	ao = base.B2i32(uint32(ak) <= uint32(al))
	goto H
I:
	if ao != 0 {
		C = B
		goto b
	}
	Q = am
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bt&128 == 0 {
		goto Q
	}
	aq = Q + 28
	if uint32(aq) < uint32(an) {
		Q = aq
		goto P
	}
	C = B
	goto b
Q:
	m.StepsLeft = b - 1
	R = Fn6960(m, ap)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		C = R
		goto b
	}
	S = R
	goto J
K:
	as = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16864058, as)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = P + 16
	au = C
	goto d
l:
	e = 0
	bJ = m.G1
	if bJ == 2 {
		goto R
	}
	av = e
	aw = e
	ax = e
	T = e
	D = e
S:
	bT = m.G1
	if bT == 2 {
		goto T
	}
	E = e
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	j = av
	F = aw
	G = ax
W:
	b4 = m.G1
	if F != 0 {
		goto X
	}
	az = 1
Y:
	if az != 0 {
		goto Z
	}
	H = j
aa:
	b9 = m.G1
	if b9 == 0 {
		goto ab
	}
	I = F
ac:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(E == 1) != 0 {
		goto ad
	}
	k = H
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	V = I
	W = D
ag:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(E == 2) != 0 {
		goto ah
	}
	aF = T
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
ak:
	aG = k
al:
	ci = m.G1
	if ci == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = 1
	cs = m.G1
	if cs == aI {
		r = h
		s = y
		t = z
		u = g
		v = aI
		goto a
	}
	f = aH
	goto m
R:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 20
	bN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	av = bO
	aw = bP
	ax = bQ
	T = bS
	D = bR
	goto S
c:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aa
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = T
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	aH = 0
	goto e
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	E = bZ
	goto U
V:
	b1 = m.G0
	ay = b1 - 16
	m.G0 = ay
	b2 = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	b3 = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	j = b2
	F = base.B2i32(b3 == 0)
	G = ay
	goto W
X:
	az = b4
	goto Y
Z:
	b5 = m.G1
	aA = 0
	if base.B2i32(b5 == aA)|base.B2i32(E == aA) != 0 {
		goto an
	}
	U = j
ao:
	b8 = m.G1
	if b8 == 0 {
		aG = U
		goto al
	}
	H = U
	goto aa
an:
	m.StepsLeft = b - 1
	b6 = Fn2815(m, j, 8199, 24)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		X = j
		Y = F
		Z = D
		aa = 0
		goto c
	}
	U = b6
	goto ao
ab:
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aB
	I = aB
	goto ac
ad:
	m.StepsLeft = b - 1
	cb = Fn2814(m, I, H, 7, 24)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cc = m.G1
	if cc == aC {
		X = H
		Y = I
		Z = D
		aa = aC
		goto c
	}
	k = cb
	goto ae
af:
	aD = k + 20
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = k + 12
	*(*int64)(unsafe.Add(a, uint32(aE))) = 0
	V = aD
	W = aE
	goto ag
ah:
	m.StepsLeft = b - 1
	cf = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		X = k
		Y = V
		Z = W
		aa = 2
		goto c
	}
	aF = cf
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	goto ak
am:
	m.G0 = G + 16
	aH = aG
	goto e
n:
	J = z
	goto o
p:
	aJ = ct
	goto q
r:
	n = h
	aK = J
	aL = g
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto aq
	}
	o = aK
	p = aL
ar:
	cw = m.G1
	aN = 0
	if p&base.B2i32(cw == aN) == aN {
		goto as
	}
at:
	cz = m.G1
	if cz == 0 {
		goto au
	}
	aO = n
av:
	aP = aO
	ac = o
	ad = p
	goto s
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = aM
	p = base.B2i32(aM == 2)
	goto ar
as:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(c == 2) != 0 {
		goto aw
	}
ax:
	goto at
aw:
	m.StepsLeft = b - 1
	Fn3086(m, o, 1630, f)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		r = n
		s = f
		t = o
		u = p
		v = 2
		goto a
	}
	goto ax
au:
	ab = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ab != 0 {
		n = ab
		aK = o
		aL = p
		goto ap
	}
	aO = ab
	goto av
t:
	cB = *(*int32)(unsafe.Add(a, _consts[37]))
	q = cB
	goto u
v:
	aQ = cC
	goto w
x:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(c == 3) != 0 {
		goto ay
	}
	ae = q
az:
	cG = m.G1
	if cG == 0 {
		goto aA
	}
aB:
	K = ae
	goto y
ay:
	m.StepsLeft = b - 1
	cE = Fn6292(m, 16821368, 4)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		r = q
		s = f
		t = ac
		u = ad
		v = 3
		goto a
	}
	ae = cE
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[37])) = ae
	goto aB
z:
	aR = 0
	m.StepsLeft = b - 1
	cI = Fn6978(m, f, K, aR, aR)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		r = K
		s = f
		t = ac
		u = ad
		v = 4
		goto a
	}
	aS = cI
	goto A
B:
	m.StepsLeft = b
	return aS
}
func Fn2635(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a5, a6, a7, a8, a9, F, ba, bb, bc, bd, c, ap, aq, q, be int32
	var bf, bg, bh, bi, bj, bk, h, bl, bm, ar, as, G, Y, bn, at, Z int32
	var bo, au, bp, bq, d, br, H, bs, I, aa, av, aw, bt, bu, ab, J int32
	var ax, i, ac, bv, bw, ay, bx, r, by, az, aA, bz, bA, ad, aB, aC int32
	var bB, bC, ae, K, L, bD, bE, bF, bG, bH, bI, af, bJ, bK, bL, N int32
	var ag, ah, bM, bN, bO, bP, bQ, bR, bS, bT, aD, aE, bU, bV, aF, bW int32
	var bX, bY, bZ, b0, b1, b2, ai, b3, b4, b5, aG, b6, aH, f, j, k int32
	var l, b7, O, b8, b9, ca, cb, cc, P, cd, ce, cf, cg, e, aI, aJ int32
	var Q, ch, ci, cj, ck, cl, cm, cn, n, co, cp, aK, cq, s, o, cr int32
	var aL, cs, aM, ct, cu, p, cv, aN, cw, aj, aO, ak, R, cx, cy, aP int32
	var cz, S, cA, T, al, cB, cC, cD, t, u, cE, cF, cG, U, cH, cI int32
	var cJ, cK, aQ, aR, aS, cL, cM, am, cN, cO, cP, v, w, x, y, cQ int32
	var cR, cS, cT, cU, cV, V, cW, cX, cY, aT, cZ, W, c0, aU, c1, c2 int32
	var c3, c4, c5, aV, c6, c7, g, aW, c8, c9, da, db, dc, dd, de, aX int32
	var df, dg, an, dh, di, ao, dj, aY, aZ, dk, dl, a0, a1, dm, dn, do int32
	var dp, dq, dr, ds, a2, dt, du, dv, a3, dw, a4, dx, z, A, B, C int32
	var D, dy, dz, dA, dB, dC, dD, X, dE, dF, dG int32
	E = 0
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	c = l0
	ap = E
	aq = E
	q = E
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	h = E
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	G = ap
	Y = aq
p:
	bn = m.G1
	if G != 0 {
		goto q
	}
	at = 1
r:
	Z = 0
	bo = m.G1
	if base.B2i32(bo == Z)|base.B2i32(h == Z) != 0 {
		goto s
	}
	au = Z
t:
	if au != 0 {
		goto u
	}
	d = Y
v:
	br = m.G1
	if br != 0 {
		goto w
	}
	H = base.B2i32(d&-3 == 0)
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	i = H
	ac = q
z:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	r = ac
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	K = i
	L = d
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	aH = c
F:
	f = aH
	j = K
	k = L
	l = r
c:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	W = f
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
	a4 = W
J:
	dx = m.G1
	if dx == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = ba
	ap = bb
	aq = bd
	q = bc
	goto l
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = D
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(X))) = z
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	m.StepsLeft = b
	return 0
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	h = bk
	goto n
o:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = 127
	as = int32(uint32(bm)>>22) & ar
	G = base.B2i32(as != ar)
	Y = as
	goto p
q:
	at = bn
	goto r
s:
	au = at
	goto t
u:
	m.StepsLeft = b - 1
	bp = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		z = c
		A = G
		B = Y
		C = q
		D = 0
		goto a
	}
	d = bp
	goto v
w:
	H = G
	goto x
y:
	if H != 0 {
		f = c
		j = H
		k = d
		l = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[38]))
	if I == d {
		f = c
		j = I
		k = d
		l = q
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[39]))
	if aa != 0 {
		J = aa
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[40]))
	if av < 0 {
		J = aa
		goto d
	}
	aw = av & 16777215
	bt = *(*int32)(unsafe.Add(a, _consts[24]))
	if aw < bt {
		goto L
	}
	ab = 0
M:
	*(*int32)(unsafe.Add(a, _consts[39])) = ab
	J = ab
d:
	ax = base.B2i32(J == 0)
	if J == 0 {
		f = c
		j = I
		k = d
		l = ax
		goto c
	}
	i = I
	ac = ax
	goto z
L:
	bu = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[26])))
	ab = bu
	goto M
A:
	m.StepsLeft = b - 1
	bw = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bx = m.G1
	if bx == ay {
		z = c
		A = i
		B = d
		C = ac
		D = ay
		goto a
	}
	r = bw
	goto B
C:
	if r != 0 {
		f = c
		j = i
		k = d
		l = r
		goto c
	}
	az = 0
	if d < az {
		ad = az
		goto e
	}
	aA = d & 16777215
	bz = *(*int32)(unsafe.Add(a, _consts[24]))
	if bz <= aA {
		ad = 0
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aA<<4)+uint32(_consts[26])))
	ad = bA
e:
	aB = 0
	if i < aB {
		ae = aB
		goto f
	}
	aC = i & 16777215
	bB = *(*int32)(unsafe.Add(a, _consts[24]))
	if bB <= aC {
		ae = 0
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aC<<4)+uint32(_consts[26])))
	ae = bC
f:
	K = ae
	L = ad
	goto D
E:
	bE = m.G1
	if bE == 2 {
		goto N
	}
	N = c
	ag = L
	ah = K
O:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto P
	}
	aD = 0
Q:
	if base.B2i32(bM == 0)|base.B2i32(aD == 0) != 0 {
		goto R
	}
	aF = N
S:
	bW = m.G1
	if bW == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b6 = m.G1
	if b6 == 1 {
		z = c
		A = K
		B = L
		C = r
		D = 2
		goto a
	}
	aH = aG
	goto F
N:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	bK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(af)+8))
	N = bJ
	ag = bK
	ah = bL
	goto O
U:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aE
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	aG = 0
	goto g
P:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aD = bT
	goto Q
R:
	aE = 0
	m.StepsLeft = b - 1
	bU = Fn5910(m, N, ag, ah, aE, 2)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto U
	}
	aF = bU
	goto S
T:
	aG = aF
	goto g
G:
	O = 0
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	e = f
	aI = O
	aJ = O
	Q = O
W:
	ch = m.G1
	if ch == 2 {
		goto X
	}
	n = O
Y:
	co = m.G1
	if co == 0 {
		goto Z
	}
	s = aI
	o = aJ
aa:
	cr = m.G1
	if s != 0 {
		goto ab
	}
	aL = 1
ac:
	if aL != 0 {
		goto ad
	}
	ak = s
	R = Q
ae:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(n == 1) != 0 {
		goto af
	}
	S = ak
ag:
	cA = m.G1
	if cA == 0 {
		goto ah
	}
	T = S
	al = R
h:
	cB = m.G1
	if cB == 0 {
		goto ai
	}
	t = T
	u = al
aj:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(n == 2) != 0 {
		goto ak
	}
	U = e
al:
	cH = m.G1
	if cH == 0 {
		goto am
	}
an:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(n == 3) != 0 {
		goto ao
	}
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	aQ = U
	aR = t
	aS = u
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	am = aQ
at:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(n == 4) != 0 {
		goto au
	}
av:
	cP = m.G1
	if cP == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cZ = m.G1
	if cZ == 1 {
		z = f
		A = j
		B = k
		C = l
		D = 3
		goto a
	}
	W = aT
	goto H
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	ce = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	e = cd
	aI = cg
	aJ = ce
	Q = cf
	goto W
b:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = y
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = x
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	aT = 0
	goto i
X:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	n = cn
	goto Y
Z:
	cp = m.G0
	aK = cp - 16
	m.G0 = aK
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	s = base.B2i32(uint32(cq&532676608) < 12582912)
	o = aK
	goto aa
ab:
	aL = cr
	goto ac
ad:
	cs = m.G1
	aM = 0
	if base.B2i32(cs == aM)|base.B2i32(n == aM) != 0 {
		goto ax
	}
	p = s
ay:
	cv = m.G1
	if cv == 0 {
		goto az
	}
	aO = Q
aA:
	ak = p
	R = aO
	goto ae
ax:
	m.StepsLeft = b - 1
	ct = Fn2637(m, e)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		v = e
		w = s
		x = Q
		y = 0
		goto b
	}
	p = ct
	goto ay
az:
	aN = *(*int32)(unsafe.Add(a, uint32(p+12)))
	cw = base.B2i32(aN != 1)
	if aN != 1 {
		T = p
		al = cw
		goto h
	}
	m.StepsLeft = b - 1
	aj = Fn1916(m, p)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		T = p
		al = aj
		goto h
	}
	aO = aj
	goto aA
af:
	m.StepsLeft = b - 1
	cy = Fn5969(m, e)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cz = m.G1
	if cz == aP {
		v = e
		w = ak
		x = R
		y = aP
		goto b
	}
	S = cy
	goto ag
ah:
	if S == 0 {
		aQ = e
		aR = S
		aS = R
		goto ar
	}
	m.G0 = o + 16
	aT = e
	goto i
ai:
	cC = *(*int32)(unsafe.Add(a, _consts[41]))
	cD = *(*int32)(unsafe.Add(a, uint32(T+4)))
	t = cD
	u = cC
	goto aj
ak:
	m.StepsLeft = b - 1
	cF = Fn6014(m, e)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		v = e
		w = t
		x = u
		y = 2
		goto b
	}
	U = cF
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2345(m, u, 16960164, o)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		v = U
		w = t
		x = u
		y = 3
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cM = *(*int32)(unsafe.Add(a, _consts[10]))
	am = cM
	goto at
au:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16852061, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		v = am
		w = aR
		x = aS
		y = 4
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aU = 0
	c1 = m.G1
	if c1 == 2 {
		goto aB
	}
	g = W
	aW = aU
aC:
	c8 = m.G1
	if c8 == 2 {
		goto aD
	}
	aX = aU
aE:
	df = m.G1
	if df == 0 {
		goto aF
	}
	an = aW
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
	ao = an
aI:
	dj = m.G1
	aY = 0
	if base.B2i32(dj == aY)|base.B2i32(aX == aY) != 0 {
		goto aJ
	}
	a0 = g
aK:
	a1 = a0
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dw = m.G1
	if dw == 1 {
		z = W
		A = j
		B = k
		C = l
		D = 4
		goto a
	}
	a4 = a3
	goto J
aB:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	g = c6
	aW = c7
	goto aC
aN:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = g
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ao
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	a3 = 0
	goto j
aD:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aX = de
	goto aE
aF:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	an = base.B2i32(dg&18432 == 2048)
	goto aG
aH:
	if an != 0 {
		a1 = g
		goto aL
	}
	m.StepsLeft = b - 1
	di = Fn4410(m, g)
	a = m.M
	b = m.StepsLeft
	ao = di
	goto aI
aJ:
	aZ = 1
	m.StepsLeft = b - 1
	dk = Fn5886(m, ao, g, aZ)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == aZ {
		goto aN
	}
	a0 = dk
	goto aK
aM:
	a3 = a1
	goto j
K:
	m.StepsLeft = b
	return a4
}
func Fn2671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aq, ar, as, at, au, j, av, aw, ax, ay, az, k, c, f, w int32
	var Q, aA, aB, aC, aD, aE, aF, aG, g, aH, R, aI, aJ, S, r, aK int32
	var T, U, x, aL, V, y, aM, aN, W, aO, h, X, aP, aQ, i, aR int32
	var Y, aS, aT, z, aU, aV, aW, aX, aY, A, aZ, a0, a1, B, d, Z int32
	var a2, a3, a4, a5, a6, a7, a8, C, a9, ba, D, aa, s, bb, bc, bd int32
	var ab, be, bf, E, bg, t, bh, bi, ac, bj, ad, bk, ae, af, bl, bm int32
	var bn, bo, bp, bq, F, br, bs, bt, ag, bu, u, bv, bw, bx, ah, ai int32
	var by, aj, bz, bA, bB, G, bC, bD, bE, bF, bG, H, bH, bI, bJ, I int32
	var e, ak, bK, bL, bM, bN, bO, bP, bQ, J, bR, bS, K, al, v, bT int32
	var bU, bV, am, bW, bX, L, bY, N, bZ, b0, an, b1, b2, ao, ap, b3 int32
	var b4, b5, b6, b7, b8, O, b9, ca, cb, cc, l, n, o, p, cd, ce int32
	var cf, cg, ch, ci, q, cj, ck, cl int32
	_, _ = bz, b0
	P = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	k = l0
	c = l1
	f = l2
	w = l3
	Q = P
i:
	aA = m.G1
	if aA == 2 {
		goto j
	}
	g = P
k:
	aH = m.G1
	if aH == 0 {
		goto l
	}
	r = Q
m:
	aK = m.G1
	if aK|w == 0 {
		goto n
	}
	x = w
o:
	aL = m.G1
	V = 0
	if base.B2i32(aL == V)|base.B2i32(g == V) != 0 {
		goto p
	}
	W = k
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	h = W
	X = x
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	i = X
u:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	u = c
y:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto z
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(i+r-1))))
	ah = base.B2i32(bx == 47)
A:
	if ah != 0 {
		goto B
	}
	ai = 1
C:
	if ai != 0 {
		goto D
	}
E:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = av
	c = az
	f = aw
	w = ax
	Q = ay
	goto i
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = p
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = r
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	m.StepsLeft = b
	return
j:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto k
l:
	R = c + 16
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aI&32 != 0 {
		goto H
	}
	S = R
I:
	r = S
	goto m
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aJ
	goto I
n:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	U = base.B2i32(T != 126)
	if T != 126 {
		h = k
		X = U
		goto s
	}
	x = U
	goto o
p:
	y = 0
	m.StepsLeft = b - 1
	aM = Fn2654(m, k, c, y, y, f)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		l = k
		n = c
		o = x
		p = y
		goto a
	}
	W = aM
	goto q
r:
	m.StepsLeft = b
	return
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	i = aQ
	goto u
v:
	m.StepsLeft = b - 1
	Fn5915(m, f, 0)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aS = m.G1
	if aS == Y {
		l = h
		n = c
		o = i
		p = Y
		goto a
	}
	goto w
x:
	z = 0
	aU = m.G1
	if aU == 2 {
		goto J
	}
	B = f
	d = c
	Z = z
K:
	a2 = m.G1
	if a2 == 2 {
		goto L
	}
	C = z
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
	aa = z
	s = Z
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
Q:
	bd = m.G1
	ab = 0
	if base.B2i32(bd == ab)|base.B2i32(C == ab) != 0 {
		goto R
	}
	E = d
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
U:
	t = E
V:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(C == 1) != 0 {
		goto W
	}
	ad = t
X:
	bk = m.G1
	if bk == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bu = m.G1
	if bu == 1 {
		l = h
		n = c
		o = i
		p = 2
		goto a
	}
	u = ag
	goto y
J:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = aZ
	d = a0
	Z = a1
	goto K
c:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = af
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = s
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	ag = 0
	goto b
L:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	C = a8
	goto M
N:
	ba = m.G0
	D = ba - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = d
	aa = base.B2i32(d == 0)
	s = D
	goto O
P:
	if aa != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc&31 == 5 {
		t = d
		goto V
	}
d:
	goto Q
R:
	m.StepsLeft = b - 1
	be = Fn4447(m, d, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		ae = d
		af = 0
		goto c
	}
	E = be
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	goto U
W:
	m.StepsLeft = b - 1
	bi = Fn5987(m, B, t)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bj = m.G1
	if bj == ac {
		ae = t
		af = ac
		goto c
	}
	ad = bi
	goto X
Y:
	m.G0 = s + 16
	ag = ad
	goto b
z:
	ah = u
	goto A
B:
	ai = bv
	goto C
D:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 3) != 0 {
		goto Z
	}
aa:
	goto E
Z:
	aj = 1
	m.StepsLeft = b - 1
	bz = Fn5919(m, f, 16923300, aj)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == aj {
		l = h
		n = u
		o = i
		p = 3
		goto a
	}
	goto aa
F:
	G = 0
	bC = m.G1
	if bC == 2 {
		goto ab
	}
	I = f
	e = h
	ak = G
ac:
	bK = m.G1
	if bK == 2 {
		goto ad
	}
	J = G
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	al = G
	v = ak
ag:
	bT = m.G1
	if bT == 0 {
		goto ah
	}
ai:
	bV = m.G1
	am = 0
	if base.B2i32(bV == am)|base.B2i32(J == am) != 0 {
		goto aj
	}
	L = e
ak:
	bY = m.G1
	if bY == 0 {
		goto al
	}
am:
	N = L
an:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(J == 1) != 0 {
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
e:
	cc = m.G1
	if cc == 1 {
		l = h
		n = u
		o = i
		p = 4
		goto a
	}
	goto G
ab:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	bI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = bH
	e = bI
	ak = bJ
	goto ac
f:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ap
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(O))) = I
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = v
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto e
ad:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	J = bQ
	goto ae
af:
	bS = m.G0
	K = bS - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = e
	al = base.B2i32(e == 0)
	v = K
	goto ag
ah:
	if al != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if bU&31 == 5 {
		N = e
		goto an
	}
g:
	goto ai
aj:
	m.StepsLeft = b - 1
	bW = Fn4447(m, e, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ao = e
		ap = 0
		goto f
	}
	L = bW
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	goto am
ao:
	m.StepsLeft = b - 1
	b0 = Fn5987(m, I, N)
	a = m.M
	b = m.StepsLeft
	an = 1
	b1 = m.G1
	if b1 == an {
		ao = N
		ap = an
		goto f
	}
	goto ap
aq:
	m.G0 = v + 16
	goto e
}
func Fn2700(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, av, aw, ax, ay, az, o, aA, aB, aC, X, d, Y, aD, aE, aF int32
	var aG, aH, aI, aJ, g, aK, aL, p, e, q, aM, Z, aN, aO, I, aP int32
	var r, aQ, aR, h, aS, J, aT, aU, aV, aW, aX, K, aY, aZ, a0, c int32
	var aa, ab, a1, a2, a3, a4, a5, a6, a7, i, a8, a9, ac, s, f, ba int32
	var bb, bc, j, bd, ad, be, ae, bf, bg, L, bh, k, bi, af, bj, ag int32
	var bk, N, bl, t, bm, bn, bo, ah, bp, bq, ai, u, aj, br, bs, bt int32
	var ak, bu, v, w, x, bv, bw, bx, by, bz, bA, O, bB, bC, bD, al int32
	var am, bE, y, bF, an, bG, z, bH, bI, bJ, bK, bL, bM, P, bN, bO int32
	var bP, A, Q, R, bQ, bR, bS, bT, bU, bV, bW, S, bX, ao, bY, bZ int32
	var T, b0, ap, b1, b2, aq, ar, b3, b4, b5, b6, b7, b8, U, b9, ca int32
	var cb, cc, cd, l, as, at, ce, cf, B, cg, ch, ci, au, cj, C, D int32
	var E, F, ck, cl, cm, cn, co, cp, G, cq, cr, cs int32
	var ct, n, cu, V, H int64
	W = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	X = l0
	d = l1
	Y = W
	n = 0
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	g = W
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	e = X
	q = Y
k:
	aM = m.G1
	Z = 0
	if base.B2i32(aM == Z)|base.B2i32(g == Z) != 0 {
		goto l
	}
	I = q
m:
	aP = m.G1
	if aP != 0 {
		goto n
	}
	r = base.B2i32(0 <= I)
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	h = r
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	y = d
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	z = e
u:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	l = z
	as = y
	at = h
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	B = as
	V = n
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	au = B
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(o)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = aA
	d = aC
	Y = aB
	n = ct
	goto g
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = F
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = H
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	m.StepsLeft = b
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	g = aJ
	goto i
j:
	aL = m.G0
	p = aL - 160
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = d
	e = p
	q = p + 8
	goto k
l:
	m.StepsLeft = b - 1
	aN = Fn2641(m, d, q)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		C = e
		D = d
		E = q
		H = n
		F = 0
		goto a
	}
	I = aN
	goto m
n:
	r = I
	goto o
p:
	if r != 0 {
		l = e
		as = d
		at = r
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, _consts[42]))
	h = aR
	goto q
r:
	J = 0
	aT = m.G1
	if aT == 2 {
		goto E
	}
	c = d
	aa = J
	ab = J
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	i = J
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	s = aa
	f = ab
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	j = s
L:
	bd = m.G1
	if j != 0 {
		goto M
	}
	ad = 1
N:
	if ad != 0 {
		goto O
	}
	k = j
P:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
	N = c
R:
	bl = m.G1
	if bl == 0 {
		goto S
	}
	t = N
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	ah = t
V:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	ai = ah
X:
	u = ai
	aj = k
Y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	ak = u
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 1
	bE = m.G1
	if bE == am {
		C = e
		D = d
		E = h
		H = n
		F = am
		goto a
	}
	y = al
	goto s
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = aY
	aa = a0
	ab = aZ
	goto F
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = f
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	al = 0
	goto c
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto H
I:
	a9 = m.G0
	ac = a9 - 16
	m.G0 = ac
	s = base.B2i32(c == 0)
	f = ac
	goto J
K:
	if s != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 == 5 {
		u = c
		aj = s
		goto Y
	}
d:
	bc = *(*int32)(unsafe.Add(a, _consts[43]))
	j = bc
	goto L
M:
	ad = bd
	goto N
O:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(i == ae) != 0 {
		goto ac
	}
	L = j
ad:
	bh = m.G1
	if bh == 0 {
		goto ae
	}
af:
	k = L
	goto P
ac:
	m.StepsLeft = b - 1
	bf = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		v = c
		w = j
		x = 0
		goto b
	}
	L = bf
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[43])) = L
	goto af
Q:
	af = 0
	m.StepsLeft = b - 1
	bj = Fn7116(m, c, k, af, af, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bk = m.G1
	if bk == ag {
		v = c
		w = k
		x = ag
		goto b
	}
	N = bj
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	t = f + 12
	goto T
U:
	m.StepsLeft = b - 1
	bn = Fn5960(m, t)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		v = t
		w = k
		x = 2
		goto b
	}
	ah = bn
	goto V
W:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = bq
	goto X
Z:
	m.StepsLeft = b - 1
	bs = Fn2635(m, u)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		v = u
		w = aj
		x = 3
		goto b
	}
	ak = bs
	goto aa
ab:
	m.G0 = f + 16
	al = ak
	goto c
t:
	an = e + 156
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = y
	bG = *(*int32)(unsafe.Add(a, uint32(e)+156))
	z = bG
	goto u
v:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	A = 16859631
	Q = h
	R = z
ah:
	bQ = m.G1
	if bQ == 2 {
		goto ai
	}
	S = 0
aj:
	bX = m.G1
	ao = 0
	if base.B2i32(bX == ao)|base.B2i32(S == ao) != 0 {
		goto ak
	}
	T = A
al:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(S == 1) != 0 {
		goto am
	}
an:
	b2 = m.G1
	if b2 == 0 {
		goto ao
	}
ap:
	cc = m.G1
	if cc == 1 {
		C = z
		D = y
		E = h
		H = n
		F = 2
		goto a
	}
	goto w
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	bO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	A = bN
	Q = bO
	R = bP
	goto ah
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ar
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto ap
ai:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	S = bW
	goto aj
ak:
	m.StepsLeft = b - 1
	bY = Fn2451(m, A, Q, R)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aq = A
		ar = 0
		goto e
	}
	T = bY
	goto al
am:
	m.StepsLeft = b - 1
	Fn2474(m, T)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b1 = m.G1
	if b1 == ap {
		aq = T
		ar = ap
		goto e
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
z:
	cu = *(*int64)(unsafe.Add(a, uint32(l)+80))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+88))
	B = cf
	V = cu
	goto A
B:
	m.StepsLeft = b - 1
	ch = Fn6566(m, V, B)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		C = l
		D = B
		E = at
		H = V
		F = 3
		goto a
	}
	au = ch
	goto C
D:
	m.G0 = l + 160
	m.StepsLeft = b
	return au
}
func Fn2701(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, av, aw, ax, ay, az, o, aA, aB, aC, X, d, Y, aD, aE, aF int32
	var aG, aH, aI, aJ, g, aK, aL, p, e, q, aM, Z, aN, aO, I, aP int32
	var r, aQ, aR, h, aS, J, aT, aU, aV, aW, aX, K, aY, aZ, a0, c int32
	var aa, ab, a1, a2, a3, a4, a5, a6, a7, i, a8, a9, ac, s, f, ba int32
	var bb, bc, j, bd, ad, be, ae, bf, bg, L, bh, k, bi, af, bj, ag int32
	var bk, N, bl, t, bm, bn, bo, ah, bp, bq, ai, u, aj, br, bs, bt int32
	var ak, bu, v, w, x, bv, bw, bx, by, bz, bA, O, bB, bC, bD, al int32
	var am, bE, y, bF, an, bG, z, bH, bI, bJ, bK, bL, bM, P, bN, bO int32
	var bP, A, Q, R, bQ, bR, bS, bT, bU, bV, bW, S, bX, ao, bY, bZ int32
	var T, b0, ap, b1, b2, aq, ar, b3, b4, b5, b6, b7, b8, U, b9, ca int32
	var cb, cc, cd, l, as, at, ce, cf, B, cg, ch, ci, au, cj, C, D int32
	var E, F, ck, cl, cm, cn, co, cp, G, cq, cr, cs int32
	var ct, n, cu, V, H int64
	W = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	X = l0
	d = l1
	Y = W
	n = 0
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	g = W
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	e = X
	q = Y
k:
	aM = m.G1
	Z = 0
	if base.B2i32(aM == Z)|base.B2i32(g == Z) != 0 {
		goto l
	}
	I = q
m:
	aP = m.G1
	if aP != 0 {
		goto n
	}
	r = base.B2i32(0 <= I)
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	h = r
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	y = d
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	z = e
u:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	l = z
	as = y
	at = h
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	B = as
	V = n
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	au = B
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(o)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = aA
	d = aC
	Y = aB
	n = ct
	goto g
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = F
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = H
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	m.StepsLeft = b
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	g = aJ
	goto i
j:
	aL = m.G0
	p = aL - 160
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = d
	e = p
	q = p + 8
	goto k
l:
	m.StepsLeft = b - 1
	aN = Fn2641(m, d, q)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		C = e
		D = d
		E = q
		H = n
		F = 0
		goto a
	}
	I = aN
	goto m
n:
	r = I
	goto o
p:
	if r != 0 {
		l = e
		as = d
		at = r
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, _consts[42]))
	h = aR
	goto q
r:
	J = 0
	aT = m.G1
	if aT == 2 {
		goto E
	}
	c = d
	aa = J
	ab = J
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	i = J
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	s = aa
	f = ab
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	j = s
L:
	bd = m.G1
	if j != 0 {
		goto M
	}
	ad = 1
N:
	if ad != 0 {
		goto O
	}
	k = j
P:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
	N = c
R:
	bl = m.G1
	if bl == 0 {
		goto S
	}
	t = N
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	ah = t
V:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	ai = ah
X:
	u = ai
	aj = k
Y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	ak = u
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 1
	bE = m.G1
	if bE == am {
		C = e
		D = d
		E = h
		H = n
		F = am
		goto a
	}
	y = al
	goto s
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = aY
	aa = a0
	ab = aZ
	goto F
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = f
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	al = 0
	goto c
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto H
I:
	a9 = m.G0
	ac = a9 - 16
	m.G0 = ac
	s = base.B2i32(c == 0)
	f = ac
	goto J
K:
	if s != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 == 5 {
		u = c
		aj = s
		goto Y
	}
d:
	bc = *(*int32)(unsafe.Add(a, _consts[43]))
	j = bc
	goto L
M:
	ad = bd
	goto N
O:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(i == ae) != 0 {
		goto ac
	}
	L = j
ad:
	bh = m.G1
	if bh == 0 {
		goto ae
	}
af:
	k = L
	goto P
ac:
	m.StepsLeft = b - 1
	bf = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		v = c
		w = j
		x = 0
		goto b
	}
	L = bf
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[43])) = L
	goto af
Q:
	af = 0
	m.StepsLeft = b - 1
	bj = Fn7116(m, c, k, af, af, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bk = m.G1
	if bk == ag {
		v = c
		w = k
		x = ag
		goto b
	}
	N = bj
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	t = f + 12
	goto T
U:
	m.StepsLeft = b - 1
	bn = Fn5960(m, t)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		v = t
		w = k
		x = 2
		goto b
	}
	ah = bn
	goto V
W:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = bq
	goto X
Z:
	m.StepsLeft = b - 1
	bs = Fn2635(m, u)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		v = u
		w = aj
		x = 3
		goto b
	}
	ak = bs
	goto aa
ab:
	m.G0 = f + 16
	al = ak
	goto c
t:
	an = e + 156
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = y
	bG = *(*int32)(unsafe.Add(a, uint32(e)+156))
	z = bG
	goto u
v:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	A = 16859515
	Q = h
	R = z
ah:
	bQ = m.G1
	if bQ == 2 {
		goto ai
	}
	S = 0
aj:
	bX = m.G1
	ao = 0
	if base.B2i32(bX == ao)|base.B2i32(S == ao) != 0 {
		goto ak
	}
	T = A
al:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(S == 1) != 0 {
		goto am
	}
an:
	b2 = m.G1
	if b2 == 0 {
		goto ao
	}
ap:
	cc = m.G1
	if cc == 1 {
		C = z
		D = y
		E = h
		H = n
		F = 2
		goto a
	}
	goto w
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	bO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	A = bN
	Q = bO
	R = bP
	goto ah
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ar
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto ap
ai:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	S = bW
	goto aj
ak:
	m.StepsLeft = b - 1
	bY = Fn2451(m, A, Q, R)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aq = A
		ar = 0
		goto e
	}
	T = bY
	goto al
am:
	m.StepsLeft = b - 1
	Fn2474(m, T)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b1 = m.G1
	if b1 == ap {
		aq = T
		ar = ap
		goto e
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
z:
	cu = *(*int64)(unsafe.Add(a, uint32(l)+96))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+104))
	B = cf
	V = cu
	goto A
B:
	m.StepsLeft = b - 1
	ch = Fn6566(m, V, B)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		C = l
		D = B
		E = at
		H = V
		F = 3
		goto a
	}
	au = ch
	goto C
D:
	m.G0 = l + 160
	m.StepsLeft = b
	return au
}
func Fn2702(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, av, aw, ax, ay, az, o, aA, aB, aC, X, d, Y, aD, aE, aF int32
	var aG, aH, aI, aJ, g, aK, aL, p, e, q, aM, Z, aN, aO, I, aP int32
	var r, aQ, aR, h, aS, J, aT, aU, aV, aW, aX, K, aY, aZ, a0, c int32
	var aa, ab, a1, a2, a3, a4, a5, a6, a7, i, a8, a9, ac, s, f, ba int32
	var bb, bc, j, bd, ad, be, ae, bf, bg, L, bh, k, bi, af, bj, ag int32
	var bk, N, bl, t, bm, bn, bo, ah, bp, bq, ai, u, aj, br, bs, bt int32
	var ak, bu, v, w, x, bv, bw, bx, by, bz, bA, O, bB, bC, bD, al int32
	var am, bE, y, bF, an, bG, z, bH, bI, bJ, bK, bL, bM, P, bN, bO int32
	var bP, A, Q, R, bQ, bR, bS, bT, bU, bV, bW, S, bX, ao, bY, bZ int32
	var T, b0, ap, b1, b2, aq, ar, b3, b4, b5, b6, b7, b8, U, b9, ca int32
	var cb, cc, cd, l, as, at, ce, cf, B, cg, ch, ci, au, cj, C, D int32
	var E, F, ck, cl, cm, cn, co, cp, G, cq, cr, cs int32
	var ct, n, cu, V, H int64
	W = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	X = l0
	d = l1
	Y = W
	n = 0
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	g = W
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	e = X
	q = Y
k:
	aM = m.G1
	Z = 0
	if base.B2i32(aM == Z)|base.B2i32(g == Z) != 0 {
		goto l
	}
	I = q
m:
	aP = m.G1
	if aP != 0 {
		goto n
	}
	r = base.B2i32(0 <= I)
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	h = r
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	y = d
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	z = e
u:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	l = z
	as = y
	at = h
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	B = as
	V = n
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	au = B
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(o)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = aA
	d = aC
	Y = aB
	n = ct
	goto g
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = F
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = H
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	m.StepsLeft = b
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	g = aJ
	goto i
j:
	aL = m.G0
	p = aL - 160
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = d
	e = p
	q = p + 8
	goto k
l:
	m.StepsLeft = b - 1
	aN = Fn2641(m, d, q)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		C = e
		D = d
		E = q
		H = n
		F = 0
		goto a
	}
	I = aN
	goto m
n:
	r = I
	goto o
p:
	if r != 0 {
		l = e
		as = d
		at = r
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, _consts[42]))
	h = aR
	goto q
r:
	J = 0
	aT = m.G1
	if aT == 2 {
		goto E
	}
	c = d
	aa = J
	ab = J
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	i = J
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	s = aa
	f = ab
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	j = s
L:
	bd = m.G1
	if j != 0 {
		goto M
	}
	ad = 1
N:
	if ad != 0 {
		goto O
	}
	k = j
P:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
	N = c
R:
	bl = m.G1
	if bl == 0 {
		goto S
	}
	t = N
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	ah = t
V:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	ai = ah
X:
	u = ai
	aj = k
Y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	ak = u
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 1
	bE = m.G1
	if bE == am {
		C = e
		D = d
		E = h
		H = n
		F = am
		goto a
	}
	y = al
	goto s
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = aY
	aa = a0
	ab = aZ
	goto F
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = f
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	al = 0
	goto c
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto H
I:
	a9 = m.G0
	ac = a9 - 16
	m.G0 = ac
	s = base.B2i32(c == 0)
	f = ac
	goto J
K:
	if s != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 == 5 {
		u = c
		aj = s
		goto Y
	}
d:
	bc = *(*int32)(unsafe.Add(a, _consts[43]))
	j = bc
	goto L
M:
	ad = bd
	goto N
O:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(i == ae) != 0 {
		goto ac
	}
	L = j
ad:
	bh = m.G1
	if bh == 0 {
		goto ae
	}
af:
	k = L
	goto P
ac:
	m.StepsLeft = b - 1
	bf = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		v = c
		w = j
		x = 0
		goto b
	}
	L = bf
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[43])) = L
	goto af
Q:
	af = 0
	m.StepsLeft = b - 1
	bj = Fn7116(m, c, k, af, af, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bk = m.G1
	if bk == ag {
		v = c
		w = k
		x = ag
		goto b
	}
	N = bj
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	t = f + 12
	goto T
U:
	m.StepsLeft = b - 1
	bn = Fn5960(m, t)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		v = t
		w = k
		x = 2
		goto b
	}
	ah = bn
	goto V
W:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = bq
	goto X
Z:
	m.StepsLeft = b - 1
	bs = Fn2635(m, u)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		v = u
		w = aj
		x = 3
		goto b
	}
	ak = bs
	goto aa
ab:
	m.G0 = f + 16
	al = ak
	goto c
t:
	an = e + 156
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = y
	bG = *(*int32)(unsafe.Add(a, uint32(e)+156))
	z = bG
	goto u
v:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	A = 16859601
	Q = h
	R = z
ah:
	bQ = m.G1
	if bQ == 2 {
		goto ai
	}
	S = 0
aj:
	bX = m.G1
	ao = 0
	if base.B2i32(bX == ao)|base.B2i32(S == ao) != 0 {
		goto ak
	}
	T = A
al:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(S == 1) != 0 {
		goto am
	}
an:
	b2 = m.G1
	if b2 == 0 {
		goto ao
	}
ap:
	cc = m.G1
	if cc == 1 {
		C = z
		D = y
		E = h
		H = n
		F = 2
		goto a
	}
	goto w
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	bO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	A = bN
	Q = bO
	R = bP
	goto ah
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ar
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto ap
ai:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	S = bW
	goto aj
ak:
	m.StepsLeft = b - 1
	bY = Fn2451(m, A, Q, R)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aq = A
		ar = 0
		goto e
	}
	T = bY
	goto al
am:
	m.StepsLeft = b - 1
	Fn2474(m, T)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b1 = m.G1
	if b1 == ap {
		aq = T
		ar = ap
		goto e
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
z:
	cu = *(*int64)(unsafe.Add(a, uint32(l)+112))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+120))
	B = cf
	V = cu
	goto A
B:
	m.StepsLeft = b - 1
	ch = Fn6566(m, V, B)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		C = l
		D = B
		E = at
		H = V
		F = 3
		goto a
	}
	au = ch
	goto C
D:
	m.G0 = l + 160
	m.StepsLeft = b
	return au
}
func Fn2757(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, J, K, L, N, O, n, P, Q, R, c, e, v, S, T, U int32
	var V, W, X, Y, k, Z, d, aa, ab, w, x, f, g, y, ac, o int32
	var z, ad, A, ae, af, ag, B, ah, l, ai, C, D, E, h, i, aj int32
	var F, ak, al, G, H, I, am, an, p, ao, ap, aq, q, r, s, t int32
	var ar, as, at, au, av, aw, u, ax, ay, az int32
	j = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	k = j
f:
	Z = m.G1
	if Z != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
l:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	af = m.G1
	if af == 0 {
		goto o
	}
p:
	ag = m.G1
	if ag == 0 {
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
	G = c
	H = h
	I = i
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	p = G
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
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = P
	e = R
	v = Q
	goto d
b:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = t
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 12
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
	k = Y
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
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&31 != 12 {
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
	if o == 17890920 {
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
	Fn2371(m, g, 17890920)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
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
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if ai == 0 {
		G = l
		H = f
		I = g
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+24)))
	D = 1
	if C&4 != 0 {
		goto D
	}
	E = 2
E:
	m.StepsLeft = b
	return E
B:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	l = ah
	goto C
D:
	E = C<<(uint(D)%32)&1022 | D
	goto E
r:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16795558)
	a = m.M
	b = m.StepsLeft
	F = 1
	ak = m.G1
	if ak == F {
		q = c
		r = h
		s = i
		t = F
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	p = an
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, p, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		q = p
		r = H
		s = I
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2759(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, K, L, N, O, P, n, Q, R, S, c, e, v, T, U, V int32
	var W, X, Y, Z, k, aa, d, ab, ac, w, x, f, g, y, ad, o int32
	var z, ae, A, af, ag, ah, B, ai, l, aj, C, D, E, F, h, i int32
	var ak, G, al, am, H, I, J, an, ao, p, ap, aq, ar, q, r, s int32
	var t, as, at, au, av, aw, ax, u, ay, az, aA int32
	j = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	k = j
f:
	aa = m.G1
	if aa != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
l:
	ae = m.G1
	A = 0
	if base.B2i32(ae == A)|base.B2i32(k == A) != 0 {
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
	h = f
	i = g
a:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	H = c
	I = h
	J = i
u:
	an = m.G1
	if an == 0 {
		goto v
	}
	p = H
w:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ar = m.G1
	if ar == 0 {
		goto z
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
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = Q
	e = S
	v = R
	goto d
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
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	k = Z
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
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&31 != 12 {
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
	if o == 17890920 {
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
	Fn2371(m, g, 17890920)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if aj == 0 {
		H = l
		I = f
		J = g
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+24)))
	D = 1
	E = 2
	if C&E != 0 {
		goto D
	}
	F = E
E:
	m.StepsLeft = b
	return F
B:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	l = ai
	goto C
D:
	F = C<<(uint(D)%32)&1022 | D
	goto E
r:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16795558)
	a = m.M
	b = m.StepsLeft
	G = 1
	al = m.G1
	if al == G {
		q = c
		r = h
		s = i
		t = G
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	p = ao
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, p, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		q = p
		r = I
		s = J
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, L, N, O, P, Q, d, R, S, T, U, V, W, o, f, g int32
	var h, t, u, X, Y, Z, aa, ab, ac, ad, p, ae, af, q, v, ag int32
	var ah, ai, i, j, r, aj, w, x, ak, al, c, am, an, y, k, l int32
	var s, ao, z, A, B, ap, C, D, E, F, aq, G, ar, as, H, I int32
	var J, K, at, au, av, aw, ax, ay, e, az, aA, aB int32
	n = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	o = l0
	f = l1
	g = l2
	h = l3
	t = n
	u = n
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	p = n
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	i = o
	j = t
	r = u
h:
	aj = m.G1
	w = 0
	if base.B2i32(aj == w)|base.B2i32(p == w) != 0 {
		goto i
	}
	c = i
j:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if c&3 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k&31 != 26 {
		goto a
	}
	if k&127002 == 53274 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k & -131078
	A = k
	B = y
l:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	C = A
	D = B
	E = base.B2i32(ap&64 == 0)
m:
	if E != 0 {
		goto n
	}
	F = 1
o:
	if F != 0 {
		goto p
	}
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 24
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = R
	f = W
	g = S
	h = T
	t = U
	u = V
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = K
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 24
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
	p = ad
	goto f
g:
	af = m.G0
	q = af - 16
	m.G0 = q
	v = 12
	ag = *(*int32)(unsafe.Add(a, uint32(o+28)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+v)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+328)))
	i = ai
	j = q
	r = q + v
	goto h
i:
	x = 1
	m.StepsLeft = b - 1
	ak = Fn2812(m, i, f, g, x, h, r)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == x {
		H = i
		I = g
		J = h
		K = 0
		goto b
	}
	c = ak
	goto j
k:
	C = g
	D = h
	E = f
	goto m
a:
	l = int32(uint32(y-12) >> 2)
	s = 127
	ao = base.B2i32(uint32(l) < uint32(s))
	if uint32(l) < uint32(s) {
		goto s
	}
	z = s
t:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = z<<19 | 1610612736
	A = ao
	B = l
	goto l
s:
	z = l
	goto t
n:
	F = am
	goto o
p:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
v:
	goto q
u:
	m.StepsLeft = b - 1
	Fn2813(m, c)
	a = m.M
	b = m.StepsLeft
	G = 1
	ar = m.G1
	if ar == G {
		H = c
		I = C
		J = D
		K = G
		goto b
	}
	goto v
r:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
}
func Fn2838(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, R, S, T, U, V, g, W, X, Y, Z, d, w, x, y, aa int32
	var ab, ac, ad, ae, af, ag, z, ah, ai, e, l, aj, ak, h, n, A int32
	var B, C, D, al, o, am, E, F, G, H, an, p, I, ao, J, ap int32
	var K, aq, b, q, r, ar, i, s, as, L, at, au, t, u, av, N int32
	var O, aw, ax, ay, j, az, aA, v, aB, P, aC, aD, aE, aF, aG, aH int32
	var aI, k, aJ, aK, aL int32
	var Q int64
	f = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	d = l0
	w = f
	x = f
	y = f
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	z = f
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	b = w
	q = x
	r = y
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	t = d
	u = r
k:
	av = m.G1
	N = 0
	if base.B2i32(av == N)|base.B2i32(z == N) != 0 {
		goto l
	}
a:
	ax = m.G1
	if ax == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = W
	w = X
	x = Z
	y = Y
	goto e
o:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = O
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	m.StepsLeft = c
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	z = ag
	goto g
h:
	ai = m.G0
	e = ai - 48
	m.G0 = e
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	if aj == l {
		goto p
	}
	K = l
q:
	aq = *(*int32)(unsafe.Add(a, _consts[46]))
	b = e
	q = K
	r = base.B2i32(aq&d == 0)
	goto i
p:
	ak = m.G0
	h = ak - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	A = *(*int32)(unsafe.Add(a, _consts[29]))
	if A != 0 {
		o = A
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if D == C {
		o = C
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(D+12)))
	o = al
b:
	am = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if o != am {
		goto r
	}
s:
	I = n + 48
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ao + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	*(*int32)(unsafe.Add(a, uint32(e+4))) = J
	m.G0 = h + 16
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = ap
	goto q
r:
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	if E != 0 {
		p = E
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if H == G {
		p = G
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(H+12)))
	p = an
c:
	*(*int32)(unsafe.Add(a, uint32(n+44))) = p
	goto s
j:
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	s = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if s == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(i+28)))
	L = *(*int32)(unsafe.Add(a, uint32(as+16)))
	at = *(*int32)(unsafe.Add(a, uint32(L+524)))
	if at&d == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(s+12)))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	t = b + 4
	u = L + 520
	goto k
l:
	O = 0
	m.StepsLeft = c - 1
	Fn7452(m, t, u, O)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto o
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	ay = *(*int32)(unsafe.Add(a, _consts[29]))
	if ay == 0 {
		goto t
	}
u:
	m.G0 = b + 48
	goto n
t:
	j = *(*int32)(unsafe.Add(a, _consts[45]))
	az = *(*int32)(unsafe.Add(a, uint32(j+184)))
	aA = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if az == aA {
	}
	v = j + 48
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	P = aB - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	*(*int32)(unsafe.Add(a, uint32(b+4))) = P
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if aC == 0 {
		goto v
	}
w:
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	goto w
}
func Fn2946(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, I, J, K, L, N, f, O, P, Q, R, c, k, l, r, S int32
	var T, U, V, W, X, Y, n, Z, aa, s, t, e, ab, o, u, p int32
	var v, ac, g, ad, h, ae, af, w, ag, ah, ai, aj, x, ak, y, al int32
	var z, am, an, ao, ap, A, B, aq, ar, as, at, q, C, au, D, E int32
	var av, F, b, aw, G, ax, ay, H, az, aA, aB, aC, aD, aE, i, aF int32
	var aG, aH int32
	j = 0
	I = m.G1
	if I == 2 {
		goto g
	}
	c = l0
	k = l1
	l = l2
	r = j
h:
	S = m.G1
	if S == 2 {
		goto i
	}
	n = j
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	t = j
	e = r
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
n:
	ap = m.G1
	A = 0
	if base.B2i32(ap == A)|base.B2i32(n == A) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
r:
	as = m.G1
	if as == 0 {
		goto s
	}
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
v:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	m.StepsLeft = d
	return
g:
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
	c = O
	k = R
	l = P
	r = Q
	goto h
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = H
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 16
	m.StepsLeft = d
	return
i:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto j
k:
	aa = m.G0
	s = aa - 16
	m.G0 = s
	t = base.B2i32(c == 0)
	e = s
	goto l
m:
	if t != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	o = 0
	u = *(*int32)(unsafe.Add(a, _consts[29]))
	if u == o {
		goto x
	}
	g = u
y:
	if g != 0 {
		goto z
	}
A:
	h = g
d:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if ae == 1 {
		goto B
	}
C:
	if h == 0 {
		goto D
	}
	x = h + 328
E:
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ak
F:
	z = y
G:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if am == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+36)))
	if z != ao {
		goto r
	}
b:
	goto n
H:
	al = *(*int32)(unsafe.Add(a, uint32(g+328)))
	z = al
	goto G
x:
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	if p == 0 {
		h = o
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if v == 0 {
		h = o
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v+12)))
	g = ac
	goto y
z:
	ad = *(*int32)(unsafe.Add(a, _consts[50]))
	if ad == 0 {
		goto H
	}
	goto A
B:
	af = *(*int32)(unsafe.Add(a, _consts[45]))
	w = af + 616
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if ag != 0 {
		x = w
		goto E
	}
	goto C
D:
	ah = *(*int32)(unsafe.Add(a, _consts[45]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+32)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+328)))
	y = aj
	goto F
o:
	B = 1
	m.StepsLeft = d - 1
	Fn2943(m, c, k, l, B)
	a = m.M
	d = m.StepsLeft
	aq = m.G1
	if aq == B {
		H = 0
		goto c
	}
	goto p
q:
	m.G0 = e + 16
	m.StepsLeft = d
	return
s:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	C = at & 31
I:
	switch C {
	case 0:
		F = 16903930
		goto f
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto P
	case 8:
		goto Q
	case 9:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	case 13:
		goto V
	case 14:
		goto W
	case 15:
		goto X
	default:
	case 17:
		goto Y
	case 18:
		goto Z
	case 19:
		goto aa
	case 20:
		goto ab
	case 21:
		goto ac
	case 22:
		goto ad
	case 26:
		goto ae
	case 28:
		goto af
	case 29:
		goto ag
	case 30:
		goto ah
	}
	b = 16825688
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	goto t
f:
	b = F
	goto a
ai:
	av = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[47])))
	F = av
	goto f
e:
	q = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(q) <= 5)&(int32(base.Ui32(int32(43))>>(uint(q)%32))&1) != 0 {
		goto ai
	}
	C = c&1 | 20
	goto I
U:
	if c == 0 {
		goto aj
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = *(*int32)(unsafe.Add(a, uint32(au&-2)))
	if D != 0 {
		goto ak
	}
	E = 16911187
al:
	b = E
	goto a
ag:
	b = 16904763
	goto a
ah:
	b = 16910090
	goto a
af:
	b = 16894462
	goto a
ae:
	b = 16897944
	goto a
ad:
	b = 16902827
	goto a
ac:
	b = 16899945
	goto a
ab:
	b = 16900127
	goto a
aa:
	b = 16903633
	goto a
Z:
	b = 16903338
	goto a
Y:
	b = 16900328
	goto a
X:
	b = 16900966
	goto a
W:
	b = 16891335
	goto a
V:
	b = 16901692
	goto a
T:
	b = 16904471
	goto a
S:
	b = 16899954
	goto a
R:
	b = 16893795
	goto a
Q:
	b = 16901660
	goto a
P:
	b = 16891077
	goto a
O:
	b = 16897654
	goto a
N:
	b = 16902059
	goto a
M:
	b = 16893873
	goto a
L:
	b = 16904394
	goto a
K:
	b = 16894406
	goto a
J:
	b = 16893857
	goto a
aj:
	b = 16911187
	goto a
ak:
	E = D
	goto al
u:
	m.StepsLeft = d - 1
	Fn2365(m, 16811736, e)
	a = m.M
	d = m.StepsLeft
	G = 1
	ax = m.G1
	if ax == G {
		H = G
		goto c
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3097(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ay, az, aA, aB, aC, k, aD, aE, aF, aG, aH, c, l, P, Q int32
	var R, aI, aJ, aK, aL, aM, aN, aO, n, aP, aQ, S, o, t, aR, T int32
	var H, aS, U, V, aT, W, u, d, v, I, aU, X, w, aV, aW, aX int32
	var aY, aZ, g, a0, a1, a2, a3, a4, a5, h, x, y, Y, Z, aa, a6 int32
	var a7, a8, a9, ba, bb, bc, J, bd, be, z, ab, ac, bf, bg, bh, A int32
	var p, K, bi, ad, ae, bj, bk, e, bl, bm, af, i, L, B, N, bn int32
	var ag, ah, ai, aj, bo, ak, al, am, an, ao, bp, ap, bq, br, aq, ar int32
	var as, at, au, bs, bt, bu, bv, bw, bx, j, by, bz, bA, av, bB, f int32
	var bC, q, bD, bE, aw, bF, bG, ax, O, bH, bI, bJ, C, bK, bL, bM int32
	var D, E, F, G, bN, bO, bP, bQ, bR, bS, r, bT, bU, bV int32
	s = 0
	ay = m.G1
	if ay == 2 {
		goto i
	}
	c = l0
	l = l1
	P = s
	Q = s
	R = s
j:
	aI = m.G1
	if aI == 2 {
		goto k
	}
	n = s
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	u = l
	d = P
	v = Q
	I = R
n:
	aU = m.G1
	X = 0
	if base.B2i32(aU == X)|base.B2i32(n == X) != 0 {
		goto o
	}
	f = u
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	q = v
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
t:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
c:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	O = d
w:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
	C = O
y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 3) != 0 {
		goto z
	}
A:
	bM = m.G1
	if bM == 0 {
		goto B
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
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aD
	l = aH
	P = aE
	Q = aF
	R = aG
	goto j
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = G
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = I
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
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
	n = aO
	goto l
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	o = c + 4
b:
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if t == 0 {
		goto C
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aR&8220 != 0 {
		goto D
	}
	U = t
E:
	V = U
F:
	aT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 4 < uint32(l) {
		goto f
	}
	if uint32(l) <= 2 {
		goto f
	}
	W = l<<3 + 20
G:
	u = W
	d = aT
	v = aQ&16384 | 8
	I = V
	goto n
e:
	switch c {
	case 0:
		o = 18652948
		goto b
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if c&1 != 0 {
		goto J
	}
	S = 18654428
K:
	o = S
	goto b
I:
	o = 18652944
	goto b
H:
	o = 18652940
	goto b
J:
	S = 18652876
	goto K
C:
	V = 0
	goto F
D:
	T = t
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(T+20)))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aS&8220 != 0 {
		T = H
		goto L
	}
	U = H
	goto E
f:
	W = 40
	goto G
o:
	w = 0
	aV = m.G1
	if aV == 2 {
		goto M
	}
	h = I
	x = v
	y = u
	Y = w
	Z = w
	aa = w
N:
	a6 = m.G1
	if a6 == 2 {
		goto O
	}
	J = w
P:
	bd = m.G1
	if bd == 0 {
		goto Q
	}
	A = Y
	p = Z
	K = aa
R:
	bi = m.G1
	ad = 0
	if base.B2i32(bi == ad)|base.B2i32(J == ad) != 0 {
		goto S
	}
	e = y
T:
	bl = m.G1
	bm = m.G1
	if bm != 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if e&3 != 0 {
		L = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&31 != 26 {
		L = i
		goto d
	}
	if i&127002 == 53274 {
		L = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i & -131078
	ah = i
	ai = af
	aj = p
V:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	ak = ah
	al = ai
	am = aj
	an = base.B2i32(bo&64 == 0)
W:
	if an != 0 {
		goto X
	}
	ao = 1
Y:
	if ao != 0 {
		goto Z
	}
aa:
	br = m.G1
	if br == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bB = m.G1
	if bB == 1 {
		D = u
		E = d
		F = v
		G = 0
		goto a
	}
	f = av
	goto p
M:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a0
	x = a5
	y = a1
	Y = a2
	Z = a3
	aa = a4
	goto N
h:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = au
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	av = 0
	goto g
O:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	J = bc
	goto P
Q:
	be = m.G0
	z = be - 16
	m.G0 = z
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ab
	ac = 12
	bf = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+ac)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+328)))
	A = z
	p = bh
	K = z + ac
	goto R
S:
	ae = 1
	m.StepsLeft = b - 1
	bj = Fn2812(m, p, h, x, ae, y, K)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ae {
		aq = h
		ar = x
		as = y
		at = p
		au = 0
		goto h
	}
	e = bj
	goto T
U:
	ak = h
	al = x
	am = p
	an = h
	goto W
d:
	B = int32(uint32(af-12) >> 2)
	N = 127
	bn = base.B2i32(uint32(B) < uint32(N))
	if uint32(B) < uint32(N) {
		goto ac
	}
	ag = N
ad:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ag<<19 | 1610612736
	ah = L
	ai = B
	aj = bn
	goto V
ac:
	ag = B
	goto ad
X:
	ao = bl
	goto Y
Z:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(J == 1) != 0 {
		goto ae
	}
af:
	goto aa
ae:
	m.StepsLeft = b - 1
	Fn2813(m, e)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bq = m.G1
	if bq == ap {
		aq = ak
		ar = al
		as = e
		at = am
		au = ap
		goto h
	}
	goto af
ab:
	m.G0 = A + 16
	av = e
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = d
	q = base.B2i32(d == 0)
	goto r
s:
	if q != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn2819(m, f, d)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bF = m.G1
	if bF == aw {
		D = f
		E = d
		F = q
		G = aw
		goto a
	}
	goto c
v:
	ax = f + 16
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	O = ax
	goto w
x:
	m.StepsLeft = b - 1
	bI = Fn3098(m, f, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		D = f
		E = O
		F = q
		G = 2
		goto a
	}
	C = bI
	goto y
z:
	m.StepsLeft = b - 1
	Fn6862(m, C, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		D = f
		E = C
		F = q
		G = 3
		goto a
	}
	goto A
B:
	m.StepsLeft = b
	return C
}
func Fn3241(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, bw, bx, by, bz, bA, Y, bB, bC, bD, aD, Z, B, bE, bF, bG int32
	var bH, bI, bJ, bK, h, bL, bM, C, i, D, bN, aE, aa, bO, bP, bQ int32
	var bR, bS, aF, bT, bU, E, aG, bV, bW, bX, bY, bZ, b0, b1, aH, b2 int32
	var aI, e, aJ, b3, b4, b5, aK, b6, b7, ab, b8, aL, b9, ca, cb, cc int32
	var cd, ce, cf, aM, cg, ch, ci, aN, cj, aO, ck, cl, F, cm, G, cn int32
	var co, cp, cq, cr, l, cs, ct, cu, cv, cw, c, j, ac, aP, ad, cx int32
	var cy, cz, cA, cB, cC, cD, n, cE, cF, aQ, d, cG, aR, cH, cI, k int32
	var cJ, cK, o, cL, cM, aS, cN, cO, aT, cP, ae, af, cQ, cR, aU, cS int32
	var ag, cT, ah, p, cU, cV, cW, H, I, cX, cY, cZ, aV, ai, aW, c0 int32
	var c1, aj, c2, c3, c4, J, K, L, N, O, c5, c6, c7, c8, c9, da int32
	var q, db, dc, dd, aX, aY, de, r, df, dg, P, dh, aZ, di, s, dj int32
	var dk, dl, dm, dn, do, dp, f, dq, dr, ds, dt, du, dv, dw, dx, a0 int32
	var dy, dz, a1, ak, dA, al, a2, am, an, dB, a3, dC, a4, t, dD, dE int32
	var dF, dG, dH, a5, dI, dJ, dK, dL, dM, ao, dN, ap, dO, u, dP, Q int32
	var dQ, v, dR, dS, dT, dU, dV, R, dW, dX, dY, dZ, S, a6, a7, a8 int32
	var d0, d1, d2, d3, d4, d5, d6, a9, d7, d8, aq, ba, bb, bc, bd, be int32
	var d9, T, ea, bf, U, bg, V, eb, bh, ec, bi, bj, bk, bl, bm, ed int32
	var ar, as, ee, bn, ef, eg, eh, ei, ej, ek, el, em, W, en, eo, ep int32
	var eq, er, w, es, et, eu, ev, ew, ex, ey, g, ez, eA, eB, eC, eD int32
	var eE, eF, eG, bo, eH, eI, bp, at, eJ, au, bq, av, aw, eK, br, eL int32
	var bs, x, eM, eN, eO, eP, eQ, bt, eR, eS, eT, eU, eV, ax, eW, ay int32
	var eX, eY, X, eZ, e0, az, e1, bu, e2, aA, e3, bv, y, z, A, e4 int32
	var e5, e6, e7, e8, e9, aB, fa, fb, fc int32
	aC = 0
	bw = m.G1
	if bw == 2 {
		goto p
	}
	aD = l0
	Z = l1
	B = aC
q:
	bE = m.G1
	if bE == 2 {
		goto r
	}
	h = aC
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	i = aD
	D = Z
u:
	bN = m.G1
	aE = 0
	if base.B2i32(bN == aE)|base.B2i32(h == aE) != 0 {
		goto v
	}
	aO = D
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	F = aO
y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	r = F
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	P = B
C:
	dh = m.G1
	if P != 0 {
		goto D
	}
	aZ = 1
E:
	if aZ != 0 {
		goto F
	}
	u = r
G:
	dP = m.G1
	if dP != 0 {
		goto H
	}
	Q = i + 12
I:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
	ay = u
M:
	eX = m.G1
	if eX == 0 {
		goto N
	}
O:
	aA = ay
g:
	e3 = m.G1
	if e3 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aD = bB
	Z = bD
	B = bC
	goto q
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = A
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = i
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = z
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	m.StepsLeft = b
	return 0
r:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	h = bK
	goto s
t:
	bM = m.G0
	C = bM - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Z
	i = C
	D = C + 8
	goto u
v:
	aa = 0
	bO = m.G1
	if bO == 2 {
		goto Q
	}
	E = D
	aG = aa
R:
	bV = m.G1
	if bV == 2 {
		goto S
	}
	aH = aa
T:
	b2 = m.G1
	if b2 == 0 {
		goto U
	}
	e = aG
	aJ = aa
V:
	b3 = m.G1
	if b3 == 0 {
		goto W
	}
X:
	b5 = m.G1
	aK = 0
	if base.B2i32(b5 == aK)|base.B2i32(aH == aK) != 0 {
		goto Y
	}
	ab = e
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
ab:
	aL = ab
ac:
	b9 = m.G1
	if b9 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cj = m.G1
	if cj == 1 {
		y = D
		z = B
		A = 0
		goto a
	}
	aO = aN
	goto w
Q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	E = bT
	aG = bU
	goto R
ae:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = E
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = e
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	aN = 0
	goto h
S:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aH = b1
	goto T
U:
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	e = aI
	aJ = base.B2i32(aI == 0)
	goto V
W:
	if aJ != 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b4&31 == 5 {
		aL = e
		goto ac
	}
i:
	goto X
Y:
	m.StepsLeft = b - 1
	b6 = Fn4447(m, e, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto ae
	}
	ab = b6
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	goto ab
ad:
	aN = aL
	goto h
x:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = cl
	goto y
z:
	G = 0
	cn = m.G1
	if cn == 2 {
		goto af
	}
	c = F
	j = 16861111
	ac = G
	aP = G
	ad = G
ag:
	cx = m.G1
	if cx == 2 {
		goto ah
	}
	n = G
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
	d = aP
ak:
	cG = m.G1
	aR = 0
	if base.B2i32(cG == aR)|base.B2i32(n == aR) != 0 {
		goto al
	}
	k = ac
am:
	cJ = m.G1
	if cJ == 0 {
		goto an
	}
	o = ad
ao:
	cL = m.G1
	if cL == 0 {
		goto ap
	}
	af = k
aq:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(n == 1) != 0 {
		goto ar
	}
	ag = c
as:
	cT = m.G1
	if cT == 0 {
		goto at
	}
	ah = ag
	p = af
j:
	cU = m.G1
	if cU == 0 {
		goto au
	}
	H = ah
	I = j
av:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(n == 2) != 0 {
		goto aw
	}
ax:
	cZ = m.G1
	if cZ == 0 {
		goto ay
	}
	aV = H
	ai = I
	aW = p
az:
	c0 = m.G1
	if c0 == 0 {
		goto aA
	}
	aj = aV
aB:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(n == 3) != 0 {
		goto aC
	}
aD:
	c4 = m.G1
	if c4 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aY = 1
	de = m.G1
	if de == aY {
		y = F
		z = B
		A = aY
		goto a
	}
	r = aX
	goto A
af:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 20
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = cs
	j = cw
	ac = ct
	aP = cu
	ad = cv
	goto ag
b:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = O
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = N
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	aX = 0
	goto k
ah:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	n = cD
	goto ai
aj:
	cF = m.G0
	aQ = cF - 32
	m.G0 = aQ
	d = aQ
	goto ak
al:
	m.StepsLeft = b - 1
	cH = Fn1921(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		J = c
		K = j
		L = ac
		N = ad
		O = 0
		goto b
	}
	k = cH
	goto am
an:
	cK = *(*int32)(unsafe.Add(a, uint32(k+12)))
	o = base.B2i32(cK != 1)
	goto ao
ap:
	if o != 0 {
		ah = c
		p = k
		goto j
	}
	m.StepsLeft = b - 1
	cM = Fn1916(m, k)
	a = m.M
	b = m.StepsLeft
	if cM != 0 {
		ah = c
		p = k
		goto j
	}
	aS = c + 16
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cN&32 != 0 {
		goto aF
	}
	aT = aS
aG:
	cP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	ae = Fn8192(m, aT, 0, cP)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		aV = c
		ai = j
		aW = ae
		goto az
	}
	af = ae
	goto aq
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cO
	goto aG
ar:
	m.StepsLeft = b - 1
	cR = Fn5971(m, c)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cS = m.G1
	if cS == aU {
		J = c
		K = j
		L = af
		N = o
		O = aU
		goto b
	}
	ag = cR
	goto as
at:
	m.G0 = d + 32
	aX = ag
	goto k
au:
	cV = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cV
	cW = *(*int32)(unsafe.Add(a, _consts[10]))
	H = cW
	I = d + 16
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2345(m, H, 16808520, I)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		J = H
		K = I
		L = p
		N = o
		O = 2
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	c1 = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = c1
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16852090, d)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		J = aj
		K = ai
		L = aW
		N = o
		O = 3
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dg = *(*int32)(unsafe.Add(a, _consts[29]))
	P = base.B2i32(dg == 0)
	goto C
D:
	aZ = dh
	goto E
F:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 2) != 0 {
		goto aH
	}
	ap = r
aI:
	dO = m.G1
	if dO == 0 {
		aA = ap
		goto g
	}
	u = ap
	goto G
aH:
	s = 0
	dj = m.G1
	if dj == 2 {
		goto aJ
	}
	f = r
aK:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto aL
	}
	a0 = s
aM:
	if base.B2i32(dq == 0)|base.B2i32(a0 == 0) != 0 {
		goto aN
	}
aO:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dN = m.G1
	if dN == 1 {
		y = r
		z = P
		A = 2
		goto a
	}
	ap = ao
	goto aI
aJ:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	f = dp
	goto aK
aQ:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + a5
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = f
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + a5
	ao = 0
	goto e
aL:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a0 = dx
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn8079(m)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aQ
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	a1 = Fn8196(m, f, 61)
	a = m.M
	b = m.StepsLeft
	if f == a1 {
		goto aR
	}
	ak = a1 - f
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ak+f))))
	if dA != 0 {
		t = s
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[51]))
	if al == 0 {
		t = s
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a2 == 0 {
		t = s
		goto c
	}
	am = a2
	an = al + 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dB = Fn8204(m, f, am, ak)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		goto aT
	}
aU:
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if a4 != 0 {
		am = a4
		an = an + 4
		goto aS
	}
	t = s
c:
	ao = t
	goto e
aR:
	ao = 0
	goto e
aV:
	t = a3 + 1
	goto c
aT:
	a3 = am + ak
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if dC == 61 {
		goto aV
	}
	goto aU
H:
	Q = P
	goto I
J:
	v = 0
	dR = m.G1
	if dR == 2 {
		goto aW
	}
	S = Q
	a6 = v
	a7 = v
	a8 = v
aX:
	d0 = m.G1
	if d0 == 2 {
		goto aY
	}
	a9 = v
aZ:
	d7 = m.G1
	if d7 == 0 {
		goto a0
	}
	bf = v
	U = a6
	bg = a7
	V = a8
a1:
	eb = m.G1
	if eb == 0 {
		goto a2
	}
	as = bg
a3:
	ee = m.G1
	bn = 0
	if base.B2i32(ee == bn)|base.B2i32(a9 == bn) != 0 {
		goto a4
	}
l:
	eg = m.G1
	if eg == 0 {
		goto a5
	}
m:
	eq = m.G1
	if eq == 1 {
		y = u
		z = Q
		A = 3
		goto a
	}
	goto K
aW:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(R)))
	dX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dW
	a6 = dZ
	a7 = dX
	a8 = dY
	goto aX
a6:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	goto m
aY:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	a9 = d6
	goto aZ
a0:
	d8 = m.G0
	aq = d8 - 16
	m.G0 = aq
	ba = *(*int32)(unsafe.Add(a, _consts[45]))
	bb = *(*int32)(unsafe.Add(a, _consts[29]))
	if bb != 0 {
		T = bb
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bc
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	if be == bd {
		T = bd
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(be+12)))
	T = d9
n:
	ea = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	bf = base.B2i32(T != ea)
	U = aq
	bg = T
	V = ba
	goto a1
a2:
	if bf == 0 {
		goto a7
	}
	bj = *(*int32)(unsafe.Add(a, _consts[29]))
	if bj != 0 {
		ar = bj
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bk
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	if bm == bl {
		ar = bl
		goto o
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	ar = ed
o:
	as = ar
	goto a3
a7:
	bh = V + 48
	ec = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = ec + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	*(*int32)(unsafe.Add(a, uint32(S))) = bi
	goto l
a4:
	m.StepsLeft = b - 1
	Fn7437(m, as, V, S)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto a6
	}
	goto l
a5:
	m.G0 = U + 16
	goto m
L:
	w = 0
	es = m.G1
	if es == 2 {
		goto a8
	}
	g = u
a9:
	ez = m.G1
	eA = m.G1
	if eA == 2 {
		goto ba
	}
	bo = w
bb:
	if base.B2i32(ez == 0)|base.B2i32(bo == 0) != 0 {
		goto bc
	}
bd:
	eI = m.G1
	if eI == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eW = m.G1
	if eW == 1 {
		y = u
		z = Q
		A = 4
		goto a
	}
	ay = ax
	goto M
a8:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	g = ey
	goto a9
bf:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + bt
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = g
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + bt
	ax = 0
	goto f
ba:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bo = eG
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn8079(m)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bf
	}
	goto bd
be:
	m.StepsLeft = b - 1
	bp = Fn8196(m, g, 61)
	a = m.M
	b = m.StepsLeft
	if g == bp {
		goto bg
	}
	at = bp - g
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(at+g))))
	if eJ != 0 {
		x = w
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[51]))
	if au == 0 {
		x = w
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if bq == 0 {
		x = w
		goto d
	}
	av = bq
	aw = au + 4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eK = Fn8204(m, g, av, at)
	a = m.M
	b = m.StepsLeft
	if eK == 0 {
		goto bi
	}
bj:
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bs != 0 {
		av = bs
		aw = aw + 4
		goto bh
	}
	x = w
d:
	ax = x
	goto f
bg:
	ax = 0
	goto f
bk:
	x = br + 1
	goto d
bi:
	br = av + at
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if eL == 61 {
		goto bk
	}
	goto bj
N:
	eY = *(*int32)(unsafe.Add(a, _consts[29]))
	if eY != 0 {
		aA = ay
		goto g
	}
	X = *(*int32)(unsafe.Add(a, _consts[45]))
	eZ = *(*int32)(unsafe.Add(a, uint32(X+184)))
	e0 = *(*int32)(unsafe.Add(a, uint32(X+44)))
	if eZ == e0 {
	}
	az = X + 48
	e1 = *(*int32)(unsafe.Add(a, uint32(az)))
	bu = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = bu
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bu
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if e2 == 0 {
		goto bl
	}
bm:
	goto O
bl:
	*(*int32)(unsafe.Add(a, uint32(X+44))) = 0
	goto bm
P:
	m.G0 = i + 16
	if aA != 0 {
		goto bn
	}
	bv = 0
bo:
	m.StepsLeft = b
	return bv
bn:
	bv = 6
	goto bo
}
func Fn3247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, ap, aq, ar, as, at, s, au, av, aw, ax, c, i, V, W, ay int32
	var az, aA, aB, aC, aD, aE, j, aF, aG, X, g, t, aH, u, aI, Y int32
	var O, Z, aJ, aK, aa, aL, ab, v, h, aM, ac, w, aN, aO, aP, aQ int32
	var aR, k, aS, aT, aU, aV, aW, f, l, ad, ae, af, aX, aY, aZ, a0 int32
	var a1, a2, a3, n, a4, a5, a6, a7, ag, x, d, y, P, a8, ah, a9 int32
	var ba, e, bb, o, bc, bd, ai, be, bf, aj, Q, bg, bh, bi, z, bj int32
	var bk, bl, A, B, C, D, bm, bn, bo, bp, bq, br, p, bs, bt, bu int32
	var ak, bv, q, bw, al, E, bx, R, by, bz, am, an, S, T, bA, bB int32
	var F, bC, bD, bE, r, G, H, bF, ao, bG, bH, I, J, K, L, bI int32
	var bJ, bK, bL, bM, bN, N, bO, bP, bQ int32
	U = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	c = l0
	i = l1
	V = l2
	W = U
h:
	ay = m.G1
	if ay == 2 {
		goto i
	}
	j = U
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
	g = V
	t = W
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	v = i
	h = g
n:
	aM = m.G1
	ac = 0
	if base.B2i32(aM == ac)|base.B2i32(j == ac) != 0 {
		goto o
	}
	q = v
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	E = c
r:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	am = E
t:
	an = am
	S = q
	T = h
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	F = an
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	bE = m.G1
	if bE == 0 {
		goto z
	}
	r = F
	G = S
	H = T
c:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	av = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = au
	i = ax
	V = av
	W = aw
	goto h
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = L
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = t
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	m.StepsLeft = b
	return 0
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	j = aE
	goto j
k:
	aG = m.G0
	X = aG - 16
	m.G0 = X
	g = base.B2i32(c == 0)
	t = X
	goto l
m:
	if g != 0 {
		an = c
		S = i
		T = g
		goto u
	}
	if c <= 0 {
		r = c
		G = i
		H = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c<<2+i-4)))
	aI = m.G0
	Y = 16
	O = aI - Y
	m.G0 = O
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = Z
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aK = Fn6940(m, aJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + Y
	if aK == 0 {
		r = c
		G = u
		H = g
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa&32768 == 0 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u+28)))
	ab = aL
E:
	v = u
	h = ab
	goto n
D:
	ab = int32(uint32(aa)>>16) & 15
	goto E
o:
	w = 0
	aN = m.G1
	if aN == 2 {
		goto F
	}
	f = v
	l = h
	ad = w
	ae = w
	af = w
G:
	aX = m.G1
	if aX == 2 {
		goto H
	}
	n = w
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	x = l
	d = ad
	y = ae
	P = af
K:
	a8 = m.G1
	ah = 0
	if base.B2i32(a8 == ah)|base.B2i32(n == ah) != 0 {
		goto L
	}
	e = x
M:
	bb = m.G1
	if bb == 0 {
		goto N
	}
	o = y
O:
	bc = m.G1
	if bc == 0 {
		goto P
	}
Q:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 1) != 0 {
		goto R
	}
d:
	bf = m.G1
	if bf == 0 {
		goto S
	}
	Q = d
T:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(n == 2) != 0 {
		goto U
	}
	z = Q
V:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
X:
	bl = m.G1
	if bl == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bv = m.G1
	if bv == 1 {
		I = c
		J = v
		K = h
		L = 0
		goto a
	}
	q = ak
	goto p
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 20
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = aS
	l = aW
	ad = aT
	ae = aU
	af = aV
	goto G
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = D
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = P
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
	ak = 0
	goto e
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	n = a3
	goto I
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	a6 = Fn4410(m, f)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if 4 < uint32(l) {
		goto f
	}
	if uint32(l) <= 2 {
		goto f
	}
	ag = l<<3 + 20
Z:
	x = ag
	d = a7
	y = a5&16384 | 8
	P = a6
	goto K
f:
	ag = 40
	goto Z
L:
	m.StepsLeft = b - 1
	a9 = Fn2815(m, P, y, x)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		A = x
		B = d
		C = y
		D = 0
		goto b
	}
	e = a9
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
	o = base.B2i32(d == 0)
	goto O
P:
	if o != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2819(m, e, d)
	a = m.M
	b = m.StepsLeft
	ai = 1
	be = m.G1
	if be == ai {
		A = e
		B = d
		C = o
		D = ai
		goto b
	}
	goto d
S:
	aj = e + 16
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	Q = aj
	goto T
U:
	m.StepsLeft = b - 1
	bh = Fn3098(m, e, f)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		A = e
		B = Q
		C = o
		D = 2
		goto b
	}
	z = bh
	goto V
W:
	m.StepsLeft = b - 1
	Fn6862(m, z, f)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		A = e
		B = z
		C = o
		D = 3
		goto b
	}
	goto X
Y:
	ak = z
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	al = c - 1
	if al != 0 {
		r = al
		G = q
		H = h
		goto c
	}
	E = t + 12
	goto r
s:
	R = 1
	m.StepsLeft = b - 1
	by = Fn4413(m, R, E)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == R {
		I = E
		J = q
		K = h
		L = R
		goto a
	}
	am = by
	goto t
v:
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	F = bB
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, F, 16842780, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		I = F
		J = S
		K = T
		L = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ao = 0
	m.StepsLeft = b - 1
	Fn6954(m, r, ao, ao)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		I = r
		J = G
		K = H
		L = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, I, J, K, c, L, N, O, P, Q, R, h, i, d int32
	var y, z, A, S, T, U, V, W, X, Y, j, Z, aa, p, ab, k int32
	var l, q, ac, B, ad, ae, r, af, s, ag, ah, ai, f, n, aj, C int32
	var ak, al, D, am, t, an, o, ao, ap, aq, E, ar, as, F, u, at int32
	var v, w, x, au, av, aw, ax, ay, az, e, aA, aB, aC int32
	g = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	h = l0
	i = l1
	d = l2
	y = g
	z = g
	A = g
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	j = g
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	k = y
	l = z
	q = A
i:
	ac = m.G1
	B = 0
	if base.B2i32(ac == B)|base.B2i32(j == B) != 0 {
		goto j
	}
	r = h
k:
	af = m.G1
	if af != 0 {
		goto l
	}
	s = base.B2i32(r == 0)
m:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	f = s
	n = k
o:
	aj = m.G1
	if n != 0 {
		goto p
	}
	C = 1
q:
	if C != 0 {
		goto r
	}
	o = f
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	E = o
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
a:
	as = m.G1
	if as != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	F = 1
x:
	u = F
c:
	at = m.G1
	if at == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	h = L
	i = R
	d = N
	y = O
	z = P
	A = Q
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
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 24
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
	j = Y
	goto g
h:
	aa = m.G0
	p = aa - 16
	m.G0 = p
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	k = ab
	l = p
	q = p + 12
	goto i
j:
	m.StepsLeft = b - 1
	ad = Fn3111(m, k, h, q)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		v = h
		w = k
		x = 0
		goto b
	}
	r = ad
	goto k
l:
	s = r
	goto m
n:
	if s != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	f = ai
	n = base.B2i32(ah == 0)
	goto o
p:
	C = aj
	goto q
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	t = f
A:
	an = m.G1
	if an == 0 {
		goto B
	}
	o = t
	goto s
z:
	m.StepsLeft = b - 1
	al = Fn1489(m, i, f)
	a = m.M
	b = m.StepsLeft
	D = 1
	am = m.G1
	if am == D {
		v = f
		w = n
		x = D
		goto b
	}
	t = al
	goto A
B:
	if t == 0 {
		goto a
	}
	u = 0
	goto c
t:
	m.StepsLeft = b - 1
	ap = Fn1474(m, i, o)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		v = o
		w = n
		x = 2
		goto b
	}
	E = ap
	goto u
v:
	if E == 0 {
		goto a
	}
	u = 0
	goto c
w:
	F = d
	goto x
y:
	m.G0 = l + 16
	m.StepsLeft = b
	return u
}
func Fn3435(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, Y, Z, aa, ab, ac, o, ad, ae, af, ag, B, C, J, d, ah int32
	var ai, aj, ak, al, am, an, g, ao, ap, p, K, D, h, aq, L, ar int32
	var as, b, at, q, au, N, O, av, aw, ax, r, e, ay, P, az, aA int32
	var aB, aC, aD, E, aE, aF, aG, i, F, Q, aH, aI, aJ, aK, aL, aM int32
	var aN, R, aO, j, aP, S, T, aQ, aR, s, aS, U, aT, aU, t, aV int32
	var aW, aX, aY, aZ, a0, G, a1, a2, a3, H, V, a4, u, a5, a6, v int32
	var a7, W, a8, a9, X, ba, f, k, l, bb, I, bc, bd, be, bf, w int32
	var x, y, z, bg, bh, bi, bj, bk, bl, A, bm, bn, bo int32
	_ = bd
	n = 0
	Y = m.G1
	if Y == 2 {
		goto f
	}
	B = l0
	C = n
	J = n
	d = n
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	g = n
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	D = B
	h = J
k:
	aq = m.G1
	L = 0
	if base.B2i32(aq == L)|base.B2i32(g == L) != 0 {
		goto l
	}
	b = D
m:
	at = m.G1
	if at != 0 {
		goto n
	}
	q = base.B2i32(b == 0)
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	r = q
	e = d
q:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	u = r
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	v = u
u:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	X = b
w:
	ba = m.G1
	if ba == 0 {
		goto e
	}
	f = X
	k = v
	l = e
a:
	bb = m.G1
	if bb != 0 {
		goto x
	}
	I = h + 8
y:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
e:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+8))
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B = ad
	C = ag
	J = ae
	d = af
	goto g
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	m.StepsLeft = c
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
	ap = m.G0
	p = ap - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B
	K = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = K
	D = K
	h = p
	goto k
l:
	m.StepsLeft = c - 1
	ar = Fn5001(m)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		w = D
		x = C
		y = d
		z = 0
		goto b
	}
	b = ar
	goto m
n:
	q = C
	goto o
p:
	if q != 0 {
		f = b
		k = q
		l = d
		goto a
	}
	N = b & 3
	if N != 0 {
		f = b
		k = N
		l = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	av = base.B2i32(O&31 != 11)
	if O&31 != 11 {
		f = b
		k = av
		l = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[53]))
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	r = ax
	e = aw
	goto q
r:
	P = 0
	az = m.G1
	if az == 2 {
		goto B
	}
	i = r
	F = e
	Q = P
C:
	aH = m.G1
	if aH == 2 {
		goto D
	}
	R = P
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
	j = Q
G:
	aP = m.G1
	S = 0
	if base.B2i32(aP == S)|base.B2i32(R == S) != 0 {
		goto H
	}
	s = i
I:
	aS = m.G1
	if aS == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a4 = m.G1
	if a4 == V {
		w = b
		x = r
		y = e
		z = V
		goto b
	}
	u = H
	goto s
B:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	aF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	i = aE
	F = aF
	Q = aG
	goto C
K:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = T
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	H = 0
	goto c
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = aN
	goto E
F:
	if i != 0 {
		j = 0
		goto G
	}
	H = 1
	goto c
H:
	T = 0
	m.StepsLeft = c - 1
	aQ = Fn6971(m, i, F, T)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto K
	}
	s = aQ
	goto I
J:
	if s == 0 {
		t = j
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if U == 0 {
		t = j
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aT&15 == 7 {
		t = j
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	t = int32(uint32(aU)>>20) & 1
d:
	H = t
	goto c
t:
	a6 = base.B2i32(u == 0)
	if u == 0 {
		f = b
		k = a6
		l = e
		goto a
	}
	v = h + 8
	goto u
v:
	W = 2
	m.StepsLeft = c - 1
	a8 = Fn3434(m, W, v, b)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		w = b
		x = v
		y = e
		z = W
		goto b
	}
	X = a8
	goto w
x:
	I = k
	goto y
z:
	m.StepsLeft = c - 1
	bd = Fn3433(m, f, 2, I)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		w = f
		x = I
		y = l
		z = 3
		goto b
	}
	goto e
A:
	m.G0 = h + 16
	m.StepsLeft = c
	return 2
}
func Fn3436(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, af, ag, ah, ai, d, aj, ak, al, am, an, ao, e, c, B int32
	var R, C, D, ap, aq, ar, as, at, au, av, h, aw, ax, S, i, ay int32
	var T, az, aA, l, aB, U, j, k, aC, aD, aE, aF, n, aG, E, aH int32
	var aI, V, aJ, o, p, aK, F, aL, aM, aN, aO, aP, q, aQ, aR, aS int32
	var aT, r, G, W, X, aU, aV, aW, aX, aY, aZ, a0, Y, a1, a2, a3 int32
	var H, I, a4, Z, a5, a6, aa, a7, a8, a9, ba, bb, bc, bd, s, be int32
	var bf, bg, ab, bh, J, bi, bj, K, L, bk, bl, bm, bn, bo, bp, t int32
	var bq, br, bs, bt, N, O, P, Q, bu, bv, bw, bx, by, bz, bA, bB int32
	var ac, ad, bC, bD, bE, bF, bG, bH, bI, bJ, bK, u, bL, bM, bN, bO int32
	var bP, v, w, x, y, z, A, bQ, bR, bS, bT, bU, bV, f, bW, bX int32
	var bY int32
	_ = bC
	g = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	e = l0
	c = l1
	B = g
	R = g
	C = g
	D = g
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	h = g
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	i = R
j:
	ay = m.G1
	T = 0
	if base.B2i32(ay == T)|base.B2i32(h == T) != 0 {
		goto k
	}
	l = B
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	j = C
	k = D
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	n = l
p:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	V = e
r:
	aJ = m.G1
	if aJ == 0 {
		goto b
	}
	o = V
	p = n
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	J = o
u:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	K = J
	L = c
w:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
b:
	bP = m.G1
	if bP == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 24
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aj
	c = ao
	B = ak
	R = al
	C = am
	D = an
	goto f
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = A
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 24
	m.StepsLeft = b
	return
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	h = av
	goto h
i:
	ax = m.G0
	S = ax - 16
	m.G0 = S
	i = S
	goto j
k:
	m.StepsLeft = b - 1
	az = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		v = e
		w = c
		x = B
		y = C
		z = D
		A = 0
		goto a
	}
	l = az
	goto l
m:
	U = *(*int32)(unsafe.Add(a, _consts[54]))
	j = base.B2i32(l == U)
	k = U
	goto n
o:
	if j == 0 {
		goto A
	}
B:
	aF = *(*int32)(unsafe.Add(a, _consts[57]))
	n = aF
	goto p
A:
	aD = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if 0 <= aE {
		o = e
		p = l
		goto s
	}
	goto B
q:
	E = 1
	m.StepsLeft = b - 1
	aH = Fn8174(m, e, E, c, n)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == E {
		v = e
		w = c
		x = n
		y = j
		z = k
		A = E
		goto a
	}
	V = aH
	goto r
t:
	F = 0
	aL = m.G1
	if aL == 2 {
		goto C
	}
	r = o
	G = c
	W = F
	X = F
D:
	aU = m.G1
	if aU == 2 {
		goto E
	}
	Y = F
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	H = W
	I = X
H:
	a4 = m.G1
	Z = 0
	if base.B2i32(a4 == Z)|base.B2i32(Y == Z) != 0 {
		goto I
	}
	aa = r
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bh = m.G1
	if bh == 1 {
		v = o
		w = c
		x = p
		y = j
		z = k
		A = 2
		goto a
	}
	J = ab
	goto u
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = aQ
	G = aR
	W = aT
	X = aS
	goto D
L:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = H
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	ab = 0
	goto c
E:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Y = a0
	goto F
G:
	a2 = *(*int32)(unsafe.Add(a, _consts[55]))
	a3 = *(*int32)(unsafe.Add(a, _consts[56]))
	H = a3
	I = a2
	goto H
I:
	m.StepsLeft = b - 1
	a5 = Fn5881(m, H, r, G, I)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto L
	}
	aa = a5
	goto J
K:
	ab = aa
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	bj = *(*int32)(unsafe.Add(a, _consts[53]))
	K = bj
	L = i + 12
	goto w
x:
	bl = m.G1
	if bl == 2 {
		goto M
	}
	N = p
	O = K
	P = 1
	Q = L
N:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto O
	}
	ac = 0
P:
	if base.B2i32(bu == 0)|base.B2i32(ac == 0) != 0 {
		goto Q
	}
R:
	bE = m.G1
	if bE == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G1
	if bO == 1 {
		v = K
		w = L
		x = p
		y = j
		z = k
		A = 3
		goto a
	}
	goto b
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
	N = bq
	O = br
	P = bs
	Q = bt
	goto N
S:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Q
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	goto d
O:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ac = bB
	goto P
Q:
	ad = 1
	m.StepsLeft = b - 1
	bC = Fn7002(m, N, O, P, Q, ad)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == ad {
		goto S
	}
	goto R
y:
	m.G0 = i + 16
	goto z
}
func Fn3544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, F, G, H, I, J, j, K, L, N, O, c, f, x, u, P int32
	var Q, R, S, T, U, V, h, W, X, k, y, Y, z, Z, aa, A int32
	var ab, B, C, d, e, ac, v, w, i, ad, D, ae, af, ag, E, ah int32
	var l, n, ai, aj, ak, g, al, am, an, ao, o, p, q, r, ap, aq int32
	var ar, as, at, au, s, av, aw, ax int32
	var ay, az, aA, aB, aC int64
	t = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	f = l1
	x = t
	u = t
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	h = t
f:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto g
	}
	k = base.B2i32(c == f)
h:
	if k != 0 {
		goto i
	}
	y = 1
j:
	if y == 0 {
		goto a
	}
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(h == z) != 0 {
		goto k
	}
	A = k
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
	v = f
	w = A
	i = u
n:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	l = v
	n = w
r:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
	g = l
t:
	al = m.G1
	if al == 0 {
		goto u
	}
v:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
a:
	ao = m.G1
	if ao == 0 {
		goto x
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
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = K
	f = O
	x = L
	u = N
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = r
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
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
	k = x
	goto h
i:
	y = W
	goto j
k:
	m.StepsLeft = b - 1
	Z = Fn4423(m, c, f)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		o = f
		p = k
		q = u
		r = 0
		goto b
	}
	A = Z
	goto l
m:
	B = 20
	C = c + B
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	e = *(*int32)(unsafe.Add(a, uint32(f+B)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ac
	ay = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
	v = e
	w = d
	i = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn2896(m, c)
	a = m.M
	b = m.StepsLeft
	D = 1
	ae = m.G1
	if ae == D {
		o = v
		p = w
		q = i
		r = D
		goto b
	}
	goto p
q:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	E = ag + 16
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	l = ah
	n = E
	goto r
s:
	m.StepsLeft = b - 1
	aj = Fn4420(m, l)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		o = l
		p = n
		q = i
		r = 2
		goto b
	}
	g = aj
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	if g == 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn2819(m, c, g)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = g
		p = n
		q = i
		r = 3
		goto b
	}
	goto a
x:
	m.StepsLeft = b
	return c
}
func Fn3567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ar, as, at, au, av, w, aw, ax, ay, c, x, y, az, aA, aB int32
	var aC, aD, aE, aF, h, aG, R, aH, aI, S, aJ, T, aK, z, i, aL int32
	var U, V, aM, A, j, aN, aO, W, aP, X, aQ, aR, Y, f, k, aS int32
	var aT, aU, B, Z, aV, aa, aW, aX, ab, aY, ac, C, ad, aZ, a0, l int32
	var n, a1, g, a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, bc, bd int32
	var be, D, E, F, G, H, ae, af, ag, bf, bg, bh, bi, bj, bk, bl int32
	var ah, bm, bn, I, J, bo, bp, ai, o, K, L, N, bq, aj, br, bs int32
	var ak, bt, bu, bv, bw, bx, by, bz, e, bA, bB, bC, al, bD, O, bE int32
	var p, am, q, bF, bG, bH, an, bI, ao, ap, bJ, aq, P, bK, r, s int32
	var t, u, bL, bM, bN, bO, bP, bQ, Q, bR, bS, bT int32
	v = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	c = l0
	x = v
	y = v
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	h = v
h:
	aG = m.G1
	R = 0
	if base.B2i32(aG == R)|base.B2i32(h == R) != 0 {
		goto i
	}
	S = x
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	z = S
	i = y
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	A = z
	j = i
n:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	X = A
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	f = c
	k = X
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	l = k
	n = j
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	O = f
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	p = O
	am = l
	q = n
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
	an = p
z:
	bI = m.G1
	if an != 0 {
		goto A
	}
	ao = 1
B:
	if ao == 0 {
		P = q
		goto b
	}
	ap = q
C:
	bJ = m.G1
	if bJ != 0 {
		goto D
	}
	aq = 0
E:
	P = aq
b:
	bK = m.G1
	if bK == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = aw
	x = ay
	y = ax
	goto f
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = u
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = t
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	m.StepsLeft = b
	return 0
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = aF
	goto h
i:
	m.StepsLeft = b - 1
	aH = Fn3446(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		r = c
		s = x
		t = y
		u = 0
		goto a
	}
	S = aH
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aK = *(*int32)(unsafe.Add(a, uint32(T+4)))
	z = T
	i = base.B2i32(aK&-3 == 0)
	goto l
m:
	if i != 0 {
		ap = i
		goto C
	}
	U = 6
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z+40))))
	aM = base.B2i32(V == 0)
	if V == 0 {
		P = U
		goto b
	}
	A = aM
	j = U
	goto n
o:
	m.StepsLeft = b - 1
	aO = Fn3446(m, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	aP = m.G1
	if aP == W {
		r = c
		s = A
		t = j
		u = W
		goto a
	}
	X = aO
	goto p
q:
	aR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	f = Y
	k = base.B2i32(Y == 0)
	goto r
s:
	if k != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if aT&31 == 11 {
		p = f
		am = k
		q = j
		goto x
	}
c:
	aU = m.G0
	B = aU - 16
	m.G0 = B
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Z
	aV = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aa = Fn6958(m, aV)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto G
	}
	ab = 0
H:
	m.G0 = B + 16
	aY = m.G0
	ac = 16
	C = aY - ac
	m.G0 = C
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ad
	aZ = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	m.StepsLeft = b - 1
	a0 = Fn6940(m, aZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + ac
	l = ab
	n = base.B2i32(a0 != 0)
	goto t
G:
	aW = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+32)))
	ab = aX
	goto H
u:
	g = 0
	a2 = m.G1
	if a2 == 2 {
		goto I
	}
	D = f
	E = l
	F = g
	G = g
	H = n
	ae = g
	af = g
	ag = g
J:
	bf = m.G1
	if bf == 2 {
		goto K
	}
	ah = g
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
	o = H
	K = ae
	L = af
	N = ag
N:
	bq = m.G1
	aj = 0
	if base.B2i32(bq == aj)|base.B2i32(ah == aj) != 0 {
		goto O
	}
	ak = o
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		r = f
		s = l
		t = n
		u = 2
		goto a
	}
	O = al
	goto v
I:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 32
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	be = *(*int32)(unsafe.Add(a, uint32(d)+28))
	D = a7
	E = a8
	F = a9
	G = ba
	H = bb
	ae = be
	af = bc
	ag = bd
	goto J
R:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 32
	al = 0
	goto d
K:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ah = bl
	goto L
M:
	bn = m.G0
	I = bn - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	bo = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	if H != 0 {
		goto S
	}
	ai = 0
T:
	o = ai
	K = bp
	L = I
	N = J
	goto N
S:
	ai = 3
	goto T
O:
	m.StepsLeft = b - 1
	br = Fn7121(m, N, D, E, F, G, o, K)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto R
	}
	ak = br
	goto P
Q:
	m.G0 = L + 16
	al = ak
	goto d
w:
	m.StepsLeft = b
	return O
y:
	m.StepsLeft = b - 1
	bG = Fn3385(m, p)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		r = p
		s = am
		t = q
		u = 3
		goto a
	}
	an = bG
	goto z
A:
	ao = bI
	goto B
D:
	aq = ap
	goto E
F:
	m.StepsLeft = b
	return P
}
func Fn3575(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aj, ak, al, am, an, r, ao, ap, aq, g, s, h, ar, as, at int32
	var au, av, aw, ax, i, ay, P, az, aA, Q, aB, aC, t, e, j, aD int32
	var aE, aF, u, R, aG, S, aH, aI, T, aJ, U, v, V, aK, aL, k int32
	var l, aM, f, aN, aO, aP, aQ, aR, c, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, w, x, y, z, A, W, X, Y, a0, a1, a2, a3, a4, a5, a6 int32
	var Z, a7, a8, B, C, a9, ba, aa, n, D, E, F, bb, ab, bc, bd int32
	var ac, be, bf, bg, bh, bi, bj, bk, d, bl, bm, bn, ad, ae, bo, G int32
	var bp, o, af, ag, bq, p, H, ah, br, bs, bt, I, ai, bu, bv, bw int32
	var J, K, L, N, bx, by, bz, bA, bB, bC, O, bD, bE, bF int32
	q = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	g = l0
	s = q
	h = q
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	i = q
h:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(i == P) != 0 {
		goto i
	}
	Q = s
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	e = g
	j = Q
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	k = j
	l = h
n:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	G = e
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	o = G
	af = k
	ag = l
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	I = o
	ai = af
t:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	bw = m.G1
	if bw == 0 {
		goto w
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
	r = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = ao
	s = aq
	h = ap
	goto f
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = N
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(O))) = J
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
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
	i = ax
	goto h
i:
	m.StepsLeft = b - 1
	az = Fn3446(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		J = g
		K = s
		L = h
		N = 0
		goto a
	}
	Q = az
	goto j
k:
	aC = *(*int32)(unsafe.Add(a, uint32(g+20)))
	t = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	if t != 2 {
		e = t
		j = base.B2i32(t == 0)
		goto l
	}
	m.StepsLeft = b
	return 6
m:
	if j != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if aE&31 == 11 {
		o = e
		af = j
		ag = h
		goto r
	}
c:
	aF = m.G0
	u = aF - 16
	m.G0 = u
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = R
	aG = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	S = Fn6958(m, aG)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto x
	}
	T = 0
y:
	m.G0 = u + 16
	aJ = m.G0
	U = 16
	v = aJ - U
	m.G0 = v
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = V
	aK = *(*int32)(unsafe.Add(a, uint32(V+8)))
	m.StepsLeft = b - 1
	aL = Fn6940(m, aK)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + U
	k = T
	l = base.B2i32(aL != 0)
	goto n
x:
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+32)))
	T = aI
	goto y
o:
	f = 0
	aN = m.G1
	if aN == 2 {
		goto z
	}
	w = e
	x = k
	y = f
	z = f
	A = l
	W = f
	X = f
	Y = f
A:
	a0 = m.G1
	if a0 == 2 {
		goto B
	}
	Z = f
C:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
	n = A
	D = W
	E = X
	F = Y
E:
	bb = m.G1
	ab = 0
	if base.B2i32(bb == ab)|base.B2i32(Z == ab) != 0 {
		goto F
	}
	ac = n
G:
	be = m.G1
	if be == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = 1
	bo = m.G1
	if bo == ae {
		J = e
		K = k
		L = l
		N = ae
		goto a
	}
	G = ad
	goto p
z:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = aS
	x = aT
	y = aU
	z = aV
	A = aW
	W = aZ
	X = aX
	Y = aY
	goto A
I:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 32
	ad = 0
	goto d
B:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = a6
	goto C
D:
	a8 = m.G0
	B = a8 - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	if A != 0 {
		goto J
	}
	aa = 0
K:
	n = aa
	D = ba
	E = B
	F = C
	goto E
J:
	aa = 3
	goto K
F:
	m.StepsLeft = b - 1
	bc = Fn7121(m, F, w, x, y, z, n, D)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto I
	}
	ac = bc
	goto G
H:
	m.G0 = E + 16
	ad = ac
	goto d
q:
	m.StepsLeft = b
	return G
s:
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if p == 0 {
		bt = *(*int32)(unsafe.Add(a, _consts[11]))
		I = bt
		ai = p
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	if H == 0 {
		goto b
	}
	if o == H {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if ah == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if !(br < 0) {
		m.StepsLeft = b
		return 0
	}
b:
	bs = *(*int32)(unsafe.Add(a, uint32(p+8)))
	m.StepsLeft = b
	return bs >> 31 & 6
u:
	m.StepsLeft = b - 1
	Fn2345(m, I, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		J = I
		K = ai
		L = ag
		N = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, as, at, au, av, p, aw, ax, ay, c, d, q, az, aA, aB, aC int32
	var aD, aE, aF, g, O, aG, P, aH, aI, Q, r, R, aJ, S, aK, s int32
	var T, U, aL, h, V, W, t, u, aM, X, v, aN, aO, aP, aQ, aR int32
	var w, aS, aT, aU, f, Y, Z, aV, aW, aX, aY, aZ, a0, a1, aa, a2 int32
	var ab, a3, i, j, a4, ac, x, a5, a6, e, a7, y, ad, a8, ae, af int32
	var a9, ba, bb, bc, bd, be, z, bf, bg, bh, ag, bi, A, bj, ah, ai int32
	var k, bk, bl, bm, l, n, bn, bo, bp, bq, br, bs, B, bt, bu, bv int32
	var o, C, D, bw, bx, by, bz, bA, bB, bC, E, bD, aj, bE, bF, F int32
	var bG, ak, bH, bI, al, am, bJ, bK, bL, bM, bN, bO, G, bP, bQ, bR int32
	var an, bS, bT, ao, ap, aq, bU, bV, H, bW, bX, bY, I, J, K, L int32
	var bZ, b0, b1, b2, b3, b4, N, b5, b6, b7 int32
	ar = m.G1
	if ar == 2 {
		goto e
	}
	c = l0
	d = l1
	q = l2
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	g = 0
h:
	O = 0
	aG = m.G1
	if aG != 0 {
		goto i
	}
	P = base.B2i32(c < O)
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	t = d
	u = q
l:
	aM = m.G1
	X = 0
	if base.B2i32(aM == X)|base.B2i32(g == X) != 0 {
		goto m
	}
	A = c
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	ah = A
	ai = t
	k = u
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	l = ah
	n = ai
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	ao = l
	ap = n
	aq = k
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	H = ao
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	bY = m.G1
	if bY == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = aw
	d = ax
	q = ay
	goto f
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = L
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	m.StepsLeft = b
	return 0
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	g = aF
	goto h
i:
	P = O
	goto j
k:
	if P != 0 {
		ah = c
		ai = d
		k = q
		goto p
	}
	aI = base.B2i32(d == 0)
	if d == 0 {
		h = aI
		goto b
	}
	Q = d & 3
	if Q != 0 {
		h = Q
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r&31 != 5 {
		h = r
		goto b
	}
	R = d + 16
	if r&8192 != 0 {
		goto B
	}
	S = R
C:
	aK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	s = S + aK - 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	U = base.B2i32(T != 17)
	if T != 17 {
		ao = c
		ap = s
		aq = U
		goto v
	}
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aL)
	h = U
b:
	V = base.B2i32(1073741823 < uint32(c))
	if V == 0 {
		goto D
	}
	t = V
	u = h
	goto l
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aJ
	goto C
D:
	W = 1
	m.StepsLeft = b
	return c<<(uint(W)%32) | W
m:
	v = 0
	aN = m.G1
	if aN == 2 {
		goto E
	}
	f = c
	Y = v
	Z = v
F:
	aV = m.G1
	if aV == 2 {
		goto G
	}
	aa = v
H:
	a2 = m.G1
	if a2 == 0 {
		goto I
	}
	i = Y
	j = Z
J:
	a4 = m.G1
	ac = 0
	if base.B2i32(a4 == ac)|base.B2i32(aa == ac) != 0 {
		goto K
	}
	e = i
L:
	a7 = m.G1
	if a7 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = m.G1
	if bi == 1 {
		I = c
		J = t
		K = u
		L = 0
		goto a
	}
	A = ag
	goto n
E:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f = aS
	Y = aT
	Z = aU
	goto F
N:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
	ag = 0
	goto c
G:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	aa = a1
	goto H
I:
	ab = f >> 31
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	i = a3
	j = ab ^ f - ab
	goto J
K:
	x = 1
	m.StepsLeft = b - 1
	a5 = Fn1604(m, i, x, x)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == x {
		goto N
	}
	e = a5
	goto L
M:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y&16384 != 0 {
		goto O
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = j
	ae = y
	af = 1
P:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = af
	if f < 0 {
		goto Q
	}
R:
	ag = e
	goto c
O:
	ad = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	ae = ad
	af = j
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = ae & -8193
	goto R
o:
	m.StepsLeft = b
	return A
q:
	bl = *(*int32)(unsafe.Add(a, uint32(k+24)))
	bm = *(*int32)(unsafe.Add(a, _consts[42]))
	l = bm
	n = bl
	goto r
s:
	bo = m.G1
	if bo == 2 {
		goto S
	}
	o = 16843642
	C = l
	D = n
T:
	bw = m.G1
	if bw == 2 {
		goto U
	}
	E = 0
V:
	bD = m.G1
	aj = 0
	if base.B2i32(bD == aj)|base.B2i32(E == aj) != 0 {
		goto W
	}
	F = o
X:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(E == 1) != 0 {
		goto Y
	}
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
ab:
	an = 1
	bS = m.G1
	if bS == an {
		I = l
		J = n
		K = k
		L = an
		goto a
	}
	goto t
S:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	bu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	o = bt
	C = bu
	D = bv
	goto T
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = am
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	goto ab
U:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	E = bC
	goto V
W:
	m.StepsLeft = b - 1
	bE = Fn2451(m, o, C, D)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		al = o
		am = 0
		goto d
	}
	F = bE
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2474(m, F)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bH = m.G1
	if bH == ak {
		al = F
		am = ak
		goto d
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bV = *(*int32)(unsafe.Add(a, _consts[10]))
	H = bV
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, H, 16845487, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		I = H
		J = ap
		K = aq
		L = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3765(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bk, bl, bm, bn, bo, y, bp, bq, br, bs, d, aa, n, aA, bt int32
	var bu, bv, bw, bx, by, bz, o, bA, g, bB, bC, aB, aC, aD, h, i int32
	var bD, ab, aE, bE, aF, bF, bG, bH, aG, bI, aH, z, bJ, A, bK, bL int32
	var bM, bN, bO, B, bP, bQ, bR, bS, C, ac, aI, ad, bT, bU, bV, bW int32
	var bX, bY, bZ, D, b0, b1, E, b2, aJ, ae, j, k, l, b3, e, b4 int32
	var aK, aL, F, p, G, af, b5, H, ag, ah, b6, aM, b7, b8, ai, b9 int32
	var aN, ca, I, cb, aj, aO, aP, ak, aQ, aR, aS, cc, aT, al, am, an int32
	var cd, ce, J, cf, aU, cg, ch, q, K, L, N, ci, cj, ck, ao, ap int32
	var aq, ar, as, cl, cm, cn, co, cp, cq, O, cr, cs, ct, aV, aW, cu int32
	var P, cv, Q, cw, cx, cy, cz, cA, aX, cB, cC, c, aY, cD, cE, cF int32
	var cG, cH, cI, cJ, at, cK, aZ, a0, au, r, a1, cL, a2, a3, cM, f int32
	var cN, a4, a5, a6, cO, a7, cP, cQ, a8, av, R, cR, a9, cS, cT, ba int32
	var s, t, cU, bb, bc, cV, cW, aw, cX, bd, cY, cZ, be, bf, bg, c0 int32
	var c1, c2, c3, c4, c5, bh, c6, c7, c8, c9, da, u, db, ax, dc, bi int32
	var ay, az, bj, dd, v, de, df, S, dg, w, T, U, dh, di, dj, V int32
	var W, X, Y, dk, dl, dm, dn, do, dp, Z, dq, dr, ds int32
	x = 0
	bk = m.G1
	if bk == 2 {
		goto l
	}
	d = l0
	aa = l1
	n = x
	aA = x
m:
	bt = m.G1
	if bt == 2 {
		goto n
	}
	o = x
o:
	bA = m.G1
	if bA != 0 {
		goto p
	}
	g = base.B2i32(d == 0)
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	aD = x
	h = n
	i = g
s:
	bD = m.G1
	if bD == 0 {
		goto t
	}
u:
	bE = m.G1
	aF = 0
	if base.B2i32(bE == aF)|base.B2i32(o == aF) != 0 {
		goto v
	}
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	z = d
A:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
	P = z
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
E:
	da = m.G1
	if da == 0 {
		goto F
	}
	w = P
	T = h
	U = i
d:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	br = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d = bp
	aa = bq
	n = bs
	aA = br
	goto m
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = Y
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = W
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	m.StepsLeft = b
	return 0
n:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	o = bz
	goto o
p:
	g = aA
	goto q
r:
	if g != 0 {
		w = d
		T = n
		U = g
		goto d
	}
	if d&3 != 0 {
		w = d
		T = n
		U = g
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bC&31 != 12 {
		w = d
		T = n
		U = g
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = aB & -2
	aD = aC
	h = aB
	i = aC
	goto s
t:
	ab = aD
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 17892528 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if aE != 0 {
		ab = aE
		goto J
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, i, 17892528)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		V = d
		W = h
		X = i
		Y = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aG = d + 20
	if h&1 != 0 {
		goto K
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bI
L:
	z = aH
	goto A
K:
	aH = aG
	goto L
B:
	A = 0
	bK = m.G1
	if bK == 2 {
		goto M
	}
	C = z
	ac = A
	aI = A
	ad = A
N:
	bT = m.G1
	if bT == 2 {
		goto O
	}
	D = A
P:
	b0 = m.G1
	if b0 == 0 {
		goto Q
	}
	E = aI
R:
	b2 = m.G1
	if E != 0 {
		goto S
	}
	aJ = 1
T:
	if aJ != 0 {
		goto U
	}
	ak = C
	aQ = ac
	aR = E
	aS = ad
V:
	cc = m.G1
	if cc == 0 {
		goto W
	}
	aT = ak
	al = aQ
	am = aR
	an = aS
X:
	cd = m.G1
	if cd == 0 {
		goto Y
	}
	J = aT
Z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(D == 1) != 0 {
		goto aa
	}
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
	q = J
	K = al
	L = am
	N = an
e:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(D == 2) != 0 {
		goto ad
	}
ae:
	ck = m.G1
	if ck == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = 1
	cu = m.G1
	if cu == aW {
		V = z
		W = h
		X = i
		Y = aW
		goto a
	}
	P = aV
	goto C
M:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bP
	ac = bS
	aI = bQ
	ad = bR
	goto N
f:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = as
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ap
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aV = 0
	goto h
O:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	D = bZ
	goto P
Q:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(C+9))))
	E = base.B2i32(b1&2 == 0)
	goto R
S:
	aJ = b2
	goto T
U:
	ae = C
	j = ac
	k = E
	l = ad
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto ah
	}
	F = ae
	p = j
	G = k
	af = l
ai:
	b5 = m.G1
	if b5 == 0 {
		goto aj
	}
	ah = af
ak:
	b6 = m.G1
	aM = 0
	if base.B2i32(b6 == aM)|base.B2i32(D == aM) != 0 {
		goto al
	}
am:
	b8 = m.G1
	if b8 == 0 {
		goto an
	}
	ai = ah
ao:
	b9 = m.G1
	if b9 == 0 {
		goto ap
	}
	aO = F
	aP = G
aq:
	ak = aO
	aQ = p
	aR = aP
	aS = ai
	goto V
ah:
	e = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if e == 2 {
		aT = e
		al = j
		am = k
		an = l
		goto X
	}
	if e == 0 {
		q = e
		K = j
		L = k
		N = l
		goto e
	}
	if e&3 != 0 {
		q = e
		K = j
		L = k
		N = l
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b4&31 != 12 {
		q = e
		K = j
		L = k
		N = l
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aL = aK & -2
	F = e
	p = aK
	G = aL
	af = aL
	goto ai
aj:
	H = af
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 17892528 {
		ai = H
		goto ao
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ag != 0 {
		H = ag
		goto ar
	}
	ah = ag
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2371(m, G, 17892528)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ao = F
		ap = p
		aq = G
		ar = ah
		as = 0
		goto f
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	aN = F + 20
	if p&1 == 0 {
		goto as
	}
	I = aN
at:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(I+9))))
	aj = cb & 2
	if aj != 0 {
		ae = I
		j = p
		k = aj
		l = ai
		goto ag
	}
	aO = I
	aP = aj
	goto aq
as:
	ca = *(*int32)(unsafe.Add(a, uint32(aN)))
	I = ca
	goto at
W:
	aV = ak
	goto h
Y:
	ce = *(*int32)(unsafe.Add(a, _consts[58]))
	J = ce
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16950067, 0)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cg = m.G1
	if cg == aU {
		ao = J
		ap = al
		aq = am
		ar = an
		as = aU
		goto f
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn2372(m, q, 16819401)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		ao = q
		ap = K
		aq = L
		ar = N
		as = 2
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Q = 0
	cw = m.G1
	if cw == 2 {
		goto au
	}
	c = P
	aY = Q
av:
	cD = m.G1
	if cD == 2 {
		goto aw
	}
	at = Q
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	au = Q
	r = aY
	a1 = Q
az:
	cL = m.G1
	if cL == 0 {
		goto aA
	}
	a3 = au
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
	av = c
	R = r
aD:
	cR = m.G1
	a9 = 0
	if base.B2i32(cR == a9)|base.B2i32(at == a9) != 0 {
		goto aE
	}
	ba = av
aF:
	s = ba
	t = R
b:
	cU = m.G1
	if cU == 0 {
		goto i
	}
	bb = s
	bc = t
aG:
	cV = m.G1
	if cV == 0 {
		goto aH
	}
	aw = bb
aI:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(at == 1) != 0 {
		goto aJ
	}
aK:
	cZ = m.G1
	if cZ == 0 {
		goto aL
	}
i:
	c9 = m.G1
	if c9 == 1 {
		V = P
		W = h
		X = i
		Y = 2
		goto a
	}
	goto E
au:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	c = cB
	aY = cC
	goto av
j:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bg
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	goto i
aw:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	at = cJ
	goto ax
ay:
	aZ = c + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	au = a0
	r = aZ
	a1 = base.B2i32(a0 == 0)
	goto az
aA:
	if a1 != 0 {
		bb = c
		bc = r
		goto aG
	}
	a2 = au - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	a3 = a2
	goto aB
aC:
	if a3 != 0 {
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
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if cN&2079 != 5 {
		s = c
		t = f
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 == 0 {
		goto k
	}
	a5 = c + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6&2 != 0 {
		goto aM
	}
	a7 = a6
aN:
	if a7&4 == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	cQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn8018(m, cP, cQ)
	a = m.M
	b = m.StepsLeft
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	a8 = c + 8
	*(*int64)(unsafe.Add(a, uint32(a8))) = 8589934592
	av = a8
	R = f
	goto aD
aM:
	m.StepsLeft = b - 1
	Fn8210(m, a4)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = cO
	goto aN
aE:
	m.StepsLeft = b - 1
	cS = Fn5980(m, R)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		be = av
		bf = R
		bg = 0
		goto j
	}
	ba = cS
	goto aF
aH:
	cW = *(*int32)(unsafe.Add(a, _consts[59]))
	aw = cW
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16950285, 0)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cY = m.G1
	if cY == bd {
		be = aw
		bf = bc
		bg = bd
		goto j
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	u = *(*int32)(unsafe.Add(a, uint32(aa+48)))
	if u != 0 {
		goto aO
	}
aP:
	m.StepsLeft = b
	return 1
aO:
	db = m.G0
	ax = db - 16
	m.G0 = ax
	if u == 0 {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, _consts[45]))
	if dc != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn8210(m, u)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = ax + 16
	goto aP
aQ:
	bi = *(*int32)(unsafe.Add(a, _consts[29]))
	if bi == 0 {
		goto aR
	}
	v = bi
aS:
	if v == 0 {
		S = v
		goto c
	}
	de = *(*int32)(unsafe.Add(a, _consts[50]))
	if de != 0 {
		S = v
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(v+328)))
	m.StepsLeft = b - 1
	Fn2890(m, df, u)
	a = m.M
	b = m.StepsLeft
	goto g
c:
	m.StepsLeft = b - 1
	dg = Fn2800(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dg, u)
	a = m.M
	b = m.StepsLeft
	goto g
aR:
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	az = 0
	if ay == az {
		S = az
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bj == 0 {
		S = az
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	v = dd
	goto aS
G:
	m.StepsLeft = b - 1
	Fn2372(m, w, 16819401)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		V = w
		W = T
		X = U
		Y = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3783(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, bS, bT, bU, bV, bW, bX, bY, c, bZ, b0, b1, b2, b3, b4, b5 int32
	var g, b6, ai, b7, b8, aJ, b9, aK, ca, cb, aL, aM, aN, B, cc, cd int32
	var C, aO, ce, cf, aP, D, cg, ch, ci, cj, ck, E, cl, cm, cn, co int32
	var h, aQ, aR, aj, cp, cq, cr, cs, ct, cu, cv, t, cw, cx, aS, cy int32
	var F, i, cz, aT, cA, cB, j, cC, cD, aU, cE, cF, aV, cG, aW, u int32
	var cH, cI, G, cJ, cK, cL, k, cM, cN, aX, cO, cP, cQ, aY, aZ, cR int32
	var a0, cS, H, I, J, cT, cU, cV, cW, cX, cY, K, cZ, c0, c1, a1 int32
	var c2, ak, c3, L, c4, N, c5, c6, c7, c8, c9, O, da, db, dc, dd int32
	var l, a2, a3, al, de, df, dg, dh, di, dj, dk, v, dl, dm, a4, dn int32
	var P, n, do, a5, dp, dq, o, dr, ds, a6, dt, du, a7, dv, a8, w int32
	var dw, dx, Q, dy, dz, dA, p, dB, dC, a9, dD, dE, dF, ba, bb, dG int32
	var bc, dH, R, S, T, dI, dJ, dK, dL, dM, dN, U, dO, dP, dQ, bd int32
	var be, dR, am, dS, V, dT, an, dU, dV, dW, dX, dY, ao, dZ, d0, d1 int32
	var q, bf, ap, d2, d3, d4, d5, d6, d7, d8, bg, d9, ea, W, eb, d int32
	var ec, X, ed, aq, Y, Z, ee, aa, ar, as, ef, bh, bi, eg, eh, at int32
	var au, av, ei, ej, ek, el, em, bj, aw, en, eo, ep, eq, er, es, ax int32
	var et, eu, ev, bk, ew, r, ex, ey, ez, eA, ay, eB, bl, eC, ab, eD int32
	var s, eE, eF, eG, eH, eI, x, eJ, eK, eL, eM, eN, e, az, bm, bn int32
	var aA, eO, eP, eQ, eR, eS, eT, eU, aB, eV, bo, ac, f, eW, bp, eX int32
	var bq, eY, br, ad, ae, aC, eZ, bs, bt, aD, af, e0, bu, aE, e1, bv int32
	var e2, e3, aF, e4, e5, bw, e6, bx, by, bz, bA, aG, e7, e8, ag, bB int32
	var bC, bD, bE, e9, fa, bF, fb, bG, fc, bH, bI, bJ, bK, bL, bM, fd int32
	var fe, ff, fg, fh, fi, y, fj, fk, fl, aH, fm, bN, ah, fn, z, A int32
	var fo, fp, fq, fr, fs, bO, ft, fu, fv, fw, fx int32
	var bP, bQ, bR float64
	aI = 0
	bS = m.G1
	if bS == 2 {
		goto l
	}
	c = l0
m:
	bZ = m.G1
	if bZ == 2 {
		goto n
	}
	g = aI
o:
	b6 = m.G1
	if b6 != 0 {
		goto p
	}
	ai = base.B2i32(c == 0)
q:
	b7 = m.G1
	if b7 == 0 {
		goto r
	}
	aJ = ai
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
u:
	cf = m.G1
	aP = 0
	if base.B2i32(cf == aP)|base.B2i32(g == aP) != 0 {
		goto v
	}
	ak = c
w:
	c3 = m.G1
	if c3 == 0 {
		goto x
	}
	L = ak
y:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	am = L
A:
	dS = m.G1
	if dS == 0 {
		goto B
	}
	V = am
C:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	r = V
E:
	ex = m.G1
	if base.B2i32(ex == 0)&(r&1) != 0 {
		goto F
	}
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	ay = r
H:
	eB = m.G1
	if eB == 0 {
		goto I
	}
	bl = ay
J:
	eC = m.G1
	if eC == 0 {
		goto K
	}
	ab = bl
L:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	bN = ab
N:
	ah = bN
d:
	fn = m.G1
	if fn == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	c = bY
	goto m
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = A
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + bO
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = z
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + bO
	m.StepsLeft = b
	return 0
n:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	g = b5
	goto o
p:
	ai = aI
	goto q
r:
	if ai != 0 {
		ah = c
		goto d
	}
	if c&3 != 0 {
		ah = c
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = b8&31 - 4
	goto s
t:
	switch aJ - 1 {
	case 0:
		ab = c
		goto L
	case 1:
		V = c
		goto C
	case 2, 3, 4, 6, 7, 8, 11, 12, 13, 14:
		bl = c
		goto J
	case 5:
		goto P
	case 9:
		L = c
		goto y
	case 10:
		goto u
	case 15:
		ah = c
		goto d
	default:
	}
	bP = *(*float64)(unsafe.Add(a, uint32(c+12)))
	cd = m.G0
	C = cd - 16
	m.G0 = C
	bQ = float64(0)
	if base.F64_eq(bP, bQ) != 0 {
		goto Q
	}
	bR = bP
R:
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = bR
	aO = 8
	m.StepsLeft = b - 1
	ce = Fn5135(m, C+aO, aO)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + 16
	m.StepsLeft = b
	return ce
P:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&16384 == 0 {
		goto S
	}
	aL = c + 12
	aM = int32(uint32(aK)>>15) & 511
T:
	m.StepsLeft = b - 1
	aN = Fn5135(m, aL, aM<<2)
	a = m.M
	b = m.StepsLeft
	B = 1
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return ((int32(uint32(aN)>>(uint(B)%32))&1073741824|(int32(uint32(cc)>>13)&B^aN&1073741823))<<(uint(B)%32) | B) >> 1
S:
	ca = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aL = ca
	aM = cb
	goto T
Q:
	bR = bQ
	goto R
v:
	D = 0
	cg = m.G1
	if cg == 2 {
		goto U
	}
	h = c
	aQ = D
	aR = D
	aj = D
V:
	cp = m.G1
	if cp == 2 {
		goto W
	}
	t = D
X:
	cw = m.G1
	if cw == 0 {
		goto Y
	}
	F = aQ
	i = aR
Z:
	cz = m.G1
	aT = 0
	if base.B2i32(cz == aT)|base.B2i32(t == aT) != 0 {
		goto aa
	}
	j = F
ab:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto ac
	}
	aU = base.B2i32(j&1 == 0)
ad:
	if cC|aU != 0 {
		goto ae
	}
	u = j >> 1
af:
	cH = m.G1
	if cH == 0 {
		goto ag
	}
	G = h
ah:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(t == 2) != 0 {
		goto ai
	}
	k = G
aj:
	cM = m.G1
	cN = m.G1
	if cN != 0 {
		goto ak
	}
	aX = base.B2i32(k&1 == 0)
al:
	if cM|aX != 0 {
		goto am
	}
	aZ = k >> 1
an:
	cR = m.G1
	if cR == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c2 = m.G1
	if c2 == 1 {
		z = c
		A = 0
		goto a
	}
	ak = a1
	goto w
U:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	cm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(E)+12))
	co = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h = cl
	aQ = co
	aR = cm
	aj = cn
	goto V
b:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = J
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aj
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	a1 = 0
	goto g
W:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	t = cv
	goto X
Y:
	cx = m.G0
	aS = cx - 16
	m.G0 = aS
	cy = *(*int32)(unsafe.Add(a, uint32(h+12)))
	F = cy
	i = aS
	goto Z
aa:
	m.StepsLeft = b - 1
	cA = Fn3081(m, F)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		H = h
		I = F
		J = 0
		goto b
	}
	j = cA
	goto ab
ac:
	aU = aj
	goto ad
ae:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(t == 1) != 0 {
		goto ap
	}
	aW = j
aq:
	u = aW
	goto af
ap:
	m.StepsLeft = b - 1
	cF = Fn4254(m, j)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cG = m.G1
	if cG == aV {
		H = h
		I = j
		J = aV
		goto b
	}
	aW = cF
	goto aq
ag:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	cI = *(*int32)(unsafe.Add(a, uint32(h+16)))
	G = cI
	goto ah
ai:
	m.StepsLeft = b - 1
	cK = Fn3081(m, G)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		H = G
		I = u
		J = 2
		goto b
	}
	k = cK
	goto aj
ak:
	aX = u
	goto al
am:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(t == 3) != 0 {
		goto ar
	}
	aY = k
as:
	aZ = aY
	goto an
ar:
	m.StepsLeft = b - 1
	cP = Fn4254(m, k)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		H = k
		I = u
		J = 3
		goto b
	}
	aY = cP
	goto as
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aZ
	a0 = 8
	m.StepsLeft = b - 1
	cS = Fn5135(m, i+a0, a0)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 16
	a1 = cS
	goto g
x:
	m.StepsLeft = b
	return ak
z:
	N = 0
	c5 = m.G1
	if c5 == 2 {
		goto at
	}
	l = L
	a2 = N
	a3 = N
	al = N
au:
	de = m.G1
	if de == 2 {
		goto av
	}
	v = N
aw:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	P = a2
	n = a3
ay:
	do = m.G1
	a5 = 0
	if base.B2i32(do == a5)|base.B2i32(v == a5) != 0 {
		goto az
	}
	o = P
aA:
	dr = m.G1
	ds = m.G1
	if ds != 0 {
		goto aB
	}
	a6 = base.B2i32(o&1 == 0)
aC:
	if dr|a6 != 0 {
		goto aD
	}
	w = o >> 1
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
	Q = l
aG:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(v == 2) != 0 {
		goto aH
	}
	p = Q
aI:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto aJ
	}
	a9 = base.B2i32(p&1 == 0)
aK:
	if dB|a9 != 0 {
		goto aL
	}
	bb = p >> 1
aM:
	dG = m.G1
	if dG == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	be = 1
	dR = m.G1
	if dR == be {
		z = L
		A = be
		goto a
	}
	am = bd
	goto A
at:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	db = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l = da
	a2 = dd
	a3 = db
	al = dc
	goto au
c:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = T
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = al
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bd = 0
	goto h
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	v = dk
	goto aw
ax:
	dm = m.G0
	a4 = dm - 16
	m.G0 = a4
	dn = *(*int32)(unsafe.Add(a, uint32(l+12)))
	P = dn
	n = a4
	goto ay
az:
	m.StepsLeft = b - 1
	dp = Fn3081(m, P)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		R = l
		S = P
		T = 0
		goto c
	}
	o = dp
	goto aA
aB:
	a6 = al
	goto aC
aD:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(v == 1) != 0 {
		goto aO
	}
	a8 = o
aP:
	w = a8
	goto aE
aO:
	m.StepsLeft = b - 1
	du = Fn4254(m, o)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dv = m.G1
	if dv == a7 {
		R = l
		S = o
		T = a7
		goto c
	}
	a8 = du
	goto aP
aF:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	dx = *(*int32)(unsafe.Add(a, uint32(l+16)))
	Q = dx
	goto aG
aH:
	m.StepsLeft = b - 1
	dz = Fn3081(m, Q)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		R = Q
		S = w
		T = 2
		goto c
	}
	p = dz
	goto aI
aJ:
	a9 = w
	goto aK
aL:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(v == 3) != 0 {
		goto aQ
	}
	ba = p
aR:
	bb = ba
	goto aM
aQ:
	m.StepsLeft = b - 1
	dE = Fn4254(m, p)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		R = p
		S = w
		T = 3
		goto c
	}
	ba = dE
	goto aR
aN:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bb
	bc = 8
	m.StepsLeft = b - 1
	dH = Fn5135(m, n+bc, bc)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + 16
	bd = dH
	goto h
B:
	m.StepsLeft = b
	return am
D:
	an = 0
	dU = m.G1
	if dU == 2 {
		goto aS
	}
	q = V
	bf = an
	ap = an
aT:
	d2 = m.G1
	if d2 == 2 {
		goto aU
	}
	bg = an
aV:
	d9 = m.G1
	if d9 == 0 {
		goto aW
	}
	W = bf
aX:
	eb = m.G1
	if eb == 0 {
		goto aY
	}
	aa = q
	ar = W
	as = ap
aZ:
	ef = m.G1
	bh = 0
	if base.B2i32(ef == bh)|base.B2i32(bg == bh) != 0 {
		goto a0
	}
a1:
	eh = m.G1
	if eh == 0 {
		goto a2
	}
	at = aa
	au = ar
	av = as
i:
	ei = m.G1
	if ei == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ew = m.G1
	if ew == 1 {
		z = V
		A = 2
		goto a
	}
	r = bk
	goto E
aS:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	q = dZ
	bf = d0
	ap = d1
	goto aT
a4:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bi
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aa
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = as
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bk = 0
	goto j
aU:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bg = d8
	goto aV
aW:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	W = base.B2i32(ea&2 == 0)
	goto aX
aY:
	if W != 0 {
		Y = W
		Z = ap
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ec = base.B2i32(d == 0)
	if d == 0 {
		Y = ec
		Z = d
		goto e
	}
	X = d + 16
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ed&32 == 0 {
		goto a5
	}
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if aq != 0 {
		at = q
		au = aq
		av = d
		goto i
	}
	Y = aq
	Z = d
e:
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = ee
	ar = Y
	as = Z
	goto aZ
a5:
	if X == 0 {
		Y = X
		Z = d
		goto e
	}
	at = q
	au = X
	av = d
	goto i
a0:
	bi = 0
	m.StepsLeft = b - 1
	Fn2345(m, aa, 16821794, bi)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto a4
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	ej = *(*int32)(unsafe.Add(a, uint32(at+72)))
	ek = *(*int32)(unsafe.Add(a, uint32(av+12)))
	m.StepsLeft = b - 1
	el = Fn5135(m, au, ek)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	em = Fn5840(m, ej, el)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn5841(m, em)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bk = (int32(uint32(bj)>>(uint(aw)%32))&1073741824|bj&1073741823)<<(uint(aw)%32) | aw
	goto j
F:
	m.StepsLeft = b
	return r >> 1
G:
	m.StepsLeft = b - 1
	ez = Fn4254(m, r)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		z = r
		A = 3
		goto a
	}
	ay = ez
	goto H
I:
	m.StepsLeft = b
	return ay
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	s = 0
	eE = m.G1
	if eE == 2 {
		goto a6
	}
	e = ab
	az = s
	bm = s
	bn = s
	aA = s
a7:
	eO = m.G1
	if eO == 2 {
		goto a8
	}
	aB = s
a9:
	eV = m.G1
	if eV == 0 {
		goto ba
	}
	ac = bm
	f = bn
bb:
	eW = m.G1
	if eW == 0 {
		goto bc
	}
	br = s
	ad = az
	ae = ac
	aC = aA
bd:
	eZ = m.G1
	if eZ == 0 {
		goto be
	}
	aD = f
	af = aC
bf:
	e0 = m.G1
	if af != 0 {
		goto bg
	}
	bu = 1
bh:
	aE = 0
	e1 = m.G1
	if base.B2i32(e1 == aE)|base.B2i32(aB == aE) != 0 {
		goto bi
	}
	bv = aE
bj:
	if bv != 0 {
		goto bk
	}
	aF = aD
bl:
	e4 = m.G1
	if e4 == 0 {
		goto bm
	}
	bx = e
	by = af
bn:
	bz = bx
	bA = aF
	aG = by
bo:
	e7 = m.G1
	if e7 == 0 {
		goto bp
	}
	ag = bz
	bB = ad
	bC = ae
	bD = bA
	bE = aG
bq:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(aB == 1) != 0 {
		goto br
	}
	bG = ag
bs:
	fc = m.G1
	if fc == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fm = m.G1
	if fm == 1 {
		z = ab
		A = 4
		goto a
	}
	bN = aH
	goto N
a6:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 20
	eI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(x)))
	eK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e = eJ
	az = eN
	bm = eK
	bn = eL
	aA = eM
	goto a7
k:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bM
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bI
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 20
	aH = 0
	goto f
a8:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	aB = eU
	goto a9
ba:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = base.B2i32(bo&65536 == 0)
	f = bo
	goto bb
bc:
	if ac != 0 {
		ag = e
		bB = az
		bC = ac
		bD = f
		bE = aA
		goto bq
	}
	bp = e + 16
	if f&8192 != 0 {
		goto bu
	}
	bq = bp
bv:
	eY = *(*int32)(unsafe.Add(a, uint32(e+12)))
	br = base.B2i32(uint32(f&532676608) < 12582912)
	ad = eY
	ae = bq
	aC = 1
	goto bd
bu:
	eX = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = eX
	goto bv
be:
	if br != 0 {
		bz = e
		bA = f
		aG = aC
		goto bo
	}
	bs = 127
	bt = int32(uint32(f)>>22) & bs
	aD = bt
	af = base.B2i32(bt != bs)
	goto bf
bg:
	bu = e0
	goto bh
bi:
	bv = bu
	goto bj
bk:
	m.StepsLeft = b - 1
	e2 = Fn1919(m, e)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bH = e
		bI = ad
		bJ = ae
		bK = aD
		bL = af
		bM = 0
		goto k
	}
	aF = e2
	goto bl
bm:
	m.StepsLeft = b - 1
	e5 = Fn1926(m, aF)
	a = m.M
	b = m.StepsLeft
	bw = e5 + 12
	e6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = bw
	by = e6
	goto bn
bp:
	e8 = *(*int32)(unsafe.Add(a, uint32(aG+(ad+ae))))
	aH = e8
	goto f
br:
	m.StepsLeft = b - 1
	fa = Fn5883(m, ag)
	a = m.M
	b = m.StepsLeft
	bF = 1
	fb = m.G1
	if fb == bF {
		bH = ag
		bI = bB
		bJ = bC
		bK = bD
		bL = bE
		bM = bF
		goto k
	}
	bG = fa
	goto bs
bt:
	aH = bG
	goto f
O:
	m.StepsLeft = b
	return ah
}
func Fn3855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aS, aT, aU, aV, aW, g, aX, aY, aZ, a0, a1, a2, a3, J, w int32
	var j, x, y, ai, aj, a4, a5, a6, a7, a8, a9, ba, k, bb, bc, K int32
	var ak, bd, L, al, be, o, N, bf, am, bg, bh, e, bi, z, bj, bk int32
	var an, O, ao, bl, l, bm, bn, bo, bp, bq, br, ap, bs, bt, A, P int32
	var bu, bv, bw, bx, by, bz, bA, bB, aq, bC, bD, ar, bE, bF, bG, bH int32
	var bI, bJ, bK, as, bL, bM, bN, at, au, bO, p, bP, Q, bQ, bR, bS int32
	var bT, bU, R, bV, bW, bX, h, av, aw, bY, bZ, b0, b1, b2, b3, b4 int32
	var S, b5, b6, ax, T, B, b7, b8, C, b9, ay, ca, cb, U, cc, cd int32
	var D, ce, az, cf, cg, V, ch, aA, aB, aC, aD, ci, cj, ck, cl, cm int32
	var cn, W, co, cp, cq, cr, cs, ct, n, cu, cv, cw, cx, cy, c, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, q, E, X, r, aE, aF, aG, aH int32
	var aI, cI, cJ, cK, cL, cM, cN, cO, F, cP, cQ, Y, aJ, cR, Z, cS int32
	var aK, aa, ab, G, ac, ad, cT, aL, aM, cU, cV, f, cW, cX, H, cY int32
	var cZ, aN, c0, c1, c2, c3, c4, c5, c6, ae, af, ag, c7, c8, c9, da int32
	var db, dc, d, dd, de, df, dg, dh, aO, aP, di, dj, dk, dl, dm, dn int32
	var do, dp, ah, dq, dr, ds, dt, du, dv, dw, dx, aQ, dy, dz, dA, dB int32
	var dC, dD, dE, aR, dF, dG, dH, dI, dJ, dK, dL, s, t, u, v, dM int32
	var dN, dO, dP, dQ, dR, i, dS, dT, dU int32
	I = 0
	aS = m.G1
	if aS == 2 {
		goto l
	}
	J = l0
	w = l1
	j = l2
	x = l3
	y = l4
	ai = I
	aj = I
m:
	a4 = m.G1
	if a4 == 2 {
		goto n
	}
	k = I
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	o = ai
	N = aj
q:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(k == am) != 0 {
		goto r
	}
	e = x
s:
	bi = m.G1
	if bi != 0 {
		goto t
	}
	z = base.B2i32(e != 2)
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	l = z
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	p = j
y:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
C:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	dh = m.G1
	if dh == 0 {
		goto e
	}
	aO = l
	aP = p
F:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
e:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 28
	aW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = aX
	w = a3
	j = aY
	x = aZ
	y = a0
	ai = a1
	aj = a2
	goto m
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = v
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = N
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 28
	m.StepsLeft = b
	return 0
n:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = ba
	goto o
p:
	bc = m.G0
	K = 16
	ak = bc - K
	m.G0 = ak
	bd = m.G0
	L = bd - K
	m.G0 = L
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = al
	be = *(*int32)(unsafe.Add(a, uint32(al+76)))
	m.G0 = L + K
	o = ak
	N = be
	goto q
r:
	m.StepsLeft = b - 1
	bg = Fn5328(m, w, j, x, y)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		s = w
		t = j
		u = x
		v = 0
		goto a
	}
	e = bg
	goto s
t:
	z = w
	goto u
v:
	if z != 0 {
		aO = z
		aP = j
		goto F
	}
	bk = m.G0
	an = 16
	O = bk - an
	m.G0 = O
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ao
	bl = *(*int32)(unsafe.Add(a, uint32(ao+76)))
	m.G0 = O + an
	l = bl
	goto w
x:
	bn = m.G1
	if bn == 2 {
		goto I
	}
	A = l
	P = 3601
J:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto K
	}
	aq = 0
L:
	if base.B2i32(bu == 0)|base.B2i32(aq == 0) != 0 {
		goto M
	}
	ar = A
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = 1
	bO = m.G1
	if bO == au {
		s = l
		t = j
		u = e
		v = au
		goto a
	}
	p = at
	goto y
I:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 8
	br = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	A = bs
	P = bt
	goto J
P:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(as))) = A
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = P
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 8
	at = 0
	goto f
K:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aq = bB
	goto L
M:
	m.StepsLeft = b - 1
	bC = Fn6838(m, A, P, 2)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto P
	}
	ar = bC
	goto N
O:
	at = ar
	goto f
z:
	Q = 0
	bQ = m.G1
	if bQ == 2 {
		goto Q
	}
	h = N
	av = Q
	aw = Q
R:
	bY = m.G1
	if bY == 2 {
		goto S
	}
	S = Q
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	T = av
	B = aw
V:
	b7 = m.G1
	if b7 == 0 {
		goto W
	}
	C = T
X:
	b9 = m.G1
	ay = 0
	if base.B2i32(b9 == ay)|base.B2i32(S == ay) != 0 {
		goto Y
	}
	U = C
Z:
	cc = m.G1
	if cc == 0 {
		goto aa
	}
	D = h
ab:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(S == 1) != 0 {
		goto ac
	}
ad:
	cg = m.G1
	if cg == 0 {
		goto ae
	}
	V = D
g:
	ch = m.G1
	if ch == 0 {
		goto af
	}
h:
	cr = m.G1
	if cr == 1 {
		s = l
		t = p
		u = e
		v = 2
		goto a
	}
	goto A
Q:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	h = bV
	av = bX
	aw = bW
	goto R
i:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aD
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aB
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = B
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 12
	goto h
S:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	S = b4
	goto T
U:
	b6 = m.G0
	ax = b6 - 16
	m.G0 = ax
	T = base.B2i32(h == 2)
	B = ax
	goto V
W:
	if T != 0 {
		V = h
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[60]))
	C = b8
	goto X
Y:
	m.StepsLeft = b - 1
	ca = Fn4428(m, h, C)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aB = h
		aC = C
		aD = 0
		goto i
	}
	U = ca
	goto Z
aa:
	if U != 0 {
		V = h
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	D = cd
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, D, 16950620, 0)
	a = m.M
	b = m.StepsLeft
	az = 1
	cf = m.G1
	if cf == az {
		aB = D
		aC = U
		aD = az
		goto i
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA+76))) = V
	m.G0 = B + 16
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	goto C
D:
	n = 0
	cu = m.G1
	if cu == 2 {
		goto ag
	}
	q = J
	E = y
	X = 16960550
	r = o
	aE = n
	aF = n
	aG = n
	aH = n
	aI = n
ah:
	cI = m.G1
	if cI == 2 {
		goto ai
	}
	F = n
aj:
	cP = m.G1
	if cP == 0 {
		goto ak
	}
	aa = aE
	ab = aF
	G = aG
	ac = aH
	ad = aI
al:
	cT = m.G1
	aL = 0
	if base.B2i32(cT == aL)|base.B2i32(F == aL) != 0 {
		goto am
	}
	f = r
an:
	cW = m.G1
	if cW == 0 {
		goto ao
	}
	H = E
ap:
	cY = m.G1
	if cY == 0 {
		goto aq
	}
ar:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(F == 1) != 0 {
		goto as
	}
b:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(F == 2) != 0 {
		goto at
	}
au:
	c3 = m.G1
	if c3 == 0 {
		goto c
	}
av:
	c4 = m.G1
	if c4 == 0 {
		goto aw
	}
c:
	c6 = m.G1
	if c6 == 0 {
		goto ax
	}
j:
	dg = m.G1
	if dg == 1 {
		s = l
		t = p
		u = e
		v = 3
		goto a
	}
	goto E
ag:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 36
	cy = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = cz
	E = cH
	X = cA
	r = cB
	aE = cC
	aF = cD
	aG = cE
	aH = cF
	aI = cG
	goto ah
d:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ag
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 36
	goto j
ai:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	F = cO
	goto aj
ak:
	cQ = m.G0
	Y = cQ - 16
	m.G0 = Y
	aJ = q + 8
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Z = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.StepsLeft = b - 1
	cS = Fn4020(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = r
	if Z != 6 {
		goto ay
	}
	aK = 0
az:
	aa = Z
	ab = Y
	G = aJ
	ac = aK
	ad = cS
	goto al
ay:
	aK = Z
	goto az
am:
	aM = 0
	m.StepsLeft = b - 1
	cU = Fn2344(m, ac, ad, E, -1, aM, X, r)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		ae = E
		af = r
		ag = aM
		goto d
	}
	f = cU
	goto an
ao:
	switch aa {
	case 0:
		goto av
	default:
		goto c
	case 2:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = f
	H = base.B2i32(f == 0)
	goto ap
aq:
	if H != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2819(m, q, f)
	a = m.M
	b = m.StepsLeft
	aN = 1
	c0 = m.G1
	if c0 == aN {
		ae = H
		af = f
		ag = aN
		goto d
	}
	goto b
at:
	m.StepsLeft = b - 1
	Fn2513(m, f)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ae = H
		af = f
		ag = 2
		goto d
	}
	goto au
aw:
	c5 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 6
	goto c
ax:
	m.G0 = ab + 16
	goto j
G:
	dj = m.G1
	if dj == 2 {
		goto aA
	}
	ah = e
aB:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto aC
	}
	aQ = 0
aD:
	if base.B2i32(dq == 0)|base.B2i32(aQ == 0) != 0 {
		goto aE
	}
aF:
	dz = m.G1
	if dz == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dK = m.G1
	if dK == 1 {
		s = aO
		t = aP
		u = e
		v = 4
		goto a
	}
	goto e
aA:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	ah = dp
	goto aB
aG:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + aR
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = ah
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + aR
	goto k
aC:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aQ = dx
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4984(m, ah)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aG
	}
	goto aF
H:
	m.G0 = o + 16
	m.StepsLeft = b
	return e
}
func Fn4199(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var bg, bh, bi, bj, bk, P, bl, bm, Q, R, bn, bo, bp, bq, br, bs int32
	var bt, S, bu, aq, bv, bw, y, ar, T, k, z, as, U, l, A, at int32
	var V, n, bx, B, by, bz, bA, bB, bC, C, bD, bE, bF, au, av, aw int32
	var bG, bH, bI, bJ, bK, bL, bM, W, bN, bO, X, ax, bP, D, E, Y int32
	var bQ, ay, bR, bS, o, bT, Z, bU, bV, bW, az, bX, bY, aA, aB, aC int32
	var bZ, b0, b1, b2, b3, b4, F, b5, b6, b7, aD, aE, b8, aF, b9, aG int32
	var ca, cb, cc, cd, ce, cf, aa, cg, ch, ci int32
	var cj, ab, ck, G, p, e, aH, H, I, aI, b, ac, aJ, q, aK, aL float64
	var aM, u, aN, aO, ad, aP, aQ, aR, ae, r, f, aS, J, K, aT, c float64
	var af, aU, s, aV, aW, aX, v, aY, aZ, ag, a0, a1, a2, ah, i, g float64
	var a3, L, N, a4, d, ai, a5, t, a6, a7, a8, w, a9, ba, aj, bb float64
	var bc, bd, ak, j, x, be, al, cl, am, bf float64
	var O, an, ao, ap int64
	bg = m.G1
	if bg == 2 {
		goto r
	}
	Q = l0
	R = l1
	ab = float64(0)
s:
	bn = m.G1
	if bn == 2 {
		goto t
	}
	S = 0
u:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(S == aq) != 0 {
		goto v
	}
	G = ab
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	al = G
y:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(S == 1) != 0 {
		goto z
	}
	aF = Q
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	cj = *(*float64)(unsafe.Add(a, uint32(P)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = bl
	R = bm
	ab = cj
	goto s
f:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aG
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Q
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = R
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = bf
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	m.StepsLeft = h
	return 0
t:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	S = bt
	goto u
v:
	m.StepsLeft = h - 1
	ck = Fn4470(m, R)
	a = m.M
	h = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		bf = ab
		aG = 0
		goto f
	}
	G = ck
	goto w
x:
	p = base.F64_abs(G)
	O = base.I64_reinterpret_f64(p)
	if 4603122931675955200 <= uint64(O) {
		goto C
	}
	if 4598272728187797504 <= uint64(O) {
		goto D
	}
	if uint64(O) < 4503599627370496 {
		x = p
		goto d
	}
	g = base.F64_mul(p, float64(-2))
	ap = base.I64_reinterpret_f64(g)
	A = base.I32_wrap_i64(int64(uint64(ap)>>32)) & 2147483647
	if 1078159482 <= uint32(A) {
		goto E
	}
	if uint32(A) < 1071001155 {
		goto F
	}
	if 1072734897 < uint32(A) {
		goto g
	}
	if 0 <= ap {
		goto G
	}
	L = float64(-1.9082149292705877e-10)
	V = -1
	N = base.F64_add(g, float64(0.6931471803691238))
h:
	a4 = base.F64_sub(N, L)
	d = a4
	ai = base.F64_sub(base.F64_sub(N, a4), L)
	n = V
H:
	a5 = base.F64_mul(d, float64(0.5))
	t = base.F64_mul(d, a5)
	a6 = base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	a7 = base.F64_sub(float64(3), base.F64_mul(a6, a5))
	a8 = base.F64_mul(t, base.F64_div(base.F64_sub(a6, a7), base.F64_sub(float64(6), base.F64_mul(d, a7))))
	if n == 0 {
		goto I
	}
	w = base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_sub(a8, ai)), ai), t)
	switch n + 1 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	ba = base.F64_reinterpret_i64(base.I64_extend_i32_u(n+1023) << 52)
	if 57 <= uint32(n) {
		goto L
	}
	bc = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-n) << 52)
	if uint32(n) <= 19 {
		goto M
	}
	bd = base.F64_add(base.F64_sub(d, base.F64_add(w, bc)), float64(1))
N:
	ak = base.F64_mul(bd, ba)
i:
	j = ak
a:
	x = base.F64_div(base.F64_neg(j), base.F64_add(j, float64(2)))
d:
	if base.I64_reinterpret_f64(G) < 0 {
		goto O
	}
	be = x
P:
	al = be
	goto y
C:
	if 4626322721511309312 <= uint64(O) {
		goto Q
	}
	e = base.F64_add(p, p)
	an = base.I64_reinterpret_f64(e)
	y = base.I32_wrap_i64(int64(uint64(an)>>32)) & 2147483647
	if 1078159482 <= uint32(y) {
		goto R
	}
	if uint32(y) < 1071001155 {
		goto S
	}
	if 1072734897 < uint32(y) {
		goto j
	}
	if 0 <= an {
		goto T
	}
	H = float64(-1.9082149292705877e-10)
	T = -1
	I = base.F64_add(e, float64(0.6931471803691238))
k:
	aI = base.F64_sub(I, H)
	b = aI
	ac = base.F64_sub(base.F64_sub(I, aI), H)
	k = T
U:
	aJ = base.F64_mul(b, float64(0.5))
	q = base.F64_mul(b, aJ)
	aK = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aL = base.F64_sub(float64(3), base.F64_mul(aK, aJ))
	aM = base.F64_mul(q, base.F64_div(base.F64_sub(aK, aL), base.F64_sub(float64(6), base.F64_mul(b, aL))))
	if k == 0 {
		goto V
	}
	u = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(aM, ac)), ac), q)
	switch k + 1 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
	aO = base.F64_reinterpret_i64(base.I64_extend_i32_u(k+1023) << 52)
	if 57 <= uint32(k) {
		goto Y
	}
	aQ = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-k) << 52)
	if uint32(k) <= 19 {
		goto Z
	}
	aR = base.F64_add(base.F64_sub(b, base.F64_add(u, aQ)), float64(1))
aa:
	ae = base.F64_mul(aR, aO)
l:
	r = ae
b:
	x = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(r, float64(2))))
	goto d
Q:
	x = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), p), float64(1))
	goto d
S:
	if uint32(y) < 1016070144 {
		ae = e
		goto l
	}
	b = e
	ac = float64(0)
	k = 0
	goto U
j:
	ar = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), e)))
	aH = base.F64_convert_i32_s(ar)
	H = base.F64_mul(aH, float64(1.9082149292705877e-10))
	T = ar
	I = base.F64_add(e, base.F64_mul(aH, float64(-0.6931471803691238)))
	goto k
R:
	if base.F64_ne(e, e) != 0 {
		ae = e
		goto l
	}
	if an < 0 {
		goto ab
	}
	if base.F64_gt(e, float64(709.782712893384)) == 0 {
		goto j
	}
	r = base.F64_mul(e, float64(8.98846567431158e+307))
	goto b
ab:
	r = float64(-1)
	goto b
T:
	H = float64(1.9082149292705877e-10)
	T = 1
	I = base.F64_add(e, float64(-0.6931471803691238))
	goto k
V:
	r = base.F64_sub(b, base.F64_sub(base.F64_mul(b, aM), q))
	goto b
X:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto ac
	}
	aN = base.F64_sub(b, u)
	r = base.F64_add(base.F64_add(aN, aN), float64(1))
	goto b
W:
	r = base.F64_add(base.F64_mul(base.F64_sub(b, u), float64(0.5)), float64(-0.5))
	goto b
ac:
	r = base.F64_mul(base.F64_sub(u, base.F64_add(b, float64(0.5))), float64(-2))
	goto b
Y:
	ad = base.F64_add(base.F64_sub(b, u), float64(1))
	if k == 1024 {
		goto ad
	}
	aP = base.F64_mul(ad, aO)
ae:
	r = base.F64_add(aP, float64(-1))
	goto b
ad:
	aP = base.F64_mul(base.F64_add(ad, ad), float64(8.98846567431158e+307))
	goto ae
Z:
	aR = base.F64_add(base.F64_sub(float64(1), aQ), base.F64_sub(b, u))
	goto aa
D:
	f = base.F64_add(p, p)
	ao = base.I64_reinterpret_f64(f)
	z = base.I32_wrap_i64(int64(uint64(ao)>>32)) & 2147483647
	if 1078159482 <= uint32(z) {
		goto af
	}
	if uint32(z) < 1071001155 {
		goto ag
	}
	if 1072734897 < uint32(z) {
		goto m
	}
	if 0 <= ao {
		goto ah
	}
	J = float64(-1.9082149292705877e-10)
	U = -1
	K = base.F64_add(f, float64(0.6931471803691238))
n:
	aT = base.F64_sub(K, J)
	c = aT
	af = base.F64_sub(base.F64_sub(K, aT), J)
	l = U
ai:
	aU = base.F64_mul(c, float64(0.5))
	s = base.F64_mul(c, aU)
	aV = base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aW = base.F64_sub(float64(3), base.F64_mul(aV, aU))
	aX = base.F64_mul(s, base.F64_div(base.F64_sub(aV, aW), base.F64_sub(float64(6), base.F64_mul(c, aW))))
	if l == 0 {
		goto aj
	}
	v = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(aX, af)), af), s)
	switch l + 1 {
	case 0:
		goto ak
	default:
	case 2:
		goto al
	}
	aZ = base.F64_reinterpret_i64(base.I64_extend_i32_u(l+1023) << 52)
	if 57 <= uint32(l) {
		goto am
	}
	a1 = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-l) << 52)
	if uint32(l) <= 19 {
		goto an
	}
	a2 = base.F64_add(base.F64_sub(c, base.F64_add(v, a1)), float64(1))
ao:
	ah = base.F64_mul(a2, aZ)
o:
	i = ah
c:
	x = base.F64_div(i, base.F64_add(i, float64(2)))
	goto d
ag:
	if uint32(z) < 1016070144 {
		ah = f
		goto o
	}
	c = f
	af = float64(0)
	l = 0
	goto ai
m:
	as = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), f)))
	aS = base.F64_convert_i32_s(as)
	J = base.F64_mul(aS, float64(1.9082149292705877e-10))
	U = as
	K = base.F64_add(f, base.F64_mul(aS, float64(-0.6931471803691238)))
	goto n
af:
	if base.F64_ne(f, f) != 0 {
		ah = f
		goto o
	}
	if ao < 0 {
		goto ap
	}
	if base.F64_gt(f, float64(709.782712893384)) == 0 {
		goto m
	}
	i = base.F64_mul(f, float64(8.98846567431158e+307))
	goto c
ap:
	i = float64(-1)
	goto c
ah:
	J = float64(1.9082149292705877e-10)
	U = 1
	K = base.F64_add(f, float64(-0.6931471803691238))
	goto n
aj:
	i = base.F64_sub(c, base.F64_sub(base.F64_mul(c, aX), s))
	goto c
al:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto aq
	}
	aY = base.F64_sub(c, v)
	i = base.F64_add(base.F64_add(aY, aY), float64(1))
	goto c
ak:
	i = base.F64_add(base.F64_mul(base.F64_sub(c, v), float64(0.5)), float64(-0.5))
	goto c
aq:
	i = base.F64_mul(base.F64_sub(v, base.F64_add(c, float64(0.5))), float64(-2))
	goto c
am:
	ag = base.F64_add(base.F64_sub(c, v), float64(1))
	if l == 1024 {
		goto ar
	}
	a0 = base.F64_mul(ag, aZ)
as:
	i = base.F64_add(a0, float64(-1))
	goto c
ar:
	a0 = base.F64_mul(base.F64_add(ag, ag), float64(8.98846567431158e+307))
	goto as
an:
	a2 = base.F64_add(base.F64_sub(float64(1), a1), base.F64_sub(c, v))
	goto ao
F:
	if uint32(A) < 1016070144 {
		ak = g
		goto i
	}
	d = g
	ai = float64(0)
	n = 0
	goto H
g:
	at = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(g, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), g)))
	a3 = base.F64_convert_i32_s(at)
	L = base.F64_mul(a3, float64(1.9082149292705877e-10))
	V = at
	N = base.F64_add(g, base.F64_mul(a3, float64(-0.6931471803691238)))
	goto h
E:
	if base.F64_ne(g, g) != 0 {
		ak = g
		goto i
	}
	if ap < 0 {
		goto at
	}
	if base.F64_gt(g, float64(709.782712893384)) == 0 {
		goto g
	}
	j = base.F64_mul(g, float64(8.98846567431158e+307))
	goto a
at:
	j = float64(-1)
	goto a
G:
	L = float64(1.9082149292705877e-10)
	V = 1
	N = base.F64_add(g, float64(-0.6931471803691238))
	goto h
I:
	j = base.F64_sub(d, base.F64_sub(base.F64_mul(d, a8), t))
	goto a
K:
	if base.F64_lt(d, float64(-0.25)) != 0 {
		goto au
	}
	a9 = base.F64_sub(d, w)
	j = base.F64_add(base.F64_add(a9, a9), float64(1))
	goto a
J:
	j = base.F64_add(base.F64_mul(base.F64_sub(d, w), float64(0.5)), float64(-0.5))
	goto a
au:
	j = base.F64_mul(base.F64_sub(w, base.F64_add(d, float64(0.5))), float64(-2))
	goto a
L:
	aj = base.F64_add(base.F64_sub(d, w), float64(1))
	if n == 1024 {
		goto av
	}
	bb = base.F64_mul(aj, ba)
aw:
	j = base.F64_add(bb, float64(-1))
	goto a
av:
	bb = base.F64_mul(base.F64_add(aj, aj), float64(8.98846567431158e+307))
	goto aw
M:
	bd = base.F64_add(base.F64_sub(float64(1), bc), base.F64_sub(d, w))
	goto N
O:
	be = base.F64_neg(x)
	goto P
z:
	B = 0
	by = m.G1
	if by == 2 {
		goto ax
	}
	am = al
	au = B
	av = B
	aw = B
ay:
	bG = m.G1
	if bG == 2 {
		goto az
	}
	W = B
aA:
	bN = m.G1
	if bN == 0 {
		goto aB
	}
	D = au
	E = av
	Y = aw
aC:
	bQ = m.G1
	ay = 0
	if base.B2i32(bQ == ay)|base.B2i32(W == ay) != 0 {
		goto aD
	}
	o = D
aE:
	bT = m.G1
	if bT == 0 {
		goto aF
	}
	Z = E
aG:
	bU = m.G1
	if bU == 0 {
		goto aH
	}
aI:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(W == 1) != 0 {
		goto aJ
	}
e:
	bY = m.G1
	if bY == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aE = 1
	b8 = m.G1
	if b8 == aE {
		bf = al
		aG = aE
		goto f
	}
	aF = aD
	goto A
ax:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bC)))
	cl = *(*float64)(unsafe.Add(a, uint32(C)))
	bD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	am = cl
	au = bF
	av = bD
	aw = bE
	goto ay
q:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aC
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*float64)(unsafe.Add(a, uint32(F))) = am
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = Y
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	aD = 0
	goto p
az:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	W = bM
	goto aA
aB:
	bO = m.G0
	X = bO - 16
	m.G0 = X
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ax
	bP = *(*int32)(unsafe.Add(a, _consts[61]))
	D = ax
	E = bP
	Y = X
	goto aC
aD:
	m.StepsLeft = h - 1
	bR = Fn2814(m, D, E, 4, 20)
	a = m.M
	h = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aA = D
		aB = E
		aC = 0
		goto q
	}
	o = bR
	goto aE
aF:
	*(*float64)(unsafe.Add(a, uint32(o+12))) = am
	Z = base.B2i32(o == 0)
	goto aG
aH:
	if Z != 0 {
		goto e
	}
	if o&3 != 0 {
		goto e
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bV&8 != 0 {
		goto e
	}
	goto aI
aJ:
	m.StepsLeft = h - 1
	Fn6784(m, o)
	a = m.M
	h = m.StepsLeft
	az = 1
	bX = m.G1
	if bX == az {
		aA = o
		aB = Z
		aC = az
		goto q
	}
	goto e
aK:
	m.G0 = Y + 16
	aD = o
	goto p
B:
	m.StepsLeft = h
	return aF
}
func Fn4249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aF, aG, aH, aI, aJ, n, aK, aL, aM, aN, e, c, S, T, aO int32
	var aP, aQ, aR, aS, aT, aU, z, aV, aW, U, A, d, aX, aY, V, W int32
	var X, B, aZ, Y, C, a0, a1, a2, a3, a4, f, a5, a6, a7, a8, g int32
	var D, Z, aa, a9, ba, bb, bc, bd, be, bf, o, bg, bh, ab, E, h int32
	var i, bi, ac, ad, ae, F, bj, af, bk, bl, p, bm, bn, ag, bo, G int32
	var bp, bq, br, ah, q, bs, H, I, bt, bu, bv, bw, bx, by, j, bz int32
	var bA, bB, ai, bC, J, bD, aj, bE, ak, bF, al, am, r, bG, s, bH int32
	var an, bI, bJ, bK, bL, bM, k, bN, bO, bP, bQ, bR, t, K, u, L int32
	var N, bS, bT, bU, bV, bW, bX, bY, O, bZ, ao, b0, b1, P, b2, b3 int32
	var Q, b4, b5, ap, b6, aq, b7, ar, as, at, b8, b9, ca, cb, cc, cd int32
	var l, ce, cf, cg, au, av, ch, aw, ci, ax, ay, v, cj, az, aA, ck int32
	var cl, cm, cn, co, cp, w, cq, cr, cs int32
	var ct, aB, aC, x, cu, cv, R, aD, aE float64
	y = 0
	aF = m.G1
	if aF == 2 {
		goto i
	}
	e = l0
	c = l1
	S = y
	T = y
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	z = y
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	A = S
	d = T
n:
	aX = m.G1
	if aX|A == 0 {
		goto o
	}
	B = A
p:
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(z == Y) != 0 {
		goto q
	}
	J = B
r:
	bD = m.G1
	if bD == 0 {
		v = J
		goto a
	}
	aj = J
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	r = aj
b:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	s = r
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(z == 1) != 0 {
		goto w
	}
	aw = e
x:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	ay = s
z:
	v = ay
a:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = aK
	c = aN
	S = aL
	T = aM
	goto j
e:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aA
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	m.StepsLeft = b
	return 0
k:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	z = aU
	goto l
m:
	aW = m.G0
	U = aW - 16
	m.G0 = U
	A = c & 1
	d = U
	goto n
o:
	aY = base.B2i32(c == 0)
	if c == 0 {
		r = aY
		goto b
	}
	V = c & 2
	if V != 0 {
		r = V
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = base.B2i32(W&31 != 10)
	if W&31 != 10 {
		aj = X
		goto s
	}
	B = X
	goto p
q:
	C = 0
	a0 = m.G1
	if a0 == 2 {
		goto B
	}
	g = c
	D = e
	Z = C
	aa = C
	aB = float64(0)
C:
	a9 = m.G1
	if a9 == 2 {
		goto D
	}
	o = C
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	E = D
	h = Z
	i = aa
	x = aB
G:
	bi = m.G1
	if bi == 0 {
		goto H
	}
	F = E
	R = x
I:
	bj = m.G1
	af = 0
	if base.B2i32(bj == af)|base.B2i32(o == af) != 0 {
		goto J
	}
	p = F
K:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(o == 1) != 0 {
		goto L
	}
	G = p
M:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(o == 2) != 0 {
		goto N
	}
	ah = h
O:
	q = ah
c:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bC = m.G1
	if bC == 1 {
		az = B
		aA = 0
		goto e
	}
	J = ai
	goto r
B:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ct = *(*float64)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = a5
	D = a8
	Z = a7
	aa = a6
	aB = ct
	goto C
d:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = I
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = h
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	ai = 0
	goto f
D:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	o = bf
	goto E
F:
	bh = m.G0
	ab = bh - 16
	m.G0 = ab
	aC = *(*float64)(unsafe.Add(a, uint32(D+12)))
	E = base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(aC)&9223372036854775807))
	h = 0
	i = ab
	x = aC
	goto G
H:
	if E != 0 {
		q = h
		goto c
	}
	m.StepsLeft = b - 1
	cu = Fn8148(m, x, i+8)
	a = m.M
	b = m.StepsLeft
	if base.F64_ne(cu, float64(0)) != 0 {
		q = h
		goto c
	}
	ac = 0
	ad = base.B2i32(g&1 == ac)
	if ad != ac {
		cv = *(*float64)(unsafe.Add(a, uint32(i)+8))
		F = ad
		R = cv
		goto I
	}
	if base.F64_eq(base.F64_convert_i32_s(g>>1), x) != 0 {
		goto Q
	}
	ae = 0
R:
	q = ae
	goto c
Q:
	ae = 6
	goto R
J:
	m.StepsLeft = b - 1
	bk = Fn1649(m, R)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		H = F
		I = 0
		goto d
	}
	p = bk
	goto K
L:
	m.StepsLeft = b - 1
	bn = Fn1619(m, p)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bo = m.G1
	if bo == ag {
		H = p
		I = ag
		goto d
	}
	G = bn
	goto M
N:
	m.StepsLeft = b - 1
	bq = Fn1655(m, g, G)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		H = G
		I = 2
		goto d
	}
	ah = bq
	goto O
P:
	m.G0 = i + 16
	ai = q
	goto f
t:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = base.B2i32(ak&31 != 4)
	if ak&31 != 4 {
		r = bF
		goto b
	}
	al = 12
	aD = *(*float64)(unsafe.Add(a, uint32(c+al)))
	*(*float64)(unsafe.Add(a, uint32(d))) = aD
	aE = *(*float64)(unsafe.Add(a, uint32(e+al)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aE
	if base.F64_eq(aE, aD) != 0 {
		goto S
	}
	am = 0
T:
	v = am
	goto a
S:
	am = 6
	goto T
u:
	if e == c {
		v = 6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 140
	s = d + 8
	goto v
w:
	an = 0
	bI = m.G1
	if bI == 2 {
		goto U
	}
	t = 2596
	K = e
	u = c
	L = s
	N = an
V:
	bS = m.G1
	if bS == 2 {
		goto W
	}
	O = an
X:
	bZ = m.G1
	ao = 0
	if base.B2i32(bZ == ao)|base.B2i32(O == ao) != 0 {
		goto Y
	}
	P = u
Z:
	b2 = m.G1
	if b2 == 0 {
		goto aa
	}
	Q = N
ab:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(O == 1) != 0 {
		goto ac
	}
	aq = t
ad:
	b7 = m.G1
	if b7 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = 1
	ch = m.G1
	if ch == av {
		az = s
		aA = av
		goto e
	}
	aw = au
	goto x
U:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = bN
	K = bR
	u = bO
	L = bP
	N = bQ
	goto V
h:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = at
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = as
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	au = 0
	goto g
W:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	O = bY
	goto X
Y:
	m.StepsLeft = b - 1
	b0 = Fn2852(m, u)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ar = u
		as = N
		at = 0
		goto h
	}
	P = b0
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	Q = b3
	goto ab
ac:
	m.StepsLeft = b - 1
	b5 = Fn6480(m, t, K, P, L, 0, Q)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b6 = m.G1
	if b6 == ap {
		ar = P
		as = Q
		at = ap
		goto h
	}
	aq = b5
	goto ad
ae:
	au = aq
	goto g
y:
	if aw&-3 != 0 {
		goto af
	}
	ax = 0
ag:
	ay = ax
	goto z
af:
	ax = 6
	goto ag
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return v
}
func Fn4326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ai, aj, ak, al, am, h, an, ao, ap, aq, ar, c, e, K, B int32
	var C, as, at, au, av, aw, ax, ay, f, az, aA, L, d, aB, N, aC int32
	var aD, g, aE, t, aF, O, aG, aH, aI, aJ, aK, i, aL, aM, aN, aO int32
	var aP, u, D, v, E, F, aQ, aR, aS, aT, aU, aV, aW, G, aX, P int32
	var aY, aZ, H, a0, a1, I, a2, a3, Q, a4, R, a5, S, T, U, a6 int32
	var a7, a8, a9, ba, bb, j, bc, bd, be, V, W, bf, J, bg, k, bh int32
	var X, bi, bj, w, bk, bl, Y, bm, bn, x, bo, Z, bp, bq, br, bs int32
	var bt, aa, bu, bv, y, ab, bw, bx, by, bz, bA, bB, bC, ac, bD, bE int32
	var z, A, bF, ad, bG, bH, ae, bI, bJ, bK, bL, bM, bN, bO, af, bP int32
	var bQ, bR, ag, bS, ah, bT, l, n, o, p, q, bU, bV, bW, bX, bY int32
	var bZ, r, b0, b1, b2 int32
	s = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	c = l0
	e = l1
	K = s
	B = s
	C = s
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	f = s
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	d = K
j:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(f == N) != 0 {
		goto k
	}
	g = C
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	t = B
n:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	J = t
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	k = J
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
	w = e
t:
	bk = m.G1
	if bk == 0 {
		goto u
	}
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 3) != 0 {
		goto w
	}
	x = c
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 4) != 0 {
		goto y
	}
	ah = x
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = an
	e = ar
	K = ao
	B = ap
	C = aq
	goto f
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	m.StepsLeft = b
	return 0
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	f = ay
	goto h
i:
	aA = m.G0
	L = aA - 32
	m.G0 = L
	d = L
	goto j
k:
	m.StepsLeft = b - 1
	aC = Fn4296(m, c, e)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		l = c
		n = e
		o = B
		p = C
		q = 0
		goto a
	}
	g = aC
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3697
	t = d + 24
	goto n
o:
	O = 0
	aG = m.G1
	if aG == 2 {
		goto B
	}
	u = 2596
	D = e
	v = c
	E = t
	F = O
C:
	aQ = m.G1
	if aQ == 2 {
		goto D
	}
	G = O
E:
	aX = m.G1
	P = 0
	if base.B2i32(aX == P)|base.B2i32(G == P) != 0 {
		goto F
	}
	H = v
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
	I = F
I:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(G == 1) != 0 {
		goto J
	}
	R = u
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = 1
	bf = m.G1
	if bf == W {
		l = c
		n = e
		o = t
		p = g
		q = W
		goto a
	}
	J = V
	goto p
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = aL
	D = aP
	v = aM
	E = aN
	F = aO
	goto C
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = T
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	V = 0
	goto b
D:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	G = aW
	goto E
F:
	m.StepsLeft = b - 1
	aY = Fn2852(m, v)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		S = v
		T = F
		U = 0
		goto c
	}
	H = aY
	goto G
H:
	m.StepsLeft = b - 1
	a1 = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	I = a1
	goto I
J:
	m.StepsLeft = b - 1
	a3 = Fn6480(m, u, D, H, E, 0, I)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a4 = m.G1
	if a4 == Q {
		S = H
		T = I
		U = Q
		goto c
	}
	R = a3
	goto K
L:
	V = R
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	k = d + 16
	goto r
s:
	X = 1
	m.StepsLeft = b - 1
	bi = Fn6978(m, e, 42, X, k)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == X {
		l = c
		n = e
		o = k
		p = g
		q = 2
		goto a
	}
	w = bi
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	goto v
w:
	Y = 1
	m.StepsLeft = b - 1
	bm = Fn6978(m, c, 45, Y, d)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == Y {
		l = c
		n = w
		o = k
		p = g
		q = 3
		goto a
	}
	x = bm
	goto x
y:
	Z = 0
	bp = m.G1
	if bp == 2 {
		goto M
	}
	y = x
	ab = Z
N:
	bw = m.G1
	if bw == 2 {
		goto O
	}
	ac = Z
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	A = ab
R:
	bF = m.G1
	ad = 0
	if base.B2i32(bF == ad)|base.B2i32(ac == ad) != 0 {
		goto S
	}
	ae = y
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bS = m.G1
	if bS == 1 {
		l = x
		n = w
		o = k
		p = g
		q = 4
		goto a
	}
	ah = ag
	goto z
M:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	bv = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	y = bu
	ab = bv
	goto N
V:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = A
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	ag = 0
	goto d
O:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ac = bC
	goto P
Q:
	bE = m.G0
	z = bE - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	A = z
	goto R
S:
	m.StepsLeft = b - 1
	bG = Fn1416(m, 2, A)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto V
	}
	ae = bG
	goto T
U:
	m.G0 = A + 16
	ag = ae
	goto d
A:
	m.G0 = d + 32
	m.StepsLeft = b
	return ah
}
func Fn4439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aj, ak, al, am, an, g, ao, ap, aq, ar, as, d, w, c, x int32
	var O, at, au, av, aw, ax, ay, az, e, aA, h, aB, t, P, Q, u int32
	var i, aC, R, aD, aE, j, aF, S, aG, aH, aI, aJ, aK, k, aL, aM int32
	var aN, aO, aP, y, z, A, B, T, aQ, aR, aS, aT, aU, aV, aW, U int32
	var aX, aY, V, C, D, W, aZ, a0, a1, X, a2, E, a3, Y, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, l, bd, be, bf, Z, bg, bh, f, n int32
	var bi, aa, bj, bk, F, G, bl, bm, v, bn, bo, bp, ab, H, ac, bq int32
	var ad, br, bs, bt, bu, bv, ae, bw, bx, I, af, by, bz, bA, bB, bC int32
	var bD, bE, ag, bF, bG, J, bH, K, L, bI, ah, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, ai, bR, bS, bT, bU, bV, o, p, q, r, bW, bX, bY int32
	var bZ, b0, b1, s, b2, b3, b4 int32
	_ = a4
	N = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	d = l0
	w = l1
	c = l2
	x = l3
	O = N
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	e = N
g:
	aA = m.G1
	if aA != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	i = h
k:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(e == R) != 0 {
		goto l
	}
	j = c
m:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	f = j
	n = i
b:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 2) != 0 {
		goto q
	}
r:
	bk = m.G1
	if bk == 0 {
		goto s
	}
	F = f
	G = n
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	v = d
v:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	ab = v
	H = F
	ac = G
z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ao
	w = as
	c = ap
	x = aq
	O = ar
	goto e
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = r
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	m.StepsLeft = b
	return 0
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	e = az
	goto g
h:
	h = O
	goto i
j:
	if h != 0 {
		f = c
		n = h
		goto b
	}
	if c&3 != 0 {
		f = c
		n = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&31 != 2 {
		f = c
		n = t
		goto b
	}
	P = 8194
	if t&P == P {
		F = c
		G = t
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if Q != -1 {
		goto D
	}
	u = 0
E:
	if u == 0 {
		ab = d
		H = c
		ac = u
		goto z
	}
	i = u
	goto k
D:
	u = Q
	goto E
l:
	m.StepsLeft = b - 1
	aD = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		o = d
		p = c
		q = i
		r = 0
		goto a
	}
	j = aD
	goto m
n:
	S = 0
	aG = m.G1
	if aG == 2 {
		goto F
	}
	y = j
	z = d
	A = w
	B = x
	T = S
G:
	aQ = m.G1
	if aQ == 2 {
		goto H
	}
	U = S
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
	E = T
K:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(U == Y) != 0 {
		goto L
	}
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
c:
	Z = 1
	bg = m.G1
	if bg == Z {
		o = d
		p = j
		q = i
		r = Z
		goto a
	}
	goto o
F:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+16))
	y = aL
	z = aM
	A = aN
	B = aO
	T = aP
	goto G
O:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = E
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	goto c
H:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	U = aW
	goto I
J:
	aY = m.G0
	V = 16
	C = aY - V
	m.G0 = C
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	W = D + 8
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	a0 = Fn6941(m, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D+80))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(a1+V)))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 | 2048
	E = C
	goto K
L:
	m.StepsLeft = b - 1
	a4 = Fn7122(m, y, 3281, z, A, B)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto O
	}
	goto M
N:
	m.G0 = E + 16
	goto c
p:
	m.StepsLeft = b
	return j
q:
	aa = 2
	m.StepsLeft = b - 1
	Fn2348(m, f, aa)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		o = d
		p = f
		q = n
		r = aa
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bm
	goto v
w:
	m.StepsLeft = b - 1
	Fn2345(m, v, 16799384, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		o = v
		p = F
		q = G
		r = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ad = 0
	br = m.G1
	if br == 2 {
		goto P
	}
	I = H
	af = ad
Q:
	by = m.G1
	if by == 2 {
		goto R
	}
	ag = ad
S:
	bF = m.G1
	if bF == 0 {
		goto T
	}
	K = I
	L = af
U:
	bI = m.G1
	ah = 0
	if base.B2i32(bI == ah)|base.B2i32(ag == ah) != 0 {
		goto V
	}
W:
	bK = m.G1
	if bK == 0 {
		goto X
	}
Y:
	bU = m.G1
	if bU == 1 {
		o = ab
		p = H
		q = ac
		r = 4
		goto a
	}
	goto B
P:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(ae)))
	bx = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	I = bw
	af = bx
	goto Q
Z:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = K
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = L
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	goto Y
R:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ag = bE
	goto S
T:
	bG = m.G0
	J = bG - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	K = bH
	L = J
	goto U
V:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16958401, L)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto Z
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, v, w, x, y, z, c, A, B, C, D, E, F, G, H, g int32
	var k, l, n, f, h, i, p, I, J, K, L, N, O, P, q, Q int32
	var R, j, S, r, T, U, b, V, s, t, W, X, Y, Z, aa, ab int32
	var ac, ad, d, ae, af, ag int32
	var u, ah, ai, aj, ak, al, am int64
	o = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	g = l0
	k = l1
	l = l2
	n = l3
	f = l4
	h = l5
	i = l6
	p = o
b:
	I = m.G1
	if I == 2 {
		goto c
	}
	q = o
d:
	Q = m.G1
	if Q == 0 {
		goto e
	}
	j = p
f:
	S = m.G1
	r = 0
	if base.B2i32(S == r)|base.B2i32(q == r) != 0 {
		goto g
	}
	b = j
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 32
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = A
	k = B
	l = C
	n = D
	f = E
	h = F
	i = G
	p = H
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
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 32
	m.StepsLeft = e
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
	R = *(*int32)(unsafe.Add(a, uint32(g+204)))
	j = R
	goto f
g:
	m.StepsLeft = e - 1
	T = Fn4221(m, j, 9, 68)
	a = m.M
	e = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto j
	}
	b = T
	goto h
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = u
	*(*int64)(unsafe.Add(a, uint32(b+12))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2304
	ah = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+32))) = n
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	s = g + 208
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W&32767 | X<<15
	aj = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = am
	m.StepsLeft = e
	return b
}
func Fn4580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, v, w, x, y, z, c, A, B, C, D, E, F, G, H, g int32
	var k, l, n, f, h, i, p, I, J, K, L, N, O, P, q, Q int32
	var R, j, S, r, T, U, b, V, s, t, W, X, Y, Z, aa, ab int32
	var ac, ad, d, ae, af, ag int32
	var u, ah, ai, aj, ak, al, am int64
	o = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	g = l0
	k = l1
	l = l2
	n = l3
	f = l4
	h = l5
	i = l6
	p = o
b:
	I = m.G1
	if I == 2 {
		goto c
	}
	q = o
d:
	Q = m.G1
	if Q == 0 {
		goto e
	}
	j = p
f:
	S = m.G1
	r = 0
	if base.B2i32(S == r)|base.B2i32(q == r) != 0 {
		goto g
	}
	b = j
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 32
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = A
	k = B
	l = C
	n = D
	f = E
	h = F
	i = G
	p = H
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
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 32
	m.StepsLeft = e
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
	R = *(*int32)(unsafe.Add(a, uint32(g+204)))
	j = R
	goto f
g:
	m.StepsLeft = e - 1
	T = Fn4221(m, j, 10, 68)
	a = m.M
	e = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto j
	}
	b = T
	goto h
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = u
	*(*int64)(unsafe.Add(a, uint32(b+12))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2560
	ah = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+32))) = n
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	s = g + 208
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W&32767 | X<<15
	aj = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = am
	m.StepsLeft = e
	return b
}
func Fn4594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, B, C, D, E, F, c, G, H, I, J, K, L, N, h, o int32
	var p, q, g, t, u, O, P, Q, R, S, T, U, r, V, W, i int32
	var e, X, v, j, k, s, Y, w, Z, aa, ab, f, ac, ad, x, ae int32
	var l, af, ag, ah, y, ai, z, A, aj, ak, al, am, an, ao, d, ap int32
	var aq, ar int32
	n = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	h = l0
	o = l1
	p = l2
	q = l3
	g = l4
	t = n
	u = n
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	r = n
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	j = p
	k = t
	s = u
i:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)|base.B2i32(r == w) != 0 {
		goto j
	}
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	f = s
m:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	l = j
o:
	af = m.G1
	if af == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 28
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = G
	o = H
	p = I
	q = J
	g = K
	t = N
	u = L
	goto e
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = A
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 28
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
	r = U
	goto g
h:
	W = m.G0
	i = W - 16
	m.G0 = i
	e = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X&32512 != 4608 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if v != 0 {
		e = v
		goto q
	}
b:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	j = i + 12
	k = i
	s = e
	goto i
j:
	m.StepsLeft = b - 1
	Fn4689(m, h, j)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		z = s
		A = 0
		goto a
	}
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = ab
	goto m
n:
	m.StepsLeft = b - 1
	ad = Fn4568(m, h, o, f, q, g)
	a = m.M
	b = m.StepsLeft
	x = 1
	ae = m.G1
	if ae == x {
		z = f
		A = x
		goto a
	}
	l = ad
	goto o
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag&32767 | ah<<15
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(y)>>8)&127 - 19 {
	case 0, 2:
		goto r
	default:
	}
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return l
r:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y&32767 | ai<<15
	goto c
}
func Fn4602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, L, N, O, P, Q, i, R, S, T, U, e, g, v, o, V int32
	var W, X, Y, Z, aa, ab, p, ac, ad, f, ae, w, af, ag, d, ah int32
	var x, ai, y, aj, z, ak, al, A, am, q, an, B, r, s, C, ao int32
	var h, ap, aq, j, ar, as, D, at, au, k, t, u, av, aw, E, ax int32
	var c, ay, F, G, H, I, J, az, aA, aB, aC, aD, aE, l, aF, aG int32
	var aH int32
	var aI, K int64
	n = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	e = l0
	g = l1
	v = n
	o = n
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	p = n
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	f = v
i:
	ae = m.G1
	w = 0
	if base.B2i32(ae == w)|base.B2i32(p == w) != 0 {
		goto j
	}
	d = o
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	k = e
	t = f
	u = d
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	c = k
o:
	ay = m.G1
	if ay == 0 {
		goto p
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
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = R
	g = U
	v = S
	o = T
	goto e
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = J
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = I
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 16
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
	p = ab
	goto g
h:
	ad = *(*int32)(unsafe.Add(a, uint32(e+128)))
	f = ad
	goto i
j:
	m.StepsLeft = b - 1
	af = Fn2944(m, 8)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		G = e
		H = f
		I = o
		J = 0
		goto c
	}
	d = af
	goto k
l:
	x = f + 20
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	y = f + 28
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aj
	z = f + 16
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if ak == 0 {
		goto q
	}
r:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	aI = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g+36))) = aI
	am = m.G0
	q = am - 16
	m.G0 = q
	if d == A {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[45]))
	if an != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = q + 16
	as = *(*int32)(unsafe.Add(a, uint32(e+216)))
	*(*int32)(unsafe.Add(a, uint32(g+32))) = as
	D = e + 168
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	au = *(*int32)(unsafe.Add(a, uint32(e+204)))
	k = au
	t = D
	u = at
	goto m
q:
	al = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	goto r
s:
	B = *(*int32)(unsafe.Add(a, _consts[29]))
	if B == 0 {
		goto t
	}
	h = B
u:
	if h == 0 {
		j = h
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[50]))
	if ap != 0 {
		j = h
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h+328)))
	m.StepsLeft = b - 1
	Fn2890(m, aq, d)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	ar = Fn2800(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, ar, d)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	s = 0
	if r == s {
		j = s
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if C == 0 {
		j = s
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C+12)))
	h = ao
	goto u
n:
	m.StepsLeft = b - 1
	aw = Fn4221(m, k, 114, 56)
	a = m.M
	b = m.StepsLeft
	E = 1
	ax = m.G1
	if ax == E {
		G = k
		H = t
		I = u
		J = E
		goto c
	}
	c = aw
	goto o
p:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = K
	*(*int64)(unsafe.Add(a, uint32(c+12))) = K
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 29184
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c+48))) = F
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c
	*(*int32)(unsafe.Add(a, uint32(c+24))) = F
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(g+44))) = u
	m.StepsLeft = b
	return g
}
func Fn4630(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ax, ay, az, aA, aB, N, aC, aD, g, O, aE, aF, aG, aH, aI int32
	var aJ, aK, P, aL, Q, aM, aN, t, u, aO, v, w, l, R, S, h int32
	var i, T, aP, x, U, aQ, V, W, aR, y, X, aS, Y, Z, n, z int32
	var aT, aU, aV, A, aa, aW, B, ab, aX, ac, o, C, aY, ad, f, aZ int32
	var a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc, c, j int32
	var D, p, E, ae, af, ag, F, bd, be, bf, bg, bh, bi, bj, G, bk int32
	var bl, ah, bm, bn, bo, ai, aj, bp, bq, q, r, H, I, br, ak, bs int32
	var bt, al, bu, am, bv, bw, an, bx, by, bz, s, J, K, L, bA, bB int32
	var ao, bC, ap, bD, aq, ar, as, at, au, bE, bF, bG, bH, bI, bJ, e int32
	var bK, bL, bM, bN, av, bO, bP, bQ, bR, bS, bT, bU, aw, bV, bW, bX int32
	k = 0
	ax = m.G1
	if ax == 2 {
		goto g
	}
	g = l0
	O = k
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	P = k
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	t = k
	u = k
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	C = O
n:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(P == ad) != 0 {
		goto o
	}
p:
	av = C
q:
	bO = m.G1
	if bO == 0 {
		goto r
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
	N = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = aC
	O = aD
	goto h
s:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = g
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = C
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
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
	P = aK
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(g+128)))
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	aN = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	t = aN
	u = aM
	goto l
m:
	if t == 0 {
		goto t
	}
	v = t
	w = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if uint32(l) < 2 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if l != 0 {
		v = l
		w = R
		goto u
	}
	h = 0
	i = R
c:
	if uint32(i) < 2 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if T <= 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	x = aP
	U = T
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if aQ == 129 {
		goto x
	}
	V = U - 1
	if V != 0 {
		x = x + 4
		U = V
		goto w
	}
d:
	if uint32(h) < 2 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if W <= 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	y = aR
	X = W
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if aS == 129 {
		goto z
	}
	Y = X - 1
	if Y != 0 {
		y = y + 4
		X = Y
		goto y
	}
a:
	C = 0
	goto n
A:
	Z = *(*int32)(unsafe.Add(a, uint32(g+236)))
	n = 0
	if Z == n {
		o = n
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z+86))))
	if aT&32 != 0 {
		goto B
	}
	A = z
C:
	aa = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if aa == 0 {
		o = n
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A+24)))
	B = aW
	ab = aa
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 129 != aX {
		goto E
	}
	o = 1
b:
	if o != 0 {
		av = S
		goto q
	}
	goto a
t:
	h = 0
	i = u
	goto c
v:
	S = 1
	if l == S {
		goto A
	}
	h = v
	i = w
	goto c
x:
	m.StepsLeft = b
	return 1
z:
	m.StepsLeft = b
	return 1
B:
	aU = *(*int32)(unsafe.Add(a, uint32(z+108)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	A = aV
	goto C
E:
	ac = ab - 1
	if ac != 0 {
		B = B + 4
		ab = ac
		goto D
	}
	o = n
	goto b
o:
	f = 0
	aZ = m.G1
	if aZ == 2 {
		goto F
	}
	c = g
	j = f
	D = 16927954
	p = f
	E = f
	ae = f
	af = f
	ag = f
	F = f
G:
	bd = m.G1
	if bd == 2 {
		goto H
	}
	G = f
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	q = j
	r = ae
	H = af
	I = ag
K:
	br = m.G1
	ak = 0
	if base.B2i32(br == ak)|base.B2i32(G == ak) != 0 {
		goto L
	}
	al = q
M:
	bu = m.G1
	if bu == 0 {
		goto N
	}
	s = c
	J = al
	K = E
	L = F
O:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(G == 1) != 0 {
		goto P
	}
	ap = s
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
e:
	bN = m.G1
	if bN == 1 {
		goto s
	}
	goto p
F:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 36
	a3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a4
	j = bc
	D = a5
	p = a6
	E = a7
	ae = a8
	af = a9
	ag = ba
	F = bb
	goto G
f:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = au
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = at
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 36
	goto e
H:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	G = bj
	goto I
J:
	bl = m.G0
	ah = bl - 16
	m.G0 = ah
	if j != 0 {
		goto S
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bo = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ai = bn - bo
	aj = c + 144
T:
	bp = *(*int32)(unsafe.Add(a, uint32(aj)))
	bq = *(*int32)(unsafe.Add(a, uint32(c+180)))
	q = bq
	r = ah
	H = ai
	I = bp
	goto K
S:
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ai = bm
	aj = j + 8
	goto T
L:
	m.StepsLeft = b - 1
	bs = Fn3384(m, q)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		aq = c
		ar = q
		as = E
		at = F
		au = 0
		goto f
	}
	al = bs
	goto M
N:
	am = c + 240
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	bw = bv | 4096
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	an = c + 260
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	by = *(*int32)(unsafe.Add(a, uint32(c+152)))
	bz = *(*int32)(unsafe.Add(a, uint32(c+156)))
	s = bz
	J = an
	K = bx
	L = by
	goto O
P:
	m.StepsLeft = b - 1
	bB = Fn2344(m, K, L, I, H, s, D, p)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bC = m.G1
	if bC == ao {
		aq = s
		ar = J
		as = K
		at = L
		au = ao
		goto f
	}
	ap = bB
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(J))) = ap
	m.G0 = r + 16
	goto e
r:
	m.StepsLeft = b
	return av
}
func Fn4666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, E, F, G, H, I, f, J, K, L, N, O, g, l, d, e int32
	var r, P, Q, R, S, T, U, V, n, W, i, X, s, o, Y, t int32
	var u, Z, aa, p, ab, v, ac, w, j, ad, ae, k, af, ag, x, ah int32
	var b, ai, y, z, aj, ak, A, B, C, al, am, an, ao, ap, aq, h int32
	var ar, as, at int32
	var D, au, av int64
	q = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	g = l0
	l = l1
	d = l2
	e = l3
	r = q
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	n = q
f:
	W = m.G1
	if W != 0 {
		goto g
	}
	i = base.B2i32(d == 0)
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	o = i
j:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(n == t) != 0 {
		goto k
	}
	p = o
l:
	ab = m.G1
	if ab == 0 {
		j = p
		goto a
	}
	v = p
m:
	ac = m.G1
	if ac != 0 {
		goto n
	}
	w = 0
o:
	j = w
a:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	k = d
q:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	b = k
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 20
	I = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = J
	l = O
	d = K
	e = L
	r = N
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
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
	m.StepsLeft = c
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
	i = r
	goto h
i:
	if i != 0 {
		v = i
		goto m
	}
	s = -1
	if d == 3777 {
		j = s
		goto a
	}
	o = s
	goto j
k:
	u = 0
	m.StepsLeft = c - 1
	Z = Fn4618(m, g, d, u, e)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		A = d
		B = o
		C = u
		goto b
	}
	p = Z
	goto l
n:
	w = v
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(g+204)))
	k = ae
	goto q
r:
	m.StepsLeft = c - 1
	ag = Fn4221(m, k, 106, 36)
	a = m.M
	c = m.StepsLeft
	x = 1
	ah = m.G1
	if ah == x {
		A = k
		B = j
		C = x
		goto b
	}
	b = ag
	goto s
t:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = D
	*(*int64)(unsafe.Add(a, uint32(b+12))) = D
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 27136
	au = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = au
	av = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = av
	*(*int32)(unsafe.Add(a, uint32(b+32))) = j
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	y = g + 208
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = z
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj&32767 | ak<<15
	m.StepsLeft = c
	return b
}
func Fn4688(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, K, L, N, O, P, o, Q, R, S, i, d, v, T, U, V int32
	var W, X, Y, Z, p, aa, w, x, q, y, ab, z, j, ac, k, r int32
	var f, A, ad, l, B, C, ae, D, E, e, af, ag, n, s, ah, F int32
	var ai, g, c, aj, t, ak, G, al, H, I, J, am, an, ao, ap, aq int32
	var ar, u, as, at, au int32
	h = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	i = l0
	d = l1
	v = h
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	p = h
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	x = h
	q = v
	y = h
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	n = d
	s = q
k:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(p == F) != 0 {
		goto l
	}
m:
	g = n
	c = s
a:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	t = g
o:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(p == 1) != 0 {
		goto p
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
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	i = Q
	d = R
	v = S
	goto e
c:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = J
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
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
	p = Z
	goto g
h:
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w
	q = 0
	y = base.B2i32(w&32512 == 20224)
	goto i
j:
	if y != 0 {
		goto q
	}
	k = d
	r = x
	f = q
r:
	switch int32(uint32(r)>>8)&127 - 76 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		l = k
		B = r
	}
u:
	if B&32512 != 11008 {
		g = l
		c = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if C != 0 {
		goto v
	}
	D = l
w:
	E = D + 24
x:
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	if e == 0 {
		g = e
		c = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af&32512 != 11520 {
		g = e
		c = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if ag != 0 {
		g = e
		c = f
		goto a
	}
	n = e + 4
	s = f
	goto k
q:
	z = *(*int32)(unsafe.Add(a, uint32(d+28)))
	j = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if j == 0 {
		g = j
		c = z
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	k = j
	r = ac
	f = z
	goto r
s:
	A = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	l = A
	B = ad
	goto u
t:
	E = k + 28
	goto x
v:
	ae = *(*int32)(unsafe.Add(a, uint32(C+28)))
	D = ae
	goto w
l:
	m.StepsLeft = b - 1
	Fn4572(m, i, n, 16789045)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		H = n
		I = s
		J = 0
		goto c
	}
	goto m
n:
	if c == 0 {
		goto b
	}
	t = c + 4
	goto o
p:
	m.StepsLeft = b - 1
	Fn4572(m, i, t, 16789009)
	a = m.M
	b = m.StepsLeft
	G = 1
	al = m.G1
	if al == G {
		H = t
		I = c
		J = G
		goto c
	}
	goto b
	goto b
}
func Fn4691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, j, I, J, c, f, d, u, K, k, v, L, w, x, N, g int32
	var y, O, z, l, n, P, o, Q, A, B, p, C, D, q, h, R int32
	var E, F, S, G, r, T, H, U, s, t, V, e int32
	i = *(*int32)(unsafe.Add(b, uint32(l0+128)))
	j = *(*int32)(unsafe.Add(b, uint32(i+4)))
	if 2 <= uint32(j) {
		goto g
	}
	A = j
h:
	B = 0
	if A != 1 {
		e = B
		goto a
	}
	if uint32(l1) < 3904 {
		goto c
	}
	if l1&14 != 0 {
		goto c
	}
	if 4294967285 < uint32(int32(uint32(l1)>>4)-253) {
		e = B
		goto a
	}
c:
	p = 0
	C = *(*int32)(unsafe.Add(b, uint32(l0+236)))
	if C == p {
		s = p
		goto d
	}
	D = C
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 4
	h = *(*int32)(unsafe.Add(b, uint32(D+q)))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(h+84))))
	E = R & 31
	if base.B2i32(uint32(q) <= uint32(E-q))&base.B2i32(E != 2) != 0 {
		s = p
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(h+8)))
	if F == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(h+24)))
	G = F
	r = S
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(r)))
	if l1 != T {
		goto k
	}
	s = 1
d:
	m.StepsLeft = a
	return s
a:
	m.StepsLeft = a
	return e
l:
	t = 1
	if l2 == 0 {
		e = t
		goto a
	}
	if c == 0 {
		e = t
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = V + g
	e = t
	goto a
g:
	I = *(*int32)(unsafe.Add(b, uint32(i+8)))
	J = *(*int32)(unsafe.Add(b, uint32(i)))
	c = I
	f = j
	d = J
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < 2 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if u <= 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)))
	k = K
	v = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(k)))
	if l1 == L {
		goto o
	}
	w = v - 1
	if w != 0 {
		k = k + 4
		v = w
		goto n
	}
e:
	x = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if 0 < x {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(b, uint32(f+12)))
	n = 0
	if l2 == n {
		o = n
		goto f
	}
	if c == 0 {
		o = n
		goto f
	}
	P = *(*int32)(unsafe.Add(b, uint32(c+12)))
	o = P
f:
	Q = *(*int32)(unsafe.Add(b, uint32(d+12)))
	if 1 < uint32(l) {
		c = o
		f = l
		d = Q
		goto m
	}
	A = l
	goto h
o:
	m.StepsLeft = a
	return 1
p:
	N = *(*int32)(unsafe.Add(b, uint32(f)))
	g = 0
	y = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(g+N)))
	if O == l1 {
		goto l
	}
	z = y - 1
	if z != 0 {
		g = g + 4
		y = z
		goto r
	}
	goto q
b:
	U = *(*int32)(unsafe.Add(b, uint32(h+104)))
	D = U
	goto i
k:
	H = G - 1
	if H != 0 {
		G = H
		r = r + 4
		goto j
	}
	goto b
	goto b
}
func Fn4717(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d int32
	a = l0 + 240
	c = int32(*(*uint16)(unsafe.Add(b, uint32(a))))
	d = c&65279 | l1<<8&256
	*(*uint16)(unsafe.Add(b, uint32(a))) = uint16(d)
	return
}
func Fn4824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a5, a6, a7, a8, a9, k, ba, bb, bc, bd, be, e, s, av, P int32
	var t, bf, bg, bh, bi, bj, bk, bl, u, bm, bn, aw, h, bo, ax, ay int32
	var bp, bq, br, bs, bt, az, bu, bv, c, aA, bw, bx, by, bz, bA, bB int32
	var bC, l, bD, v, bE, aB, aC, bF, bG, Q, aD, bH, R, S, w, T int32
	var bI, aE, aF, bJ, bK, x, bL, aG, bM, bN, aH, bO, y, bP, bQ, z int32
	var bR, bS, bT, A, bU, bV, bW, B, bX, C, D, E, bY, bZ, b0, b1 int32
	var b2, b3, aI, b4, b5, b6, aJ, b7, U, b8, n, F, b9, aK, V, ca int32
	var cb, cc, cd, ce, G, cf, cg, ch, ci, f, H, I, W, cj, ck, cl int32
	var cm, cn, co, cp, X, cq, aL, cr, cs, d, ct, Y, cu, cv, aM, cw int32
	var cx, aN, cy, aO, aP, aQ, cz, cA, cB, cC, cD, cE, J, cF, cG, cH int32
	var Z, aR, cI, aa, cJ, cK, cL, ab, cM, cN, ac, ad, ae, cO, K, cP int32
	var cQ, cR, cS, cT, i, cU, cV, cW, cX, cY, cZ, af, L, ag, o, ah int32
	var aS, c0, c1, c2, c3, c4, c5, c6, ai, c7, c8, g, aj, N, ak, p int32
	var c9, aT, al, da, aU, aV, db, dc, am, dd, aW, an, ao, de, df, aX int32
	var dg, aY, dh, aZ, a0, a1, a2, di, dj, dk, dl, dm, dn, j, do, dp int32
	var dq, a3, dr, O, ds, a4, dt, du, ap, dv, dw, aq, ar, as, at, au int32
	var dx, dy, dz, dA, dB, dC, q, dD, dE, dF int32
	r = 0
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	e = l0
	s = l1
	av = r
	P = r
	t = r
l:
	bf = m.G1
	if bf == 2 {
		goto m
	}
	u = r
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	h = av
p:
	bo = m.G1
	ax = 0
	if base.B2i32(bo == ax)|base.B2i32(u == ax) != 0 {
		goto q
	}
	U = s
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	n = U
	F = P
t:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
	aa = F
v:
	cJ = m.G1
	if cJ == 0 {
		goto w
	}
	ac = e
	ad = n
	ae = t
x:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(u == 2) != 0 {
		goto y
	}
	O = ad
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = ba
	s = be
	av = bb
	P = bc
	t = bd
	goto l
b:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = au
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = at
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	m.StepsLeft = b
	return 0
m:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	u = bl
	goto n
o:
	bn = m.G0
	aw = bn - 16
	m.G0 = aw
	h = aw
	goto p
q:
	ay = 0
	bp = m.G1
	if bp == 2 {
		goto B
	}
	c = s
	aA = ay
C:
	bw = m.G1
	if bw == 2 {
		goto D
	}
	l = ay
E:
	bD = m.G1
	if bD != 0 {
		goto F
	}
	v = base.B2i32(c == 0)
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	T = v
I:
	bI = m.G1
	aE = 0
	if base.B2i32(bI == aE)|base.B2i32(l == aE) != 0 {
		goto J
	}
	x = T
K:
	bL = m.G1
	if x != 0 {
		goto L
	}
	aG = 1
M:
	if aG == 0 {
		B = c
		goto c
	}
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
	y = c
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	z = x
Q:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 2) != 0 {
		goto R
	}
	A = y
S:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(l == 3) != 0 {
		goto T
	}
U:
	bW = m.G1
	if bW == 0 {
		goto V
	}
	B = A
c:
	bX = m.G1
	if bX == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b7 = m.G1
	if b7 == 1 {
		aq = e
		ar = s
		as = P
		at = t
		au = 0
		goto b
	}
	U = aJ
	goto r
B:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(az)))
	bv = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c = bu
	aA = bv
	goto C
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = E
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = C
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = D
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aJ = 0
	goto g
D:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	l = bC
	goto E
F:
	v = aA
	goto G
H:
	if v != 0 {
		w = v
		goto d
	}
	aB = c & 3
	if aB != 0 {
		w = aB
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = base.B2i32(aC&31 != 12)
	if aC&31 != 12 {
		w = bF
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = bG & -2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 17997472 {
		B = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aD != 0 {
		Q = aD
		goto X
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = bH & -2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 17997600 {
		B = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if S != 0 {
		R = S
		goto Y
	}
	w = S
d:
	T = w
	goto I
J:
	aF = 1
	m.StepsLeft = b - 1
	bJ = Fn7084(m, c, 3569, aF)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aF {
		C = c
		D = T
		E = 0
		goto a
	}
	x = bJ
	goto K
L:
	aG = bL
	goto M
N:
	m.StepsLeft = b - 1
	bN = Fn5890(m, 16877742, 27)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bO = m.G1
	if bO == aH {
		C = c
		D = x
		E = aH
		goto a
	}
	y = bN
	goto O
P:
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	z = bQ
	goto Q
R:
	m.StepsLeft = b - 1
	bS = Fn2349(m, z, y)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		C = y
		D = z
		E = 2
		goto a
	}
	A = bS
	goto S
T:
	m.StepsLeft = b - 1
	Fn2474(m, A)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		C = A
		D = z
		E = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aJ = B
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	n = e + 20
	F = h + 8
	goto t
u:
	aK = 2
	V = 0
	ca = m.G1
	if ca == aK {
		goto Z
	}
	f = aK
	H = F
	I = V
	W = V
aa:
	cj = m.G1
	if cj == 2 {
		goto ab
	}
	X = V
ac:
	cq = m.G1
	aL = 0
	if base.B2i32(cq == aL)|base.B2i32(X == aL) != 0 {
		goto ad
	}
	d = I
ae:
	ct = m.G1
	if ct != 0 {
		goto af
	}
	Y = base.B2i32(f <= 0)
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
ai:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(X == 1) != 0 {
		goto aj
	}
ak:
	cx = m.G1
	if cx == 0 {
		goto al
	}
e:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = 1
	cI = m.G1
	if cI == aR {
		aq = e
		ar = n
		as = F
		at = t
		au = aR
		goto b
	}
	aa = Z
	goto v
Z:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	cg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = ci
	H = cg
	I = cf
	W = ch
	goto aa
h:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aQ
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aP
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	Z = 0
	goto f
ab:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	X = cp
	goto ac
ad:
	m.StepsLeft = b - 1
	cr = Fn1414(m, I, f)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aO = I
		aP = W
		aQ = 0
		goto h
	}
	d = cr
	goto ae
af:
	Y = W
	goto ag
ah:
	if Y != 0 {
		goto e
	}
	if H == 0 {
		goto e
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1418(m, d, 0, f, H, d)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cw = m.G1
	if cw == aM {
		aO = d
		aP = Y
		aQ = aM
		goto h
	}
	goto ak
al:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN&-4161537 | f<<15
	Z = d
	goto f
am:
	Z = d
	goto f
w:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if cK&1 == 0 {
		goto an
	}
	ab = n
ao:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	cN = *(*int32)(unsafe.Add(a, _consts[62]))
	ac = cN
	ad = ab
	ae = cM
	goto x
an:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = cL
	goto ao
y:
	K = 0
	cP = m.G1
	if cP == 2 {
		goto ap
	}
	af = ac
	L = 3185
	ag = K
	o = 2922
	ah = aa
	aS = K
aq:
	c0 = m.G1
	if c0 == 2 {
		goto ar
	}
	ai = K
as:
	c7 = m.G1
	if c7 == 0 {
		goto at
	}
	N = af
	ak = ag
	p = aS
au:
	c9 = m.G1
	if N != 0 {
		goto av
	}
	aT = 1
aw:
	al = 0
	da = m.G1
	if base.B2i32(da == al)|base.B2i32(ai == al) != 0 {
		goto ax
	}
	aU = al
ay:
	if aU != 0 {
		goto az
	}
	am = ak
aA:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
	an = N
	ao = L
aC:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(ai == 1) != 0 {
		goto aD
	}
	aY = o
aE:
	dh = m.G1
	if dh == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dr = m.G1
	if dr == 1 {
		aq = ac
		ar = ad
		as = aa
		at = ae
		au = 2
		goto b
	}
	O = a3
	goto z
ap:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	af = cU
	L = cV
	ag = cW
	o = cX
	ah = cY
	aS = cZ
	goto aq
j:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a2
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = p
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	a3 = 0
	goto i
ar:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ai = c6
	goto as
at:
	c8 = m.G0
	g = c8 - 32
	m.G0 = g
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	N = base.B2i32(o == aj)
	ak = aj
	p = g
	goto au
av:
	aT = c9
	goto aw
ax:
	aU = aT
	goto ay
az:
	aV = 0
	m.StepsLeft = b - 1
	db = Fn4766(m, o, ah, aV, -1)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aZ = N
		a0 = L
		a1 = ak
		a2 = aV
		goto j
	}
	am = db
	goto aA
aB:
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = aW
	an = p + 8
	ao = aW
	goto aC
aD:
	m.StepsLeft = b - 1
	df = Fn7136(m, 4055, an, am, ao)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dg = m.G1
	if dg == aX {
		aZ = an
		a0 = ao
		a1 = am
		a2 = aX
		goto j
	}
	aY = df
	goto aE
aF:
	m.G0 = p + 32
	a3 = aY
	goto i
A:
	a4 = O + 20
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if dt&1 == 0 {
		goto aG
	}
	ap = a4
aH:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	dw = dv&65023 | ae&512
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(dw)
	m.G0 = h + 16
	m.StepsLeft = b
	return O
aG:
	du = *(*int32)(unsafe.Add(a, uint32(a4)))
	ap = du
	goto aH
}
func Fn5009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, aW, aX, aY, aZ, a0, I, a1, a2, a3, i, j, ad, a4, a5, a6 int32
	var a7, a8, a9, ba, u, bb, ae, k, bc, v, J, bd, af, w, be, bf int32
	var bg, bh, bi, x, bj, bk, bl, bm, K, ag, ah, ai, bn, bo, bp, bq int32
	var br, bs, bt, L, bu, bv, N, bw, y, z, O, A, bx, aj, by, bz int32
	var B, bA, bB, ak, al, bC, bD, am, bE, an, ao, bF, ap, aq, bG, bH int32
	var bI, bJ, bK, bL, C, bM, bN, bO, ar, bP, c, bQ, as, bR, bS, f int32
	var at, g, bT, au, o, av, aw, p, bU, ax, q, ay, az, r, bV, P int32
	var s, aA, aB, t, bW, aC, aD, d, e, h, bX, D, Q, bY, aE, aF int32
	var aG, aH, R, S, E, l, n, F, aI, bZ, aJ, aK, aL, G, b0, b1 int32
	var T, b2, aM, aN, aO, aP, b3, U, b4, aQ, b5, aR, V, b6, b7, aS int32
	var b8, W, b9, aT, aU, ca, cb, cc, aV, H, cd, X, Y, Z, aa, ce int32
	var cf, cg, ch, ci, cj, ab, ck, cl, cm int32
	ac = 0
	aW = m.G1
	if aW == 2 {
		goto m
	}
	i = l0
	j = l1
	ad = ac
n:
	a4 = m.G1
	if a4 == 2 {
		goto o
	}
	u = ac
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	v = i
	J = ad
r:
	bd = m.G1
	af = 0
	if base.B2i32(bd == af)|base.B2i32(u == af) != 0 {
		goto s
	}
	c = v
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	G = J
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	V = j
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	W = V
z:
	b9 = m.G1
	if W != 0 {
		goto A
	}
	aT = 1
B:
	if aT == 0 {
		H = c
		goto d
	}
	aU = W
C:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(u == 2) != 0 {
		goto D
	}
	aV = c
E:
	H = aV
d:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 12
	a0 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = a1
	j = a3
	ad = a2
	goto n
e:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aa
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Z
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	m.StepsLeft = b
	return 0
o:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	u = ba
	goto p
q:
	if i == 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	k = i + 4
c:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	v = bc
	J = k
	goto r
f:
	switch i {
	case 0:
		k = 18652948
		goto c
	default:
	case 2:
		goto G
	case 6:
		goto H
	}
	if i&1 != 0 {
		goto I
	}
	ae = 18654428
J:
	k = ae
	goto c
H:
	k = 18652944
	goto c
G:
	k = 18652940
	goto c
I:
	ae = 18652876
	goto J
s:
	w = 0
	be = m.G1
	if be == 2 {
		goto K
	}
	K = v
	ag = w
	ah = w
	ai = w
L:
	bn = m.G1
	if bn == 2 {
		goto M
	}
	L = w
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	y = K
	z = ag
	O = ah
	A = ai
P:
	bx = m.G1
	aj = 0
	if base.B2i32(bx == aj)|base.B2i32(L == aj) != 0 {
		goto Q
	}
	B = y
R:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto S
	}
	ak = base.B2i32(B == 2)
T:
	if ak != 0 {
		goto U
	}
	al = 1
V:
	if al != 0 {
		goto W
	}
	ao = z
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bP = m.G1
	if bP == 1 {
		X = v
		Y = j
		Z = J
		aa = 0
		goto e
	}
	c = ar
	goto t
K:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	K = bj
	ag = bm
	ah = bk
	ai = bl
	goto L
h:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aq
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ap
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	ar = 0
	goto g
M:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	L = bt
	goto N
O:
	bv = m.G0
	N = bv - 16
	m.G0 = N
	m.StepsLeft = b - 1
	bw = Fn4409(m, K)
	a = m.M
	b = m.StepsLeft
	y = bw
	z = 2
	O = N
	A = N + 15
	goto P
Q:
	m.StepsLeft = b - 1
	by = Fn6783(m, y, A, 3956)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		ap = y
		aq = 0
		goto h
	}
	B = by
	goto R
S:
	ak = A
	goto T
U:
	al = bA
	goto V
W:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(L == 1) != 0 {
		goto Z
	}
	an = z
aa:
	ao = an
	goto X
Z:
	m.StepsLeft = b - 1
	bD = Fn5914(m, B)
	a = m.M
	b = m.StepsLeft
	am = 1
	bE = m.G1
	if bE == am {
		ap = B
		aq = am
		goto h
	}
	an = bD
	goto aa
Y:
	m.G0 = O + 16
	ar = ao
	goto g
u:
	as = c + 16
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bR&32 != 0 {
		goto ab
	}
	f = as
ac:
	at = 0
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f&3 == at {
		goto i
	}
	if g == 0 {
		goto i
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bT == 0 {
		goto ad
	}
	au = 1
	o = g - au
	av = 0
	aw = base.B2i32(o != av)
	p = f + au
	if p&3 == av {
		d = p
		e = o
		h = aw
		goto a
	}
	if o == 0 {
		d = p
		e = o
		h = aw
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bU == 0 {
		l = p
		n = o
		goto b
	}
	ax = 2
	q = g - ax
	ay = 0
	az = base.B2i32(q != ay)
	r = f + ax
	if r&3 == ay {
		d = r
		e = q
		h = az
		goto a
	}
	if q == 0 {
		d = r
		e = q
		h = az
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bV == 0 {
		l = r
		n = q
		goto b
	}
	P = 3
	s = g - P
	aA = 0
	aB = base.B2i32(s != aA)
	t = f + P
	if t&P == aA {
		d = t
		e = s
		h = aB
		goto a
	}
	if s == 0 {
		d = t
		e = s
		h = aB
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bW == 0 {
		l = t
		n = s
		goto b
	}
	aC = 4
	aD = g - aC
	d = f + aC
	e = aD
	h = base.B2i32(aD != 0)
a:
	if h == 0 {
		goto j
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bX == 0 {
		S = d
		E = e
		goto k
	}
	if uint32(e) < 4 {
		S = d
		E = e
		goto k
	}
	D = d
	Q = e
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	aE = bY ^ 0
	aF = -2139062144
	if (16843008-aE|aE)&aF != aF {
		l = D
		n = Q
		goto b
	}
	aG = 4
	aH = D + aG
	R = Q - aG
	if 3 < uint32(R) {
		D = aH
		Q = R
		goto ae
	}
	S = aH
	E = R
k:
	if E == 0 {
		goto j
	}
	l = S
	n = E
b:
	F = l
	aI = n
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 0 == bZ {
		goto ag
	}
	aJ = 1
	aK = aI - aJ
	if aK != 0 {
		F = F + aJ
		aI = aK
		goto af
	}
j:
	aL = 0
ah:
	G = aL
	goto v
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	f = bS
	goto ac
i:
	d = f
	e = g
	h = base.B2i32(g != at)
	goto a
ad:
	l = f
	n = g
	goto b
ag:
	aL = F
	goto ah
w:
	if G != 0 {
		aU = j
		goto C
	}
	b1 = m.G0
	T = b1 - 16
	m.G0 = T
	b2 = *(*int32)(unsafe.Add(a, _consts[45]))
	aM = *(*int32)(unsafe.Add(a, _consts[29]))
	if aM != 0 {
		U = aM
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aN
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if aP == aO {
		U = aO
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	U = b3
l:
	b4 = *(*int32)(unsafe.Add(a, uint32(b2+44)))
	m.G0 = T + 16
	if base.B2i32(b4 == U) == 0 {
		goto ai
	}
	aR = j
aj:
	V = aR
	goto x
ai:
	if j == 0 {
		H = c
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+17))))
	b5 = base.B2i32(aQ != 1)
	if aQ != 1 {
		H = c
		goto d
	}
	aR = b5
	goto aj
y:
	m.StepsLeft = b - 1
	b7 = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b8 = m.G1
	if b8 == aS {
		X = c
		Y = V
		Z = G
		aa = aS
		goto e
	}
	W = b7
	goto z
A:
	aT = b9
	goto B
D:
	m.StepsLeft = b - 1
	cb = Fn6013(m, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		X = c
		Y = aU
		Z = G
		aa = 2
		goto e
	}
	aV = cb
	goto E
F:
	m.StepsLeft = b
	return H
}
func Fn5028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, G, H, I, J, K, e, L, N, O, P, Q, f, d, h, s int32
	var k, R, S, T, U, V, W, X, l, Y, Z, t, b, aa, u, ab int32
	var v, n, ac, ad, o, w, ae, i, af, p, x, ag, ah, q, ai, aj int32
	var y, ak, r, al, z, A, B, C, am, D, E, F, an, ao, ap, aq int32
	var ar, as, g, at, au, av int32
	var aw int64
	j = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	f = l0
	d = l1
	h = l2
	s = j
	k = j
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	l = j
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	b = s
i:
	aa = m.G1
	if d != 0 {
		goto j
	}
	u = 1
k:
	if u != 0 {
		goto l
	}
	i = f
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	q = k
o:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	r = i
q:
	al = m.G1
	if al != 0 {
		goto r
	}
	if r == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aw
b:
	if h == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
a:
	B = base.B2i32(r == 0)
s:
	C = B
t:
	am = m.G1
	if am == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	f = L
	d = Q
	h = N
	s = O
	k = P
	goto e
c:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = F
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
	m.StepsLeft = c
	return 0
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	l = X
	goto g
h:
	Z = m.G0
	t = Z - 32
	m.G0 = t
	b = t
	goto i
j:
	u = aa
	goto k
l:
	ab = m.G1
	v = 0
	if base.B2i32(ab == v)|base.B2i32(l == v) != 0 {
		goto v
	}
	o = f
w:
	w = 0
	ae = m.G1
	if ae == w {
		C = base.B2i32(o == w)
		goto t
	}
	i = o
	goto m
v:
	n = 0
	m.StepsLeft = c - 1
	ac = Fn5014(m, f, 3028, n, n)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		D = f
		E = k
		F = n
		goto c
	}
	o = ac
	goto w
n:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(p)
	x = 12
	ag = *(*int32)(unsafe.Add(a, uint32(d+x)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(ah)
	q = b + x
	goto o
p:
	m.StepsLeft = c - 1
	aj = Fn5014(m, i, 3028, q, 0)
	a = m.M
	c = m.StepsLeft
	y = 1
	ak = m.G1
	if ak == y {
		D = i
		E = q
		F = y
		goto c
	}
	r = aj
	goto q
r:
	B = d
	goto s
u:
	m.G0 = b + 32
	m.StepsLeft = c
	return C
}
func Fn5061(m *base.Module, l0 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn8210(m, e)
	a = m.M
	b = m.StepsLeft
	n = F
	o = 1
	goto b
r:
	m.StepsLeft = b - 1
	Fn8210(m, D)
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
	Fn5123(m, i, s, p, q)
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
func Fn5095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, T, U, V, W, X, e, Y, Z, aa, ab, ac, A, p, c, B int32
	var f, ad, ae, af, ag, ah, ai, aj, q, ak, al, r, d, s, am, an int32
	var t, i, C, j, ao, D, g, k, ap, E, u, aq, F, v, w, l int32
	var x, ar, G, as, at, y, H, z, au, I, av, J, n, aw, ax, K int32
	var ay, L, az, N, O, P, Q, R, S, aA, aB, aC, aD, aE, aF, h int32
	var aG, aH, aI int32
	o = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	A = l0
	p = l1
	c = l2
	B = o
	f = o
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	q = o
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	d = A
	s = B
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	w = p
	l = s
	x = f
l:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(q == G) != 0 {
		goto m
	}
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	y = w
	H = l
	z = x
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	n = c
r:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	L = n
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	A = Y
	p = Z
	c = aa
	B = ab
	f = ac
	goto f
c:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = S
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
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
	q = aj
	goto h
i:
	al = m.G0
	r = al - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	d = r
	s = base.B2i32(c == 0)
	goto j
k:
	if s != 0 {
		j = f
		goto b
	}
	if c&3 != 0 {
		j = f
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		j = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	i = t & -2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 17998848 {
		y = p
		H = i
		z = t
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(i+52)))
	if C != 0 {
		i = C
		goto v
	}
	j = t
b:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	g = c + 4
a:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto w
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ap&8220 != 0 {
		goto x
	}
	F = k
y:
	v = F
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	w = v
	l = ao
	x = j
	goto l
d:
	switch c {
	case 0:
		g = 18652948
		goto a
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	if c&1 != 0 {
		goto C
	}
	D = 18654428
D:
	g = D
	goto a
B:
	g = 18652944
	goto a
A:
	g = 18652940
	goto a
C:
	D = 18652876
	goto D
w:
	v = 0
	goto z
x:
	E = k
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(E+20)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aq&8220 != 0 {
		E = u
		goto E
	}
	F = u
	goto y
m:
	m.StepsLeft = b - 1
	Fn2345(m, l, 16930315, d)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		O = w
		P = c
		Q = l
		R = x
		S = 0
		goto c
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if z&1 != 0 {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	J = av
G:
	n = J
	goto r
F:
	J = I
	goto G
s:
	m.StepsLeft = b - 1
	ax = Fn5091(m, y, n)
	a = m.M
	b = m.StepsLeft
	K = 1
	ay = m.G1
	if ay == K {
		O = y
		P = n
		Q = H
		R = z
		S = K
		goto c
	}
	L = ax
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	if L != 0 {
		goto H
	}
	N = 0
I:
	m.StepsLeft = b
	return N
H:
	N = 6
	goto I
}
func Fn5196(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aV, aW, aX, aY, aZ, u, a0, a1, a2, a3, c, ah, A, B, a4 int32
	var a5, a6, a7, a8, a9, ba, i, bb, bc, bd, ai, be, v, bf, aj, C int32
	var bg, bh, bi, bj, bk, D, bl, bm, bn, d, ak, E, bo, bp, bq, br int32
	var bs, bt, bu, F, bv, bw, al, am, bx, G, H, by, an, I, bz, bA int32
	var g, bB, J, bC, bD, bE, bF, ao, bG, ap, aq, bH, ar, as, at, bI int32
	var bJ, bK, bL, bM, bN, K, bO, bP, bQ, L, bR, l, bS, bT, bU, au int32
	var bV, w, j, bW, N, bX, bY, bZ, b0, b1, O, b2, b3, b4, e, av int32
	var P, b5, b6, b7, b8, b9, ca, cb, Q, cc, cd, aw, ax, ce, R, S int32
	var cf, ay, T, cg, ch, h, ci, U, cj, ck, cl, cm, az, cn, aA, aB int32
	var co, aC, aD, aE, cp, cq, cr, cs, ct, cu, V, cv, cw, cx, W, aF int32
	var cy, n, cz, aG, cA, cB, cC, cD, cE, aH, cF, cG, o, aI, cH, cI int32
	var cJ, cK, cL, cM, cN, aJ, cO, cP, X, cQ, aK, cR, cS, aL, cT, cU int32
	var cV, cW, cX, cY, cZ, aM, c0, c1, c2, aN, c3, k, c4, c5, aO, Y int32
	var x, c6, c7, c8, c9, Z, da, db, dc, dd, de, aa, df, dg, dh, ab int32
	var f, aP, di, dj, dk, dl, dm, dn, do, ac, dp, dq, ad, aQ, y, dr int32
	var ds, dt, aR, du, dv, ae, dw, af, dx, dy, aS, dz, dA, aT, aU, dB int32
	var dC, dD, dE, dF, dG, ag, dH, dI, dJ, dK, dL, p, q, r, s, dM int32
	var dN, dO, dP, dQ, dR, z, dS, dT, dU int32
	_, _ = c7, dy
	t = 0
	aV = m.G1
	if aV == 2 {
		goto o
	}
	c = l0
	ah = t
	A = t
	B = t
p:
	a4 = m.G1
	if a4 == 2 {
		goto q
	}
	i = t
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	v = ah
t:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(i == aj) != 0 {
		goto u
	}
	l = v
v:
	bS = m.G1
	if bS == 0 {
		goto w
	}
	w = A
	j = B
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	n = w
z:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	k = l
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	x = j
D:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	dL = m.G1
	if dL == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = a0
	ah = a3
	A = a1
	B = a2
	goto p
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = s
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = r
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	m.StepsLeft = b
	return 0
q:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = ba
	goto r
s:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if bc&4064 != 0 {
		goto J
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ai = bd
K:
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = be
	goto t
J:
	ai = c + 16
	goto K
u:
	C = 0
	bg = m.G1
	if bg == 2 {
		goto L
	}
	d = v
	ak = C
	E = C
M:
	bo = m.G1
	if bo == 2 {
		goto N
	}
	F = C
O:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	H = ak
Q:
	by = m.G1
	an = 0
	if base.B2i32(by == an)|base.B2i32(F == an) != 0 {
		goto R
	}
	g = H
S:
	bB = m.G1
	if bB != 0 {
		goto T
	}
	J = base.B2i32(g == 0)
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
W:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(F == 1) != 0 {
		goto X
	}
	ap = g
Y:
	aq = ap
Z:
	bH = m.G1
	if bH == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bR = m.G1
	if bR == 1 {
		p = v
		q = A
		r = B
		s = 0
		goto a
	}
	l = L
	goto v
L:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	bm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = bl
	ak = bn
	E = bm
	goto M
f:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = at
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = as
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	L = 0
	goto b
N:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	F = bu
	goto O
P:
	bw = base.B2i32(d == 0)
	if d == 0 {
		G = bw
		goto c
	}
	al = d & 3
	if al != 0 {
		G = al
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = base.B2i32(am&31 != 5)
	if am&31 != 5 {
		G = bx
		goto c
	}
	L = d
	goto b
c:
	H = G
	goto Q
R:
	I = 0
	m.StepsLeft = b - 1
	bz = Fn6978(m, d, 3473, I, I)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ar = H
		as = E
		at = I
		goto f
	}
	g = bz
	goto S
T:
	J = E
	goto U
V:
	if J != 0 {
		goto g
	}
	if g&3 != 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bD&31 == 5 {
		aq = g
		goto Z
	}
g:
	goto W
X:
	m.StepsLeft = b - 1
	bF = Fn4425(m, d)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bG = m.G1
	if bG == ao {
		ar = g
		as = J
		at = ao
		goto f
	}
	ap = bF
	goto Y
aa:
	L = aq
	goto b
w:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if bT&4064 != 0 {
		goto ab
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	au = bU
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(au+4)))
	w = bV
	j = 2
	goto x
ab:
	au = c + 16
	goto ac
y:
	N = 0
	bX = m.G1
	if bX == 2 {
		goto ad
	}
	e = w
	av = N
	P = N
ae:
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	Q = N
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
	S = av
ai:
	cf = m.G1
	ay = 0
	if base.B2i32(cf == ay)|base.B2i32(Q == ay) != 0 {
		goto aj
	}
	h = S
ak:
	ci = m.G1
	if ci != 0 {
		goto al
	}
	U = base.B2i32(h == 0)
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
ao:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(Q == 1) != 0 {
		goto ap
	}
	aA = h
aq:
	aB = aA
ar:
	co = m.G1
	if co == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	cy = m.G1
	if cy == aF {
		p = l
		q = w
		r = j
		s = aF
		goto a
	}
	n = W
	goto z
ad:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(O)))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e = b2
	av = b4
	P = b3
	goto ae
h:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aE
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(V))) = e
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aD
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	W = 0
	goto d
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	Q = cb
	goto ag
ah:
	cd = base.B2i32(e == 0)
	if e == 0 {
		R = cd
		goto e
	}
	aw = e & 3
	if aw != 0 {
		R = aw
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ce = base.B2i32(ax&31 != 5)
	if ax&31 != 5 {
		R = ce
		goto e
	}
	W = e
	goto d
e:
	S = R
	goto ai
aj:
	T = 0
	m.StepsLeft = b - 1
	cg = Fn6978(m, e, 3473, T, T)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aC = S
		aD = P
		aE = T
		goto h
	}
	h = cg
	goto ak
al:
	U = P
	goto am
an:
	if U != 0 {
		goto i
	}
	if h&3 != 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if ck&31 == 5 {
		aB = h
		goto ar
	}
i:
	goto ao
ap:
	m.StepsLeft = b - 1
	cm = Fn4425(m, e)
	a = m.M
	b = m.StepsLeft
	az = 1
	cn = m.G1
	if cn == az {
		aC = h
		aD = U
		aE = az
		goto h
	}
	aA = cm
	goto aq
as:
	W = aB
	goto d
A:
	aG = 0
	cA = m.G1
	if cA == 2 {
		goto at
	}
	o = l
	aI = aG
au:
	cH = m.G1
	if cH == 2 {
		goto av
	}
	aJ = aG
aw:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
	X = aI
ay:
	cQ = m.G1
	aK = 0
	if base.B2i32(cQ == aK)|base.B2i32(aJ == aK) != 0 {
		goto az
	}
	aL = o
aA:
	cT = m.G1
	if cT == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c3 = m.G1
	if c3 == 1 {
		p = l
		q = n
		r = j
		s = 2
		goto a
	}
	k = aN
	goto B
at:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aH)))
	cG = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	o = cF
	aI = cG
	goto au
aC:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = o
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = X
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	aN = 0
	goto j
av:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aJ = cN
	goto aw
ax:
	m.StepsLeft = b - 1
	cP = Fn4410(m, o)
	a = m.M
	b = m.StepsLeft
	X = cP
	goto ay
az:
	m.StepsLeft = b - 1
	cR = Fn5911(m, X, o)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aC
	}
	aL = cR
	goto aA
aB:
	aN = aL
	goto j
C:
	if c == 0 {
		Y = j
		goto k
	}
	if c&3 != 0 {
		Y = j
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= c5 {
		goto aD
	}
	aO = 3
aE:
	Y = aO
k:
	x = Y
	goto D
aD:
	aO = 2
	goto aE
E:
	m.StepsLeft = b - 1
	c7 = Fn5919(m, k, 16927971, x)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		p = k
		q = n
		r = x
		s = 3
		goto a
	}
	goto F
G:
	Z = 0
	da = m.G1
	if da == 2 {
		goto aF
	}
	ab = k
	f = n
	aP = Z
aG:
	di = m.G1
	if di == 2 {
		goto aH
	}
	ac = Z
aI:
	dp = m.G1
	if dp == 0 {
		goto aJ
	}
	aQ = Z
	y = aP
aK:
	dr = m.G1
	if dr == 0 {
		goto aL
	}
aM:
	dt = m.G1
	aR = 0
	if base.B2i32(dt == aR)|base.B2i32(ac == aR) != 0 {
		goto aN
	}
	ae = f
aO:
	dw = m.G1
	if dw == 0 {
		goto aP
	}
aQ:
	af = ae
aR:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ac == 1) != 0 {
		goto aS
	}
aT:
	dA = m.G1
	if dA == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dK = m.G1
	if dK == 1 {
		p = k
		q = n
		r = x
		s = 4
		goto a
	}
	goto H
aF:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = df
	f = dg
	aP = dh
	goto aG
m:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aU
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ab
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = y
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	goto l
aH:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ac = do
	goto aI
aJ:
	dq = m.G0
	ad = dq - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = f
	aQ = base.B2i32(f == 0)
	y = ad
	goto aK
aL:
	if aQ != 0 {
		goto n
	}
	if f&3 != 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if ds&31 == 5 {
		af = f
		goto aR
	}
n:
	goto aM
aN:
	m.StepsLeft = b - 1
	du = Fn4447(m, f, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		aT = f
		aU = 0
		goto m
	}
	ae = du
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ae
	goto aQ
aS:
	m.StepsLeft = b - 1
	dy = Fn5987(m, ab, af)
	a = m.M
	b = m.StepsLeft
	aS = 1
	dz = m.G1
	if dz == aS {
		aT = af
		aU = aS
		goto m
	}
	goto aT
aU:
	m.G0 = y + 16
	goto l
I:
	m.StepsLeft = b
	return k
}
func Fn5245(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bu, bv, bw, bx, by, ac, bz, bA, bB, B, ax, ay, bC, bD, bE int32
	var bF, bG, bH, bI, i, bJ, bK, az, g, ad, h, bL, aA, bM, ae, bN int32
	var aB, aC, bO, bP, bQ, bR, bS, aD, bT, bU, s, aE, bV, bW, bX, bY int32
	var bZ, b0, b1, af, b2, C, b3, aF, aG, aH, aI, aJ, ag, D, b4, aK int32
	var b5, b6, ah, b7, E, aL, b8, b9, aM, ca, aN, cb, aO, aP, aQ, cc int32
	var cd, ce, cf, cg, ch, aR, ci, cj, ck, F, cl, aS, t, f, cm, cn int32
	var aT, co, G, cp, ai, cq, cr, cs, ct, cu, H, cv, cw, cx, cy, k int32
	var j, aU, aV, cz, cA, cB, cC, cD, cE, cF, u, cG, cH, aW, c, I int32
	var cI, aX, cJ, aY, cK, cL, aj, cM, d, cN, v, cO, cP, cQ, cR, aZ int32
	var cS, ak, cT, w, cU, J, K, cV, cW, cX, cY, cZ, L, c0, a0, c1 int32
	var c2, a1, al, c3, N, O, P, Q, c4, c5, c6, c7, c8, c9, R, da int32
	var db, dc, a2, dd, x, de, df, dg, S, dh, a3, di, dj, dk, dl, dm int32
	var am, dn, do, dp, l, y, a4, dq, dr, ds, dt, du, dv, dw, T, dx int32
	var a5, dy, U, a6, dz, a7, dA, dB, an, dC, e, dD, V, dE, dF, dG int32
	var dH, a8, dI, ao, dJ, n, dK, dL, dM, a9, dN, ap, aq, ar, dO, dP int32
	var dQ, dR, dS, dT, as, dU, dV, dW, W, dX, z, dY, dZ, ba, bb, d0 int32
	var bc, d1, d2, d3, d4, d5, bd, d6, d7, A, be, d8, d9, ea, eb, ec int32
	var ed, ee, at, ef, X, eg, bf, bg, bh, bi, bj, au, Y, eh, bk, ei int32
	var ej, av, ek, Z, bl, el, em, bm, en, bn, eo, bo, bp, bq, ep, eq int32
	var er, es, et, eu, br, ev, ew, ex, aa, ey, bs, bt, ez, o, p, q int32
	var r, eA, eB, eC, eD, eE, eF, aw, eG, eH, eI int32
	ab = 0
	bu = m.G1
	if bu == 2 {
		goto n
	}
	B = l0
	ax = ab
	ay = ab
o:
	bC = m.G1
	if bC == 2 {
		goto p
	}
	i = ab
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	g = B
	ad = ax
	h = ay
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	ae = ad
u:
	bN = m.G1
	aB = 0
	if base.B2i32(bN == aB)|base.B2i32(i == aB) != 0 {
		goto v
	}
	aS = g
w:
	t = aS
	f = ae
i:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	G = t
y:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	x = G
A:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	S = h
C:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(i == 4) != 0 {
		goto D
	}
	z = x
E:
	dY = m.G1
	dZ = m.G1
	if dZ != 0 {
		goto F
	}
	ba = base.B2i32(f == 0)
G:
	if ba != 0 {
		goto H
	}
	bb = 1
I:
	if bb != 0 {
		goto J
	}
	bt = z
K:
	ez = m.G1
	if ez == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	bA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	B = bz
	ax = bA
	ay = bB
	goto o
a:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = r
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = o
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = q
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	m.StepsLeft = b
	return 0
p:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	i = bI
	goto q
r:
	bK = *(*int32)(unsafe.Add(a, uint32(B+16)))
	az = *(*int32)(unsafe.Add(a, uint32(B+12)))
	g = az
	ad = base.B2i32(az&1 == 0)
	h = bK
	goto s
t:
	if ad == 0 {
		goto M
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bM&32 != 0 {
		t = g
		f = 0
		goto i
	}
N:
	ae = 1
	goto u
M:
	aA = 0
	if g < aA {
		goto N
	}
	t = g
	f = aA
	goto i
v:
	aC = 0
	bO = m.G1
	if bO == 2 {
		goto O
	}
	s = g
	aE = aC
P:
	bV = m.G1
	if bV == 2 {
		goto Q
	}
	af = aC
R:
	b2 = m.G1
	if b2 != 0 {
		goto S
	}
	C = base.B2i32(s&1 == 0)
T:
	b3 = m.G1
	if b3 == 0 {
		goto U
	}
	ag = s
	D = C
V:
	b4 = m.G1
	aK = 0
	if base.B2i32(b4 == aK)|base.B2i32(af == aK) != 0 {
		goto W
	}
	ah = ag
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
	E = ah
	aL = D
Z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(af == 1) != 0 {
		goto aa
	}
	aN = E
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cl = m.G1
	if cl == 1 {
		o = g
		p = ae
		q = h
		r = 0
		goto a
	}
	aS = F
	goto w
O:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	s = bT
	aE = bU
	goto P
j:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aQ
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	F = 0
	goto b
Q:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	af = b1
	goto R
S:
	C = aE
	goto T
U:
	if C != 0 {
		E = s
		aL = C
		goto Z
	}
	aF = 0
	aG = s >> 1
	aH = aF - aG
	aI = base.B2i32(aG == -1073741824)
	if aI != aF {
		ag = aI
		D = aH
		goto V
	}
	aJ = 1
	F = aH<<(uint(aJ)%32) | aJ
	goto b
W:
	m.StepsLeft = b - 1
	b5 = Fn1621(m, D)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		aO = ag
		aP = D
		aQ = 0
		goto j
	}
	ah = b5
	goto X
Y:
	F = ah
	goto b
aa:
	m.StepsLeft = b - 1
	b9 = Fn1658(m, E)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ca = m.G1
	if ca == aM {
		aO = E
		aP = aL
		aQ = aM
		goto j
	}
	aN = b9
	goto ab
ac:
	F = aN
	goto b
x:
	m.StepsLeft = b - 1
	cn = Fn4266(m, t, 5)
	a = m.M
	b = m.StepsLeft
	aT = 1
	co = m.G1
	if co == aT {
		o = t
		p = f
		q = h
		r = aT
		goto a
	}
	G = cn
	goto y
z:
	ai = 0
	cq = m.G1
	if cq == 2 {
		goto ad
	}
	k = G
	j = h
	aU = ai
	aV = ai
ae:
	cz = m.G1
	if cz == 2 {
		goto af
	}
	u = ai
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	c = aU
	I = aV
ai:
	cI = m.G1
	if I != 0 {
		goto aj
	}
	aX = 1
ak:
	if aX != 0 {
		goto al
	}
	d = k
am:
	cN = m.G1
	if cN != 0 {
		goto an
	}
	v = base.B2i32(d == 0)
ao:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
aq:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(u == 1) != 0 {
		goto ar
	}
	ak = d
as:
	cT = m.G1
	if cT == 0 {
		al = ak
		goto k
	}
	w = ak
f:
	cU = m.G1
	if cU == 0 {
		goto at
	}
	J = w
	K = j
au:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(u == 2) != 0 {
		goto av
	}
aw:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	L = J
ay:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(u == 3) != 0 {
		goto az
	}
	a1 = L
aA:
	al = a1
k:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dd = m.G1
	if dd == 1 {
		o = G
		p = f
		q = h
		r = 2
		goto a
	}
	x = a2
	goto A
ad:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	cw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = cv
	j = cy
	aU = cw
	aV = cx
	goto ae
c:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = Q
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	a2 = 0
	goto l
af:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	u = cF
	goto ag
ah:
	cH = m.G0
	aW = cH - 16
	m.G0 = aW
	c = aW
	I = base.B2i32(k&1 == 0)
	goto ai
aj:
	aX = cI
	goto ak
al:
	cJ = m.G1
	aY = 0
	if base.B2i32(cJ == aY)|base.B2i32(u == aY) != 0 {
		goto aC
	}
	aj = k
aD:
	cM = m.G1
	if cM == 0 {
		al = aj
		goto k
	}
	d = aj
	goto am
aC:
	m.StepsLeft = b - 1
	cK = Fn4271(m, k, j)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		N = k
		O = j
		P = I
		Q = 0
		goto c
	}
	aj = cK
	goto aD
an:
	v = I
	goto ao
ap:
	if v != 0 {
		w = d
		goto f
	}
	if d&2 != 0 {
		w = d
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if cP&31 != 10 {
		w = d
		goto f
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	cR = Fn1659(m, d, j)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cS = m.G1
	if cS == aZ {
		N = d
		O = j
		P = v
		Q = aZ
		goto c
	}
	ak = cR
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	J = c + 12
	K = c + 8
	goto au
av:
	m.StepsLeft = b - 1
	Fn4236(m, J, K)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		N = J
		O = K
		P = v
		Q = 2
		goto c
	}
	goto aw
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = cZ
	goto ay
az:
	a0 = 1
	m.StepsLeft = b - 1
	c1 = Fn6978(m, L, 43, a0, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == a0 {
		N = L
		O = K
		P = v
		Q = 3
		goto c
	}
	a1 = c1
	goto aA
aB:
	m.G0 = c + 16
	a2 = al
	goto l
B:
	m.StepsLeft = b - 1
	df = Fn4266(m, h, 5)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		o = x
		p = f
		q = h
		r = 3
		goto a
	}
	S = df
	goto C
D:
	a3 = 0
	di = m.G1
	if di == 2 {
		goto aE
	}
	l = x
	y = S
	a4 = a3
aF:
	dq = m.G1
	if dq == 2 {
		goto aG
	}
	T = a3
aH:
	dx = m.G1
	a5 = 1
	dy = m.G1
	if dy != 0 {
		goto aI
	}
	U = base.B2i32(l&a5 == 0)
aJ:
	if U != 0 {
		goto aK
	}
	a6 = a5
aL:
	if a6 != 0 {
		goto aM
	}
	e = l
aN:
	dD = m.G1
	if dD != 0 {
		goto aO
	}
	V = base.B2i32(e == 0)
aP:
	dE = m.G1
	if dE == 0 {
		goto aQ
	}
aR:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(T == 1) != 0 {
		goto aS
	}
	ao = e
aT:
	dJ = m.G1
	if dJ == 0 {
		goto aU
	}
	n = ao
g:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(T == 2) != 0 {
		goto aV
	}
	a9 = n
aW:
	dN = m.G1
	if dN == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dX = m.G1
	if dX == 1 {
		o = x
		p = f
		q = S
		r = 4
		goto a
	}
	z = W
	goto E
aE:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	do = *(*int32)(unsafe.Add(a, uint32(am)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(am)+4))
	l = dn
	y = dp
	a4 = do
	goto aF
h:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ar
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	W = 0
	goto d
aG:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	T = dw
	goto aH
aI:
	U = a4
	goto aJ
aK:
	a6 = dx
	goto aL
aM:
	dz = m.G1
	a7 = 0
	if base.B2i32(dz == a7)|base.B2i32(T == a7) != 0 {
		goto aY
	}
	an = l
aZ:
	dC = m.G1
	if dC == 0 {
		goto a0
	}
	e = an
	goto aN
aY:
	m.StepsLeft = b - 1
	dA = Fn4265(m, l, y, 3697)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		ap = l
		aq = U
		ar = 0
		goto h
	}
	an = dA
	goto aZ
a0:
	W = an
	goto d
aO:
	V = U
	goto aP
aQ:
	if V != 0 {
		n = e
		goto g
	}
	if e&2 != 0 {
		n = e
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if dF&31 != 10 {
		n = e
		goto g
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	dH = Fn1671(m, e, y)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dI = m.G1
	if dI == a8 {
		ap = e
		aq = V
		ar = a8
		goto h
	}
	ao = dH
	goto aT
aU:
	W = ao
	goto d
aV:
	m.StepsLeft = b - 1
	dL = Fn4296(m, n, y)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		ap = n
		aq = V
		ar = 2
		goto h
	}
	a9 = dL
	goto aW
aX:
	W = a9
	goto d
F:
	ba = f
	goto G
H:
	bb = dY
	goto I
J:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(i == 5) != 0 {
		goto a1
	}
	bs = z
a2:
	bt = bs
	goto K
a1:
	bc = 0
	d1 = m.G1
	if d1 == 2 {
		goto a3
	}
	A = z
	be = bc
a4:
	d8 = m.G1
	if d8 == 2 {
		goto a5
	}
	at = bc
a6:
	ef = m.G1
	if ef != 0 {
		goto a7
	}
	X = base.B2i32(A&1 == 0)
a8:
	eg = m.G1
	if eg == 0 {
		goto a9
	}
	au = A
	Y = X
ba:
	eh = m.G1
	bk = 0
	if base.B2i32(eh == bk)|base.B2i32(at == bk) != 0 {
		goto bb
	}
	av = au
bc:
	ek = m.G1
	if ek == 0 {
		goto bd
	}
	Z = av
	bl = Y
be:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(at == 1) != 0 {
		goto bf
	}
	bn = Z
bg:
	eo = m.G1
	if eo == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ey = m.G1
	if ey == 1 {
		o = z
		p = f
		q = S
		r = 5
		goto a
	}
	bs = aa
	goto a2
a3:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	A = d6
	be = d7
	goto a4
m:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bq
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bo
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bp
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	aa = 0
	goto e
a5:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	at = ee
	goto a6
a7:
	X = be
	goto a8
a9:
	if X != 0 {
		Z = A
		bl = X
		goto be
	}
	bf = 0
	bg = A >> 1
	bh = bf - bg
	bi = base.B2i32(bg == -1073741824)
	if bi != bf {
		au = bi
		Y = bh
		goto ba
	}
	bj = 1
	aa = bh<<(uint(bj)%32) | bj
	goto e
bb:
	m.StepsLeft = b - 1
	ei = Fn1621(m, Y)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		bo = au
		bp = Y
		bq = 0
		goto m
	}
	av = ei
	goto bc
bd:
	aa = av
	goto e
bf:
	m.StepsLeft = b - 1
	em = Fn1658(m, Z)
	a = m.M
	b = m.StepsLeft
	bm = 1
	en = m.G1
	if en == bm {
		bo = Z
		bp = bl
		bq = bm
		goto m
	}
	bn = em
	goto bg
bh:
	aa = bn
	goto e
L:
	m.StepsLeft = b
	return bt
}
func Fn5261(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aa, ab, ac, ad, ae, i, af, ag, ah, ai, c, e, I, J, aj int32
	var ak, al, am, an, ao, ap, g, aq, ar, y, j, k, as, K, L, N int32
	var z, at, O, au, av, aw, ax, ay, P, az, aA, l, A, aB, aC, aD int32
	var aE, aF, aG, aH, aI, Q, aJ, aK, R, aL, aM, aN, aO, aP, aQ, aR int32
	var S, aS, aT, aU, T, aV, B, aW, d, n, aX, h, aY, aZ, o, a0 int32
	var a1, a2, a3, a4, a5, p, a6, a7, a8, a9, q, C, D, E, ba, bb int32
	var bc, bd, be, bf, bg, bh, U, V, bi, bj, W, bk, bl, bm, bn, bo int32
	var bp, bq, r, br, bs, bt, X, Y, bu, F, bv, f, bw, bx, by, G int32
	var bz, bA, bB, Z, H, bC, s, t, u, v, bD, bE, bF, bG, bH, bI int32
	var w, bJ, bK, bL int32
	x = 0
	aa = m.G1
	if aa == 2 {
		goto g
	}
	c = l0
	e = l1
	I = x
	J = x
h:
	aj = m.G1
	if aj == 2 {
		goto i
	}
	g = x
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	j = I
	k = J
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	z = j
n:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(g == O) != 0 {
		goto o
	}
	B = e
p:
	aW = m.G1
	if aW == 0 {
		H = B
		goto d
	}
	d = B
	n = z
b:
	aX = m.G1
	if aX != 0 {
		goto q
	}
	h = base.B2i32(d == 0)
r:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	o = d
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	F = o
v:
	bv = m.G1
	if bv == 0 {
		H = F
		goto d
	}
	f = F
c:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	G = c
x:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	Z = f
z:
	H = Z
d:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = af
	e = ai
	I = ag
	J = ah
	goto h
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = v
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	m.StepsLeft = b
	return 0
i:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	g = ap
	goto j
k:
	ar = m.G0
	y = ar - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = e
	j = base.B2i32(c == 0)
	k = y
	goto l
m:
	if j != 0 {
		d = e
		n = j
		goto b
	}
	K = c & 3
	if K != 0 {
		d = e
		n = K
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = base.B2i32(L&31 != 14)
	if L&31 != 14 {
		d = e
		n = N
		goto b
	}
	z = N
	goto n
o:
	au = m.G1
	if au == 2 {
		goto B
	}
	l = c
	A = e
C:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto D
	}
	Q = 0
E:
	if base.B2i32(aB == 0)|base.B2i32(Q == 0) != 0 {
		goto F
	}
	R = l
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aV = m.G1
	if aV == 1 {
		s = c
		t = e
		u = z
		v = 0
		goto a
	}
	B = T
	goto p
B:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	l = az
	A = aA
	goto C
I:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = A
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	T = 0
	goto e
D:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	Q = aI
	goto E
F:
	m.StepsLeft = b - 1
	aJ = Fn1858(m, l, A, 1156, 3745)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto I
	}
	R = aJ
	goto G
H:
	T = R
	goto e
q:
	h = n
	goto r
s:
	if h != 0 {
		f = d
		goto c
	}
	if d&3 != 0 {
		f = d
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ&31 != 4 {
		f = d
		goto c
	}
	o = k + 12
	goto t
u:
	a1 = m.G1
	if a1 == 2 {
		goto J
	}
	q = c
	C = 3729
	D = 1
	E = o
K:
	ba = m.G1
	bb = m.G1
	if bb == 2 {
		goto L
	}
	U = 0
M:
	if base.B2i32(ba == 0)|base.B2i32(U == 0) != 0 {
		goto N
	}
	W = q
O:
	bk = m.G1
	if bk == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = 1
	bu = m.G1
	if bu == Y {
		s = c
		t = o
		u = h
		v = Y
		goto a
	}
	F = X
	goto v
J:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = a6
	C = a7
	D = a8
	E = a9
	goto K
Q:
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
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	X = 0
	goto f
L:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	U = bh
	goto M
N:
	V = 1
	m.StepsLeft = b - 1
	bi = Fn7002(m, q, C, D, E, V)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == V {
		goto Q
	}
	W = bi
	goto O
P:
	X = W
	goto f
w:
	m.StepsLeft = b - 1
	bx = Fn4445(m, c, 15, 16837676, 16821339)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		s = c
		t = f
		u = h
		v = 2
		goto a
	}
	G = bx
	goto x
y:
	m.StepsLeft = b - 1
	bA = Fn5233(m, G, f)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		s = G
		t = f
		u = h
		v = 3
		goto a
	}
	Z = bA
	goto z
A:
	m.G0 = k + 16
	m.StepsLeft = b
	return H
}
func Fn5304(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, af, ag, ah, ai, aj, g, ak, al, am, an, ao, ap, e, I, J int32
	var K, L, N, aq, ar, as, at, au, av, aw, O, ax, ay, v, P, f int32
	var az, Q, R, o, S, w, j, p, aA, T, aB, aC, U, V, W, aD int32
	var aE, X, aF, Y, q, aG, aH, aI, aJ, aK, k, aL, aM, aN, aO, aP int32
	var l, h, Z, aa, x, aQ, aR, aS, aT, aU, aV, aW, r, aX, aY, ab int32
	var aZ, a0, y, c, a1, s, a2, ac, a3, a4, t, a5, a6, u, a7, a8 int32
	var ad, a9, z, ba, bb, bc, A, B, C, bd, ae, be, bf, bg, D, E int32
	var F, G, H, bh, bi, bj, bk, bl, bm, n, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, i, bz, bA, bB int32
	_ = be
	d = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	e = l0
	I = d
	J = d
	K = d
	L = d
	N = d
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	O = d
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	P = d
	f = I
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	R = J
	o = K
	S = L
	w = N
m:
	j = R
	p = S
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	if aA == 0 {
		goto o
	}
p:
	aF = m.G1
	Y = 0
	if base.B2i32(aF == Y)|base.B2i32(O == Y) != 0 {
		goto q
	}
r:
	br = m.G1
	if br == 0 {
		goto s
	}
b:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = ak
	I = al
	J = am
	K = ap
	L = an
	N = ao
	goto g
u:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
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
	O = aw
	goto i
j:
	ay = m.G0
	v = ay - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	P = base.B2i32(e == 0)
	f = v
	goto k
l:
	if P != 0 {
		goto b
	}
	Q = 0
	R = Q
	o = e + 12
	S = Q
	w = e + 20
	goto m
o:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T&8192 == 0 {
		goto v
	}
	if uint32(j) < uint32(int32(uint32(T)>>15)&127) {
		U = o
		goto c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto b
c:
	V = *(*int32)(unsafe.Add(a, uint32(U+p)))
	W = V + 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if aD&32 != 0 {
		goto x
	}
	X = W
y:
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	goto p
v:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB <= j {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	U = aC
	goto c
x:
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aE
	goto y
q:
	q = 0
	aG = m.G1
	if aG == 2 {
		goto z
	}
	l = 16810140
	h = f
	Z = q
	aa = q
	x = q
A:
	aQ = m.G1
	if aQ == 2 {
		goto B
	}
	r = q
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	y = Z
	c = aa
E:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
	s = y
G:
	a2 = m.G1
	ac = 0
	if base.B2i32(a2 == ac)|base.B2i32(r == ac) != 0 {
		goto H
	}
	t = s
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
	u = x
K:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(r == 1) != 0 {
		goto L
	}
	z = h
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
	A = l
	B = z
	C = t
O:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(r == 2) != 0 {
		goto P
	}
d:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
e:
	bq = m.G1
	if bq == 1 {
		goto u
	}
	goto r
z:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aL
	h = aP
	Z = aM
	aa = aN
	x = aO
	goto A
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = H
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = G
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	goto e
B:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	r = aW
	goto C
D:
	aY = m.G0
	ab = aY - 16
	m.G0 = ab
	m.StepsLeft = b - 1
	aZ = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	y = base.B2i32(a0 == 2)
	c = ab
	goto E
F:
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	s = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	a3 = Fn7181(m, s)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		D = l
		E = h
		F = s
		G = x
		H = 0
		goto a
	}
	t = a3
	goto I
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = a6
	goto K
L:
	m.StepsLeft = b - 1
	a8 = Fn2352(m, 0, t, u, l, h)
	a = m.M
	b = m.StepsLeft
	ad = 1
	a9 = m.G1
	if a9 == ad {
		D = l
		E = h
		F = t
		G = u
		H = ad
		goto a
	}
	z = a8
	goto M
N:
	bb = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bc = *(*int32)(unsafe.Add(a, _consts[64]))
	A = bb
	B = bc
	C = c + 12
	goto O
P:
	ae = 1
	m.StepsLeft = b - 1
	be = Fn7065(m, A, B, ae, C)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == ae {
		D = A
		E = B
		F = C
		G = u
		H = 2
		goto a
	}
	goto d
Q:
	m.G0 = c + 16
	goto e
s:
	j = j + 1
	p = p + 4
	goto n
t:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn5315(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ag, ah, ai, aj, ak, l, al, am, an, ao, d, b, I, J, ap int32
	var aq, ar, as, at, au, av, v, aw, K, g, e, ax, ay, w, x, h int32
	var az, L, N, y, O, aA, z, aB, A, B, aC, aD, n, o, C, p int32
	var aE, P, aF, aG, aH, aI, aJ, D, aK, aL, aM, q, E, r, aN, aO int32
	var aP, aQ, aR, aS, aT, F, aU, Q, aV, aW, s, aX, R, aY, aZ, S int32
	var T, a0, a1, a2, a3, a4, a5, G, a6, a7, a8, U, a9, V, i, j int32
	var f, k, ba, W, X, Y, Z, bb, bc, H, bd, aa, be, bf, ab, ac int32
	var ad, ae, af, bg, bh, bi, bj, bk, bl, t, bm, bn, bo int32
	u = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	d = l0
	b = l1
	I = u
	J = u
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	v = u
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	g = I
	e = J
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	n = d
	o = b
	C = g
	p = e
l:
	aE = m.G1
	P = 0
	if base.B2i32(aE == P)|base.B2i32(v == P) != 0 {
		goto m
	}
	V = C
n:
	i = n
	j = o
	f = V
	k = p
a:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	W = i
	X = j
	Y = f
	Z = k
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	H = W
r:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
t:
	bf = m.G1
	if bf == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	d = al
	b = ao
	I = am
	J = an
	goto f
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = af
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ae
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	m.StepsLeft = c
	return 0
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	v = av
	goto h
i:
	K = 2
	g = K
	e = base.B2i32(b == K)
	goto j
k:
	if e != 0 {
		i = d
		j = b
		f = g
		k = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ay == 0 {
		W = d
		X = b
		Y = g
		Z = e
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if w <= d {
		i = d
		j = b
		f = g
		k = e
		goto a
	}
	if d < 0 {
		goto v
	}
	h = d
w:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if az&32 == 0 {
		goto x
	}
	O = 2
	aA = *(*int32)(unsafe.Add(a, uint32(b+44)))
	z = *(*int32)(unsafe.Add(a, uint32(aA+h<<(uint(O)%32))))
	if z == -1 {
		i = h
		j = b
		f = O
		k = z
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+48)))
	A = z
	B = aB
y:
	aC = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(B+h<<2)))
	n = aD - A
	o = aC
	C = B
	p = A
	goto l
v:
	x = d + w
	if x <= 0 {
		i = x
		j = b
		f = g
		k = e
		goto a
	}
	h = x
	goto w
x:
	L = 2
	N = b + 36
	y = *(*int32)(unsafe.Add(a, uint32(N+h<<(uint(L)%32))))
	if y == -1 {
		i = h
		j = b
		f = L
		k = y
		goto a
	}
	A = y
	B = N + w<<2
	goto y
m:
	aF = m.G1
	if aF == 2 {
		goto z
	}
	q = o
	E = p
	r = n
A:
	aN = m.G1
	if aN == 2 {
		goto B
	}
	F = 0
C:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(F == Q) != 0 {
		goto D
	}
	s = r
E:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(F == 1) != 0 {
		goto F
	}
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a9 = m.G1
	if a9 == 1 {
		ab = n
		ac = o
		ad = C
		ae = p
		af = 0
		goto b
	}
	V = U
	goto n
z:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	q = aK
	E = aL
	r = aM
	goto A
d:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = S
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	U = 0
	goto c
B:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	F = aT
	goto C
D:
	m.StepsLeft = c - 1
	aV = Fn5976(m, q, E, r)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		S = r
		T = 0
		goto d
	}
	s = aV
	goto E
F:
	m.StepsLeft = c - 1
	Fn5962(m, s, q)
	a = m.M
	c = m.StepsLeft
	R = 1
	aY = m.G1
	if aY == R {
		S = s
		T = R
		goto d
	}
	goto G
H:
	U = s
	goto c
o:
	m.StepsLeft = c
	return f
q:
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	H = bc
	goto r
s:
	m.StepsLeft = c - 1
	Fn2345(m, H, 16887532, 0)
	a = m.M
	c = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		ab = H
		ac = X
		ad = Y
		ae = Z
		af = aa
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5390(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, am, an, ao, ap, aq, w, ar, as, at, b, Q, g, au, av, aw int32
	var ax, ay, az, aA, k, aB, aC, l, aD, n, aE, h, aF, R, x, aG int32
	var y, aH, z, S, aI, aJ, o, i, j, aK, T, aL, aM, aN, aO, aP int32
	var A, aQ, aR, aS, p, B, q, aT, aU, aV, aW, aX, aY, aZ, C, a0 int32
	var U, a1, a2, r, a3, V, a4, a5, W, X, a6, a7, a8, a9, ba, bb int32
	var D, bc, bd, be, Y, bf, s, bg, d, e, f, bh, t, bi, bj, bk int32
	var bl, bm, E, bn, bo, bp, u, F, Z, bq, br, bs, bt, bu, bv, bw int32
	var aa, bx, by, G, bz, ab, ac, bA, bB, ad, bC, bD, bE, bF, bG, bH int32
	var bI, H, bJ, bK, bL, ae, af, bM, ag, I, ah, ai, bN, aj, ak, al int32
	var bO, bP, J, bQ, bR, bS, K, L, N, O, bT, bU, bV, bW, bX, bY int32
	var P, bZ, b0, b1 int32
	v = 0
	am = m.G1
	if am == 2 {
		goto f
	}
	b = l0
	Q = v
	g = v
g:
	au = m.G1
	if au == 2 {
		goto h
	}
	k = v
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	l = Q
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	n = l
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	o = b
	i = n
	j = g
o:
	aK = m.G1
	T = 0
	if base.B2i32(aK == T)|base.B2i32(k == T) != 0 {
		goto p
	}
	s = o
q:
	bg = m.G1
	if base.B2i32(bg == 0)&base.B2i32(s != 2) != 0 {
		I = s
		ah = i
		ai = j
		goto r
	}
	d = s
	e = i
	f = j
a:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	ag = d
t:
	I = ag
	ah = e
	ai = f
r:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	aj = I
	ak = ah
	al = ai
v:
	bO = m.G1
	if bO == 0 {
		goto w
	}
	J = aj
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = ar
	Q = at
	g = as
	goto g
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = O
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	m.StepsLeft = c
	return 0
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	k = aA
	goto i
j:
	aC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	l = base.B2i32(aC == 0)
	goto k
l:
	if l != 0 {
		aj = b
		ak = l
		al = g
		goto v
	}
	n = base.B2i32(b == 2)
	goto m
n:
	if n != 0 {
		d = b
		e = n
		f = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if h <= 0 {
		d = b
		e = h
		f = g
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aF&32 == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+44)))
	y = *(*int32)(unsafe.Add(a, uint32(aG)))
	if y == -1 {
		d = b
		e = h
		f = y
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	z = y
	S = aH
C:
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	o = aJ
	i = aI - z
	j = z
	goto o
B:
	R = b + 36
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	if x == -1 {
		d = b
		e = h
		f = x
		goto a
	}
	z = x
	S = R + h<<2
	goto C
p:
	aL = m.G1
	if aL == 2 {
		goto D
	}
	p = o
	B = j
	q = i
E:
	aT = m.G1
	if aT == 2 {
		goto F
	}
	C = 0
G:
	a0 = m.G1
	U = 0
	if base.B2i32(a0 == U)|base.B2i32(C == U) != 0 {
		goto H
	}
	r = q
I:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(C == 1) != 0 {
		goto J
	}
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bf = m.G1
	if bf == 1 {
		K = o
		L = i
		N = j
		O = 0
		goto b
	}
	s = Y
	goto q
D:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	p = aQ
	B = aR
	q = aS
	goto E
d:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = X
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = W
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	Y = 0
	goto c
F:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	C = aZ
	goto G
H:
	m.StepsLeft = c - 1
	a1 = Fn5976(m, p, B, q)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		W = q
		X = 0
		goto d
	}
	r = a1
	goto I
J:
	m.StepsLeft = c - 1
	Fn5962(m, r, p)
	a = m.M
	c = m.StepsLeft
	V = 1
	a4 = m.G1
	if a4 == V {
		W = r
		X = V
		goto d
	}
	goto K
L:
	Y = r
	goto c
s:
	t = 0
	bi = m.G1
	if bi == 2 {
		goto M
	}
	u = t
	F = t
	Z = t
N:
	bq = m.G1
	if bq == 2 {
		goto O
	}
	aa = t
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
	G = Z
R:
	bz = m.G1
	ab = 0
	if base.B2i32(bz == ab)|base.B2i32(aa == ab) != 0 {
		goto S
	}
	ad = u
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = 1
	bM = m.G1
	if bM == af {
		K = d
		L = e
		N = f
		O = af
		goto b
	}
	ag = ae
	goto t
M:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	u = bn
	F = bo
	Z = bp
	goto N
V:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ac
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	ae = 0
	goto e
O:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aa = bw
	goto P
Q:
	by = *(*int32)(unsafe.Add(a, _consts[56]))
	G = by
	goto R
S:
	ac = 0
	m.StepsLeft = c - 1
	bA = Fn5906(m, G, u, F, ac)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto V
	}
	ad = bA
	goto T
U:
	ae = ad
	goto e
u:
	m.StepsLeft = c
	return I
w:
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	J = bP
	goto x
y:
	m.StepsLeft = c - 1
	Fn2345(m, J, 16887532, 0)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		K = J
		L = ak
		N = al
		O = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5462(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, L, N, O, P, d, Q, R, S, T, U, V, W, X, k int32
	var w, x, y, i, z, A, B, Y, Z, aa, ab, ac, ad, ae, C, af int32
	var D, n, o, p, c, q, r, ag, ah, s, E, t, F, ai, G, H int32
	var I, aj, l, j, g, ak, J, al, am, h, an, ao, u, ap, v, aq int32
	var ar, as, at, au, av, e, aw, ax, ay int32
	f = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	k = l0
	w = f
	x = f
	y = f
	i = 18031824
	z = f
	A = f
	B = f
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	C = f
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	D = x
	n = A
	o = B
h:
	p = w
	c = D
	q = y
	r = z
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = m.G1
	if ag == 0 {
		goto i
	}
	l = p
	j = q
	g = r
j:
	ak = m.G1
	J = 0
	if base.B2i32(ak == J)|base.B2i32(C == J) != 0 {
		goto k
	}
	h = l
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 32
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = X
	w = R
	x = S
	y = T
	i = Q
	z = U
	A = V
	B = W
	goto d
n:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 32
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
	C = ae
	goto f
g:
	D = k
	n = i + 12
	o = i + 8
	goto h
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s != 1 {
		goto o
	}
p:
	m.StepsLeft = b
	return c - k
a:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	l = aj
	j = I
	g = c + I
	goto j
o:
	if s < 2 {
		goto a
	}
	E = 1
	t = c + E
	F = s + E
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ai != 0 {
		goto a
	}
	G = 1
	H = F - G
	if 2 < H {
		t = t + G
		F = H
		goto q
	}
	goto p
k:
	m.StepsLeft = b - 1
	al = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, c, g, i)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto n
	}
	h = al
	goto l
m:
	if 0 < h {
		goto r
	}
	ap = base.B2i32(h < -1)
	if h < -1 {
		goto s
	}
	v = base.B2i32(uint32(c) < uint32(g))
t:
	p = ap
	c = c + v
	q = v
	r = g
	goto b
r:
	ao = base.B2i32(uint32(g) < uint32(h+c))
	if uint32(g) < uint32(h+c) {
		goto u
	}
	u = h
v:
	p = u
	c = c + u
	q = j
	r = ao
	goto b
u:
	u = j
	goto v
s:
	v = j
	goto t
}
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, I, J, K, L, N, d, O, P, Q, R, S, T, U, c, n int32
	var o, p, q, g, t, V, W, X, Y, Z, aa, ab, r, ac, f, ad int32
	var ae, u, v, i, j, w, af, s, x, ag, y, ah, ai, aj, z, ak int32
	var A, al, B, am, C, D, an, k, l, ao, E, ap, aq, F, G, H int32
	var ar, as, at, au, av, aw, e, ax, ay, az int32
	h = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	n = l1
	o = l2
	p = l3
	q = l4
	g = h
	t = h
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	r = h
f:
	ac = m.G1
	if ac != 0 {
		goto g
	}
	f = base.B2i32(c == 0)
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	i = g
	j = f
	w = h
j:
	af = m.G1
	if af == 0 {
		goto k
	}
l:
	ag = m.G1
	y = 0
	if base.B2i32(ag == y)|base.B2i32(r == y) != 0 {
		goto m
	}
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	k = i
	l = j
a:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
s:
	aq = m.G1
	if aq == 0 {
		goto t
	}
	m.StepsLeft = b
	return
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 28
	N = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = O
	n = P
	o = Q
	p = R
	q = S
	g = U
	t = T
	goto d
b:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = H
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 28
	m.StepsLeft = b
	return
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	r = ab
	goto f
g:
	f = t
	goto h
i:
	if f != 0 {
		k = g
		l = f
		goto a
	}
	if c&3 != 0 {
		k = g
		l = f
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&31 != 12 {
		k = g
		l = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = u & -2
	i = u
	j = v
	w = v
	goto j
k:
	s = w
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18003900 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if x != 0 {
		s = x
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, j, 18003900)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		F = i
		G = j
		H = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	z = c + 20
	if i&1 != 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ak
w:
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	B = al + 256
	am = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = 2
	D = 1
	an = am&240 | (q<<3&8 | (p<<(uint(C)%32)&4 | (o<<(uint(D)%32)&C | n&D)))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(an)
	m.StepsLeft = b
	return
v:
	A = z
	goto w
r:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16818208)
	a = m.M
	b = m.StepsLeft
	E = 1
	ap = m.G1
	if ap == E {
		F = k
		G = l
		H = E
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5693(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, C, D, E, F, G, l, H, I, J, K, c, w, x, t, L int32
	var N, O, P, Q, R, S, d, T, U, n, V, o, p, W, y, X int32
	var Y, Z, f, e, aa, u, g, ab, z, ac, A, ad, ae, af, ag, q int32
	var ah, ai, aj, B, v, ak, r, al, am, an, h, i, j, ao, ap, aq int32
	var ar, as, at, s, au, av, aw int32
	k = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	w = k
	x = k
	t = k
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	d = k
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	o = w
	p = x
h:
	W = m.G1
	y = 0
	if base.B2i32(W == y)|base.B2i32(d == y) != 0 {
		goto i
	}
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
	f = o
	e = t
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	g = f
n:
	ab = m.G1
	if g != 0 {
		goto o
	}
	z = 1
p:
	if z != 0 {
		goto q
	}
r:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	q = g
t:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
	B = q
v:
	v = B
w:
	ak = m.G1
	if ak == 0 {
		goto x
	}
	r = v
b:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
z:
	an = m.G1
	if an == 0 {
		goto A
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
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(l)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = H
	w = K
	x = I
	t = J
	goto d
a:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = j
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 16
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
	U = m.G0
	n = U - 16
	m.G0 = n
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(V)
	o = n + 15
	p = n
	goto h
i:
	m.StepsLeft = b - 1
	Fn5658(m, c, 3429, o)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		h = o
		i = t
		j = 0
		goto a
	}
	goto j
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	f = 2
	e = base.B2i32(Z != 1)
	goto l
m:
	if e != 0 {
		v = f
		goto w
	}
	if c == 0 {
		r = f
		goto b
	}
	if c&3 != 0 {
		r = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&2048 != 0 {
		r = u
		goto b
	}
	g = base.B2i32(u&16415 != 16389)
	goto n
o:
	z = ab
	goto p
q:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
C:
	goto r
B:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	A = 1
	ad = m.G1
	if ad == A {
		h = g
		i = e
		j = A
		goto a
	}
	goto C
s:
	m.StepsLeft = b - 1
	af = Fn5692(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		h = g
		i = e
		j = 2
		goto a
	}
	q = af
	goto t
u:
	m.StepsLeft = b - 1
	ai = Fn5704(m, c, q)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		h = q
		i = e
		j = 3
		goto a
	}
	B = ai
	goto v
x:
	m.G0 = p + 16
	m.StepsLeft = b
	return v
y:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		h = r
		i = e
		j = 4
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, G, H, I, J, K, d, L, N, O, P, Q, g, h, i, y int32
	var z, R, S, T, U, V, W, X, j, Y, Z, A, aa, q, B, k int32
	var ab, C, ac, l, n, ad, D, ae, af, r, ag, o, ah, ai, aj, p int32
	var c, ak, al, E, am, s, an, ao, ap, aq, t, ar, F, u, as, v int32
	var w, x, at, au, av, aw, ax, ay, e, az, aA, aB int32
	f = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	g = l0
	h = l1
	i = l2
	y = f
	z = f
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	j = f
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	q = y
	B = f
	k = z
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	l = g
	n = q
k:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(j == D) != 0 {
		goto l
	}
	r = n
m:
	ag = m.G1
	if ag != 0 {
		goto n
	}
	o = base.B2i32(r == 0)
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
	p = l
	c = o
q:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	s = p
s:
	an = m.G1
	if an == 0 {
		goto t
	}
u:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	aq = m.G1
	if aq == 0 {
		goto x
	}
	t = c
b:
	ar = m.G1
	if ar != 0 {
		goto y
	}
	F = 1
z:
	u = F
c:
	as = m.G1
	if as == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = L
	h = N
	i = O
	y = P
	z = Q
	goto e
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = x
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	m.StepsLeft = b
	return 0
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	j = X
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, _consts[65]))
	A = Z + g&524287*20
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A+18))))
	q = 1
	B = base.B2i32(aa == 0)
	k = A
	goto i
j:
	if B != 0 {
		u = q
		goto c
	}
	C = g & 2146959360
	ac = *(*int32)(unsafe.Add(a, uint32(k+12)))
	l = C
	n = C | ac&524287
	goto k
l:
	m.StepsLeft = b - 1
	ae = Fn5766(m, n, h, i)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		v = l
		w = n
		x = 0
		goto a
	}
	r = ae
	goto m
n:
	o = r
	goto o
p:
	if o != 0 {
		t = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[65]))
	aj = base.I32_div_s(k-ai, int32(20))
	p = aj | l
	c = 0
	goto q
r:
	m.StepsLeft = b - 1
	al = m.T0[h].(func(*base.Module, int32, int32) int32)(m, p, i)
	a = m.M
	b = m.StepsLeft
	E = 1
	am = m.G1
	if am == E {
		v = p
		w = c
		x = E
		goto a
	}
	s = al
	goto s
t:
	switch s {
	case 0, 3:
		t = c
		goto b
	case 1:
		u = c
		goto c
	default:
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn2365(m, 16864213, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = s
		w = c
		x = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	F = t
	goto z
A:
	m.StepsLeft = b
	return u
}
func Fn5891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, C, D, E, F, G, e, H, I, J, K, f, d, g, w, L int32
	var N, O, P, Q, R, S, h, T, U, n, V, x, o, b, W, y int32
	var p, X, z, Y, Z, i, aa, ab, ac, j, ad, ae, A, af, q, ag int32
	var k, r, ah, ai, aj, B, ak, s, t, u, al, am, an, ao, ap, aq int32
	var l, ar, as, at int32
	v = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	f = l0
	d = l1
	g = l2
	w = v
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	h = v
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	o = g
	b = w
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	p = f
j:
	X = m.G1
	z = 0
	if base.B2i32(X == z)|base.B2i32(h == z) != 0 {
		goto k
	}
l:
	Z = m.G1
	if Z == 0 {
		goto m
	}
	i = p
b:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	j = i
o:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	q = j
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	k = q
	r = d
s:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	B = k
u:
	ak = m.G1
	if ak == 0 {
		goto v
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
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = H
	d = K
	g = I
	w = J
	goto d
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = c
	return 0
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	h = S
	goto f
g:
	U = m.G0
	n = U - 32
	m.G0 = n
	if g == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+68)))
	x = V & 16777215
x:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1610612736
	o = x
	b = n
	goto h
w:
	x = 0
	goto x
i:
	if f != 0 {
		i = f
		goto b
	}
	y = 16976656
	if d == 0 {
		i = y
		goto b
	}
	p = y
	goto j
k:
	m.StepsLeft = c - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		s = p
		t = d
		u = 0
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ab = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o<<22 | -1073733627
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(ac)
	j = b + 4
	goto o
p:
	m.StepsLeft = c - 1
	ae = Fn5883(m, j)
	a = m.M
	c = m.StepsLeft
	A = 1
	af = m.G1
	if af == A {
		s = j
		t = d
		u = A
		goto a
	}
	q = ae
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	k = b + 4
	r = b + 30
	goto s
t:
	m.StepsLeft = c - 1
	ai = Fn5867(m, 18654384, k, r)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		s = k
		t = r
		u = 2
		goto a
	}
	B = ai
	goto u
v:
	m.G0 = b + 32
	m.StepsLeft = c
	return B
}
func Fn6043(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, ac, ad, ae, af, ag, f, ah, ai, aj, ak, al, b, o, y, z int32
	var p, am, an, ao, ap, aq, ar, as, q, at, A, h, d, au, B, av int32
	var C, aw, D, i, j, r, ax, E, F, s, k, ay, G, t, az, H int32
	var aA, aB, l, aC, I, J, aD, aE, u, K, aF, L, N, O, P, v int32
	var aG, aH, n, Q, R, S, T, aI, aJ, U, aK, V, w, aL, x, W int32
	var X, Y, Z, aa, ab, aM, aN, aO, aP, aQ, aR, g, aS, aT, aU int32
	e = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	b = l0
	o = e
	y = e
	z = e
	p = e
d:
	am = m.G1
	if am == 2 {
		goto e
	}
	q = e
f:
	at = m.G1
	if at == 0 {
		goto g
	}
	h = y
	d = z
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	D = e
	i = o
	j = h
	r = p
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	s = d
	k = r
l:
	ay = m.G1
	if k != 0 {
		goto m
	}
	G = 1
n:
	t = 0
	az = m.G1
	if base.B2i32(az == t)|base.B2i32(q == t) != 0 {
		goto o
	}
	H = t
p:
	if H != 0 {
		goto q
	}
	l = s
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	L = b
	N = k
t:
	O = L
	P = l
	v = N
u:
	aG = m.G1
	if aG == 0 {
		goto v
	}
	n = O
	Q = i
	R = j
	S = P
	T = v
w:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	V = n
y:
	w = V
z:
	aL = m.G1
	if aL == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = ah
	o = al
	y = ai
	z = aj
	p = ak
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ab
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	m.StepsLeft = c
	return 0
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	q = as
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	h = base.B2i32(A&65536 == 0)
	d = A
	goto h
i:
	if h != 0 {
		n = b
		Q = o
		R = h
		S = d
		T = p
		goto w
	}
	B = b + 16
	if d&8192 != 0 {
		goto B
	}
	C = B
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b+12)))
	D = base.B2i32(uint32(d&532676608) < 12582912)
	i = aw
	j = C
	r = 1
	goto j
B:
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	C = av
	goto C
k:
	if D != 0 {
		O = b
		P = d
		v = r
		goto u
	}
	E = 127
	F = int32(uint32(d)>>22) & E
	s = F
	k = base.B2i32(F != E)
	goto l
m:
	G = ay
	goto n
o:
	H = G
	goto p
q:
	m.StepsLeft = c - 1
	aA = Fn1919(m, b)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		W = b
		X = i
		Y = j
		Z = s
		aa = k
		ab = 0
		goto a
	}
	l = aA
	goto r
s:
	I = 0
	if l < I {
		u = I
		goto b
	}
	J = l & 16777215
	aD = *(*int32)(unsafe.Add(a, _consts[24]))
	if aD <= J {
		u = 0
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[26])))
	u = aE
b:
	K = u + 12
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	L = K
	N = aF
	goto t
v:
	aH = *(*int32)(unsafe.Add(a, uint32(v+(i+j))))
	w = aH
	goto z
x:
	m.StepsLeft = c - 1
	aJ = Fn5883(m, n)
	a = m.M
	c = m.StepsLeft
	U = 1
	aK = m.G1
	if aK == U {
		W = n
		X = Q
		Y = R
		Z = S
		aa = T
		ab = U
		goto a
	}
	V = aJ
	goto y
A:
	x = 1
	m.StepsLeft = c
	return (w&1073741823|int32(uint32(w)>>(uint(x)%32))&1073741824)<<(uint(x)%32) | x
}
func Fn6045(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, j, g, D, s int32
	var k, al, am, an, ao, ap, aq, ar, l, as, at, t, e, au, E, F int32
	var av, aw, ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, aH, aI, G int32
	var aJ, H, aK, aL, aM, I, aN, aO, J, K, aP, aQ, aR, aS, aT, aU int32
	var L, aV, aW, aX, aY, aZ, N, a0, b, a1, n, a2, O, a3, a4, P int32
	var Q, o, p, a5, a6, R, a7, u, a8, S, T, U, a9, q, ba, bb int32
	var bc, bd, be, bf, v, bg, bh, bi, r, w, x, bj, bk, bl, bm, bn int32
	var bo, bp, bq, V, W, br, bs, X, bt, bu, bv, bw, bx, by, bz, y int32
	var bA, bB, bC, Y, bD, Z, aa, bE, z, A, B, C, bF, bG, bH, bI int32
	var bJ, bK, h, bL, bM, bN int32
	i = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	j = l0
	g = l1
	D = i
	s = i
	k = i
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	l = i
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	e = D
j:
	au = m.G1
	E = 0
	if base.B2i32(au == E)|base.B2i32(l == E) != 0 {
		goto k
	}
	b = g
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	n = s
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	o = n
	p = k
p:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	u = b
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	S = u
	T = o
	U = p
t:
	a9 = m.G1
	if a9 != 0 {
		goto u
	}
	q = e + 12
v:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	Z = q
x:
	aa = Z
y:
	bE = m.G1
	if bE == 0 {
		goto z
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
	j = ag
	g = ak
	D = ah
	s = ai
	k = aj
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = C
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	m.StepsLeft = c
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	l = ar
	goto h
i:
	at = m.G0
	t = at - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	e = t
	goto j
k:
	F = 0
	av = m.G1
	if av == 2 {
		goto A
	}
	d = g
B:
	aC = m.G1
	if aC == 2 {
		goto C
	}
	G = F
D:
	aJ = m.G1
	if aJ != 0 {
		goto E
	}
	H = base.B2i32(d == 0)
F:
	aK = m.G1
	if aK == 0 {
		goto G
	}
H:
	aM = m.G1
	I = 0
	if base.B2i32(aM == I)|base.B2i32(G == I) != 0 {
		goto I
	}
	J = d
J:
	K = J
K:
	aP = m.G1
	if aP == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a0 = m.G1
	if a0 == 1 {
		z = g
		A = s
		B = k
		C = 0
		goto a
	}
	b = N
	goto l
A:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	d = aB
	goto B
M:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + L
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = d
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + L
	N = 0
	goto b
C:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	G = aI
	goto D
E:
	H = F
	goto F
G:
	if H != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&31 == 7 {
		K = d
		goto K
	}
c:
	goto H
I:
	m.StepsLeft = c - 1
	aN = Fn4449(m, d, 7, 16780924, 3361)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto M
	}
	J = aN
	goto J
L:
	N = K
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	n = base.B2i32(b == 2)
	goto n
o:
	if n != 0 {
		S = b
		T = n
		U = k
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O&8192 != 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	P = a3
	Q = a4
O:
	o = Q
	p = P
	goto p
N:
	P = b + 12
	Q = int32(uint32(O)>>15) & 127
	goto O
q:
	m.StepsLeft = c - 1
	a6 = Fn5789(m, o, p, j, b)
	a = m.M
	c = m.StepsLeft
	R = 1
	a7 = m.G1
	if a7 == R {
		z = b
		A = o
		B = p
		C = R
		goto a
	}
	u = a6
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 8
	aa = u
	goto y
u:
	q = S
	goto v
w:
	bb = m.G1
	if bb == 2 {
		goto P
	}
	r = 1
	w = q
	x = j
Q:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto R
	}
	V = 0
S:
	if base.B2i32(bj == 0)|base.B2i32(V == 0) != 0 {
		goto T
	}
	X = r
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		z = q
		A = T
		B = U
		C = 2
		goto a
	}
	Z = Y
	goto x
P:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+8))
	r = bg
	w = bh
	x = bi
	goto Q
W:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = W
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	Y = 0
	goto d
R:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	V = bq
	goto S
T:
	W = 0
	m.StepsLeft = c - 1
	br = Fn5789(m, r, w, x, W)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto W
	}
	X = br
	goto U
V:
	Y = X
	goto d
z:
	m.G0 = e + 16
	m.StepsLeft = c
	return aa
}
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, O, P, Q, R, S, h, T, U, V, W, d, i, c, z, X int32
	var Y, Z, aa, ab, ac, ad, e, ae, j, af, ag, A, B, C, ah, ai int32
	var aj, ak, D, f, al, am, E, F, k, l, an, G, ao, ap, H, aq int32
	var I, n, ar, J, K, as, at, v, au, o, p, av, aw, ax, g, ay int32
	var w, az, aA, x, aB, aC, aD, L, N, aE, q, r, s, t, aF, aG int32
	var aH, aI, aJ, aK, u, aL, aM, aN int32
	y = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	d = l0
	i = l1
	c = l2
	z = y
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	e = y
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	j = 2
h:
	af = m.G1
	if af == 0 {
		goto i
	}
j:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(e == A) != 0 {
		goto k
	}
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	D = j
p:
	f = D
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	k = d
	l = i
s:
	an = m.G1
	if l != 0 {
		goto t
	}
	G = 1
u:
	if G != 0 {
		goto v
	}
	n = k
w:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	o = n
	p = l
y:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	g = f
A:
	ay = m.G1
	if ay != 0 {
		goto B
	}
	w = base.B2i32(g != 2)
C:
	az = m.G1
	if az == 0 {
		goto D
	}
	x = w
E:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	L = g
G:
	N = L
H:
	aE = m.G1
	if aE == 0 {
		goto I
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
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = T
	i = W
	c = U
	z = V
	goto d
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = t
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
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
	e = ad
	goto f
g:
	j = z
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
	B = 0
	C = 1
	m.StepsLeft = b - 1
	Fn6954(m, d, B, C)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == C {
		q = d
		r = i
		s = j
		t = B
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	D = ak
	goto p
r:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	E = 127
	F = int32(uint32(am)>>22) & E
	k = F
	l = base.B2i32(F != E)
	goto s
t:
	G = an
	goto u
v:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	I = k
K:
	n = I
	goto w
J:
	m.StepsLeft = b - 1
	ap = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aq = m.G1
	if aq == H {
		q = k
		r = l
		s = f
		t = H
		goto a
	}
	I = ap
	goto K
x:
	J = 0
	if n < J {
		v = J
		goto b
	}
	K = n & 16777215
	as = *(*int32)(unsafe.Add(a, _consts[24]))
	if as <= K {
		v = 0
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(K<<4)+uint32(_consts[26])))
	v = at
b:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	o = v
	p = au & 3145728
	goto y
z:
	m.StepsLeft = b - 1
	aw = Fn6023(m, o, c, f, p)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		q = o
		r = p
		s = f
		t = 2
		goto a
	}
	g = aw
	goto A
B:
	w = o
	goto C
D:
	if w != 0 {
		N = g
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, _consts[56]))
	x = aA
	goto E
F:
	m.StepsLeft = b - 1
	aC = Fn5911(m, x, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		q = x
		r = p
		s = g
		t = 3
		goto a
	}
	L = aC
	goto G
I:
	m.StepsLeft = b
	return N
}
func Fn6103(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, a5, a6, a7, a8, a9, ao, ba, bb, c, ap, bc, bd, be, bf, bg int32
	var bh, bi, j, bj, bk, k, bl, aq, bm, ar, bn, bo, Q, bp, bq, l int32
	var as, br, n, bs, bt, bu, bv, bw, o, bx, by, bz, bA, bB, d, at int32
	var au, R, S, bC, bD, bE, bF, bG, bH, bI, v, bJ, av, w, x, bK int32
	var aw, bL, ax, bM, bN, f, bO, y, T, z, A, bP, ay, az, B, C int32
	var bQ, aA, bR, bS, aB, bT, aC, U, bU, bV, aD, bW, aE, aF, V, W int32
	var bX, bY, bZ, b0, aG, h, b1, aH, X, Y, Z, aa, ab, b2, b3, b4 int32
	var b5, b6, b7, p, b8, b9, ca, aI, cb, cc, aJ, cd, ce, D, cf, aK int32
	var E, F, cg, ch, aL, aM, aN, ci, cj, ck, G, cl, cm, cn, aO, co int32
	var q, cp, cq, cr, cs, ct, r, cu, cv, cw, cx, cy, e, aP, aQ, ac int32
	var ad, cz, cA, cB, cC, cD, cE, cF, H, cG, aR, I, J, cH, aS, cI int32
	var aT, cJ, cK, g, cL, K, ae, L, N, cM, aU, aV, O, P, cN, aW int32
	var cO, cP, aX, cQ, aY, af, cR, cS, aZ, cT, a0, a1, ag, ah, cU, cV int32
	var cW, cX, a2, i, cY, a3, ai, aj, ak, al, am, cZ, c0, c1, c2, c3 int32
	var c4, s, c5, c6, c7, c8, c9, t, u, da, db, dc, dd, de, df, a4 int32
	var dg, dh, di int32
	an = 0
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	c = l0
	ap = an
j:
	bc = m.G1
	if bc == 2 {
		goto k
	}
	j = an
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	k = ap
n:
	bl = m.G1
	if k != 0 {
		goto o
	}
	aq = 1
p:
	if aq != 0 {
		goto q
	}
	aO = k
r:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 4) != 0 {
		goto s
	}
d:
	c9 = m.G1
	if c9 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(ao)))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c = ba
	ap = bb
	goto j
a:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = u
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = c
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = t
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	m.StepsLeft = b
	return 0
k:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	j = bi
	goto l
m:
	bk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = base.B2i32(bk < 2)
	goto n
o:
	aq = bl
	goto p
q:
	bm = m.G1
	ar = 0
	if base.B2i32(bm == ar)|base.B2i32(j == ar) != 0 {
		goto u
	}
	Q = k
v:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto w
	}
	l = base.B2i32(Q == 0)
x:
	if l != 0 {
		goto y
	}
	as = 1
z:
	if as != 0 {
		goto A
	}
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	G = l
D:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	cn = m.G1
	if cn == 0 {
		goto G
	}
	aO = G
	goto r
u:
	m.StepsLeft = b - 1
	bn = Fn5956(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		t = k
		u = 0
		goto a
	}
	Q = bn
	goto v
w:
	l = Q
	goto x
y:
	as = bp
	goto z
A:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(j == 1) != 0 {
		goto H
	}
I:
	cc = m.G1
	if cc == 0 {
		goto J
	}
	goto B
H:
	n = 0
	bs = m.G1
	if bs == 2 {
		goto K
	}
	d = c
	at = n
	au = n
	R = n
	S = n
L:
	bC = m.G1
	if bC == 2 {
		goto M
	}
	v = n
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	w = at
	x = au
P:
	bK = m.G1
	if x != 0 {
		goto Q
	}
	aw = 1
R:
	if aw == 0 {
		h = w
		goto b
	}
	bL = m.G1
	ax = 0
	if base.B2i32(bL == ax)|base.B2i32(v == ax) != 0 {
		goto S
	}
T:
	bN = m.G1
	if bN == 0 {
		goto U
	}
	y = w
	T = x
	z = R
	A = S
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	B = y
	C = T
X:
	bQ = m.G1
	if C != 0 {
		goto Y
	}
	aA = 1
Z:
	if aA != 0 {
		goto aa
	}
	U = B
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	aE = U
	aF = C
ad:
	V = aE
	W = aF
ae:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(v == 2) != 0 {
		goto af
	}
ag:
	bZ = m.G1
	if bZ == 0 {
		goto ah
	}
	aG = V
ai:
	h = aG
b:
	b1 = m.G1
	aH = 3145728
	if base.B2i32(b1 == 0)&base.B2i32(h&aH == aH) != 0 {
		goto aj
	}
g:
	aI = 1
	cb = m.G1
	if cb == aI {
		t = l
		u = aI
		goto a
	}
	goto I
K:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	by = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = bx
	at = bB
	au = by
	R = bA
	S = bz
	goto L
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Z
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	goto g
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	v = bI
	goto N
O:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	w = av
	x = base.B2i32(av&1074288640 == 0)
	goto P
Q:
	aw = bK
	goto R
S:
	m.StepsLeft = b - 1
	Fn5885(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		X = w
		Y = x
		Z = R
		aa = S
		ab = 0
		goto e
	}
	goto T
U:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&8192 == 0 {
		h = f
		goto b
	}
	if d == 0 {
		h = f
		goto b
	}
	if d&3 != 0 {
		h = f
		goto b
	}
	if f&1073745920 == 0 {
		h = f
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	y = f
	T = 1
	z = base.B2i32(uint32(f&532676608) < 12582912)
	A = bO
	goto V
W:
	if z != 0 {
		V = y
		W = T
		goto ae
	}
	ay = 127
	az = int32(uint32(y)>>22) & ay
	B = az
	C = base.B2i32(az != ay)
	goto X
Y:
	aA = bQ
	goto Z
aa:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(v == 1) != 0 {
		goto ak
	}
	aC = B
al:
	U = aC
	goto ab
ak:
	m.StepsLeft = b - 1
	bS = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bT = m.G1
	if bT == aB {
		X = B
		Y = C
		Z = z
		aa = A
		ab = aB
		goto e
	}
	aC = bS
	goto al
ac:
	m.StepsLeft = b - 1
	bV = Fn1926(m, U)
	a = m.M
	b = m.StepsLeft
	aD = bV + 12
	bW = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = aD
	aF = bW
	goto ad
af:
	m.StepsLeft = b - 1
	Fn5875(m, d, A, 0, W)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		X = V
		Y = W
		Z = z
		aa = A
		ab = 2
		goto e
	}
	goto ag
ah:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = b0
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = h & -3145729
	goto g
J:
	aJ = c + 16
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cd&32 != 0 {
		goto am
	}
	D = aJ
an:
	cf = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aK = cf + D - 1
	if uint32(aK) <= uint32(D) {
		goto d
	}
	E = D
	F = aK
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cg)
	aL = 1
	aM = E + aL
	aN = F - aL
	if uint32(aM) < uint32(aN) {
		E = aM
		F = aN
		goto ao
	}
	goto d
am:
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = ce
	goto an
C:
	m.StepsLeft = b - 1
	cj = Fn6102(m, c)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		t = l
		u = 2
		goto a
	}
	G = cj
	goto D
E:
	m.StepsLeft = b - 1
	Fn5938(m, c, G)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		t = G
		u = 3
		goto a
	}
	goto F
G:
	m.StepsLeft = b
	return c
s:
	q = 0
	cp = m.G1
	if cp == 2 {
		goto ap
	}
	e = c
	aP = q
	aQ = q
	ac = q
	ad = q
aq:
	cz = m.G1
	if cz == 2 {
		goto ar
	}
	H = q
as:
	cG = m.G1
	if cG == 0 {
		goto at
	}
	I = aP
	J = aQ
au:
	cH = m.G1
	if J != 0 {
		goto av
	}
	aS = 1
aw:
	if aS == 0 {
		i = I
		goto c
	}
	cI = m.G1
	aT = 0
	if base.B2i32(cI == aT)|base.B2i32(H == aT) != 0 {
		goto ax
	}
ay:
	cK = m.G1
	if cK == 0 {
		goto az
	}
	K = I
	ae = J
	L = ac
	N = ad
aA:
	cM = m.G1
	if cM == 0 {
		goto aB
	}
	O = K
	P = ae
aC:
	cN = m.G1
	if P != 0 {
		goto aD
	}
	aW = 1
aE:
	if aW != 0 {
		goto aF
	}
	af = O
aG:
	cR = m.G1
	if cR == 0 {
		goto aH
	}
	a0 = af
	a1 = P
aI:
	ag = a0
	ah = a1
aJ:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(H == 2) != 0 {
		goto aK
	}
aL:
	cW = m.G1
	if cW == 0 {
		goto aM
	}
	a2 = ag
aN:
	i = a2
c:
	cY = m.G1
	a3 = 3145728
	if base.B2i32(cY == 0)&base.B2i32(i&a3 == a3) != 0 {
		goto aO
	}
h:
	c8 = m.G1
	if c8 == 1 {
		t = aO
		u = 4
		goto a
	}
	goto d
ap:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = cu
	aP = cy
	aQ = cv
	ac = cx
	ad = cw
	goto aq
f:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = am
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ak
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	goto h
ar:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	H = cF
	goto as
at:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	I = aR
	J = base.B2i32(aR&1074288640 == 0)
	goto au
av:
	aS = cH
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5885(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ai = I
		aj = J
		ak = ac
		al = ad
		am = 0
		goto f
	}
	goto ay
az:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g&8192 == 0 {
		i = g
		goto c
	}
	if e == 0 {
		i = g
		goto c
	}
	if e&3 != 0 {
		i = g
		goto c
	}
	if g&1073745920 == 0 {
		i = g
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	K = g
	ae = 1
	L = base.B2i32(uint32(g&532676608) < 12582912)
	N = cL
	goto aA
aB:
	if L != 0 {
		ag = K
		ah = ae
		goto aJ
	}
	aU = 127
	aV = int32(uint32(K)>>22) & aU
	O = aV
	P = base.B2i32(aV != aU)
	goto aC
aD:
	aW = cN
	goto aE
aF:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(H == 1) != 0 {
		goto aP
	}
	aY = O
aQ:
	af = aY
	goto aG
aP:
	m.StepsLeft = b - 1
	cP = Fn1919(m, e)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cQ = m.G1
	if cQ == aX {
		ai = O
		aj = P
		ak = L
		al = N
		am = aX
		goto f
	}
	aY = cP
	goto aQ
aH:
	m.StepsLeft = b - 1
	cS = Fn1926(m, af)
	a = m.M
	b = m.StepsLeft
	aZ = cS + 12
	cT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = aZ
	a1 = cT
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn5875(m, e, N, 0, ah)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		ai = ag
		aj = ah
		ak = L
		al = N
		am = 2
		goto f
	}
	goto aL
aM:
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = cX
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(e))) = i & -3145729
	goto h
t:
	m.StepsLeft = b
	return c
}
func Fn6158(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ax, ay, az, aA, aB, k, aC, aD, aE, aF, aG, c, Z, aa, ab int32
	var ac, aH, aI, aJ, aK, aL, aM, aN, g, aO, l, aP, D, aQ, aR, ad int32
	var v, aS, E, ae, aT, aU, F, af, aV, aW, G, ag, aX, aY, ah, w int32
	var aZ, H, h, ai, aj, a0, ak, a1, a2, al, am, d, an, n, I, J int32
	var K, a3, x, a4, a5, a6, y, a7, ao, ap, a8, a9, L, i, ba, bb int32
	var aq, bc, j, bd, be, bf, bg, bh, z, bi, N, bj, bk, bl, bm, bn int32
	var O, bo, bp, bq, P, ar, Q, br, bs, bt, bu, bv, bw, bx, A, by int32
	var bz, o, B, R, bA, as, at, bB, bC, p, bD, C, bE, S, T, bF int32
	var au, bG, bH, e, bI, bJ, bK, bL, bM, U, bN, V, W, X, bO, bP int32
	var bQ, bR, bS, bT, Y, bU, bV, bW, av, bX, aw, bY, q, r, s, t int32
	var bZ, b0, b1, b2, b3, b4, u, b5, b6, b7 int32
	f = 0
	ax = m.G1
	if ax == 2 {
		goto k
	}
	c = l0
	Z = f
	aa = f
	ab = f
	ac = f
l:
	aH = m.G1
	if aH == 2 {
		goto m
	}
	g = f
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	d = c
	an = f
	n = Z
	I = aa
	J = ab
	K = ac
p:
	a3 = m.G1
	x = 0
	a4 = m.G1
	if base.B2i32(an&base.B2i32(a3 == x) == x)&(base.B2i32(a4 == x)|base.B2i32(g == x)) != 0 {
		goto q
	}
	y = I
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	i = y
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	j = n
v:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	z = d
z:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
	aw = z
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = aC
	Z = aD
	aa = aE
	ab = aG
	ac = aF
	goto l
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = t
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = J
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	m.StepsLeft = b
	return 0
m:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto n
o:
	l = 0
	aP = m.G0
	D = aP - 16
	if c == l {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 20 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	h = aR
d:
	ai = h + 16
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if aj&8192 != 0 {
		goto D
	}
	ak = ai
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a2 = *(*int32)(unsafe.Add(a, _consts[56]))
	al = 127
	am = int32(uint32(aj)>>22) & al
	d = h
	an = base.B2i32(am != al)
	n = ak
	I = am
	J = a1
	K = a2
	goto p
b:
	if 44799 < uint32(c) {
		goto F
	}
	ad = 8
G:
	v = int32(uint32(c) >> (uint(ad) % 32))
	if v == 0 {
		H = l
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(aS) <= uint32(v) {
		H = l
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	ae = E + 20
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if aT&1 == 0 {
		goto H
	}
	F = ae
I:
	af = int32(uint32(v) >> 9)
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(aV) <= uint32(af) {
		w = l
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aW+af<<2)))
	if G == 0 {
		w = l
		goto f
	}
	ag = G + 20
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G+16))))
	if aX&1 != 0 {
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aY
K:
	w = ah + v&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = D + 12
	if w == 0 {
		goto L
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	H = aZ
e:
	h = H
	goto d
F:
	ad = 12
	goto G
H:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	F = aU
	goto I
J:
	ah = ag
	goto K
L:
	h = 0
	goto d
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = a0
	goto E
q:
	m.StepsLeft = b - 1
	a5 = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		q = d
		r = n
		s = I
		t = 0
		goto a
	}
	y = a5
	goto r
s:
	ao = 0
	if y < ao {
		L = ao
		goto g
	}
	ap = y & 16777215
	a8 = *(*int32)(unsafe.Add(a, _consts[24]))
	if a8 <= ap {
		L = 0
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ap<<4)+uint32(_consts[26])))
	L = a9
g:
	i = L
	goto t
u:
	m.StepsLeft = b - 1
	bb = Fn5881(m, K, n, J, i)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bc = m.G1
	if bc == aq {
		q = d
		r = n
		s = i
		t = aq
		goto a
	}
	j = bb
	goto v
w:
	m.StepsLeft = b - 1
	Fn5962(m, j, d)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		q = d
		r = j
		s = i
		t = 2
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	bg = Fn6000(m, j)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		q = d
		r = j
		s = i
		t = 3
		goto a
	}
	z = bg
	goto z
A:
	N = 0
	bj = m.G1
	if bj == 2 {
		goto M
	}
	P = z
	ar = N
	Q = N
N:
	br = m.G1
	if br == 2 {
		goto O
	}
	A = N
P:
	by = m.G1
	if by == 0 {
		goto Q
	}
	B = P
	R = ar
R:
	bA = m.G1
	as = 0
	if base.B2i32(bA == as)|base.B2i32(A == as) != 0 {
		goto S
	}
	p = B
T:
	bD = m.G1
	if bD != 0 {
		goto U
	}
	C = base.B2i32(p&1 == 0)
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	T = p
X:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(A == 1) != 0 {
		goto Y
	}
Z:
	bH = m.G1
	if bH == 0 {
		goto aa
	}
	e = T
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
ad:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(A == 2) != 0 {
		goto ae
	}
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	U = e
h:
	bN = m.G1
	if bN == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = m.G1
	if bX == 1 {
		q = z
		r = j
		s = i
		t = 4
		goto a
	}
	aw = av
	goto B
M:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	bp = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = bo
	ar = bq
	Q = bp
	goto N
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = X
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = W
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	av = 0
	goto i
O:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	A = bx
	goto P
Q:
	bz = m.G0
	o = bz - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	B = o + 8 | 1
	R = o
	goto R
S:
	at = 1
	m.StepsLeft = b - 1
	bB = Fn5867(m, 18620560, B, at)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == at {
		V = B
		W = Q
		X = 0
		goto c
	}
	p = bB
	goto T
U:
	C = Q
	goto V
W:
	if C != 0 {
		e = p
		goto ab
	}
	S = *(*int32)(unsafe.Add(a, uint32(p&-2)))
	if S&255 == 14 {
		U = S
		goto h
	}
	T = S
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	au = 1
	bG = m.G1
	if bG == au {
		V = T
		W = C
		X = au
		goto c
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if e == 0 {
		goto j
	}
	if e&2 != 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bJ&31 == 20 {
		U = e
		goto h
	}
j:
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		V = e
		W = C
		X = 2
		goto c
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.G0 = R + 16
	av = U
	goto i
C:
	m.StepsLeft = b
	return aw
}
func Fn6159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bg, bh, bi, bj, bk, s, bl, bm, bn, bo, e, c, av, O, bp int32
	var bq, br, bs, bt, bu, bv, t, bw, P, bx, Q, aw, by, ax, i, bz int32
	var R, bA, bB, ay, u, bC, S, az, bD, bE, T, aA, bF, bG, U, aB int32
	var bH, bI, aC, v, bJ, V, W, j, bK, X, bL, bM, aD, w, bN, Y int32
	var aE, bO, bP, Z, aF, bQ, bR, aa, aG, bS, bT, aH, x, bU, ab, y int32
	var z, f, k, A, bV, aI, aJ, aK, ac, ad, ae, af, bW, aL, ag, bX int32
	var bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, B, C, ah, D, ai int32
	var aM, b8, l, b9, ca, cb, cc, cd, ce, cf, aj, cg, aN, ak, ch, ci int32
	var d, cj, ck, aO, n, cl, al, am, aP, cm, an, aQ, cn, aR, co, cp int32
	var aS, aT, aU, aV, cq, cr, cs, ct, cu, cv, h, cw, cx, cy, aW, cz int32
	var aX, E, o, cA, cB, aY, aZ, cC, F, cD, cE, cF, cG, cH, p, cI int32
	var cJ, cK, cL, cM, q, G, a0, ao, ap, cN, H, cO, cP, cQ, cR, cS int32
	var cT, cU, aq, cV, a1, cW, cX, I, cY, cZ, a2, a3, a4, c0, c1, a5 int32
	var c2, a6, c3, a7, a8, c4, a9, ba, c5, c6, c7, c8, c9, da, r, db int32
	var dc, dd, bb, bc, de, ar, df, J, dg, dh, di, bd, be, dj, bf, K int32
	var dk, as, at, au, dl, dm, dn, do, dp, dq, L, dr, ds, dt int32
	N = 0
	bg = m.G1
	if bg == 2 {
		goto r
	}
	e = l0
	c = l1
	av = N
	O = N
s:
	bp = m.G1
	if bp == 2 {
		goto t
	}
	t = N
u:
	bw = m.G1
	if bw != 0 {
		goto v
	}
	P = base.B2i32(c&255 == 14)
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	z = e
	f = c
	k = P
	A = O
y:
	bV = m.G1
	if bV == 0 {
		goto z
	}
	ae = z
	af = A
A:
	bW = m.G1
	aL = 0
	if base.B2i32(bW == aL)|base.B2i32(t == aL) != 0 {
		goto B
	}
	aX = ae
C:
	E = af
	o = aX
D:
	cA = m.G1
	cB = m.G1
	if cB != 0 {
		goto E
	}
	aY = base.B2i32(o != 2)
F:
	if aY != 0 {
		goto G
	}
	aZ = 1
H:
	if aZ != 0 {
		goto I
	}
	J = o
J:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(t == 2) != 0 {
		goto K
	}
	bd = J
L:
	be = 1
	dj = m.G1
	if dj != 0 {
		goto M
	}
	bf = bd<<(uint(be)%32) | be
N:
	K = bf
a:
	dk = m.G1
	if dk == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = bl
	c = bo
	av = bm
	O = bn
	goto s
b:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = au
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = as
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = at
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	m.StepsLeft = b
	return 0
t:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	t = bv
	goto u
v:
	P = av
	goto w
x:
	if P == 0 {
		goto P
	}
	ax = O
Q:
	i = 0
	bz = m.G0
	R = bz - 16
	if e == i {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA&31 != 20 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	W = bB
e:
	j = 0
	bK = m.G0
	X = bK - 16
	if c == j {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL&31 != 20 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = bM
f:
	z = base.B2i32(y == 0)
	f = y
	k = W
	A = ax
	goto y
P:
	Q = 2
	if c == 0 {
		K = Q
		goto a
	}
	if c&3 != 0 {
		K = Q
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	by = base.B2i32(aw&31 != 20)
	if aw&31 != 20 {
		K = Q
		goto a
	}
	ax = by
	goto Q
c:
	if 44799 < uint32(e) {
		goto R
	}
	ay = 8
S:
	u = int32(uint32(e) >> (uint(ay) % 32))
	if u == 0 {
		V = i
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(bC) <= uint32(u) {
		V = i
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	az = S + 20
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	if bD&1 == 0 {
		goto T
	}
	T = az
U:
	aA = int32(uint32(u) >> 9)
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bF) <= uint32(aA) {
		v = i
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = *(*int32)(unsafe.Add(a, uint32(bG+aA<<2)))
	if U == 0 {
		v = i
		goto h
	}
	aB = U + 20
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if bH&1 != 0 {
		goto V
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bI
W:
	v = aC + u&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = R + 12
	if v == 0 {
		goto X
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	V = bJ
g:
	W = V
	goto e
R:
	ay = 12
	goto S
T:
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	T = bE
	goto U
V:
	aC = aB
	goto W
X:
	W = 0
	goto e
d:
	if 44799 < uint32(c) {
		goto Y
	}
	aD = 8
Z:
	w = int32(uint32(c) >> (uint(aD) % 32))
	if w == 0 {
		ab = j
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(bN) <= uint32(w) {
		ab = j
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	aE = Y + 20
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	if bO&1 == 0 {
		goto aa
	}
	Z = aE
ab:
	aF = int32(uint32(w) >> 9)
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(bQ) <= uint32(aF) {
		x = j
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(bR+aF<<2)))
	if aa == 0 {
		x = j
		goto j
	}
	aG = aa + 20
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if bS&1 != 0 {
		goto ac
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bT
ad:
	x = aH + w&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = X + 12
	if x == 0 {
		goto ae
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x+4)))
	ab = bU
i:
	y = ab
	goto f
Y:
	aD = 12
	goto Z
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	Z = bP
	goto ab
ac:
	aH = aG
	goto ad
ae:
	y = 0
	goto f
z:
	if z != 0 {
		ac = z
		ad = A
		goto k
	}
	aI = f & 3
	if aI != 0 {
		ac = aI
		ad = A
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = base.B2i32(aJ&31 == 5)
	if aJ&31 == 5 {
		E = aK
		o = f
		goto D
	}
	ac = f
	ad = aK
k:
	ae = ac
	af = ad
	goto A
B:
	ag = 0
	bX = m.G1
	if bX == 2 {
		goto af
	}
	B = f
	C = 5
	ah = 16845851
	D = 3377
	ai = ag
	aM = ag
ag:
	b8 = m.G1
	if b8 != 0 {
		goto ah
	}
	l = 2
ai:
	b9 = m.G1
	if b9 == 2 {
		goto aj
	}
	aj = ag
ak:
	cg = m.G1
	aN = 0
	if base.B2i32(cg == aN)|base.B2i32(aj == aN) != 0 {
		goto al
	}
	d = ai
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
	an = C
	aQ = l
ao:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(aj == 1) != 0 {
		goto ap
	}
aq:
	cp = m.G1
	if cp == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cz = m.G1
	if cz == 1 {
		as = ae
		at = af
		au = 0
		goto b
	}
	aX = aW
	goto C
m:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aV
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aT
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 24
	aW = 0
	goto l
af:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 24
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = b2
	C = b3
	ah = b4
	D = b5
	ai = b6
	aM = b7
	goto ag
ah:
	l = aM
	goto ai
aj:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aj = cf
	goto ak
al:
	ak = 0
	m.StepsLeft = b - 1
	ch = Fn7115(m, B, D, ak, ak)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aS = C
		aT = l
		aU = ai
		aV = ak
		goto m
	}
	d = ch
	goto am
an:
	switch d - 2 {
	case 0, 8:
		aP = l
		goto as
	default:
	}
	if d == 0 {
		goto n
	}
	if d&3 != 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	al = l
	am = ck & 31
o:
	if am != C {
		goto at
	}
	aP = d
as:
	aW = aP
	goto l
at:
	m.StepsLeft = b - 1
	cm = Fn6300(m, D)
	a = m.M
	b = m.StepsLeft
	an = cm
	aQ = al
	goto ao
n:
	aO = 1
	n = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(n) <= 5)&(int32(base.Ui32(int32(43))>>(uint(n)%32))&aO) == 0 {
		al = n
		am = d&aO | 20
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[68])))
	al = n
	am = cl
	goto o
ap:
	m.StepsLeft = b - 1
	Fn2392(m, B, ah, an, d)
	a = m.M
	b = m.StepsLeft
	aR = 1
	co = m.G1
	if co == aR {
		aS = an
		aT = aQ
		aU = d
		aV = aR
		goto m
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aY = E
	goto F
G:
	aZ = cA
	goto H
I:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(t == 1) != 0 {
		goto au
	}
	ar = o
av:
	df = m.G1
	if df == 0 {
		goto aw
	}
	J = ar
	goto J
au:
	F = 0
	cD = m.G1
	if cD == 2 {
		goto ax
	}
	q = k
	G = f
	a0 = F
	ao = F
	ap = F
ay:
	cN = m.G1
	if cN != 0 {
		goto az
	}
	H = 2
aA:
	cO = m.G1
	if cO == 2 {
		goto aB
	}
	aq = F
aC:
	cV = m.G1
	a1 = 0
	if base.B2i32(cV == a1)|base.B2i32(aq == a1) != 0 {
		goto aD
	}
	I = ao
aE:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto aF
	}
	a2 = base.B2i32(I&-9 == 2)
aG:
	if a2 != 0 {
		goto aH
	}
	a3 = 1
aI:
	if a3 != 0 {
		goto aJ
	}
	a8 = H
aK:
	c4 = m.G1
	if c4 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bc = 1
	de = m.G1
	if de == bc {
		as = o
		at = E
		au = bc
		goto b
	}
	ar = bb
	goto av
ax:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = cI
	G = cM
	a0 = cJ
	ao = cK
	ap = cL
	goto ay
q:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = ba
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ap
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	bb = 0
	goto p
az:
	H = a0
	goto aA
aB:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aq = cU
	goto aC
aD:
	m.StepsLeft = b - 1
	cW = Fn6479(m, 1147, q, G)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		a9 = ao
		ba = 0
		goto q
	}
	I = cW
	goto aE
aF:
	a2 = ap
	goto aG
aH:
	a3 = cY
	goto aI
aJ:
	a4 = 1
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(aq == a4) != 0 {
		goto aM
	}
	a6 = q
aN:
	c3 = m.G1
	if c3 != 0 {
		goto aO
	}
	a7 = a4 - a6<<1
aP:
	a8 = a7
	goto aK
aM:
	m.StepsLeft = b - 1
	c1 = Fn1615(m, I, q, G)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	c2 = m.G1
	if c2 == a5 {
		a9 = I
		ba = a5
		goto q
	}
	a6 = c1
	goto aN
aO:
	a7 = H
	goto aP
aL:
	bb = a8
	goto p
aw:
	m.StepsLeft = b
	return ar
K:
	m.StepsLeft = b - 1
	dh = Fn5994(m, k, J)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		as = J
		at = E
		au = 2
		goto b
	}
	bd = dh
	goto L
M:
	bf = k
	goto N
O:
	m.StepsLeft = b
	return K
}
func Fn6258(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, c, s, t int32
	var H, u, v, ay, az, aA, aB, aC, aD, aE, w, aF, aG, I, x, J int32
	var aH, aI, l, aJ, K, L, j, N, n, f, O, k, aK, P, aL, aM int32
	var Q, aN, o, aO, R, aP, aQ, y, aR, S, T, U, V, W, aS, aT int32
	var z, X, aU, Y, aV, aW, p, aX, Z, A, aY, q, aZ, a0, a1, a2 int32
	var a3, g, a4, a5, a6, a7, a8, a9, r, B, C, D, E, aa, ba, bb int32
	var bc, bd, be, bf, bg, ab, bh, bi, F, bj, ac, bk, bl, ad, bm, bn int32
	var bo, bp, bq, br, bs, h, bt, bu, bv, ae, af, bw, ag, G, bx, ah int32
	var ai, aj, ak, al, am, by, bz, bA, bB, bC, bD, i, bE, bF, bG int32
	d = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	s = d
	t = d
	H = d
	u = d
	v = d
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	w = d
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
	l = H
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	L = s
	j = l
	N = u
	n = v
k:
	f = L
	O = t
	k = N
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = m.G1
	if aK == 0 {
		goto m
	}
	o = O
n:
	aO = m.G1
	R = 0
	if base.B2i32(aO == R)|base.B2i32(w == R) != 0 {
		goto o
	}
	y = o
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	S = f
	T = y
	U = j
	V = k
	W = n
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	A = S
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	ag = c
v:
	G = ag
a:
	bx = m.G1
	if bx == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = as
	s = at
	t = ax
	H = au
	u = av
	v = aw
	goto e
b:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = al
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	m.StepsLeft = b
	return 0
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	w = aE
	goto g
h:
	aG = m.G0
	I = 16
	x = aG - I
	m.G0 = x
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = J
	aH = *(*int32)(unsafe.Add(a, uint32(J+8)))
	m.StepsLeft = b - 1
	aI = Fn6941(m, aH)
	a = m.M
	b = m.StepsLeft
	m.G0 = x + I
	l = base.B2i32(base.B2i32(aI != 0) == 0)
	goto i
j:
	if l != 0 {
		S = s
		T = t
		U = l
		V = u
		W = v
		goto r
	}
	K = 0
	L = K
	j = c + 16
	N = K
	n = c + 20
	goto k
m:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&1040384 == 0 {
		goto x
	}
	if uint32(int32(uint32(P)>>13)&127) <= uint32(f) {
		G = c
		goto a
	}
	Q = j
y:
	aN = *(*int32)(unsafe.Add(a, uint32(Q+k)))
	o = aN
	goto n
x:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if aL <= f {
		G = c
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = aM
	goto y
o:
	m.StepsLeft = b - 1
	aP = Fn7129(m, o)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		ah = f
		ai = o
		aj = j
		ak = k
		al = n
		am = 0
		goto b
	}
	y = aP
	goto p
q:
	f = f + 1
	O = y
	k = k + 4
	goto l
s:
	aT = m.G0
	z = aT - 16
	m.G0 = z
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	aU = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	Y = Fn6958(m, aU)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto z
	}
	p = 0
A:
	m.G0 = z + 16
	if p&1 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aX = Fn6298(m, p)
	a = m.M
	b = m.StepsLeft
	Z = aX
C:
	A = Z
	goto t
z:
	aV = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+32)))
	p = aW
	goto A
B:
	Z = p<<8 | 14
	goto C
u:
	q = 0
	aZ = m.G1
	if aZ == 2 {
		goto D
	}
	r = c
	B = A
	C = q
	D = q
	E = 3688
	aa = q
E:
	ba = m.G1
	if ba == 2 {
		goto F
	}
	ab = q
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
	F = aa
I:
	bj = m.G1
	ac = 0
	if base.B2i32(bj == ac)|base.B2i32(ab == ac) != 0 {
		goto J
	}
	ad = r
K:
	bm = m.G1
	if bm == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = 1
	bw = m.G1
	if bw == af {
		ah = A
		ai = T
		aj = U
		ak = V
		al = W
		am = af
		goto b
	}
	ag = ae
	goto v
D:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	r = a4
	B = a5
	C = a6
	D = a7
	E = a8
	aa = a9
	goto E
M:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = F
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	ae = 0
	goto c
F:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ab = bg
	goto G
H:
	m.StepsLeft = b - 1
	bi = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	F = bi
	goto I
J:
	m.StepsLeft = b - 1
	bk = Fn2194(m, r, B, C, D, E, F)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto M
	}
	ad = bk
	goto K
L:
	ae = ad
	goto c
w:
	m.StepsLeft = b
	return G
}
func Fn6289(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, E, F, G, H, I, h, J, K, L, b, s, t, N, O, P int32
	var Q, R, S, T, u, U, V, v, i, d, W, X, j, Y, k, w int32
	var Z, aa, l, x, y, ab, ac, n, z, ad, ae, A, f, B, o, af int32
	var C, ag, ah, p, ai, e, aj, D, q, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	g = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	b = l0
	s = g
	t = g
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	u = g
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	i = s
	d = t
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	j = i
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	o = j
m:
	af = m.G1
	C = 0
	if base.B2i32(af == C)|base.B2i32(u == C) != 0 {
		goto n
	}
	p = b
o:
	ai = m.G1
	if ai == 0 {
		q = p
		goto b
	}
	e = p
a:
	aj = m.G1
	if aj != 0 {
		goto p
	}
	D = e<<4 | 15
q:
	q = D
b:
	ak = m.G1
	if ak == 0 {
		goto r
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
	b = J
	s = L
	t = K
	goto e
s:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	u = T
	goto g
h:
	V = m.G0
	v = V - 16
	m.G0 = v
	i = base.B2i32(uint32(b) < 175)
	d = v
	goto i
j:
	if i != 0 {
		q = b
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[66]))
	j = base.B2i32(uint32(X) <= uint32(b))
	goto k
l:
	if j != 0 {
		e = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	w = k + 20
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if Z&1 == 0 {
		goto t
	}
	l = w
u:
	x = 0
	y = int32(uint32(b) >> 9)
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ab) <= uint32(y) {
		f = x
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = *(*int32)(unsafe.Add(a, uint32(ac+y<<2)))
	if n == 0 {
		f = x
		goto c
	}
	z = n + 20
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if ad&1 != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae
w:
	f = A + b&511<<3 + 8
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	if f == 0 {
		e = b
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B == 0 {
		e = b
		goto a
	}
	o = B
	goto m
t:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	l = aa
	goto u
v:
	A = z
	goto w
n:
	m.StepsLeft = c - 1
	ag = Fn6285(m, o)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto s
	}
	p = ag
	goto o
p:
	D = e
	goto q
r:
	m.G0 = d + 16
	m.StepsLeft = c
	return q
}
func Fn6336(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, H, al, am, an, ao, ap, i, aq, ar, as, at, c, q, r, s int32
	var au, av, aw, ax, ay, az, aA, j, aB, I, k, aC, aD, aE, aF, aG int32
	var f, aH, aI, aJ, aK, aL, t, u, l, J, K, aM, aN, aO, aP, aQ int32
	var aR, aS, L, aT, aU, v, N, aV, aW, aX, w, x, aY, O, aZ, a0 int32
	var P, a1, a2, a3, a4, a5, a6, a7, g, a8, a9, ba, Q, bb, d, bc int32
	var R, bd, S, be, T, e, y, bf, bg, bh, bi, bj, bk, bl, bm, n int32
	var bn, bo, bp, bq, br, bs, bt, bu, U, bv, bw, bx, by, bz, bA, bB int32
	var V, bC, bD, bE, bF, bG, W, X, bH, Y, bI, z, bJ, A, Z, aa int32
	var ab, ac, ad, ae, af, ag, o, B, ah, bK, ai, bL, bM, aj, bN, bO int32
	var C, D, E, F, G, bP, bQ, bR, bS, bT, bU, p, bV, bW, bX int32
	var ak int64
	h = 0
	H = 2
	al = m.G1
	if al == H {
		goto e
	}
	c = H
	q = h
	r = h
	s = h
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	j = h
h:
	aB = m.G1
	I = 0
	if base.B2i32(aB == I)|base.B2i32(j == I) != 0 {
		goto i
	}
	d = s
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	e = q
	y = r
l:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	Y = y
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	z = Y
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	o = c
	B = e
	ah = z
r:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
	aj = o
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
b:
	bO = m.G1
	if bO == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	c = aq
	q = ar
	r = at
	s = as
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
	p = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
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
	j = aA
	goto h
i:
	k = 0
	aC = m.G1
	if aC == 2 {
		goto w
	}
	t = k
	u = 16
	l = 18007040
	J = k
	K = k
x:
	aM = m.G1
	if aM == 2 {
		goto y
	}
	L = k
z:
	aT = m.G1
	if aT == 0 {
		goto A
	}
	w = J
	x = K
B:
	aY = m.G1
	O = 0
	if base.B2i32(aY == O)|base.B2i32(L == O) != 0 {
		goto C
	}
	P = l
D:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bb = m.G1
	if bb == 1 {
		C = c
		D = q
		E = r
		F = s
		G = 0
		goto a
	}
	d = Q
	goto j
w:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = aH
	u = aI
	l = aJ
	J = aL
	K = aK
	goto x
F:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	Q = 0
	goto c
y:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	L = aS
	goto z
A:
	aU = m.G0
	v = aU - 16
	m.G0 = v
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = N
	aV = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+328)))
	w = aX
	x = v
	goto B
C:
	m.StepsLeft = b - 1
	aZ = Fn2826(m, w, t, u, l)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto F
	}
	P = aZ
	goto D
E:
	m.G0 = x + 16
	Q = P
	goto c
k:
	R = d + 20
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	S = bd & 1
	if S != 0 {
		goto G
	}
	be = *(*int32)(unsafe.Add(a, uint32(R)))
	T = be
H:
	e = T
	y = S
	goto l
G:
	T = R
	goto H
m:
	bg = m.G1
	if bg == 2 {
		goto I
	}
	n = d
J:
	bn = m.G1
	bo = m.G1
	if bo == 2 {
		goto K
	}
	U = 0
L:
	if base.B2i32(bn == 0)|base.B2i32(U == 0) != 0 {
		goto M
	}
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	bH = m.G1
	if bH == X {
		C = c
		D = e
		E = y
		F = d
		G = X
		goto a
	}
	Y = W
	goto n
I:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	n = bm
	goto J
P:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + V
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = n
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + V
	W = 0
	goto d
K:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	U = bu
	goto L
M:
	m.StepsLeft = b - 1
	Fn4984(m, n)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto P
	}
	goto N
O:
	W = n
	goto d
o:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	z = base.B2i32(c <= 0)
	goto p
q:
	if z != 0 {
		goto b
	}
	A = 2
	Z = 3
	aa = int32(uint32(c) >> (uint(Z) % 32))
	ab = int32(uint32(int32(uint32(c)>>(uint(A)%32))|c|aa)>>(uint(A)%32)) | aa
	ac = 4
	ad = int32(uint32(ab)>>(uint(ac)%32)) | ab
	ae = int32(uint32(ad)>>8) | ad
	af = int32(uint32(ae) >> 16)
	ag = (af|ae)<<(uint(A)%32) + ac
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	o = ag << (uint(Z) % 32)
	B = e + 12
	ah = af
	goto r
s:
	ai = 1
	m.StepsLeft = b - 1
	bL = Fn2827(m, ai, o)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == ai {
		C = o
		D = B
		E = ah
		F = d
		G = 2
		goto a
	}
	aj = bL
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(B))) = aj
	goto b
v:
	m.StepsLeft = b
	return d
}
func Fn6370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, I, J, K, L, h, N, O, P, Q, i, c, f, r, R int32
	var S, T, U, V, W, X, p, Y, d, Z, aa, s, t, u, j, k int32
	var ab, q, v, ac, w, ad, ae, af, x, y, ag, e, z, A, B, C int32
	var l, n, ah, D, ai, aj, E, F, G, ak, al, am, an, ao, ap, o int32
	var aq, ar, as int32
	var at, au int64
	g = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	i = l0
	c = l1
	f = g
	r = g
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	p = g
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
	u = g
	j = f
	k = d
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
l:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(p == w) != 0 {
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
	l = j
	n = k
a:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	aj = m.G1
	if aj == 0 {
		goto t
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
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = N
	c = O
	f = Q
	r = P
	goto d
b:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = G
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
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
	p = X
	goto f
g:
	d = r
	goto h
i:
	if d != 0 {
		l = f
		n = d
		goto a
	}
	if c&3 != 0 {
		l = f
		n = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 != 12 {
		l = f
		n = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = s & -2
	u = t
	j = s
	k = t
	goto j
k:
	q = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18007488 {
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
	Fn2371(m, k, 18007488)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		E = j
		F = k
		G = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	x = c + 20
	y = 0
	if j&1 == y {
		goto v
	}
	e = x
w:
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	if at == 0 {
		goto x
	}
	C = y
y:
	m.StepsLeft = b
	return C
v:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	e = ag
	goto w
x:
	z = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = z
	au = *(*int64)(unsafe.Add(a, uint32(i+32)))
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	A = z + 208
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	C = 6
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = B
	goto A
r:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16782005)
	a = m.M
	b = m.StepsLeft
	D = 1
	ai = m.G1
	if ai == D {
		E = l
		F = n
		G = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6376(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, g, ah, ai, aj, ak, h, D, E, F, al int32
	var am, an, ao, ap, aq, ar, p, as, at, G, H, I, J, au, K, q int32
	var c, d, av, aw, ax, L, N, ay, az, r, aA, O, s, aB, P, Q int32
	var aC, aD, t, aE, aF, aG, aH, aI, u, v, aJ, i, aK, aL, aM, aN int32
	var aO, j, aP, aQ, aR, aS, k, R, S, w, aT, aU, aV, aW, aX, aY int32
	var aZ, x, a0, a1, T, a2, l, e, a3, U, y, a4, a5, z, a6, A int32
	var a7, a8, B, a9, C, ba, bb, bc, V, W, X, bd, be, bf, bg, bh int32
	var bi, n, bj, bk, bl, Y, bm, bn, bo, Z, aa, ab, bp, bq, br, bs int32
	var bt, bu, o, bv, bw, bx int32
	_ = ba
	f = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	h = l0
	D = f
	E = f
	F = f
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	p = f
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	q = D
	c = E
	d = F
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	s = q
m:
	aB = m.G1
	P = 0
	if base.B2i32(aB == P)|base.B2i32(p == P) != 0 {
		goto n
	}
	t = s
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	v = c
q:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
a:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ah
	D = ak
	E = ai
	F = aj
	goto g
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ab
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	m.StepsLeft = b
	return 0
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	p = ar
	goto i
j:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(at+8)))
	H = *(*int32)(unsafe.Add(a, uint32(G+28)))
	I = *(*int32)(unsafe.Add(a, uint32(H+180)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J&8192 != 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(I+12)))
	K = au
u:
	q = K
	c = G
	d = H
	goto k
t:
	K = int32(uint32(J)>>15) & 127
	goto u
l:
	if q == 0 {
		goto v
	}
	N = d + 160
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	az = ay & 127
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(az)
	r = c + 16
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aA | 2
	O = r
w:
	s = O
	goto m
v:
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+20)))
	L = aw & (ax ^ -1)
	if L != 0 {
		O = L
		goto w
	}
	goto a
n:
	Q = 1
	m.StepsLeft = b - 1
	aC = Fn6366(m, d, Q)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == Q {
		Z = s
		aa = c
		ab = 0
		goto b
	}
	t = aC
	goto o
p:
	if t == 0 {
		goto x
	}
y:
	aH = *(*int32)(unsafe.Add(a, uint32(d+248)))
	if aH != 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+244)))
	u = aI
A:
	if u == 2 {
		goto a
	}
	v = u
	goto q
x:
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aF&(aG^-1)&10 == 0 {
		goto a
	}
	goto y
z:
	u = 2
	goto A
r:
	i = 0
	aK = m.G1
	if aK == 2 {
		goto B
	}
	k = v
	R = i
	S = i
	w = i
C:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	x = i
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	l = R
	e = S
G:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(x == U) != 0 {
		goto H
	}
	z = l
I:
	a6 = m.G1
	if a6 != 0 {
		goto J
	}
	A = base.B2i32(z != 10)
K:
	a7 = m.G1
	if a7 == 0 {
		goto L
	}
	B = z
M:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(x == 1) != 0 {
		goto N
	}
c:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	bm = m.G1
	if bm == Y {
		Z = t
		aa = v
		ab = Y
		goto b
	}
	goto a
B:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = aP
	R = aS
	S = aQ
	w = aR
	goto C
e:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = X
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(n))) = k
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	goto d
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	x = aZ
	goto E
F:
	a1 = m.G0
	T = a1 - 16
	m.G0 = T
	a2 = *(*int32)(unsafe.Add(a, _consts[69]))
	l = a2
	e = T
	goto G
H:
	y = 0
	m.StepsLeft = b - 1
	a4 = Fn7115(m, k, l, y, y)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		V = l
		W = w
		X = y
		goto e
	}
	z = a4
	goto I
J:
	A = w
	goto K
L:
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	a8 = *(*int32)(unsafe.Add(a, _consts[70]))
	B = a8
	goto M
N:
	C = 1
	m.StepsLeft = b - 1
	ba = Fn6978(m, k, B, C, e)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == C {
		V = B
		W = A
		X = C
		goto e
	}
	goto c
O:
	m.G0 = e + 16
	goto d
s:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(h+8))) = uint8(bo)
	m.StepsLeft = b
	return 2
}
func Fn6385(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, J, K, L, N, O, k, P, Q, R, S, c, A, f, g, T int32
	var U, V, W, X, Y, Z, l, aa, ab, q, r, d, ac, ad, B, C int32
	var D, h, i, ae, s, E, af, F, ag, ah, ai, G, aj, H, t, u int32
	var ak, al, I, am, v, an, j, n, o, ao, ap, aq, w, x, y, z int32
	var ar, as, at, au, av, aw, p, ax, ay, az int32
	e = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	A = e
	f = e
	g = e
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	l = e
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	r = e
	d = A
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	D = r
	h = f
	i = g
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
l:
	af = m.G1
	F = 0
	if base.B2i32(af == F)|base.B2i32(l == F) != 0 {
		goto m
	}
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	u = c
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	v = u
t:
	an = m.G1
	if an == 0 {
		goto u
	}
	j = v
	n = h
	o = i
a:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	aq = m.G1
	if aq == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c = P
	A = Q
	f = S
	g = R
	goto d
b:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = z
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 16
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
	ab = m.G0
	q = ab - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	r = base.B2i32(c == 0)
	d = q
	goto h
i:
	if r != 0 {
		j = c
		n = f
		o = g
		goto a
	}
	if c&3 != 0 {
		j = c
		n = f
		o = g
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad&31 != 12 {
		j = c
		n = f
		o = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+16)))
	C = B & -2
	D = C
	h = C
	i = B
	goto j
k:
	s = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18007488 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if E != 0 {
		s = E
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, h, 18007488)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		w = c
		x = h
		y = i
		z = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = c + 20
	if i&1 != 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aj
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	u = t
	goto r
z:
	H = G
	goto A
s:
	m.StepsLeft = b - 1
	al = Fn6372(m, d, 0)
	a = m.M
	b = m.StepsLeft
	I = 1
	am = m.G1
	if am == I {
		w = u
		x = h
		y = i
		z = I
		goto b
	}
	v = al
	goto t
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return v
v:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16782005)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		w = j
		x = n
		y = o
		z = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6407(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, f, C, D int32
	var E, F, G, ak, al, am, an, ao, ap, aq, h, ar, as, p, at, au int32
	var H, q, av, aw, r, i, s, j, t, u, I, ax, J, ay, K, L int32
	var az, aA, aB, aC, aD, v, aE, aF, aG, w, x, N, aH, aI, aJ, aK int32
	var aL, aM, aN, O, aO, aP, k, aQ, l, n, aR, P, aS, aT, Q, aU int32
	var aV, aW, aX, aY, aZ, a0, y, a1, a2, a3, R, a4, S, a5, g, a6 int32
	var a7, T, U, a8, a9, V, ba, W, bb, z, bc, X, bd, be, bf, A int32
	var B, bg, bh, bi, bj, bk, bl, e, bm, bn, bo int32
	var bp, Y, bq, o int64
	c = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	f = l0
	C = c
	D = c
	E = c
	F = c
	G = c
	Y = 0
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	h = c
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	i = C
	s = D
	j = E
	t = F
	u = G
	I = c
	o = Y
i:
	ax = m.G1
	J = 0
	if I&base.B2i32(ax == J) == J {
		goto j
	}
	g = i
k:
	a6 = m.G1
	a7 = m.G1
	if a7 != 0 {
		goto l
	}
	T = base.B2i32(o == 0)
m:
	if T != 0 {
		goto n
	}
	U = 1
o:
	if U != 0 {
		goto p
	}
	z = g
q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
a:
	be = m.G1
	if be == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = ae
	C = aj
	D = af
	E = ag
	F = ah
	G = ai
	Y = bp
	goto e
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = B
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 32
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
	h = aq
	goto g
h:
	as = m.G0
	p = as - 16
	m.G0 = p
	bq = *(*int64)(unsafe.Add(a, uint32(f+32)))
	at = *(*int32)(unsafe.Add(a, uint32(f+24)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = H
	q = *(*int32)(unsafe.Add(a, uint32(H+28)))
	av = *(*int32)(unsafe.Add(a, uint32(q+248)))
	if av != 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q+244)))
	r = aw
u:
	i = q
	s = p
	j = r
	t = at
	u = au
	I = base.B2i32(r == 2)
	o = bq
	goto i
t:
	r = 2
	goto u
j:
	ay = m.G1
	K = 0
	if base.B2i32(ay == K)|base.B2i32(h == K) != 0 {
		goto v
	}
	S = i
w:
	a5 = m.G1
	if a5 == 0 {
		goto a
	}
	g = S
	goto k
v:
	L = 0
	az = m.G1
	if az == 2 {
		goto x
	}
	w = j
	x = u
	N = L
y:
	aH = m.G1
	if aH == 2 {
		goto z
	}
	O = L
A:
	aO = m.G1
	if aO == 0 {
		goto B
	}
	l = x
	n = N
C:
	aR = m.G1
	P = 0
	if base.B2i32(aR == P)|base.B2i32(O == P) != 0 {
		goto D
	}
	Q = l
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		A = i
		B = 0
		goto b
	}
	S = R
	goto w
x:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = aE
	x = aF
	N = aG
	goto y
G:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	R = 0
	goto c
z:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	O = aN
	goto A
B:
	aP = m.G0
	k = aP - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	aQ = *(*int32)(unsafe.Add(a, _consts[71]))
	l = aQ
	n = k
	goto C
D:
	m.StepsLeft = b - 1
	aS = Fn6978(m, w, l, 2, n)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto G
	}
	Q = aS
	goto E
F:
	m.G0 = n + 16
	R = Q
	goto c
l:
	T = j
	goto m
n:
	U = a6
	goto o
p:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	W = g
I:
	bb = m.G1
	if bb == 0 {
		goto a
	}
	z = W
	goto q
H:
	m.StepsLeft = b - 1
	a9 = Fn6439(m, g, o, 2)
	a = m.M
	b = m.StepsLeft
	V = 1
	ba = m.G1
	if ba == V {
		A = g
		B = V
		goto b
	}
	W = a9
	goto I
r:
	X = 1
	m.StepsLeft = b - 1
	Fn6437(m, z, X)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == X {
		A = z
		B = 2
		goto b
	}
	goto a
s:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(f+40))) = uint8(bf)
	m.G0 = s + 16
	m.StepsLeft = b
	return 2
}
func Fn6469(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ao, ap, aq, ar, as, j, at, au, av, aw, e, A, B, k, ax int32
	var ay, az, aA, aB, aC, aD, l, aE, N, n, aF, aG, aH, aI, aJ, o int32
	var aK, aL, aM, aN, d, f, h, O, aO, aP, aQ, aR, aS, aT, aU, C int32
	var aV, g, aW, aX, P, Q, R, p, q, aY, D, S, aZ, T, a0, a1 int32
	var a2, U, a3, V, r, s, a4, a5, E, a6, W, a7, a8, X, Y, Z int32
	var aa, a9, ba, bb, bc, bd, be, t, bf, bg, bh, ab, bi, c, bj, bk int32
	var ac, u, bl, bm, ad, bn, ae, v, w, bo, bp, x, bq, af, br, ag int32
	var bs, F, G, ah, bt, ai, aj, ak, al, am, bu, bv, y, bw, bx, by int32
	var an, bz, H, I, J, K, L, bA, bB, bC, bD, bE, bF, z, bG, bH int32
	var bI int32
	i = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	e = l0
	A = i
	B = i
	k = i
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	l = i
h:
	aE = m.G1
	N = 0
	if base.B2i32(aE == N)|base.B2i32(l == N) != 0 {
		goto i
	}
	c = A
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	u = B
l:
	bl = m.G1
	if bl == 0 {
		goto m
	}
	v = u
	w = k
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	x = w
p:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
r:
	ag = x
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	ai = c
	aj = v
u:
	ak = ai
	al = aj
	am = ag
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	y = e
x:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	an = y
B:
	bz = m.G1
	if bz == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = at
	A = aw
	B = au
	k = av
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = L
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(z))) = H
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = K
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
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
	l = aD
	goto h
i:
	n = 0
	aF = m.G1
	if aF == 2 {
		goto D
	}
	d = e
	f = 18012304
	h = n
	O = n
E:
	aO = m.G1
	if aO == 2 {
		goto F
	}
	C = n
G:
	aV = m.G1
	if aV != 0 {
		goto H
	}
	g = base.B2i32(d == 0)
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	R = n
	p = h
	q = g
K:
	aY = m.G1
	if aY == 0 {
		goto L
	}
M:
	aZ = m.G1
	T = 0
	if base.B2i32(aZ == T)|base.B2i32(C == T) != 0 {
		goto N
	}
O:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
Q:
	a2 = m.G1
	if a2 == 0 {
		goto R
	}
	r = p
	s = q
b:
	a4 = m.G1
	if a4 == 0 {
		goto S
	}
	E = f
T:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(C == 1) != 0 {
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
c:
	bi = m.G1
	if bi == 1 {
		H = e
		I = A
		J = B
		K = k
		L = 0
		goto a
	}
	c = ab
	goto j
D:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = aK
	f = aL
	h = aN
	O = aM
	goto E
d:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = aa
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	ab = 0
	goto c
F:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	C = aU
	goto G
H:
	g = O
	goto I
J:
	if g != 0 {
		r = h
		s = g
		goto b
	}
	if d&3 != 0 {
		r = h
		s = g
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&31 != 12 {
		r = h
		s = g
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Q = P & -2
	R = Q
	p = P
	q = Q
	goto K
L:
	D = R
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == D {
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if S != 0 {
		D = S
		goto X
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn2371(m, q, f)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		X = f
		Y = p
		Z = q
		aa = 0
		goto d
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	U = d + 20
	if p&1 != 0 {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a3
Z:
	ab = V
	goto c
Y:
	V = U
	goto Z
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	E = a5
	goto T
U:
	m.StepsLeft = b - 1
	Fn2372(m, d, E)
	a = m.M
	b = m.StepsLeft
	W = 1
	a7 = m.G1
	if a7 == W {
		X = E
		Y = r
		Z = s
		aa = W
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+160))))
	ac = 3
	u = base.B2i32(bk&ac == ac)
	goto l
m:
	if u != 0 {
		ak = c
		al = u
		am = k
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ad = bm + 16
	bn = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bn | 2
	ae = *(*int32)(unsafe.Add(a, uint32(c+192)))
	v = ae
	w = base.B2i32(ae == 0)
	goto n
o:
	if w != 0 {
		ag = w
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+196)))
	x = bp
	goto p
q:
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	af = 1
	br = m.G1
	if br == af {
		H = e
		I = c
		J = v
		K = x
		L = af
		goto a
	}
	goto r
t:
	F = c + 160
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ah = 1
	if uint32(G&3-ah) <= uint32(ah) {
		goto aa
	}
ab:
	if e&-3 != 0 {
		an = e
		goto B
	}
	ai = F
	aj = G
	goto u
aa:
	bt = G & 252
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bt)
	goto ab
w:
	bv = *(*int32)(unsafe.Add(a, _consts[72]))
	y = bv
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, y, 16882543, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		H = y
		I = ak
		J = al
		K = am
		L = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b
	return an
}
func Fn6488(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, H, I, J, l, K, L, N, O, P, n int32
	var Q, R, o, p, S, T, U, V, W, X, Y, g, Z, aa, h, q int32
	var r, s, t, ab, i, ac, j, c, ad, ae, d, af, u, v, ag, ah int32
	var e, ai, w, aj, k, ak, x, al, am, y, z, A, an, ao, ap, aq int32
	var ar, as, B, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	f = 0
	C = m.G1
	D = m.G1
	if D == 2 {
		goto d
	}
	l = 0
e:
	if base.B2i32(C == f)|base.B2i32(l == 0) != 0 {
		goto f
	}
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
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
	l = J
	goto e
f:
	K = m.G1
	if K == 2 {
		goto j
	}
	o = 0
	p = f
k:
	S = m.G1
	if S == 2 {
		goto l
	}
	g = f
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	j = o
	c = p
o:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	d = j
q:
	af = m.G1
	u = 0
	if base.B2i32(af == u)|base.B2i32(g == u) != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	e = d
u:
	ai = m.G1
	if ai == 0 {
		goto v
	}
	k = c
w:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	am = m.G1
	if am == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = R
	p = Q
	goto k
a:
	aw = m.G1
	if aw == 1 {
		goto i
	}
	goto g
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(B))) = z
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 8
	goto a
l:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	g = Y
	goto m
n:
	aa = m.G0
	h = aa - 16
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, _consts[29]))
	if q != 0 {
		i = q
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if t == s {
		i = s
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t+12)))
	i = ab
c:
	ac = *(*int32)(unsafe.Add(a, uint32(i+168)))
	j = h
	c = base.B2i32(ac != 1)
	goto o
p:
	if c != 0 {
		e = j
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, _consts[72]))
	d = ae
	goto q
r:
	v = 0
	m.StepsLeft = b - 1
	Fn2345(m, d, 16816179, v)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		y = d
		z = c
		A = v
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	aj = *(*int32)(unsafe.Add(a, uint32(w+28)))
	k = aj
	goto w
x:
	m.StepsLeft = b - 1
	Fn6437(m, k, 3)
	a = m.M
	b = m.StepsLeft
	x = 1
	al = m.G1
	if al == x {
		y = e
		z = k
		A = x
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
func Fn6573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, ak, al, am, an, ao, F, ap, aq, ar, c, z, G, as, at, au int32
	var av, aw, ax, ay, f, az, T, aA, aB, d, aC, h, aD, H, i, aE int32
	var U, aF, V, aG, aH, j, aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ int32
	var aR, e, l, n, W, X, aS, aT, aU, aV, aW, aX, aY, A, aZ, a0 int32
	var Y, g, o, a1, a2, Z, aa, I, p, q, a3, B, J, K, a4, ab int32
	var a5, a6, ac, a7, ad, a8, C, a9, r, s, t, ba, ae, bb, bc, af int32
	var ag, ah, bd, be, bf, L, bg, bh, bi, N, O, P, Q, bj, bk, bl int32
	var bm, bn, bo, u, bp, bq, br, ai, bs, v, bt, aj, bu, bv, D, bw int32
	var bx, by, bz, E, bA, bB, bC, w, x, y, bD, bE, bF, bG, bH, bI int32
	var R, bJ, bK, bL int32
	S = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	c = l0
	z = l1
	G = S
h:
	as = m.G1
	if as == 2 {
		goto i
	}
	f = S
j:
	az = m.G1
	T = 0
	if base.B2i32(az == T)|base.B2i32(f == T) != 0 {
		goto k
	}
	d = z
l:
	aC = m.G1
	if aC != 0 {
		goto m
	}
	h = base.B2i32(c == 0)
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	i = h
p:
	aE = m.G1
	if i != 0 {
		goto q
	}
	U = 1
r:
	if U != 0 {
		goto s
	}
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	v = i
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	D = v
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
b:
	bz = m.G1
	if bz == 0 {
		goto B
	}
	E = D
c:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = ap
	z = ar
	G = aq
	goto h
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = y
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = x
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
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
	f = ay
	goto j
k:
	m.StepsLeft = b - 1
	aA = Fn6579(m, z)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		w = z
		x = G
		y = 0
		goto a
	}
	d = aA
	goto l
m:
	h = G
	goto n
o:
	if h != 0 {
		E = h
		goto c
	}
	if c&3 != 0 {
		E = h
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&2048 != 0 {
		E = H
		goto c
	}
	i = base.B2i32(H&16415 != 16389)
	goto p
q:
	U = aE
	goto r
s:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	goto t
F:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	aG = m.G1
	if aG == V {
		w = d
		x = i
		y = V
		goto a
	}
	goto G
u:
	j = 0
	aI = m.G1
	if aI == 2 {
		goto H
	}
	e = c
	l = j
	n = j
	W = j
	X = j
I:
	aS = m.G1
	if aS == 2 {
		goto J
	}
	A = j
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
	g = W
	o = X
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
	I = l
	p = n
	q = g
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	K = I
Q:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(A == ab) != 0 {
		goto R
	}
S:
	a6 = m.G1
	if a6 == 0 {
		goto T
	}
	ac = K
U:
	a7 = m.G1
	if a7 == 0 {
		goto V
	}
	r = ac
	s = p
	t = q
d:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(A == 1) != 0 {
		goto W
	}
X:
	bc = m.G1
	if bc == 0 {
		goto Y
	}
	af = r
	ag = s
	ah = t
Z:
	bd = m.G1
	if bd == 0 {
		goto aa
	}
	L = af
ab:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(A == 2) != 0 {
		goto ac
	}
ad:
	bi = m.G1
	if bi == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bs = m.G1
	if bs == 1 {
		w = d
		x = i
		y = 2
		goto a
	}
	v = ai
	goto v
H:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = aN
	l = aO
	n = aR
	W = aP
	X = aQ
	goto I
e:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
	ai = 0
	goto f
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	A = aY
	goto K
L:
	a0 = m.G0
	Y = a0 - 16
	m.G0 = Y
	g = base.B2i32(e == 0)
	o = Y
	goto M
N:
	if g != 0 {
		r = l
		s = n
		t = g
		goto d
	}
	if e&3 != 0 {
		r = l
		s = n
		t = g
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2&31 != 12 {
		r = l
		s = n
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aa = Z & -2
	I = aa
	p = Z
	q = aa
	goto O
P:
	B = I
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 18008752 {
		ac = B
		goto U
	}
	J = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if J != 0 {
		B = J
		goto af
	}
	K = J
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2371(m, q, 18008752)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		N = K
		O = p
		P = q
		Q = 0
		goto e
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ad = e + 20
	if p&1 == 0 {
		goto ag
	}
	C = ad
ah:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(C+28))))
	if a9&14336 == 6144 {
		af = C
		ag = p
		ah = q
		goto Z
	}
	m.G0 = o + 16
	ai = C
	goto f
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	C = a8
	goto ah
W:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16859712)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bb = m.G1
	if bb == ae {
		N = r
		O = s
		P = t
		Q = ae
		goto e
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	bf = Fn4410(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	L = be
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, L, 16958983, o)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		N = L
		O = ag
		P = ah
		Q = 2
		goto e
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(v+20))) = 2
	*(*int32)(unsafe.Add(a, uint32(v+16))) = d
	aj = v + 28
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	bv = bu&34815 | 4096
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(bv)
	D = base.B2i32(d == 0)
	goto x
y:
	if D != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn2819(m, c, d)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		w = d
		x = D
		y = 3
		goto a
	}
	goto b
B:
	m.StepsLeft = b
	return c
C:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		w = d
		x = E
		y = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6693(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, C, D, E, F, G, e, H, I, J, K, L, N, c, p, i int32
	var q, r, s, O, P, Q, R, S, T, U, t, V, W, X, Y, u int32
	var v, Z, j, w, k, aa, x, y, h, g, l, z, ab, ac, ad, n int32
	var ae, A, af, ag, ah, ai, o, B, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, f, at, au, av int32
	d = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	c = l0
	p = d
	i = d
	q = d
	r = d
	s = d
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	t = d
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	j = p
	w = i
	k = s
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	x = j
	y = w
	h = r
i:
	g = x
	l = y
	z = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = m.G1
	if ab == 0 {
		goto k
	}
	n = z
l:
	ae = m.G1
	A = 0
	if base.B2i32(ae == A)|base.B2i32(t == A) != 0 {
		goto m
	}
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
a:
	ak = m.G1
	if ak == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 24
	G = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = H
	p = N
	i = I
	q = J
	r = K
	s = L
	goto c
r:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 24
	m.StepsLeft = b
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	t = U
	goto e
f:
	W = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if W != 0 {
		goto s
	}
	u = i
t:
	v = c + 60
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	j = base.B2i32(Z <= 0)
	w = u
	k = v
	goto g
s:
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn2967(m, X)
	a = m.M
	b = m.StepsLeft
	u = Y
	goto t
h:
	if j != 0 {
		goto a
	}
	x = 16
	y = 0
	h = c + 48
	goto i
k:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+g-16)))
	n = ad
	goto l
m:
	m.StepsLeft = b - 1
	Fn6694(m, n)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto r
	}
	goto n
o:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+g-12)))
	m.StepsLeft = b - 1
	Fn2967(m, ai)
	a = m.M
	b = m.StepsLeft
	o = l + 1
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = base.B2i32(o < B)
	if o < B {
		g = g + 24
		l = o
		z = aj
		goto j
	}
	goto a
p:
	al = *(*int32)(unsafe.Add(a, uint32(c+32)))
	m.StepsLeft = b - 1
	Fn2967(m, al)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(c+48)))
	m.StepsLeft = b - 1
	Fn2967(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn6741(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, J, K, L, N, O, t, P, Q, R, c, h, y, S, T, U int32
	var V, W, X, Y, i, Z, d, aa, ab, z, A, B, e, f, ac, u int32
	var C, ad, D, ae, af, ag, E, ah, n, o, ai, aj, F, ak, v, al int32
	var g, j, k, am, an, ao, G, H, I, ap, aq, w, ar, as, at, p int32
	var q, r, s, au, av, aw, ax, ay, az, x, aA, aB, aC int32
	l = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	h = l
	y = l
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	i = l
f:
	Z = m.G1
	if Z != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	B = l
	e = h
	f = d
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
l:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(i == D) != 0 {
		goto m
	}
n:
	af = m.G1
	if af == 0 {
		goto o
	}
p:
	ag = m.G1
	if ag == 0 {
		goto q
	}
	o = c
r:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	v = o
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	g = v
	j = e
	k = f
b:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
	}
	G = g
	H = j
	I = k
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	w = G
A:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	at = m.G1
	if at == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	R = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = P
	h = R
	y = Q
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = s
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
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
	i = Y
	goto f
g:
	d = y
	goto h
i:
	if d != 0 {
		g = c
		j = h
		k = d
		goto b
	}
	if c&3 != 0 {
		g = c
		j = h
		k = d
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&31 != 12 {
		g = c
		j = h
		k = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = z & -2
	B = A
	e = z
	f = A
	goto j
k:
	u = B
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 18010928 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if C != 0 {
		u = C
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, f, 18010928)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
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
	E = c + 20
	if e&1 == 0 {
		goto F
	}
	n = E
G:
	if n == 0 {
		G = n
		H = e
		I = f
		goto y
	}
	o = n
	goto r
F:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	n = ah
	goto G
s:
	m.StepsLeft = b - 1
	aj = Fn6704(m, o)
	a = m.M
	b = m.StepsLeft
	F = 1
	ak = m.G1
	if ak == F {
		p = o
		q = e
		r = f
		s = F
		goto a
	}
	v = aj
	goto t
u:
	m.StepsLeft = b
	return v
v:
	m.StepsLeft = b - 1
	Fn2372(m, g, 16783022)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		p = g
		q = j
		r = k
		s = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aq
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, w, 16816364, 0)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		p = w
		q = H
		r = I
		s = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	a := m.M
	var c, d, e, N, O, P, l, u, Q, v, R, w, S, n, x, T int32
	var y, U, z, V, o, A, W, B, X, C, Y, p, D, E, q, f int32
	var g, h, Z, aa, ab, r, F, ac, G, ad, H, ae, s, I, af, J int32
	var ag, K, ah, i, j, k, ai, aj, ak, t, L int32
	if 0 <= l3 {
		goto b
	}
	i = l0
	j = l1
	k = l2
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ai)
	t = 1
	L = i + t
	if uint32(L) < uint32(l0+l4) {
		i = L
		j = j + t
		k = k + t
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	if l3 != 0 {
		goto d
	}
	f = l0
	g = l1
	h = l2
e:
	if l6 == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if uint32(l6) < 8 {
		goto a
	}
	r = 4
	F = f + r
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	G = g + r
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	H = h + r
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	*(*int32)(unsafe.Add(a, uint32(H))) = ac
	if l6 != 12 {
		goto a
	}
	s = 8
	I = f + s
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	J = g + s
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ag
	K = h + s
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	*(*int32)(unsafe.Add(a, uint32(K))) = af
	m.StepsLeft = b
	return
d:
	c = l0
	d = l1
	e = l2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	l = 4
	u = c + l
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	v = d + l
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	w = e + l
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	n = 8
	x = c + n
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	y = d + n
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	z = e + n
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	*(*int32)(unsafe.Add(a, uint32(z))) = T
	o = 12
	A = c + o
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	B = d + o
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = X
	C = e + o
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(C))) = W
	p = 16
	D = e + p
	E = d + p
	q = c + p
	if uint32(q) < uint32(l0+l5) {
		c = q
		d = E
		e = D
		goto f
	}
	f = q
	g = E
	h = D
	goto e
}
func Fn6782(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aV, aW, aX, aY, aZ, E, a0, a1, a2, i, e, aj, a3, a4, a5 int32
	var a6, a7, a8, a9, j, ba, bb, ak, c, bc, k, bd, al, t, be, bf int32
	var bg, bh, bi, l, bj, bk, bl, bm, bn, F, u, am, G, an, bo, bp int32
	var bq, br, bs, bt, bu, H, bv, ao, I, J, K, bw, ap, bx, by, f int32
	var bz, aq, bA, bB, ar, L, bC, as, bD, bE, at, au, av, bF, bG, bH int32
	var bI, bJ, bK, n, bL, bM, bN, aw, bO, N, bP, O, P, bQ, o, bR int32
	var v, bS, bT, bU, bV, bW, p, bX, bY, bZ, b0, b1, Q, w, ax, R int32
	var ay, b2, b3, b4, b5, b6, b7, b8, S, b9, az, T, U, V, ca, aA int32
	var cb, cc, g, cd, aB, ce, cf, aC, W, cg, aD, ch, ci, aE, aF, aG int32
	var cj, ck, cl, cm, cn, co, q, cp, cq, cr, aH, aI, cs, X, ct, x int32
	var y, cu, cv, z, cw, cx, cy, cz, cA, r, cB, cC, cD, cE, cF, Y int32
	var A, aJ, Z, aK, cG, cH, cI, cJ, cK, cL, cM, aa, cN, aL, ab, ac int32
	var ad, cO, aM, cP, cQ, h, cR, aN, cS, cT, aO, ae, cU, aP, cV, cW int32
	var aQ, aR, aS, cX, cY, cZ, c0, c1, c2, s, c3, c4, c5, aT, c6, aU int32
	var af, d, c7, ag, c8, c9, da, db, dc, B, C, D, dd, de, df, dg int32
	var dh, di, ah, dj, dk, dl int32
	ai = 0
	aV = m.G1
	if aV == 2 {
		goto j
	}
	i = l0
	e = l1
	aj = ai
k:
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	j = ai
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	c = aj
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	k = i
q:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(j == al) != 0 {
		goto r
	}
	N = e
s:
	bP = m.G1
	if bP == 0 {
		af = k
		d = N
		goto c
	}
	O = k
	P = N
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	o = O
v:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	X = P
x:
	ct = m.G1
	if ct == 0 {
		af = o
		d = X
		goto c
	}
	x = o
	y = X
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	aU = y
C:
	af = x
	d = aU
c:
	c7 = m.G1
	if c7 != 0 {
		goto D
	}
	ag = base.B2i32(d == 0)
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
G:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
a:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = a0
	e = a2
	aj = a1
	goto k
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = D
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = c
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	m.StepsLeft = b
	return 0
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	j = a9
	goto m
n:
	bb = m.G0
	ak = bb - 48
	m.G0 = ak
	c = ak
	goto o
p:
	switch e {
	case 0:
		O = i
		P = e
		goto t
	default:
		x = i
		y = e
		goto y
	case 2:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	k = c + 16
	goto q
r:
	t = 0
	be = m.G1
	if be == 2 {
		goto J
	}
	F = 16913800
	u = k
	am = t
	G = t
	an = t
K:
	bo = m.G1
	if bo == 2 {
		goto L
	}
	H = t
M:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	J = am
	K = an
O:
	bw = m.G1
	ap = 0
	if base.B2i32(bw == ap)|base.B2i32(H == ap) != 0 {
		goto P
	}
	f = J
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	L = G
S:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(H == 1) != 0 {
		goto T
	}
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G1
	if bO == 1 {
		B = k
		C = e
		D = 0
		goto b
	}
	N = aw
	goto s
J:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = bj
	u = bn
	am = bk
	G = bl
	an = bm
	goto K
e:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = av
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = K
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	aw = 0
	goto d
L:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	H = bu
	goto M
N:
	ao = m.G0
	I = ao - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = u
	J = ao
	K = I
	goto O
P:
	m.StepsLeft = b - 1
	bx = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		at = J
		au = G
		av = 0
		goto e
	}
	f = bx
	goto Q
R:
	aq = f + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bA&32 != 0 {
		goto W
	}
	ar = aq
X:
	L = ar
	goto S
W:
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bB
	goto X
T:
	m.StepsLeft = b - 1
	Fn5799(m, f, L, F, u)
	a = m.M
	b = m.StepsLeft
	as = 1
	bD = m.G1
	if bD == as {
		at = f
		au = L
		av = as
		goto e
	}
	goto U
V:
	m.G0 = K + 16
	aw = f
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	o = c + 32
	goto v
w:
	v = 0
	bS = m.G1
	if bS == 2 {
		goto Y
	}
	Q = 16913812
	w = o
	ax = v
	R = v
	ay = v
Z:
	b2 = m.G1
	if b2 == 2 {
		goto aa
	}
	S = v
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
	U = ax
	V = ay
ad:
	ca = m.G1
	aA = 0
	if base.B2i32(ca == aA)|base.B2i32(S == aA) != 0 {
		goto ae
	}
	g = U
af:
	cd = m.G1
	if cd == 0 {
		goto ag
	}
	W = R
ah:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(S == 1) != 0 {
		goto ai
	}
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = 1
	cs = m.G1
	if cs == aI {
		B = o
		C = P
		D = aI
		goto b
	}
	X = aH
	goto x
Y:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = bX
	w = b1
	ax = bY
	R = bZ
	ay = b0
	goto Z
g:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aG
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = V
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	aH = 0
	goto f
aa:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	S = b8
	goto ab
ac:
	az = m.G0
	T = az - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = w
	U = az
	V = T
	goto ad
ae:
	m.StepsLeft = b - 1
	cb = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aE = U
		aF = R
		aG = 0
		goto g
	}
	g = cb
	goto af
ag:
	aB = g + 16
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ce&32 != 0 {
		goto al
	}
	aC = aB
am:
	W = aC
	goto ah
al:
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = cf
	goto am
ai:
	m.StepsLeft = b - 1
	Fn5799(m, g, W, Q, w)
	a = m.M
	b = m.StepsLeft
	aD = 1
	ch = m.G1
	if ch == aD {
		aE = g
		aF = W
		aG = aD
		goto g
	}
	goto aj
ak:
	m.G0 = V + 16
	aH = g
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto A
B:
	z = 0
	cw = m.G1
	if cw == 2 {
		goto an
	}
	Y = 16913825
	A = c
	aJ = z
	Z = z
	aK = z
ao:
	cG = m.G1
	if cG == 2 {
		goto ap
	}
	aa = z
aq:
	cN = m.G1
	if cN == 0 {
		goto ar
	}
	ac = aJ
	ad = aK
as:
	cO = m.G1
	aM = 0
	if base.B2i32(cO == aM)|base.B2i32(aa == aM) != 0 {
		goto at
	}
	h = ac
au:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	ae = Z
aw:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(aa == 1) != 0 {
		goto ax
	}
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c6 = m.G1
	if c6 == 1 {
		B = x
		C = y
		D = 2
		goto b
	}
	aU = aT
	goto C
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 20
	cA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Y = cB
	A = cF
	aJ = cC
	Z = cD
	aK = cE
	goto ao
i:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aS
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ad
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 20
	aT = 0
	goto h
ap:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aa = cM
	goto aq
ar:
	aL = m.G0
	ab = aL - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = A
	ac = aL
	ad = ab
	goto as
at:
	m.StepsLeft = b - 1
	cP = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		aQ = ac
		aR = Z
		aS = 0
		goto i
	}
	h = cP
	goto au
av:
	aN = h + 16
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cS&32 != 0 {
		goto aA
	}
	aO = aN
aB:
	ae = aO
	goto aw
aA:
	cT = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cT
	goto aB
ax:
	m.StepsLeft = b - 1
	Fn5799(m, h, ae, Y, A)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cV = m.G1
	if cV == aP {
		aQ = h
		aR = ae
		aS = aP
		goto i
	}
	goto ay
az:
	m.G0 = ad + 16
	aT = h
	goto h
D:
	ag = af
	goto E
F:
	if ag != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c9&8 != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn6784(m, d)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		B = ag
		C = d
		D = 3
		goto b
	}
	goto a
I:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
}
func Fn6835(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ah, ai, aj, ak, al, j, am, an, ao, ap, c, k, F, G, aq int32
	var ar, as, at, au, av, aw, d, ax, ay, H, az, I, x, J, e, aA int32
	var K, aB, l, aC, n, aD, L, f, aE, aF, aG, aH, aI, o, aJ, aK int32
	var aL, aM, p, N, O, P, aN, aO, aP, aQ, aR, aS, aT, Q, aU, aV int32
	var y, R, S, T, U, V, aW, q, aX, W, r, X, s, aY, Y, aZ int32
	var Z, aa, ab, ac, ad, a0, z, A, a1, ae, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, t, ba, bb, bc, bd, B, be, bf, af, bg, u, bh, bi, bj int32
	var bk, v, bl, bm, C, bn, ag, bo, D, bp, bq, br, E, bs, bt, bu int32
	var g, h, bv, bw, bx, by, bz, bA, w, bB, bC, bD int32
	i = 0
	ah = m.G1
	if ah == 2 {
		goto g
	}
	c = l0
	k = l1
	F = i
	G = i
h:
	aq = m.G1
	if aq == 2 {
		goto i
	}
	d = i
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	x = F
	J = i
	e = G
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	l = x
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	n = l
p:
	aD = m.G1
	L = 0
	if base.B2i32(aD == L)|base.B2i32(d == L) != 0 {
		goto q
	}
r:
	B = n
s:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	u = B
u:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	D = u
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
	E = D
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
b:
	bu = m.G1
	if bu == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
g:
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
	c = am
	k = an
	F = ao
	G = ap
	goto h
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = h
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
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
	d = aw
	goto j
k:
	ay = m.G0
	H = ay - 16
	m.G0 = H
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	I = az & 31
	x = I
	J = base.B2i32(12 < uint32(I))
	e = H
	goto l
m:
	if J == 0 {
		goto E
	}
F:
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	l = aB
	goto n
E:
	K = int32(1) << (uint(x) % 32) & 4622
	if K != 0 {
		D = K
		goto y
	}
	goto F
o:
	if l != 0 {
		B = l
		goto s
	}
	n = e + 12
	goto p
q:
	f = 0
	aE = m.G1
	if aE == 2 {
		goto G
	}
	p = n
	N = f
	O = f
	P = f
H:
	aN = m.G1
	if aN == 2 {
		goto I
	}
	Q = f
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
	W = f
	r = N
	X = O
	s = P
L:
	aY = m.G1
	if aY == 0 {
		goto M
	}
	A = X
N:
	a1 = m.G1
	ae = 0
	if base.B2i32(a1 == ae)|base.B2i32(Q == ae) != 0 {
		goto O
	}
c:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
d:
	bd = m.G1
	if bd == 1 {
		g = n
		h = 0
		goto a
	}
	goto r
G:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aJ
	N = aM
	O = aK
	P = aL
	goto H
Q:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	goto d
I:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Q = aT
	goto J
K:
	aV = m.G0
	y = aV - 16
	m.G0 = y
	R = *(*int32)(unsafe.Add(a, _consts[45]))
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	if S != 0 {
		q = S
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if V == U {
		q = U
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(V+12)))
	q = aW
e:
	aX = *(*int32)(unsafe.Add(a, uint32(R+44)))
	W = base.B2i32(q != aX)
	r = y
	X = q
	s = R
	goto L
M:
	if W == 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, _consts[29]))
	if aa != 0 {
		z = aa
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if ad == ac {
		z = ac
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	z = a0
f:
	A = z
	goto N
R:
	Y = s + 48
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	goto c
O:
	m.StepsLeft = b - 1
	Fn7437(m, A, s, p)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto Q
	}
	goto c
P:
	m.G0 = r + 16
	goto d
t:
	m.StepsLeft = b - 1
	bf = Fn6831(m, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	bg = m.G1
	if bg == af {
		g = B
		h = af
		goto a
	}
	u = bf
	goto u
v:
	m.StepsLeft = b - 1
	Fn6836(m, c, k, u)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = u
		h = 2
		goto a
	}
	goto w
x:
	bk = *(*int32)(unsafe.Add(a, _consts[29]))
	if bk != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	bl = *(*int32)(unsafe.Add(a, uint32(v+184)))
	bm = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if bl == bm {
	}
	C = v + 48
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = bn - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if bo == 0 {
		goto S
	}
T:
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	goto T
z:
	m.StepsLeft = b - 1
	bq = Fn6831(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = D
		h = 3
		goto a
	}
	E = bq
	goto A
B:
	m.StepsLeft = b - 1
	Fn6836(m, c, k, E)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		g = E
		h = 4
		goto a
	}
	goto b
C:
	m.G0 = e + 16
	goto D
}
func Fn6837(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, ak, al, am, an, ao, j, ap, aq, ar, as, k, d, s, N, at int32
	var au, av, aw, ax, ay, az, l, aA, aB, O, e, aC, P, aD, aE, g int32
	var aF, t, aG, Q, aH, R, h, n, u, aI, v, aJ, aK, aL, aM, aN int32
	var w, aO, aP, aQ, b, S, T, aR, aS, aT, aU, aV, aW, aX, U, aY int32
	var aZ, V, x, f, a0, a1, y, a2, z, W, a3, a4, A, X, Y, a5 int32
	var a6, B, Z, a7, a8, aa, o, ab, C, a9, ac, ba, bb, D, bc, i int32
	var bd, ad, E, be, bf, bg, bh, bi, bj, bk, F, bl, bm, bn, ae, af int32
	var bo, p, bp, G, bq, br, bs, ag, bt, bu, ah, H, bv, bw, bx, by int32
	var ai, aj, bz, I, J, K, L, bA, bB, bC, bD, bE, bF, q, bG, bH int32
	var bI int32
	r = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	k = l0
	d = l1
	s = r
	N = r
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	l = r
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	e = N
k:
	aC = m.G1
	P = 0
	if base.B2i32(aC == P)|base.B2i32(l == P) != 0 {
		goto l
	}
	g = k
m:
	aF = m.G1
	if aF != 0 {
		goto n
	}
	t = base.B2i32(d&67108864 == 0)
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	h = g
	n = d
	u = t
q:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	p = n
s:
	bp = m.G1
	if bp != 0 {
		goto t
	}
	G = e + 12
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	ag = h
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	ah = ag
	H = p
y:
	bv = m.G1
	if bv != 0 {
		goto z
	}
	bw = *(*int32)(unsafe.Add(a, _consts[65]))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+H&524287*20+16))))
	by = *(*int32)(unsafe.Add(a, uint32((bx-1)&255<<2+ah+12)))
	ai = by
A:
	aj = ai
B:
	bz = m.G1
	if bz == 0 {
		goto C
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
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = ap
	d = as
	s = aq
	N = ar
	goto g
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = L
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	m.StepsLeft = c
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
	O = aB - 16
	m.G0 = O
	e = O
	goto k
l:
	m.StepsLeft = c - 1
	aD = Fn6831(m, k)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		I = k
		J = d
		K = s
		L = 0
		goto a
	}
	g = aD
	goto m
n:
	t = s
	goto o
p:
	if t != 0 {
		ah = g
		H = d
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 10
	Q = *(*int32)(unsafe.Add(a, _consts[65]))
	aH = *(*int32)(unsafe.Add(a, uint32(Q+d&524287*20+4)))
	if g != 0 {
		goto D
	}
	R = 0
E:
	h = R
	n = aH
	u = Q
	goto q
D:
	R = g + 12
	goto E
r:
	v = 0
	aJ = m.G1
	if aJ == 2 {
		goto F
	}
	b = n
	S = v
	T = v
G:
	aR = m.G1
	if aR == 2 {
		goto H
	}
	U = v
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	x = S
	f = T
K:
	a0 = m.G1
	if a0 == 0 {
		goto L
	}
	y = x
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	C = y
O:
	a9 = m.G1
	ac = 0
	if base.B2i32(a9 == ac)|base.B2i32(U == ac) != 0 {
		goto P
	}
	D = b
Q:
	bc = m.G1
	if bc == 0 {
		E = D
		goto c
	}
	i = D
b:
	bd = m.G1
	if bd != 0 {
		goto R
	}
	ad = i<<4 | 15
S:
	E = ad
c:
	be = m.G1
	if be == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = 1
	bo = m.G1
	if bo == af {
		I = h
		J = n
		K = u
		L = af
		goto a
	}
	p = ae
	goto s
F:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = aO
	S = aQ
	T = aP
	goto G
U:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	ae = 0
	goto d
H:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	U = aX
	goto I
J:
	aZ = m.G0
	V = aZ - 16
	m.G0 = V
	x = base.B2i32(uint32(b) < 175)
	f = V
	goto K
L:
	if x != 0 {
		E = b
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[66]))
	y = base.B2i32(uint32(a1) <= uint32(b))
	goto M
N:
	if y != 0 {
		i = b
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	W = z + 20
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if a3&1 == 0 {
		goto V
	}
	A = W
W:
	X = 0
	Y = int32(uint32(b) >> 9)
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(a5) <= uint32(Y) {
		o = X
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = *(*int32)(unsafe.Add(a, uint32(a6+Y<<2)))
	if B == 0 {
		o = X
		goto e
	}
	Z = B + 20
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if a7&1 != 0 {
		goto X
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a8
Y:
	o = aa + b&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	if o == 0 {
		i = b
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if ab == 0 {
		i = b
		goto b
	}
	C = ab
	goto O
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	A = a4
	goto W
X:
	aa = Z
	goto Y
P:
	m.StepsLeft = c - 1
	ba = Fn6285(m, C)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto U
	}
	D = ba
	goto Q
R:
	ad = i
	goto S
T:
	m.G0 = f + 16
	ae = E
	goto d
t:
	G = u
	goto u
v:
	m.StepsLeft = c - 1
	br = Fn5818(m, h, p, G)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		I = h
		J = p
		K = G
		L = 2
		goto a
	}
	ag = br
	goto w
x:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = bu
	goto B
z:
	ai = H
	goto A
C:
	m.G0 = e + 16
	m.StepsLeft = c
	return aj
}
func Fn6888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aG, aH, aI, aJ, aK, l, aL, aM, aN, aO, y, c, n, S, aP int32
	var aQ, aR, aS, aT, aU, aV, e, aW, aX, T, aY, z, d, aZ, U, a0 int32
	var a1, h, a2, V, a3, W, X, a4, a5, a6, a7, a8, Y, a9, ba, A int32
	var B, bb, bc, bd, be, bf, bg, bh, C, bi, bj, f, bk, Z, bl, bm int32
	var D, bn, aa, bo, bp, ab, bq, ac, ad, br, ae, af, bs, bt, bu, bv int32
	var bw, bx, ag, by, bz, bA, ah, bB, o, bC, bD, E, bE, bF, F, bG int32
	var p, bH, bI, bJ, bK, bL, q, bM, bN, bO, bP, G, ai, aj, ak, bQ int32
	var bR, bS, bT, bU, bV, bW, H, bX, bY, I, bZ, r, s, J, t, b0 int32
	var al, b1, b2, u, b3, b4, am, an, b5, b6, ao, b7, ap, aq, b8, ar int32
	var as, b9, ca, cb, cc, cd, ce, v, cf, cg, ch, at, ci, w, cj, au int32
	var ck, cl, cm, cn, co, av, cp, cq, K, L, cr, cs, ct, cu, cv, cw int32
	var cx, N, cy, cz, g, cA, aw, cB, cC, O, cD, ax, cE, cF, ay, cG int32
	var az, aA, cH, aB, aC, cI, cJ, cK, cL, cM, cN, aD, cO, cP, cQ, aE int32
	var cR, P, cS, Q, cT, aF, cU, cV, i, j, k, cW, cX, cY, cZ, c0 int32
	var c1, x, c2, c3, c4 int32
	R = 0
	aG = m.G1
	if aG == 2 {
		goto i
	}
	y = l0
	c = l1
	n = l2
	S = R
j:
	aP = m.G1
	if aP == 2 {
		goto k
	}
	e = R
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	z = y
	d = S
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	h = z
p:
	a2 = m.G1
	if h != 0 {
		goto q
	}
	V = 1
r:
	if V != 0 {
		goto s
	}
	F = h
t:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	w = F
v:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
	P = c
x:
	cS = m.G1
	if cS == 0 {
		goto y
	}
	Q = w
z:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
b:
	cV = m.G1
	if cV == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	y = aL
	c = aO
	n = aM
	S = aN
	goto j
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = k
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	m.StepsLeft = b
	return
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = aV
	goto l
m:
	aX = m.G0
	T = aX - 32
	m.G0 = T
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	z = base.B2i32(aY&1 == 0)
	d = T
	goto n
o:
	if z != 0 {
		goto b
	}
	U = 1
	a0 = *(*int32)(unsafe.Add(a, _consts[35]))
	if base.B2i32(int32(uint32(a0)>>(uint(U)%32))&U == 0) == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[73]))
	h = base.B2i32(c != a1)
	goto p
q:
	V = a2
	goto r
s:
	a3 = m.G1
	W = 0
	if base.B2i32(a3 == W)|base.B2i32(e == W) != 0 {
		goto D
	}
	o = h
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
I:
	bF = m.G1
	if bF == 0 {
		goto b
	}
	F = o
	goto t
D:
	X = 0
	a4 = m.G1
	if a4 == 2 {
		goto J
	}
	A = n
	B = X
K:
	bb = m.G1
	if bb == 2 {
		goto L
	}
	C = X
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	f = A
O:
	bk = m.G1
	Z = 0
	if base.B2i32(bk == Z)|base.B2i32(C == Z) != 0 {
		goto P
	}
	D = B
Q:
	bn = m.G1
	if D != 0 {
		goto R
	}
	aa = 1
S:
	if aa != 0 {
		goto T
	}
	ad = f
U:
	br = m.G1
	if br == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		i = h
		j = c
		k = 0
		goto a
	}
	o = ah
	goto E
J:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	A = a9
	B = ba
	goto K
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = af
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = f
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	ah = 0
	goto c
L:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	C = bh
	goto M
N:
	m.StepsLeft = b - 1
	bj = Fn6283(m, A)
	a = m.M
	b = m.StepsLeft
	f = bj
	goto O
P:
	m.StepsLeft = b - 1
	bl = Fn6026(m, f)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		ae = B
		af = 0
		goto d
	}
	D = bl
	goto Q
R:
	aa = bn
	goto S
T:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(C == 1) != 0 {
		goto W
	}
	ac = f
X:
	ad = ac
	goto U
W:
	m.StepsLeft = b - 1
	bp = Fn6013(m, f)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bq = m.G1
	if bq == ab {
		ae = D
		af = ab
		goto d
	}
	ac = bp
	goto X
V:
	ah = ad
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	goto G
H:
	E = 1
	m.StepsLeft = b - 1
	Fn2356(m, E, 16878355, d)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == E {
		i = o
		j = c
		k = E
		goto a
	}
	goto I
u:
	p = 0
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	G = c
	ai = p
	aj = p
	ak = p
Z:
	bQ = m.G1
	if bQ == 2 {
		goto aa
	}
	H = p
ab:
	bX = m.G1
	if bX == 0 {
		goto ac
	}
	r = G
	s = ai
	J = aj
	t = ak
ad:
	b0 = m.G1
	al = 0
	if base.B2i32(b0 == al)|base.B2i32(H == al) != 0 {
		goto ae
	}
	u = r
af:
	b3 = m.G1
	b4 = m.G1
	if b4 != 0 {
		goto ag
	}
	am = base.B2i32(u == 2)
ah:
	if am != 0 {
		goto ai
	}
	an = 1
aj:
	if an != 0 {
		goto ak
	}
	aq = s
al:
	b8 = m.G1
	if b8 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ci = m.G1
	if ci == 1 {
		i = F
		j = c
		k = 2
		goto a
	}
	w = at
	goto v
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	G = bM
	ai = bP
	aj = bN
	ak = bO
	goto Z
f:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = as
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	at = 0
	goto e
aa:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	H = bW
	goto ab
ac:
	bY = m.G0
	I = bY - 16
	m.G0 = I
	m.StepsLeft = b - 1
	bZ = Fn4409(m, G)
	a = m.M
	b = m.StepsLeft
	r = bZ
	s = 2
	J = I
	t = I + 15
	goto ad
ae:
	m.StepsLeft = b - 1
	b1 = Fn6783(m, r, t, 3956)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ar = r
		as = 0
		goto f
	}
	u = b1
	goto af
ag:
	am = t
	goto ah
ai:
	an = b3
	goto aj
ak:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(H == 1) != 0 {
		goto an
	}
	ap = s
ao:
	aq = ap
	goto al
an:
	m.StepsLeft = b - 1
	b6 = Fn5914(m, u)
	a = m.M
	b = m.StepsLeft
	ao = 1
	b7 = m.G1
	if b7 == ao {
		ar = u
		as = ao
		goto f
	}
	ap = b6
	goto ao
am:
	m.G0 = J + 16
	at = aq
	goto e
w:
	au = 0
	ck = m.G1
	if ck == 2 {
		goto ap
	}
	K = n
	L = au
aq:
	cr = m.G1
	if cr == 2 {
		goto ar
	}
	N = au
as:
	cy = m.G1
	if cy == 0 {
		goto at
	}
	g = K
au:
	cA = m.G1
	aw = 0
	if base.B2i32(cA == aw)|base.B2i32(N == aw) != 0 {
		goto av
	}
	O = L
aw:
	cD = m.G1
	if O != 0 {
		goto ax
	}
	ax = 1
ay:
	if ax != 0 {
		goto az
	}
	aA = g
aA:
	cH = m.G1
	if cH == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cR = m.G1
	if cR == 1 {
		i = w
		j = c
		k = 3
		goto a
	}
	P = aE
	goto x
ap:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(av)))
	cq = *(*int32)(unsafe.Add(a, uint32(av)+4))
	K = cp
	L = cq
	goto aq
h:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aC
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = g
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 8
	aE = 0
	goto g
ar:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	N = cx
	goto as
at:
	m.StepsLeft = b - 1
	cz = Fn6283(m, K)
	a = m.M
	b = m.StepsLeft
	g = cz
	goto au
av:
	m.StepsLeft = b - 1
	cB = Fn6026(m, g)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		aB = L
		aC = 0
		goto h
	}
	O = cB
	goto aw
ax:
	ax = cD
	goto ay
az:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(N == 1) != 0 {
		goto aC
	}
	az = g
aD:
	aA = az
	goto aA
aC:
	m.StepsLeft = b - 1
	cF = Fn6013(m, g)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cG = m.G1
	if cG == ay {
		aB = O
		aC = ay
		goto h
	}
	az = cF
	goto aD
aB:
	aE = aA
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	Q = d + 16
	goto z
A:
	aF = 1
	m.StepsLeft = b - 1
	Fn2356(m, aF, 16878385, Q)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == aF {
		i = Q
		j = P
		k = 4
		goto a
	}
	goto b
B:
	m.G0 = d + 32
	goto C
}
func Fn6950(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ag, ah, ai, aj, ak, l, al, am, an, ao, e, n, K, o, ap int32
	var aq, ar, as, at, au, av, f, aw, ax, ay, az, aA, j, aB, aC, L int32
	var aD, aE, aF, aG, aH, aI, aJ, p, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var N, k, aS, aT, O, aU, aV, aW, aX, aY, aZ, P, a0, a1, a2, a3 int32
	var a4, Q, a5, c, a6, q, a7, R, w, a8, S, T, r, a9, ba, U int32
	var bb, d, bc, bd, be, bf, bg, bh, bi, bj, x, bk, bl, bm, s, y int32
	var z, bn, bo, bp, bq, br, bs, bt, A, bu, V, bv, bw, bx, W, by int32
	var bz, X, bA, bB, bC, bD, bE, bF, B, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, C, bQ, bR, bS, t, D, E, bT, bU, bV, bW, bX, bY int32
	var bZ, F, b0, Y, b1, b2, b3, Z, b4, b5, aa, b6, b7, b8, b9, ca int32
	var cb, G, cc, cd, ce, cf, H, ab, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, I, cp, cq, cr, cs, ct, cu, cv, ac, cw, ad, cx, J, cy, ae int32
	var cz, cA, cB, cC, cD, cE, cF, af, cG, cH, cI, cJ, cK, cL, cM, g int32
	var h, i, cN, cO, cP, cQ, cR, cS, u, cT, cU, cV int32
	_, _ = bx, b3
	v = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	e = l0
	n = l1
	K = v
	o = v
h:
	ap = m.G1
	if ap == 2 {
		goto i
	}
	f = v
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	j = K
l:
	aB = m.G1
	if aB|n == 0 {
		goto m
	}
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(f == L) != 0 {
		goto n
	}
	c = o
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	r = n
q:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	d = r
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
w:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 4) != 0 {
		goto x
	}
y:
	H = d
	ab = c
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 5) != 0 {
		goto C
	}
D:
	cM = m.G1
	if cM == 0 {
		goto E
	}
	m.StepsLeft = b
	return
g:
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
	K = am
	o = an
	goto h
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = i
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
	m.StepsLeft = b
	return
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	f = av
	goto j
k:
	ax = 2
	*(*uint8)(unsafe.Add(a, uint32(e+84))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(e+28)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+212)))
	j = aA
	goto l
m:
	H = j
	ab = o
	goto z
n:
	aD = m.G1
	if aD == 2 {
		goto F
	}
	p = e
G:
	aK = m.G1
	aL = m.G1
	if aL == 2 {
		goto H
	}
	N = 0
I:
	if base.B2i32(aK == 0)|base.B2i32(N == 0) != 0 {
		goto J
	}
	O = p
K:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = m.G1
	if a5 == 1 {
		g = n
		h = o
		i = 0
		goto a
	}
	c = Q
	goto o
F:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	p = aJ
	goto G
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = k
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + P
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = p
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + P
	Q = 0
	goto b
H:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	N = aR
	goto I
J:
	k = 0
	m.StepsLeft = b - 1
	aS = Fn7403(m, p, k, -1, k, k, k)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto M
	}
	O = aS
	goto K
L:
	Q = O
	goto b
p:
	q = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if q == 0 {
		goto N
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if a7&8220 != 0 {
		goto O
	}
	S = q
P:
	T = S
Q:
	r = T
	goto q
N:
	T = 0
	goto Q
O:
	R = q
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(R+20)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if a8&8220 != 0 {
		R = w
		goto R
	}
	S = w
	goto P
r:
	m.StepsLeft = b - 1
	ba = Fn4421(m, r)
	a = m.M
	b = m.StepsLeft
	U = 1
	bb = m.G1
	if bb == U {
		g = r
		h = c
		i = U
		goto a
	}
	d = ba
	goto s
t:
	m.StepsLeft = b - 1
	Fn4411(m, d, j)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = d
		h = c
		i = 2
		goto a
	}
	goto u
v:
	bf = m.G1
	if bf == 2 {
		goto S
	}
	s = d
	y = 3537
	z = c
T:
	bn = m.G1
	if bn == 2 {
		goto U
	}
	A = 0
V:
	bu = m.G1
	V = 0
	if base.B2i32(bu == V)|base.B2i32(A == V) != 0 {
		goto W
	}
X:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(A == 1) != 0 {
		goto Y
	}
Z:
	bz = m.G1
	if bz == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bJ = m.G1
	if bJ == 1 {
		g = d
		h = c
		i = 3
		goto a
	}
	goto w
S:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	s = bk
	y = bl
	z = bm
	goto T
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = X
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(B))) = s
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	goto c
U:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	A = bt
	goto V
W:
	m.StepsLeft = b - 1
	Fn6851(m, s)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		X = 0
		goto d
	}
	goto X
Y:
	m.StepsLeft = b - 1
	bx = Fn6854(m, s, y, z)
	a = m.M
	b = m.StepsLeft
	W = 1
	by = m.G1
	if by == W {
		X = W
		goto d
	}
	goto Z
x:
	bL = m.G1
	if bL == 2 {
		goto aa
	}
	t = d
	D = 3553
	E = c
ab:
	bT = m.G1
	if bT == 2 {
		goto ac
	}
	F = 0
ad:
	b0 = m.G1
	Y = 0
	if base.B2i32(b0 == Y)|base.B2i32(F == Y) != 0 {
		goto ae
	}
af:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(F == 1) != 0 {
		goto ag
	}
ah:
	b5 = m.G1
	if b5 == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cf = m.G1
	if cf == 1 {
		g = d
		h = c
		i = 4
		goto a
	}
	goto y
aa:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	t = bQ
	D = bR
	E = bS
	goto ab
f:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aa
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(G))) = t
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	goto e
ac:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	F = bZ
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn6851(m, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aa = 0
		goto f
	}
	goto af
ag:
	m.StepsLeft = b - 1
	b3 = Fn6854(m, t, D, E)
	a = m.M
	b = m.StepsLeft
	Z = 1
	b4 = m.G1
	if b4 == Z {
		aa = Z
		goto f
	}
	goto ah
A:
	*(*int32)(unsafe.Add(a, uint32(e+76))) = H
	goto B
C:
	ci = m.G1
	if ci == 2 {
		goto ai
	}
	I = e
aj:
	cp = m.G1
	if cp == 2 {
		goto ak
	}
	ac = 0
al:
	cw = m.G1
	if cw == 0 {
		goto am
	}
	J = I
an:
	cy = m.G1
	ae = 0
	if base.B2i32(cy == ae)|base.B2i32(ac == ae) != 0 {
		goto ao
	}
ap:
	cA = m.G1
	if cA == 0 {
		goto aq
	}
ar:
	cL = m.G1
	if cL == 1 {
		g = H
		h = ab
		i = 5
		goto a
	}
	goto D
ai:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	I = co
	goto aj
as:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + af
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = J
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + af
	goto ar
ak:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ac = cv
	goto al
am:
	ad = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(ad+16))) = 6
	cx = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	J = cx
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8012(m, J)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto as
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6976(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, H, I, J, K, L, e, N, O, P, Q, R, d, j, u, v int32
	var w, S, T, U, V, W, X, Y, p, Z, aa, c, x, f, k, l int32
	var ab, y, ac, ad, g, ae, q, af, r, n, ag, ah, z, o, A, ai int32
	var s, aj, ak, t, al, B, C, D, am, E, F, G, an, ao, ap, aq int32
	var ar, as, h, at, au, av int32
	i = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	d = l0
	j = l1
	u = i
	v = i
	w = i
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	p = i
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	f = u
	k = v
	l = w
h:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(p == y) != 0 {
		goto i
	}
	g = k
j:
	ae = m.G1
	if ae != 0 {
		goto k
	}
	q = base.B2i32(g == 0)
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	A = g
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(p == 1) != 0 {
		goto o
	}
	t = d
p:
	al = m.G1
	if al != 0 {
		goto q
	}
	if t&-3 != 0 {
		goto r
	}
	B = 0
s:
	C = B
t:
	D = C
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	j = R
	u = O
	v = P
	w = Q
	goto d
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = G
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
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
	p = Y
	goto f
g:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 303130
	f = c
	k = x
	l = c + 8
	goto h
i:
	m.StepsLeft = b - 1
	ac = Fn6977(m, k, d, 140, l)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		E = k
		F = l
		G = 0
		goto b
	}
	g = ac
	goto j
k:
	q = l
	goto l
m:
	if q != 0 {
		o = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if r == 0 {
		o = r
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(r+8)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag&15 != 1 {
		o = n
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ah != 2718 {
		o = n
		goto a
	}
	if d == j {
		goto w
	}
	z = 0
x:
	D = z
	goto u
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	A = o
	goto n
w:
	z = 6
	goto x
o:
	s = 1
	m.StepsLeft = b - 1
	aj = Fn6978(m, d, 140, s, f)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == s {
		E = A
		F = q
		G = s
		goto b
	}
	t = aj
	goto p
q:
	C = t
	goto t
r:
	B = 6
	goto s
v:
	m.G0 = f + 32
	m.StepsLeft = b
	return D
}
func Fn6979(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, H, I, J, K, L, e, N, O, P, Q, R, d, j, u, v int32
	var w, S, T, U, V, W, X, Y, p, Z, aa, c, x, f, k, l int32
	var ab, y, ac, ad, g, ae, q, af, r, n, ag, ah, z, o, A, ai int32
	var s, aj, ak, t, al, B, C, D, am, E, F, G, an, ao, ap, aq int32
	var ar, as, h, at, au, av int32
	i = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	d = l0
	j = l1
	u = i
	v = i
	w = i
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	p = i
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	f = u
	k = v
	l = w
h:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(p == y) != 0 {
		goto i
	}
	g = k
j:
	ae = m.G1
	if ae != 0 {
		goto k
	}
	q = base.B2i32(g == 0)
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	A = g
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(p == 1) != 0 {
		goto o
	}
	t = d
p:
	al = m.G1
	if al != 0 {
		goto q
	}
	if t&-3 != 0 {
		goto r
	}
	B = 0
s:
	C = B
t:
	D = C
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	j = R
	u = O
	v = P
	w = Q
	goto d
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = G
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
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
	p = Y
	goto f
g:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 156
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 303130
	f = c
	k = x
	l = c + 8
	goto h
i:
	m.StepsLeft = b - 1
	ac = Fn6977(m, k, d, 156, l)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		E = k
		F = l
		G = 0
		goto b
	}
	g = ac
	goto j
k:
	q = l
	goto l
m:
	if q != 0 {
		o = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if r == 0 {
		o = r
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(r+8)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag&15 != 1 {
		o = n
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ah != 2718 {
		o = n
		goto a
	}
	if d == j {
		goto w
	}
	z = 0
x:
	D = z
	goto u
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	A = o
	goto n
w:
	z = 6
	goto x
o:
	s = 1
	m.StepsLeft = b - 1
	aj = Fn6978(m, d, 156, s, f)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == s {
		E = A
		F = q
		G = s
		goto b
	}
	t = aj
	goto p
q:
	C = t
	goto t
r:
	B = 6
	goto s
v:
	m.G0 = f + 32
	m.StepsLeft = b
	return D
}
func Fn7052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ar, as, at, au, av, e, aw, ax, ay, az, aA, aB, aC, i, j int32
	var h, d, B, N, C, aD, aE, aF, aG, aH, aI, aJ, k, aK, aL, aM int32
	var q, aN, O, aO, aP, aQ, aR, aS, aT, aU, r, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, P, Q, a3, a4, R, a5, a6, a7, a8, a9, ba, S, bb int32
	var bc, bd, be, bf, T, bg, f, bh, bi, l, bj, D, bk, bl, bm, bn int32
	var bo, n, bp, bq, br, bs, bt, c, E, o, U, V, bu, bv, bw, bx int32
	var by, bz, bA, F, bB, W, X, Y, bC, Z, G, s, bD, aa, bE, bF int32
	var H, bG, ab, bH, bI, ac, ad, ae, af, bJ, bK, bL, bM, bN, bO, p int32
	var bP, bQ, bR, I, ag, bS, t, bT, bU, ah, ai, bV, bW, bX, J, bY int32
	var K, bZ, b0, b1, aj, b2, b3, b4, b5, b6, b7, b8, ak, b9, ca, cb int32
	var cc, cd, ce, cf, al, cg, ch, u, ci, am, cj, ck, L, cl, cm, cn int32
	var co, cp, cq, an, cr, cs, ct, cu, cv, ao, cw, ap, aq, cx, v, w int32
	var x, y, z, cy, cz, cA, cB, cC, cD, g, cE, cF, cG int32
	A = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	i = l0
	j = l1
	h = l2
	d = l3
	B = l4
	N = A
	C = A
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	k = A
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	q = N
k:
	aN = m.G1
	O = 0
	if base.B2i32(aN == O)|base.B2i32(k == O) != 0 {
		goto l
	}
	f = q
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	l = C
o:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	t = j
q:
	bT = m.G1
	bU = m.G1
	if bU != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	ah = base.B2i32(B == 0)
s:
	if ah != 0 {
		goto t
	}
	ai = 1
u:
	if ai != 0 {
		goto v
	}
	K = d
w:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
	ap = K
A:
	aq = ap
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = aw
	j = aC
	h = ax
	d = ay
	B = az
	N = aA
	C = aB
	goto g
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = z
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 28
	m.StepsLeft = b
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	k = aJ
	goto i
j:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aL | 1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	q = aM
	goto k
l:
	aO = m.G1
	if aO == 2 {
		goto D
	}
	r = q
E:
	aV = m.G1
	aW = m.G1
	if aW == 2 {
		goto F
	}
	P = 0
G:
	if base.B2i32(aV == 0)|base.B2i32(P == 0) != 0 {
		goto H
	}
	R = r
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
		v = j
		w = d
		x = q
		y = C
		z = 0
		goto a
	}
	f = T
	goto m
D:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	r = aU
	goto E
K:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = Q
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + S
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = r
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + S
	T = 0
	goto c
F:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	P = a2
	goto G
H:
	Q = 0
	m.StepsLeft = b - 1
	a3 = Fn1414(m, Q, r)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto K
	}
	R = a3
	goto I
J:
	T = R
	goto c
n:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	l = bi
	goto o
p:
	D = 0
	bk = m.G1
	if bk == 2 {
		goto L
	}
	c = f
	E = j
	o = l
	U = D
	V = D
M:
	bu = m.G1
	if bu == 2 {
		goto N
	}
	F = D
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	G = U
	s = V
Q:
	bD = m.G1
	aa = 0
	if base.B2i32(bD == aa)|base.B2i32(F == aa) != 0 {
		goto R
	}
	H = G
S:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(F == 1) != 0 {
		goto T
	}
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = 1
	bS = m.G1
	if bS == ag {
		v = j
		w = d
		x = f
		y = l
		z = ag
		goto a
	}
	t = I
	goto q
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c = bp
	E = bq
	o = br
	U = bt
	V = bs
	goto M
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = af
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ae
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	I = 0
	goto b
N:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	F = bA
	goto O
P:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = 0
	Y = base.B2i32(W&8192 == X)
	if Y == X {
		goto W
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Z = bC
X:
	G = Y
	s = Z
	goto Q
W:
	Z = int32(uint32(W)>>15) & 127
	goto X
R:
	m.StepsLeft = b - 1
	bE = Fn1429(m, c, o)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		ae = G
		af = 0
		goto d
	}
	H = bE
	goto S
T:
	m.StepsLeft = b - 1
	Fn1418(m, c, s, o, E, H)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bH = m.G1
	if bH == ab {
		ae = H
		af = ab
		goto d
	}
	goto U
V:
	ac = o + s
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = ac
		I = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad&-4161537 | ac<<15
	I = c
	goto b
r:
	ah = t
	goto s
t:
	ai = bT
	goto u
v:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 2) != 0 {
		goto Y
	}
	J = d
Z:
	bY = m.G1
	if bY == 0 {
		aq = J
		goto B
	}
	K = J
	goto w
Y:
	m.StepsLeft = b - 1
	bW = Fn1431(m, f)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		v = t
		w = d
		x = f
		y = l
		z = 2
		goto a
	}
	J = bW
	goto Z
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b0 | 64
	goto y
z:
	aj = 0
	b2 = m.G1
	if b2 == 2 {
		goto aa
	}
	ak = aj
ab:
	b9 = m.G1
	if b9 == 2 {
		goto ac
	}
	al = aj
ad:
	cg = m.G1
	if cg == 0 {
		goto ae
	}
	u = ak
af:
	ci = m.G1
	am = 0
	if base.B2i32(ci == am)|base.B2i32(al == am) != 0 {
		goto ag
	}
	L = u
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cw = m.G1
	if cw == 1 {
		v = t
		w = K
		x = f
		y = l
		z = 3
		goto a
	}
	ap = ao
	goto A
aa:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ak = b8
	goto ab
aj:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + an
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = u
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + an
	ao = 0
	goto e
ac:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	al = cf
	goto ad
ae:
	ch = *(*int32)(unsafe.Add(a, _consts[9]))
	u = ch
	goto af
ag:
	m.StepsLeft = b - 1
	cj = Fn2815(m, u, 8, 40)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aj
	}
	L = cj
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(L+12))) = 2
	ao = L
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aq
	m.StepsLeft = b
	return i
}
func Fn7125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, F, G, H, I, J, c, K, L, N, O, P, Q, h, i, j int32
	var k, t, u, R, S, T, U, V, W, X, v, Y, Z, w, l, n int32
	var aa, e, x, o, y, ab, p, z, A, q, ac, f, ad, B, r, s int32
	var ae, C, D, af, ag, E, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	g = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	h = l0
	i = l1
	j = l2
	k = l3
	t = g
	u = g
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	v = g
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	r = t
	s = u
g:
	ae = m.G1
	C = 0
	if base.B2i32(ae == C)|base.B2i32(v == C) != 0 {
		goto h
	}
	E = r
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 24
	J = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = K
	i = Q
	j = L
	k = N
	t = O
	u = P
	goto c
k:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 24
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
	v = X
	goto e
f:
	Z = m.G0
	w = 16
	l = Z - w
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	aa = *(*int32)(unsafe.Add(a, uint32(n+8)))
	e = *(*int32)(unsafe.Add(a, uint32(aa+w)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	o = x & 2147418113
	if o == 858980353 {
		f = 0
		goto a
	}
	if o == 1145307137 {
		f = 0
		goto a
	}
	if x&2 == 0 {
		goto l
	}
	A = e
	q = o
m:
	if q == 858980353 {
		f = 0
		goto a
	}
	if q == 1145307137 {
		f = 0
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A-4)))
	f = ac
a:
	*(*int32)(unsafe.Add(a, uint32(n+80))) = f
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	B = ad | 2048
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	r = B
	s = l
	goto g
l:
	y = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y-4)))
	p = ab & -4
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z&2 == 0 {
		y = p
		goto n
	}
	A = p
	q = z & 2147418113
	goto m
h:
	D = 0
	m.StepsLeft = b - 1
	af = Fn7002(m, h, i, j, k, D)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto k
	}
	E = af
	goto i
j:
	m.G0 = s + 16
	m.StepsLeft = b
	return E
}
func Fn7132(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, l, n, E, F int32
	var G, al, am, an, ao, ap, aq, ar, o, as, at, H, p, q, au, I int32
	var J, K, L, d, r, s, t, N, av, O, aw, u, P, h, v, w int32
	var f, x, ax, Q, R, S, ay, az, aA, aB, aC, y, aD, aE, aF, i int32
	var z, A, aG, aH, aI, aJ, aK, aL, aM, B, aN, T, aO, aP, C, aQ int32
	var U, aR, aS, V, W, aT, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2 int32
	var a3, j, a4, k, a5, X, a6, Y, a7, Z, aa, a8, a9, ba, bb, bc int32
	var bd, g, be, bf, bg int32
	c = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	l = l0
	n = l1
	E = c
	F = c
	G = c
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	o = c
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	L = c
	d = E
	r = F
	s = c
	t = G
	N = c
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	x = d
k:
	ax = m.G1
	Q = 0
	if base.B2i32(ax == Q)|base.B2i32(o == Q) != 0 {
		goto l
	}
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	j = x
o:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	Y = j
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = ag
	n = ah
	E = ai
	F = ak
	G = aj
	goto e
b:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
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
	o = ar
	goto g
h:
	at = m.G0
	H = 16
	p = at - H
	m.G0 = p
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	au = *(*int32)(unsafe.Add(a, uint32(q+8)))
	I = *(*int32)(unsafe.Add(a, uint32(au+H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J & 2147418113
	L = base.B2i32(K == 858980353)
	d = I
	r = q
	s = K
	t = p
	N = J
	goto i
j:
	if L != 0 {
		f = d
		goto a
	}
	if s == 1145307137 {
		f = d
		goto a
	}
	if N&2 == 0 {
		goto s
	}
	h = d
	v = s
t:
	if v == 858980353 {
		f = h
		goto a
	}
	if v == 1145307137 {
		f = h
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h-4)))
	if w != 0 {
		j = w
		goto o
	}
	f = w
a:
	x = f
	goto k
s:
	O = d
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O-4)))
	u = aw & -4
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P&2 == 0 {
		O = u
		goto u
	}
	h = u
	v = P & 2147418113
	goto t
l:
	R = 2
	S = 0
	ay = m.G1
	if ay == R {
		goto v
	}
	i = 16832027
	z = R
	A = S
w:
	aG = m.G1
	if aG == 2 {
		goto x
	}
	B = S
y:
	aN = m.G1
	T = 0
	if base.B2i32(aN == T)|base.B2i32(B == T) != 0 {
		goto z
	}
	C = i
A:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(B == 1) != 0 {
		goto B
	}
C:
	aS = m.G1
	if aS == 0 {
		goto D
	}
E:
	a2 = m.G1
	if a2 == 1 {
		Z = x
		aa = 0
		goto b
	}
	goto m
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	i = aD
	z = aE
	A = aF
	goto w
c:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = W
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(D))) = V
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	goto E
x:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	B = aM
	goto y
z:
	m.StepsLeft = b - 1
	aO = Fn7205(m, i, z, A)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		V = i
		W = 0
		goto c
	}
	C = aO
	goto A
B:
	m.StepsLeft = b - 1
	Fn2474(m, C)
	a = m.M
	b = m.StepsLeft
	U = 1
	aR = m.G1
	if aR == U {
		V = C
		W = U
		goto c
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
p:
	k = 0
	m.StepsLeft = b - 1
	a5 = Fn7128(m, r, j, l, n, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		Z = j
		aa = X
		goto b
	}
	Y = a5
	goto q
r:
	m.G0 = t + 16
	m.StepsLeft = b
	return Y
}
func Fn7159(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, A, B, C, D, E, F, o, G, H, I, J, K, L, N int32
	var p, O, P, q, e, Q, r, s, R, S, f, h, T, U, V, W int32
	var c, X, t, i, j, u, k, v, Y, l, w, x, n, Z, g, aa int32
	var ab, ac, ad, ae, y, af, ag, ah, ai, aj int32
	d = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	o = d
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	p = d
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	e = o
h:
	Q = m.G1
	r = 0
	if base.B2i32(Q == r)|base.B2i32(p == r) != 0 {
		goto i
	}
j:
	S = m.G1
	if S == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = F
	goto d
l:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = s
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + y
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = e
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + y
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
	p = N
	goto f
g:
	P = m.G0
	q = P - 16
	m.G0 = q
	e = q
	goto h
i:
	s = 0
	m.StepsLeft = b - 1
	Fn2360(m, 16911944, 16912210, s)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto l
	}
	goto j
k:
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	h = *(*int32)(unsafe.Add(a, uint32(f+8)))
	T = *(*int32)(unsafe.Add(a, uint32(h+44)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if U&128 == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c = h + 72
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V+W<<2) <= uint32(c-16) {
		g = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(X)))
	if t&128 != 0 {
		goto o
	}
	i = c - 16
p:
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+16)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	k = u & 2147418113
	if k == 858980353 {
		goto a
	}
	if k == 1145307137 {
		goto a
	}
	if u&2 == 0 {
		goto q
	}
	x = j
	n = k
r:
	if n == 858980353 {
		goto a
	}
	if n == 1145307137 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x-4)))
	if Z != 0 {
		g = 6
		goto b
	}
a:
	g = 0
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
m:
	i = h + 28
	goto p
o:
	if t&2048 != 0 {
		c = c + 28
		goto n
	}
	g = d
	goto b
q:
	v = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v-4)))
	l = Y & -4
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w&2 == 0 {
		v = l
		goto s
	}
	x = l
	n = w & 2147418113
	goto r
}
func Fn7161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, R, S, T, U, V, i, W, X, Y, Z, d, e, C, D, aa int32
	var ab, ac, ad, ae, af, ag, f, ah, ai, E, c, g, aj, u, ak, al int32
	var am, j, an, F, ao, ap, G, k, aq, H, h, l, ar, as, I, at int32
	var n, au, J, o, v, w, av, K, aw, ax, L, x, y, ay, az, aA int32
	var aB, aC, aD, aE, aF, z, aG, aH, aI, aJ, aK, aL, aM, N, aN, O int32
	var aO, A, aP, P, aQ, aR, aS, aT, aU, aV, aW, Q, aX, aY, aZ, a0 int32
	var a1, a2, a3, p, q, r, s, a4, a5, a6, a7, a8, a9, t, ba, bb int32
	var bc int32
	B = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	d = l0
	e = l1
	C = l2
	D = B
c:
	aa = m.G1
	if aa == 2 {
		goto d
	}
	f = B
e:
	ah = m.G1
	if ah == 0 {
		goto f
	}
	c = C
	g = D
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	u = d
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	j = u
k:
	an = m.G1
	F = 0
	if base.B2i32(an == F)|base.B2i32(f == F) != 0 {
		goto l
	}
	G = j
m:
	k = G
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	h = e
	l = g
p:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	n = k
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	o = n
	v = h
	w = l
t:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	L = o
	x = v
	y = w
x:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 3) != 0 {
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
b:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = W
	e = Z
	C = X
	D = Y
	goto c
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = s
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	m.StepsLeft = b
	return 0
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	f = ag
	goto e
f:
	ai = m.G0
	E = ai - 16
	m.G0 = E
	c = E
	g = base.B2i32(2 <= uint32(d))
	goto g
h:
	if g != 0 {
		o = d
		v = e
		w = g
		goto t
	}
	u = base.B2i32(d == 0)
	goto i
j:
	if u != 0 {
		am = *(*int32)(unsafe.Add(a, _consts[73]))
		j = am
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	k = al
	goto n
l:
	m.StepsLeft = b - 1
	ao = Fn4421(m, j)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		p = j
		q = e
		r = g
		s = 0
		goto a
	}
	G = ao
	goto m
o:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	h = H
	l = c + 8
	goto p
q:
	m.StepsLeft = b - 1
	as = Fn7155(m, k, 4074, 0, l, h)
	a = m.M
	b = m.StepsLeft
	I = 1
	at = m.G1
	if at == I {
		p = k
		q = h
		r = l
		s = I
		goto a
	}
	n = as
	goto r
s:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != 0 {
		L = n
		x = h
		y = J
		goto x
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return n
u:
	K = 1
	m.StepsLeft = b - 1
	Fn6954(m, o, 0, K)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == K {
		p = o
		q = v
		r = w
		s = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	az = m.G1
	if az == 2 {
		goto B
	}
	z = x
C:
	aG = m.G1
	if aG == 2 {
		goto D
	}
	N = 0
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	A = z
G:
	aP = m.G1
	P = 0
	if base.B2i32(aP == P)|base.B2i32(N == P) != 0 {
		goto H
	}
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 1 {
		p = L
		q = x
		r = y
		s = 3
		goto a
	}
	goto z
B:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	z = aF
	goto C
L:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + Q
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = A
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + Q
	goto K
D:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = aM
	goto E
F:
	O = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(O+16))) = y
	aO = *(*int32)(unsafe.Add(a, uint32(O+8)))
	A = aO
	goto G
H:
	m.StepsLeft = b - 1
	Fn8012(m, A)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto L
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7181(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, as, at, au, av, aw, h, ax, ay, az, aA, aB, d, L, N, O int32
	var P, aC, aD, aE, aF, aG, aH, aI, Q, aJ, aK, A, q, aL, aM, R int32
	var S, B, C, i, D, T, aN, r, aO, aP, U, V, s, t, aQ, W int32
	var aR, X, u, aS, aT, aU, aV, aW, E, aX, aY, aZ, j, Y, Z, a0 int32
	var a1, a2, a3, a4, a5, a6, F, a7, a8, a9, v, G, ba, w, bb, bc int32
	var bd, e, f, k, aa, be, bf, bg, ab, l, ac, bh, x, bi, ad, bj int32
	var bk, H, bl, ae, I, bm, bn, af, bo, ag, n, bp, bq, ah, J, br int32
	var bs, ai, y, bt, aj, ak, al, bu, bv, bw, bx, by, bz, K, bA, bB int32
	var bC, am, bD, an, bE, bF, bG, bH, g, ao, bI, ap, bJ, z, aq, bK int32
	var bL, ar, o, bM, bN, bO, bP, bQ, bR, bS, p, bT, bU, bV int32
	c = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	d = l0
	L = c
	N = c
	O = c
	P = c
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	Q = c
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	B = L
	C = N
	i = O
	D = P
	T = c
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	s = B
	t = C
n:
	aQ = m.G1
	if t != 0 {
		goto o
	}
	W = 1
p:
	if W != 0 {
		goto q
	}
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	ar = i
t:
	o = ar
a:
	bM = m.G1
	if bM == 0 {
		goto u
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
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = ax
	L = ay
	N = aB
	O = az
	P = aA
	goto h
v:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = D
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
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
	Q = aI
	goto j
k:
	aK = m.G0
	A = aK - 16
	m.G0 = A
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	aM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	R = aL + aM<<2
	S = *(*int32)(unsafe.Add(a, uint32(q+8)))
	B = S
	C = R
	i = 0
	D = A
	T = base.B2i32(uint32(R) <= uint32(S))
	goto l
m:
	if T == 0 {
		goto w
	}
x:
	if d == 0 {
		o = i
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	o = V
	goto a
y:
	s = r
	t = base.B2i32(d == 0)
	goto n
w:
	r = B
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r+16)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if aP&128 == 0 {
		goto y
	}
	U = r + 28
	if uint32(U) < uint32(C) {
		r = U
		goto z
	}
	goto x
o:
	W = aQ
	goto p
q:
	aR = m.G1
	X = 0
	if base.B2i32(aR == X)|base.B2i32(Q == X) != 0 {
		goto A
	}
	an = t
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
D:
	goto r
A:
	u = 0
	aS = m.G1
	if aS == 2 {
		goto E
	}
	j = s
	Y = u
	Z = u
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	F = u
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	v = Y
	G = Z
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	e = j
	f = v
	k = G
	aa = u
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	l = f
	ac = aa
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	x = e
P:
	bi = m.G1
	ad = 0
	if base.B2i32(bi == ad)|base.B2i32(F == ad) != 0 {
		goto Q
	}
	H = l
R:
	bl = m.G1
	if bl == 0 {
		n = H
		goto c
	}
	ae = x
	I = H
S:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(F == 1) != 0 {
		goto T
	}
	ag = I
U:
	n = ag
c:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	ah = n
W:
	J = ah
X:
	br = m.G1
	if br == 0 {
		goto Y
	}
	ai = J
Z:
	y = ai
b:
	bt = m.G1
	if bt == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		goto v
	}
	an = am
	goto B
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	aY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	j = aX
	Y = aY
	Z = aZ
	goto F
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = al
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	am = 0
	goto d
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	F = a6
	goto H
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	v = 0
	G = a9 & 128
	goto J
K:
	if G != 0 {
		y = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bb = base.B2i32(w == 0)
	if w == 0 {
		y = v
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	e = bd
	f = bc
	k = w
	aa = bb
	goto L
M:
	if e != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(f)))
		l = ab
		ac = base.B2i32(ab == e)
		goto N
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if bf&31 == 0 {
		J = f
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+36)))
	n = bg
	goto c
O:
	if ac != 0 {
		ae = e
		I = l
		goto S
	}
	x = (e - l) >> 2
	goto P
Q:
	m.StepsLeft = b - 1
	bj = Fn4028(m, k, x)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aj = x
		ak = l
		al = 0
		goto e
	}
	H = bj
	goto R
T:
	m.StepsLeft = b - 1
	bn = Fn4027(m, k, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	bo = m.G1
	if bo == af {
		aj = ae
		ak = I
		al = af
		goto e
	}
	ag = bn
	goto U
V:
	if n != 0 {
		y = n
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ah = bq
	goto W
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(J+36)))
	ai = bs
	goto Z
aa:
	am = y
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	goto D
s:
	bG = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	g = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if g == 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	if ao&31 == 5 {
		z = g
		goto ab
	}
f:
	if ao&8192 != 0 {
		goto ac
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ap = bI
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	z = bJ
ab:
	if z == 2 {
		o = i
		goto a
	}
	aq = z + 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if bK&32 == 0 {
		o = aq
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bL
	goto t
ac:
	ap = g + 12
	goto ad
u:
	m.G0 = D + 16
	m.StepsLeft = b
	return o
}
func Fn7188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aC, aD, aE, aF, aG, q, aH, aI, aJ, aK, c, r, f, X, aL int32
	var aM, aN, aO, aP, aQ, aR, g, aS, aT, h, aU, Y, aV, Z, aW, aX int32
	var H, aY, I, aZ, a0, J, aa, a1, i, j, k, a2, ab, a3, d, a4 int32
	var a5, a6, a7, a8, l, a9, ba, bb, bc, bd, ac, ad, ae, K, s, be int32
	var bf, bg, bh, bi, bj, bk, t, bl, bm, af, bn, bo, n, u, v, bp int32
	var ag, bq, ah, br, bs, L, bt, w, bu, ai, x, bv, bw, aj, bx, o int32
	var by, ak, al, N, O, bz, bA, bB, am, bC, an, bD, P, Q, R, S int32
	var bE, bF, bG, bH, bI, bJ, p, bK, bL, bM, ao, ap, bN, T, bO, y int32
	var bP, bQ, aq, bR, ar, bS, bT, bU, bV, bW, as, bX, bY, z, at, bZ int32
	var b0, b1, b2, b3, b4, b5, au, b6, b7, A, b8, av, U, b9, ca, e int32
	var cb, aw, cc, ax, cd, ce, cf, cg, ch, ci, ay, cj, ck, cl, az, cm int32
	var aA, aB, V, cn, co, cp, cq, B, C, D, E, F, cr, cs, ct, cu int32
	var cv, cw, G, cx, cy, cz int32
	_ = co
	W = 0
	aC = m.G1
	if aC == 2 {
		goto e
	}
	c = l0
	r = l1
	f = l2
	X = W
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	g = W
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	h = X
j:
	aU = m.G1
	if h != 0 {
		goto k
	}
	Y = 1
l:
	if Y != 0 {
		goto m
	}
	I = h
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	i = r
	j = f
	k = I
p:
	a2 = m.G1
	if k != 0 {
		goto q
	}
	ab = 1
r:
	if ab != 0 {
		goto s
	}
	y = k
t:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto u
	}
	aq = base.B2i32(1073741823 < uint32(c))
v:
	if bP|aq != 0 {
		goto w
	}
	aB = 1
	V = c<<(uint(aB)%32) | aB
x:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aH
	r = aK
	f = aI
	X = aJ
	goto f
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = F
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	m.StepsLeft = b
	return 0
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	g = aR
	goto h
i:
	aT = *(*int32)(unsafe.Add(a, _consts[74]))
	h = aT
	goto j
k:
	Y = aU
	goto l
m:
	aV = m.G1
	Z = 0
	if base.B2i32(aV == Z)|base.B2i32(g == Z) != 0 {
		goto B
	}
	H = h
C:
	aY = m.G1
	if aY == 0 {
		goto D
	}
E:
	I = H
	goto n
B:
	m.StepsLeft = b - 1
	aW = Fn6292(m, 16874220, 5)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		B = c
		C = r
		D = f
		E = h
		F = 0
		goto a
	}
	H = aW
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[74])) = H
	goto E
o:
	if c == I {
		goto F
	}
	if r != 0 {
		goto G
	}
	J = 4
H:
	aa = f + J
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	i = J
	j = aa
	k = a1
	goto p
F:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(f+8))) = uint8(a0)
	m.StepsLeft = b
	return 0
G:
	J = 0
	goto H
q:
	ab = a2
	goto r
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 1) != 0 {
		goto I
	}
	T = k
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
L:
	y = T
	goto t
I:
	d = 0
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	ac = d
	ad = d
	ae = d
	K = d
	s = d
N:
	be = m.G1
	if be == 2 {
		goto O
	}
	t = d
P:
	bl = m.G1
	if bl == 0 {
		goto Q
	}
	n = ac
	u = ad
	v = ae
R:
	bp = m.G1
	if u != 0 {
		goto S
	}
	ag = 1
T:
	if ag != 0 {
		goto U
	}
	w = n
V:
	bu = m.G1
	if bu == 0 {
		goto W
	}
	x = u
X:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(t == 1) != 0 {
		goto Y
	}
	o = w
Z:
	by = m.G1
	if by == 0 {
		goto aa
	}
	N = x
	O = s
ab:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(t == 2) != 0 {
		goto ac
	}
	am = K
ad:
	bC = m.G1
	if bC == 0 {
		goto ae
	}
af:
	an = o
ag:
	bD = m.G1
	if bD == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = 1
	bN = m.G1
	if bN == ap {
		B = c
		C = i
		D = j
		E = k
		F = ap
		goto a
	}
	T = ao
	goto J
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ac = a9
	ad = ba
	ae = bb
	K = bd
	s = bc
	goto N
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = S
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	ao = 0
	goto c
O:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	t = bk
	goto P
Q:
	bm = m.G0
	af = bm - 16
	m.G0 = af
	bn = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	bo = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	n = bn
	u = base.B2i32(bo == 0)
	v = af
	goto R
S:
	ag = bp
	goto T
U:
	bq = m.G1
	ah = 0
	if base.B2i32(bq == ah)|base.B2i32(t == ah) != 0 {
		goto ai
	}
	L = n
aj:
	bt = m.G1
	if bt == 0 {
		an = L
		goto ag
	}
	w = L
	goto V
ai:
	m.StepsLeft = b - 1
	br = Fn2815(m, n, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		P = n
		Q = u
		R = s
		S = 0
		goto b
	}
	L = br
	goto aj
W:
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ai
	x = ai
	goto X
Y:
	m.StepsLeft = b - 1
	bw = Fn2814(m, x, w, 7, 24)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bx = m.G1
	if bx == aj {
		P = w
		Q = x
		R = s
		S = aj
		goto b
	}
	o = bw
	goto Z
aa:
	ak = o + 20
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = o + 12
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	N = ak
	O = al
	goto ab
ac:
	m.StepsLeft = b - 1
	bA = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		P = o
		Q = N
		R = O
		S = 2
		goto b
	}
	am = bA
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = am
	goto af
ah:
	m.G0 = v + 16
	ao = an
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	goto L
u:
	aq = i
	goto v
w:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 2) != 0 {
		goto ak
	}
	aA = c
al:
	V = aA
	goto x
ak:
	ar = 0
	bS = m.G1
	if bS == 2 {
		goto am
	}
	z = c
	at = ar
an:
	bZ = m.G1
	if bZ == 2 {
		goto ao
	}
	au = ar
ap:
	b6 = m.G1
	if b6 == 0 {
		goto aq
	}
	A = at
ar:
	b8 = m.G1
	av = 0
	if base.B2i32(b8 == av)|base.B2i32(au == av) != 0 {
		goto as
	}
	e = A
at:
	cb = m.G1
	if cb == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cm = m.G1
	if cm == 1 {
		B = c
		C = i
		D = j
		E = y
		F = 2
		goto a
	}
	aA = az
	goto al
am:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(as)))
	bY = *(*int32)(unsafe.Add(a, uint32(as)+4))
	z = bX
	at = bY
	goto an
av:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = A
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	az = 0
	goto d
ao:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	au = b5
	goto ap
aq:
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	A = b7
	goto ar
as:
	U = 1
	m.StepsLeft = b - 1
	b9 = Fn1604(m, A, U, U)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == U {
		goto av
	}
	e = b9
	goto at
au:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw&16384 != 0 {
		goto aw
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = z
	ax = 1
ax:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ax
	az = e
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(e))) = aw&-16744449 | 32768
	ax = z
	goto ax
y:
	m.StepsLeft = b - 1
	co = Fn1428(m, y, V)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		B = V
		C = i
		D = j
		E = y
		F = 3
		goto a
	}
	goto z
A:
	m.StepsLeft = b
	return 0
}
func Fn7219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, al, am, an, ao, ap, p, aq, ar, as, at, x, g, d, K, au int32
	var av, aw, ax, ay, az, aA, f, aB, aC, L, y, aD, aE, aF, N, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, z, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, O, aX, aY, aZ, a0, a1, a2, a3, P, a4, a5, a6, a7, a8, Q int32
	var a9, ba, R, bb, bc, bd, be, bf, A, bg, bh, bi, B, C, S, bj int32
	var bk, bl, bm, bn, bo, bp, D, bq, br, l, bs, q, r, bt, T, bu int32
	var bv, U, bw, s, bx, E, by, bz, V, bA, W, X, bB, bC, bD, bE int32
	var bF, bG, F, bH, bI, bJ, Y, bK, c, bL, n, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, G, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var Z, b6, b7, b8, b9, ca, cb, cc, aa, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, ab, cs, ct, h, ac, cu, o, ad int32
	var t, ae, af, ag, cv, cw, e, u, cx, cy, ah, cz, H, I, cA, J int32
	var ai, cB, aj, ak, cC, cD, cE, cF, cG, cH, cI, cJ, i, j, k, cK int32
	var cL, cM, cN, cO, cP, v, cQ, cR, cS int32
	w = 0
	al = m.G1
	if al == 2 {
		goto k
	}
	x = l0
	g = l1
	d = l2
	K = w
l:
	au = m.G1
	if au == 2 {
		goto m
	}
	f = w
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	L = w
	y = K
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
r:
	aF = m.G1
	N = 0
	if base.B2i32(aF == N)|base.B2i32(f == N) != 0 {
		goto s
	}
b:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	c = d
w:
	bL = m.G1
	if bL != 0 {
		goto x
	}
	n = base.B2i32(c == 0)
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
A:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
c:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
F:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 5) != 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
k:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	x = aq
	g = ar
	d = as
	K = at
	goto l
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = k
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = y
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	m.StepsLeft = b
	return
m:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	f = aA
	goto n
o:
	aC = *(*int32)(unsafe.Add(a, _consts[45]))
	L = base.B2i32(d == 0)
	y = aC
	goto p
q:
	if L != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aE&8 != 0 {
		goto b
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn6784(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		i = g
		j = d
		k = 0
		goto a
	}
	goto b
t:
	aI = m.G1
	if aI == 2 {
		goto I
	}
	z = d
J:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto K
	}
	O = 0
L:
	if base.B2i32(aP == 0)|base.B2i32(O == 0) != 0 {
		goto M
	}
N:
	aY = m.G1
	if aY == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = 1
	a9 = m.G1
	if a9 == Q {
		i = g
		j = d
		k = Q
		goto a
	}
	goto u
I:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	z = aO
	goto J
O:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + P
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + P
	goto e
K:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	O = aW
	goto L
M:
	m.StepsLeft = b - 1
	Fn4984(m, z)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto O
	}
	goto N
v:
	R = 0
	bb = m.G1
	if bb == 2 {
		goto P
	}
	B = g
	C = d
	S = R
Q:
	bj = m.G1
	if bj == 2 {
		goto R
	}
	D = R
S:
	bq = m.G1
	if bq == 0 {
		goto T
	}
	q = C
	r = S
U:
	bt = m.G1
	T = 0
	if base.B2i32(bt == T)|base.B2i32(D == T) != 0 {
		goto V
	}
	U = q
W:
	bw = m.G1
	if bw != 0 {
		goto X
	}
	s = r + 8
Y:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(D == 1) != 0 {
		goto Z
	}
	V = s
aa:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bK = m.G1
	if bK == 1 {
		i = g
		j = d
		k = 2
		goto a
	}
	c = Y
	goto w
P:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = bg
	C = bi
	S = bh
	goto Q
g:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = X
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = r
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	Y = 0
	goto f
R:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	D = bp
	goto S
T:
	br = m.G0
	l = br - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = C
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bs
	q = l + 8
	r = l
	goto U
V:
	m.StepsLeft = b - 1
	bu = Fn5960(m, q)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		W = q
		X = 0
		goto g
	}
	U = bu
	goto W
X:
	s = U
	goto Y
Z:
	E = 1
	m.StepsLeft = b - 1
	by = Fn4440(m, E, s, B)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == E {
		W = s
		X = E
		goto g
	}
	V = by
	goto aa
ab:
	m.G0 = r + 16
	Y = V
	goto f
x:
	n = g
	goto y
z:
	if n != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bN&8 != 0 {
		goto c
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		i = n
		j = c
		k = 3
		goto a
	}
	goto c
C:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	G = c
ad:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto ae
	}
	Z = 0
af:
	if base.B2i32(bY == 0)|base.B2i32(Z == 0) != 0 {
		goto ag
	}
ah:
	b7 = m.G1
	if b7 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ci = m.G1
	if ci == 1 {
		i = n
		j = c
		k = 4
		goto a
	}
	goto D
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	G = bX
	goto ad
ai:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + aa
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = G
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + aa
	goto h
ae:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	Z = b5
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4984(m, G)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ai
	}
	goto ah
E:
	*(*int32)(unsafe.Add(a, uint32(y+x<<2+204))) = c
	goto F
G:
	cl = m.G1
	if cl == 2 {
		goto aj
	}
	ab = 0
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
am:
	cB = m.G1
	aj = 0
	if base.B2i32(cB == aj)|base.B2i32(ab == aj) != 0 {
		goto an
	}
ao:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
i:
	cJ = m.G1
	if cJ == 1 {
		i = n
		j = c
		k = 5
		goto a
	}
	goto H
aq:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ak
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	goto i
aj:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ab = cr
	goto ak
al:
	ct = m.G0
	h = ct - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&30 != 2 {
		goto j
	}
	if ac&4096 != 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	o = cu
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = o | 4096
	if ad == o {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == t {
		goto as
	}
	ae = t
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if o != t {
		o = t
		goto ar
	}
j:
	af = *(*int32)(unsafe.Add(a, _consts[29]))
	if af == 0 {
		goto au
	}
	e = af
av:
	u = *(*int32)(unsafe.Add(a, uint32(e+132)))
	cx = *(*int32)(unsafe.Add(a, uint32(e+136)))
	if u != cx {
		goto aw
	}
	ah = e + 128
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if u != 0 {
		goto ax
	}
	H = 64
ay:
	m.StepsLeft = b - 1
	I = Fn8212(m, cz, H<<2)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = H
	*(*int32)(unsafe.Add(a, uint32(ah))) = I
	cA = *(*int32)(unsafe.Add(a, uint32(e+132)))
	J = cA
	ai = I
az:
	*(*int32)(unsafe.Add(a, uint32(e+132))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(ai+J<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 8
d:
	m.G0 = h + 16
	goto i
as:
	ae = ad
	goto at
au:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	cv = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	e = cw
	goto av
aw:
	cy = *(*int32)(unsafe.Add(a, uint32(e+128)))
	J = u
	ai = cy
	goto az
ax:
	H = u << 1
	goto ay
an:
	ak = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16778590, ak)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aq
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7222(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var t, u, v, w, x, y, z, A, B, af, ag, ah, ai, aj, ak, al int32
	var C, am, an, g, D, f, E, F, G, H, I, J, i, ao, K, ap int32
	var aq, j, ar, L, as, N, at, k, l, h, n, o, p, q, r, s int32
	var au, O, av, aw, ax, P, Q, ay, az, aA, aB, aC, aD, e, aE, aF int32
	var aG int32
	c = 0
	R = m.G1
	if R == 2 {
		goto a
	}
	t = l0
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
b:
	af = m.G1
	if af == 2 {
		goto c
	}
	C = c
d:
	am = m.G1
	if am == 0 {
		goto e
	}
	k = t
	l = u
	h = v
	n = w
	o = x
	p = y
	q = z
	r = A
	s = B
f:
	au = m.G1
	O = 0
	if base.B2i32(au == O)|base.B2i32(C == O) != 0 {
		goto g
	}
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 36
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+32))
	t = W
	u = ae
	v = X
	w = Z
	x = Y
	y = aa
	z = ab
	A = ac
	B = ad
	goto b
j:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 36
	m.StepsLeft = b
	return 0
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	C = al
	goto d
e:
	an = m.G0
	g = an - 16
	m.G0 = g
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[45]))
	E = *(*int32)(unsafe.Add(a, uint32(f+620)))
	if E != 0 {
		goto k
	}
	J = D
l:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f+628))))
	if 5 <= uint32(i) {
		goto m
	}
	K = 0
n:
	ap = *(*int32)(unsafe.Add(a, uint32(f+624)))
	aq = *(*int32)(unsafe.Add(a, uint32(f+652)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f+668))))
	if 5 <= uint32(j) {
		goto o
	}
	L = 0
p:
	as = *(*int32)(unsafe.Add(a, _consts[45]))
	N = as + 720
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = at<<3 + 16 - 16
	k = int32(int64(L)+int64(int32(12)<<(uint(j)%32))) + 24
	l = aq<<3 + 16
	h = g
	n = int32(int64(K)+int64(int32(12)<<(uint(i)%32))) + 24
	o = J
	p = N
	q = g + 12
	r = 260
	s = ap
	goto f
k:
	F = E
	G = D
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G + 8
	I = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if I != 0 {
		F = I
		G = H
		goto q
	}
	J = H
	goto l
m:
	ao = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[75])))
	K = ao << 2
	goto n
o:
	ar = *(*int32)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[75])))
	L = ar << 2
	goto p
g:
	m.StepsLeft = b - 1
	Fn6331(m, p, 4078, q)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto j
	}
	goto h
i:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = 16
	m.G0 = h + P
	if s != 0 {
		goto r
	}
	Q = 0
s:
	m.StepsLeft = b
	return ax + (l + (o + r + n) + k + Q) + 4792
r:
	Q = P
	goto s
}
func Fn7228(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, as, at, au, av, aw, i, ax, ay, az, aA, d, O, P, Q, aB int32
	var aC, aD, aE, aF, aG, aH, e, aI, aJ, R, z, f, A, aK, B, S int32
	var C, T, U, aL, g, V, aM, D, E, aN, aO, F, W, X, aP, Y int32
	var Z, aQ, aa, j, k, c, aR, aS, l, n, aT, ab, aU, aV, aW, aX int32
	var aY, ac, aZ, a0, G, H, a1, a2, a3, a4, a5, a6, a7, ad, a8, a9 int32
	var I, ba, ae, bb, bc, bd, be, bf, bg, bh, af, bi, bj, bk, bl, ag int32
	var ah, bm, ai, o, p, bn, bo, q, r, bp, aj, bq, ak, al, br, am int32
	var s, t, bs, u, bt, bu, bv, bw, bx, by, an, bz, bA, J, K, bB int32
	var bC, bD, bE, bF, bG, bH, ao, bI, bJ, L, bK, ap, bL, bM, bN, bO int32
	var bP, bQ, bR, aq, bS, bT, bU, bV, ar, bW, N, bX, bY, bZ, v, w int32
	var x, b0, b1, b2, b3, b4, b5, y, b6, b7, b8 int32
	h = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	d = l0
	O = h
	P = h
	Q = h
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	e = h
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	j = O
	k = P
	c = Q
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	l = j
	n = k
l:
	aT = m.G1
	ab = 0
	if base.B2i32(aT == ab)|base.B2i32(e == ab) != 0 {
		goto m
	}
n:
	ag = l
	ah = n
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	o = ag
	p = ah
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	q = o
	r = p
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	ak = q
	al = r
v:
	br = m.G1
	if br == 0 {
		goto w
	}
	s = ak
	t = al
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	u = s
z:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	ar = u
C:
	bW = m.G1
	if bW != 0 {
		goto D
	}
	N = c + 4
E:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
e:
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
	d = ax
	O = ay
	P = az
	Q = aA
	goto f
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = x
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	m.StepsLeft = b
	return
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
	goto h
i:
	aJ = m.G0
	R = 16
	z = aJ - R
	m.G0 = z
	f = z + 4
	A = 0
	aK = m.G0
	B = aK - R
	m.G0 = B
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	if S == A {
		goto J
	}
	g = S
K:
	V = g + 156
	if g != 0 {
		goto L
	}
M:
	D = V
	E = g
b:
	m.StepsLeft = b - 1
	aN = Fn2800(m, E)
	a = m.M
	b = m.StepsLeft
	F = D
	W = aN
N:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if X != 0 {
		goto O
	}
	Y = 0
P:
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+9)) = uint16(Z)
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(Z)
	aQ = Y & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aQ)
	m.G0 = B + 16
	aa = *(*int32)(unsafe.Add(a, uint32(d+24)))
	j = base.B2i32(aa == 0)
	k = aa
	c = z
	goto j
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(g+328)))
	F = V
	W = aO
	goto N
J:
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	T = 156
	if C == 0 {
		D = T
		E = A
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if U == 0 {
		D = T
		E = A
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(U+12)))
	g = aL
	goto K
L:
	aM = *(*int32)(unsafe.Add(a, _consts[50]))
	if aM == 0 {
		goto Q
	}
	goto M
O:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(X+8))))
	Y = aP
	goto P
k:
	if j != 0 {
		ag = j
		ah = k
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k+24)))
	l = c + 4
	n = aS
	goto l
m:
	aU = m.G1
	if aU == 2 {
		goto R
	}
	G = l
	H = n
S:
	a1 = m.G1
	if a1 == 2 {
		goto T
	}
	ad = 0
U:
	a8 = m.G1
	if a8 == 0 {
		goto V
	}
	I = H
W:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(ad == ae) != 0 {
		goto X
	}
c:
	bl = m.G1
	if bl == 1 {
		v = l
		w = n
		x = 0
		goto a
	}
	goto n
R:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	G = aZ
	H = a0
	goto S
Y:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(af))) = G
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	goto c
T:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ad = a7
	goto U
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	I = a9
	goto W
X:
	m.StepsLeft = b - 1
	Fn2865(m, G, I)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto Y
	}
	goto c
p:
	ai = *(*int32)(unsafe.Add(a, uint32(d+12)))
	o = base.B2i32(ai == 0)
	p = ai
	goto q
r:
	if o != 0 {
		ak = o
		al = p
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	q = c + 4
	r = bo
	goto s
t:
	m.StepsLeft = b - 1
	Fn2867(m, q, r)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bq = m.G1
	if bq == aj {
		v = q
		w = r
		x = aj
		goto a
	}
	goto u
w:
	am = *(*int32)(unsafe.Add(a, uint32(d+240)))
	s = base.B2i32(am == 0)
	t = am
	goto x
y:
	if s != 0 {
		ar = s
		goto C
	}
	u = c + 4
	goto z
A:
	bu = m.G1
	if bu == 2 {
		goto Z
	}
	J = u
	K = t
aa:
	bB = m.G1
	if bB == 2 {
		goto ab
	}
	ao = 0
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	L = K
ae:
	bK = m.G1
	ap = 0
	if base.B2i32(bK == ap)|base.B2i32(ao == ap) != 0 {
		goto af
	}
d:
	bV = m.G1
	if bV == 1 {
		v = u
		w = t
		x = 2
		goto a
	}
	goto B
Z:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(an)))
	bA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	J = bz
	K = bA
	goto aa
ag:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = J
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = L
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	goto d
ab:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ao = bH
	goto ac
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(K+12)))
	L = bJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2865(m, J, L)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ag
	}
	goto d
D:
	N = t
	goto E
F:
	m.StepsLeft = b - 1
	Fn7227(m, N, d)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		v = ar
		w = N
		x = 3
		goto a
	}
	goto G
H:
	m.G0 = c + 16
	goto I
}
func Fn7263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, O, P, Q, R, S, c, T, U, V, W, X, Y, q, h, g int32
	var r, s, t, Z, aa, ab, ac, ad, ae, af, n, ag, u, o, ah, ai int32
	var v, w, aj, x, ak, y, z, A, i, d, B, C, j, al, D, E int32
	var k, am, F, an, ao, G, ap, aq, H, ar, l, as, at, au, I, av int32
	var p, aw, J, ax, ay, K, az, L, N, aA, aB, aC, aD, aE, aF, e int32
	var aG, aH, aI int32
	f = 0
	O = m.G1
	if O == 2 {
		goto b
	}
	q = l0
	h = l1
	g = l2
	r = f
	s = f
	t = f
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	n = f
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	z = f
	A = s
	i = t
g:
	d = q
	B = z
	C = r
	j = A
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = m.G1
	if al == 0 {
		goto i
	}
	E = B
	k = C
j:
	am = m.G1
	F = 0
	if k&base.B2i32(am == F) == F {
		goto k
	}
	J = d
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = T
	h = U
	g = V
	r = Y
	s = W
	t = X
	goto c
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = N
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 24
	m.StepsLeft = b
	return 0
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	n = af
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(g+4)))
	o = 8
	ah = *(*int32)(unsafe.Add(a, uint32(u+o)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+o)))
	v = *(*int32)(unsafe.Add(a, uint32(ai+o)))
	w = v + 20
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	x = aj & 1
	if x != 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	y = ak
o:
	z = x
	A = y
	i = u
	goto g
n:
	y = w
	goto o
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	E = D
	k = base.B2i32(D == 3)
	goto j
k:
	an = m.G1
	if an == 0 {
		goto p
	}
q:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(n == G) != 0 {
		goto r
	}
	H = d
s:
	ar = m.G1
	if ar == 0 {
		goto t
	}
	l = H
u:
	as = m.G1
	if as == 0 {
		goto v
	}
w:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	p = l
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	J = p
	goto l
p:
	if E != 0 {
		l = d
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 4105
	goto q
r:
	m.StepsLeft = b - 1
	ap = Fn7264(m, d, h, g)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		L = d
		N = 0
		goto a
	}
	H = ap
	goto s
t:
	m.StepsLeft = b
	return 10
v:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 4106
	goto w
x:
	m.StepsLeft = b - 1
	au = Fn7265(m, l, h, g)
	a = m.M
	b = m.StepsLeft
	I = 1
	av = m.G1
	if av == I {
		L = l
		N = I
		goto a
	}
	p = au
	goto y
z:
	m.StepsLeft = b
	return p
m:
	ay = *(*int32)(unsafe.Add(a, uint32(j+4)))
	K = ay + 20
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	d = J
	B = K
	C = k
	j = az
	goto h
}
func Fn7324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, O, P, Q, R, S, d, T, U, V, W, X, Y, Z, aa, h int32
	var f, b, i, l, j, n, o, ab, ac, ad, ae, af, ag, ah, p, ai int32
	var z, aj, ak, g, A, al, am, an, B, q, r, C, ao, ap, aq, ar int32
	var s, t, u, v, w, x, y, as, at, D, au, E, av, F, G, H int32
	var I, J, K, L, N, aw, ax, ay, az, aA, aB, e, aC, aD, aE int32
	k = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	h = l0
	f = l1
	b = l2
	i = l3
	l = l4
	j = l5
	n = k
	o = k
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	p = k
f:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(p == z) != 0 {
		goto g
	}
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	s = f
	t = b
	u = i
	v = l
	w = j
	x = n
	y = o
j:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(p == 1) != 0 {
		goto k
	}
	E = h
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 32
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+28))
	h = T
	f = U
	b = V
	i = W
	l = X
	j = Y
	n = aa
	o = Z
	goto d
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = N
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 32
	m.StepsLeft = c
	return 0
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	p = ah
	goto f
g:
	m.StepsLeft = c - 1
	Fn7259(m, f, b, i, -3)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		F = f
		G = b
		H = i
		I = l
		J = j
		K = n
		L = o
		N = 0
		goto a
	}
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if g != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	B = *(*int32)(unsafe.Add(a, uint32(b+16)))
	q = B
	r = an - B<<2
b:
	C = j & -4
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	aq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = q
	t = ar
	u = r
	v = ao
	w = C
	x = aq
	y = ap
	goto j
n:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A&8192 == 0 {
		al = *(*int32)(unsafe.Add(a, uint32(g+12)))
		am = *(*int32)(unsafe.Add(a, uint32(g+20)))
		q = al
		r = am
		goto b
	}
	q = int32(uint32(A)>>15) & 127
	r = g + 12
	goto b
k:
	m.StepsLeft = c - 1
	at = Fn6987(m, h, w, v, s, u, y, x, 0, t)
	a = m.M
	c = m.StepsLeft
	D = 1
	au = m.G1
	if au == D {
		F = s
		G = t
		H = u
		I = v
		J = w
		K = x
		L = y
		N = D
		goto a
	}
	E = at
	goto l
m:
	m.StepsLeft = c
	return E
}
func Fn7338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, G, H, I, J, K, b, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, g, h, d, i, u, v, w, x, y, z, A, B int32
	var C, Z, aa, ab, ac, ad, ae, af, D, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, j, k, l, n, o, p, q, r, s, t, ar, E int32
	var as, at, F, au, av, aw, ax, ay, az, aA, c, aB, aC, aD int32
	e = 0
	G = m.G1
	if G == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	u = e
	v = e
	w = e
	x = e
	y = e
	z = e
	A = e
	B = e
	C = e
b:
	Z = m.G1
	if Z == 2 {
		goto c
	}
	D = e
d:
	ag = m.G1
	if ag == 0 {
		goto e
	}
	j = d
	k = u
	l = v
	n = w
	o = x
	p = y
	q = z
	r = A
	s = B
	t = C
f:
	ar = m.G1
	E = 0
	if base.B2i32(ar == E)|base.B2i32(D == E) != 0 {
		goto g
	}
	F = g
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 52
	K = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = L
	h = N
	d = O
	i = P
	u = Y
	v = Q
	w = R
	x = S
	y = T
	z = U
	A = V
	B = W
	C = X
	goto b
j:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aA)))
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
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 52
	m.StepsLeft = f
	return 0
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	D = af
	goto d
e:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	al = *(*int32)(unsafe.Add(a, uint32(d+16)))
	am = *(*int32)(unsafe.Add(a, uint32(d+20)))
	an = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ap = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aq = *(*int32)(unsafe.Add(a, uint32(d+36)))
	j = aq
	k = ap
	l = ah
	n = ai
	o = aj
	p = ak
	q = al
	r = am
	s = an
	t = ao
	goto f
g:
	m.StepsLeft = f - 1
	as = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, t, k, j)
	a = m.M
	f = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto j
	}
	F = as
	goto h
i:
	m.StepsLeft = f
	return F
}
func Fn7363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, X, Y, Z, aa, ab, c, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var h, D, b, k, l, n, o, p, q, al, am, an, ao, ap, aq, ar int32
	var r, as, at, i, au, av, s, t, E, F, G, aw, H, I, ax, j int32
	var u, ay, J, K, az, aA, g, v, aB, aC, aD, aE, aF, aG, aH, aI int32
	var w, x, y, z, A, B, C, aJ, aK, L, aL, N, aM, O, P, Q int32
	var R, S, T, U, V, W, aN, aO, aP, aQ, aR, aS, d, aT, aU, aV int32
	f = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	h = l0
	D = l1
	b = l2
	k = l3
	l = f
	n = f
	o = f
	p = f
	q = f
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	r = f
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	i = D
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	j = h
	u = i
j:
	ay = m.G1
	J = 0
	if base.B2i32(ay == J)|base.B2i32(r == J) != 0 {
		goto k
	}
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	g = j
	v = u
a:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	w = v
	x = b
	y = l
	z = n
	A = o
	B = p
	C = q
o:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
	N = g
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 36
	ab = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h = ac
	D = ad
	b = ae
	k = af
	l = ak
	n = ag
	o = ah
	p = ai
	q = aj
	goto d
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = W
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = R
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 36
	m.StepsLeft = e
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	r = ar
	goto f
g:
	at = *(*int32)(unsafe.Add(a, _consts[29]))
	i = at
	goto h
i:
	if i != 0 {
		g = h
		v = i
		goto a
	}
	av = m.G0
	s = 16
	t = av - s
	m.G0 = t
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E+28)))
	G = *(*int32)(unsafe.Add(a, uint32(F+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(F+s)))
	H = *(*int32)(unsafe.Add(a, uint32(aw+32)))
	m.G0 = t + s
	I = base.B2i32(H == G)
	if H == G {
		g = h
		v = I
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[76]))
	j = ax
	u = I
	goto j
k:
	K = 0
	m.StepsLeft = e - 1
	Fn2345(m, j, 16811110, K)
	a = m.M
	e = m.StepsLeft
	az = m.G1
	if az == 1 {
		O = j
		P = u
		Q = b
		R = l
		S = n
		T = o
		U = p
		V = q
		W = K
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+24)))
	w = aC
	x = aI
	y = aH
	z = aD
	A = aE
	B = aF
	C = aG
	goto o
p:
	m.StepsLeft = e - 1
	aK = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, w, z, A, B, C, y, x)
	a = m.M
	e = m.StepsLeft
	L = 1
	aL = m.G1
	if aL == L {
		O = g
		P = w
		Q = x
		R = y
		S = z
		T = A
		U = B
		V = C
		W = L
		goto b
	}
	N = aK
	goto q
r:
	m.StepsLeft = e
	return N
}
func Fn7437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, I, J, K, L, d, N, O, P, Q, R, S, T, h, f int32
	var j, r, k, s, l, U, V, W, X, Y, Z, aa, t, ab, ac, u int32
	var i, ad, v, ae, af, w, ag, x, y, ah, z, n, o, p, ai, A int32
	var aj, ak, al, am, an, B, ao, ap, c, C, aq, ar, q, as, at, au int32
	var av, aw, ax, ay, az, D, aA, aB, aC, aD, aE, aF, aG, aH, aI, E int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, F, aU, G, aV, aW int32
	var aX, aY, aZ, a0, e, a1, a2, a3 int32
	g = 0
	H = m.G1
	if H == 2 {
		goto e
	}
	h = l0
	f = l1
	j = l2
	r = g
	k = g
	s = g
	l = g
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	t = g
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	i = r
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
	v = k
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	n = v
	o = s
	p = l
n:
	ai = m.G1
	A = 0
	if base.B2i32(ai == A)|base.B2i32(t == A) != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
a:
	aS = m.G1
	if aS == 0 {
		goto r
	}
c:
	aT = m.G1
	if aT == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
e:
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
	h = N
	f = O
	j = R
	r = T
	k = P
	s = S
	l = Q
	goto f
u:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 28
	m.StepsLeft = b
	return
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	t = aa
	goto h
i:
	ac = m.G0
	u = ac - 16
	m.G0 = u
	i = u
	goto j
k:
	if k != 0 {
		goto c
	}
	v = f + 40
	goto l
m:
	if l != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+184)))
	if af == 0 {
		goto a
	}
	w = f + 168
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if ag == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	y = x + 28
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[77]))) = 0
	n = w
	o = z + 112
	p = y
	goto n
o:
	aj = m.G1
	if aj == 2 {
		goto v
	}
	c = o
	C = 0
w:
	aq = m.G0
	ar = m.G1
	if ar != 0 {
		goto x
	}
	q = aq
y:
	as = m.G1
	at = m.G1
	if at == 2 {
		goto z
	}
	D = 0
A:
	if base.B2i32(as == 0)|base.B2i32(D == 0) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aM = m.G1
	if aM == 1 {
		goto u
	}
	goto p
E:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = q
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 8
	goto d
v:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	ap = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = ao
	C = ap
	goto w
x:
	q = C
	goto y
z:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	D = az
	goto A
B:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	switch aA {
	case 0:
		goto F
	case 1:
		goto G
	default:
	case 3:
		goto H
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = m.G1
	if aB == 1 {
		goto E
	}
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 24584
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[82])) = c
	m.StepsLeft = b - 1
	Fn8223(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
H:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 2
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	goto b
G:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 2
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	goto b
D:
	m.G0 = q
	goto d
q:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+24)))
	aQ = m.G0
	*(*int32)(unsafe.Add(a, uint32(aP+104))) = aQ - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if aR != 0 {
		goto I
	}
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = h
	goto c
s:
	F = f + 48
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aU + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	m.G0 = i + 16
	goto t
}
func Fn7487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ag, ah, ai, aj, ak, h, al, am, an, ao, ap, o, c, K, L int32
	var B, aq, ar, as, at, au, av, aw, i, ax, ay, C, N, D, E, az int32
	var O, p, aA, aB, aC, aD, aE, q, aF, aG, aH, aI, d, f, j, P int32
	var aJ, aK, aL, aM, aN, aO, aP, F, aQ, g, aR, aS, Q, R, S, r int32
	var s, aT, G, T, aU, U, aV, aW, aX, V, aY, W, t, u, aZ, a0 int32
	var H, a1, X, a2, a3, Y, Z, aa, ab, a4, a5, a6, a7, a8, a9, v int32
	var ba, bb, bc, ac, bd, k, be, bf, bg, I, ad, ae, w, bh, bi, x int32
	var bj, af, bk, bl, J, bm, bn, bo, e, bp, bq, br, bs, y, z, A int32
	var bt, bu, bv, bw, bx, by, l, bz, bA, bB int32
	n = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	o = l0
	c = l1
	K = n
	L = n
	B = n
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	i = n
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	D = K
	E = L
k:
	az = m.G1
	O = 0
	if base.B2i32(az == O)|base.B2i32(i == O) != 0 {
		goto l
	}
	k = B
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	w = o
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	x = w
q:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	J = x
u:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	e = J
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
y:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = al
	c = ap
	K = am
	L = an
	B = ao
	goto g
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = A
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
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
	i = aw
	goto i
j:
	ay = m.G0
	C = ay - 16
	m.G0 = C
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = N
	D = C
	E = N
	goto k
l:
	p = 0
	aA = m.G1
	if aA == 2 {
		goto C
	}
	d = o
	f = 18012304
	j = p
	P = p
D:
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	F = p
F:
	aQ = m.G1
	if aQ != 0 {
		goto G
	}
	g = base.B2i32(d == 0)
H:
	aR = m.G1
	if aR == 0 {
		goto I
	}
	S = p
	r = j
	s = g
J:
	aT = m.G1
	if aT == 0 {
		goto K
	}
L:
	aU = m.G1
	U = 0
	if base.B2i32(aU == U)|base.B2i32(F == U) != 0 {
		goto M
	}
N:
	aW = m.G1
	if aW == 0 {
		goto O
	}
P:
	aX = m.G1
	if aX == 0 {
		goto Q
	}
	t = r
	u = s
b:
	aZ = m.G1
	if aZ == 0 {
		goto R
	}
	H = f
S:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(F == 1) != 0 {
		goto T
	}
U:
	a3 = m.G1
	if a3 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G1
	if bd == 1 {
		y = o
		z = B
		A = 0
		goto a
	}
	k = ac
	goto m
C:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = aF
	f = aG
	j = aI
	P = aH
	goto D
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ab
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	ac = 0
	goto d
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	F = aP
	goto F
G:
	g = P
	goto H
I:
	if g != 0 {
		t = j
		u = g
		goto b
	}
	if d&3 != 0 {
		t = j
		u = g
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 12 {
		t = j
		u = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16)))
	R = Q & -2
	S = R
	r = Q
	s = R
	goto J
K:
	G = S
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == G {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if T != 0 {
		G = T
		goto W
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn2371(m, s, f)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		Y = f
		Z = r
		aa = s
		ab = 0
		goto e
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	V = d + 20
	if r&1 != 0 {
		goto X
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aY
Y:
	ac = W
	goto d
X:
	W = V
	goto Y
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	H = a0
	goto S
T:
	m.StepsLeft = b - 1
	Fn2372(m, d, H)
	a = m.M
	b = m.StepsLeft
	X = 1
	a2 = m.G1
	if a2 == X {
		Y = H
		Z = t
		aa = u
		ab = X
		goto e
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 != 12 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = bg & -2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 17997472 {
		ae = 6
		goto aa
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if ad != 0 {
		I = ad
		goto Z
	}
c:
	ae = 0
aa:
	w = ae
	goto o
p:
	if w != 0 {
		J = w
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	x = bi
	goto q
r:
	m.StepsLeft = b - 1
	Fn2345(m, x, 16885125, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	bk = m.G1
	if bk == af {
		y = x
		z = k
		A = af
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	bn = Fn2944(m, 28)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		y = J
		z = k
		A = 2
		goto a
	}
	e = bn
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4252
	*(*int64)(unsafe.Add(a, uint32(e))) = 282020437557249
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	goto y
z:
	m.StepsLeft = b - 1
	Fn7450(m, E, e)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		y = e
		z = k
		A = 3
		goto a
	}
	goto A
B:
	m.G0 = D + 16
	m.StepsLeft = b
	return c
}
func Fn7549(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, d, ag, ah, ai, aj, ak, al, am, c, r int32
	var D, s, E, i, j, an, ao, ap, aq, ar, as, at, t, au, F, l int32
	var e, av, G, f, n, aw, ax, H, u, o, v, I, J, ay, k, p int32
	var q, az, K, aA, aB, w, aC, x, L, N, O, aD, y, z, A, B int32
	var aE, P, aF, aG, aH, aI, aJ, aK, aL, Q, aM, aN, aO, aP, aQ, aR int32
	var aS, R, aT, aU, C, aV, S, T, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var U, a4, a5, a6, a7, a8, V, a9, ba, W, X, Y, Z, aa, bb, bc int32
	var bd, be, bf, bg, g, bh, bi, bj int32
	_ = aW
	h = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	c = l0
	r = l1
	D = h
	s = h
	E = h
	i = h
	j = h
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	t = h
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	l = D
	e = E
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	f = l
	n = s
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	k = n
	p = i
	q = j
l:
	az = m.G1
	K = 0
	if base.B2i32(az == K)|base.B2i32(t == K) != 0 {
		goto m
	}
	w = f
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
p:
	x = w
	L = k
	N = p
	O = q
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	y = x
	z = L
	A = N
	B = O
a:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
t:
	ba = m.G1
	if ba == 0 {
		goto u
	}
	m.StepsLeft = b
	return
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ag
	r = am
	D = ah
	s = ai
	E = aj
	i = ak
	j = al
	goto d
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Z
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 28
	m.StepsLeft = b
	return
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	t = at
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.B2i32(F == -1)
	e = F
	goto h
i:
	if l != 0 {
		y = l
		z = s
		A = i
		B = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = G
	n = base.B2i32(uint32(G) <= uint32(e))
	goto j
k:
	if n == 0 {
		goto v
	}
	H = 1
	if uint32(f) <= uint32(H) {
		goto w
	}
	u = f
x:
	if e != 0 {
		goto y
	}
	I = u
z:
	J = c + 8
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	k = I
	p = ay
	q = J
	goto l
v:
	ax = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x = ax
	L = n
	N = i
	O = j
	goto q
w:
	u = H
	goto x
y:
	o = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o < 0 {
		y = f
		z = o
		A = i
		B = j
		goto a
	}
	v = o << 1
	if uint32(v) <= uint32(e) {
		o = v
		goto A
	}
	I = v
	goto z
m:
	m.StepsLeft = b - 1
	aA = Fn2962(m, p, k, f)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		W = f
		X = k
		Y = p
		Z = q
		aa = 0
		goto b
	}
	w = aA
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = k
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	*(*uint8)(unsafe.Add(a, uint32(x+e))) = uint8(r)
	m.StepsLeft = b
	return
s:
	P = 0
	aF = m.G1
	if aF == 2 {
		goto B
	}
	Q = P
C:
	aM = m.G1
	if aM == 2 {
		goto D
	}
	R = P
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	C = Q
G:
	aV = m.G1
	S = 0
	if base.B2i32(aV == S)|base.B2i32(R == S) != 0 {
		goto H
	}
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
K:
	V = 1
	a9 = m.G1
	if a9 == V {
		W = y
		X = z
		Y = A
		Z = B
		aa = V
		goto b
	}
	goto t
B:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	Q = aL
	goto C
L:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + U
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = C
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + U
	goto K
D:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	R = aS
	goto E
F:
	aU = *(*int32)(unsafe.Add(a, _consts[57]))
	C = aU
	goto G
H:
	T = 1
	m.StepsLeft = b - 1
	aW = Fn8174(m, 16965872, 33, T, C)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == T {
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
func Fn7586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, J, K, L, N, O, n, P, Q, h, e, R, S, T, U, V int32
	var W, X, o, Y, p, Z, q, r, s, i, j, t, u, k, v, f int32
	var w, x, y, aa, z, A, ab, ac, ad, ae, af, ag, ah, B, ai, aj int32
	var ak, al, am, an, ao, C, ap, aq, c, l, ar, D, as, at, au, av int32
	var aw, ax, ay, az, E, aA, aB, aC, aD, aE, aF, aG, d, aH, F, aI int32
	var aJ, G, H, aK, aL, aM, aN, aO, aP, I, aQ, aR, aS int32
	_ = as
	g = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	h = l2
	e = g
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	o = g
e:
	Y = m.G1
	if Y != 0 {
		goto f
	}
	p = base.B2i32(l1 == 0)
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	aa = m.G1
	z = 0
	if base.B2i32(aa == z)|base.B2i32(o == z) != 0 {
		goto j
	}
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	d = e
a:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = P
	e = Q
	goto c
n:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = e
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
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
	o = X
	goto e
f:
	p = g
	goto g
h:
	if p == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return 0
o:
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 0 <= q {
		goto q
	}
	if l1 < 0 {
		goto i
	}
	r = 4
	if uint32(r) <= uint32(l1) {
		goto r
	}
	s = l1
s:
	i = l0
	j = 0
	t = e
	u = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[83]))))
	if j != 0 {
		goto u
	}
	f = k & int32(base.Ui32(int32(255))>>(uint(v)%32))
v:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+j<<4)+uint32(_consts[84]))))
	if w == 0 {
		goto w
	}
	x = 1
	y = u - x
	if y != 0 {
		i = i + x
		j = w
		t = f
		u = y
		goto t
	}
	d = 0
	goto a
q:
	m.StepsLeft = b
	return base.B2i32(uint32((q-65)&255) < 26)
r:
	s = r
	goto s
w:
	if uint32(f) <= 130047 {
		d = f
		goto a
	}
	goto p
u:
	f = k&63 | t<<6
	goto v
j:
	A = 0
	ab = m.G1
	if ab == 2 {
		goto x
	}
	B = A
y:
	ai = m.G1
	if ai == 2 {
		goto z
	}
	C = A
A:
	ap = m.G1
	if ap == 0 {
		goto B
	}
	l = B
C:
	ar = m.G1
	D = 0
	if base.B2i32(ar == D)|base.B2i32(C == D) != 0 {
		goto D
	}
E:
	au = m.G1
	if au == 0 {
		goto F
	}
G:
	aF = m.G1
	if aF == 1 {
		goto n
	}
	goto k
x:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	B = ah
	goto y
H:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + E
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = l
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + E
	goto G
z:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	C = ao
	goto A
B:
	aq = m.G0
	c = aq - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 335
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16787169
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16886485
	*(*int32)(unsafe.Add(a, uint32(c))) = 16922293
	l = c
	goto C
D:
	m.StepsLeft = b - 1
	as = Fn8169(m, 18622928, 16974679, l)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto H
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	F = 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>8))+uint32(_consts[85]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(F)%32))&31|aI<<5)+uint32(_consts[86]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d&7|aJ<<(uint(F)%32))+uint32(_consts[87]))))
	H = 4
	m.StepsLeft = b
	return base.B2i32(uint32(int32(uint32(G&240)>>(uint(H)%32))) <= uint32(h)) & int32(uint32(G&H)>>2)
}
func Fn7617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, A, B, C, D, E, c, F, G, H, I, J, K, L, N, O int32
	var h, j, k, l, n, o, p, s, q, P, Q, R, S, T, U, V int32
	var t, W, u, e, v, X, Y, r, w, x, i, Z, y, aa, ab, z int32
	var b, ac, ad, ae, af, ag, ah, ai, aj, d, ak, al, am int32
	var an, ao, ap, aq int64
	g = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	s = g
	q = g
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	t = g
e:
	W = m.G1
	if W == 0 {
		goto f
	}
	e = s
	v = g
g:
	X = m.G1
	if X == 0 {
		goto h
	}
i:
	Z = m.G1
	y = 0
	if base.B2i32(Z == y)|base.B2i32(t == y) != 0 {
		goto j
	}
	z = e
k:
	b = z
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 36
	E = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = F
	j = O
	k = H
	l = I
	n = J
	o = K
	p = L
	s = N
	q = G
	goto c
n:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 36
	m.StepsLeft = f
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = V
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	e = u
	v = base.B2i32(u == 0)
	goto g
h:
	if v != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	r = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = Y - r
	x = e + r
	i = (-12 - x) & 3
	if uint32(w) < uint32(i) {
		goto a
	}
	if !(uint32(w-i) < 44) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = i + r + 44
		b = i + (x + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	aa = Fn7533(m, h, 44, 4)
	a = m.M
	f = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto n
	}
	z = aa
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(q)
	ad = 16
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ad)
	an = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	m.StepsLeft = f
	return b
}
func Fn7623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, A, B, C, D, E, c, F, G, H, I, J, K, L, N, O int32
	var g, j, k, l, n, o, p, q, s, P, Q, R, S, T, U, V int32
	var t, W, u, e, v, X, Y, r, w, x, h, Z, y, aa, ab, z int32
	var b, ac, ad, ae, af, ag, ah, ai, aj, d, ak, al, am int32
	var an, ao, ap int64
	i = 0
	A = m.G1
	if A == 2 {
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
	s = i
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	t = i
e:
	W = m.G1
	if W == 0 {
		goto f
	}
	e = s
	v = i
g:
	X = m.G1
	if X == 0 {
		goto h
	}
i:
	Z = m.G1
	y = 0
	if base.B2i32(Z == y)|base.B2i32(t == y) != 0 {
		goto j
	}
	z = e
k:
	b = z
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 36
	E = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = F
	j = O
	k = G
	l = H
	n = I
	o = J
	p = K
	q = L
	s = N
	goto c
n:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 36
	m.StepsLeft = f
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = V
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	e = u
	v = base.B2i32(u == 0)
	goto g
h:
	if v != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	r = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = Y - r
	x = e + r
	h = (-12 - x) & 3
	if uint32(w) < uint32(h) {
		goto a
	}
	if !(uint32(w-h) < 40) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + r + 40
		b = h + (x + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	aa = Fn7533(m, g, 40, 4)
	a = m.M
	f = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto n
	}
	z = aa
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ad = 65
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ad)
	an = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	m.StepsLeft = f
	return b
}
func Fn7772(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, A, B, C, D, j, E, F, c, k, G, H, I, J, K int32
	var L, N, l, O, e, n, P, o, Q, g, R, p, q, S, T, U int32
	var V, W, X, Y, r, Z, aa, ab, ac, ad, ae, af, s, ag, ah, d int32
	var h, ai, t, aj, ak, al, am, an, ao, ap, aq, u, ar, as, at, au int32
	var av, aw, ax, v, ay, w, az, aA, x, i, aB, aC, aD, aE, aF, aG int32
	var aH, y, aI, aJ, aK int32
	_ = aj
	f = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	k = f
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	l = f
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	e = k
	n = f
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	g = c
i:
	R = m.G1
	p = 0
	if base.B2i32(R == p)|base.B2i32(l == p) != 0 {
		goto j
	}
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	v = g
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	w = v
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	x = e
q:
	i = x
a:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = E
	k = F
	goto c
s:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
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
	e = 0
	n = c - 1
	goto g
h:
	switch n {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		i = e
		goto a
	default:
		w = c
		goto o
	case 26, 156, 158, 159, 160, 161, 162, 163:
		v = c
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[88])))
	Q = base.B2i32(o == 0)
	if o == 0 {
		i = e
		goto a
	}
	g = Q
	goto i
j:
	q = 0
	S = m.G1
	if S == 2 {
		goto t
	}
	r = q
u:
	Z = m.G1
	if Z == 2 {
		goto v
	}
	s = q
w:
	ag = m.G1
	if ag == 0 {
		goto x
	}
	h = r
y:
	ai = m.G1
	t = 0
	if base.B2i32(ai == t)|base.B2i32(s == t) != 0 {
		goto z
	}
A:
	al = m.G1
	if al == 0 {
		goto B
	}
C:
	aw = m.G1
	if aw == 1 {
		goto s
	}
	goto k
t:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	r = Y
	goto u
D:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + u
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = h
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + u
	goto C
v:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = af
	goto w
x:
	ah = m.G0
	d = ah - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 13365
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16823413
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(d))) = 16893700
	h = d
	goto y
z:
	m.StepsLeft = b - 1
	aj = Fn8169(m, 18622928, 16974679, h)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b
	return 1
p:
	aA = *(*int32)(unsafe.Add(a, uint32(w*12)+uint32(_consts[88])))
	x = base.B2i32(aA == 0)
	goto q
r:
	m.StepsLeft = b
	return i
}
func Fn7950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, f, g, D, x int32
	var y, ag, ah, ai, aj, ak, al, am, h, an, ao, E, d, ap, F, G int32
	var aq, ar, as, at, au, av, aw, z, ax, ay, az, aA, aB, aC, aD, aE int32
	var H, I, aF, aG, k, aH, aI, aJ, aK, aL, aM, J, aN, aO, aP, aQ int32
	var aR, K, aS, c, aT, l, aU, aV, L, aW, i, aX, N, aY, aZ, O int32
	var a0, n, o, p, a1, a2, a3, P, Q, a4, A, R, a5, a6, S, a7 int32
	var a8, a9, ba, B, q, bb, T, bc, bd, be, bf, bg, bh, bi, bj, C int32
	var bk, bl, bm, bn, bo, bp, bq, br, U, bs, bt, bu, bv, bw, bx, by int32
	var V, bz, bA, bB, bC, bD, bE, bF, bG, r, s, t, u, v, bH, bI int32
	var bJ, bK, bL, bM, j, bN, bO, bP int32
	w = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	f = l0
	g = l1
	D = l2
	x = w
	y = w
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	h = w
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	d = D
h:
	ap = m.G1
	F = 0
	if base.B2i32(ap == F)|base.B2i32(h == F) != 0 {
		goto i
	}
	c = x
j:
	aT = m.G1
	if aT != 0 {
		goto k
	}
	l = d + 12
l:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	i = g
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	n = f
	o = i
	p = l
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	B = n
	q = c
t:
	bb = m.G1
	if B != 0 {
		goto u
	}
	T = 1
v:
	if T != 0 {
		goto w
	}
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ab
	g = af
	D = ac
	x = ad
	y = ae
	goto d
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = v
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	h = am
	goto f
g:
	ao = m.G0
	E = ao - 16
	m.G0 = E
	d = E
	goto h
i:
	G = 0
	aq = m.G1
	if aq == 2 {
		goto z
	}
	z = G
A:
	ax = m.G1
	ay = m.G1
	if ay == 2 {
		goto B
	}
	H = G
C:
	if base.B2i32(ax == 0)|base.B2i32(H == 0) != 0 {
		goto D
	}
	k = z
E:
	aH = m.G1
	if aH == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aS = m.G1
	if aS == 1 {
		r = f
		s = g
		t = x
		u = y
		v = 0
		goto a
	}
	c = K
	goto j
z:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	z = aw
	goto A
G:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + J
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = z
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + J
	K = 0
	goto b
B:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	H = aE
	goto C
D:
	I = 1
	m.StepsLeft = b - 1
	aF = Fn2827(m, I, 52)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == I {
		goto G
	}
	k = aF
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	K = k
	goto b
k:
	l = y
	goto l
m:
	m.StepsLeft = b - 1
	aV = Fn7969(m, f, g, c, l)
	a = m.M
	b = m.StepsLeft
	L = 1
	aW = m.G1
	if aW == L {
		r = f
		s = g
		t = c
		u = l
		v = L
		goto a
	}
	i = aV
	goto n
o:
	N = i + 16
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aY&32 != 0 {
		goto H
	}
	O = N
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	n = O
	o = a0
	p = d + 4
	goto p
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aZ
	goto I
q:
	m.StepsLeft = b - 1
	Fn7972(m, p, n, o, c, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		r = n
		s = o
		t = c
		u = p
		v = 2
		goto a
	}
	goto r
s:
	P = 0
	Q = c + 32
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if a4 != 0 {
		goto J
	}
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = base.B2i32(ba == 0)
	q = a9
	goto t
J:
	A = P
	R = P
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+A+4)))
	m.StepsLeft = b - 1
	Fn2967(m, a6)
	a = m.M
	b = m.StepsLeft
	S = R + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(S) < uint32(a7) {
		A = A + 12
		R = S
		goto L
	}
	goto K
u:
	T = bb
	goto v
w:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
N:
	bF = m.G1
	if bF == 0 {
		goto O
	}
	goto x
M:
	bd = m.G1
	if bd == 2 {
		goto P
	}
	C = q
Q:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto R
	}
	U = 0
S:
	if base.B2i32(bk == 0)|base.B2i32(U == 0) != 0 {
		goto T
	}
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
W:
	bE = m.G1
	if bE == 1 {
		r = B
		s = o
		t = q
		u = p
		v = 3
		goto a
	}
	goto N
P:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	C = bj
	goto Q
X:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + V
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = C
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + V
	goto W
R:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	U = br
	goto S
T:
	m.StepsLeft = b - 1
	Fn2486(m, C, 6, 10)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
}
func Fn7955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, f, g, D, x int32
	var y, ag, ah, ai, aj, ak, al, am, h, an, ao, E, d, ap, F, G int32
	var aq, ar, as, at, au, av, aw, z, ax, ay, az, aA, aB, aC, aD, aE int32
	var H, I, aF, aG, k, aH, aI, aJ, aK, aL, aM, J, aN, aO, aP, aQ int32
	var aR, K, aS, c, aT, l, aU, aV, L, aW, i, aX, N, aY, aZ, O int32
	var a0, n, o, p, a1, a2, a3, P, Q, a4, A, R, a5, a6, S, a7 int32
	var a8, a9, ba, B, q, bb, T, bc, bd, be, bf, bg, bh, bi, bj, C int32
	var bk, bl, bm, bn, bo, bp, bq, br, U, bs, bt, bu, bv, bw, bx, by int32
	var V, bz, bA, bB, bC, bD, bE, bF, bG, r, s, t, u, v, bH, bI int32
	var bJ, bK, bL, bM, j, bN, bO, bP int32
	w = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	f = l0
	g = l1
	D = l2
	x = w
	y = w
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	h = w
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	d = D
h:
	ap = m.G1
	F = 0
	if base.B2i32(ap == F)|base.B2i32(h == F) != 0 {
		goto i
	}
	c = x
j:
	aT = m.G1
	if aT != 0 {
		goto k
	}
	l = d + 12
l:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	i = g
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	n = f
	o = i
	p = l
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	B = n
	q = c
t:
	bb = m.G1
	if B != 0 {
		goto u
	}
	T = 1
v:
	if T != 0 {
		goto w
	}
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ab
	g = af
	D = ac
	x = ad
	y = ae
	goto d
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = v
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	h = am
	goto f
g:
	ao = m.G0
	E = ao - 16
	m.G0 = E
	d = E
	goto h
i:
	G = 0
	aq = m.G1
	if aq == 2 {
		goto z
	}
	z = G
A:
	ax = m.G1
	ay = m.G1
	if ay == 2 {
		goto B
	}
	H = G
C:
	if base.B2i32(ax == 0)|base.B2i32(H == 0) != 0 {
		goto D
	}
	k = z
E:
	aH = m.G1
	if aH == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aS = m.G1
	if aS == 1 {
		r = f
		s = g
		t = x
		u = y
		v = 0
		goto a
	}
	c = K
	goto j
z:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	z = aw
	goto A
G:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + J
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = z
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + J
	K = 0
	goto b
B:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	H = aE
	goto C
D:
	I = 1
	m.StepsLeft = b - 1
	aF = Fn2827(m, I, 52)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == I {
		goto G
	}
	k = aF
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	K = k
	goto b
k:
	l = y
	goto l
m:
	m.StepsLeft = b - 1
	aV = Fn7969(m, f, g, c, l)
	a = m.M
	b = m.StepsLeft
	L = 1
	aW = m.G1
	if aW == L {
		r = f
		s = g
		t = c
		u = l
		v = L
		goto a
	}
	i = aV
	goto n
o:
	N = i + 16
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aY&32 != 0 {
		goto H
	}
	O = N
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	n = O
	o = a0
	p = d + 4
	goto p
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aZ
	goto I
q:
	m.StepsLeft = b - 1
	Fn7980(m, p, n, o, c, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		r = n
		s = o
		t = c
		u = p
		v = 2
		goto a
	}
	goto r
s:
	P = 0
	Q = c + 32
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if a4 != 0 {
		goto J
	}
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = base.B2i32(ba == 0)
	q = a9
	goto t
J:
	A = P
	R = P
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+A+4)))
	m.StepsLeft = b - 1
	Fn2967(m, a6)
	a = m.M
	b = m.StepsLeft
	S = R + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(S) < uint32(a7) {
		A = A + 12
		R = S
		goto L
	}
	goto K
u:
	T = bb
	goto v
w:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
N:
	bF = m.G1
	if bF == 0 {
		goto O
	}
	goto x
M:
	bd = m.G1
	if bd == 2 {
		goto P
	}
	C = q
Q:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto R
	}
	U = 0
S:
	if base.B2i32(bk == 0)|base.B2i32(U == 0) != 0 {
		goto T
	}
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
W:
	bE = m.G1
	if bE == 1 {
		r = B
		s = o
		t = q
		u = p
		v = 3
		goto a
	}
	goto N
P:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	C = bj
	goto Q
X:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + V
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = C
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + V
	goto W
R:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	U = br
	goto S
T:
	m.StepsLeft = b - 1
	Fn2486(m, C, 6, 10)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
}
func Fn7959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ao, ap, aq, ar, as, i, at, au, av, aw, ax, j, k, T, I int32
	var J, ay, az, aA, aB, aC, aD, aE, l, aF, aG, U, d, aH, V, W int32
	var aI, aJ, aK, aL, aM, aN, aO, K, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var X, Y, aX, aY, s, aZ, a0, a1, a2, a3, a4, Z, a5, a6, a7, a8 int32
	var a9, aa, ba, c, bb, t, bc, bd, ab, be, n, bf, ac, bg, bh, ad int32
	var bi, u, v, w, bj, L, bk, bl, bm, bn, bo, f, bp, bq, br, bs int32
	var bt, bu, o, N, p, x, O, P, bv, bw, bx, by, bz, bA, bB, q int32
	var bC, ae, bD, bE, g, bF, bG, af, bH, e, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, y, z, A, bQ, bR, bS, bT, bU, bV, h, bW, bX, bY, bZ int32
	var b0, ag, ah, b1, Q, ai, b2, b3, aj, b4, b5, b6, b7, R, B, b8 int32
	var ak, b9, ca, cb, cc, cd, ce, cf, cg, S, ch, ci, cj, ck, cl, cm int32
	var cn, co, al, cp, cq, cr, cs, ct, cu, cv, am, cw, cx, cy, cz, cA int32
	var cB, cC, cD, C, D, E, F, G, cE, cF, cG, cH, cI, cJ, r, cK int32
	var cL, cM int32
	var an int64
	_ = bJ
	H = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	j = l0
	k = l1
	T = l2
	I = H
	J = H
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	l = H
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	d = T
j:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(l == V) != 0 {
		goto k
	}
	c = I
l:
	bb = m.G1
	if bb != 0 {
		goto m
	}
	t = d + 12
n:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	n = k
p:
	bf = m.G1
	if bf == 0 {
		goto q
	}
	u = j
	v = n
	w = t
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	R = u
	B = c
v:
	b8 = m.G1
	if R != 0 {
		goto w
	}
	ak = 1
x:
	if ak != 0 {
		goto y
	}
z:
	cD = m.G1
	if cD == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = at
	k = ax
	T = au
	I = av
	J = aw
	goto f
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = G
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	m.StepsLeft = b
	return 0
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	l = aE
	goto h
i:
	aG = m.G0
	U = aG - 16
	m.G0 = U
	d = U
	goto j
k:
	W = 0
	aI = m.G1
	if aI == 2 {
		goto B
	}
	K = W
C:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto D
	}
	X = W
E:
	if base.B2i32(aP == 0)|base.B2i32(X == 0) != 0 {
		goto F
	}
	s = K
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		C = j
		D = k
		E = I
		F = J
		G = 0
		goto a
	}
	c = aa
	goto l
B:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	K = aO
	goto C
I:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + Z
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = K
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + Z
	aa = 0
	goto c
D:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	X = aW
	goto E
F:
	Y = 1
	m.StepsLeft = b - 1
	aX = Fn2827(m, Y, 52)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == Y {
		goto I
	}
	s = aX
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	aa = s
	goto c
m:
	t = J
	goto n
o:
	m.StepsLeft = b - 1
	bd = Fn7969(m, j, k, c, t)
	a = m.M
	b = m.StepsLeft
	ab = 1
	be = m.G1
	if be == ab {
		C = j
		D = k
		E = c
		F = t
		G = ab
		goto a
	}
	n = bd
	goto p
q:
	ac = n + 16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if bg&32 != 0 {
		goto J
	}
	ad = ac
K:
	bi = *(*int32)(unsafe.Add(a, uint32(n+12)))
	u = ad
	v = bi
	w = d + 4
	goto r
J:
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bh
	goto K
s:
	L = 0
	bk = m.G1
	if bk == 2 {
		goto L
	}
	o = w
	N = u
	p = v
	x = c
	O = L
	P = L
M:
	bv = m.G1
	if bv == 2 {
		goto N
	}
	q = L
O:
	bC = m.G1
	ae = 0
	if base.B2i32(bC == ae)|base.B2i32(q == ae) != 0 {
		goto P
	}
	g = P
Q:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(q == 1) != 0 {
		goto R
	}
	e = p
S:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 2) != 0 {
		goto T
	}
U:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(q == 3) != 0 {
		goto V
	}
W:
	bN = m.G1
	if bN == 0 {
		goto X
	}
d:
	bZ = m.G1
	if bZ == 1 {
		C = u
		D = v
		E = c
		F = w
		G = 2
		goto a
	}
	goto t
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = bp
	N = bu
	p = bq
	x = br
	O = bs
	P = bt
	goto M
b:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = A
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 24
	goto d
N:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	q = bB
	goto O
P:
	m.StepsLeft = b - 1
	bD = Fn7534(m)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		y = p
		z = P
		A = 0
		goto b
	}
	g = bD
	goto Q
R:
	m.StepsLeft = b - 1
	bG = Fn7719(m, g, N, p, x)
	a = m.M
	b = m.StepsLeft
	af = 1
	bH = m.G1
	if bH == af {
		y = p
		z = g
		A = af
		goto b
	}
	e = bG
	goto S
T:
	m.StepsLeft = b - 1
	bJ = Fn7721(m, e)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		y = e
		z = g
		A = 2
		goto b
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn7973(m, o, e, x, O)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		y = e
		z = g
		A = 3
		goto b
	}
	goto W
X:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if bO == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn7720(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7536(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
Y:
	m.StepsLeft = b - 1
	bP = Fn7689(m, e)
	a = m.M
	b = m.StepsLeft
	if bP != 0 {
		goto aa
	}
	an = 25769803776
ab:
	*(*int64)(unsafe.Add(a, uint32(o))) = an
	goto Z
aa:
	an = 0
	goto ab
u:
	ag = 0
	ah = c + 32
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if b1 != 0 {
		goto ac
	}
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, b5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = base.B2i32(b7 == 0)
	B = b6
	goto v
ac:
	Q = ag
	ai = ag
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+Q+4)))
	m.StepsLeft = b - 1
	Fn2967(m, b3)
	a = m.M
	b = m.StepsLeft
	aj = ai + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(aj) < uint32(b4) {
		Q = Q + 12
		ai = aj
		goto ae
	}
	goto ad
w:
	ak = b8
	goto x
y:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(l == 3) != 0 {
		goto af
	}
ag:
	cC = m.G1
	if cC == 0 {
		goto ah
	}
	goto z
af:
	ca = m.G1
	if ca == 2 {
		goto ai
	}
	S = B
aj:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto ak
	}
	al = 0
al:
	if base.B2i32(ch == 0)|base.B2i32(al == 0) != 0 {
		goto am
	}
an:
	cq = m.G1
	if cq == 0 {
		goto ao
	}
ap:
	cB = m.G1
	if cB == 1 {
		C = R
		D = v
		E = B
		F = w
		G = 3
		goto a
	}
	goto ag
ai:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	S = cg
	goto aj
aq:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + am
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = S
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + am
	goto ap
ak:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	al = co
	goto al
am:
	m.StepsLeft = b - 1
	Fn2486(m, S, 6, 10)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return B
}
func Fn7963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, f, g, D, x int32
	var y, ag, ah, ai, aj, ak, al, am, h, an, ao, E, d, ap, F, G int32
	var aq, ar, as, at, au, av, aw, z, ax, ay, az, aA, aB, aC, aD, aE int32
	var H, I, aF, aG, k, aH, aI, aJ, aK, aL, aM, J, aN, aO, aP, aQ int32
	var aR, K, aS, c, aT, l, aU, aV, L, aW, i, aX, N, aY, aZ, O int32
	var a0, n, o, p, a1, a2, a3, P, Q, a4, A, R, a5, a6, S, a7 int32
	var a8, a9, ba, B, q, bb, T, bc, bd, be, bf, bg, bh, bi, bj, C int32
	var bk, bl, bm, bn, bo, bp, bq, br, U, bs, bt, bu, bv, bw, bx, by int32
	var V, bz, bA, bB, bC, bD, bE, bF, bG, r, s, t, u, v, bH, bI int32
	var bJ, bK, bL, bM, j, bN, bO, bP int32
	w = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	f = l0
	g = l1
	D = l2
	x = w
	y = w
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	h = w
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	d = D
h:
	ap = m.G1
	F = 0
	if base.B2i32(ap == F)|base.B2i32(h == F) != 0 {
		goto i
	}
	c = x
j:
	aT = m.G1
	if aT != 0 {
		goto k
	}
	l = d + 12
l:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	i = g
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	n = f
	o = i
	p = l
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	B = n
	q = c
t:
	bb = m.G1
	if B != 0 {
		goto u
	}
	T = 1
v:
	if T != 0 {
		goto w
	}
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ab
	g = af
	D = ac
	x = ad
	y = ae
	goto d
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = v
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	h = am
	goto f
g:
	ao = m.G0
	E = ao - 16
	m.G0 = E
	d = E
	goto h
i:
	G = 0
	aq = m.G1
	if aq == 2 {
		goto z
	}
	z = G
A:
	ax = m.G1
	ay = m.G1
	if ay == 2 {
		goto B
	}
	H = G
C:
	if base.B2i32(ax == 0)|base.B2i32(H == 0) != 0 {
		goto D
	}
	k = z
E:
	aH = m.G1
	if aH == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aS = m.G1
	if aS == 1 {
		r = f
		s = g
		t = x
		u = y
		v = 0
		goto a
	}
	c = K
	goto j
z:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	z = aw
	goto A
G:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + J
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = z
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + J
	K = 0
	goto b
B:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	H = aE
	goto C
D:
	I = 1
	m.StepsLeft = b - 1
	aF = Fn2827(m, I, 52)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == I {
		goto G
	}
	k = aF
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	K = k
	goto b
k:
	l = y
	goto l
m:
	m.StepsLeft = b - 1
	aV = Fn7969(m, f, g, c, l)
	a = m.M
	b = m.StepsLeft
	L = 1
	aW = m.G1
	if aW == L {
		r = f
		s = g
		t = c
		u = l
		v = L
		goto a
	}
	i = aV
	goto n
o:
	N = i + 16
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aY&32 != 0 {
		goto H
	}
	O = N
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	n = O
	o = a0
	p = d + 4
	goto p
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aZ
	goto I
q:
	m.StepsLeft = b - 1
	Fn7982(m, p, n, o, c, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		r = n
		s = o
		t = c
		u = p
		v = 2
		goto a
	}
	goto r
s:
	P = 0
	Q = c + 32
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if a4 != 0 {
		goto J
	}
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = base.B2i32(ba == 0)
	q = a9
	goto t
J:
	A = P
	R = P
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+A+4)))
	m.StepsLeft = b - 1
	Fn2967(m, a6)
	a = m.M
	b = m.StepsLeft
	S = R + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(S) < uint32(a7) {
		A = A + 12
		R = S
		goto L
	}
	goto K
u:
	T = bb
	goto v
w:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
N:
	bF = m.G1
	if bF == 0 {
		goto O
	}
	goto x
M:
	bd = m.G1
	if bd == 2 {
		goto P
	}
	C = q
Q:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto R
	}
	U = 0
S:
	if base.B2i32(bk == 0)|base.B2i32(U == 0) != 0 {
		goto T
	}
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
W:
	bE = m.G1
	if bE == 1 {
		r = B
		s = o
		t = q
		u = p
		v = 3
		goto a
	}
	goto N
P:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	C = bj
	goto Q
X:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + V
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = C
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + V
	goto W
R:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	U = br
	goto S
T:
	m.StepsLeft = b - 1
	Fn2486(m, C, 6, 10)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
}
func Fn8137(m *base.Module, l0 float64) float64 {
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
	A = Fn8134(m, 0, float64(3.105036184601418e+231))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return A
a:
	B = *(*float64)(unsafe.Add(b, _consts[89]))
	o = *(*float64)(unsafe.Add(b, _consts[90]))
	p = base.F64_add(base.F64_mul(l0, B), o)
	q = base.F64_sub(p, o)
	C = *(*float64)(unsafe.Add(b, _consts[91]))
	D = *(*float64)(unsafe.Add(b, _consts[92]))
	d = base.F64_add(base.F64_mul(q, C), base.F64_add(base.F64_mul(q, D), l0))
	i = base.F64_mul(d, d)
	E = *(*float64)(unsafe.Add(b, _consts[93]))
	F = *(*float64)(unsafe.Add(b, _consts[94]))
	G = *(*float64)(unsafe.Add(b, _consts[95]))
	H = *(*float64)(unsafe.Add(b, _consts[96]))
	g = base.I64_reinterpret_f64(p)
	n = base.I32_wrap_i64(g) << 4 & 2032
	I = *(*float64)(unsafe.Add(b, uint32(n)+uint32(_consts[97])))
	j = base.F64_add(base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(d, E), F)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(d, G), H)), base.F64_add(I, d)))
	y = *(*int64)(unsafe.Add(b, uint32(n)+uint32(_consts[98])))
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
	z = Fn8134(m, 0, float64(1.2882297539194267e-231))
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
func Fn8146(m *base.Module, l0 float64) float64 {
	var f, d, i, j, k, a, l, n, g, o, h, b, p float64
	var c, q int64
	var e int32
	f = float64(0)
	c = base.I64_reinterpret_f64(l0)
	if c <= 4601133429810003967 {
		goto d
	}
	if uint64(c) <= 9218868437227405311 {
		goto a
	}
	return l0
b:
	return p
c:
	g = base.F64_div(a, base.F64_add(a, float64(2)))
	o = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	h = base.F64_mul(g, g)
	b = base.F64_mul(h, h)
	p = base.F64_add(base.F64_mul(l, float64(0.6931471803691238)), base.F64_add(a, base.F64_sub(base.F64_add(base.F64_mul(g, base.F64_add(o, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(h, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), n), o)))
	goto b
a:
	d = base.F64_add(l0, float64(1))
	q = base.I64_reinterpret_f64(d)
	e = base.I32_wrap_i64(int64(uint64(q)>>32)) + 614242
	if uint32(e) <= 1129316351 {
		goto e
	}
	j = f
f:
	k = base.F64_convert_i32_s(int32(uint32(e)>>20) - 1023)
	a = base.F64_add(base.F64_reinterpret_i64(q&4294967295|base.I64_extend_i32_u(e&1048575+1072079006)<<32), float64(-1))
	l = k
	n = base.F64_add(base.F64_mul(k, float64(1.9082149292705877e-10)), j)
	goto c
d:
	if 13830554455654793216 <= uint64(c) {
		goto g
	}
	if uint32(base.I32_wrap_i64(int64(uint64(c)>>31))) < 2034237440 {
		goto h
	}
	if 13822319959671308288 <= uint64(c) {
		goto a
	}
	a = l0
	l = f
	n = f
	goto c
g:
	if base.F64_eq(l0, float64(-1)) != 0 {
		p = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
h:
	return l0
e:
	if 1074790399 < uint32(e) {
		goto i
	}
	i = base.F64_sub(l0, base.F64_add(d, float64(-1)))
j:
	j = base.F64_div(i, d)
	goto f
i:
	i = base.F64_add(base.F64_sub(l0, d), float64(1))
	goto j
}
