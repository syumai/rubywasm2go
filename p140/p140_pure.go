package p140

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p130"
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
	b1 = Fn9848(m, b0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = b1
	F = cq
h:
	base.MemoryCopy(m, E+F, int32(16880048), v)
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
	cb = Fn9848(m, ca)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = cb
	K = cs
i:
	base.MemoryCopy(m, J+K, int32(16875315), w)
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
	D = Fn9851(m, bV, bX)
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
	Fn9849(m, G)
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
	I = Fn9851(m, b5, b7)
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
	Fn9849(m, L)
	a = m.M
	c = m.StepsLeft
	t = aD
	goto f
}
func Fn78(m *base.Module, l0 int32, l1 int32) int32 {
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
	if u == 17187356 {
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
	Fn4019(m, i, 17187356)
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
	am = Fn93(m, o, r)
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
	Fn4020(m, k, 16862408)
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
func Fn279(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ah, ai, aj, ak, al, o, am, an, ao, c, j, N, ap, aq, ar int32
	var as, at, au, av, k, aw, g, ax, ay, O, P, Q, h, e, az, E int32
	var R, aA, S, aB, aC, aD, aE, T, aF, F, aG, i, U, V, aH, W int32
	var aI, aJ, aK, p, aL, aM, aN, aO, aP, q, aQ, aR, aS, X, Y, Z int32
	var aT, aU, aV, aW, aX, aY, aZ, G, a0, a1, H, aa, a2, r, s, I int32
	var a3, ab, a4, a5, d, a6, J, a7, a8, a9, ac, ba, bb, ad, ae, af int32
	var bc, bd, be, bf, bg, bh, t, bi, bj, bk, ag, bl, K, bm, l, u int32
	var v, bn, bo, bp, w, x, y, z, bq, br, bs, bt, bu, bv, A, bw int32
	var bx, by int32
	var bz, f, B, bA, L, C, D float64
	var bB float32
	n = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	c = l0
	j = n
	N = n
	f = float64(0)
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	k = n
i:
	aw = m.G1
	if aw != 0 {
		goto j
	}
	g = base.B2i32(c == 0)
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	Q = n
	h = j
	e = g
m:
	az = m.G1
	if az == 0 {
		goto n
	}
o:
	aA = m.G1
	S = 0
	if base.B2i32(aA == S)|base.B2i32(k == S) != 0 {
		goto p
	}
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
s:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto t
	}
	T = c + 20
	if h&1 == 0 {
		goto u
	}
	F = T
v:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	i = F
	U = base.B2i32(aG&128 == 0)
w:
	if U != 0 {
		goto x
	}
	V = 1
y:
	if V != 0 {
		goto z
	}
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	B = f
C:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	K = i
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
	l = K
	u = h
	v = e
	C = B
c:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
H:
	bp = m.G1
	if bp == 0 {
		goto I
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
	o = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bz = *(*float64)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c = am
	j = ao
	N = an
	f = bz
	goto g
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = z
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*float64)(unsafe.Add(a, uint32(A)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = x
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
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
	k = av
	goto i
j:
	g = N
	goto k
l:
	if g != 0 {
		l = c
		u = j
		v = g
		C = f
		goto c
	}
	if c&3 != 0 {
		l = c
		u = j
		v = g
		C = f
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		l = c
		u = j
		v = g
		C = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = O & -2
	Q = P
	h = O
	e = P
	goto m
n:
	E = Q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17201076 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if R != 0 {
		E = R
		goto J
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17201076)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		w = c
		x = h
		y = e
		D = f
		z = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = c
	U = e
	goto w
u:
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	F = aF
	goto v
x:
	V = aD
	goto y
z:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
L:
	goto A
K:
	m.StepsLeft = b - 1
	Fn371(m, i)
	a = m.M
	b = m.StepsLeft
	W = 1
	aI = m.G1
	if aI == W {
		w = i
		x = h
		y = e
		D = f
		z = W
		goto a
	}
	goto L
B:
	bB = *(*float32)(unsafe.Add(a, uint32(i)+12))
	B = base.F64_promote_f32(bB)
	goto C
D:
	p = 0
	aL = m.G1
	if aL == 2 {
		goto M
	}
	L = B
	X = p
	Y = p
	Z = p
N:
	aT = m.G1
	if aT == 2 {
		goto O
	}
	G = p
P:
	a0 = m.G1
	if a0 == 0 {
		goto Q
	}
	r = X
	s = Y
	I = Z
R:
	a3 = m.G1
	ab = 0
	if base.B2i32(a3 == ab)|base.B2i32(G == ab) != 0 {
		goto S
	}
	d = r
T:
	a6 = m.G1
	if a6 == 0 {
		goto U
	}
	J = s
V:
	a7 = m.G1
	if a7 == 0 {
		goto W
	}
X:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(G == 1) != 0 {
		goto Y
	}
b:
	bb = m.G1
	if bb == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bl = m.G1
	if bl == 1 {
		w = i
		x = h
		y = e
		D = B
		z = 2
		goto a
	}
	K = ag
	goto E
M:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aP)))
	bA = *(*float64)(unsafe.Add(a, uint32(q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	L = bA
	X = aS
	Y = aQ
	Z = aR
	goto N
e:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = af
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*float64)(unsafe.Add(a, uint32(t))) = L
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
	ag = 0
	goto d
O:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	G = aZ
	goto P
Q:
	a1 = m.G0
	H = a1 - 16
	m.G0 = H
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aa
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aa
	s = a2
	I = H
	goto R
S:
	m.StepsLeft = b - 1
	a4 = Fn4462(m, r, s, 4, 20)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		ad = r
		ae = s
		af = 0
		goto e
	}
	d = a4
	goto T
U:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = L
	J = base.B2i32(d == 0)
	goto V
W:
	if J != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if a8&8 != 0 {
		goto b
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	ac = 1
	ba = m.G1
	if ba == ac {
		ad = d
		ae = J
		af = ac
		goto e
	}
	goto b
Z:
	m.G0 = I + 16
	ag = d
	goto d
F:
	m.StepsLeft = b
	return K
G:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16871513)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		w = l
		x = u
		y = v
		D = C
		z = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn367(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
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
func Fn420(m *base.Module, l0 int32, l1 int32) int32 {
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
	dj = Fn7621(m, af, ag, ae)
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
	dn = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = dn
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, aJ, 16910062, 0)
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
	d1 = Fn7621(m, ak, al, aj)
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
	d5 = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = d5
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3993(m, aT, 16910062, 0)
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
	eJ = Fn7621(m, ap, aq, ao)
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
	eN = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = eN
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3993(m, a3, 16910062, 0)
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
	fr = Fn7621(m, au, av, at)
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
	fv = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = fv
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn3993(m, bd, 16910062, 0)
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
	fK = Fn443(m, U)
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
	Fn446(m, ay, be, bg, B, bf)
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
func Fn421(m *base.Module, l0 int32, l1 int32) int32 {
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
	dj = Fn7621(m, af, ag, ae)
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
	dn = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = dn
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, aJ, 16910062, 0)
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
	d1 = Fn7621(m, ak, al, aj)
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
	d5 = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = d5
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3993(m, aT, 16910062, 0)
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
	eJ = Fn7621(m, ap, aq, ao)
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
	eN = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = eN
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3993(m, a3, 16910062, 0)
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
	fr = Fn7621(m, au, av, at)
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
	fv = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = fv
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn3993(m, bd, 16910062, 0)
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
	fK = Fn443(m, B)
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
	Fn446(m, ay, be, bg, U, bf)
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
func Fn536(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, I, J, K, L, f, N, O, P, Q, c, r, s, t, R int32
	var S, T, U, V, W, X, u, Y, v, e, n, Z, w, aa, x, y int32
	var g, o, ab, h, p, ac, z, A, i, q, ad, j, k, ae, B, af int32
	var ag, C, ah, ai, D, E, aj, F, G, ak, al, am, an, ao, ap, aq int32
	var l, ar, as, at int32
	d = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	r = d
	s = d
	t = d
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	u = d
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	e = d
	n = r
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	x = e
	y = n
	g = s
	o = t
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	j = y
	k = o
l:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(u == B) != 0 {
		goto m
	}
	C = j
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
	E = k
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
b:
	ak = m.G1
	if ak == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = N
	r = O
	s = Q
	t = P
	goto d
s:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = b
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto f
g:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	e = v
	n = base.B2i32(3 < uint32(v))
	goto h
i:
	if base.B2i32(n == 0)&base.B2i32(e != 2) != 0 {
		goto b
	}
	w = e - 65533
	switch w {
	case 0, 2:
		goto b
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = aa
	y = w
	g = c + 16
	o = base.I32_extend16_s(e)
	goto j
k:
	h = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		E = o
		goto p
	}
	p = h - 1
	ac = *(*int32)(unsafe.Add(a, uint32(g+p<<2)))
	if ac == 0 {
		h = p
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	z = 1
	A = c + 12
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = z - 1
	q = A + 4
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if ad == 0 {
		z = i
		A = q
		goto u
	}
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + i + 1
	j = i
	k = q
	goto l
m:
	m.StepsLeft = b - 1
	af = Fn531(m, c, j)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto s
	}
	C = af
	goto n
o:
	if C == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = ai << 2
	if D == 0 {
		goto a
	}
	base.MemoryCopy(m, g, k, D)
	m.StepsLeft = b
	return
q:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	if E <= F {
		goto v
	}
	G = 1
w:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(G)
	m.StepsLeft = b
	return
v:
	G = -1
	goto w
r:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto a
}
func Fn578(m *base.Module, l0 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, _consts[3]))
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
	aq = Fn586(m, c)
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
	r = 17213280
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
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = O
	aO = *(*int32)(unsafe.Add(a, uint32(O+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+328)))
	B = aQ
	C = A
	goto N
O:
	m.StepsLeft = b - 1
	aS = Fn4474(m, B, y, z, r)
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
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	u = bd
	goto n
o:
	m.StepsLeft = b - 1
	Fn3993(m, u, 16803471, 0)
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
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	F = bi
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16956860, 0)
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
func Fn678(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	h = am
	q = p
	goto n
o:
	G = 0
	m.StepsLeft = b - 1
	Fn3993(m, h, 16845570, G)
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
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	i = aG
	goto N
O:
	m.StepsLeft = b - 1
	aI = Fn4463(m, i, 8, 40)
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
	Fn4734(m, d, 503, d)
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
	Fn8601(m, j, 0, S)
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
func Fn768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, u, v, w, x, y, d, z, A, B, C, D, E, h, n, k int32
	var c, p, q, F, G, H, I, J, K, L, e, N, O, i, r, P int32
	var o, f, Q, s, R, S, T, t, U, V, W, X, Y, Z, aa, ab int32
	var j, ac, ad, ae, af, ag, ah, g, ai, aj, ak int32
	var al, am int64
	l = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	h = l0
	n = l1
	k = l2
	c = l3
	p = l
	q = l
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	e = l
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	o = p
	f = q
g:
	Q = m.G1
	s = 0
	if base.B2i32(Q == s)|base.B2i32(e == s) != 0 {
		goto h
	}
i:
	S = m.G1
	if S == 0 {
		goto j
	}
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
m:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(e == 2) != 0 {
		goto n
	}
o:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(e == 3) != 0 {
		goto p
	}
q:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(e == 4) != 0 {
		goto r
	}
s:
	ab = m.G1
	if ab == 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
b:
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
	h = z
	n = A
	k = B
	c = C
	p = E
	q = D
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 24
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
	e = L
	goto e
f:
	O = m.G0
	i = O - 32
	m.G0 = i
	if h < 162 {
		goto v
	}
	r = 16847448
w:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	P = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	o = i + 16
	f = i
	goto g
v:
	r = 16846733
	goto w
h:
	m.StepsLeft = b - 1
	Fn6204(m, c, 16976857, o)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		j = 0
		goto a
	}
	goto i
j:
	al = *(*int64)(unsafe.Add(a, uint32(k)))
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(f))) = al
	goto k
l:
	m.StepsLeft = b - 1
	Fn6204(m, c, 16904770, f)
	a = m.M
	b = m.StepsLeft
	t = 1
	U = m.G1
	if U == t {
		j = t
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn6204(m, c, 16993965, 0)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		j = 2
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn887(m, h, n, c)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		j = 3
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn6204(m, c, 16976825, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		j = 4
		goto a
	}
	goto s
t:
	m.G0 = f + 32
	goto u
}
func Fn897(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, I, J, K, L, N, h, O, P, Q, R, c, q, r, s, S int32
	var T, U, V, W, X, Y, t, Z, u, v, e, d, o, aa, ab, ac int32
	var ad, i, w, ae, x, af, y, z, ag, ah, A, ai, B, C, j, D int32
	var aj, ak, E, al, F, g, am, k, an, G, ao, p, l, ap, H, aq int32
	var ar, as, at, au, av, n, aw, ax, ay int32
	f = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	c = l0
	q = f
	r = f
	s = f
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	t = f
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	e = q
	d = r
	o = s
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	i = o
	w = f
i:
	ae = m.G1
	x = 0
	if w&base.B2i32(ae == x) == x {
		goto j
	}
	j = e
	D = i
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	F = j
m:
	g = F
a:
	am = m.G1
	if am == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = O
	q = P
	r = Q
	s = R
	goto c
p:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = z
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	m.StepsLeft = b
	return
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	t = Y
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)+128))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e = u
	d = v
	o = base.B2i32(v == 0)
	goto g
h:
	if o != 0 {
		g = e
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	i = d
	w = base.B2i32(ab == ad)
	goto i
j:
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(t == y) != 0 {
		goto q
	}
r:
	ah = m.G1
	if ah != 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = A
	C = ai
t:
	j = B
	D = C
	goto k
q:
	z = 0
	m.StepsLeft = b - 1
	Fn6343(m, c, 16805652, z)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto p
	}
	goto r
s:
	B = e
	C = i
	goto t
l:
	ak = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ak
	if uint32(d) < 2 {
		g = j
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn4615(m, d)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(c)+128))
	F = al
	goto m
u:
	m.StepsLeft = b - 1
	Fn4615(m, E)
	a = m.M
	b = m.StepsLeft
	goto v
n:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if 2 <= uint32(k) {
		goto w
	}
	p = g
x:
	l = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ap
	if 2 <= uint32(l) {
		goto y
	}
z:
	goto o
w:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn4615(m, k)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c)+128))
	p = ao
	goto x
A:
	m.StepsLeft = b - 1
	Fn4615(m, G)
	a = m.M
	b = m.StepsLeft
	goto B
y:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn4615(m, l)
	a = m.M
	b = m.StepsLeft
	goto z
C:
	m.StepsLeft = b - 1
	Fn4615(m, H)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn950(m *base.Module, l0 int32) int32 {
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
	if O == 17313032 {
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
	Fn4019(m, l, 17313032)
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
	Fn4020(m, c, 16828354)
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
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = bB
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16798143, 0)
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
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ay
	bT = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	az = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.G0 = V + ax
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn3993(m, A, 16884955, 0)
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
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aa = 590
	ab = r
	ac = 591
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
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aI
	ae = aI
	af = ad
	goto am
an:
	m.StepsLeft = b - 1
	cn = Fn4149(m, ae, aa, ab, ac, C)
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
	Fn3993(m, ah, 16793740, 0)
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
func Fn1029(m *base.Module, l0 int32) int32 {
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
	Fn7564(m, c)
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
	f = 17317276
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
	Fn4019(m, t, f)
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
	Fn4020(m, d, C)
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
	Fn4103(m, c)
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
	bi = *(*int32)(unsafe.Add(a, _consts[9]))
	x = bi
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, x, 16848498, 0)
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
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	E = bn
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16862331, 0)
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
func Fn1030(m *base.Module, l0 int32) int32 {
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
	Fn7564(m, c)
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
	f = 17317276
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
	Fn4019(m, t, f)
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
	Fn4020(m, d, C)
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
	Fn4103(m, c)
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
	bi = *(*int32)(unsafe.Add(a, _consts[9]))
	x = bi
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, x, 16848498, 0)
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
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	E = bn
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16859228, 0)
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
func Fn1073(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ae, af, ag, ah, ai, I, aj, ak, c, J, al, am, an, ao, ap int32
	var aq, ar, f, as, i, at, y, j, au, K, z, av, L, aw, ax, q int32
	var ay, az, aA, aB, aC, r, aD, aE, aF, aG, d, g, k, N, aH, aI int32
	var aJ, aK, aL, aM, aN, A, aO, h, aP, aQ, O, P, Q, s, t, aR int32
	var B, R, aS, S, aT, aU, aV, T, aW, U, u, v, aX, aY, C, aZ int32
	var V, a0, a1, W, X, Y, Z, a2, a3, a4, a5, a6, a7, w, a8, a9 int32
	var ba, aa, ab, bb, e, bc, bd, be, ac, bf, l, bg, bh, bi, D, bj int32
	var bk, x, bl, bm, bn, E, F, bo, bp, G, bq, br, bs, n, o, p int32
	var bt, bu, bv, bw, bx, by, ad, bz, bA, bB int32
	H = 0
	ae = m.G1
	if ae == 2 {
		goto g
	}
	c = l0
	J = H
h:
	al = m.G1
	if al == 2 {
		goto i
	}
	f = H
j:
	as = m.G1
	if as != 0 {
		goto k
	}
	i = base.B2i32(c == 0)
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	j = i
n:
	au = m.G1
	if j != 0 {
		goto o
	}
	K = 1
p:
	z = 0
	av = m.G1
	if base.B2i32(av == z)|base.B2i32(f == z) != 0 {
		goto q
	}
	L = z
r:
	if L != 0 {
		goto s
	}
t:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	e = j
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	l = e
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	D = l
A:
	bj = m.G1
	if bj == 0 {
		goto B
	}
	x = c
C:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	E = x
	F = D
d:
	bo = m.G1
	if bo == 0 {
		goto G
	}
	G = E
H:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 8
	ai = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = aj
	J = ak
	goto h
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = p
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = n
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = o
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	m.StepsLeft = b
	return 0
i:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	f = ar
	goto j
k:
	i = J
	goto l
m:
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
	goto n
o:
	K = au
	goto p
q:
	L = K
	goto r
s:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		n = c
		o = j
		p = 0
		goto a
	}
	goto t
u:
	q = 0
	ay = m.G1
	if ay == 2 {
		goto L
	}
	d = c
	g = 17317276
	k = q
	N = q
M:
	aH = m.G1
	if aH == 2 {
		goto N
	}
	A = q
O:
	aO = m.G1
	if aO != 0 {
		goto P
	}
	h = base.B2i32(d == 0)
Q:
	aP = m.G1
	if aP == 0 {
		goto R
	}
	Q = q
	s = k
	t = h
S:
	aR = m.G1
	if aR == 0 {
		goto T
	}
U:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(A == S) != 0 {
		goto V
	}
W:
	aU = m.G1
	if aU == 0 {
		goto X
	}
Y:
	aV = m.G1
	if aV == 0 {
		goto Z
	}
	u = s
	v = t
c:
	aX = m.G1
	if aX == 0 {
		goto aa
	}
	C = g
ab:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(A == 1) != 0 {
		goto ac
	}
ad:
	a1 = m.G1
	if a1 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = 1
	bb = m.G1
	if bb == ab {
		n = c
		o = j
		p = ab
		goto a
	}
	e = aa
	goto v
L:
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
	d = aD
	g = aE
	k = aG
	N = aF
	goto M
f:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = Z
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = X
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	aa = 0
	goto e
N:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	A = aN
	goto O
P:
	h = N
	goto Q
R:
	if h != 0 {
		u = k
		v = h
		goto c
	}
	if d&3 != 0 {
		u = k
		v = h
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ&31 != 12 {
		u = k
		v = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+16)))
	P = O & -2
	Q = P
	s = O
	t = P
	goto S
T:
	B = Q
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == B {
		goto Y
	}
	R = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if R != 0 {
		B = R
		goto af
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4019(m, t, g)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		W = g
		X = s
		Y = t
		Z = 0
		goto f
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	T = d + 20
	if s&1 != 0 {
		goto ag
	}
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aW
ah:
	aa = U
	goto e
ag:
	U = T
	goto ah
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	C = aY
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4020(m, d, C)
	a = m.M
	b = m.StepsLeft
	V = 1
	a0 = m.G1
	if a0 == V {
		W = C
		X = u
		Y = v
		Z = V
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if e == 0 {
		D = e
		goto A
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bd&1 == 0 {
		E = c
		F = e
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(be)+16)))
	bf = base.B2i32(ac&1 == 0)
	if ac&1 == 0 {
		E = bf
		F = e
		goto d
	}
	m.StepsLeft = b
	return e
x:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		n = c
		o = l
		p = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	x = bk
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, x, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		n = x
		o = D
		p = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	G = bp
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16862308, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		n = G
		o = F
		p = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1080(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ae, af, ag, ah, ai, I, aj, ak, c, J, al, am, an, ao, ap int32
	var aq, ar, f, as, i, at, y, j, au, K, z, av, L, aw, ax, q int32
	var ay, az, aA, aB, aC, r, aD, aE, aF, aG, d, g, k, N, aH, aI int32
	var aJ, aK, aL, aM, aN, A, aO, h, aP, aQ, O, P, Q, s, t, aR int32
	var B, R, aS, S, aT, aU, aV, T, aW, U, u, v, aX, aY, C, aZ int32
	var V, a0, a1, W, X, Y, Z, a2, a3, a4, a5, a6, a7, w, a8, a9 int32
	var ba, aa, ab, bb, e, bc, bd, be, ac, bf, l, bg, bh, bi, D, bj int32
	var bk, x, bl, bm, bn, E, F, bo, bp, G, bq, br, bs, n, o, p int32
	var bt, bu, bv, bw, bx, by, ad, bz, bA, bB int32
	H = 0
	ae = m.G1
	if ae == 2 {
		goto g
	}
	c = l0
	J = H
h:
	al = m.G1
	if al == 2 {
		goto i
	}
	f = H
j:
	as = m.G1
	if as != 0 {
		goto k
	}
	i = base.B2i32(c == 0)
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	j = i
n:
	au = m.G1
	if j != 0 {
		goto o
	}
	K = 1
p:
	z = 0
	av = m.G1
	if base.B2i32(av == z)|base.B2i32(f == z) != 0 {
		goto q
	}
	L = z
r:
	if L != 0 {
		goto s
	}
t:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	e = j
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	l = e
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	D = l
A:
	bj = m.G1
	if bj == 0 {
		goto B
	}
	x = c
C:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	E = x
	F = D
d:
	bo = m.G1
	if bo == 0 {
		goto G
	}
	G = E
H:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 8
	ai = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = aj
	J = ak
	goto h
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = p
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = n
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = o
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	m.StepsLeft = b
	return 0
i:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	f = ar
	goto j
k:
	i = J
	goto l
m:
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
	goto n
o:
	K = au
	goto p
q:
	L = K
	goto r
s:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		n = c
		o = j
		p = 0
		goto a
	}
	goto t
u:
	q = 0
	ay = m.G1
	if ay == 2 {
		goto L
	}
	d = c
	g = 17317276
	k = q
	N = q
M:
	aH = m.G1
	if aH == 2 {
		goto N
	}
	A = q
O:
	aO = m.G1
	if aO != 0 {
		goto P
	}
	h = base.B2i32(d == 0)
Q:
	aP = m.G1
	if aP == 0 {
		goto R
	}
	Q = q
	s = k
	t = h
S:
	aR = m.G1
	if aR == 0 {
		goto T
	}
U:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(A == S) != 0 {
		goto V
	}
W:
	aU = m.G1
	if aU == 0 {
		goto X
	}
Y:
	aV = m.G1
	if aV == 0 {
		goto Z
	}
	u = s
	v = t
c:
	aX = m.G1
	if aX == 0 {
		goto aa
	}
	C = g
ab:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(A == 1) != 0 {
		goto ac
	}
ad:
	a1 = m.G1
	if a1 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = 1
	bb = m.G1
	if bb == ab {
		n = c
		o = j
		p = ab
		goto a
	}
	e = aa
	goto v
L:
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
	d = aD
	g = aE
	k = aG
	N = aF
	goto M
f:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = Z
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = X
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	aa = 0
	goto e
N:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	A = aN
	goto O
P:
	h = N
	goto Q
R:
	if h != 0 {
		u = k
		v = h
		goto c
	}
	if d&3 != 0 {
		u = k
		v = h
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ&31 != 12 {
		u = k
		v = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+16)))
	P = O & -2
	Q = P
	s = O
	t = P
	goto S
T:
	B = Q
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == B {
		goto Y
	}
	R = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if R != 0 {
		B = R
		goto af
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4019(m, t, g)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		W = g
		X = s
		Y = t
		Z = 0
		goto f
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	T = d + 20
	if s&1 != 0 {
		goto ag
	}
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aW
ah:
	aa = U
	goto e
ag:
	U = T
	goto ah
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	C = aY
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4020(m, d, C)
	a = m.M
	b = m.StepsLeft
	V = 1
	a0 = m.G1
	if a0 == V {
		W = C
		X = u
		Y = v
		Z = V
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if e == 0 {
		D = e
		goto A
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bd&2 == 0 {
		E = c
		F = e
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(be)+16)))
	bf = base.B2i32(ac&2 == 0)
	if ac&2 == 0 {
		E = bf
		F = e
		goto d
	}
	m.StepsLeft = b
	return e
x:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		n = c
		o = l
		p = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	x = bk
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, x, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		n = x
		o = D
		p = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	G = bp
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16859205, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		n = G
		o = F
		p = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1109(m *base.Module, l0 int32) int32 {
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
	f = 17317340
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
	Fn4019(m, n, f)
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
	Fn4020(m, d, B)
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
		bY = *(*int32)(unsafe.Add(a, _consts[8]))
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
	aC = Fn9851(m, bM, aB)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC
	aD = c + 28
	bN = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.StepsLeft = b - 1
	aE = Fn9851(m, bN, aB)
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
	Fn9849(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(c+28)))
	m.StepsLeft = b - 1
	Fn9849(m, bP)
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
	ay = Fn9848(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ay
	m.StepsLeft = b - 1
	az = Fn9848(m, ax)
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
	Fn3993(m, K, 16797766, 0)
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
func Fn1132(m *base.Module, l0 int32) int32 {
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
	g = 17317340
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
	Fn4019(m, u, g)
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
	Fn4020(m, d, R)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	y = b4
	goto am
an:
	m.StepsLeft = b - 1
	b6 = Fn4463(m, y, 8, 40)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 731
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	cG = *(*int32)(unsafe.Add(a, uint32(o+60)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cG
	W = c + 12
	goto ay
az:
	m.StepsLeft = b - 1
	cI = Fn7480(m, V, 3997, W)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = c1
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16797766, 0)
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
func Fn1251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, z, h, i, j, A, k, B, C, l, n, D, o, e, f int32
	var p, q, E, r, F, G, s, H, g, t, d, I, u, J, v, K int32
	var w, L, x, y, N, O, P, Q, R int32
	b = l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if 14 <= c {
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))))
		h = int32(int64(z) | int64(l3<<(uint(c)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = uint16(h)
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + j
		A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(h)
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + j
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))))
		*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(C)
		l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
		n = int32(uint32(l3&65535) >> (uint(16-l) % 32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = uint16(n)
		e = n
		f = l - 13
	} else {
		D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))))
		o = int32(int64(D) | int64(l3<<(uint(c)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = uint16(o)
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
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = uint16(g)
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
func Fn1268(m *base.Module, l0 int32) int32 {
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
	if p == 17924504 {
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
	Fn4019(m, o, 17924504)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	u = a3
	v = ad ^ i - ad
	goto K
L:
	G = 1
	m.StepsLeft = b - 1
	a5 = Fn3252(m, u, G, G)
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
	Fn4020(m, j, 16848381)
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
func Fn1269(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Y, Z, aa, ab, ac, w, ad, ae, af, c, j, D, ag, ah, ai int32
	var aj, ak, al, am, k, an, d, ao, ap, E, F, G, e, f, aq, x int32
	var H, ar, I, as, at, au, J, av, p, aw, ax, q, ay, K, az, aA int32
	var aB, aC, aD, L, aE, aF, g, N, aG, aH, aI, aJ, aK, aL, aM, O int32
	var aN, P, aO, r, aP, Q, y, aQ, aR, h, aS, R, aT, S, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, z, U, a3, A, a4, i, l, n int32
	var a5, a6, a7, V, W, X, a8, a9, B, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, C, bj, bk, bl int32
	o = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	c = l0
	j = o
	D = o
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	k = o
g:
	an = m.G1
	if an != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	G = o
	e = j
	f = d
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
m:
	ar = m.G1
	I = 0
	if base.B2i32(ar == I)|base.B2i32(k == I) != 0 {
		goto n
	}
o:
	at = m.G1
	if at == 0 {
		goto p
	}
q:
	au = m.G1
	if au == 0 {
		goto r
	}
	q = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	A = q
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	i = A
	l = e
	n = f
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	V = i
	W = l
	X = n
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	B = V
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 3) != 0 {
		goto C
	}
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	af = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ad
	j = af
	D = ae
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = t
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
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
	d = D
	goto i
j:
	if d != 0 {
		i = c
		l = j
		n = d
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = d
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&31 != 12 {
		i = c
		l = j
		n = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = E & -2
	G = F
	e = E
	f = F
	goto k
l:
	x = G
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17924504 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if H != 0 {
		x = H
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17924504)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		s = c
		t = e
		u = f
		v = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	J = c + 20
	if e&1 == 0 {
		goto G
	}
	p = J
H:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw&1 == 0 {
		V = p
		W = e
		X = f
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+28))
	q = ax
	goto s
G:
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	p = av
	goto H
t:
	K = 0
	az = m.G1
	if az == 2 {
		goto I
	}
	g = q
	N = K
J:
	aG = m.G1
	if aG == 2 {
		goto K
	}
	O = K
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
	r = N
N:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(O == Q) != 0 {
		goto O
	}
	h = r
P:
	aS = m.G1
	if aS == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	a3 = m.G1
	if a3 == U {
		s = q
		t = e
		u = f
		v = U
		goto a
	}
	A = z
	goto u
I:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	aF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g = aE
	N = aF
	goto J
R:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = g
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	z = 0
	goto c
K:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	O = aM
	goto L
M:
	if !(uint32(g) <= 1073741823) {
		aO = *(*int32)(unsafe.Add(a, _consts[13]))
		r = aO
		goto N
	}
	P = 1
	z = g<<(uint(P)%32) | P
	goto c
O:
	y = 1
	m.StepsLeft = b - 1
	aQ = Fn3252(m, r, y, y)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == y {
		goto R
	}
	h = aQ
	goto P
Q:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R&16384 != 0 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = g
	S = 1
T:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = S
	z = h
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = R&-16744449 | 32768
	S = g
	goto T
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16848381)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = i
		t = l
		u = n
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[14]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = B
		t = W
		u = X
		v = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1270(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Y, Z, aa, ab, ac, w, ad, ae, af, c, j, D, ag, ah, ai int32
	var aj, ak, al, am, k, an, d, ao, ap, E, F, G, e, f, aq, x int32
	var H, ar, I, as, at, au, J, av, p, aw, ax, q, ay, K, az, aA int32
	var aB, aC, aD, L, aE, aF, g, N, aG, aH, aI, aJ, aK, aL, aM, O int32
	var aN, P, aO, r, aP, Q, y, aQ, aR, h, aS, R, aT, S, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, z, U, a3, A, a4, i, l, n int32
	var a5, a6, a7, V, W, X, a8, a9, B, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, C, bj, bk, bl int32
	o = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	c = l0
	j = o
	D = o
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	k = o
g:
	an = m.G1
	if an != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	G = o
	e = j
	f = d
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
m:
	ar = m.G1
	I = 0
	if base.B2i32(ar == I)|base.B2i32(k == I) != 0 {
		goto n
	}
o:
	at = m.G1
	if at == 0 {
		goto p
	}
q:
	au = m.G1
	if au == 0 {
		goto r
	}
	q = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	A = q
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	i = A
	l = e
	n = f
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	V = i
	W = l
	X = n
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	B = V
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 3) != 0 {
		goto C
	}
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	af = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ad
	j = af
	D = ae
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = t
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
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
	d = D
	goto i
j:
	if d != 0 {
		i = c
		l = j
		n = d
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = d
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&31 != 12 {
		i = c
		l = j
		n = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = E & -2
	G = F
	e = E
	f = F
	goto k
l:
	x = G
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17924504 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if H != 0 {
		x = H
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17924504)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		s = c
		t = e
		u = f
		v = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	J = c + 20
	if e&1 == 0 {
		goto G
	}
	p = J
H:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw&1 == 0 {
		V = p
		W = e
		X = f
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+40))
	q = ax
	goto s
G:
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	p = av
	goto H
t:
	K = 0
	az = m.G1
	if az == 2 {
		goto I
	}
	g = q
	N = K
J:
	aG = m.G1
	if aG == 2 {
		goto K
	}
	O = K
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
	r = N
N:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(O == Q) != 0 {
		goto O
	}
	h = r
P:
	aS = m.G1
	if aS == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	a3 = m.G1
	if a3 == U {
		s = q
		t = e
		u = f
		v = U
		goto a
	}
	A = z
	goto u
I:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	aF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g = aE
	N = aF
	goto J
R:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = g
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	z = 0
	goto c
K:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	O = aM
	goto L
M:
	if !(uint32(g) <= 1073741823) {
		aO = *(*int32)(unsafe.Add(a, _consts[13]))
		r = aO
		goto N
	}
	P = 1
	z = g<<(uint(P)%32) | P
	goto c
O:
	y = 1
	m.StepsLeft = b - 1
	aQ = Fn3252(m, r, y, y)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == y {
		goto R
	}
	h = aQ
	goto P
Q:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R&16384 != 0 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = g
	S = 1
T:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = S
	z = h
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = R&-16744449 | 32768
	S = g
	goto T
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16848381)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = i
		t = l
		u = n
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[14]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = B
		t = W
		u = X
		v = 3
		goto a
	}
	goto D
E:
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
	var o, Y, Z, aa, ab, ac, w, ad, ae, af, c, j, D, ag, ah, ai int32
	var aj, ak, al, am, k, an, d, ao, ap, E, F, G, e, f, aq, x int32
	var H, ar, I, as, at, au, J, av, p, aw, ax, q, ay, K, az, aA int32
	var aB, aC, aD, L, aE, aF, g, N, aG, aH, aI, aJ, aK, aL, aM, O int32
	var aN, P, aO, r, aP, Q, y, aQ, aR, h, aS, R, aT, S, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, z, U, a3, A, a4, i, l, n int32
	var a5, a6, a7, V, W, X, a8, a9, B, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, C, bj, bk, bl int32
	o = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	c = l0
	j = o
	D = o
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	k = o
g:
	an = m.G1
	if an != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	G = o
	e = j
	f = d
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
m:
	ar = m.G1
	I = 0
	if base.B2i32(ar == I)|base.B2i32(k == I) != 0 {
		goto n
	}
o:
	at = m.G1
	if at == 0 {
		goto p
	}
q:
	au = m.G1
	if au == 0 {
		goto r
	}
	q = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	A = q
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	i = A
	l = e
	n = f
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	V = i
	W = l
	X = n
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	B = V
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 3) != 0 {
		goto C
	}
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	af = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ad
	j = af
	D = ae
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = t
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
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
	d = D
	goto i
j:
	if d != 0 {
		i = c
		l = j
		n = d
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = d
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&31 != 12 {
		i = c
		l = j
		n = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = E & -2
	G = F
	e = E
	f = F
	goto k
l:
	x = G
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17924504 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if H != 0 {
		x = H
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17924504)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		s = c
		t = e
		u = f
		v = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	J = c + 20
	if e&1 == 0 {
		goto G
	}
	p = J
H:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw&1 == 0 {
		V = p
		W = e
		X = f
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+68))
	q = ax
	goto s
G:
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	p = av
	goto H
t:
	K = 0
	az = m.G1
	if az == 2 {
		goto I
	}
	g = q
	N = K
J:
	aG = m.G1
	if aG == 2 {
		goto K
	}
	O = K
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
	r = N
N:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(O == Q) != 0 {
		goto O
	}
	h = r
P:
	aS = m.G1
	if aS == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	a3 = m.G1
	if a3 == U {
		s = q
		t = e
		u = f
		v = U
		goto a
	}
	A = z
	goto u
I:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	aF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g = aE
	N = aF
	goto J
R:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = g
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	z = 0
	goto c
K:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	O = aM
	goto L
M:
	if !(uint32(g) <= 1073741823) {
		aO = *(*int32)(unsafe.Add(a, _consts[13]))
		r = aO
		goto N
	}
	P = 1
	z = g<<(uint(P)%32) | P
	goto c
O:
	y = 1
	m.StepsLeft = b - 1
	aQ = Fn3252(m, r, y, y)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == y {
		goto R
	}
	h = aQ
	goto P
Q:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R&16384 != 0 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = g
	S = 1
T:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = S
	z = h
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = R&-16744449 | 32768
	S = g
	goto T
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16848381)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = i
		t = l
		u = n
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[14]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = B
		t = W
		u = X
		v = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1279(m *base.Module, l0 int32) int32 {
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
	if u == 17924504 {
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
	Fn4019(m, f, 17924504)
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
	ak = Fn1353(m, o)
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
	Fn4020(m, g, 16848381)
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
	Fn3993(m, w, 16802708, 0)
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
func Fn1365(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aa, ab, ac, ad, ae, j, af, ag, ah, ai, c, h, K, L, aj int32
	var ak, al, am, an, ao, ap, k, aq, w, ar, l, d, as, N, at, au int32
	var x, av, e, aw, O, y, ax, P, i, f, n, ay, Q, az, aA, z int32
	var aB, aC, o, aD, R, aE, aF, p, g, S, q, aG, T, A, aH, aI int32
	var aJ, aK, aL, aM, B, aN, aO, aP, r, C, s, aQ, aR, aS, aT, aU int32
	var aV, aW, D, aX, U, aY, aZ, t, a0, V, a1, a2, W, X, a3, a4 int32
	var a5, a6, a7, a8, E, a9, ba, bb, Y, bc, Z, bd, F, G, H, I int32
	var J, be, bf, bg, bh, bi, bj, u, bk, bl, bm int32
	v = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	c = l0
	h = l1
	K = v
	L = v
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	k = v
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	l = K
	d = L
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	i = h
	f = l
	n = d
l:
	ay = m.G1
	Q = 0
	if base.B2i32(ay == Q)|base.B2i32(k == Q) != 0 {
		goto m
	}
	z = n
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	o = c
p:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	p = o
	g = i
	S = f
	q = z
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	A = S
v:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	Z = g
x:
	bd = m.G1
	if bd == 0 {
		goto y
	}
b:
	m.StepsLeft = b
	return
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = af
	h = ai
	K = ag
	L = ah
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = J
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = I
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	m.StepsLeft = b
	return
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 2 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l = ar
	d = w
	goto j
k:
	if l != 0 {
		p = c
		g = h
		S = l
		q = d
		goto t
	}
	N = d + 16
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if at&32 != 0 {
		goto z
	}
	x = N
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = av - h
	if 0 < e {
		goto B
	}
	O = d
C:
	y = 0
	ax = base.B2i32(y < e)
	if y < e {
		goto D
	}
	P = y
E:
	i = ax
	f = P
	n = O
	goto l
z:
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	x = au
	goto A
B:
	if e != 0 {
		goto F
	}
G:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aw
	goto C
F:
	base.MemoryCopy(m, x, h+x, e)
	goto G
D:
	P = e
	goto E
m:
	m.StepsLeft = b - 1
	az = Fn7528(m, n, f)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		F = c
		G = i
		H = f
		I = n
		J = 0
		goto a
	}
	z = az
	goto n
o:
	if i != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
		o = aC
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn7561(m, o, f)
	a = m.M
	b = m.StepsLeft
	R = 1
	aE = m.G1
	if aE == R {
		F = o
		G = i
		H = f
		I = z
		J = R
		goto a
	}
	goto r
s:
	m.StepsLeft = b
	return
u:
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if !(T <= g) {
		A = T - g
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 2
	m.StepsLeft = b
	return
w:
	aI = m.G1
	if aI == 2 {
		goto H
	}
	r = q
	C = g
	s = A
I:
	aQ = m.G1
	if aQ == 2 {
		goto J
	}
	D = 0
K:
	aX = m.G1
	U = 0
	if base.B2i32(aX == U)|base.B2i32(D == U) != 0 {
		goto L
	}
	t = s
M:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(D == 1) != 0 {
		goto N
	}
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		F = p
		G = g
		H = A
		I = q
		J = 2
		goto a
	}
	Z = Y
	goto x
H:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	r = aN
	C = aO
	s = aP
	goto I
d:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = X
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = W
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	Y = 0
	goto c
J:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	D = aW
	goto K
L:
	m.StepsLeft = b - 1
	aY = Fn7622(m, r, C, s)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		W = s
		X = 0
		goto d
	}
	t = aY
	goto M
N:
	m.StepsLeft = b - 1
	Fn7608(m, t, r)
	a = m.M
	b = m.StepsLeft
	V = 1
	a1 = m.G1
	if a1 == V {
		W = t
		X = V
		goto d
	}
	goto O
P:
	Y = t
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
	goto b
}
func Fn1398(m *base.Module, l0 int32) {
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
	Fn4514(m, h)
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
	Fn4514(m, i)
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
	Fn4514(m, j)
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
	Fn4514(m, k)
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
	Fn4514(m, l)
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
	Fn4514(m, n)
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
	Fn4514(m, o)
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
	Fn4514(m, p)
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
func Fn1686(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, w, x, y, z, n, A, B, c, d, C, D, E, F, G int32
	var H, I, e, J, o, K, L, N, O, P, Q, R, S, p, T, U int32
	var V, W, f, X, Y, g, Z, aa, q, ab, h, ac, ad, ae, af, ag int32
	var r, s, t, ah, ai, i, aj, ak, j, k, al, am, an, ao, ap, aq int32
	var u, ar, as, at int32
	_, _ = ad, af
	l = 0
	v = m.G1
	if v == 2 {
		goto d
	}
	c = l0
	d = l1
e:
	C = m.G1
	if C == 2 {
		goto f
	}
	e = l
g:
	J = m.G1
	if J == 0 {
		goto h
	}
	o = l
i:
	K = m.G1
	if K == 0 {
		goto j
	}
k:
	S = m.G1
	p = 0
	if base.B2i32(S == p)|base.B2i32(e == p) != 0 {
		goto l
	}
m:
	U = m.G1
	if U == 0 {
		goto n
	}
c:
	V = m.G1
	if V == 0 {
		goto o
	}
	f = c
p:
	X = m.G1
	if X == 0 {
		goto q
	}
	g = f
r:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	h = g
t:
	ac = m.G1
	if ac == 0 {
		goto u
	}
	s = h
v:
	t = s
w:
	ah = m.G1
	if ah == 0 {
		goto x
	}
	i = t
y:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = A
	d = B
	goto e
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = k
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 8
	m.StepsLeft = b
	return
f:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	e = I
	goto g
h:
	if d == 0 {
		goto a
	}
	o = base.B2i32(c == 0)
	goto i
j:
	if o != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(L) <= uint32(d) {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(N) <= uint32(d) {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(P)) {
		Q = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = Q
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		m.StepsLeft = b
		return
	}
A:
	R = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if R == 0 {
		goto c
	}
	goto k
B:
	O = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn1663(m, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		j = c
		k = 0
		goto b
	}
	goto m
n:
	m.StepsLeft = b
	return
o:
	W = *(*int32)(unsafe.Add(a, _consts[16]))
	f = base.B2i32(W == 0)
	goto p
q:
	if f != 0 {
		t = f
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	g = Y
	goto r
s:
	m.StepsLeft = b - 1
	aa = m.T0[g].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	q = 1
	ab = m.G1
	if ab == q {
		j = g
		k = q
		goto b
	}
	h = aa
	goto t
u:
	ad = 18699368
	ae = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ae - h
	af = 18699404
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
	r = ag - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = r
	s = r
	goto v
x:
	ai = *(*int32)(unsafe.Add(a, _consts[17]))
	i = ai
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		j = i
		k = 2
		goto b
	}
	goto a
	goto a
}
func Fn1775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, C, D, E, F, G, g, H, I, J, K, s, d, l, t, L int32
	var N, O, P, Q, R, S, h, b, u, T, i, U, v, V, W, e int32
	var X, Y, w, Z, n, aa, x, ab, ac, f, ad, y, ae, z, af, ag int32
	var ah, ai, A, aj, ak, al, o, am, an, j, ao, B, ap, p, q, aq int32
	var ar, as, at, au, av, k, aw, ax, ay int32
	r = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	s = l0
	d = l1
	l = l2
	t = r
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	h = r
f:
	b = s
	u = t
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = m.G1
	if T != 0 {
		goto h
	}
	i = base.B2i32(b == l)
i:
	U = m.G1
	if U == 0 {
		goto j
	}
	e = i
k:
	X = m.G1
	if X == 0 {
		goto l
	}
	n = e
m:
	aa = m.G1
	x = 0
	if base.B2i32(aa == x)|base.B2i32(h == x) != 0 {
		goto n
	}
	f = n
o:
	ad = m.G1
	if f != 0 {
		goto p
	}
	y = 1
q:
	if y != 0 {
		goto r
	}
s:
	aj = m.G1
	if aj == 0 {
		goto t
	}
	o = f
u:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	j = o
a:
	ao = m.G1
	if ao == 0 {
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
	s = H
	d = K
	l = I
	t = J
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = q
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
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
h:
	i = u
	goto i
j:
	if i != 0 {
		j = i
		goto a
	}
	if d != 0 {
		goto A
	}
B:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = W
	goto k
A:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	V = base.B2i32(v != d)
	if v != d {
		j = V
		goto a
	}
	goto B
l:
	switch e {
	case 0, 2:
	default:
		o = e
		goto u
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Y&64 != 0 {
		goto C
	}
	w = base.B2i32(e != 2)
	if w == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
E:
	n = w
	goto m
C:
	m.StepsLeft = c
	return 2835
D:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
	goto E
n:
	m.StepsLeft = c - 1
	ab = Fn2010(m, b)
	a = m.M
	c = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		p = n
		q = 0
		goto b
	}
	f = ab
	goto o
p:
	y = ad
	goto q
r:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
G:
	ag = m.G1
	if ag == 0 {
		goto H
	}
	goto s
F:
	m.StepsLeft = c - 1
	Fn2011(m, b)
	a = m.M
	c = m.StepsLeft
	z = 1
	af = m.G1
	if af == z {
		p = f
		q = z
		goto b
	}
	goto G
H:
	ah = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	A = ai & 241
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
	j = A
	goto a
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	al = ak & 241
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(al)
	m.StepsLeft = c
	return f
v:
	m.StepsLeft = c - 1
	Fn2011(m, b)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		p = o
		q = 2
		goto b
	}
	goto w
x:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B != 0 {
		b = B
		u = j
		goto g
	}
	goto y
z:
	m.StepsLeft = c
	return 0
}
func Fn1798(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, aa, ab, ac, ad, ae, p, af, ag, ah, b, A, B, ai, aj, ak int32
	var al, am, an, ao, q, ap, C, e, r, aq, g, ar, as, at, D, E int32
	var F, h, i, au, G, H, av, aw, s, ax, I, ay, az, aA, aB, aC int32
	var J, K, f, t, aD, aE, aF, aG, aH, u, aI, aJ, aK, aL, aM, v int32
	var aN, aO, aP, c, L, N, aQ, aR, aS, aT, aU, aV, aW, O, aX, aY int32
	var w, j, aZ, P, Q, a0, a1, R, a2, a3, a4, k, a5, a6, a7, a8 int32
	var a9, ba, S, bb, bc, bd, be, bf, bg, x, bh, bi, bj, T, U, bk int32
	var l, bl, bm, V, n, bn, bo, W, y, bp, X, Y, Z, bq, br, bs int32
	var bt, bu, bv, z, bw, bx, by int32
	o = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	b = l0
	A = o
	B = o
g:
	ai = m.G1
	if ai == 2 {
		goto h
	}
	q = o
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	e = A
	r = B
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	g = r
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	h = e
	i = g
o:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(q == G) != 0 {
		goto p
	}
	s = i
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	K = h
s:
	f = K
	t = s
a:
	aD = m.G1
	if aD == 0 {
		goto t
	}
u:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
	l = f
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	V = l
y:
	n = V
b:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	W = n
A:
	y = W
c:
	bp = m.G1
	if bp == 0 {
		goto B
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
	p = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = af
	A = ah
	B = ag
	goto g
d:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Z
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Y
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	m.StepsLeft = d
	return 0
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	q = ao
	goto i
j:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	e = C
	r = base.B2i32(C&18 == 0)
	goto k
l:
	if r != 0 {
		n = e
		goto b
	}
	g = base.B2i32(e&1024 == 0)
	goto m
n:
	if g != 0 {
		f = e
		t = g
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = as + at
	if D <= 0 {
		goto C
	}
	F = D
D:
	h = 7
	i = F
	goto o
C:
	E = 1
	if e&16 == 0 {
		f = e
		t = E
		goto a
	}
	F = E
	goto D
p:
	H = 1
	m.StepsLeft = d - 1
	av = Fn1726(m, b, i, H)
	a = m.M
	d = m.StepsLeft
	aw = m.G1
	if aw == H {
		X = h
		Y = i
		Z = 0
		goto d
	}
	s = av
	goto q
r:
	if s != 0 {
		y = h
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		goto E
	}
F:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + aB
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	J = aC & -1537
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(J)
	K = J
	goto s
E:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, ay+az, int32(0), I)
	goto F
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE != 0 {
		goto G
	}
H:
	goto u
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aF == aG {
		n = f
		goto b
	}
	goto H
v:
	u = 0
	aI = m.G1
	if aI == 2 {
		goto I
	}
	c = b
	L = u
	N = u
J:
	aQ = m.G1
	if aQ == 2 {
		goto K
	}
	O = u
L:
	aX = m.G1
	if aX == 0 {
		goto M
	}
	w = L
	j = N
N:
	aZ = m.G1
	P = 0
	if base.B2i32(aZ == P)|base.B2i32(O == P) != 0 {
		goto O
	}
	R = j
P:
	a2 = m.G1
	if a2 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = 1
	bk = m.G1
	if bk == U {
		X = f
		Y = t
		Z = U
		goto d
	}
	l = T
	goto w
I:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c = aN
	L = aP
	N = aO
	goto J
R:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
	T = 0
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
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = 7
	j = aY + 3
	goto N
O:
	Q = 1
	m.StepsLeft = d - 1
	a0 = Fn1726(m, c, j, Q)
	a = m.M
	d = m.StepsLeft
	a1 = m.G1
	if a1 == Q {
		goto R
	}
	R = a0
	goto P
Q:
	if R != 0 {
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(a3+a4))) = uint8(k)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(a5+a6+1))) = uint8(k)
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(a7+a8+2))) = uint8(k)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ba = a9 | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ba)
	S = k
T:
	T = S
	goto e
S:
	S = w
	goto T
x:
	if l != 0 {
		y = l
		goto c
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	V = bm
	goto y
z:
	bo = n & 49151
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bo)
	W = 0
	goto A
B:
	m.StepsLeft = d
	return y
}
func Fn1923(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, x, y, z, A, o, B, C, c, d, D, E, F, G, H int32
	var I, J, e, K, p, L, N, O, P, Q, R, S, T, q, U, V int32
	var W, h, X, Y, f, Z, aa, g, ab, ac, r, ad, i, ae, af, ag int32
	var ah, ai, s, t, u, aj, ak, j, al, am, k, l, an, ao, ap, aq int32
	var ar, as, v, at, au, av int32
	_, _ = af, ah
	n = 0
	w = m.G1
	if w == 2 {
		goto d
	}
	c = l0
	d = l1
e:
	D = m.G1
	if D == 2 {
		goto f
	}
	e = n
g:
	K = m.G1
	if K != 0 {
		goto h
	}
	p = base.B2i32(c == 0)
i:
	L = m.G1
	if L == 0 {
		goto j
	}
k:
	T = m.G1
	q = 0
	if base.B2i32(T == q)|base.B2i32(e == q) != 0 {
		goto l
	}
m:
	V = m.G1
	if V == 0 {
		goto n
	}
c:
	W = m.G1
	if W != 0 {
		goto o
	}
	h = base.B2i32(d == 0)
p:
	X = m.G1
	if X == 0 {
		goto q
	}
	f = h
r:
	Z = m.G1
	if Z == 0 {
		goto s
	}
	g = f
t:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	i = g
v:
	ae = m.G1
	if ae == 0 {
		goto w
	}
	t = i
x:
	u = t
y:
	aj = m.G1
	if aj == 0 {
		goto z
	}
	j = u
A:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
a:
	m.StepsLeft = b
	return
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = B
	d = C
	goto e
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = l
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 8
	m.StepsLeft = b
	return
f:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	e = J
	goto g
h:
	p = n
	goto i
j:
	if p != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(N) <= uint32(d) {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(O) <= uint32(d) {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(Q)) {
		R = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = R
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		m.StepsLeft = b
		return
	}
C:
	S = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if S == 0 {
		goto c
	}
	goto k
D:
	P = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn1663(m, c, d)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		k = c
		l = 0
		goto b
	}
	goto m
n:
	m.StepsLeft = b
	return
o:
	h = c
	goto p
q:
	if h != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	f = base.B2i32(Y == 0)
	goto r
s:
	if f != 0 {
		u = f
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	g = aa
	goto t
u:
	m.StepsLeft = b - 1
	ac = m.T0[g].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	r = 1
	ad = m.G1
	if ad == r {
		k = g
		l = r
		goto b
	}
	i = ac
	goto v
w:
	af = 18699368
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ag - i
	ah = 18699404
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
	s = ai - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = s
	t = s
	goto x
z:
	ak = *(*int32)(unsafe.Add(a, _consts[17]))
	j = ak
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		k = j
		l = 2
		goto b
	}
	goto a
	goto a
}
func Fn2020(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, x, y, z, A, B, o, C, D, d, c, E, F, G, H, I int32
	var J, K, e, L, N, O, P, Q, R, S, T, p, q, U, r, V int32
	var W, X, h, Y, Z, f, aa, ab, g, ac, ad, s, ae, i, af, ag int32
	var ah, ai, aj, t, u, v, ak, al, j, am, an, k, l, ao, ap, aq int32
	var ar, as, at, w, au, av, aw int32
	_, _ = ag, ai
	n = 0
	x = m.G1
	if x == 2 {
		goto d
	}
	d = l0
	c = l1
e:
	E = m.G1
	if E == 2 {
		goto f
	}
	e = n
g:
	L = m.G1
	N = m.G1
	if N != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(O) <= uint32(c) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(P) <= uint32(c) {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if uint32(c) < uint32(R) {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
	m.StepsLeft = b
	return
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = C
	c = D
	goto e
a:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = l
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 8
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
	e = K
	goto g
h:
	p = n
j:
	if p != 0 {
		goto k
	}
	q = 1
l:
	if q != 0 {
		goto m
	}
n:
	X = m.G1
	if X != 0 {
		goto o
	}
	h = base.B2i32(c == 0)
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	f = h
r:
	aa = m.G1
	if aa == 0 {
		goto s
	}
	g = f
t:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	i = g
v:
	af = m.G1
	if af == 0 {
		goto w
	}
	u = i
x:
	v = u
y:
	ak = m.G1
	if ak == 0 {
		goto z
	}
	j = v
A:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return
c:
	T = *(*int32)(unsafe.Add(a, uint32(d)+552))
	p = base.B2i32(T == 0)
	goto j
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
k:
	q = L
	goto l
m:
	U = m.G1
	r = 0
	if base.B2i32(U == r)|base.B2i32(e == r) != 0 {
		goto C
	}
D:
	W = m.G1
	if W == 0 {
		goto E
	}
	goto n
C:
	m.StepsLeft = b - 1
	Fn1663(m, d, c)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		k = d
		l = 0
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return
o:
	h = d
	goto p
q:
	if h != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[16]))
	f = base.B2i32(Z == 0)
	goto r
s:
	if f != 0 {
		v = f
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	g = ab
	goto t
u:
	m.StepsLeft = b - 1
	ad = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	s = 1
	ae = m.G1
	if ae == s {
		k = g
		l = s
		goto a
	}
	i = ad
	goto v
w:
	ag = 18699368
	ah = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ah - i
	ai = 18699404
	aj = *(*int32)(unsafe.Add(a, _consts[20]))
	t = aj - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = t
	u = t
	goto x
z:
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	j = al
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		k = j
		l = 2
		goto a
	}
	goto b
	goto b
}
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, H, I, J, K, L, f, N, O, P, Q, d, c, g, v, R int32
	var S, T, U, V, W, X, h, Y, Z, w, aa, x, ab, y, ac, k int32
	var ad, ae, z, l, A, af, ag, n, B, ah, o, p, ai, C, aj, ak int32
	var e, al, D, am, an, E, ao, i, ap, F, aq, q, ar, as, at, G int32
	var r, au, s, t, av, aw, ax, ay, az, aA, j, aB, aC, aD int32
	u = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	d = l0
	c = l1
	g = l2
	v = u
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	h = u
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	o = d
	p = v
i:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(h == C) != 0 {
		goto j
	}
	e = o
k:
	al = m.G1
	if e != 0 {
		goto l
	}
	D = 1
m:
	if D == 0 {
		r = e
		goto c
	}
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	i = e
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	q = i
q:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	G = q
s:
	r = G
c:
	au = m.G1
	if au == 0 {
		goto t
	}
a:
	m.StepsLeft = b
	return
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = N
	c = Q
	g = O
	v = P
	goto e
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = t
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
	m.StepsLeft = b
	return
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	h = X
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+40))
	y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	k = y + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	z = 1
	l = (ad<<8|ae-z)&65535 + z
	A = ab - l
	if A != 0 {
		goto u
	}
v:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	n = af + ag<<1
	if n != 0 {
		goto w
	}
x:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	o = n
	p = x
	goto i
u:
	base.MemoryCopy(m, w+l, l+y, A)
	goto v
w:
	if aa == 1 {
		goto y
	}
	B = 0
z:
	base.MemoryCopy(m, w+B, k, n)
	goto x
y:
	B = 100
	goto z
j:
	m.StepsLeft = b - 1
	aj = Fn2017(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		s = o
		t = 0
		goto b
	}
	e = aj
	goto k
l:
	D = al
	goto m
n:
	m.StepsLeft = b - 1
	an = Fn2098(m, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	ao = m.G1
	if ao == E {
		s = e
		t = E
		goto b
	}
	i = an
	goto o
p:
	if i != 0 {
		r = i
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	aq = base.B2i32(F == 0)
	if F == 0 {
		goto a
	}
	q = aq
	goto q
r:
	m.StepsLeft = b - 1
	as = Fn2015(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		s = q
		t = 2
		goto b
	}
	G = as
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	goto a
}
func Fn2299(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, I, J, K, L, N, f, O, P, Q, R, c, r, s, n, S int32
	var T, U, V, W, X, Y, o, Z, aa, t, ab, g, h, ac, u, ad int32
	var v, w, p, ae, x, af, ag, i, ah, ai, y, z, b, aj, ak, A int32
	var al, j, B, C, am, an, D, ao, E, ap, q, aq, ar, k, as, at int32
	var au, av, aw, ax, ay, F, G, H, az, aA, aB, aC, aD, aE, l, aF int32
	var aG, aH int32
	e = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	c = l0
	r = e
	s = e
	n = e
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	o = e
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	g = r
	h = s
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	p = g
k:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(o == x) != 0 {
		goto l
	}
	i = p
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	y = c
o:
	z = y
	b = i
p:
	aj = m.G1
	ak = m.G1
	if ak != 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j = A
	B = base.B2i32(A < al)
r:
	if B != 0 {
		goto s
	}
	C = 1
t:
	if C != 0 {
		goto u
	}
	q = j
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
b:
	as = m.G1
	if as == 0 {
		goto x
	}
a:
	m.StepsLeft = d
	return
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
	c = O
	r = R
	s = P
	n = Q
	goto e
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = H
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 16
	m.StepsLeft = d
	return
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	o = Y
	goto g
h:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = ab
	h = t
	goto i
j:
	if g != 0 {
		z = c
		b = g
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if u == 0 {
		goto y
	}
	w = u
z:
	p = w
	goto k
y:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	v = ad | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(v)
	w = v
	goto z
l:
	m.StepsLeft = d - 1
	af = Fn1845(m, c)
	a = m.M
	d = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		F = c
		G = p
		H = 0
		goto c
	}
	i = af
	goto m
n:
	ai = base.B2i32(i == 0)
	if i == 0 {
		goto a
	}
	y = ai
	goto o
q:
	j = z
	B = n
	goto r
s:
	C = aj
	goto t
u:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(o == 1) != 0 {
		goto A
	}
	E = j
B:
	ap = m.G1
	if ap == 0 {
		goto b
	}
	q = E
	goto v
A:
	m.StepsLeft = d - 1
	an = Fn1858(m, b, 4, 0, h, -1)
	a = m.M
	d = m.StepsLeft
	D = 1
	ao = m.G1
	if ao == D {
		F = j
		G = b
		H = D
		goto c
	}
	E = an
	goto B
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = ar + q*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(k))) = 4
	goto b
x:
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at | 1
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+9)))
	if ax == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ay | 1
	goto a
}
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, x, y, z, A, B, e, C, D, E, F, f, l, q, g, G int32
	var H, I, J, K, L, N, n, O, P, b, Q, R, S, T, U, r int32
	var s, h, i, V, t, W, X, o, Y, p, Z, aa, u, ab, ac, v int32
	var w, ad, ae, af, ag, ah, ai, j, aj, ak, al int32
	var c int64
	_ = aa
	k = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	f = l0
	l = l3
	q = k
	g = k
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	n = k
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	h = f
	i = q
h:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(n == t) != 0 {
		goto i
	}
	o = h
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
	p = o
l:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
a:
	ac = m.G1
	if ac == 0 {
		goto n
	}
o:
	m.StepsLeft = d
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 16
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = C
	l = D
	q = F
	g = E
	goto d
b:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = w
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 16
	m.StepsLeft = d
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	n = N
	goto f
g:
	P = m.G0
	b = P - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	if l1 != 0 {
		goto p
	}
	s = l2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s | 65536
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	h = b + 60
	i = b
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if R == U {
		goto r
	}
	r = l2 | 262144
s:
	s = r
	goto q
r:
	r = l2
	goto s
i:
	m.StepsLeft = d - 1
	W = Fn2302(m, h, l)
	a = m.M
	d = m.StepsLeft
	X = m.G1
	if X == 1 {
		v = h
		w = 0
		goto b
	}
	o = W
	goto j
k:
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	p = i + 60
	goto l
m:
	m.StepsLeft = d - 1
	aa = Fn2301(m, p, g)
	a = m.M
	d = m.StepsLeft
	u = 1
	ab = m.G1
	if ab == u {
		v = p
		w = u
		goto b
	}
	goto a
n:
	m.G0 = i + 96
	goto o
}
func Fn2356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, h, i int32
	var s, x, e, y, z, ab, ac, ad, ae, af, ag, ah, t, ai, aj, A int32
	var l, n, o, j, ak, B, al, am, f, an, u, ao, C, D, E, p int32
	var q, F, k, ap, aq, r, ar, as, G, at, v, au, av, aw, H, ax int32
	var ay, w, az, aA, I, J, K, L, N, O, aB, aC, aD, aE, aF, aG int32
	var d, aH, aI, aJ int32
	g = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	h = l0
	i = l1
	s = l2
	x = g
	e = g
	y = g
	z = g
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	t = g
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	l = s
	n = x
	o = y
	j = z
h:
	ak = m.G1
	B = 0
	if base.B2i32(ak == B)|base.B2i32(t == B) != 0 {
		goto i
	}
	f = o
j:
	an = m.G1
	if an != 0 {
		goto k
	}
	u = base.B2i32(f == 0)
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	C = i
	D = u
	E = e
n:
	p = C
	q = D
	F = n
	k = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = m.G1
	if ap == 0 {
		goto p
	}
	r = F
q:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
	v = r
s:
	au = m.G1
	if au == 0 {
		goto t
	}
a:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 28
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = U
	i = aa
	s = W
	x = X
	e = V
	y = Y
	z = Z
	goto d
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = O
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 28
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
	t = ah
	goto f
g:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	l = s + 1
	n = A
	o = aj
	j = A - e
	goto h
i:
	m.StepsLeft = b - 1
	al = Fn2388(m, o, j, l)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		I = i
		J = l
		K = n
		L = e
		N = o
		O = 0
		goto b
	}
	f = al
	goto j
k:
	u = l
	goto l
m:
	if u != 0 {
		goto a
	}
	if n <= e {
		goto a
	}
	C = 0
	D = f + 20
	E = e<<4 + i + 8
	goto n
p:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	r = aq
	goto q
r:
	m.StepsLeft = b - 1
	as = Fn1882(m, h, r)
	a = m.M
	b = m.StepsLeft
	G = 1
	at = m.G1
	if at == G {
		I = p
		J = q
		K = r
		L = k
		N = f
		O = G
		goto b
	}
	v = as
	goto s
t:
	if v != 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	H = aw
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	*(*uint8)(unsafe.Add(a, uint32(ax+p))) = uint8(ay)
	w = p + 1
	az = base.B2i32(j != w)
	if j != w {
		p = w
		q = q + 4
		F = az
		k = k + 16
		goto o
	}
	goto a
v:
	H = v
	goto w
u:
	m.StepsLeft = b
	return f
}
func Fn2432(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, Q, R, S, T, U, f, V, W, X, Y, Z, aa, j, l, v int32
	var w, x, y, ab, ac, ad, ae, af, ag, ah, z, ai, A, r, aj, B int32
	var n, C, D, E, F, g, c, ak, al, G, am, H, o, an, ao, s int32
	var p, t, I, ap, aq, J, K, h, L, N, q, ar, O, as, at, au int32
	var av, P, k, d, aw, u, ax, ay, az, aA, aB, aC, aD, i, aE, aF int32
	var aG int32
	_ = as
	e = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	j = l0
	l = l1
	v = e
	w = e
	x = e
	y = e
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	z = e
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	B = e
	n = w
	C = x
	D = y
i:
	E = B
	F = v
	g = C
	c = D
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = m.G1
	if ak == 0 {
		goto k
	}
	H = E
	o = F
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	q = o
n:
	ar = m.G1
	O = 0
	if base.B2i32(ar == O)|base.B2i32(z == O) != 0 {
		goto o
	}
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	P = c
r:
	k = q
	d = P
a:
	aw = m.G1
	if aw == 0 {
		goto s
	}
b:
	m.StepsLeft = b
	return
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 24
	U = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = V
	l = W
	v = X
	w = aa
	x = Y
	y = Z
	goto e
t:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 24
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	z = ah
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aj = base.B2i32(r <= 0)
	if r <= 0 {
		goto b
	}
	B = aj
	n = A
	C = 0
	D = r
	goto i
k:
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = al + g<<4
	am = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = base.B2i32(am == 0)
	o = G
	goto l
m:
	if H != 0 {
		k = o
		d = c
		goto a
	}
	if l == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	s = l
	p = ao
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if t == I {
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[21]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[21]))))
	if ap != aq {
		k = p
		d = c
		goto a
	}
w:
	J = 1
	s = s + J
	p = p + J
	goto u
c:
	K = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if K != 0 {
		goto x
	}
	h = j
y:
	L = *(*int32)(unsafe.Add(a, uint32(h)+92))
	N = int32(1) << (uint(g) % 32)
	if L&N != 0 {
		k = h
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = int32(int64(L) | int64(N))
	if g != 1 {
		k = h
		d = c
		goto a
	}
	q = h
	goto n
v:
	if t != 0 {
		goto w
	}
	goto c
x:
	h = K
	goto y
o:
	m.StepsLeft = b - 1
	as = Fn1742(m, q)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto t
	}
	goto p
q:
	av = *(*int32)(unsafe.Add(a, uint32(n)+20))
	P = av
	goto r
s:
	u = g + 1
	ax = base.B2i32(u < d)
	if u < d {
		E = ax
		F = k
		g = u
		c = d
		goto j
	}
	goto b
	goto b
}
func Fn2656(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, am, an, ao, ap, aq, j, ar, as, at, f, E, F, au, av, aw int32
	var ax, ay, az, aA, w, aB, G, aC, k, l, aD, H, aE, I, n, aF int32
	var aG, aH, aI, aJ, o, aK, aL, aM, aN, p, e, J, K, aO, aP, aQ int32
	var aR, aS, aT, aU, x, aV, aW, q, b, aX, aY, r, aZ, L, a0, N int32
	var a1, a2, a3, a4, a5, O, y, a6, a7, h, a8, P, a9, ba, Q, bb int32
	var R, bc, bd, S, be, T, U, z, bf, bg, bh, bi, V, W, X, bj int32
	var bk, bl, bm, bn, bo, s, bp, bq, br, t, bs, A, bt, B, bu, bv int32
	var Y, d, bw, C, bx, by, bz, Z, bA, g, aa, ab, bB, ac, bC, bD int32
	var bE, bF, bG, bH, ad, ae, af, bI, bJ, bK, bL, bM, bN, u, bO, bP int32
	var bQ int32
	var bR, D, ag, ah, ai, aj, i, ak float64
	var al, bS int64
	v = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	f = l0
	E = v
	F = v
	D = float64(0)
h:
	au = m.G1
	if au == 2 {
		goto i
	}
	w = v
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	k = E
	l = F
l:
	aD = m.G1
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
	bu = m.G1
	if bu == 0 {
		goto q
	}
	Y = B
r:
	d = Y
s:
	bw = m.G1
	if bw != 0 {
		goto t
	}
	C = base.B2i32(d == 0)
u:
	bx = m.G1
	by = m.G1
	if by != 0 {
		goto v
	}
	if C != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if al <= 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if bz != 0 {
		goto w
	}
	bS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aj = base.F64_convert_i64_s(bS)
x:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	g = Z
	i = base.F64_div(aj, base.F64_convert_i64_u(al))
	aa = base.B2i32(bA&144 == 0)
y:
	if aa != 0 {
		goto z
	}
	ab = 1
A:
	if ab != 0 {
		goto B
	}
C:
	bE = m.G1
	if bE == 0 {
		goto D
	}
c:
	bG = m.G1
	if bG == 0 {
		goto E
	}
a:
	m.StepsLeft = c
	return
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	bR = *(*float64)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = ar
	E = at
	F = as
	D = bR
	goto h
d:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = af
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ad
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ae
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	m.StepsLeft = c
	return
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	w = aA
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(G)+16)))
	k = G
	l = base.B2i32(aC < 0)
	goto l
m:
	H = aD
	goto n
o:
	aE = m.G1
	I = 0
	if base.B2i32(aE == I)|base.B2i32(w == I) != 0 {
		goto F
	}
	A = k
G:
	bt = m.G1
	if bt == 0 {
		d = A
		goto s
	}
	B = A
	goto p
F:
	n = 0
	aF = m.G1
	if aF == 2 {
		goto H
	}
	p = f
	e = n
	J = n
	K = n
I:
	aO = m.G1
	if aO == 2 {
		goto J
	}
	x = n
K:
	aV = m.G1
	if aV == 0 {
		goto L
	}
	q = J
	b = K
M:
	aX = m.G1
	if aX == 0 {
		goto N
	}
	r = p
O:
	aZ = m.G1
	if r != 0 {
		goto P
	}
	L = 1
Q:
	if L != 0 {
		goto R
	}
S:
	a3 = m.G1
	if a3 == 0 {
		goto T
	}
e:
	a5 = m.G1
	if a5 == 0 {
		goto U
	}
	y = r
V:
	a6 = m.G1
	if a6 == 0 {
		goto W
	}
	h = q
X:
	a8 = m.G1
	if h != 0 {
		goto Y
	}
	P = 1
Z:
	if P != 0 {
		goto aa
	}
	S = h
ab:
	be = m.G1
	if be == 0 {
		goto ac
	}
	U = S
ad:
	z = U
ae:
	bf = m.G1
	if bf == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		ad = k
		ae = l
		ak = D
		af = 0
		goto d
	}
	A = t
	goto G
H:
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
	p = aK
	e = aL
	J = aN
	K = aM
	goto I
f:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = X
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = W
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	t = 0
	goto b
J:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = aU
	goto K
L:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = base.B2i32(0 < e)
	b = aW
	goto M
N:
	if q != 0 {
		y = p
		goto V
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	r = base.B2i32(aY&144 == 0)
	goto O
P:
	L = aZ
	goto Q
R:
	a0 = m.G1
	N = 0
	if base.B2i32(a0 == N)|base.B2i32(x == N) != 0 {
		goto ag
	}
ah:
	a2 = m.G1
	if a2 == 0 {
		goto e
	}
	goto S
ag:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		V = r
		W = q
		X = 0
		goto f
	}
	goto ah
T:
	a4 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a4)
	goto e
U:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	t = O
	goto b
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = base.B2i32(e <= a7)
	goto X
Y:
	P = a8
	goto Z
aa:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(x == 1) != 0 {
		goto ai
	}
	R = h
aj:
	bc = m.G1
	if bc == 0 {
		goto ak
	}
	S = R
	goto ab
ai:
	m.StepsLeft = c - 1
	ba = Fn1726(m, b, e, 0)
	a = m.M
	c = m.StepsLeft
	Q = 1
	bb = m.G1
	if bb == Q {
		V = y
		W = h
		X = Q
		goto f
	}
	R = ba
	goto aj
ak:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = bd
	goto ae
ac:
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = T
	goto ad
af:
	bg = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if z == 0 {
		goto al
	}
	if e != 0 {
		goto am
	}
an:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = bi
	goto b
al:
	t = 0
	goto b
am:
	base.MemoryFill(m, z, int32(0), e)
	goto an
q:
	bv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Y = bv
	goto r
t:
	C = l
	goto u
v:
	g = d
	i = D
	aa = f
	goto y
w:
	ag = *(*float64)(unsafe.Add(a, uint32(d)))
	ah = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if uint64(base.I64_reinterpret_f64(ah)&9223372036854775807) < 9218868437227405312 {
		goto ao
	}
	ai = ag
ap:
	aj = ai
	goto x
ao:
	ai = base.F64_add(ag, ah)
	goto ap
z:
	ab = bx
	goto A
B:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(w == 1) != 0 {
		goto aq
	}
ar:
	bD = m.G1
	if bD == 0 {
		goto c
	}
	goto C
aq:
	m.StepsLeft = c - 1
	Fn1730(m, g)
	a = m.M
	c = m.StepsLeft
	ac = 1
	bC = m.G1
	if bC == ac {
		ad = g
		ae = C
		ak = i
		af = ac
		goto d
	}
	goto ar
D:
	bF = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bF)
	goto c
E:
	if base.F64_ne(i, i) != 0 {
		goto a
	}
	bH = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bH)
	*(*float64)(unsafe.Add(a, uint32(g))) = i
	goto a
}
func Fn2661(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ak, al, am, an, ao, z, ap, aq, ar, d, J, K, as, at, au int32
	var av, aw, ax, ay, g, az, L, aA, j, k, aB, N, aC, O, l, aD int32
	var aE, aF, aG, aH, n, aI, aJ, aK, aL, o, e, P, Q, aM, aN, aO int32
	var aP, aQ, aR, aS, A, aT, aU, p, c, aV, aW, q, aX, R, aY, S int32
	var aZ, a0, a1, a2, a3, T, B, a4, a5, h, a6, U, a7, a8, V, a9 int32
	var W, ba, bb, X, bc, Y, Z, C, bd, be, bf, bg, aa, ab, ac, bh int32
	var bi, bj, bk, bl, bm, r, bn, bo, bp, s, bq, D, br, E, bs, bt int32
	var ad, f, bu, bv, ae, af, bw, F, bx, by, ag, bz, i, t, bA, bB int32
	var u, bC, bD, bE, G, bF, bG, bH, bI, bJ, ah, ai, aj, bK, bL, H int32
	var bM, bN, v, w, x, bO, bP, bQ, bR, bS, bT, I, bU, bV, bW int32
	_, _ = bG, bI
	y = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	d = l0
	J = y
	K = y
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	g = y
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	j = J
	k = K
k:
	aB = m.G1
	N = 0
	if k&base.B2i32(aB == N) == N {
		goto l
	}
	E = j
m:
	bs = m.G1
	if bs == 0 {
		goto n
	}
	ad = E
o:
	f = ad
p:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto q
	}
	ae = base.B2i32(f == 0)
r:
	if ae != 0 {
		goto s
	}
	af = 1
t:
	if af == 0 {
		goto a
	}
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	by = m.G1
	if by == 0 {
		goto w
	}
	i = d
	t = f
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
	u = t
z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	G = u
B:
	bF = m.G1
	if bF == 0 {
		goto C
	}
	ai = G
D:
	aj = ai
E:
	bK = m.G1
	if bK == 0 {
		goto F
	}
	H = aj
G:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
a:
	m.StepsLeft = b
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = ap
	J = ar
	K = aq
	goto g
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = x
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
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
	g = ay
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(L)+16)))
	j = L
	k = base.B2i32(aA < 0)
	goto k
l:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(g == O) != 0 {
		goto I
	}
	D = j
J:
	br = m.G1
	if br == 0 {
		f = D
		goto p
	}
	E = D
	goto m
I:
	l = 0
	aD = m.G1
	if aD == 2 {
		goto K
	}
	o = d
	e = l
	P = l
	Q = l
L:
	aM = m.G1
	if aM == 2 {
		goto M
	}
	A = l
N:
	aT = m.G1
	if aT == 0 {
		goto O
	}
	p = P
	c = Q
P:
	aV = m.G1
	if aV == 0 {
		goto Q
	}
	q = o
R:
	aX = m.G1
	if q != 0 {
		goto S
	}
	R = 1
T:
	if R != 0 {
		goto U
	}
V:
	a1 = m.G1
	if a1 == 0 {
		goto W
	}
d:
	a3 = m.G1
	if a3 == 0 {
		goto X
	}
	B = q
Y:
	a4 = m.G1
	if a4 == 0 {
		goto Z
	}
	h = p
aa:
	a6 = m.G1
	if h != 0 {
		goto ab
	}
	U = 1
ac:
	if U != 0 {
		goto ad
	}
	X = h
ae:
	bc = m.G1
	if bc == 0 {
		goto af
	}
	Z = X
ag:
	C = Z
ah:
	bd = m.G1
	if bd == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bq = m.G1
	if bq == 1 {
		v = d
		w = j
		x = 0
		goto b
	}
	D = s
	goto J
K:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aI
	e = aJ
	P = aL
	Q = aK
	goto L
e:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ac
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	s = 0
	goto c
M:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	A = aS
	goto N
O:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(0 < e)
	c = aU
	goto P
Q:
	if p != 0 {
		B = o
		goto Y
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	q = base.B2i32(aW&144 == 0)
	goto R
S:
	R = aX
	goto T
U:
	aY = m.G1
	S = 0
	if base.B2i32(aY == S)|base.B2i32(A == S) != 0 {
		goto aj
	}
ak:
	a0 = m.G1
	if a0 == 0 {
		goto d
	}
	goto V
aj:
	m.StepsLeft = b - 1
	Fn1730(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		aa = q
		ab = p
		ac = 0
		goto e
	}
	goto ak
W:
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a2)
	goto d
X:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	s = T
	goto c
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = base.B2i32(e <= a5)
	goto aa
ab:
	U = a6
	goto ac
ad:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(A == 1) != 0 {
		goto al
	}
	W = h
am:
	ba = m.G1
	if ba == 0 {
		goto an
	}
	X = W
	goto ae
al:
	m.StepsLeft = b - 1
	a8 = Fn1726(m, c, e, 0)
	a = m.M
	b = m.StepsLeft
	V = 1
	a9 = m.G1
	if a9 == V {
		aa = B
		ab = h
		ac = V
		goto e
	}
	W = a8
	goto am
an:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = bb
	goto ah
af:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	Z = Y
	goto ag
ai:
	be = 32768
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(be)
	bf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if C == 0 {
		goto ao
	}
	if e != 0 {
		goto ap
	}
aq:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = bg
	goto c
ao:
	s = 0
	goto c
ap:
	base.MemoryFill(m, C, int32(0), e)
	goto aq
n:
	bt = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ad = bt
	goto o
q:
	ae = k
	goto r
s:
	af = bu
	goto t
u:
	F = 1
	m.StepsLeft = b - 1
	Fn1810(m, d, f, F)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == F {
		v = d
		w = f
		x = F
		goto b
	}
	goto v
w:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if ag == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[16]))
	i = ag
	t = base.B2i32(bz == 0)
	goto x
y:
	if t != 0 {
		aj = t
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, _consts[18]))
	u = bB
	goto z
A:
	m.StepsLeft = b - 1
	bD = m.T0[u].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		v = i
		w = u
		x = 2
		goto b
	}
	G = bD
	goto B
C:
	bG = 18699368
	bH = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = bH - G
	bI = 18699404
	bJ = *(*int32)(unsafe.Add(a, _consts[20]))
	ah = bJ - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = ah
	ai = ah
	goto D
F:
	bL = *(*int32)(unsafe.Add(a, _consts[17]))
	H = bL
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		v = i
		w = H
		x = 3
		goto b
	}
	goto a
	goto a
}
func Fn2807(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aJ, aK, aL, aM, aN, f, aO, aP, aQ, aR, aS, aT, E, d, U int32
	var V, F, G, aU, aV, aW, aX, aY, aZ, a0, H, a1, q, g, a2, W int32
	var a3, X, l, a4, a5, a6, a7, a8, n, a9, ba, bb, bc, bd, b, Y int32
	var Z, I, r, be, bf, bg, bh, bi, bj, bk, J, bl, aa, e, s, bm int32
	var bn, h, t, bo, K, bp, ab, ac, ad, u, v, bq, ae, af, br, bs int32
	var L, bt, ag, bu, bv, bw, bx, ah, by, ai, aj, w, x, N, O, bz int32
	var bA, bB, y, ak, al, P, bC, am, bD, bE, bF, Q, bG, bH, an, ao int32
	var bI, ap, aq, ar, as, at, bJ, bK, bL, bM, bN, bO, o, bP, bQ, bR int32
	var i, bS, z, bT, au, R, p, bU, bV, bW, av, bX, aw, S, bY, bZ int32
	var b0, b1, b2, b3, ax, b4, b5, A, B, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ay, ce, cf, az, cg, ch, ci, cj, ck, cl, cm, cn, aA, co, cp int32
	var cq, T, aB, cr, aC, C, cs, aD, aE, D, ct, aF, aG, aH, aI, cu int32
	var cv, cw, cx, cy, cz, j, cA, cB, cC int32
	var cD, cE, cF, cG, cH int64
	k = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	E = l0
	d = l1
	U = k
	V = k
	F = k
	G = k
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	H = k
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	q = U
	g = V
m:
	a2 = m.G1
	if q != 0 {
		goto n
	}
	W = 1
o:
	if W == 0 {
		D = g
		goto b
	}
	a3 = m.G1
	X = 0
	if base.B2i32(a3 == X)|base.B2i32(H == X) != 0 {
		goto p
	}
	z = G
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
	R = q
	p = F
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	S = R
u:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(H == 1) != 0 {
		goto v
	}
	aC = S
w:
	C = aC
c:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	aE = g
y:
	D = aE
b:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = aO
	d = aT
	U = aP
	V = aQ
	F = aR
	G = aS
	goto i
e:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aH
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	m.StepsLeft = c
	return 0
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	H = a0
	goto k
l:
	cD = int64(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	q = base.B2i32(int64(1)<<(uint(cD)%64)&281474976776193 == 0)
	g = 0
	goto m
n:
	W = a2
	goto o
p:
	l = 0
	a4 = m.G1
	if a4 == 2 {
		goto A
	}
	b = d
	Y = l
	Z = l
	I = l
	r = l
B:
	be = m.G1
	if be == 2 {
		goto C
	}
	J = l
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
	e = Y
	s = Z
F:
	bm = m.G1
	if bm == 0 {
		goto G
	}
	h = s
	t = I
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	u = t
	v = r
J:
	bq = m.G1
	ae = 0
	if base.B2i32(bq == ae)|base.B2i32(J == ae) != 0 {
		goto K
	}
	L = e
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	ai = L
	aj = h
N:
	w = ai
	x = aj
	N = u
	O = v
f:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	y = w
	ak = x
	al = N
	P = O
P:
	bC = m.G1
	if bC == 0 {
		goto Q
	}
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(J == 1) != 0 {
		goto S
	}
	an = P
T:
	ao = an
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bS = m.G1
	if bS == 1 {
		aF = q
		aG = F
		aH = G
		aI = 0
		goto e
	}
	z = i
	goto q
A:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = a9
	Y = bd
	Z = ba
	I = bb
	r = bc
	goto B
g:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = at
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = as
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	i = 0
	goto a
C:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	J = bk
	goto D
E:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	e = aa
	s = base.B2i32(aa&18 == 0)
	goto F
G:
	if s != 0 {
		y = e
		ak = s
		al = I
		P = r
		goto P
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = bn
	t = base.B2i32(e&1024 == 0)
	goto H
I:
	if t != 0 {
		w = e
		x = h
		N = t
		O = r
		goto f
	}
	K = 0
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = bp + h
	if ab <= K {
		goto W
	}
	ad = ab
X:
	u = ad
	v = K
	goto J
W:
	ac = 1
	if e&16 == 0 {
		w = e
		x = h
		N = ac
		O = K
		goto f
	}
	ad = ac
	goto X
K:
	af = 1
	m.StepsLeft = c - 1
	br = Fn1726(m, b, u, af)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == af {
		ap = e
		aq = h
		ar = u
		as = v
		at = 0
		goto g
	}
	L = br
	goto L
M:
	if L != 0 {
		ao = v
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag != 0 {
		goto Y
	}
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = bw + bx
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	ai = by & -1537
	aj = ah
	goto N
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, bu+bv, int32(0), ag)
	goto Z
O:
	bA = w | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bA)
	if x != 0 {
		bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
		i = bB
		goto a
	}
	i = 0
	goto a
Q:
	am = 514
	if y&am != am {
		goto aa
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if bD == 1 {
		bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
		i = bE
		goto a
	}
aa:
	if y&1 == 0 {
		goto R
	}
	i = 0
	goto a
S:
	Q = 1
	m.StepsLeft = c - 1
	bG = Fn1677(m, b, Q)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == Q {
		ap = y
		aq = ak
		ar = al
		as = P
		at = Q
		goto g
	}
	an = bG
	goto T
V:
	i = ao
	goto a
r:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	R = base.B2i32(au&2 == 0)
	p = au
	goto s
t:
	if R != 0 {
		goto ab
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bV == 1 {
		bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
		C = bW
		goto c
	}
ab:
	if p&16 != 0 {
		goto ac
	}
	aw = p & 1
	if aw != 0 {
		D = g
		goto b
	}
	S = aw
	goto u
ac:
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p&1024 == 0 {
		C = av
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	C = av + bX
	goto c
v:
	bZ = m.G1
	if bZ == 2 {
		goto ad
	}
	A = d
	B = 1
ae:
	b6 = m.G1
	b7 = m.G1
	if b7 == 2 {
		goto af
	}
	ay = 0
ag:
	if base.B2i32(b6 == 0)|base.B2i32(ay == 0) != 0 {
		goto ah
	}
	az = B
ai:
	cg = m.G1
	if cg == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = 1
	cr = m.G1
	if cr == aB {
		aF = S
		aG = p
		aH = z
		aI = aB
		goto e
	}
	aC = T
	goto w
ad:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	A = b4
	B = b5
	goto ae
ak:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = A
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = B
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	T = 0
	goto d
af:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ay = cd
	goto ag
ah:
	m.StepsLeft = c - 1
	ce = Fn1677(m, A, B)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto ak
	}
	az = ce
	goto ai
aj:
	if az != 0 {
		ch = *(*int32)(unsafe.Add(a, uint32(A)+12))
		T = ch
		goto d
	}
	T = 0
	goto d
x:
	if C < 17 {
		D = g
		goto b
	}
	cE = *(*int64)(unsafe.Add(a, uint32(z)))
	aD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cF = *(*int64)(unsafe.Add(a, uint32(aD)+56))
	cG = *(*int64)(unsafe.Add(a, uint32(z+8)))
	cH = *(*int64)(unsafe.Add(a, uint32(aD - -64)))
	aE = base.B2i32(cE^cF|(cG^cH) == 0)
	goto y
z:
	m.StepsLeft = c
	return D
}
func Fn3070(m *base.Module, l0 int32) int32 {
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
	W = Fn3063(m, s, c)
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
func Fn3135(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aH, aI, aJ, aK, aL, o, aM, aN, aO, aP, f, d, W, y, aQ int32
	var aR, aS, aT, aU, aV, aW, z, aX, p, aY, X, Y, Z, A, B, aZ int32
	var aa, C, a0, a1, a2, a3, a4, g, a5, a6, a7, a8, a9, ba, q, r int32
	var D, s, E, ab, bb, i, bc, bd, be, bf, bg, bh, bi, F, bj, ac int32
	var G, bk, bl, c, bm, bn, ad, j, bo, H, I, ae, bp, J, af, bq int32
	var ag, br, bs, ah, ai, aj, ak, bt, bu, bv, bw, bx, by, h, bz, bA int32
	var bB, al, bC, am, e, an, bD, ao, K, L, bE, ap, N, bF, aq, bG int32
	var bH, bI, bJ, bK, k, bL, bM, bN, bO, bP, t, O, u, P, Q, bQ int32
	var bR, bS, bT, bU, bV, bW, R, bX, ar, bY, bZ, S, b0, b1, T, b2 int32
	var b3, as, b4, at, b5, au, av, aw, b6, b7, b8, b9, ca, cb, l, cc int32
	var cd, ce, ax, ay, cf, v, cg, az, ch, U, aA, ci, V, aB, aC, n int32
	var cj, aD, aE, aF, aG, ck, cl, cm, cn, co, cp, w, cq, cr, cs int32
	x = 0
	aH = m.G1
	if aH == 2 {
		goto j
	}
	f = l0
	d = l1
	W = x
	y = x
k:
	aQ = m.G1
	if aQ == 2 {
		goto l
	}
	z = x
m:
	aX = m.G1
	if aX != 0 {
		goto n
	}
	p = base.B2i32(d == 0)
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	B = p
q:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(z == aa) != 0 {
		goto r
	}
	am = d
s:
	e = am
	an = B
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	K = an
	L = y
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	N = K
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(z == 1) != 0 {
		goto y
	}
	v = N
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	aC = v
B:
	n = aC
a:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = aM
	d = aP
	W = aN
	y = aO
	goto k
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aG
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aF
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	m.StepsLeft = b
	return 0
l:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto m
n:
	p = W
	goto o
p:
	if p != 0 {
		A = p
		goto c
	}
	X = d & 3
	if X != 0 {
		A = X
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = base.B2i32(Y&31 == 7)
	if Y&31 == 7 {
		e = d
		an = Z
		goto t
	}
	A = Z
c:
	B = A
	goto q
r:
	C = 0
	a0 = m.G1
	if a0 == 2 {
		goto D
	}
	q = d
	r = 7
	D = 16781400
	s = 3361
	E = C
	ab = C
E:
	bb = m.G1
	if bb != 0 {
		goto F
	}
	i = 2
G:
	bc = m.G1
	if bc == 2 {
		goto H
	}
	F = C
I:
	bj = m.G1
	ac = 0
	if base.B2i32(bj == ac)|base.B2i32(F == ac) != 0 {
		goto J
	}
	c = E
K:
	bm = m.G1
	if bm == 0 {
		goto L
	}
	J = r
	af = i
M:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(F == 1) != 0 {
		goto N
	}
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G1
	if bC == 1 {
		aD = d
		aE = B
		aF = y
		aG = 0
		goto b
	}
	am = al
	goto s
e:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ak
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ai
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	al = 0
	goto d
D:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+20))
	q = a5
	r = a6
	D = a7
	s = a8
	E = a9
	ab = ba
	goto E
F:
	i = ab
	goto G
H:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	F = bi
	goto I
J:
	G = 0
	m.StepsLeft = b - 1
	bk = Fn8762(m, q, s, G, G)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		ah = r
		ai = i
		aj = E
		ak = G
		goto e
	}
	c = bk
	goto K
L:
	switch c - 2 {
	case 0, 8:
		ae = i
		goto Q
	default:
	}
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	H = i
	I = bn & 31
g:
	if I != r {
		goto R
	}
	ae = c
Q:
	al = ae
	goto d
R:
	m.StepsLeft = b - 1
	bp = Fn7947(m, s)
	a = m.M
	b = m.StepsLeft
	J = bp
	af = H
	goto M
f:
	ad = 1
	j = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(j) <= 5)&(int32(base.Ui32(int32(43))>>(uint(j)%32))&ad) == 0 {
		H = j
		I = c&ad | 20
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[22])))
	H = j
	I = bo
	goto g
N:
	m.StepsLeft = b - 1
	Fn4040(m, q, D, J, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	br = m.G1
	if br == ag {
		ah = J
		ai = af
		aj = c
		ak = ag
		goto e
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ao = 2
	K = ao
	L = base.B2i32(e == ao)
	goto v
w:
	if L != 0 {
		n = K
		goto a
	}
	ap = 1
	if f == e {
		n = ap
		goto a
	}
	N = ap
	goto x
y:
	aq = 0
	bG = m.G1
	if bG == 2 {
		goto S
	}
	t = 1643
	O = f
	u = e
	P = e
	Q = aq
T:
	bQ = m.G1
	if bQ == 2 {
		goto U
	}
	R = aq
V:
	bX = m.G1
	ar = 0
	if base.B2i32(bX == ar)|base.B2i32(R == ar) != 0 {
		goto W
	}
	S = u
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	T = Q
Z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(R == 1) != 0 {
		goto aa
	}
	at = t
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = 1
	cf = m.G1
	if cf == ay {
		aD = e
		aE = N
		aF = L
		aG = ay
		goto b
	}
	v = ax
	goto z
S:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = bL
	O = bP
	u = bM
	P = bN
	Q = bO
	goto T
i:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aw
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = av
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	ax = 0
	goto h
U:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	R = bW
	goto V
W:
	m.StepsLeft = b - 1
	bY = Fn4500(m, u)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		au = u
		av = Q
		aw = 0
		goto i
	}
	S = bY
	goto X
Y:
	m.StepsLeft = b - 1
	b1 = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	T = b1
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn8127(m, t, O, S, P, 0, T)
	a = m.M
	b = m.StepsLeft
	as = 1
	b4 = m.G1
	if b4 == as {
		au = S
		av = T
		aw = as
		goto i
	}
	at = b3
	goto ab
ac:
	ax = at
	goto h
A:
	if v != 10 {
		n = v
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az&8192 != 0 {
		goto ad
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f+12)))
	U = ch
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if aA&8192 != 0 {
		goto af
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e+12)))
	V = ci
ag:
	if U == V {
		n = 1
		goto a
	}
	if 0 < U-V {
		goto ah
	}
	aB = -1
ai:
	aC = aB
	goto B
ad:
	U = int32(uint32(az)>>15) & 127
	goto ae
af:
	V = int32(uint32(aA)>>15) & 127
	goto ag
ah:
	aB = 3
	goto ai
C:
	m.StepsLeft = b
	return n
}
func Fn3226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	k = ag
	goto j
k:
	m.StepsLeft = b - 1
	ai = Fn3063(m, k, c)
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
	Fn3067(m, d, 0, c, e, d)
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
	ar = Fn3077(m, o, f)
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
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	w = K
	goto J
K:
	m.StepsLeft = b - 1
	Fn8856(m, w, 2)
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
func Fn3242(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, P, Q, R, S, T, d, U, V, W, X, Y, s, e, F, t int32
	var u, Z, aa, ab, ac, ad, ae, af, j, ag, ah, G, ai, H, f, k int32
	var aj, ak, I, al, am, J, c, an, K, ao, l, n, v, o, ap, L int32
	var aq, p, w, x, ar, N, as, at, q, g, y, au, av, r, z, aw int32
	var ax, ay, O, az, A, B, C, D, E, aA, aB, aC, aD, aE, aF, h int32
	var aG, aH, aI int32
	i = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	s = l0
	e = l1
	F = i
	t = i
	u = i
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	j = i
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	f = s
	k = F
h:
	aj = m.G1
	if aj|k == 0 {
		c = f >> 1
		goto i
	}
	ak = m.G1
	I = 0
	if base.B2i32(ak == I)|base.B2i32(j == I) != 0 {
		goto j
	}
	J = t
k:
	c = J
i:
	an = m.G1
	if an == 0 {
		goto l
	}
	n = f
	v = k
	o = u
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	p = n
	w = v
	x = c
o:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	q = p
	g = w
	y = x
b:
	au = m.G1
	if au == 0 {
		goto s
	}
	r = q
	z = y
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	O = r
v:
	az = m.G1
	if az == 0 {
		goto w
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
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = U
	e = Y
	F = V
	t = W
	u = X
	goto d
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = E
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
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
	ah = *(*int32)(unsafe.Add(a, uint32(s+8)))
	G = 16
	ai = *(*int32)(unsafe.Add(a, uint32(ah+G)))
	H = *(*int32)(unsafe.Add(a, uint32(ai-G)))
	f = H
	k = base.B2i32(H&1 == 0)
	goto h
j:
	m.StepsLeft = b - 1
	al = Fn5901(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		A = f
		B = k
		C = t
		D = u
		E = 0
		goto a
	}
	J = al
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K&8192 != 0 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	l = ao
y:
	n = l
	v = l
	o = base.B2i32(l < c)
	goto m
x:
	l = int32(uint32(K)>>15) & 127
	goto y
n:
	if o != 0 {
		q = n
		g = v
		y = c
		goto b
	}
	L = base.B2i32(0 <= c)
	if 0 <= c {
		q = n
		g = c
		y = L
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	p = aq
	w = c
	x = L
	goto o
p:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16864446, 0)
	a = m.M
	b = m.StepsLeft
	N = 1
	as = m.G1
	if as == N {
		A = p
		B = w
		C = x
		D = o
		E = N
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	av = *(*int32)(unsafe.Add(a, _consts[23]))
	r = q - g
	z = av
	goto t
u:
	m.StepsLeft = b - 1
	ax = Fn3089(m, e, z, r, g)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		A = r
		B = g
		C = z
		D = o
		E = 2
		goto a
	}
	O = ax
	goto v
w:
	m.StepsLeft = b
	return O
}
func Fn3415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = Fn4592(m, 16)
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
	Fn4467(m, p, i)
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
	Fn4467(m, r, k)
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
	Fn7976(m, E, G, F)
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
func Fn3426(m *base.Module) int32 {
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
	bn = *(*int32)(unsafe.Add(a, _consts[24]))
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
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
	bH = *(*int32)(unsafe.Add(a, _consts[26]))
	r = bH
	s = al
	goto T
U:
	if r == 0 {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[27]))
	if bJ == 0 {
		I = r
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = am
	t = am
	goto V
aa:
	I = 18709248
	goto c
W:
	m.StepsLeft = b - 1
	bL = Fn8865(m, t)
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
	cg = *(*int32)(unsafe.Add(a, _consts[26]))
	v = cg
	w = aw
	goto ag
ah:
	if v == 0 {
		goto an
	}
	ci = *(*int32)(unsafe.Add(a, _consts[27]))
	if ci == 0 {
		L = v
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ax
	x = ax
	goto ai
an:
	L = 18709248
	goto e
aj:
	m.StepsLeft = b - 1
	ck = Fn8865(m, x)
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
	cP = *(*int32)(unsafe.Add(a, _consts[26]))
	y = cP
	z = aH
	goto at
au:
	if y == 0 {
		goto aA
	}
	cR = *(*int32)(unsafe.Add(a, _consts[27]))
	if cR == 0 {
		R = y
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aI
	A = aI
	goto av
aA:
	R = 18709248
	goto g
aw:
	m.StepsLeft = b - 1
	cT = Fn8865(m, A)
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
	da = Fn3405(m, aO, c, B, 0)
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
	du = Fn4592(m, 16)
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
	dz = Fn4475(m, aa, E)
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
func Fn3526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aa = Fn3512(m, j)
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
	ad = Fn3513(m, p, r, x)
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
	Fn8601(m, k, C, D)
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
	am = Fn3512(m, l)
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
	ap = Fn3512(m, n)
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
	as = Fn3513(m, p, t, u)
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
func Fn3537(m *base.Module, l0 int32) int32 {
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
	bD = Fn4725(m, o, 2612)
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
	bU = Fn5901(m, g)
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
	ce = Fn4725(m, q, 2612)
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
	cv = Fn5901(m, h)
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
	ae = *(*int64)(unsafe.Add(a, _consts[28]))
	ab = c + 16
	af = *(*int64)(unsafe.Add(a, _consts[29]))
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
func Fn3631(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, L, N, O, P, Q, l, R, S, T, A, c, B, U, V, W int32
	var X, Y, Z, aa, f, ab, ac, C, e, g, ad, D, E, ae, F, G int32
	var h, n, af, H, ag, ah, d, ai, I, aj, o, J, i, p, ak, q int32
	var r, al, am, j, an, K, ao, ap, s, k, aq, t, ar, as, at, u int32
	var v, w, x, au, av, aw, ax, ay, az, y, aA, aB, aC int32
	z = 0
	L = m.G1
	if L == 2 {
		goto e
	}
	A = l0
	c = l1
	B = z
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	f = z
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	e = A
	g = B
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
	n = g
l:
	af = m.G1
	H = 0
	if base.B2i32(af == H)|base.B2i32(f == H) != 0 {
		goto m
	}
	d = n
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	J = c
p:
	i = J
	p = d
c:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	q = i
	r = p
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	j = q
t:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	s = j
	k = r
d:
	aq = m.G1
	if aq == 0 {
		goto x
	}
	t = e
y:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(f == 2) != 0 {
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
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A = R
	c = T
	B = S
	goto f
a:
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
	ac = m.G0
	C = ac - 32
	m.G0 = C
	e = C
	g = base.B2i32(c == 0)
	goto j
k:
	if g != 0 {
		h = g
		goto b
	}
	D = c & 3
	if D != 0 {
		h = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = base.B2i32(E&31 != 12)
	if E&31 != 12 {
		h = ae
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = base.B2i32(F&-2 == 17965872)
	if F&-2 == 17965872 {
		i = c
		p = G
		goto c
	}
	h = G
b:
	n = h
	goto l
m:
	m.StepsLeft = b - 1
	ag = Fn3573(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		u = e
		v = c
		w = n
		x = 0
		goto a
	}
	d = ag
	goto n
o:
	if d < 0 {
		q = c
		r = d
		goto r
	}
	I = 2
	if d == 2147483647 {
		i = I
		p = d
		goto c
	}
	if 255 < uint32(d) {
		s = I
		k = d
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	o = Fn3087(m, aj, d)
	a = m.M
	b = m.StepsLeft
	if o == 2 {
		s = o
		k = d
		goto d
	}
	J = o
	goto p
q:
	m.G0 = e + 32
	m.StepsLeft = b
	return i
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	j = am
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, j, 16997558, e)
	a = m.M
	b = m.StepsLeft
	K = 1
	ao = m.G1
	if ao == K {
		u = e
		v = j
		w = r
		x = K
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	t = e + 16
	goto y
z:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, t)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = t
		v = s
		w = k
		x = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aW = Fn6094(m, q, 8, 16857692, 3409)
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
	Fn7564(m, c)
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
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	r = bu
	goto X
Y:
	m.StepsLeft = b - 1
	bw = Fn4463(m, r, 8, 40)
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
	u = 1996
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
	b7 = Fn6413(m, u, C, af, -1)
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
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ag
	I = l + 8
	J = ag
	goto ap
aq:
	m.StepsLeft = b - 1
	cb = Fn8784(m, 4743, I, H, J)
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
	Fn8601(m, w, 0, am)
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
	Fn4103(m, n)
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
func Fn3690(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aP, aQ, aR, aS, aT, D, aU, aV, aW, f, g, ab, aX, aY, aZ int32
	var a0, a1, a2, a3, d, a4, u, a5, a6, ac, a7, a8, ad, c, a9, ba int32
	var h, ae, bb, af, bc, E, bd, be, bf, bg, bh, ag, bi, bj, v, ah int32
	var bk, bl, bm, bn, bo, bp, bq, ai, br, bs, F, bt, aj, bu, bv, ak int32
	var bw, bx, by, bz, bA, bB, bC, al, bD, bE, bF, am, an, bG, G, bH int32
	var i, bI, ao, bJ, bK, bL, bM, bN, ap, bO, bP, w, aq, bQ, bR, bS int32
	var bT, bU, bV, bW, ar, bX, bY, H, bZ, as, b0, b1, at, b2, b3, b4 int32
	var b5, b6, b7, b8, au, b9, ca, cb, av, cc, j, cd, I, ce, cf, cg int32
	var ch, ci, x, cj, ck, cl, cm, J, K, L, N, cn, co, cp, cq, cr int32
	var cs, ct, cu, aw, ax, cv, cw, r, cx, cy, cz, cA, cB, cC, cD, y int32
	var cE, cF, cG, ay, cH, z, cI, A, cJ, cK, cL, cM, cN, k, cO, cP int32
	var cQ, cR, cS, cT, O, B, P, s, Q, az, cU, cV, cW, cX, cY, cZ int32
	var c0, R, c1, c2, e, S, C, T, t, c3, aA, U, c4, aB, aC, c5 int32
	var c6, V, c7, aD, W, X, c8, c9, aE, da, aF, db, aG, aH, aI, aJ int32
	var dc, dd, de, df, dg, dh, l, di, dj, dk, aK, dl, aL, dm, aM, aN int32
	var aO, dn, do, Y, dp, dq, dr, n, o, p, q, ds, dt, du, dv, dw int32
	var dx, Z, dy, dz, dA int32
	aa = 0
	aP = m.G1
	if aP == 2 {
		goto g
	}
	f = l0
	g = l1
	ab = aa
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	d = aa
j:
	a4 = m.G1
	if a4 != 0 {
		goto k
	}
	u = base.B2i32(g&1 == 0)
l:
	a5 = m.G1
	if u|a5 != 0 {
		goto m
	}
	c = g >> 1
n:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto o
	}
	h = base.B2i32(c < 0)
p:
	if h != 0 {
		goto q
	}
	ae = 1
r:
	if ae != 0 {
		goto s
	}
	aM = f
	aN = c
	aO = h
t:
	dn = m.G1
	if dn == 0 {
		goto u
	}
	Y = aM
v:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 5) != 0 {
		goto w
	}
x:
	dr = m.G1
	if dr == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = aU
	g = aW
	ab = aV
	goto h
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = q
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = n
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = p
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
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
	d = a3
	goto j
k:
	u = ab
	goto l
m:
	a6 = m.G1
	ac = 0
	if base.B2i32(a6 == ac)|base.B2i32(d == ac) != 0 {
		goto z
	}
	ad = g
A:
	c = ad
	goto n
z:
	m.StepsLeft = b - 1
	a7 = Fn5901(m, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		n = f
		o = g
		p = u
		q = 0
		goto a
	}
	ad = a7
	goto A
o:
	h = u
	goto p
q:
	ae = a9
	goto r
s:
	bb = m.G1
	if c != 0 {
		goto B
	}
	af = 1
C:
	if af != 0 {
		goto D
	}
	i = f
E:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	j = h
G:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
	z = c
I:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	aL = i
K:
	dm = m.G1
	if dm == 0 {
		goto L
	}
	aM = aL
	aN = z
	aO = j
	goto t
B:
	af = bb
	goto C
D:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 1) != 0 {
		goto M
	}
	G = f
N:
	bH = m.G1
	if bH == 0 {
		goto O
	}
	i = G
	goto E
M:
	E = 0
	bd = m.G1
	if bd == 2 {
		goto P
	}
	v = E
	ah = E
Q:
	bk = m.G1
	if bk == 2 {
		goto R
	}
	ai = E
S:
	br = m.G1
	if br == 0 {
		goto T
	}
	F = ah
U:
	bt = m.G1
	aj = 0
	if base.B2i32(bt == aj)|base.B2i32(ai == aj) != 0 {
		goto V
	}
	ak = v
W:
	bw = m.G1
	if bw == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	an = 1
	bG = m.G1
	if bG == an {
		n = f
		o = c
		p = h
		q = an
		goto a
	}
	G = am
	goto N
P:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	bj = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	v = bi
	ah = bj
	goto Q
Y:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(al))) = v
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = F
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	am = 0
	goto b
R:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ai = bq
	goto S
T:
	bs = *(*int32)(unsafe.Add(a, _consts[23]))
	F = bs
	goto U
V:
	m.StepsLeft = b - 1
	bu = Fn3063(m, F, v)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto Y
	}
	ak = bu
	goto W
X:
	am = ak
	goto b
O:
	m.StepsLeft = b
	return G
F:
	ao = 0
	bJ = m.G1
	if bJ == 2 {
		goto Z
	}
	w = c
	aq = ao
aa:
	bQ = m.G1
	if bQ == 2 {
		goto ab
	}
	ar = ao
ac:
	bX = m.G1
	if bX == 0 {
		goto ad
	}
	H = aq
ae:
	bZ = m.G1
	as = 0
	if base.B2i32(bZ == as)|base.B2i32(ar == as) != 0 {
		goto af
	}
	at = w
ag:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		n = i
		o = c
		p = h
		q = 2
		goto a
	}
	j = av
	goto G
Z:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(ap)))
	bP = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	w = bO
	aq = bP
	goto aa
ai:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = w
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = H
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	av = 0
	goto c
ab:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ar = bW
	goto ac
ad:
	bY = *(*int32)(unsafe.Add(a, _consts[23]))
	H = bY
	goto ae
af:
	m.StepsLeft = b - 1
	b0 = Fn3063(m, H, w)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ai
	}
	at = b0
	goto ag
ah:
	av = at
	goto c
H:
	I = 0
	ce = m.G1
	if ce == 2 {
		goto aj
	}
	J = j
	K = I
	L = c
	N = I
ak:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto al
	}
	aw = I
am:
	if base.B2i32(cn == 0)|base.B2i32(aw == 0) != 0 {
		goto an
	}
	r = N
ao:
	cx = m.G1
	if cx == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cH = m.G1
	if cH == 1 {
		n = i
		o = c
		p = j
		q = 3
		goto a
	}
	z = ay
	goto I
aj:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	J = cj
	K = ck
	L = cl
	N = cm
	goto ak
aq:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ax
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(y))) = J
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = N
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	ay = 0
	goto d
al:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aw = cu
	goto am
an:
	ax = 0
	m.StepsLeft = b - 1
	cv = Fn4463(m, ax, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aq
	}
	r = cv
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = L
	*(*int32)(unsafe.Add(a, uint32(r+8))) = K
	*(*int32)(unsafe.Add(a, uint32(r+4))) = J
	ay = r
	goto d
J:
	A = 0
	cJ = m.G1
	if cJ == 2 {
		goto ar
	}
	O = i
	B = 3169
	P = A
	s = 2029
	Q = z
	az = A
as:
	cU = m.G1
	if cU == 2 {
		goto at
	}
	R = A
au:
	c1 = m.G1
	if c1 == 0 {
		goto av
	}
	C = O
	T = P
	t = az
aw:
	c3 = m.G1
	if C != 0 {
		goto ax
	}
	aA = 1
ay:
	U = 0
	c4 = m.G1
	if base.B2i32(c4 == U)|base.B2i32(R == U) != 0 {
		goto az
	}
	aB = U
aA:
	if aB != 0 {
		goto aB
	}
	V = T
aC:
	c7 = m.G1
	if c7 == 0 {
		goto aD
	}
	W = C
	X = B
aE:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(R == 1) != 0 {
		goto aF
	}
	aF = s
aG:
	db = m.G1
	if db == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		n = i
		o = z
		p = j
		q = 4
		goto a
	}
	aL = aK
	goto K
ar:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 24
	cN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	O = cO
	B = cP
	P = cQ
	s = cR
	Q = cS
	az = cT
	goto as
f:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aJ
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 24
	aK = 0
	goto e
at:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	R = c0
	goto au
av:
	c2 = m.G0
	e = c2 - 32
	m.G0 = e
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	C = base.B2i32(s == S)
	T = S
	t = e
	goto aw
ax:
	aA = c3
	goto ay
az:
	aB = aA
	goto aA
aB:
	aC = 0
	m.StepsLeft = b - 1
	c5 = Fn6413(m, s, Q, aC, -1)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aG = C
		aH = B
		aI = T
		aJ = aC
		goto f
	}
	V = c5
	goto aC
aD:
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aD
	W = t + 8
	X = aD
	goto aE
aF:
	m.StepsLeft = b - 1
	c9 = Fn8784(m, 4743, W, V, X)
	a = m.M
	b = m.StepsLeft
	aE = 1
	da = m.G1
	if da == aE {
		aG = W
		aH = X
		aI = V
		aJ = aE
		goto f
	}
	aF = c9
	goto aG
aH:
	m.G0 = t + 32
	aK = aF
	goto e
L:
	m.StepsLeft = b
	return j
u:
	do = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = do
	goto v
w:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16864607, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		n = Y
		o = aN
		p = aO
		q = 5
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, _consts[23]))
	s = aN
	goto H
I:
	m.StepsLeft = b - 1
	aP = Fn3063(m, s, e)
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
	Fn3067(m, c, 0, e, r, c)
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
	ba = Fn8779(m, 2, g)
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
	Fn4467(m, n, C)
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
func Fn3736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, aq, ar, as, at, f, au, av, aw, ax, ay, Q, e, g, h, R int32
	var az, aA, aB, aC, aD, aE, aF, l, aG, aH, S, i, n, aI, aJ, aK int32
	var T, y, aL, aM, aN, aO, aP, o, aQ, aR, aS, aT, d, p, U, z int32
	var aU, aV, aW, aX, aY, aZ, a0, A, a1, a2, q, a3, V, a4, a5, c int32
	var a6, B, a7, a8, W, a9, ba, X, bb, Y, Z, aa, bc, bd, be, bf int32
	var bg, bh, r, bi, bj, bk, C, bl, ab, j, bm, bn, s, t, bo, bp int32
	var bq, br, bs, bt, u, bu, bv, bw, bx, v, D, E, F, by, bz, bA int32
	var bB, bC, bD, bE, bF, ac, ad, bG, bH, ae, bI, bJ, bK, bL, bM, bN int32
	var bO, w, bP, bQ, bR, af, ag, bS, G, bT, H, bU, ah, bV, x, I int32
	var bW, bX, ai, bY, bZ, b0, b1, b2, b3, b4, aj, b5, b6, b7, b8, b9 int32
	var ca, cb, ak, cc, cd, al, am, J, ce, an, cf, cg, ch, ci, cj, ck int32
	var cl, ao, cm, cn, co, cp, cq, cr, cs, ct, cu, K, L, N, O, P int32
	var cv, cw, cx, cy, cz, cA, k, cB, cC, cD int32
	ap = m.G1
	if ap == 2 {
		goto h
	}
	Q = l0
	e = l1
	g = l2
	h = l3
	R = l4
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	l = 0
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	i = Q
	n = R
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
o:
	aK = m.G1
	T = 0
	if base.B2i32(aK == T)|base.B2i32(l == T) != 0 {
		goto p
	}
	ab = n
q:
	j = ab
e:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	s = g
	t = h
s:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	G = s
u:
	bT = m.G1
	if bT != 0 {
		goto v
	}
	H = base.B2i32(G&-3 == 0)
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	x = e
	I = H
y:
	bW = m.G1
	if bW == 0 {
		goto z
	}
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
E:
	ct = m.G1
	if ct == 0 {
		goto F
	}
a:
	cu = m.G1
	if cu == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	Q = au
	e = av
	g = aw
	h = ax
	R = ay
	goto i
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = P
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	m.StepsLeft = b
	return 0
j:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	l = aF
	goto k
l:
	aH = m.G0
	S = aH - 16
	m.G0 = S
	i = S
	n = 2
	goto m
n:
	switch g {
	case 0:
		j = n
		goto e
	case 1:
		goto H
	default:
	}
	goto o
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	j = aJ
	goto e
p:
	y = 0
	aL = m.G1
	if aL == 2 {
		goto I
	}
	d = g
	p = h
	U = y
	z = y
J:
	aU = m.G1
	if aU == 2 {
		goto K
	}
	A = y
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	q = U
N:
	a3 = m.G1
	V = 0
	if base.B2i32(a3 == V)|base.B2i32(A == V) != 0 {
		goto O
	}
	c = q
P:
	a6 = m.G1
	if a6 != 0 {
		goto Q
	}
	B = base.B2i32(d <= 0)
R:
	a7 = m.G1
	if a7 == 0 {
		goto S
	}
T:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(A == 1) != 0 {
		goto U
	}
V:
	ba = m.G1
	if ba == 0 {
		goto W
	}
c:
	bb = m.G1
	if bb == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bl = m.G1
	if bl == 1 {
		K = e
		L = g
		N = h
		O = n
		P = 0
		goto b
	}
	ab = C
	goto q
I:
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
	d = aQ
	p = aT
	U = aR
	z = aS
	goto J
f:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = aa
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	C = 0
	goto d
K:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	A = a0
	goto L
M:
	a2 = *(*int32)(unsafe.Add(a, _consts[23]))
	q = a2
	goto N
O:
	m.StepsLeft = b - 1
	a4 = Fn3063(m, q, d)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		Y = q
		Z = z
		aa = 0
		goto f
	}
	c = a4
	goto P
Q:
	B = z
	goto R
S:
	if B != 0 {
		goto c
	}
	if p == 0 {
		goto c
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, d, p, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	a9 = m.G1
	if a9 == W {
		Y = c
		Z = B
		aa = W
		goto f
	}
	goto V
W:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X&-4161537 | d<<15
	C = c
	goto d
X:
	C = c
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	bn = *(*int32)(unsafe.Add(a, uint32(e+8)))
	s = bn
	t = i + 12
	goto s
t:
	bp = m.G1
	if bp == 2 {
		goto Y
	}
	v = s
	D = 141
	E = 1
	F = t
Z:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto aa
	}
	ac = 0
ab:
	if base.B2i32(by == 0)|base.B2i32(ac == 0) != 0 {
		goto ac
	}
	ae = v
ad:
	bI = m.G1
	if bI == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = 1
	bS = m.G1
	if bS == ag {
		K = e
		L = s
		N = t
		O = j
		P = ag
		goto b
	}
	G = af
	goto u
Y:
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
	D = bv
	E = bw
	F = bx
	goto Z
af:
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
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = F
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	af = 0
	goto g
aa:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ac = bF
	goto ab
ac:
	ad = 1
	m.StepsLeft = b - 1
	bG = Fn8649(m, v, D, E, F, ad)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == ad {
		goto af
	}
	ae = bG
	goto ad
ae:
	af = ae
	goto g
v:
	H = G
	goto w
x:
	if H != 0 {
		goto a
	}
	ah = e + 4
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	x = ah
	I = bV - 6
	goto y
z:
	switch I {
	case 0:
	default:
		goto a
	case 4:
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto A
B:
	ai = 0
	bY = m.G1
	if bY == 2 {
		goto ag
	}
	aj = ai
ah:
	b5 = m.G1
	if b5 == 2 {
		goto ai
	}
	ak = ai
aj:
	cc = m.G1
	if cc == 0 {
		goto ak
	}
	J = aj
al:
	ce = m.G1
	an = 0
	if base.B2i32(ce == an)|base.B2i32(ak == an) != 0 {
		goto am
	}
an:
	cg = m.G1
	if cg == 0 {
		goto ao
	}
ap:
	cr = m.G1
	if cr == 1 {
		K = x
		L = I
		N = t
		O = j
		P = 2
		goto b
	}
	goto C
ag:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aj = b4
	goto ah
aq:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + ao
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = J
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + ao
	goto ap
ai:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ak = cb
	goto aj
ak:
	cd = m.G0
	al = cd - 16
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	J = am
	goto al
am:
	m.StepsLeft = b - 1
	Fn8856(m, J, 2)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(x))) = 6
	goto a
G:
	m.G0 = i + 16
	m.StepsLeft = b
	return 2
}
func Fn3796(m *base.Module, l0 int32) {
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if u != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
		V = *(*int32)(unsafe.Add(a, _consts[33]))
		if V == 0 {
			W = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
			X = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
			v = X
			k = W
		} else {
			v = u
			k = U
		}
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
		w = *(*int32)(unsafe.Add(a, _consts[35]))
		if w == 0 {
			x = 12
			Z = m.G0
			e = Z - 16
			m.G0 = e
			m.StepsLeft = b - 1
			Fn8091(m, e+x)
			a = m.M
			b = m.StepsLeft
			aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
			if uint32(d+x) < uint32(aa) {
				l = 1
			} else {
				l = -1
			}
			*(*int32)(unsafe.Add(a, _consts[35])) = l
			m.G0 = e + 16
			y = l
		} else {
			y = w
		}
		z = *(*int32)(unsafe.Add(a, _consts[36]))
		A = 0
		if y <= A {
			B = Y - z
		} else {
			B = A
		}
		c = v + B
		at = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
		au = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = au
		av = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
		*(*int64)(unsafe.Add(a, uint32(c))) = av
		ab = *(*int32)(unsafe.Add(a, uint32(c)))
		n = *(*int32)(unsafe.Add(a, _consts[35]))
		if n == 0 {
			C = 12
			ac = m.G0
			f = ac - 16
			m.G0 = f
			m.StepsLeft = b - 1
			Fn8091(m, f+C)
			a = m.M
			b = m.StepsLeft
			ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
			if uint32(d+C) < uint32(ad) {
				o = 1
			} else {
				o = -1
			}
			*(*int32)(unsafe.Add(a, _consts[35])) = o
			m.G0 = f + 16
			ae = *(*int32)(unsafe.Add(a, _consts[36]))
			af = *(*int32)(unsafe.Add(a, _consts[35]))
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
			Fn8091(m, h+H)
			a = m.M
			b = m.StepsLeft
			ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
			if uint32(d+H) < uint32(ah) {
				I = 1
			} else {
				I = -1
			}
			*(*int32)(unsafe.Add(a, _consts[35])) = I
			m.G0 = h + 16
			J = *(*int32)(unsafe.Add(a, _consts[35]))
			if J != 0 {
				t = J
			} else {
				K = 12
				ai = m.G0
				i = ai - 16
				m.G0 = i
				m.StepsLeft = b - 1
				Fn8091(m, i+K)
				a = m.M
				b = m.StepsLeft
				aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
				if uint32(d+K) < uint32(aj) {
					s = 1
				} else {
					s = -1
				}
				*(*int32)(unsafe.Add(a, _consts[35])) = s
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
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
		ap = *(*int32)(unsafe.Add(a, uint32(ao+O)))
		if ap == 0 {
		} else {
			aq = *(*int32)(unsafe.Add(a, _consts[35]))
			if aq != 0 {
			} else {
				R = 12
				ar = m.G0
				j = ar - 16
				m.G0 = j
				m.StepsLeft = b - 1
				Fn8091(m, j+R)
				a = m.M
				b = m.StepsLeft
				as = *(*int32)(unsafe.Add(a, uint32(j)+12))
				if uint32(d+R) < uint32(as) {
					S = 1
				} else {
					S = -1
				}
				*(*int32)(unsafe.Add(a, _consts[35])) = S
				m.G0 = j + 16
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = 0
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = 0
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn4011(m *base.Module, l0 int32, l1 int32) {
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
	O = 16948586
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
	ak = *(*int32)(unsafe.Add(a, _consts[33]))
	if ak != 0 {
		P = ak
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bf = *(*int32)(unsafe.Add(a, _consts[37]))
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
	D = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bH = Fn9045(m, F)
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
	V = Fn5667(m, bL)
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
	b2 = Fn4000(m, 0, H, I, u, i)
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
	X = *(*int32)(unsafe.Add(a, _consts[38]))
	if X&1 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	b5 = Fn7945(m, X)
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
	Fn7561(m, c, z)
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
	cv = Fn7565(m, c, 16898532, 14)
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
	cA = Fn7437(m, c, 16812428, K)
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
	cF = Fn7437(m, c, 16903283, g)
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
	cI = Fn7565(m, c, 17013873, aP)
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
	Fn4002(m, c, aa)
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
func Fn4178(m *base.Module, l0 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[0]))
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
	R = Fn8607(m, ap)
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
	Fn4013(m, 16882559, as)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	b3 = Fn4579(m, 24)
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
	b6 = Fn4463(m, j, 8199, 24)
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
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aB
	I = aB
	goto ac
ad:
	m.StepsLeft = b - 1
	cb = Fn4462(m, I, H, 7, 24)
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
	cf = Fn4537(m, 0, 4)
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
	Fn4734(m, o, 2318, f)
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
	cB = *(*int32)(unsafe.Add(a, _consts[39]))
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
	cE = Fn7939(m, 16832118, 4)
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
	*(*int32)(unsafe.Add(a, _consts[39])) = ae
	goto aB
z:
	aR = 0
	m.StepsLeft = b - 1
	cI = Fn8625(m, f, K, aR, aR)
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
func Fn4319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aM = Fn4302(m, k, c, y, y, f)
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
	Fn7561(m, f, 0)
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
	be = Fn6094(m, d, 5, 16860765, 3377)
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
	bi = Fn7633(m, B, t)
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
	bz = Fn7565(m, f, 16952996, aj)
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
	bW = Fn6094(m, e, 5, 16860765, 3377)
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
	b0 = Fn7633(m, I, N)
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
func Fn4462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
	ak = Fn4460(m, i, f, g, x, h, r)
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
	Fn4461(m, c)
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
func Fn4486(m *base.Module, l0 int32) {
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
	aj = *(*int32)(unsafe.Add(a, _consts[33]))
	if aj == l {
		goto p
	}
	K = l
q:
	aq = *(*int32)(unsafe.Add(a, _consts[42]))
	b = e
	q = K
	r = base.B2i32(aq&d == 0)
	goto i
p:
	ak = m.G0
	h = ak - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	if A != 0 {
		o = A
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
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
	E = *(*int32)(unsafe.Add(a, _consts[33]))
	if E != 0 {
		p = E
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn9101(m, t, u, O)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto o
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	ay = *(*int32)(unsafe.Add(a, _consts[33]))
	if ay == 0 {
		goto t
	}
u:
	m.G0 = b + 48
	goto n
t:
	j = *(*int32)(unsafe.Add(a, _consts[41]))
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
func Fn4741(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aB, aC, aD, aE, aF, n, aG, aH, aI, aJ, c, O, C, j, aK int32
	var aL, aM, aN, aO, aP, aQ, o, aR, p, aS, aT, P, q, r, aU, Q int32
	var s, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, g, t, u int32
	var R, S, T, a6, a7, a8, a9, ba, bb, bc, D, bd, be, v, U, V int32
	var bf, bg, bh, w, k, E, bi, W, X, bj, bk, e, bl, bm, Y, h int32
	var F, x, G, bn, Z, aa, ab, ac, bo, ad, ae, af, ag, ah, bp, ai int32
	var bq, br, aj, ak, al, am, an, bs, bt, bu, bv, bw, bx, i, by, bz int32
	var bA, ao, bB, d, bC, y, bD, bE, ap, z, A, bF, bG, aq, bH, ar int32
	var bI, bJ, as, at, au, av, aw, bK, ax, ay, az, aA, bL, bM, H, bN int32
	var bO, bP, I, J, K, L, N, bQ, bR, bS, bT, bU, bV, B, bW, bX int32
	var bY int32
	l = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	O = l
	C = l
	j = l
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	o = l
i:
	aR = m.G1
	if aR != 0 {
		goto j
	}
	p = base.B2i32(c < 0)
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	q = p
	r = C
m:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(o == Q) != 0 {
		goto n
	}
	d = q
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	y = r
q:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	z = y
	A = j
s:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	ar = c
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	at = ar
w:
	au = at
	av = z
	aw = A
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	ax = au
	ay = d
	az = av
	aA = aw
z:
	bL = m.G1
	if bL == 0 {
		goto A
	}
	H = ax
B:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
D:
	bP = m.G1
	if bP == 0 {
		goto E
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
	n = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aG
	O = aJ
	C = aH
	j = aI
	goto g
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = N
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(B))) = I
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = L
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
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
	o = aQ
	goto i
j:
	p = O
	goto k
l:
	if p != 0 {
		ax = c
		ay = p
		az = C
		aA = j
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	if 4 < uint32(c) {
		goto c
	}
	if uint32(c) <= 2 {
		goto c
	}
	P = c<<3 + 20
F:
	q = aT
	r = P
	goto m
c:
	P = 40
	goto F
n:
	s = 0
	aV = m.G1
	if aV == 2 {
		goto G
	}
	g = q
	t = 8
	u = r
	R = s
	S = s
	T = s
H:
	a6 = m.G1
	if a6 == 2 {
		goto I
	}
	D = s
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	w = R
	k = S
	E = T
L:
	bi = m.G1
	W = 0
	if base.B2i32(bi == W)|base.B2i32(D == W) != 0 {
		goto M
	}
	e = u
N:
	bl = m.G1
	bm = m.G1
	if bm != 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if e&3 != 0 {
		F = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h&31 != 26 {
		F = h
		goto b
	}
	if h&127002 == 53274 {
		F = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h & -131078
	aa = h
	ab = Y
	ac = k
P:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	ad = aa
	ae = ab
	af = ac
	ag = base.B2i32(bo&64 == 0)
Q:
	if ag != 0 {
		goto R
	}
	ah = 1
S:
	if ah != 0 {
		goto T
	}
U:
	br = m.G1
	if br == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = m.G1
	if bB == 1 {
		I = c
		J = q
		K = r
		L = j
		N = 0
		goto a
	}
	d = ao
	goto o
G:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = a0
	t = a5
	u = a1
	R = a2
	S = a3
	T = a4
	goto H
e:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = an
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = E
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	ao = 0
	goto d
I:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	D = bc
	goto J
K:
	be = m.G0
	v = be - 16
	m.G0 = v
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = U
	V = 12
	bf = *(*int32)(unsafe.Add(a, uint32(U+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+V)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+328)))
	w = v
	k = bh
	E = v + V
	goto L
M:
	X = 1
	m.StepsLeft = b - 1
	bj = Fn4460(m, k, g, t, X, u, E)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == X {
		aj = g
		ak = t
		al = u
		am = k
		an = 0
		goto e
	}
	e = bj
	goto N
O:
	ad = g
	ae = t
	af = k
	ag = g
	goto Q
b:
	x = int32(uint32(Y-12) >> 2)
	G = 127
	bn = base.B2i32(uint32(x) < uint32(G))
	if uint32(x) < uint32(G) {
		goto W
	}
	Z = G
X:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = Z<<19 | 1610612736
	aa = F
	ab = x
	ac = bn
	goto P
W:
	Z = x
	goto X
R:
	ah = bl
	goto S
T:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(D == 1) != 0 {
		goto Y
	}
Z:
	goto U
Y:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bq = m.G1
	if bq == ai {
		aj = ad
		ak = ae
		al = e
		am = af
		an = ai
		goto e
	}
	goto Z
V:
	m.G0 = w + 16
	ao = e
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	y = base.B2i32(uint32(c) < 5)
	goto q
r:
	if y != 0 {
		au = c
		av = y
		aw = j
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE&16777216 != 0 {
		goto aa
	}
	ap = 17968704
ab:
	z = d + 16
	A = ap
	goto s
aa:
	ap = 17968592
	goto ab
t:
	m.StepsLeft = b - 1
	bG = Fn7450(m, z, A, c)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bH = m.G1
	if bH == aq {
		I = c
		J = d
		K = z
		L = A
		N = aq
		goto a
	}
	ar = bG
	goto u
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	as = bJ | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	at = as
	goto w
y:
	m.StepsLeft = b
	return d
A:
	bM = *(*int32)(unsafe.Add(a, _consts[8]))
	H = bM
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16966559, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		I = H
		J = ay
		K = az
		L = aA
		N = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4773(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, I, J, K, L, N, u, O, P, Q, b, x, e, R, S, T int32
	var U, V, W, X, f, Y, g, Z, h, i, j, aa, y, ab, z, ac int32
	var ad, ae, A, d, af, ag, k, B, ah, C, ai, aj, ak, D, v, al int32
	var E, am, F, G, an, ao, ap, l, n, aq, H, ar, as, at, o, p int32
	var au, av, aw, q, r, s, ax, ay, az, aA, aB, aC, w, aD, aE, aF int32
	t = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	b = l0
	x = t
	e = t
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	f = t
g:
	Y = m.G1
	if Y != 0 {
		goto h
	}
	g = base.B2i32(b == 0)
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	i = g
	j = e
k:
	aa = m.G1
	if j != 0 {
		goto l
	}
	y = 1
m:
	if y != 0 {
		goto n
	}
	d = i
o:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto p
	}
	k = base.B2i32(uint32(d) < 33554432)
q:
	if k != 0 {
		goto r
	}
	B = 1
s:
	if B != 0 {
		goto t
	}
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	l = d
	n = k
w:
	aq = m.G1
	if n != 0 {
		goto x
	}
	H = 1
y:
	if H != 0 {
		goto z
	}
A:
	at = m.G1
	if at == 0 {
		goto B
	}
	o = l
	p = n
b:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	aw = m.G1
	if aw == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b = O
	x = P
	e = Q
	goto e
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = s
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 12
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
	f = X
	goto g
h:
	g = x
	goto i
j:
	if g != 0 {
		o = g
		p = e
		goto b
	}
	if b&3 != 0 {
		o = g
		p = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&2048 != 0 {
		o = h
		p = e
		goto b
	}
	i = h
	j = base.B2i32(h&16415 != 16389)
	goto k
l:
	y = aa
	goto m
n:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(f == z) != 0 {
		goto F
	}
G:
	ad = m.G1
	if ad != 0 {
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ae
I:
	d = A
	goto o
F:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = i
		r = j
		s = 0
		goto a
	}
	goto G
H:
	A = i
	goto I
p:
	k = j
	goto q
r:
	B = af
	goto s
t:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
K:
	aj = m.G1
	if aj == 0 {
		goto L
	}
	goto u
J:
	m.StepsLeft = c - 1
	Fn4734(m, b, 2624, 0)
	a = m.M
	c = m.StepsLeft
	C = 1
	ai = m.G1
	if ai == C {
		q = d
		r = k
		s = C
		goto a
	}
	goto K
L:
	m.StepsLeft = c
	return b
v:
	if d&32768 == 0 {
		goto M
	}
	D = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+28))) = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if uint32(v) < 5 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+36)))
	E = int32(int64(al) + int64(int32(12)<<(uint(v)%32)))
	if E == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[43])))
	F = am << 2
	if F == 0 {
		goto c
	}
	base.MemoryFill(m, E, int32(0), F)
c:
	G = b + 19
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ao = an + 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	l = D
	n = base.B2i32(ap&-33521664 != 32768)
	goto w
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = d & 16809983
	m.StepsLeft = c
	return b
x:
	H = aq
	goto y
z:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
O:
	goto A
N:
	m.StepsLeft = c - 1
	Fn7491(m, l)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		q = l
		r = n
		s = 2
		goto a
	}
	goto O
B:
	m.StepsLeft = c
	return b
C:
	m.StepsLeft = c - 1
	Fn4103(m, b)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == 1 {
		q = o
		r = p
		s = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = Z
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aK = Fn8587(m, aJ)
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
	a6 = Fn6057(m, f)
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
	a9 = Fn4463(m, P, y, x)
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
	Fn4467(m, e, d)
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
	bh = Fn4746(m, e, f)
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
	Fn8509(m, z, f)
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
	by = Fn6060(m, R, E)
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
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	F = bB
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16857400, 0)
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
	Fn8601(m, r, ao, ao)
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
func Fn4983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aB, aC, aD, aE, aF, s, aG, aH, aI, aJ, ae, d, k, l, aK int32
	var aL, aM, aN, aO, aP, aQ, n, aR, f, aS, aT, af, ag, Q, g, h int32
	var aU, t, R, S, aV, ah, aW, aX, ai, aY, aj, aZ, T, a0, u, v int32
	var a1, w, a2, a3, a4, a5, a6, x, a7, a8, a9, ba, c, ak, i, al int32
	var bb, bc, bd, be, bf, bg, bh, U, bi, j, e, bj, bk, am, an, V int32
	var o, p, bl, y, W, X, bm, ao, bn, bo, ap, bp, aq, Y, bq, ar int32
	var as, Z, z, aa, ab, br, q, A, B, C, bs, at, bt, bu, au, av int32
	var aw, ax, ay, bv, bw, bx, by, bz, bA, D, bB, bC, bD, az, aA, bE int32
	var ac, bF, bG, E, bH, bI, bJ, ad, bK, F, r, G, H, bL, bM, bN int32
	var I, J, K, L, N, bO, bP, bQ, bR, bS, bT, O, bU, bV, bW int32
	P = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	ae = l0
	d = l1
	k = P
	l = P
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	n = P
j:
	aR = m.G1
	if aR != 0 {
		goto k
	}
	f = base.B2i32(d == 0)
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	Q = f
	g = k
	h = l
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	S = Q
p:
	aV = m.G1
	ah = 0
	if base.B2i32(aV == ah)|base.B2i32(n == ah) != 0 {
		goto q
	}
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	ai = S
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	u = ai
	v = d
v:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	ac = u
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	E = ac
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
	ad = E
B:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	F = ad
	r = v
	G = g
	H = h
b:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
E:
	bN = m.G1
	if bN == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ae = aG
	d = aJ
	k = aH
	l = aI
	goto h
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = N
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(O))) = I
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	m.StepsLeft = b
	return 0
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	n = aQ
	goto j
k:
	f = ae
	goto l
m:
	if f != 0 {
		F = f
		r = d
		G = k
		H = l
		goto b
	}
	if d&3 != 0 {
		F = f
		r = d
		G = k
		H = l
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT&31 != 12 {
		F = f
		r = d
		G = k
		H = l
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ag = af & -2
	Q = ag
	g = af
	h = ag
	goto n
o:
	t = Q
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17968780 {
		ai = t
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if R != 0 {
		t = R
		goto G
	}
	S = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17968780)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		I = S
		J = d
		K = g
		L = h
		N = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aj = d + 20
	if g&1 == 0 {
		goto H
	}
	T = aj
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	u = a0
	v = T
	goto v
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	T = aZ
	goto I
w:
	w = 0
	a2 = m.G1
	if a2 == 2 {
		goto J
	}
	c = u
	ak = w
	i = w
	al = w
K:
	bb = m.G1
	if bb == 2 {
		goto L
	}
	U = w
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	j = ak
	e = al
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	V = j
	o = i
	p = e
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	X = V
S:
	bm = m.G1
	ao = 0
	if base.B2i32(bm == ao)|base.B2i32(U == ao) != 0 {
		goto T
	}
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	ap = X
W:
	bp = m.G1
	if bp == 0 {
		goto X
	}
	ar = c
	as = ap
Y:
	Z = ar
	z = as
	aa = o
	ab = p
d:
	br = m.G1
	if br == 0 {
		goto Z
	}
	q = Z
	A = z
	B = aa
	C = ab
c:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(U == 1) != 0 {
		goto aa
	}
ab:
	bu = m.G1
	if bu == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = 1
	bE = m.G1
	if bE == aA {
		I = u
		J = v
		K = g
		L = h
		N = aA
		goto a
	}
	ac = az
	goto x
J:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = a7
	ak = a8
	i = ba
	al = a9
	goto K
f:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ay
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(D))) = au
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aw
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	az = 0
	goto e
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
	j = 0
	e = base.B2i32(c == 2)
	goto O
P:
	if e != 0 {
		Z = c
		z = j
		aa = i
		ab = e
		goto d
	}
	if c == 0 {
		q = c
		A = j
		B = i
		C = e
		goto c
	}
	if c&3 != 0 {
		q = c
		A = j
		B = i
		C = e
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&31 != 12 {
		q = c
		A = j
		B = i
		C = e
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = am & -2
	V = an
	o = am
	p = an
	goto Q
R:
	y = V
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18080988 {
		ap = y
		goto W
	}
	W = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if W != 0 {
		y = W
		goto ad
	}
	X = W
	goto S
T:
	m.StepsLeft = b - 1
	Fn4019(m, p, 18080988)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		au = c
		av = X
		aw = o
		ax = p
		ay = 0
		goto f
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aq = c + 20
	Y = o & 1
	if Y != 0 {
		Z = Y
		z = aq
		aa = o
		ab = p
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = Y
	as = bq
	goto Y
Z:
	az = z
	goto e
aa:
	m.StepsLeft = b - 1
	Fn4020(m, q, 16916253)
	a = m.M
	b = m.StepsLeft
	at = 1
	bt = m.G1
	if bt == at {
		au = q
		av = A
		aw = B
		ax = C
		ay = at
		goto f
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bG = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	E = bG
	goto z
A:
	m.StepsLeft = b - 1
	bI = Fn7246(m, E)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		I = E
		J = v
		K = g
		L = h
		N = 2
		goto a
	}
	ad = bI
	goto B
C:
	m.StepsLeft = b
	return ad
D:
	m.StepsLeft = b - 1
	Fn4020(m, r, 16885251)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		I = F
		J = r
		K = G
		L = H
		N = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5048(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, J, K, L, N, O, P, Q, c, R, S, T, U, V, W, X int32
	var d, Y, k, Z, aa, v, w, x, l, ab, y, ac, ad, h, ae, i int32
	var af, ag, z, ah, n, ai, e, aj, ak, al, A, am, an, j, ao, ap int32
	var aq, o, ar, p, as, at, au, av, aw, B, ax, ay, C, D, az, aA int32
	var aB, aC, aD, aE, aF, E, aG, aH, q, F, r, s, aI, G, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, H, aR, aS, aT, aU, aV, aW, t, aX, aY int32
	var aZ, f, g, a0, a1, a2, a3, a4, I, a5, a6, a7, a8, a9 int32
	u = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	c = l0
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	d = u
g:
	Y = m.G1
	if Y != 0 {
		goto h
	}
	k = base.B2i32(c == 0)
i:
	Z = m.G1
	aa = m.G1
	if aa != 0 {
		goto j
	}
	if k != 0 {
		e = c
		goto b
	}
	if c&3 != 0 {
		e = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v&2048 != 0 {
		e = c
		goto b
	}
	w = base.B2i32(v&16415 != 16389)
k:
	if w != 0 {
		goto l
	}
	x = 1
m:
	l = 0
	ab = m.G1
	if base.B2i32(ab == l)|base.B2i32(d == l) != 0 {
		goto n
	}
	y = l
o:
	if y != 0 {
		goto p
	}
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	i = c
s:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	n = i
u:
	ai = m.G1
	if ai == 0 {
		goto v
	}
	e = n
b:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	al = m.G1
	if al == 0 {
		goto y
	}
	A = e
z:
	am = m.G1
	if am == 0 {
		goto A
	}
	j = A
B:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	aq = m.G1
	if aq == 0 {
		goto E
	}
	o = j
F:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	t = o
J:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(d == 5) != 0 {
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
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	c = Q
	goto e
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = g
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + I
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = f
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + I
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
	d = X
	goto g
h:
	k = u
	goto i
j:
	w = k
	goto k
l:
	x = Z
	goto m
n:
	y = x
	goto o
p:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		f = c
		g = 0
		goto a
	}
	goto q
r:
	h = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if h == 0 {
		A = h
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ae < 0 {
		o = h
		goto F
	}
	i = h
	goto s
t:
	m.StepsLeft = b - 1
	ag = Fn5049(m, i)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		f = i
		g = z
		goto a
	}
	n = ag
	goto u
v:
	m.StepsLeft = b
	return n
w:
	m.StepsLeft = b - 1
	Fn4103(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		f = e
		g = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	j = an
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, j, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		f = j
		g = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	p = 0
	as = m.G1
	if as == 2 {
		goto N
	}
	C = p
	D = p
O:
	az = m.G1
	if az == 2 {
		goto P
	}
	E = p
Q:
	aG = m.G1
	if aG == 0 {
		goto R
	}
	r = C
	s = D
S:
	aI = m.G1
	G = 0
	if base.B2i32(aI == G)|base.B2i32(E == G) != 0 {
		goto T
	}
U:
	aK = m.G1
	if aK == 0 {
		goto V
	}
c:
	aU = m.G1
	if aU == 1 {
		f = o
		g = 4
		goto a
	}
	goto H
N:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = ay
	D = ax
	goto O
W:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = r
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	goto c
P:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	E = aF
	goto Q
R:
	aH = m.G0
	q = aH - 16
	m.G0 = q
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	r = F
	s = q
	goto S
T:
	m.StepsLeft = b - 1
	Fn8087(m, r)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto W
	}
	goto U
V:
	m.G0 = s + 16
	goto c
I:
	aW = *(*int32)(unsafe.Add(a, _consts[9]))
	t = aW
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, t, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		f = t
		g = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5082(m *base.Module, l0 int32) int32 {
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
	K = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = K
	D = K
	h = p
	goto k
l:
	m.StepsLeft = c - 1
	ar = Fn6647(m)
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
	aw = *(*int32)(unsafe.Add(a, _consts[45]))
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
	aQ = Fn8618(m, i, F, T)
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
	a8 = Fn5081(m, W, v, b)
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
	bd = Fn5080(m, f, 2, I)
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
func Fn5083(m *base.Module, l0 int32, l1 int32) {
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
	az = Fn6648(m)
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
	U = *(*int32)(unsafe.Add(a, _consts[46]))
	j = base.B2i32(l == U)
	k = U
	goto n
o:
	if j == 0 {
		goto A
	}
B:
	aF = *(*int32)(unsafe.Add(a, _consts[49]))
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
	aH = Fn9814(m, e, E, c, n)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[47]))
	a3 = *(*int32)(unsafe.Add(a, _consts[48]))
	H = a3
	I = a2
	goto H
I:
	m.StepsLeft = b - 1
	a5 = Fn7527(m, H, r, G, I)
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
	bj = *(*int32)(unsafe.Add(a, _consts[45]))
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
	bC = Fn8649(m, N, O, P, Q, ad)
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
func Fn5214(m *base.Module, l0 int32) int32 {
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
	aH = Fn5093(m, c)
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
	aO = Fn5093(m, c)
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
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Z
	aV = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aa = Fn8605(m, aV)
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
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ad
	aZ = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	m.StepsLeft = b - 1
	a0 = Fn8587(m, aZ)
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
	J = *(*int32)(unsafe.Add(a, _consts[0]))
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
	br = Fn8768(m, N, D, E, F, G, o, K)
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
	bG = Fn5033(m, p)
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
func Fn5222(m *base.Module, l0 int32) int32 {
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
	az = Fn5093(m, g)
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
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = R
	aG = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	S = Fn8605(m, aG)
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
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = V
	aK = *(*int32)(unsafe.Add(a, uint32(V+8)))
	m.StepsLeft = b - 1
	aL = Fn8587(m, aK)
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bc = Fn8768(m, F, w, x, y, z, n, D)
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
		bt = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn3993(m, I, 16848498, 0)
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
func Fn5272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	i = a3
	j = ab ^ f - ab
	goto J
K:
	x = 1
	m.StepsLeft = b - 1
	a5 = Fn3252(m, i, x, x)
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
	bm = *(*int32)(unsafe.Add(a, _consts[50]))
	l = bm
	n = bl
	goto r
s:
	bo = m.G1
	if bo == 2 {
		goto S
	}
	o = 16858423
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
	bE = Fn4099(m, o, C, D)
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
	Fn4122(m, F)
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
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	H = bV
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16860381, 0)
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
func Fn5352(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, R, S, T, U, V, f, W, X, Y, Z, aa, c, F, G, g int32
	var h, ab, ac, ad, ae, af, ag, ah, n, ai, aj, H, d, i, ak, al int32
	var I, J, w, o, j, am, p, x, y, an, K, ao, ap, L, aq, N int32
	var ar, O, q, r, s, as, at, P, au, z, av, Q, k, t, u, v int32
	var aw, ax, ay, A, B, C, D, E, az, aA, aB, aC, aD, aE, l, aF int32
	var aG, aH int32
	e = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	F = e
	G = e
	g = e
	h = e
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	n = e
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	d = F
	i = G
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	w = d
	o = g
	j = h
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	y = w
l:
	an = m.G1
	K = 0
	if base.B2i32(an == K)|base.B2i32(n == K) != 0 {
		goto m
	}
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	L = y
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	q = c
	r = L
	s = o
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	z = q
t:
	av = m.G1
	if av == 0 {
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
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = W
	F = aa
	G = X
	g = Y
	h = Z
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
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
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
	H = aj - 16
	m.G0 = H
	d = base.B2i32(c == 0)
	i = H
	goto h
i:
	if d != 0 {
		k = c
		t = d
		u = g
		v = h
		goto a
	}
	if c&3 != 0 {
		k = c
		t = d
		u = g
		v = h
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&31 != 12 {
		k = c
		t = d
		u = g
		v = h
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
	if p == 17969552 {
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
	Fn4019(m, o, 17969552)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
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
	if j&1 != 0 {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ar
A:
	q = O
	r = i + 12
	s = i + 8
	goto r
z:
	O = N
	goto A
s:
	m.StepsLeft = b - 1
	at = Fn5324(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	P = 1
	au = m.G1
	if au == P {
		A = q
		B = r
		C = s
		D = j
		E = P
		goto b
	}
	z = at
	goto t
u:
	m.G0 = i + 16
	if z != 0 {
		goto B
	}
	Q = 0
C:
	m.StepsLeft = b
	return Q
B:
	Q = 6
	goto C
v:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16829911)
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
func Fn5412(m *base.Module, l0 int32, l1 int32) int32 {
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
	if ab == 17969552 {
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
	Fn4019(m, i, 17969552)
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
	if H == 17969552 {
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
	Fn4019(m, G, 17969552)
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
	ce = *(*int32)(unsafe.Add(a, _consts[51]))
	J = ce
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16986430, 0)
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
	Fn4020(m, q, 16829911)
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
	Fn9667(m, cP, cQ)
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
	Fn9849(m, a4)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = cO
	goto aN
aE:
	m.StepsLeft = b - 1
	cS = Fn7626(m, R)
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
	cW = *(*int32)(unsafe.Add(a, _consts[52]))
	aw = cW
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16986648, 0)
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
	dc = *(*int32)(unsafe.Add(a, _consts[41]))
	if dc != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn9849(m, u)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = ax + 16
	goto aP
aQ:
	bi = *(*int32)(unsafe.Add(a, _consts[33]))
	if bi == 0 {
		goto aR
	}
	v = bi
aS:
	if v == 0 {
		S = v
		goto c
	}
	de = *(*int32)(unsafe.Add(a, _consts[53]))
	if de != 0 {
		S = v
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(v+328)))
	m.StepsLeft = b - 1
	Fn4538(m, df, u)
	a = m.M
	b = m.StepsLeft
	goto g
c:
	m.StepsLeft = b - 1
	dg = Fn4448(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dg, u)
	a = m.M
	b = m.StepsLeft
	goto g
aR:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4020(m, w, 16829911)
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
func Fn5430(m *base.Module, l0 int32) int32 {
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
	ce = Fn6781(m, C+aO, aO)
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
	aN = Fn6781(m, aL, aM<<2)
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
	cA = Fn4729(m, F)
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
	cF = Fn5901(m, j)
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
	cK = Fn4729(m, G)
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
	cP = Fn5901(m, k)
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
	cS = Fn6781(m, i+a0, a0)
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
	dp = Fn4729(m, P)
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
	du = Fn5901(m, o)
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
	dz = Fn4729(m, Q)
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
	dE = Fn5901(m, p)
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
	dH = Fn6781(m, n+bc, bc)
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
	ee = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn3993(m, aa, 16832559, bi)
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
	el = Fn6781(m, au, ek)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	em = Fn7486(m, ej, el)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn7487(m, em)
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
	ez = Fn5901(m, r)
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
	e2 = Fn3568(m, e)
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
	e5 = Fn3575(m, aF)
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
	fa = Fn7529(m, ag)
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
func Fn5502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = al
	be = *(*int32)(unsafe.Add(a, uint32(al+76)))
	m.G0 = L + K
	o = ak
	N = be
	goto q
r:
	m.StepsLeft = b - 1
	bg = Fn6974(m, w, j, x, y)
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
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bC = Fn8485(m, A, P, 2)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[54]))
	C = b8
	goto X
Y:
	m.StepsLeft = b - 1
	ca = Fn6075(m, h, C)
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
	cd = *(*int32)(unsafe.Add(a, _consts[2]))
	D = cd
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16986983, 0)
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
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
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
	X = 16997743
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
	cS = Fn5667(m, q)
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
	cU = Fn3992(m, ac, ad, E, -1, aM, X, r)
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
	Fn4467(m, q, f)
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
	Fn4161(m, f)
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
	Fn6630(m, ah)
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
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ay, az, aA, aB, aC, d, aD, aE, aF, aG, aH, aI, c, r, X int32
	var Y, F, G, aJ, aK, aL, aM, aN, aO, aP, i, aQ, aR, Z, j, k int32
	var aS, aa, l, aT, aU, aV, aW, aX, H, aY, aZ, a0, ab, ac, ad, a1 int32
	var a2, a3, a4, a5, a6, a7, s, a8, a9, I, t, ba, bb, ae, af, u int32
	var J, K, L, bc, v, ag, bd, N, be, ah, bf, O, w, bg, ai, aj int32
	var bh, bi, P, ak, bj, al, x, e, bk, bl, bm, bn, n, am, an, bo int32
	var bp, ao, bq, ap, Q, br, aq, bs, bt, bu, R, S, T, bv, bw, bx int32
	var by, bz, bA, U, bB, bC, bD, ar, bE, f, bF, o, bG, as, bH, at int32
	var bI, y, p, bJ, bK, au, bL, g, bM, bN, bO, bP, av, V, z, bQ int32
	var W, aw, bR, ax, bS, bT, A, B, C, D, E, bU, bV, bW, bX, bY int32
	var bZ, h, b0, b1, b2 int32
	q = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	c = l0
	r = l1
	X = l2
	Y = q
	F = q
	G = q
f:
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	i = q
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
	j = X
	k = Y
j:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(i == aa) != 0 {
		goto k
	}
	f = F
l:
	bF = m.G1
	if bF != 0 {
		goto m
	}
	o = base.B2i32(f == 2)
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	y = c
	p = j
p:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	g = y
r:
	bM = m.G1
	if bM|g == 0 {
		goto s
	}
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	av = p
u:
	V = g
	z = av
c:
	bQ = m.G1
	if bQ == 0 {
		goto v
	}
	W = V
	aw = z
w:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aD
	r = aI
	X = aE
	Y = aF
	F = aG
	G = aH
	goto f
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = E
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	m.StepsLeft = b
	return 0
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	i = aP
	goto h
i:
	aR = m.G0
	Z = aR - 16
	m.G0 = Z
	j = 2
	k = Z
	goto j
k:
	l = 0
	aT = m.G1
	if aT == 2 {
		goto A
	}
	ab = l
	ac = l
	ad = l
B:
	a1 = m.G1
	if a1 == 2 {
		goto C
	}
	s = l
D:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	u = ab
	J = ac
	K = ad
	L = l
F:
	bc = m.G1
	if bc == 0 {
		goto G
	}
	O = u
	w = J
H:
	bg = m.G1
	ai = 0
	if base.B2i32(bg == ai)|base.B2i32(s == ai) != 0 {
		goto I
	}
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	P = O
	ak = w
L:
	bj = m.G1
	if bj == 0 {
		goto M
	}
	x = P
	e = ak
N:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto O
	}
	if x != 0 {
		aq = x
		goto P
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	n = bm
	am = base.B2i32(bn&32 == 0)
Q:
	if am != 0 {
		goto R
	}
	an = 1
S:
	if an != 0 {
		goto T
	}
	Q = n
U:
	br = m.G1
	if br == 0 {
		goto V
	}
	aq = Q
P:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(s == 2) != 0 {
		goto W
	}
X:
	bu = m.G1
	if bu == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		A = c
		B = j
		C = F
		D = G
		E = 0
		goto a
	}
	f = ar
	goto l
A:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ab = a0
	ac = aY
	ad = aZ
	goto B
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = T
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(U))) = S
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = K
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	ar = 0
	goto d
C:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	s = a7
	goto D
E:
	a9 = m.G0
	I = a9 - 16
	m.G0 = I
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = t
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ae = ba + bb<<2
	af = *(*int32)(unsafe.Add(a, uint32(t+8)))
	u = base.B2i32(uint32(ae) <= uint32(af))
	J = af
	K = I
	L = ae
	goto F
G:
	if u == 0 {
		goto Z
	}
	ah = u
aa:
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	O = ah
	w = bf
	goto H
Z:
	v = J
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bd&128 == 0 {
		P = ag
		ak = v
		goto L
	}
	N = v + 28
	be = base.B2i32(uint32(N) < uint32(L))
	if uint32(N) < uint32(L) {
		v = N
		goto ab
	}
	ah = be
	goto aa
I:
	aj = 0
	m.StepsLeft = b - 1
	Fn3993(m, w, 16903816, aj)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		R = O
		S = w
		T = aj
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	al = Fn8607(m, P)
	a = m.M
	b = m.StepsLeft
	x = base.B2i32(al == 0)
	e = al
	goto N
O:
	n = x
	am = e
	goto Q
R:
	an = bk
	goto S
T:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(s == 1) != 0 {
		goto ac
	}
	ap = n
ad:
	Q = ap
	goto U
ac:
	m.StepsLeft = b - 1
	bp = Fn3467(m, n)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bq = m.G1
	if bq == ao {
		R = n
		S = e
		T = ao
		goto b
	}
	ap = bp
	goto ad
V:
	m.G0 = K + 16
	ar = Q
	goto d
W:
	m.StepsLeft = b - 1
	Fn4013(m, 16882559, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		R = aq
		S = e
		T = 2
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	o = G
	goto n
o:
	if o != 0 {
		V = c
		z = j
		goto c
	}
	if uint32(c-3) <= 4294967293 {
		W = c
		aw = j
		goto w
	}
	as = 1
	if c != as {
		goto ae
	}
	at = as
af:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bI
	y = k + 12
	p = at
	goto p
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(r+4)))
	at = base.B2i32(bH&-3 != 0)
	goto af
q:
	m.StepsLeft = b - 1
	bK = Fn7957(m, y)
	a = m.M
	b = m.StepsLeft
	au = 1
	bL = m.G1
	if bL == au {
		A = y
		B = p
		C = f
		D = o
		E = au
		goto a
	}
	g = bK
	goto r
s:
	V = g
	z = 2
	goto c
t:
	m.StepsLeft = b - 1
	bO = Fn8534(m, f, g, p)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		A = g
		B = p
		C = f
		D = o
		E = 2
		goto a
	}
	av = bO
	goto u
v:
	m.G0 = k + 16
	m.StepsLeft = b
	return z
x:
	ax = 1
	m.StepsLeft = b - 1
	Fn8601(m, W, ax, 2)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == ax {
		A = W
		B = aw
		C = f
		D = o
		E = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5811(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, bp, bq, br, bs, bt, as, bu, bv, c, at, bw, bx, by, bz, bA int32
	var bB, bC, h, bD, bE, bF, t, bG, au, bH, bI, bJ, u, bK, av, bL int32
	var bM, v, bN, B, bO, bP, bQ, bR, bS, C, bT, bU, bV, l, aw, ax int32
	var bW, bX, bY, bZ, b0, b1, b2, ay, b3, b4, az, D, d, b5, b6, E int32
	var aA, F, aB, aC, b7, n, aD, b8, G, H, b9, ca, I, aE, aF, cb int32
	var aG, aH, cc, J, cd, aI, ce, cf, cg, ch, ci, cj, ck, cl, cm, K int32
	var cn, co, cp, cq, cr, cs, w, ct, x, cu, L, cv, cw, cx, cy, cz int32
	var N, cA, cB, cC, o, aJ, aK, cD, cE, cF, cG, cH, cI, cJ, aL, cK int32
	var cL, aM, O, e, cM, cN, P, aN, Q, aO, aP, cO, p, aQ, cP, R int32
	var S, cQ, cR, T, aR, aS, cS, aT, aU, cT, U, cU, aV, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, V, c4, c5, c6, c7, aW, c8, c9, y, da int32
	var z, db, W, dc, dd, de, df, dg, X, dh, di, dj, q, aX, aY, dk int32
	var dl, dm, dn, do, dp, dq, aZ, dr, ds, a0, Y, f, dt, du, Z, a1 int32
	var aa, a2, a3, dv, r, a4, dw, ab, ac, dx, dy, ad, a5, a6, dz, a7 int32
	var a8, dA, ae, dB, a9, dC, dD, dE, dF, dG, dH, dI, dJ, dK, af, dL int32
	var dM, dN, dO, ba, dP, dQ, ag, dR, ah, dS, dT, dU, dV, dW, ai, dX int32
	var dY, dZ, A, bb, bc, d0, d1, d2, d3, d4, d5, d6, bd, d7, d8, be int32
	var aj, g, d9, ak, bf, al, bg, bh, ea, s, bi, eb, am, an, ec, ed int32
	var ao, bj, bk, ee, bl, bm, ef, ap, eg, bn, eh, ei, ej, ek, el, em int32
	var en, eo, ep, aq, eq, er, es, et, i, j, k, eu, ev, ew, ex, ey int32
	var ez, bo, eA, eB, eC int32
	_, _, _, _ = ce, cV, dC, eh
	ar = 0
	bp = m.G1
	if bp == 2 {
		goto o
	}
	c = l0
	at = ar
p:
	bw = m.G1
	if bw == 2 {
		goto q
	}
	h = ar
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	t = at
t:
	bG = m.G1
	au = 0
	if base.B2i32(bG == au)|base.B2i32(h == au) != 0 {
		goto u
	}
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	u = t
x:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	bM = m.G1
	if bM != 0 {
		goto A
	}
	v = c + 24
B:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	cr = m.G1
	if cr == 0 {
		goto E
	}
	w = v
F:
	ct = m.G1
	if ct == 0 {
		goto G
	}
	x = w
H:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	aW = x
K:
	c8 = m.G1
	if c8 == 0 {
		goto L
	}
	y = aW
M:
	da = m.G1
	if da == 0 {
		goto N
	}
	z = y
O:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
Q:
	ba = z
R:
	dP = m.G1
	if dP == 0 {
		goto S
	}
	ag = c
T:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
b:
	m.StepsLeft = b
	return
o:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(as)))
	bv = *(*int32)(unsafe.Add(a, uint32(as)+4))
	c = bu
	at = bv
	goto p
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = k
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = i
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = j
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	m.StepsLeft = b
	return
q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	h = bC
	goto r
s:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+124))))
	if bE != 1 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	t = bF
	goto t
u:
	m.StepsLeft = b - 1
	Fn4514(m, t)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		i = c
		j = t
		k = 0
		goto a
	}
	goto v
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(c+96)))
	u = bJ
	goto x
y:
	m.StepsLeft = b - 1
	Fn4514(m, u)
	a = m.M
	b = m.StepsLeft
	av = 1
	bL = m.G1
	if bL == av {
		i = c
		j = u
		k = av
		goto a
	}
	goto z
A:
	v = u
	goto B
C:
	B = 0
	bO = m.G1
	if bO == 2 {
		goto V
	}
	l = v
	aw = B
	ax = B
W:
	bW = m.G1
	if bW == 2 {
		goto X
	}
	ay = B
Y:
	b3 = m.G1
	if b3 == 0 {
		goto Z
	}
	D = aw
	d = ax
aa:
	b5 = m.G1
	if b5 == 0 {
		goto ab
	}
	J = D
ac:
	cd = m.G1
	aI = 0
	if base.B2i32(cd == aI)|base.B2i32(ay == aI) != 0 {
		goto ad
	}
c:
	cg = m.G1
	if cg == 0 {
		goto ae
	}
f:
	cq = m.G1
	if cq == 1 {
		i = c
		j = v
		k = 2
		goto a
	}
	goto D
V:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = bT
	aw = bV
	ax = bU
	goto W
af:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	goto f
X:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ay = b2
	goto Y
Z:
	b4 = m.G0
	az = b4 - 16
	m.G0 = az
	D = base.B2i32(l == 0)
	d = az
	goto aa
ab:
	if D != 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if b6 == 0 {
		goto c
	}
	E = 0
	aA = *(*int32)(unsafe.Add(a, _consts[33]))
	if aA == E {
		goto ag
	}
	n = aA
ah:
	aD = n + 156
	if n != 0 {
		goto ai
	}
aj:
	G = n
	H = aD
g:
	m.StepsLeft = b - 1
	b9 = Fn4448(m, G)
	a = m.M
	b = m.StepsLeft
	I = H
	aE = b9
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if aF != 0 {
		goto al
	}
	aG = 0
am:
	aH = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(aH)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aH)
	cc = aG & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cc)
	J = d + 4
	goto ac
an:
	ca = *(*int32)(unsafe.Add(a, uint32(n+328)))
	I = aD
	aE = ca
	goto ak
ag:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	aB = 156
	if F == 0 {
		G = E
		H = aB
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if aC == 0 {
		G = E
		H = aB
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	n = b7
	goto ah
ai:
	b8 = *(*int32)(unsafe.Add(a, _consts[53]))
	if b8 == 0 {
		goto an
	}
	goto aj
al:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aF+8))))
	aG = cb
	goto am
ad:
	m.StepsLeft = b - 1
	ce = Fn7480(m, l, 2536, J)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto af
	}
	goto c
ae:
	m.G0 = d + 16
	goto f
E:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c+125))))
	w = base.B2i32(cs != 1)
	goto F
G:
	if w != 0 {
		aW = w
		goto K
	}
	x = c + 48
	goto H
I:
	L = 0
	cv = m.G1
	if cv == 2 {
		goto ao
	}
	o = x
	aJ = L
	aK = L
ap:
	cD = m.G1
	if cD == 2 {
		goto aq
	}
	aL = L
ar:
	cK = m.G1
	if cK == 0 {
		goto as
	}
	O = aJ
	e = aK
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
	U = O
av:
	cU = m.G1
	aV = 0
	if base.B2i32(cU == aV)|base.B2i32(aL == aV) != 0 {
		goto aw
	}
d:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
h:
	c7 = m.G1
	if c7 == 1 {
		i = c
		j = x
		k = 3
		goto a
	}
	goto J
ao:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(N)))
	cB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(N)+8))
	o = cA
	aJ = cC
	aK = cB
	goto ap
ay:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(V))) = o
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	goto h
aq:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aL = cJ
	goto ar
as:
	cL = m.G0
	aM = cL - 16
	m.G0 = aM
	O = base.B2i32(o == 0)
	e = aM
	goto at
au:
	if O != 0 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cN == 0 {
		goto d
	}
	P = 0
	aN = *(*int32)(unsafe.Add(a, _consts[33]))
	if aN == P {
		goto az
	}
	p = aN
aA:
	aQ = p + 156
	if p != 0 {
		goto aB
	}
aC:
	R = p
	S = aQ
i:
	m.StepsLeft = b - 1
	cQ = Fn4448(m, R)
	a = m.M
	b = m.StepsLeft
	T = S
	aR = cQ
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if aS != 0 {
		goto aE
	}
	aT = 0
aF:
	aU = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+13)) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aU)
	cT = aT & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(cT)
	U = e + 4
	goto av
aG:
	cR = *(*int32)(unsafe.Add(a, uint32(p+328)))
	T = aQ
	aR = cR
	goto aD
az:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	aO = 156
	if Q == 0 {
		R = P
		S = aO
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	if aP == 0 {
		R = P
		S = aO
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	p = cO
	goto aA
aB:
	cP = *(*int32)(unsafe.Add(a, _consts[53]))
	if cP == 0 {
		goto aG
	}
	goto aC
aE:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aS+8))))
	aT = cS
	goto aF
aw:
	m.StepsLeft = b - 1
	cV = Fn7480(m, o, 2536, U)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto ay
	}
	goto d
ax:
	m.G0 = e + 16
	goto h
L:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+126))))
	y = base.B2i32(c9 != 1)
	goto M
N:
	if y != 0 {
		ba = y
		goto R
	}
	z = c + 72
	goto O
P:
	W = 0
	dc = m.G1
	if dc == 2 {
		goto aH
	}
	q = z
	aX = W
	aY = W
aI:
	dk = m.G1
	if dk == 2 {
		goto aJ
	}
	aZ = W
aK:
	dr = m.G1
	if dr == 0 {
		goto aL
	}
	Y = aX
	f = aY
aM:
	dt = m.G1
	if dt == 0 {
		goto aN
	}
	ae = Y
aO:
	dB = m.G1
	a9 = 0
	if base.B2i32(dB == a9)|base.B2i32(aZ == a9) != 0 {
		goto aP
	}
e:
	dE = m.G1
	if dE == 0 {
		goto aQ
	}
j:
	dO = m.G1
	if dO == 1 {
		i = c
		j = z
		k = 4
		goto a
	}
	goto Q
aH:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(X)))
	di = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(X)+8))
	q = dh
	aX = dj
	aY = di
	goto aI
aR:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	goto j
aJ:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aZ = dq
	goto aK
aL:
	ds = m.G0
	a0 = ds - 16
	m.G0 = a0
	Y = base.B2i32(q == 0)
	f = a0
	goto aM
aN:
	if Y != 0 {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if du == 0 {
		goto e
	}
	Z = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[33]))
	if a1 == Z {
		goto aS
	}
	r = a1
aT:
	a4 = r + 156
	if r != 0 {
		goto aU
	}
aV:
	ab = r
	ac = a4
k:
	m.StepsLeft = b - 1
	dx = Fn4448(m, ab)
	a = m.M
	b = m.StepsLeft
	ad = ac
	a5 = dx
aW:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a6 != 0 {
		goto aX
	}
	a7 = 0
aY:
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+13)) = uint16(a8)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(a8)
	dA = a7 & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(dA)
	ae = f + 4
	goto aO
aZ:
	dy = *(*int32)(unsafe.Add(a, uint32(r+328)))
	ad = a4
	a5 = dy
	goto aW
aS:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	a2 = 156
	if aa == 0 {
		ab = Z
		ac = a2
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if a3 == 0 {
		ab = Z
		ac = a2
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	r = dv
	goto aT
aU:
	dw = *(*int32)(unsafe.Add(a, _consts[53]))
	if dw == 0 {
		goto aZ
	}
	goto aV
aX:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(a6+8))))
	a7 = dz
	goto aY
aP:
	m.StepsLeft = b - 1
	dC = Fn7480(m, q, 2536, ae)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aR
	}
	goto e
aQ:
	m.G0 = f + 16
	goto j
S:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+127))))
	if dQ != 1 {
		goto b
	}
	ag = c + 100
	goto T
U:
	ah = 0
	dS = m.G1
	if dS == 2 {
		goto a0
	}
	A = ag
	bb = ah
	bc = ah
a1:
	d0 = m.G1
	if d0 == 2 {
		goto a2
	}
	bd = ah
a3:
	d7 = m.G1
	if d7 == 0 {
		goto a4
	}
	aj = bb
	g = bc
a5:
	d9 = m.G1
	if d9 == 0 {
		goto a6
	}
	ap = aj
a7:
	eg = m.G1
	bn = 0
	if base.B2i32(eg == bn)|base.B2i32(bd == bn) != 0 {
		goto a8
	}
l:
	ej = m.G1
	if ej == 0 {
		goto a9
	}
m:
	et = m.G1
	if et == 1 {
		i = ag
		j = ba
		k = 5
		goto a
	}
	goto b
a0:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ai)))
	dY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	A = dX
	bb = dZ
	bc = dY
	goto a1
ba:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	goto m
a2:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bd = d6
	goto a3
a4:
	d8 = m.G0
	be = d8 - 16
	m.G0 = be
	aj = base.B2i32(A == 0)
	g = be
	goto a5
a6:
	if aj != 0 {
		goto l
	}
	ak = 0
	bf = *(*int32)(unsafe.Add(a, _consts[33]))
	if bf == ak {
		goto bb
	}
	s = bf
bc:
	bi = s + 156
	if s != 0 {
		goto bd
	}
be:
	am = s
	an = bi
n:
	m.StepsLeft = b - 1
	ec = Fn4448(m, am)
	a = m.M
	b = m.StepsLeft
	ao = an
	bj = ec
bf:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	bk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bk != 0 {
		goto bg
	}
	bl = 0
bh:
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+13)) = uint16(bm)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bm)
	ef = bl & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ef)
	ap = g + 4
	goto a7
bi:
	ed = *(*int32)(unsafe.Add(a, uint32(s+328)))
	ao = bi
	bj = ed
	goto bf
bb:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al
	bg = 156
	if al == 0 {
		am = ak
		an = bg
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if bh == 0 {
		am = ak
		an = bg
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	s = ea
	goto bc
bd:
	eb = *(*int32)(unsafe.Add(a, _consts[53]))
	if eb == 0 {
		goto bi
	}
	goto be
bg:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bk+8))))
	bl = ee
	goto bh
a8:
	m.StepsLeft = b - 1
	eh = Fn7480(m, A, 2535, ap)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto ba
	}
	goto l
a9:
	m.G0 = g + 16
	goto m
}
func Fn5896(m *base.Module, l0 int32, l1 int32) int32 {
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
	cu = Fn9788(m, x, i+8)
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
	bk = Fn3299(m, R)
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
	bn = Fn3267(m, p)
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
	bq = Fn3305(m, g, G)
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
	t = 3284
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
	b0 = Fn4500(m, u)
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
	b3 = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	Q = b3
	goto ab
ac:
	m.StepsLeft = b - 1
	b5 = Fn8127(m, t, K, P, L, 0, Q)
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
func Fn5910(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, G, H, I, J, K, j, L, N, O, P, f, e, y, z, Q int32
	var R, S, T, U, V, W, g, X, Y, A, c, k, Z, B, aa, C int32
	var ab, ac, v, ad, d, ae, h, af, ag, ah, ai, D, aj, w, ak, i int32
	var al, l, n, am, an, ao, ap, aq, o, ar, E, as, at, F, x, au int32
	var p, q, r, s, av, aw, ax, ay, az, aA, t, aB, aC, aD int32
	u = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	f = l0
	e = l1
	y = u
	z = u
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	g = u
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	c = y
	k = z
i:
	Z = m.G1
	if k != 0 {
		goto j
	}
	B = 1
k:
	if B != 0 {
		goto l
	}
	d = f
m:
	ae = m.G1
	if ae != 0 {
		goto n
	}
	h = base.B2i32(d == 0)
o:
	af = m.G1
	if af == 0 {
		goto p
	}
q:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	w = d
s:
	ak = m.G1
	if ak == 0 {
		x = w
		goto c
	}
	i = w
b:
	al = m.G1
	if al == 0 {
		goto t
	}
	l = i
	n = e
u:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
	}
	o = l
y:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
	F = o
A:
	x = F
c:
	au = m.G1
	if au == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = L
	e = P
	y = N
	z = O
	goto e
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = s
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
	m.StepsLeft = b
	return 0
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	g = W
	goto g
h:
	Y = m.G0
	A = Y - 16
	m.G0 = A
	c = A
	k = base.B2i32(f&1 == 0)
	goto i
j:
	B = Z
	goto k
l:
	aa = m.G1
	C = 0
	if base.B2i32(aa == C)|base.B2i32(g == C) != 0 {
		goto C
	}
	v = f
D:
	ad = m.G1
	if ad == 0 {
		x = v
		goto c
	}
	d = v
	goto m
C:
	m.StepsLeft = b - 1
	ab = Fn5918(m, f, e)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		p = f
		q = e
		r = k
		s = 0
		goto a
	}
	v = ab
	goto D
n:
	h = k
	goto o
p:
	if h != 0 {
		i = d
		goto b
	}
	if d&2 != 0 {
		i = d
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag&31 != 10 {
		i = d
		goto b
	}
	goto q
r:
	m.StepsLeft = b - 1
	ai = Fn3309(m, d, e)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		p = d
		q = e
		r = h
		s = D
		goto a
	}
	w = ai
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = c + 12
	n = c + 8
	goto u
v:
	m.StepsLeft = b - 1
	Fn5883(m, l, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		p = l
		q = n
		r = h
		s = 2
		goto a
	}
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aq
	goto y
z:
	E = 1
	m.StepsLeft = b - 1
	as = Fn8625(m, o, 43, E, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == E {
		p = o
		q = n
		r = h
		s = 3
		goto a
	}
	F = as
	goto A
B:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
}
func Fn5911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, G, H, I, J, K, j, L, N, O, P, f, e, y, z, Q int32
	var R, S, T, U, V, W, g, X, Y, A, c, k, Z, B, aa, C int32
	var ab, ac, v, ad, d, ae, h, af, ag, ah, ai, D, aj, w, ak, i int32
	var al, l, n, am, an, ao, ap, aq, o, ar, E, as, at, F, x, au int32
	var p, q, r, s, av, aw, ax, ay, az, aA, t, aB, aC, aD int32
	u = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	f = l0
	e = l1
	y = u
	z = u
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	g = u
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	c = y
	k = z
i:
	Z = m.G1
	if k != 0 {
		goto j
	}
	B = 1
k:
	if B != 0 {
		goto l
	}
	d = f
m:
	ae = m.G1
	if ae != 0 {
		goto n
	}
	h = base.B2i32(d == 0)
o:
	af = m.G1
	if af == 0 {
		goto p
	}
q:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	w = d
s:
	ak = m.G1
	if ak == 0 {
		x = w
		goto c
	}
	i = w
b:
	al = m.G1
	if al == 0 {
		goto t
	}
	l = i
	n = e
u:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
	}
	o = l
y:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
	F = o
A:
	x = F
c:
	au = m.G1
	if au == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = L
	e = P
	y = N
	z = O
	goto e
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = s
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
	m.StepsLeft = b
	return 0
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	g = W
	goto g
h:
	Y = m.G0
	A = Y - 16
	m.G0 = A
	c = A
	k = base.B2i32(f&1 == 0)
	goto i
j:
	B = Z
	goto k
l:
	aa = m.G1
	C = 0
	if base.B2i32(aa == C)|base.B2i32(g == C) != 0 {
		goto C
	}
	v = f
D:
	ad = m.G1
	if ad == 0 {
		x = v
		goto c
	}
	d = v
	goto m
C:
	m.StepsLeft = b - 1
	ab = Fn5919(m, f, e)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		p = f
		q = e
		r = k
		s = 0
		goto a
	}
	v = ab
	goto D
n:
	h = k
	goto o
p:
	if h != 0 {
		i = d
		goto b
	}
	if d&2 != 0 {
		i = d
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag&31 != 10 {
		i = d
		goto b
	}
	goto q
r:
	m.StepsLeft = b - 1
	ai = Fn3314(m, d, e)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		p = d
		q = e
		r = h
		s = D
		goto a
	}
	w = ai
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = c + 12
	n = c + 8
	goto u
v:
	m.StepsLeft = b - 1
	Fn5883(m, l, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		p = l
		q = n
		r = h
		s = 2
		goto a
	}
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aq
	goto y
z:
	E = 1
	m.StepsLeft = b - 1
	as = Fn8625(m, o, 45, E, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == E {
		p = o
		q = n
		r = h
		s = 3
		goto a
	}
	F = as
	goto A
B:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
}
func Fn5973(m *base.Module, l0 int32, l1 int32) int32 {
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
	aC = Fn5943(m, c, e)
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
	u = 3284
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
	aY = Fn4500(m, v)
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
	a1 = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	I = a1
	goto I
J:
	m.StepsLeft = b - 1
	a3 = Fn8127(m, u, D, H, E, 0, I)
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
	bi = Fn8625(m, e, 42, X, k)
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
	bm = Fn8625(m, c, 45, Y, d)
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
	bG = Fn3065(m, 2, A)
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
func Fn6086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	W = D + 8
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	a0 = Fn8588(m, aZ)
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
	a4 = Fn8769(m, y, 3281, z, A, B)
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
	Fn3996(m, f, aa)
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
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	v = bm
	goto v
w:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16803726, 0)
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
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	K = bH
	L = J
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16995594, L)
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
func Fn6226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	T = Fn5868(m, j, 9, 68)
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
func Fn6227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	T = Fn5868(m, j, 10, 68)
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
func Fn6241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn6336(m, h, j)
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
	ad = Fn6215(m, h, o, f, q, g)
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
func Fn6655(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = 18725124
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
	ae = 18726620
J:
	k = ae
	goto c
H:
	k = 18725120
	goto c
G:
	k = 18725116
	goto c
I:
	ae = 18725052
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
	bw = Fn6056(m, K)
	a = m.M
	b = m.StepsLeft
	y = bw
	z = 2
	O = N
	A = N + 15
	goto P
Q:
	m.StepsLeft = b - 1
	by = Fn8430(m, y, A, 4644)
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
	bD = Fn7560(m, B)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[41]))
	aM = *(*int32)(unsafe.Add(a, _consts[33]))
	if aM != 0 {
		U = aM
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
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
	b7 = Fn7542(m, c)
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
	cb = Fn7659(m, c)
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
func Fn6666(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bd, be, bf, bg, bh, Q, bi, bj, bk, f, aq, ar, bl, bm, bn int32
	var bo, bp, bq, br, o, bs, as, bt, s, i, bu, bv, R, S, bw, at int32
	var T, bx, by, bz, bA, bB, au, bC, bD, c, av, bE, bF, bG, bH, bI int32
	var bJ, bK, U, bL, aw, ax, ay, V, bM, bN, bO, W, bP, az, bQ, bR int32
	var t, bS, bT, aA, bU, aB, u, bV, aC, aD, bW, bX, bY, bZ, b0, b1 int32
	var aE, b2, b3, b4, aF, b5, aG, b6, g, X, b7, b8, p, b9, ca, cb int32
	var j, cc, cd, ce, cf, cg, k, ch, ci, cj, ck, cl, cm, d, aH, aI int32
	var v, Y, w, cn, co, cp, cq, cr, cs, ct, Z, cu, aa, cv, aJ, aK int32
	var x, ab, cw, ac, ad, ae, aL, cx, q, y, z, A, B, cy, aM, cz int32
	var cA, af, cB, ag, ah, ai, aj, ak, cC, cD, aN, cE, aO, C, cF, aP int32
	var aQ, aR, aS, aT, aU, cG, cH, cI, cJ, cK, cL, l, cM, cN, cO, aV int32
	var aW, cP, aX, cQ, h, cR, cS, D, cT, cU, cV, al, cW, cX, cY, cZ int32
	var c0, c1, c2, e, c3, c4, c5, c6, c7, c8, c9, aY, da, am, aZ, r int32
	var a0, a1, a2, n, E, F, G, a3, db, an, a4, H, I, ao, dc, dd int32
	var de, a5, a6, df, dg, a7, dh, di, a8, dj, dk, dl, dm, dn, do, a9 int32
	var dp, dq, dr, ds, dt, ba, du, bb, dv, J, dw, bc, dx, dy, dz, K int32
	var L, N, O, dA, dB, dC, dD, dE, dF, ap, dG, dH, dI int32
	var dJ int64
	_ = dx
	P = 0
	bd = m.G1
	if bd == 2 {
		goto q
	}
	f = l0
	aq = P
	ar = P
r:
	bl = m.G1
	if bl == 2 {
		goto s
	}
	o = P
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	s = aq
	i = ar
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	S = s
x:
	bw = m.G1
	at = 0
	if base.B2i32(bw == at)|base.B2i32(o == at) != 0 {
		goto y
	}
	aG = f
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	g = aG
	X = S
g:
	b7 = m.G1
	if b7 == 0 {
		goto B
	}
	p = X
C:
	b9 = m.G1
	if b9 == 0 {
		goto D
	}
E:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(o == 1) != 0 {
		goto F
	}
	aX = g
G:
	cQ = m.G1
	if cQ == 0 {
		goto H
	}
	h = aX
h:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	D = i
J:
	cT = m.G1
	if cT == 0 {
		goto K
	}
L:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(o == 2) != 0 {
		goto M
	}
	bb = h
N:
	dv = m.G1
	if dv == 0 {
		goto O
	}
	J = bb
i:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(o == 3) != 0 {
		goto P
	}
Q:
	dz = m.G1
	if dz == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	bj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	f = bi
	aq = bj
	ar = bk
	goto r
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = O
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = K
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = N
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	m.StepsLeft = b
	return 0
s:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	o = br
	goto t
u:
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bt = *(*int32)(unsafe.Add(a, _consts[48]))
	s = base.B2i32(as != bt)
	i = as
	goto v
w:
	if s != 0 {
		g = f
		X = s
		goto g
	}
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	R = bv & 4
	if R != 0 {
		g = f
		X = R
		goto g
	}
	S = R
	goto x
y:
	T = 0
	bx = m.G1
	if bx == 2 {
		goto S
	}
	c = f
	av = T
T:
	bE = m.G1
	if bE == 2 {
		goto U
	}
	U = T
V:
	bL = m.G1
	if bL == 0 {
		goto W
	}
	ay = T
	V = av
X:
	bM = m.G1
	if bM == 0 {
		goto Y
	}
	W = V
Z:
	bP = m.G1
	az = 0
	if base.B2i32(bP == az)|base.B2i32(U == az) != 0 {
		goto aa
	}
	t = c
ab:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(U == 1) != 0 {
		goto ac
	}
	aB = t
ad:
	u = aB
c:
	bV = m.G1
	if bV == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b5 = m.G1
	if b5 == 1 {
		K = f
		L = S
		N = i
		O = 0
		goto a
	}
	aG = aF
	goto z
S:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	bD = *(*int32)(unsafe.Add(a, uint32(au)+4))
	c = bC
	av = bD
	goto T
k:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aD
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = W
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
	aF = 0
	goto j
U:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	U = bK
	goto V
W:
	aw = c & 3
	if c == 0 {
		goto d
	}
	if aw != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&16415 != 16389 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax & -16411
d:
	ay = base.B2i32(c == 0)
	V = aw
	goto X
Y:
	if ay != 0 {
		u = c
		goto c
	}
	if V != 0 {
		u = c
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bN&8 != 0 {
		u = c
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	W = bO
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn7528(m, c, W)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aC = c
		aD = 0
		goto k
	}
	t = bQ
	goto ab
ac:
	m.StepsLeft = b - 1
	bT = Fn6077(m, t)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bU = m.G1
	if bU == aA {
		aC = t
		aD = aA
		goto k
	}
	aB = bT
	goto ad
ae:
	aF = u
	goto j
A:
	m.StepsLeft = b
	return 6
B:
	b8 = *(*int32)(unsafe.Add(a, _consts[23]))
	p = base.B2i32(i != b8)
	goto C
D:
	if p != 0 {
		h = g
		goto h
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if ca&8 != 0 {
		h = g
		goto h
	}
	goto E
F:
	j = 0
	cc = m.G1
	if cc == 2 {
		goto af
	}
	d = g
	aH = j
	aI = j
	v = j
	Y = j
	w = j
ag:
	cn = m.G1
	if cn == 2 {
		goto ah
	}
	Z = j
ai:
	cu = m.G1
	if cu != 0 {
		goto aj
	}
	aa = base.B2i32(d == 0)
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
	x = aa
	ab = aI
am:
	cw = m.G1
	if cw == 0 {
		goto an
	}
	q = x
	y = ab
	z = v
	A = Y
	B = w
ao:
	cy = m.G1
	aM = 0
	if base.B2i32(cy == aM)|base.B2i32(Z == aM) != 0 {
		goto ap
	}
	af = y
aq:
	cB = m.G1
	if cB == 0 {
		goto ar
	}
as:
	ag = q
	ah = af
	ai = z
	aj = A
	ak = B
l:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(Z == 1) != 0 {
		goto at
	}
	aO = d
au:
	C = aO
e:
	cF = m.G1
	if cF == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aW = 1
	cP = m.G1
	if cP == aW {
		K = g
		L = p
		N = i
		O = aW
		goto a
	}
	aX = aV
	goto G
af:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 24
	cg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = ch
	aH = ci
	aI = cm
	v = cj
	Y = ck
	w = cl
	goto ag
n:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aU
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aT
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	aV = 0
	goto m
ah:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	Z = ct
	goto ai
aj:
	aa = aH
	goto ak
al:
	if aa != 0 {
		C = d
		goto e
	}
	if d&3 != 0 {
		C = d
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = aJ & 2048
	if aK != 0 {
		C = d
		goto e
	}
	x = aJ & 16789504
	ab = aK
	goto am
an:
	if x != 0 {
		ag = x
		ah = ab
		ai = v
		aj = Y
		ak = w
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ad = d + 16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae <= ac {
		ag = ac
		ah = ae
		ai = v
		aj = ad
		ak = w
		goto l
	}
	aL = d + 20
	cx = *(*int32)(unsafe.Add(a, uint32(aL)))
	q = ac
	y = ae
	z = cx
	A = ad
	B = aL
	goto ao
ap:
	m.StepsLeft = b - 1
	cz = Fn4613(m, z, q, 4, y)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aP = q
		aQ = y
		aR = z
		aS = A
		aT = B
		aU = 0
		goto n
	}
	af = cz
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(B))) = af
	goto as
at:
	m.StepsLeft = b - 1
	cD = Fn6077(m, d)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cE = m.G1
	if cE == aN {
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		aT = ak
		aU = aN
		goto n
	}
	aO = cD
	goto au
av:
	aV = C
	goto m
H:
	m.StepsLeft = b
	return 6
I:
	cS = *(*int32)(unsafe.Add(a, _consts[6]))
	D = base.B2i32(i != cS)
	goto J
K:
	if D != 0 {
		J = h
		goto i
	}
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if cU&16 != 0 {
		J = h
		goto i
	}
	goto L
M:
	al = 0
	cW = m.G1
	if cW == 2 {
		goto aw
	}
	e = h
ax:
	c3 = m.G1
	if c3 == 2 {
		goto ay
	}
	aY = al
az:
	da = m.G1
	if da == 0 {
		goto aA
	}
aB:
	dg = m.G1
	a7 = 0
	if base.B2i32(dg == a7)|base.B2i32(aY == a7) != 0 {
		goto aC
	}
	a8 = e
aD:
	dj = m.G1
	if dj == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	du = m.G1
	if du == 1 {
		K = h
		L = p
		N = D
		O = 2
		goto a
	}
	bb = ba
	goto N
aw:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	e = c2
	goto ax
aF:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	a9 = 4
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + a9
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = e
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + a9
	ba = 0
	goto o
ay:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aY = c9
	goto az
aA:
	if e == 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am&-33519616 != 0 {
		goto b
	}
	aZ = 15
	r = int32(uint32(am)>>20) & aZ
	a0 = int32(uint32(am)>>16) & aZ
	if r == a0 {
		goto b
	}
	if r == 0 {
		goto f
	}
	a1 = e + 20
	a2 = e + 16
	n = al
	E = al
	F = 1
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = E + 1
	a3 = E + a2
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if db != 0 {
		a6 = n
		goto p
	}
	if uint32(G) < uint32(n) {
		goto aH
	}
	an = G
aI:
	if uint32(r) <= uint32(an) {
		goto f
	}
	if uint32(F) < uint32(n) {
		goto aJ
	}
	a4 = F
aK:
	H = a1 + a4<<3
	I = an
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = I + a2
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if dc != 0 {
		goto aM
	}
	a5 = I + 1
	if uint32(a5) < uint32(r) {
		H = H + 8
		I = a5
		goto aL
	}
f:
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = df&-15728641 | a0<<20
b:
	goto aB
p:
	if r != G {
		n = a6
		E = G
		F = F + 1
		goto aG
	}
	goto f
aH:
	an = n
	goto aI
aJ:
	a4 = n
	goto aK
aM:
	dJ = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(a1+E<<3))) = dJ
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(H))) = 10
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(de)
	a6 = I + 1
	goto p
aC:
	m.StepsLeft = b - 1
	dh = Fn6077(m, e)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aF
	}
	a8 = dh
	goto aD
aE:
	ba = a8
	goto o
O:
	m.StepsLeft = b
	return 6
P:
	bc = 0
	m.StepsLeft = b - 1
	dx = Fn8625(m, J, 2849, bc, bc)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		K = J
		L = p
		N = D
		O = 3
		goto a
	}
	goto Q
R:
	m.StepsLeft = b
	return 6
}
func Fn6674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ac = Fn6660(m, f, 3716, n, n)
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
	aj = Fn6660(m, i, 3716, q, 0)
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
func Fn6707(m *base.Module, l0 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn9849(m, e)
	a = m.M
	b = m.StepsLeft
	n = F
	o = 1
	goto b
r:
	m.StepsLeft = b - 1
	Fn9849(m, D)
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
	Fn6769(m, i, s, p, q)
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
func Fn6842(m *base.Module, l0 int32) int32 {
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
	bz = Fn8625(m, d, 3473, I, I)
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
	bF = Fn6072(m, d)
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
	cg = Fn8625(m, e, 3473, T, T)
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
	cm = Fn6072(m, e)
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
	cP = Fn6057(m, o)
	a = m.M
	b = m.StepsLeft
	X = cP
	goto ay
az:
	m.StepsLeft = b - 1
	cR = Fn7557(m, X, o)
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
	c7 = Fn7565(m, k, 16957738, x)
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
	du = Fn6094(m, f, 5, 16860765, 3377)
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
	dy = Fn7633(m, ab, af)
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
func Fn6891(m *base.Module, l0 int32) int32 {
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
	b5 = Fn3269(m, D)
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
	b9 = Fn3308(m, E)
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
	cn = Fn5913(m, t, 5)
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
	cK = Fn5918(m, k, j)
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
	cR = Fn3309(m, d, j)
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
	Fn5883(m, J, K)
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
	c1 = Fn8625(m, L, 43, a0, c)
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
	df = Fn5913(m, h, 5)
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
	dA = Fn5912(m, l, y, 3697)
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
	dH = Fn3321(m, e, y)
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
	dL = Fn5943(m, n, y)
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
	ei = Fn3269(m, Y)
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
	em = Fn3308(m, Z)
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
func Fn6907(m *base.Module, l0 int32, l1 int32) int32 {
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
	aJ = Fn3507(m, l, A, 1844, 3745)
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
	bi = Fn8649(m, q, C, D, E, V)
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
	bx = Fn6092(m, c, 15, 16851886, 16832083)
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
	bA = Fn6879(m, G, f)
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
func Fn6961(m *base.Module, l0 int32, l1 int32) int32 {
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
	aV = Fn7622(m, q, E, r)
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
	Fn7608(m, s, q)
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
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	H = bc
	goto r
s:
	m.StepsLeft = c - 1
	Fn3993(m, H, 16910062, 0)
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
func Fn7036(m *base.Module, l0 int32) int32 {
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
	a1 = Fn7622(m, p, B, q)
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
	Fn7608(m, r, p)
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
	by = *(*int32)(unsafe.Add(a, _consts[48]))
	G = by
	goto R
S:
	ac = 0
	m.StepsLeft = c - 1
	bA = Fn7552(m, G, u, F, ac)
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
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	J = bP
	goto x
y:
	m.StepsLeft = c - 1
	Fn3993(m, J, 16910062, 0)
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
func Fn7108(m *base.Module, l0 int32) int32 {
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
	i = 18108848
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
func Fn7235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	if s == 18080924 {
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
	Fn4019(m, j, 18080924)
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
	Fn4020(m, c, 16828281)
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
func Fn7339(m *base.Module, l0 int32) int32 {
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
	Fn7304(m, c, 4117, o)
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
	Fn7564(m, c)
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
	af = Fn7338(m, c)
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
	ai = Fn7350(m, c, q)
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
	Fn4103(m, c)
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
func Fn7412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, _consts[56]))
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
	ae = Fn7412(m, n, h, i)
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
	ai = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn4013(m, 16882714, 0)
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
func Fn7537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = 17013876
	if d == 0 {
		i = y
		goto b
	}
	p = y
	goto j
k:
	m.StepsLeft = c - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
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
	ab = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o<<22 | -1073733627
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(ac)
	j = b + 4
	goto o
p:
	m.StepsLeft = c - 1
	ae = Fn7529(m, j)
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
	ai = Fn7513(m, 18726576, k, r)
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
func Fn7676(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aL, aM, aN, aO, aP, I, aQ, aR, aS, c, ah, ai, aT, aU, aV int32
	var aW, aX, aY, aZ, j, a0, a1, aj, J, k, a2, a3, ak, al, am, u int32
	var a4, an, a5, a6, K, a7, g, ao, a8, ap, a9, e, l, ba, L, bb int32
	var bc, bd, be, bf, h, bg, bh, bi, bj, bk, bl, v, w, N, x, O int32
	var aq, bm, n, bn, bo, bp, bq, br, bs, bt, P, bu, ar, Q, bv, bw int32
	var d, bx, by, as, o, bz, R, S, at, bA, T, au, bB, av, bC, bD int32
	var aw, ax, ay, az, bE, bF, bG, bH, bI, bJ, i, bK, bL, bM, aA, aB int32
	var bN, y, bO, U, z, bP, V, bQ, bR, bS, bT, bU, W, bV, bW, bX int32
	var X, aC, Y, bY, bZ, b0, b1, b2, b3, b4, p, b5, b6, q, A, Z int32
	var b7, aD, aE, b8, b9, r, ca, s, cb, aa, ab, cc, aF, cd, ce, f int32
	var cf, cg, ch, ci, cj, t, ck, cl, cm, aG, cn, B, C, D, co, cp int32
	var cq, cr, cs, ct, ac, cu, cv, cw, aH, cx, aI, ad, aJ, cy, ae, aK int32
	var cz, cA, af, cB, cC, cD, E, F, G, cE, cF, cG, cH, cI, cJ, ag int32
	var cK, cL, cM int32
	H = 0
	aL = m.G1
	if aL == 2 {
		goto k
	}
	c = l0
	ah = H
	ai = H
l:
	aT = m.G1
	if aT == 2 {
		goto m
	}
	j = H
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	J = ah
	k = ai
p:
	a2 = m.G1
	if a2|J == 0 {
		goto q
	}
	u = J
r:
	a4 = m.G1
	an = 0
	if base.B2i32(a4 == an)|base.B2i32(j == an) != 0 {
		goto s
	}
	K = c
t:
	a7 = m.G1
	if a7 == 0 {
		ad = K
		aJ = u
		goto u
	}
	g = K
	ao = u
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	e = g
	l = ao
c:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	y = l
y:
	bO = m.G1
	if base.B2i32(bO == 0)&base.B2i32(y == 2) != 0 {
		ae = e
		aK = y
		goto z
	}
	U = e
	z = y
A:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	aI = U
C:
	ad = aI
	aJ = z
u:
	cy = m.G1
	if cy == 0 {
		goto D
	}
	ae = ad
	aK = aJ
z:
	cz = m.G1
	if cz == 0 {
		goto E
	}
	af = ae
F:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 3) != 0 {
		goto G
	}
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	aR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = aQ
	ah = aS
	ai = aR
	goto l
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = G
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = E
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = k
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	m.StepsLeft = b
	return 0
m:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	j = aZ
	goto n
o:
	a1 = m.G0
	aj = a1 - 16
	m.G0 = aj
	J = base.B2i32(c&255 == 14)
	k = aj
	goto p
q:
	a3 = base.B2i32(c == 0)
	if c == 0 {
		e = c
		l = a3
		goto c
	}
	ak = c & 3
	if ak != 0 {
		e = c
		l = ak
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = base.B2i32(al&31 != 20)
	if al&31 != 20 {
		g = c
		ao = am
		goto v
	}
	u = am
	goto r
s:
	m.StepsLeft = b - 1
	a5 = Fn7932(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		E = c
		F = u
		G = 0
		goto a
	}
	K = a5
	goto t
w:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	a9 = base.B2i32(ap&31 != 5)
	if ap&31 != 5 {
		e = g
		l = a9
		goto c
	}
	U = g
	z = g
	goto A
x:
	L = 0
	bb = m.G1
	if bb == 2 {
		goto J
	}
	v = e
	w = 5
	N = 16860765
	x = 3377
	O = L
	aq = L
K:
	bm = m.G1
	if bm != 0 {
		goto L
	}
	n = 2
M:
	bn = m.G1
	if bn == 2 {
		goto N
	}
	P = L
O:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(P == ar) != 0 {
		goto P
	}
	d = O
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	T = w
	au = n
S:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(P == 1) != 0 {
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
d:
	aB = 1
	bN = m.G1
	if bN == aB {
		E = e
		F = l
		G = aB
		goto a
	}
	y = aA
	goto y
e:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = az
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ax
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	aA = 0
	goto d
J:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	v = bg
	w = bh
	N = bi
	x = bj
	O = bk
	aq = bl
	goto K
L:
	n = aq
	goto M
N:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	P = bt
	goto O
P:
	Q = 0
	m.StepsLeft = b - 1
	bv = Fn8762(m, v, x, Q, Q)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		aw = w
		ax = n
		ay = O
		az = Q
		goto e
	}
	d = bv
	goto Q
R:
	switch d - 2 {
	case 0, 8:
		at = n
		goto W
	default:
	}
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	R = n
	S = by & 31
g:
	if S != w {
		goto X
	}
	at = d
W:
	aA = at
	goto d
X:
	m.StepsLeft = b - 1
	bA = Fn7947(m, x)
	a = m.M
	b = m.StepsLeft
	T = bA
	au = R
	goto S
f:
	as = 1
	o = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(o) <= 5)&(int32(base.Ui32(int32(43))>>(uint(o)%32))&as) == 0 {
		R = o
		S = d&as | 20
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[22])))
	R = o
	S = bz
	goto g
T:
	m.StepsLeft = b - 1
	Fn4040(m, v, N, T, d)
	a = m.M
	b = m.StepsLeft
	av = 1
	bC = m.G1
	if bC == av {
		aw = T
		ax = au
		ay = d
		az = av
		goto e
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	V = 0
	bQ = m.G1
	if bQ == 2 {
		goto Y
	}
	X = z
	aC = V
	Y = V
Z:
	bY = m.G1
	if bY == 2 {
		goto aa
	}
	p = V
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	A = X
	Z = aC
ad:
	b7 = m.G1
	aD = 0
	if base.B2i32(b7 == aD)|base.B2i32(p == aD) != 0 {
		goto ae
	}
	r = A
af:
	ca = m.G1
	if ca != 0 {
		goto ag
	}
	s = base.B2i32(r&1 == 0)
ah:
	cb = m.G1
	if cb == 0 {
		goto ai
	}
	ab = r
aj:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 1) != 0 {
		goto ak
	}
al:
	ce = m.G1
	if ce == 0 {
		goto am
	}
	f = ab
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
ap:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 2) != 0 {
		goto aq
	}
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
	t = f
h:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(p == 3) != 0 {
		goto at
	}
	aG = t
au:
	cn = m.G1
	if cn == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cx = m.G1
	if cx == 1 {
		E = U
		F = z
		G = 2
		goto a
	}
	aI = aH
	goto C
Y:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	bW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = bV
	aC = bX
	Y = bW
	goto Z
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = D
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = C
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	aH = 0
	goto i
aa:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	p = b4
	goto ab
ac:
	b6 = m.G0
	q = b6 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	A = q + 8 | 1
	Z = q
	goto ad
ae:
	aE = 0
	m.StepsLeft = b - 1
	b8 = Fn7513(m, 18691688, A, aE)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		B = A
		C = Y
		D = aE
		goto b
	}
	r = b8
	goto af
ag:
	s = Y
	goto ah
ai:
	if s != 0 {
		f = r
		goto an
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r&-2)))
	if aa&255 == 14 {
		t = aa
		goto h
	}
	ab = aa
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cd = m.G1
	if cd == aF {
		B = ab
		C = s
		D = aF
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if f == 0 {
		goto j
	}
	if f&2 != 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if cg&31 == 20 {
		t = f
		goto h
	}
j:
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		B = f
		C = s
		D = 2
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	cl = Fn7932(m, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		B = t
		C = s
		D = 3
		goto b
	}
	aG = cl
	goto au
av:
	m.G0 = Z + 16
	aH = aG
	goto i
D:
	m.G0 = k + 16
	m.StepsLeft = b
	return ad
E:
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	cA = *(*int32)(unsafe.Add(a, _consts[2]))
	af = cA
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16860708, k)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		E = af
		F = aK
		G = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7689(m *base.Module, l0 int32) int32 {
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
	aA = Fn3568(m, b)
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
	aD = *(*int32)(unsafe.Add(a, _consts[57]))
	if aD <= J {
		u = 0
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[58])))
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
	aJ = Fn7529(m, n)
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
func Fn7691(m *base.Module, l0 int32, l1 int32) int32 {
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
	aN = Fn6096(m, d, 7, 16781400, 3361)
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
	a6 = Fn7435(m, o, p, j, b)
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
	br = Fn7435(m, r, w, x, W)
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
func Fn7725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8601(m, d, B, C)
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
	ap = Fn3568(m, c)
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
	as = *(*int32)(unsafe.Add(a, _consts[57]))
	if as <= K {
		v = 0
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(K<<4)+uint32(_consts[58])))
	v = at
b:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	o = v
	p = au & 3145728
	goto y
z:
	m.StepsLeft = b - 1
	aw = Fn7669(m, o, c, f, p)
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
	aA = *(*int32)(unsafe.Add(a, _consts[48]))
	x = aA
	goto E
F:
	m.StepsLeft = b - 1
	aC = Fn7557(m, x, c)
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
func Fn7805(m *base.Module, l0 int32, l1 int32) int32 {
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
	bC = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(bC) <= uint32(u) {
		V = i
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[60]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(bN) <= uint32(w) {
		ab = j
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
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
	ah = 16860765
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
	ch = Fn8762(m, B, D, ak, ak)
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
	cm = Fn7947(m, D)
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
	cl = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[22])))
	al = n
	am = cl
	goto o
ap:
	m.StepsLeft = b - 1
	Fn4040(m, B, ah, an, d)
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
	cW = Fn8126(m, 1835, q, G)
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
	c1 = Fn3263(m, I, q, G)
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
	dh = Fn7640(m, k, J)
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
func Fn7905(m *base.Module, l0 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = J
	aH = *(*int32)(unsafe.Add(a, uint32(J+8)))
	m.StepsLeft = b - 1
	aI = Fn8588(m, aH)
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
	aP = Fn8777(m, o)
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
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	aU = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	Y = Fn8605(m, aU)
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
	aX = Fn7945(m, p)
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
	E = 4376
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
	bi = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	F = bi
	goto I
J:
	m.StepsLeft = b - 1
	bk = Fn3843(m, r, B, C, D, E, F)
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
func Fn7983(m *base.Module) int32 {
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
	l = 18084064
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
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = N
	aV = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+328)))
	w = aX
	x = v
	goto B
C:
	m.StepsLeft = b - 1
	aZ = Fn4474(m, w, t, u, l)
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
	Fn6630(m, n)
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
	bL = Fn4475(m, ai, o)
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
func Fn8018(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, J, K, L, N, O, k, P, Q, R, S, c, B, f, g, T int32
	var U, V, W, X, Y, Z, l, aa, ab, q, r, d, ac, ad, C, D int32
	var E, h, i, ae, s, F, af, G, ag, ah, ai, H, aj, I, t, u int32
	var ak, v, al, am, w, an, j, n, o, ao, ap, aq, x, y, z, A int32
	var ar, as, at, au, av, aw, p, ax, ay, az int32
	e = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	B = e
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
	d = B
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	E = r
	h = f
	i = g
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
l:
	af = m.G1
	G = 0
	if base.B2i32(af == G)|base.B2i32(l == G) != 0 {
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
	w = u
t:
	an = m.G1
	if an == 0 {
		goto u
	}
	j = w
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
	B = Q
	f = S
	g = R
	goto d
b:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = A
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = y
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
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	h = D
	i = C
	goto j
k:
	s = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18084512 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if F != 0 {
		s = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, h, 18084512)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		x = c
		y = h
		z = i
		A = 0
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
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aj
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	u = t
	goto r
z:
	I = H
	goto A
s:
	v = 1
	m.StepsLeft = b - 1
	al = Fn8019(m, d, v)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == v {
		x = u
		y = h
		z = i
		A = v
		goto b
	}
	w = al
	goto t
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return w
v:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16782526)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		x = j
		y = n
		z = o
		A = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8023(m *base.Module, l0 int32) int32 {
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
	aC = Fn8013(m, d, Q)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[61]))
	l = a2
	e = T
	goto G
H:
	y = 0
	m.StepsLeft = b - 1
	a4 = Fn8762(m, k, l, y, y)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[62]))
	B = a8
	goto M
N:
	C = 1
	m.StepsLeft = b - 1
	ba = Fn8625(m, k, B, C, e)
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
func Fn8032(m *base.Module, l0 int32) int32 {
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
	if s == 18084512 {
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
	Fn4019(m, h, 18084512)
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
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	u = t
	goto r
z:
	H = G
	goto A
s:
	m.StepsLeft = b - 1
	al = Fn8019(m, d, 0)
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
	Fn4020(m, j, 16782526)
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
func Fn8054(m *base.Module, l0 int32) int32 {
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
	H = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[63]))
	l = aQ
	n = k
	goto C
D:
	m.StepsLeft = b - 1
	aS = Fn8625(m, w, l, 2, n)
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
	a9 = Fn8086(m, g, o, 2)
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
	Fn8084(m, z, X)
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
func Fn8135(m *base.Module, l0 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	if q != 0 {
		i = q
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[64]))
	d = ae
	goto q
r:
	v = 0
	m.StepsLeft = b - 1
	Fn3993(m, d, 16826050, v)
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
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	aj = *(*int32)(unsafe.Add(a, uint32(w+28)))
	k = aj
	goto w
x:
	m.StepsLeft = b - 1
	Fn8084(m, k, 3)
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
func Fn8220(m *base.Module, l0 int32, l1 int32) int32 {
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
	aA = Fn8226(m, z)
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
	Fn7564(m, c)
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
	if B == 18085776 {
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
	Fn4019(m, q, 18085776)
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
	Fn4020(m, e, 16877298)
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
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bf = Fn6057(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	L = be
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16996176, o)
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
	Fn4467(m, c, d)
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
	Fn4103(m, c)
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
func Fn8388(m *base.Module, l0 int32) int32 {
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
	if u == 18087952 {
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
	Fn4019(m, f, 18087952)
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
	aj = Fn8351(m, o)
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
	Fn4020(m, g, 16783904)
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
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	w = aq
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16826287, 0)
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
func Fn8410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn8484(m *base.Module, l0 int32, l1 int32) int32 {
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
	bw = *(*int32)(unsafe.Add(a, _consts[56]))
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
	aD = Fn8478(m, k)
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
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[59]))
	y = base.B2i32(uint32(a1) <= uint32(b))
	goto M
N:
	if y != 0 {
		i = b
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[60]))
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
	ba = Fn7932(m, C)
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
	br = Fn7464(m, h, p, G)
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
func Fn8535(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	a0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if base.B2i32(int32(uint32(a0)>>(uint(U)%32))&U == 0) == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[65]))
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
	bj = Fn7930(m, A)
	a = m.M
	b = m.StepsLeft
	f = bj
	goto O
P:
	m.StepsLeft = b - 1
	bl = Fn7672(m, f)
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
	bp = Fn7659(m, f)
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
	Fn4004(m, E, 16898483, d)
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
	bZ = Fn6056(m, G)
	a = m.M
	b = m.StepsLeft
	r = bZ
	s = 2
	J = I
	t = I + 15
	goto ad
ae:
	m.StepsLeft = b - 1
	b1 = Fn8430(m, r, t, 4644)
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
	b6 = Fn7560(m, u)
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
	cz = Fn7930(m, K)
	a = m.M
	b = m.StepsLeft
	g = cz
	goto au
av:
	m.StepsLeft = b - 1
	cB = Fn7672(m, g)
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
	cF = Fn7659(m, g)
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
	Fn4004(m, aF, 16898513, Q)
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
func Fn8597(m *base.Module, l0 int32, l1 int32) {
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
	aS = Fn9052(m, p, k, -1, k, k, k)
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
	ba = Fn6068(m, r)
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
	Fn6058(m, d, j)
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
	Fn8498(m, s)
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
	bx = Fn8501(m, s, y, z)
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
	Fn8498(m, t)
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
	b3 = Fn8501(m, t, D, E)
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
	Fn9661(m, J)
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
func Fn8623(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ac = Fn8624(m, k, d, 140, l)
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
	if ah != 3406 {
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
	aj = Fn8625(m, d, 140, s, f)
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
func Fn8626(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ac = Fn8624(m, k, d, 156, l)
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
	if ah != 3406 {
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
	aj = Fn8625(m, d, 156, s, f)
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
func Fn8699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a3 = Fn3063(m, Q, r)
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
	bE = Fn3078(m, c, o)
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
	Fn3067(m, c, s, o, E, H)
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
	bW = Fn3080(m, f)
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
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	u = ch
	goto af
ag:
	m.StepsLeft = b - 1
	cj = Fn4463(m, u, 8, 40)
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
func Fn8773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[0]))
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
	af = Fn8649(m, h, i, j, k, D)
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
func Fn8780(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	i = 16845497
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
	aO = Fn8854(m, i, z, A)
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
	Fn4122(m, C)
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
	a5 = Fn8776(m, r, j, l, n, k, k, k, k)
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
func Fn8798(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aQ, aR, aS, aT, aU, G, aV, aW, aX, ae, af, ag, aY, aZ, a0 int32
	var a1, a2, a3, a4, r, a5, a6, H, s, a7, a8, ah, ai, t, u, aj int32
	var c, a9, v, ba, bb, I, i, bc, ak, w, bd, be, bf, bg, bh, J int32
	var bi, bj, bk, j, al, am, bl, bm, bn, bo, bp, bq, br, K, bs, bt int32
	var bu, x, L, bv, y, bw, bx, by, d, e, k, an, bz, bA, bB, ao int32
	var l, ap, bC, z, bD, aq, bE, bF, N, bG, ar, O, bH, bI, as, bJ int32
	var at, n, bK, bL, au, P, bM, bN, av, A, bO, aw, ax, ay, bP, bQ int32
	var bR, bS, bT, bU, Q, bV, bW, bX, az, bY, B, bZ, b0, b1, f, aA int32
	var b2, aB, b3, o, R, b4, C, b5, b6, b7, b8, b9, p, ca, cb, cc int32
	var cd, ce, S, D, aC, T, aD, cf, cg, ch, ci, cj, ck, cl, U, cm int32
	var aE, V, W, X, cn, aF, co, cp, g, cq, aG, cr, cs, aH, Y, ct int32
	var aI, cu, cv, aJ, aK, aL, cw, cx, cy, cz, cA, cB, q, cC, cD, cE int32
	var aM, aN, cF, E, cG, cH, cI, Z, cJ, F, cK, cL, aO, aP, cM, aa int32
	var ab, ac, cN, cO, cP, cQ, cR, cS, ad, cT, cU, cV int32
	h = 0
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	ae = h
	af = h
	ag = h
k:
	aY = m.G1
	if aY == 2 {
		goto l
	}
	r = h
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	t = ae
	u = af
	aj = h
	c = ag
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	i = t
q:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(r == ak) != 0 {
		goto r
	}
	B = u
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	R = i
u:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	E = R
w:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(r == 2) != 0 {
		goto x
	}
	Z = E
y:
	cJ = m.G1
	if cJ == 0 {
		aP = Z
		goto z
	}
	F = Z
a:
	cK = m.G1
	if cK == 0 {
		goto A
	}
	aO = F
B:
	aP = aO
z:
	cM = m.G1
	if cM == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ae = aV
	af = aX
	ag = aW
	goto k
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ac
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	m.StepsLeft = b
	return 0
l:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	r = a4
	goto m
n:
	a6 = m.G0
	H = a6 - 16
	m.G0 = H
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = s
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ah = a7 + a8<<2
	ai = *(*int32)(unsafe.Add(a, uint32(s+8)))
	t = ai
	u = ah
	aj = base.B2i32(uint32(ah) <= uint32(ai))
	c = H
	goto o
p:
	if aj != 0 {
		F = t
		goto a
	}
	v = t
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if bb&128 == 0 {
		goto E
	}
	I = v + 28
	if uint32(I) < uint32(u) {
		v = I
		goto D
	}
	F = I
	goto a
E:
	i = v
	goto q
r:
	w = 0
	bd = m.G1
	if bd == 2 {
		goto F
	}
	j = i
	al = w
	am = w
G:
	bl = m.G1
	if bl == 2 {
		goto H
	}
	K = w
I:
	bs = m.G1
	if bs == 0 {
		goto J
	}
	x = al
	L = am
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	d = j
	e = x
	k = L
	an = w
M:
	bz = m.G1
	if bz == 0 {
		goto N
	}
	l = e
	ap = an
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
	z = d
Q:
	bD = m.G1
	aq = 0
	if base.B2i32(bD == aq)|base.B2i32(K == aq) != 0 {
		goto R
	}
	N = l
S:
	bG = m.G1
	if bG == 0 {
		n = N
		goto d
	}
	ar = z
	O = N
T:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(K == 1) != 0 {
		goto U
	}
	at = O
V:
	n = at
d:
	bK = m.G1
	if bK == 0 {
		goto W
	}
	au = n
X:
	P = au
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	av = P
aa:
	A = av
c:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = m.G1
	if bY == 1 {
		aa = i
		ab = u
		ac = 0
		goto b
	}
	B = az
	goto s
F:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	bj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	j = bi
	al = bj
	am = bk
	goto G
f:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ay
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = k
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	az = 0
	goto e
H:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	K = br
	goto I
J:
	bt = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	x = 0
	L = bu & 128
	goto K
L:
	if L != 0 {
		A = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bw = base.B2i32(y == 0)
	if y == 0 {
		A = x
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y+4)))
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	d = by
	e = bx
	k = y
	an = bw
	goto M
N:
	if d != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(e)))
		l = ao
		ap = base.B2i32(ao == d)
		goto O
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if bA&31 == 0 {
		P = e
		goto Y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+36)))
	n = bB
	goto d
P:
	if ap != 0 {
		ar = d
		O = l
		goto T
	}
	z = (d - l) >> 2
	goto Q
R:
	m.StepsLeft = b - 1
	bE = Fn5675(m, k, z)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		aw = z
		ax = l
		ay = 0
		goto f
	}
	N = bE
	goto S
U:
	m.StepsLeft = b - 1
	bI = Fn5674(m, k, 0)
	a = m.M
	b = m.StepsLeft
	as = 1
	bJ = m.G1
	if bJ == as {
		aw = ar
		ax = O
		ay = as
		goto f
	}
	at = bI
	goto V
W:
	if n != 0 {
		A = n
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k+4)))
	au = bL
	goto X
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(P+36)))
	av = bN
	goto aa
ab:
	az = A
	goto e
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(b1+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if f == 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	if aA&31 == 5 {
		o = f
		goto ac
	}
g:
	if aA&8192 != 0 {
		goto ad
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aB = b2
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	o = b3
ac:
	if o == 2 {
		F = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	R = o
	goto u
ad:
	aB = f + 12
	goto ae
v:
	C = 0
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	S = 16968980
	D = c
	aC = C
	T = C
	aD = C
ag:
	cf = m.G1
	if cf == 2 {
		goto ah
	}
	U = C
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
	W = aC
	X = aD
ak:
	cn = m.G1
	aF = 0
	if base.B2i32(cn == aF)|base.B2i32(U == aF) != 0 {
		goto al
	}
	g = W
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	Y = T
ao:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(U == 1) != 0 {
		goto ap
	}
aq:
	cv = m.G1
	if cv == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = 1
	cF = m.G1
	if cF == aN {
		aa = R
		ab = B
		ac = aN
		goto b
	}
	E = aM
	goto w
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = ca
	D = ce
	aC = cb
	T = cc
	aD = cd
	goto ag
i:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aL
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = X
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	aM = 0
	goto h
ah:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	U = cl
	goto ai
aj:
	aE = m.G0
	V = aE - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = D
	W = aE
	X = V
	goto ak
al:
	m.StepsLeft = b - 1
	co = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		aJ = W
		aK = T
		aL = 0
		goto i
	}
	g = co
	goto am
an:
	aG = g + 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cr&32 != 0 {
		goto as
	}
	aH = aG
at:
	Y = aH
	goto ao
as:
	cs = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = cs
	goto at
ap:
	m.StepsLeft = b - 1
	Fn7445(m, g, Y, S, D)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cu = m.G1
	if cu == aI {
		aJ = g
		aK = Y
		aL = aI
		goto i
	}
	goto aq
ar:
	m.G0 = X + 16
	aM = g
	goto h
x:
	m.StepsLeft = b - 1
	cH = Fn7526(m, E)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aa = E
		ab = B
		ac = 2
		goto b
	}
	Z = cH
	goto y
A:
	cL = *(*int32)(unsafe.Add(a, _consts[66]))
	aO = cL
	goto B
C:
	m.G0 = c + 16
	m.StepsLeft = b
	return aP
}
func Fn8808(m *base.Module, l0 int32) int32 {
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
	Fn4008(m, 16938811, 16939088, s)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto l
	}
	goto j
k:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn8871(m *base.Module, l0 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[41]))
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
	as = *(*int32)(unsafe.Add(a, _consts[41]))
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
	ao = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[43])))
	K = ao << 2
	goto n
o:
	ar = *(*int32)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[43])))
	L = ar << 2
	goto p
g:
	m.StepsLeft = b - 1
	Fn7978(m, p, 4766, q)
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
func Fn8877(m *base.Module, l0 int32) {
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
	S = *(*int32)(unsafe.Add(a, _consts[33]))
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
	aN = Fn4448(m, E)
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aM = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn4513(m, G, I)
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
	Fn4515(m, q, r)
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
	Fn4513(m, J, L)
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
	Fn8876(m, N, d)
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
func Fn8987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, c, ah, ai, aj, ak, al, am, i, G, H int32
	var I, p, q, an, ao, ap, aq, ar, as, at, j, au, av, J, aw, k int32
	var g, d, ax, K, L, ay, az, aA, aB, aC, aD, aE, N, aF, aG, aH int32
	var aI, aJ, aK, aL, O, aM, aN, l, aO, P, aP, aQ, r, aR, aS, aT int32
	var aU, aV, aW, Q, aX, aY, aZ, a0, a1, R, a2, h, a3, a4, a5, a6 int32
	var S, T, s, U, V, a7, W, X, Y, t, Z, n, u, aa, v, w int32
	var x, y, o, a8, a9, ab, ba, z, bb, bc, bd, be, A, B, C, D int32
	var E, F, bf, bg, bh, bi, bj, bk, e, bl, bm, bn int32
	_ = bc
	f = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	i = l0
	G = l1
	H = f
	I = f
	p = f
	q = f
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	j = f
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	k = G
	g = H
	d = I
h:
	ax = m.G1
	K = 0
	if base.B2i32(ax == K)|base.B2i32(j == K) != 0 {
		goto i
	}
	h = p
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	w = i
	x = k
	y = g
	o = q
l:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	z = w
n:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 2) != 0 {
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
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = ah
	G = am
	H = ai
	I = aj
	p = ak
	q = al
	goto d
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = F
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
	m.StepsLeft = b
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	j = at
	goto f
g:
	av = m.G0
	J = av - 16
	m.G0 = J
	aw = *(*int32)(unsafe.Add(a, _consts[41]))
	k = 0
	g = aw
	d = J
	goto h
i:
	L = 0
	ay = m.G1
	if ay == 2 {
		goto r
	}
	N = L
s:
	aF = m.G1
	if aF == 2 {
		goto t
	}
	O = L
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
	l = N
w:
	aO = m.G1
	P = 0
	if base.B2i32(aO == P)|base.B2i32(O == P) != 0 {
		goto x
	}
	r = l
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a2 = m.G1
	if a2 == 1 {
		A = i
		B = k
		C = g
		D = p
		E = q
		F = 0
		goto a
	}
	h = R
	goto j
r:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	N = aE
	goto s
A:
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
	*(*int32)(unsafe.Add(a, uint32(aY))) = l
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + Q
	R = 0
	goto b
t:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	O = aL
	goto u
v:
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	l = aN
	goto w
x:
	m.StepsLeft = b - 1
	aP = Fn4463(m, l, 8, 40)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto A
	}
	r = aP
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(r+12))) = 2
	R = r
	goto b
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	S = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	if S == 0 {
		goto B
	}
	s = S
	U = k
	V = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	W = 1
	X = int32(uint32(a7)>>(uint(W)%32)) & W
	Y = X + U
	t = V + base.B2i32(X == 0)
	Z = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if Z != 0 {
		s = Z
		U = Y
		V = t
		goto C
	}
	n = 1
	u = Y<<(uint(n)%32) | n
	aa = t
	v = t<<(uint(n)%32) | n
D:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	w = v
	x = u
	y = aa
	o = a4
	goto l
B:
	T = 1
	u = T
	aa = g
	v = T
	goto D
m:
	m.StepsLeft = b - 1
	a9 = Fn3065(m, 2, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	ba = m.G1
	if ba == ab {
		A = w
		B = x
		C = y
		D = h
		E = o
		F = ab
		goto a
	}
	z = a9
	goto n
o:
	m.StepsLeft = b - 1
	bc = Fn4775(m, h, o, z)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		A = z
		B = x
		C = y
		D = h
		E = o
		F = 2
		goto a
	}
	goto p
q:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn9136(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 18089328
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
	Fn4019(m, s, f)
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
	Fn4020(m, d, H)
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
	if I == 18074496 {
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
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	x = bi
	goto q
r:
	m.StepsLeft = b - 1
	Fn3993(m, x, 16907419, 0)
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
	bn = Fn4592(m, 28)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4940
	*(*int64)(unsafe.Add(a, uint32(e))) = 282020437557249
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	goto y
z:
	m.StepsLeft = b - 1
	Fn9099(m, E, e)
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
func Fn9235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[67]))))
	if j != 0 {
		goto u
	}
	f = k & int32(base.Ui32(int32(255))>>(uint(v)%32))
v:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+j<<4)+uint32(_consts[68]))))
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16789062
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16908904
	*(*int32)(unsafe.Add(a, uint32(c))) = 16951989
	l = c
	goto C
D:
	m.StepsLeft = b - 1
	as = Fn9809(m, 18694048, 17011899, l)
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
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>8))+uint32(_consts[69]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(F)%32))&31|aI<<5)+uint32(_consts[70]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d&7|aJ<<(uint(F)%32))+uint32(_consts[71]))))
	H = 4
	m.StepsLeft = b
	return base.B2i32(uint32(int32(uint32(G&240)>>(uint(H)%32))) <= uint32(h)) & int32(uint32(G&H)>>2)
}
func Fn9255(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, w, x, y, z, A, d, B, C, D, E, e, f, j, n, F int32
	var G, H, I, J, K, L, o, N, p, b, q, O, P, k, r, s int32
	var g, Q, t, u, R, S, v, l, T, U, V, W, X, Y, Z, h int32
	var aa, ab, ac int32
	i = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	e = l0
	f = l1
	j = l2
	n = i
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	o = i
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	b = n
	q = i
g:
	O = m.G1
	if O == 0 {
		goto h
	}
i:
	Q = m.G1
	t = 0
	if base.B2i32(Q == t)|base.B2i32(o == t) != 0 {
		goto j
	}
	v = b
k:
	l = v
l:
	T = m.G1
	if T == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = B
	f = E
	j = C
	n = D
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
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 16
	m.StepsLeft = c
	return
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	o = L
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	b = p
	q = base.B2i32(p == 0)
	goto g
h:
	if q != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	r = P - k
	s = b + k
	g = (-12 - s) & 3
	if uint32(r) < uint32(g) {
		goto a
	}
	if !(uint32(r-g) < 4) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = g + k + 4
		l = g + (s + 12)
		goto l
	}
a:
	goto i
j:
	u = 4
	m.StepsLeft = c - 1
	R = Fn9182(m, f, u, u)
	a = m.M
	c = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto o
	}
	v = R
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	goto n
}
func Fn9266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	aa = Fn9182(m, h, 44, 4)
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
func Fn9272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	aa = Fn9182(m, g, 40, 4)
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
func Fn9285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, A, B, C, D, E, c, F, G, H, I, J, K, L, N, O int32
	var g, j, k, l, n, o, p, q, s, P, Q, R, S, T, U, V int32
	var t, W, u, e, v, X, Y, r, w, x, h, Z, y, aa, ab, z int32
	var b, ac, ad, ae, af, ag, ah, ai, aj, d, ak, al, am int32
	var an, ao, ap, aq, ar int64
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
	if !(uint32(w-h) < 48) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + r + 48
		b = h + (x + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	aa = Fn9182(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto n
	}
	z = aa
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ad = 126
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ad)
	an = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn9292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, A, B, C, D, E, c, F, G, H, I, J, K, L, N, O int32
	var g, j, k, l, n, o, p, q, s, P, Q, R, S, T, U, V int32
	var t, W, u, e, v, X, Y, r, w, x, h, Z, y, aa, ab, z int32
	var b, ac, ad, ae, af, ag, ah, ai, aj, d, ak, al, am int32
	var an, ao, ap, aq, ar int64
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
	if !(uint32(w-h) < 48) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + r + 48
		b = h + (x + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	aa = Fn9182(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto n
	}
	z = aa
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ad = 142
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ad)
	an = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn9293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, A, B, C, D, E, c, F, G, H, I, J, K, L, N, O int32
	var g, j, k, l, n, o, p, q, s, P, Q, R, S, T, U, V int32
	var t, W, u, e, v, X, Y, r, w, x, h, Z, y, aa, ab, z int32
	var b, ac, ad, ae, af, ag, ah, ai, aj, d, ak, al, am int32
	var an, ao, ap, aq, ar int64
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
	if !(uint32(w-h) < 48) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + r + 48
		b = h + (x + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	aa = Fn9182(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto n
	}
	z = aa
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ad = 144
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ad)
	an = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn9421(m *base.Module, l0 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16834569
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(d))) = 16917352
	h = d
	goto y
z:
	m.StepsLeft = b - 1
	aj = Fn9809(m, 18694048, 17011899, h)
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
	aA = *(*int32)(unsafe.Add(a, uint32(w*12)+uint32(_consts[72])))
	x = base.B2i32(aA == 0)
	goto q
r:
	m.StepsLeft = b
	return i
}
func Fn9547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, F, Q, R, e, p, q, r, s, j, t, G, u, v, S, f int32
	var w, H, T, U, k, g, I, J, d, V, h, x, l, y, K, z int32
	var A, W, c, B, L, i, X, C, N, Y, D, n, O, P, E int32
	_, _ = S, W
	o = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = l1 - R
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if p == 0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if s == r {
		k = r
		g = e
		goto b
	}
	j = r
	t = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	u = int32(uint32(t-j)>>(uint(G)%32)) + j
	v = *(*int32)(unsafe.Add(a, uint32(q+u<<3)))
	S = base.B2i32(uint32(e) < uint32(v))
	if uint32(e) < uint32(v) {
		goto h
	}
	f = u + G
i:
	if uint32(e) < uint32(v) {
		goto j
	}
	w = t
k:
	if uint32(f) < uint32(w) {
		j = f
		t = w
		goto g
	}
	if f == 0 {
		goto l
	}
	H = q + f<<3
	T = *(*int32)(unsafe.Add(a, uint32(H-8)))
	U = *(*int32)(unsafe.Add(a, uint32(H-4)))
	k = f
	g = e - T + U
b:
	if uint32(s) <= uint32(k) {
		d = g
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(q+k<<3+4)))
	if uint32(g) < uint32(I) {
		goto m
	}
	J = I
n:
	d = J
a:
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if x == 0 {
		goto c
	}
	l = 0
	y = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	z = int32(uint32(y-l)>>(uint(K)%32)) + l
	A = *(*int32)(unsafe.Add(a, uint32(h+z<<3)))
	W = base.B2i32(uint32(d) < uint32(A))
	if uint32(d) < uint32(A) {
		goto p
	}
	c = z + K
q:
	if uint32(d) < uint32(A) {
		goto r
	}
	B = y
s:
	if uint32(c) < uint32(B) {
		l = c
		y = B
		goto o
	}
	if l2 == 0 {
		i = c
		goto d
	}
	if c == 0 {
		i = c
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h+c<<3-8)))
	if L != d {
		C = c
		N = L
		goto t
	}
	i = c - 1
d:
	if i == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(h+i<<3-8)))
	C = i
	N = X
t:
	Y = *(*int32)(unsafe.Add(a, uint32(h+C<<3-4)))
	D = C
	n = Y + (d - N)
u:
	if uint32(x) <= uint32(D) {
		E = n
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(h+D<<3+4)))
	if uint32(n) < uint32(O) {
		goto v
	}
	P = O
w:
	E = P
e:
	m.StepsLeft = b
	return E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if l2 != 0 {
		E = F
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	m.StepsLeft = b
	return Q + F
h:
	f = j
	goto i
j:
	w = u
	goto k
l:
	k = 0
	g = e
	goto b
m:
	J = g
	goto n
c:
	D = 0
	n = d + V
	goto u
p:
	c = l
	goto q
r:
	B = z
	goto s
v:
	P = n
	goto w
}
func Fn9597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, f, g, D, x int32
	var y, ah, ai, aj, ak, al, am, an, h, ao, ap, E, d, aq, F, G int32
	var ar, as, at, au, av, aw, ax, z, ay, az, aA, aB, aC, aD, aE, aF int32
	var H, I, aG, aH, k, aI, aJ, aK, aL, aM, aN, J, aO, aP, aQ, aR int32
	var aS, K, aT, c, aU, l, aV, aW, L, aX, i, aY, N, aZ, a0, O int32
	var a1, n, o, p, a2, P, a3, a4, Q, R, a5, A, S, a6, a7, T int32
	var a8, a9, ba, bb, B, q, bc, U, bd, be, bf, bg, bh, bi, bj, bk int32
	var C, bl, bm, bn, bo, bp, bq, br, bs, V, bt, bu, bv, bw, bx, by int32
	var bz, W, bA, bB, bC, bD, bE, bF, bG, bH, r, s, t, u, v, bI int32
	var bJ, bK, bL, bM, bN, j, bO, bP, bQ int32
	w = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	f = l0
	g = l1
	D = l2
	x = w
	y = w
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	h = w
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	d = D
h:
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(h == F) != 0 {
		goto i
	}
	c = x
j:
	aU = m.G1
	if aU != 0 {
		goto k
	}
	l = d + 12
l:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	i = g
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	n = f
	o = i
	p = l
p:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	B = n
	q = c
t:
	bc = m.G1
	if B != 0 {
		goto u
	}
	U = 1
v:
	if U != 0 {
		goto w
	}
x:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ac
	g = ag
	D = ad
	x = ae
	y = af
	goto d
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = v
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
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
	h = an
	goto f
g:
	ap = m.G0
	E = ap - 16
	m.G0 = E
	d = E
	goto h
i:
	G = 0
	ar = m.G1
	if ar == 2 {
		goto z
	}
	z = G
A:
	ay = m.G1
	az = m.G1
	if az == 2 {
		goto B
	}
	H = G
C:
	if base.B2i32(ay == 0)|base.B2i32(H == 0) != 0 {
		goto D
	}
	k = z
E:
	aI = m.G1
	if aI == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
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
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	z = ax
	goto A
G:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + J
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + J
	K = 0
	goto b
B:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	H = aF
	goto C
D:
	I = 1
	m.StepsLeft = b - 1
	aG = Fn4475(m, I, 52)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == I {
		goto G
	}
	k = aG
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
	aW = Fn9618(m, f, g, c, l)
	a = m.M
	b = m.StepsLeft
	L = 1
	aX = m.G1
	if aX == L {
		r = f
		s = g
		t = c
		u = l
		v = L
		goto a
	}
	i = aW
	goto n
o:
	N = i + 16
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aZ&32 != 0 {
		goto H
	}
	O = N
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	n = O
	o = a1
	p = d + 4
	goto p
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = a0
	goto I
q:
	P = 0
	m.StepsLeft = b - 1
	Fn9619(m, p, n, o, c, P, P)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		r = n
		s = o
		t = c
		u = p
		v = 2
		goto a
	}
	goto r
s:
	Q = 0
	R = c + 32
	a5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a5 != 0 {
		goto J
	}
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn4615(m, a9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = base.B2i32(bb == 0)
	q = ba
	goto t
J:
	A = Q
	S = Q
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+A+4)))
	m.StepsLeft = b - 1
	Fn4615(m, a7)
	a = m.M
	b = m.StepsLeft
	T = S + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(T) < uint32(a8) {
		A = A + 12
		S = T
		goto L
	}
	goto K
u:
	U = bc
	goto v
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
N:
	bG = m.G1
	if bG == 0 {
		goto O
	}
	goto x
M:
	be = m.G1
	if be == 2 {
		goto P
	}
	C = q
Q:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto R
	}
	V = 0
S:
	if base.B2i32(bl == 0)|base.B2i32(V == 0) != 0 {
		goto T
	}
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
W:
	bF = m.G1
	if bF == 1 {
		r = B
		s = o
		t = q
		u = p
		v = 3
		goto a
	}
	goto N
P:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	C = bk
	goto Q
X:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + W
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = C
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + W
	goto W
R:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	V = bs
	goto S
T:
	m.StepsLeft = b - 1
	Fn4134(m, C, 6, 10)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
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
func Fn9599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aF = Fn4475(m, I, 52)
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
	aV = Fn9618(m, f, g, c, l)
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
	Fn9621(m, p, n, o, c, 0)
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
	Fn4615(m, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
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
	Fn4615(m, a6)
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
	Fn4134(m, C, 6, 10)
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
func Fn9604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aF = Fn4475(m, I, 52)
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
	aV = Fn9618(m, f, g, c, l)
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
	Fn9629(m, p, n, o, c, 0)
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
	Fn4615(m, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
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
	Fn4615(m, a6)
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
	Fn4134(m, C, 6, 10)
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
func Fn9606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, f, g, D, x int32
	var y, ah, ai, aj, ak, al, am, an, h, ao, ap, E, d, aq, F, G int32
	var ar, as, at, au, av, aw, ax, z, ay, az, aA, aB, aC, aD, aE, aF int32
	var H, I, aG, aH, k, aI, aJ, aK, aL, aM, aN, J, aO, aP, aQ, aR int32
	var aS, K, aT, c, aU, l, aV, aW, L, aX, i, aY, N, aZ, a0, O int32
	var a1, n, o, p, a2, P, a3, a4, Q, R, a5, A, S, a6, a7, T int32
	var a8, a9, ba, bb, B, q, bc, U, bd, be, bf, bg, bh, bi, bj, bk int32
	var C, bl, bm, bn, bo, bp, bq, br, bs, V, bt, bu, bv, bw, bx, by int32
	var bz, W, bA, bB, bC, bD, bE, bF, bG, bH, r, s, t, u, v, bI int32
	var bJ, bK, bL, bM, bN, j, bO, bP, bQ int32
	w = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	f = l0
	g = l1
	D = l2
	x = w
	y = w
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	h = w
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	d = D
h:
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(h == F) != 0 {
		goto i
	}
	c = x
j:
	aU = m.G1
	if aU != 0 {
		goto k
	}
	l = d + 12
l:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	i = g
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	n = f
	o = i
	p = l
p:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	B = n
	q = c
t:
	bc = m.G1
	if B != 0 {
		goto u
	}
	U = 1
v:
	if U != 0 {
		goto w
	}
x:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ac
	g = ag
	D = ad
	x = ae
	y = af
	goto d
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = v
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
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
	h = an
	goto f
g:
	ap = m.G0
	E = ap - 16
	m.G0 = E
	d = E
	goto h
i:
	G = 0
	ar = m.G1
	if ar == 2 {
		goto z
	}
	z = G
A:
	ay = m.G1
	az = m.G1
	if az == 2 {
		goto B
	}
	H = G
C:
	if base.B2i32(ay == 0)|base.B2i32(H == 0) != 0 {
		goto D
	}
	k = z
E:
	aI = m.G1
	if aI == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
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
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	z = ax
	goto A
G:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + J
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + J
	K = 0
	goto b
B:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	H = aF
	goto C
D:
	I = 1
	m.StepsLeft = b - 1
	aG = Fn4475(m, I, 52)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == I {
		goto G
	}
	k = aG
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
	aW = Fn9618(m, f, g, c, l)
	a = m.M
	b = m.StepsLeft
	L = 1
	aX = m.G1
	if aX == L {
		r = f
		s = g
		t = c
		u = l
		v = L
		goto a
	}
	i = aW
	goto n
o:
	N = i + 16
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aZ&32 != 0 {
		goto H
	}
	O = N
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	n = O
	o = a1
	p = d + 4
	goto p
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = a0
	goto I
q:
	P = 1
	m.StepsLeft = b - 1
	Fn9619(m, p, n, o, c, 0, P)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == P {
		r = n
		s = o
		t = c
		u = p
		v = 2
		goto a
	}
	goto r
s:
	Q = 0
	R = c + 32
	a5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a5 != 0 {
		goto J
	}
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn4615(m, a9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = base.B2i32(bb == 0)
	q = ba
	goto t
J:
	A = Q
	S = Q
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+A+4)))
	m.StepsLeft = b - 1
	Fn4615(m, a7)
	a = m.M
	b = m.StepsLeft
	T = S + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(T) < uint32(a8) {
		A = A + 12
		S = T
		goto L
	}
	goto K
u:
	U = bc
	goto v
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
N:
	bG = m.G1
	if bG == 0 {
		goto O
	}
	goto x
M:
	be = m.G1
	if be == 2 {
		goto P
	}
	C = q
Q:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto R
	}
	V = 0
S:
	if base.B2i32(bl == 0)|base.B2i32(V == 0) != 0 {
		goto T
	}
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
W:
	bF = m.G1
	if bF == 1 {
		r = B
		s = o
		t = q
		u = p
		v = 3
		goto a
	}
	goto N
P:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	C = bk
	goto Q
X:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + W
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = C
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + W
	goto W
R:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	V = bs
	goto S
T:
	m.StepsLeft = b - 1
	Fn4134(m, C, 6, 10)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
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
func Fn9608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aX = Fn4475(m, Y, 52)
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
	bd = Fn9618(m, j, k, c, t)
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
	bD = Fn9183(m)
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
	bG = Fn9368(m, g, N, p, x)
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
	bJ = Fn9370(m, e)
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
	Fn9622(m, o, e, x, O)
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
	Fn9369(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9185(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
Y:
	m.StepsLeft = b - 1
	bP = Fn9338(m, e)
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
	Fn4615(m, b5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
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
	Fn4615(m, b3)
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
	Fn4134(m, S, 6, 10)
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
func Fn9612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aF = Fn4475(m, I, 52)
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
	aV = Fn9618(m, f, g, c, l)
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
	Fn9631(m, p, n, o, c, 0)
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
	Fn4615(m, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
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
	Fn4615(m, a6)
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
	Fn4134(m, C, 6, 10)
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
func Fn9777(m *base.Module, l0 float64) float64 {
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
	A = Fn9774(m, 0, float64(3.105036184601418e+231))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return A
a:
	B = *(*float64)(unsafe.Add(b, _consts[73]))
	o = *(*float64)(unsafe.Add(b, _consts[74]))
	p = base.F64_add(base.F64_mul(l0, B), o)
	q = base.F64_sub(p, o)
	C = *(*float64)(unsafe.Add(b, _consts[75]))
	D = *(*float64)(unsafe.Add(b, _consts[76]))
	d = base.F64_add(base.F64_mul(q, C), base.F64_add(base.F64_mul(q, D), l0))
	i = base.F64_mul(d, d)
	E = *(*float64)(unsafe.Add(b, _consts[77]))
	F = *(*float64)(unsafe.Add(b, _consts[78]))
	G = *(*float64)(unsafe.Add(b, _consts[79]))
	H = *(*float64)(unsafe.Add(b, _consts[80]))
	g = base.I64_reinterpret_f64(p)
	n = base.I32_wrap_i64(g) << 4 & 2032
	I = *(*float64)(unsafe.Add(b, uint32(n)+uint32(_consts[81])))
	j = base.F64_add(base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(d, E), F)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(d, G), H)), base.F64_add(I, d)))
	y = *(*int64)(unsafe.Add(b, uint32(n)+uint32(_consts[82])))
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
	z = Fn9774(m, 0, float64(1.2882297539194267e-231))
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
func Fn9786(m *base.Module, l0 float64) float64 {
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
